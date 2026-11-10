package skillserver

import (
	"encoding/json"
	"reflect"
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
