package skillserver

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// A SKILL.md written on Windows ends its lines in CRLF, and some editors start a file
// with a UTF-8 byte order mark. Both are the same skill as the LF file without one.
func TestParseFrontmatterLineEndingsAndBOM(t *testing.T) {
	const lf = "---\nname: a\ndescription: Does a thing\nmetadata:\n  version: \"1\"\n---\nbody\n"
	want, _, err := parseFrontmatter([]byte(lf))
	if err != nil {
		t.Fatalf("parseFrontmatter(LF): %v", err)
	}
	tests := []struct {
		name string
		src  string
	}{
		{"crlf", "---\r\nname: a\r\ndescription: Does a thing\r\nmetadata:\r\n  version: \"1\"\r\n---\r\nbody\r\n"},
		{"crlf-opening-lf-closing", "---\r\nname: a\ndescription: Does a thing\nmetadata:\n  version: \"1\"\n---\nbody\n"},
		{"bom", "\xef\xbb\xbf" + lf},
		{"bom-and-crlf", "\xef\xbb\xbf---\r\nname: a\r\ndescription: Does a thing\r\nmetadata:\r\n  version: \"1\"\r\n---\r\nbody\r\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _, err := parseFrontmatter([]byte(tt.src))
			if err != nil {
				t.Fatalf("parseFrontmatter: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("parseFrontmatter = %v, want %v", got, want)
			}
		})
	}
}

// A field outside the specification's string fields may hold any YAML value, and YAML
// 1.2 decides what it is (go.yaml.in/yaml/v4; the owner's choice in #154): yes and on
// stay strings, a plain date is a timestamp published in RFC 3339, and an integer keeps
// every digit.
func TestParseFrontmatterFreeFieldIsYAML12(t *testing.T) {
	tests := []struct {
		name, value, want string
	}{
		{"yes", "yes", `"yes"`},
		{"on", "on", `"on"`},
		{"timestamp", "2024-01-02", `"2024-01-02T00:00:00Z"`},
		{"integer-beyond-int64", "12345678901234567890", "12345678901234567890"},
		{"integer-beyond-float64", "9007199254740993", "9007199254740993"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fm, _, err := parseFrontmatter([]byte("---\nname: a\ndescription: d\nx: " + tt.value + "\n---\n"))
			if err != nil {
				t.Fatalf("parseFrontmatter: %v", err)
			}
			got, err := json.Marshal(fm["x"])
			if err != nil || string(got) != tt.want {
				t.Errorf("x: %s publishes as %s (%v), want %s", tt.value, got, err, tt.want)
			}
		})
	}
}

// skills/list publishes the frontmatter as JSON, so a value JSON cannot carry is an
// error at start-up, not when a host lists the skills.
func TestParseFrontmatterRejectsWhatJSONCannotCarry(t *testing.T) {
	tests := []struct {
		name, value, wantErr string
	}{
		{"nan", ".nan", "NaN"},
		{"inf", ".inf", "+Inf"},
		{"negative-inf", "-.Inf", "-Inf"},
		{"nested-nan", "{a: [.NaN]}", "NaN"},
		// The key check refuses it before JSON sees it.
		{"null-key-in-a-sequence", "[{null: a}]", "key x[0].null"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := parseFrontmatter([]byte("---\nname: a\ndescription: d\nx: " + tt.value + "\n---\n")); err == nil || !strings.Contains(err.Error(), tt.wantErr) { //nolint:tricorder // errstrcmp: the operator-facing message is under test
				t.Errorf("parseFrontmatter(x: %s) error = %v, want one naming %s", tt.value, err, tt.wantErr)
			}
		})
	}
}

