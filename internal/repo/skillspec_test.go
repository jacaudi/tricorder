package repo

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"unicode/utf8"

	"go.yaml.in/yaml/v4"
)

// pdfSkillMD is the pdf-processing skill of the MCP Skills extension's "Example Message Flow".
const pdfSkillMD = "---\nname: pdf-processing\ndescription: Extract, fill, and assemble PDF documents\n---\n\n# PDF processing\n\nChoose the matching template from `templates/`.\n"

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

// The frontmatter is held to JSON-shaped values, so a value JSON cannot carry is an
// error when the skill is checked, not when a host reads it.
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

// YAML ends a document at a ... line, and a decoder reads the first document only:
// name: a, ..., b: 2 would publish no b and report no error. The block is one document.
func TestParseFrontmatterRejectsMoreThanOneDocument(t *testing.T) {
	tests := []struct {
		name, block, wantLine string
	}{
		{"after-document-end", "name: a\n...\nb: 2\n", "line 3"},
		// A bare --- ends the block; one with a trailing space is a YAML marker inside it.
		{"second-document", "name: a\n--- \nb: 2\n", "line 3"},
		{"document-end-then-marker", "name: a\n...\n--- \nb: 2\n", "line 4"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := parseFrontmatter([]byte("---\n" + tt.block + "---\nbody\n")); err == nil || !strings.Contains(err.Error(), "more than one YAML document") || !strings.Contains(err.Error(), tt.wantLine) { //nolint:tricorder // errstrcmp: the operator-facing message is under test
				t.Errorf("parseFrontmatter(%q) error = %v, want one naming %s of a second YAML document", tt.block, err, tt.wantLine)
			}
		})
	}
	// A lone ... is empty frontmatter, as before; the catalog refuses it for its missing name.
	if fm, _, err := parseFrontmatter([]byte("---\n...\n---\nbody\n")); err != nil || len(fm) != 0 {
		t.Errorf("parseFrontmatter(...) = %v, %v, want empty frontmatter and no error", fm, err)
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

// Quoting is how an author says a value is a string, and the parsed frontmatter
// carries exactly what was written.
func TestParseFrontmatterKeepsQuotedLookalikes(t *testing.T) {
	fm, _, err := parseFrontmatter([]byte(`---
name: a
description: "yes"
license: '0755'
compatibility: !!str 1.0
allowed-tools: Bash(git:*) Read
metadata:
  version: "1.0"
  "n": 'no'
  count: "3"
  a/b: c
---
`))
	if err != nil {
		t.Fatalf("parseFrontmatter: %v", err)
	}
	meta, _ := fm["metadata"].(map[string]any)
	topOK := fm["description"] == "yes" && fm["license"] == "0755" && fm["compatibility"] == "1.0" && fm["allowed-tools"] == "Bash(git:*) Read"
	metaOK := meta["version"] == "1.0" && meta["n"] == "no" && meta["count"] == "3" && meta["a/b"] == "c"
	if !topOK || !metaOK {
		t.Errorf("frontmatter = %v, want every value as the string written", fm)
	}
}

// FuzzParseFrontmatter holds parseFrontmatter to what its comment promises of anything
// it accepts: the map is JSON-shaped, every string field of the Agent Skills
// specification is a string and metadata a mapping of strings to strings.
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
		"---\nname: a\n...\nb: 2\n---\n",
		"---\nname: a\n--- \nb: 2\n---\n",
		"---\n...\n---\n",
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

func TestValidateSkill(t *testing.T) {
	// skill is a SKILL.md with the given name and description, and the license a valid skill has.
	skill := func(name, desc string) string {
		return "---\nname: " + name + "\ndescription: " + desc + "\nlicense: MIT\n---\nbody\n"
	}
	// raw is a SKILL.md whose frontmatter is written out, after a valid name and description.
	raw := func(front string) string { return "---\nname: a\ndescription: d\n" + front + "---\n" }
	one := func(dir, md string) map[string]string { return map[string]string{dir + "/SKILL.md": md} }
	long := strings.Repeat("a", 65)
	tests := []struct {
		name    string
		dir     string
		files   map[string]string
		wantErr string // "" for a valid skill
	}{
		{"valid", "a", one("a", skill("a", "Does a thing. Use when asked.")), ""},
		{"name-differs-from-directory", "a", one("a", skill("b", "d")), `name "b" must equal its directory "a"`},
		{"missing-name", "a", one("a", "---\ndescription: d\nlicense: MIT\n---\n"), `name "" must equal its directory "a"`},
		{"uppercase-name", "Bad_Name", one("Bad_Name", skill("Bad_Name", "d")), "not a valid skill name"},
		{"consecutive-hyphens-in-name", "a--b", one("a--b", skill("a--b", "d")), "not a valid skill name"},
		{"leading-hyphen-in-name", "-a", one("-a", skill("-a", "d")), "not a valid skill name"},
		{"trailing-hyphen-in-name", "a-", one("a-", skill("a-", "d")), "not a valid skill name"},
		{"name-over-64-characters", long, one(long, skill(long, "d")), "not a valid skill name"},
		{"name-at-the-limit", strings.Repeat("a", 64), one(strings.Repeat("a", 64), skill(strings.Repeat("a", 64), "d")), ""},
		{"directory-without-SKILL.md", "a", map[string]string{"a/readme.md": "x"}, "a: no SKILL.md"},
		{"empty-description", "a", one("a", skill("a", `""`)), "description must be 1 to 1024"},
		{"blank-description", "a", one("a", skill("a", `"  "`)), "description must be 1 to 1024"},
		{"missing-description", "a", one("a", "---\nname: a\nlicense: MIT\n---\n"), "description must be 1 to 1024"},
		{"description-over-1024-characters", "a", one("a", skill("a", strings.Repeat("d", 1025))), "description must be 1 to 1024"},
		{"description-at-the-limit", "a", one("a", skill("a", strings.Repeat("d", 1024))), ""},
		{"empty-compatibility", "a", one("a", raw("compatibility: \"\"\nlicense: MIT\n")), "compatibility must be 1 to 500"},
		{"compatibility-over-500-characters", "a", one("a", raw("compatibility: "+strings.Repeat("c", 501)+"\nlicense: MIT\n")), "compatibility must be 1 to 500"},
		{"compatibility-at-the-limit", "a", one("a", raw("compatibility: "+strings.Repeat("c", 500)+"\nlicense: MIT\n")), ""},
		{"license-not-MIT", "a", one("a", raw("license: Apache-2.0\n")), "license must be MIT"},
		{"license-missing", "a", one("a", raw("")), "license must be MIT"},

		{"no-frontmatter", "a", one("a", "# a\n"), "frontmatter"},
		{"unterminated-frontmatter", "a", one("a", "---\nname: a\n"), "frontmatter"},
		{"duplicate-key", "a", one("a", "---\nname: a\nname: a\ndescription: d\n---\n"), "a/SKILL.md"},
		{"invalid-YAML", "a", one("a", "---\nname: [a\n---\n"), "a/SKILL.md"},
		{"unquoted-colon-in-description", "a", one("a", skill("a", "Does a thing: well.")), "parse frontmatter"},
		// The Agent Skills specification defines these fields as strings, and metadata as a
		// map of strings to strings. A YAML parser would coerce each value below into a
		// boolean, a number or a string the author did not write; yes, on, NO and n only
		// under YAML 1.1, which a host's parser may speak.
		{"description-yes", "a", one("a", skill("a", "yes")), "quote it"},
		{"description-on", "a", one("a", skill("a", "on")), "quote it"},
		{"description-NO", "a", one("a", skill("a", "NO")), "quote it"},
		{"description-octal", "a", one("a", skill("a", "0755")), "quote it"},
		{"description-integer-beyond-float64", "a", one("a", skill("a", "12345678901234567890")), "quote it"},
		{"description-null", "a", one("a", skill("a", "~")), "quote it"},
		{"description-empty-plain", "a", one("a", "---\nname: a\ndescription:\n---\n"), "quote it"},
		{"description-binary-tag", "a", one("a", skill("a", "!!binary aGVsbG8=")), "explicit tag"},
		{"description-a-list", "a", one("a", "---\nname: a\ndescription: [x]\n---\n"), "description must be a string"},
		{"name-n", "n", one("n", skill("n", "d")), "quote it"},
		{"license-a-float", "a", one("a", raw("license: 1.0\n")), "quote it"},
		{"metadata-not-a-mapping", "a", one("a", raw("metadata: x\n")), "metadata must be a mapping"},
		{"metadata-a-float", "a", one("a", raw("metadata:\n  version: 1.0\n")), "quote it"},
		{"metadata-a-boolean", "a", one("a", raw("metadata:\n  draft: yes\n")), "quote it"},
		{"metadata-a-nested-mapping", "a", one("a", raw("metadata:\n  a:\n    b: c\n")), "metadata.a must be a string"},
		{"metadata-key-n", "a", one("a", raw("metadata:\n  n: x\n")), "quote it"},
		{"top-level-key-yes", "a", one("a", raw("yes: x\n")), "quote it"},
		{"top-level-key-n", "a", one("a", raw("n: x\n")), "quote it"},
		// A merge key would let a mapping set a string field to a value YAML coerced.
		// The parser resolves these plain scalars to a timestamp, a merge key or an int that
		// yamlTyped does not spell out; checkString asks the parser's own resolution.
		{"license-a-short-timestamp", "a", one("a", raw("license: 2024-01-02 3:4:5\n")), "quote it"},
		{"license-a-plain-merge-key", "a", one("a", raw("license: <<\n")), "quote it"},
		{"license-a-signed-underscore-int", "a", one("a", raw("license: +_1\n")), "quote it"},
		{"license-an-underscore-hex", "a", one("a", raw("license: 0_x1F\n")), "quote it"},
		{"metadata-a-short-timestamp", "a", one("a", raw("metadata:\n  k: 2024-01-02 3:4:5\n")), "quote it"},
		{"metadata-a-plain-merge-key", "a", one("a", raw("metadata:\n  k: <<\n")), "quote it"},
		{"metadata-key-a-short-timestamp", "a", one("a", raw("metadata:\n  2024-01-02 3:4:5: x\n")), "quote it"},
		{"metadata-key-a-plain-merge-key", "a", one("a", raw("metadata:\n  <<: x\n")), "a/SKILL.md"},
		{"merge-key", "a", one("a", raw("base: &b {license: yes}\n<<: *b\n")), "merge key"},
		// Plain YAML scalars may span lines; a hand-written parser of single-line pairs refused this.
		{"multi-line-description", "a", one("a", "---\nname: a\ndescription: d\n  continued\nlicense: MIT\n---\n"), ""},
		{"crlf-frontmatter", "a", one("a", "---\r\nname: a\r\ndescription: d\r\nlicense: MIT\r\n---\r\nbody\r\n"), ""},
		{"frontmatter-after-a-byte-order-mark", "a", one("a", "\xef\xbb\xbf"+skill("a", "d")), ""},
		{"quoted-description-with-a-colon", "a", one("a", skill("a", `"Does a thing: well."`)), ""},
		{"quoted-lookalikes", "a", one("a", "---\nname: a\ndescription: \"yes\"\nlicense: MIT\nmetadata:\n  version: \"1.0\"\n  \"n\": 'no'\n---\n"), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsys := fstest.MapFS{}
			for name, body := range tt.files {
				fsys[name] = &fstest.MapFile{Data: []byte(body)}
			}
			err := validateSkill(fsys, tt.dir)
			switch {
			case tt.wantErr == "" && err != nil:
				t.Errorf("validateSkill: %v, want nil", err)
			case tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)): //nolint:tricorder // errstrcmp: the operator-facing message is under test
				t.Errorf("validateSkill error = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

// TestSkillsAreValid holds every skill under skillsDir to the Agent Skills
// specification and tricorder's own rules (validateSkill), and every link of its
// markdown files to stay inside it (checkContained).
func TestSkillsAreValid(t *testing.T) {
	fsys := os.DirFS(repoPath(t, skillsDir))
	dirs, err := fs.ReadDir(fsys, ".")
	if err != nil {
		t.Fatalf("read %s: %v", skillsDir, err)
	}
	var n int
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		n++
		t.Run(d.Name(), func(t *testing.T) {
			if err := validateSkill(fsys, d.Name()); err != nil {
				t.Error(err)
			}
			err := fs.WalkDir(fsys, d.Name(), func(p string, e fs.DirEntry, err error) error {
				if err != nil || e.IsDir() || !strings.HasSuffix(p, ".md") {
					return err
				}
				data, err := fs.ReadFile(fsys, p)
				if err != nil {
					return err
				}
				name := skillsDir + "/" + p
				for _, l := range relativeLinks(string(data)) {
					if msg := checkContained(skillsDir+"/"+d.Name(), name, l); msg != "" {
						t.Errorf("%s:%d: %s", name, l.line, msg)
					}
				}
				return nil
			})
			if err != nil {
				t.Error(err)
			}
		})
	}
	if n < 2 {
		t.Errorf("%s holds %d skills, want at least 2", skillsDir, n)
	}
}

const frontmatterDelim = "---"

const utf8BOM = "\xef\xbb\xbf"

// isStringField reports whether the Agent Skills specification defines the top-level
// frontmatter field as a string (https://agentskills.io/specification, "Frontmatter");
// its metadata is a map from string keys to string values.
func isStringField(name string) bool {
	switch name {
	case "name", "description", "license", "compatibility", "allowed-tools":
		return true
	}
	return false
}

// yamlTyped matches a plain (unquoted) YAML scalar that a parser reads as something
// other than the string written: null, a boolean (YAML 1.1 spells it y, n, yes, no,
// on and off too), a number or a timestamp. Quote such a value to make it a string.
var yamlTyped = regexp.MustCompile(`(?i)^(?:|~|null|y|n|yes|no|true|false|on|off|` +
	`[-+]?(?:0x[0-9a-f_]+|0o[0-7_]+|0b[01_]+|\d[\d_]*\.?(?:e[-+]?\d+)?|(?:\d[\d_]*)?\.\d[\d_]*(?:e[-+]?\d+)?|\.(?:inf|nan))|` +
	`\d{4}-\d\d?-\d\d?(?:[t ]\d\d?:\d\d:\d\d\S*)?)$`)

const quotedStyles = yaml.DoubleQuotedStyle | yaml.SingleQuotedStyle | yaml.LiteralStyle | yaml.FoldedStyle

// parseFrontmatter returns the YAML frontmatter of a SKILL.md as a JSON-shaped
// map, and the Markdown body after it. What a skill author wrote
// is what a host sees: it rejects a duplicate key; a merge key, or a key YAML would
// coerce, in any mapping, inside a sequence too; a string field or metadata value
// YAML would coerce; and a plain << value anywhere.
//
// A line ends in LF or CRLF, and a leading UTF-8 byte order mark is ignored: the
// opening and the closing --- lines follow one rule.
func parseFrontmatter(src []byte) (fm map[string]any, body []byte, err error) {
	first, rest, _ := bytes.Cut(bytes.TrimPrefix(src, []byte(utf8BOM)), []byte("\n"))
	if !isDelim(first) {
		return nil, nil, errors.New("no frontmatter: SKILL.md must begin with a --- line")
	}
	end := 0
	for line := range bytes.Lines(rest) {
		if isDelim(line) {
			fm, err := unmarshalFrontmatter(rest[:end])
			return fm, rest[end+len(line):], err
		}
		end += len(line)
	}
	return nil, nil, errors.New("unterminated frontmatter: no closing --- line")
}

func unmarshalFrontmatter(block []byte) (map[string]any, error) {
	// A decoder reads one document at a time; an empty block is io.EOF, no frontmatter.
	dec := yaml.NewDecoder(bytes.NewReader(block))
	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("parse frontmatter: %w", err)
	}
	// Whatever follows a ... line or a --- marker is a second document, which would be dropped.
	var next yaml.Node
	switch err := dec.Decode(&next); {
	case err == nil:
		return nil, fmt.Errorf("frontmatter line %d starts more than one YAML document; keep the fields in one", next.Content[0].Line)
	case !errors.Is(err, io.EOF):
		return nil, fmt.Errorf("parse frontmatter: %w", err)
	}
	var fm map[string]any
	if len(doc.Content) == 1 {
		// Decode rejects a duplicate key; building the node does not.
		if err := doc.Decode(&fm); err != nil {
			return nil, fmt.Errorf("parse frontmatter: %w", err)
		}
		if err := checkMapping(doc.Content[0], "", false); err != nil {
			return nil, err
		}
		if err := checkMergeValues(doc.Content[0], ""); err != nil {
			return nil, err
		}
		// YAML takes .nan and .inf; JSON takes neither.
		if _, err := json.Marshal(fm); err != nil {
			return nil, fmt.Errorf("frontmatter holds a value JSON cannot carry: %w", err)
		}
	}
	return fm, nil
}

// checkMapping walks the mappings of the frontmatter, those inside a sequence too:
// every key must read as the string written, as must the value of each string field
// and of each entry of metadata. path is the dotted name of n with a trailing dot,
// empty at the top; strValues is set inside metadata. Other fields may hold any YAML
// value.
func checkMapping(n *yaml.Node, path string, strValues bool) error {
	if n.Kind == yaml.SequenceNode {
		for i, item := range n.Content {
			if err := checkMapping(item, fmt.Sprintf("%s[%d].", strings.TrimSuffix(path, "."), i), false); err != nil {
				return err
			}
		}
		return nil
	}
	if n.Kind != yaml.MappingNode {
		return nil
	}
	for pair := range slices.Chunk(n.Content, 2) {
		k, v := pair[0], pair[1]
		name := path + k.Value
		if k.Value == "<<" && k.Style&quotedStyles == 0 {
			return fmt.Errorf("frontmatter %s is a YAML merge key; write the fields out", name)
		}
		if err := checkString(k, "key "+name); err != nil {
			return err
		}
		var err error
		switch {
		case strValues, path == "" && isStringField(k.Value):
			err = checkString(v, name)
		case path == "" && k.Value == "metadata":
			if v.Kind != yaml.MappingNode {
				return errors.New("frontmatter metadata must be a mapping of strings to strings")
			}
			err = checkMapping(v, name+".", true)
		default:
			err = checkMapping(v, name+".", false)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// checkMergeValues refuses a plain << in value position anywhere below n, path its
// name: YAML reads it as a merge key, and decoding drops it. Keys are checkMapping's.
func checkMergeValues(n *yaml.Node, path string) error {
	switch n.Kind {
	case yaml.ScalarNode:
		if n.ShortTag() == "!!merge" {
			return fmt.Errorf("frontmatter %s: the plain value %q is read as a YAML merge key and dropped; quote it", path, n.Value)
		}
	case yaml.MappingNode:
		for pair := range slices.Chunk(n.Content, 2) {
			name := pair[0].Value
			if path != "" {
				name = path + "." + name
			}
			if err := checkMergeValues(pair[1], name); err != nil {
				return err
			}
		}
	case yaml.SequenceNode:
		for i, item := range n.Content {
			if err := checkMergeValues(item, fmt.Sprintf("%s[%d]", path, i)); err != nil {
				return err
			}
		}
	case yaml.AliasNode, yaml.DocumentNode, yaml.StreamNode:
		// An alias's target is checked where it is anchored; the walk starts inside the document.
	}
	return nil
}

// checkString requires n, the key or value called label, to be a scalar that reads
// as the string written: quoted, an explicit !!str, or plain and not one YAML types
// as null, a boolean, a number, a timestamp or a merge key. A plain scalar must pass
// both this parser's resolution and yamlTyped, which also covers YAML 1.1 parsers.
func checkString(n *yaml.Node, label string) error {
	switch {
	case n.Kind != yaml.ScalarNode:
		return fmt.Errorf("frontmatter %s must be a string", label)
	case n.Style&yaml.TaggedStyle != 0:
		if n.Tag != "!!str" {
			return fmt.Errorf("frontmatter %s has the explicit tag %s, which turns it into something other than the string written; remove the tag", label, n.Tag)
		}
	case n.Style&quotedStyles == 0 && (n.ShortTag() != "!!str" || yamlTyped.MatchString(n.Value)):
		return fmt.Errorf("frontmatter %s: the plain value %q is read as a YAML boolean, number, date, null or merge key, not a string; quote it", label, n.Value)
	}
	return nil
}

// isDelim reports whether line, with its line ending, is a --- delimiter line.
func isDelim(line []byte) bool {
	return string(bytes.TrimRight(line, "\r\n")) == frontmatterDelim
}

const (
	skillFile = "SKILL.md"

	// The Agent Skills specification's length limits (https://agentskills.io/specification).
	maxNameLen          = 64
	maxDescriptionLen   = 1024
	maxCompatibilityLen = 500
)

// skillName is the Agent Skills name rule: lowercase letters, digits and single
// hyphens, none leading or trailing.
var skillName = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// validateSkill checks the skill in directory dir of fsys against the Agent Skills
// specification and tricorder's own rules: SKILL.md parses, name is dir and a valid
// skill name, description and compatibility are within their limits, and license is MIT.
func validateSkill(fsys fs.FS, dir string) error {
	data, err := fs.ReadFile(fsys, dir+"/"+skillFile)
	if err != nil {
		return fmt.Errorf("%s: no %s: %w", dir, skillFile, err)
	}
	fm, _, err := parseFrontmatter(data)
	if err != nil {
		return fmt.Errorf("%s/%s: %w", dir, skillFile, err)
	}
	if name, _ := fm["name"].(string); name != dir {
		return fmt.Errorf("%s/%s: name %q must equal its directory %q", dir, skillFile, name, dir)
	}
	if !skillName.MatchString(dir) || utf8.RuneCountInString(dir) > maxNameLen {
		return fmt.Errorf("%s: not a valid skill name; the Agent Skills naming rules allow 1 to %d lowercase letters, digits and single hyphens, none leading or trailing", dir, maxNameLen)
	}
	desc, _ := fm["description"].(string)
	if n := utf8.RuneCountInString(strings.TrimSpace(desc)); n < 1 || n > maxDescriptionLen {
		return fmt.Errorf("%s/%s: description must be 1 to %d characters", dir, skillFile, maxDescriptionLen)
	}
	if compat, ok := fm["compatibility"].(string); ok {
		if n := utf8.RuneCountInString(compat); n < 1 || n > maxCompatibilityLen {
			return fmt.Errorf("%s/%s: compatibility must be 1 to %d characters", dir, skillFile, maxCompatibilityLen)
		}
	}
	if license, _ := fm["license"].(string); license != "MIT" {
		return fmt.Errorf("%s/%s: license must be MIT, got %q", dir, skillFile, license)
	}
	return nil
}