// A plain << is a YAML merge key, and in value position decoding drops it: x: <<
// would publish no x. It is an error wherever it stands; quoted, it is the string.
func TestParseFrontmatterRejectsAPlainMergeValue(t *testing.T) {
	tests := []struct {
		name, value, wantPath string
	}{
		{"free-field", "<<", "x"},
		{"nested-mapping", "{k: <<}", "x.k"},
		{"sequence-item", "[<<]", "x[0]"},
		{"mapping-in-a-sequence", "[{k: <<}]", "x[0].k"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := parseFrontmatter([]byte("---\nname: a\ndescription: d\nx: " + tt.value + "\n---\n")); err == nil || !strings.Contains(err.Error(), "frontmatter "+tt.wantPath+": ") || !strings.Contains(err.Error(), "quote it") { //nolint:tricorder // errstrcmp: the operator-facing message is under test
				t.Errorf("parseFrontmatter(x: %s) error = %v, want one naming %q that says to quote it", tt.value, err, tt.wantPath)
			}
		})
	}
	if fm, _, err := parseFrontmatter([]byte("---\nname: a\ndescription: d\nx: \"<<\"\n---\n")); err != nil || fm["x"] != "<<" {
		t.Errorf(`parseFrontmatter(x: "<<") = %v, %v, want x the string <<`, fm, err)
	}
}

// Every mapping's keys are checked, those inside a sequence too: x: [{1: a, 01: b}]
// would otherwise resolve both keys to 1 and publish only b.
func TestParseFrontmatterChecksKeysInSequences(t *testing.T) {
	rejects := []struct {
		name, value, wantErr string
	}{
		{"keys-that-resolve-alike", "[{1: a, 01: b}]", "key x[0].1"},
		{"merge-key", "[{<<: {a: 1}}]", "x[0].<< is a YAML merge key"},
		{"nested", "[{k: [{1: a}]}]", "key x[0].k[0].1"},
	}
	for _, tt := range rejects {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := parseFrontmatter([]byte("---\nname: a\ndescription: d\nx: " + tt.value + "\n---\n")); err == nil || !strings.Contains(err.Error(), tt.wantErr) { //nolint:tricorder // errstrcmp: the operator-facing message is under test
				t.Errorf("parseFrontmatter(x: %s) error = %v, want one containing %q", tt.value, err, tt.wantErr)
			}
		})
	}
	for _, value := range []string{"[{k: v}]", `[{"1": a}]`} {
		if _, _, err := parseFrontmatter([]byte("---\nname: a\ndescription: d\nx: " + value + "\n---\n")); err != nil {
			t.Errorf("parseFrontmatter(x: %s): %v", value, err)
		}
	}
}

// FuzzParseFrontmatter holds parseFrontmatter to what its comment promises of anything
// it accepts: the map is the JSON-shaped frontmatter that skills/list publishes, every
// string field of the Agent Skills specification is a string and metadata a mapping of
// strings to strings.
func FuzzParseFrontmatter(f *testing.F) {
	for _, seed := range []string{
		pdfSkillMD,
		"---\nname: a\ndescription: d\n---\n",
		"---\r\nname: a\r\ndescription: d\r\n---\r\n",
		"\xef\xbb\xbf---\nname: a\ndescription: d\n---\n",
		"---\nname: a\nname: a\ndescription: d\n---\n",
		"---\nname: a\ndescription: yes\n---\n",
		"---\nname: a\ndescription: \"yes\"\nlicense: '0755'\ncompatibility: !!str 1.0\nmetadata:\n  version: \"1.0\"\n  \"n\": 'no'\n---\n",
		"---\nname: a\ndescription: d\nmetadata:\n  a:\n    b: c\n---\n",
		"---\nname: a\ndescription: d\n  continued\n---\n",
		"---\nname: a\ndescription: [x]\n---\n",
		"---\nname: a\ndescription: d\nbase: &b {license: yes}\n<<: *b\n---\n",
		"---\nname: a\n",
		"# a\n",
		"",
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		fm, _, err := parseFrontmatter(src)
		if err != nil {
			return
		}
		if _, err := json.Marshal(fm); err != nil {
			t.Fatalf("accepted frontmatter %v does not marshal to JSON: %v", fm, err)
		}
		for k, v := range fm {
			switch {
			case isStringField(k):
				if _, ok := v.(string); !ok {
					t.Errorf("accepted %s = %#v (%T), want a string", k, v, v)
				}
			case k == "metadata":
				meta, ok := v.(map[string]any)
				if !ok {
					t.Errorf("accepted metadata = %#v, want a mapping", v)
					continue
				}
				for mk, mv := range meta {
					if _, ok := mv.(string); !ok {
						t.Errorf("accepted metadata.%s = %#v (%T), want a string", mk, mv, mv)
					}
				}
			}
		}
	})
}
