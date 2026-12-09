package skillserver

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
	"testing/fstest"
)

// pdfSkill is the pdf-processing skill of the MCP Skills extension's "Example
// Message Flow", with the sizes and SHA-256 digests the specification publishes.
const (
	pdfSkillMD = "---\nname: pdf-processing\ndescription: Extract, fill, and assemble PDF documents\n---\n\n# PDF processing\n\nChoose the matching template from `templates/`.\n"
	invoiceMD  = "# Invoice\n\nCustomer:\nAmount:\n"
	purchaseMD = "# Purchase order\n\nSupplier:\nItems:\n"
)

func specFS() fstest.MapFS {
	return fstest.MapFS{
		"pdf-processing/SKILL.md":                    {Data: []byte(pdfSkillMD)},
		"pdf-processing/templates/invoice.md":        {Data: []byte(invoiceMD)},
		"pdf-processing/templates/purchase-order.md": {Data: []byte(purchaseMD)},
	}
}

func TestNewCatalogMatchesSpecExample(t *testing.T) {
	c, err := newCatalog(specFS())
	if err != nil {
		t.Fatalf("newCatalog: %v", err)
	}
	if len(c.skills) != 1 {
		t.Fatalf("got %d skills, want 1", len(c.skills))
	}
	got := c.skills[0]
	if want := "skill://pdf-processing/SKILL.md"; got.URI != want {
		t.Errorf("uri = %q, want %q", got.URI, want)
	}
	if got.Frontmatter["name"] != "pdf-processing" || got.Frontmatter["description"] != "Extract, fill, and assemble PDF documents" {
		t.Errorf("frontmatter = %v", got.Frontmatter)
	}
	want := []skillResource{
		{"skill://pdf-processing/SKILL.md", "sha256:99b737495721155ece826d57521e2d66141ebdc1344a400487481ea2642ab19e", 151},
		{"skill://pdf-processing/templates/invoice.md", "sha256:61f4ea6d2c75fde1b4977219e7e3107d491c3c26aefb6686e84d6281c088d9ee", 29},
		{"skill://pdf-processing/templates/purchase-order.md", "sha256:f2ff774b1737ff3dec81c47946f9976f18a1a9f69dda0a81f22eabd95173c158", 35},
	}
	if len(got.Resources) != len(want) {
		t.Fatalf("got %d resources, want %d: %v", len(got.Resources), len(want), got.Resources)
	}
	for i := range want {
		if got.Resources[i] != want[i] {
			t.Errorf("resources[%d] = %v, want %v", i, got.Resources[i], want[i])
		}
	}
}

func TestNewCatalogKeepsFrontmatterVerbatim(t *testing.T) {
	fsys := fstest.MapFS{"refunds/SKILL.md": {Data: []byte(`---
name: refunds
description: Process customer refund requests per company policy
license: Apache-2.0
allowed-tools: Bash(git:*) Read
metadata:
  io.modelcontextprotocol/reserved: kept
  version: "1.0"
---
body
`)}}
	c, err := newCatalog(fsys)
	if err != nil {
		t.Fatalf("newCatalog: %v", err)
	}
	fm := c.skills[0].Frontmatter
	if fm["license"] != "Apache-2.0" || fm["allowed-tools"] != "Bash(git:*) Read" {
		t.Errorf("frontmatter lost a field: %v", fm)
	}
	meta, ok := fm["metadata"].(map[string]any)
	if !ok || meta["io.modelcontextprotocol/reserved"] != "kept" || meta["version"] != "1.0" {
		t.Errorf("frontmatter metadata = %v", fm["metadata"])
	}
}

func TestNewCatalogRejects(t *testing.T) {
	skill := func(name, desc string) string {
		return "---\nname: " + name + "\ndescription: " + desc + "\n---\nbody\n"
	}
	long := strings.Repeat("a", 65)
	tests := []struct {
		name    string
		fsys    fstest.MapFS
		wantErr string
	}{
		{"no-skills-at-all", fstest.MapFS{}, "no skills"},
		{"directory-without-SKILL.md", fstest.MapFS{"a/readme.md": {Data: []byte("x")}}, "a: no SKILL.md"},
		{"name-differs-from-directory", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("b", "d"))}}, `name "b" must equal its directory "a"`},
		{"uppercase-name", fstest.MapFS{"Bad/SKILL.md": {Data: []byte(skill("Bad", "d"))}}, "Agent Skills naming rules"},
		{"consecutive-hyphens-in-name", fstest.MapFS{"a--b/SKILL.md": {Data: []byte(skill("a--b", "d"))}}, "Agent Skills naming rules"},
		{"name-over-64-characters", fstest.MapFS{long + "/SKILL.md": {Data: []byte(skill(long, "d"))}}, "Agent Skills naming rules"},
		{"description-over-1024-characters", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", strings.Repeat("d", 1025)))}}, "1 to 1024 characters"},
		{"missing-description", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\n---\n")}}, "description"},
		{"no-frontmatter", fstest.MapFS{"a/SKILL.md": {Data: []byte("# a\n")}}, "frontmatter"},
		{"unterminated-frontmatter", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\n")}}, "frontmatter"},
		{"duplicate-key", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\nname: a\ndescription: d\n---\n")}}, "a/SKILL.md"},
		{"invalid-YAML", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: [a\n---\n")}}, "a/SKILL.md"},
		// The Agent Skills specification defines these fields as strings, and metadata as a
		// map of strings to strings. A YAML parser would coerce each value below into a
		// boolean, a number or a string the author did not write; yes, on, NO and n only
		// under YAML 1.1, which a host's parser may speak.
		{"description-yes", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "yes"))}}, "quote it"},
		{"description-on", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "on"))}}, "quote it"},
		{"description-NO", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "NO"))}}, "quote it"},
		{"description-octal", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "0755"))}}, "quote it"},
		{"description-integer-beyond-float64", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "12345678901234567890"))}}, "quote it"},
		{"description-null", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "~"))}}, "quote it"},
		{"description-binary-tag", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "!!binary aGVsbG8="))}}, "explicit tag"},
		{"description-a-list", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\ndescription: [x]\n---\n")}}, "description must be a string"},
		{"name-n", fstest.MapFS{"n/SKILL.md": {Data: []byte(skill("n", "d"))}}, "quote it"},
		{"license-a-float", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\ndescription: d\nlicense: 1.0\n---\n")}}, "quote it"},
		{"metadata-not-a-mapping", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\ndescription: d\nmetadata: x\n---\n")}}, "metadata must be a mapping"},
		{"metadata-a-float", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\ndescription: d\nmetadata:\n  version: 1.0\n---\n")}}, "quote it"},
		{"metadata-a-boolean", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\ndescription: d\nmetadata:\n  draft: yes\n---\n")}}, "quote it"},
		{"metadata-a-nested-mapping", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\ndescription: d\nmetadata:\n  a:\n    b: c\n---\n")}}, "metadata.a must be a string"},
		{"metadata-key-n", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\ndescription: d\nmetadata:\n  n: x\n---\n")}}, "quote it"},
		{"top-level-key-yes", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\ndescription: d\nyes: x\n---\n")}}, "quote it"},
		{"top-level-key-n", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\ndescription: d\nn: x\n---\n")}}, "quote it"},
		{"missing-name", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\ndescription: d\n---\n")}}, `name "" must equal its directory "a"`},
		{"leading-hyphen-in-name", fstest.MapFS{"-a/SKILL.md": {Data: []byte(skill("-a", "d"))}}, "Agent Skills naming rules"},
		{"trailing-hyphen-in-name", fstest.MapFS{"a-/SKILL.md": {Data: []byte(skill("a-", "d"))}}, "Agent Skills naming rules"},
		{"empty-description", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\ndescription:\n---\n")}}, "quote it"},
		{"unquoted-colon-in-description", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "Does a thing: well."))}}, "parse frontmatter"},
		// Every relative link in SKILL.md must name a file of the same skill: a host that
		// follows it reads a skill:// resource, and only the skill's own files are served.
		{"broken-link", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "d") + "See [ref](references/gone.md).\n")}}, "link references/gone.md does not resolve"},
		{"link-above-the-skill", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "d") + "See [ref](../b/SKILL.md).\n")}, "b/SKILL.md": {Data: []byte(skill("b", "d"))}}, "link ../b/SKILL.md leaves the skill"},
		{"absolute-link", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "d") + "See [ref](/etc/hosts).\n")}}, "link /etc/hosts leaves the skill"},
		{"link-to-a-directory", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "d") + "See [refs](references/).\n")}, "a/references/x.md": {Data: []byte("x")}}, "link references/ does not resolve"},
		{"broken-link-with-a-title", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "d") + "See [ref](references/gone.md \"Title\").\n")}}, "link references/gone.md does not resolve"},
		{"broken-link-with-a-single-quoted-title", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "d") + "See [ref](references/gone.md 'Title').\n")}}, "link references/gone.md does not resolve"},
		{"broken-link-in-angle-brackets", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "d") + "See [ref](<references/gone.md>).\n")}}, "link references/gone.md does not resolve"},
		{"broken-reference-definition", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "d") + "See [ref][r].\n\n[r]: references/gone.md\n")}}, "link references/gone.md does not resolve"},
		{"broken-reference-definition-with-a-title", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "d") + "See [ref][r].\n\n[r]: <references/gone.md> \"Title\"\n")}}, "link references/gone.md does not resolve"},
		{"reference-definition-above-the-skill", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "d") + "See [ref][r].\n\n[r]: ../b/SKILL.md\n")}, "b/SKILL.md": {Data: []byte(skill("b", "d"))}}, "link ../b/SKILL.md leaves the skill"},
		// A code span or fence ends where its own delimiter does: a link after it is a link.
		{"broken-link-after-a-code-span", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "d") + "Run `x`, see [ref](references/gone.md).\n")}}, "link references/gone.md does not resolve"},
		{"broken-link-after-a-fenced-block", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "d") + "```\ncode\n```\nSee [ref](references/gone.md).\n")}}, "link references/gone.md does not resolve"},
		// A backtick fence's info string holds no backtick (CommonMark): a line that opens
		// with a one-line code span opens no block, so the link after it is still checked.
		{"broken-link-after-a-one-line-triple-backtick-span", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "d") + "```go run .``` builds it.\nSee [ref](references/gone.md).\n")}}, "link references/gone.md does not resolve"},
		// A fence left open would hide every link after it, so it is an error.
		{"unclosed-fence", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "d") + "```\nSee [ref](references/gone.md).\n")}}, "unclosed code fence"},
		{"broken-link-with-a-parenthesised-title", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "d") + "See [ref](references/gone.md (Title)).\n")}}, "link references/gone.md does not resolve"},
		// A merge key would let a mapping set a string field to a value YAML coerced.
		// The parser resolves these plain scalars to a timestamp, a merge key or an int that
		// yamlTyped does not spell out; checkString asks the parser's own resolution.
		{"license-a-short-timestamp", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\ndescription: d\nlicense: 2024-01-02 3:4:5\n---\n")}}, "quote it"},
		{"license-a-plain-merge-key", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\ndescription: d\nlicense: <<\n---\n")}}, "quote it"},
		{"license-a-signed-underscore-int", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\ndescription: d\nlicense: +_1\n---\n")}}, "quote it"},
		{"license-an-underscore-hex", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\ndescription: d\nlicense: 0_x1F\n---\n")}}, "quote it"},
		{"metadata-a-short-timestamp", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\ndescription: d\nmetadata:\n  k: 2024-01-02 3:4:5\n---\n")}}, "quote it"},
		{"metadata-a-plain-merge-key", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\ndescription: d\nmetadata:\n  k: <<\n---\n")}}, "quote it"},
		{"metadata-key-a-short-timestamp", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\ndescription: d\nmetadata:\n  2024-01-02 3:4:5: x\n---\n")}}, "quote it"},
		{"metadata-key-a-plain-merge-key", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\ndescription: d\nmetadata:\n  <<: x\n---\n")}}, "a/SKILL.md"},
		{"merge-key", fstest.MapFS{"a/SKILL.md": {Data: []byte("---\nname: a\ndescription: d\nbase: &b {license: yes}\n<<: *b\n---\n")}}, "merge key"},
		{"file-name-with-a-percent", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "d"))}, "a/100%.md": {Data: []byte("x")}}, "a/100%.md"},
		{"file-name-with-a-space", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "d"))}, "a/my file.md": {Data: []byte("x")}}, "a/my file.md"},
		{"file-name-with-a-hash", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "d"))}, "a/a#b.md": {Data: []byte("x")}}, "a/a#b.md"},
		{"file-name-with-a-non-ASCII-character", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "d"))}, "a/é.md": {Data: []byte("x")}}, "a/é.md"},
		{"file-name-with-a-question-mark", fstest.MapFS{"a/SKILL.md": {Data: []byte(skill("a", "d"))}, "a/what?.md": {Data: []byte("x")}}, "a/what?.md"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := newCatalog(tt.fsys); err == nil || !strings.Contains(err.Error(), tt.wantErr) { //nolint:tricorder // errstrcmp: the operator-facing message is under test
				t.Errorf("newCatalog error = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestNewCatalogAccepts(t *testing.T) {
	const head = "---\nname: a\ndescription: Does a thing. Use when asked.\n---\n"
	tests := []struct {
		name  string
		files map[string]string
	}{
		{"relative-and-external-links", map[string]string{
			"a/SKILL.md":        head + "See [ref](references/a.md#top), [up](#top), [web](https://x.test/y) and [mail](mailto:a@x.test).\n",
			"a/references/a.md": "a",
		}},
		{"link-with-a-title", map[string]string{
			"a/SKILL.md":        head + "See [ref](references/a.md \"Title\") and [again](<references/a.md> 'Title').\n",
			"a/references/a.md": "a",
		}},
		{"reference-style-link", map[string]string{
			"a/SKILL.md":        head + "See [ref][r].\n\n[r]: references/a.md \"Title\"\n[w]: https://x.test/y\n",
			"a/references/a.md": "a",
		}},
		// A footnote definition is no link reference definition.
		{"footnote-definition", map[string]string{"a/SKILL.md": head + "Text[^1].\n\n[^1]: see gone.md\n"}},
		// What a code fence or a code span holds is code, not links: Go indexing and a
		// call, or a generic instantiation and a call, read as a Markdown link.
		{"links-in-a-fenced-block", map[string]string{"a/SKILL.md": head + "```go\nx := m[k](arg)\ny := errors.AsType[T](err)\n[ref](references/gone.md)\n```\n"}},
		{"links-in-a-tilde-fence", map[string]string{"a/SKILL.md": head + "~~~\n[ref](references/gone.md)\n~~~\n"}},
		{"links-in-a-longer-fence", map[string]string{"a/SKILL.md": head + "````md\n```\n[ref](references/gone.md)\n```\n````\n"}},
		{"links-in-an-indented-fence", map[string]string{"a/SKILL.md": head + "- item\n  ```go\n  x := m[k](arg)\n  ```\n"}},
		{"links-in-code-spans", map[string]string{"a/SKILL.md": head + "Use `errors.AsType[T](err)` or ``m[k](a`b)`` here.\n"}},
		{"reference-definition-in-a-fence", map[string]string{"a/SKILL.md": head + "```\n[r]: references/gone.md\n```\n"}},
		// A reference definition is a whole line: a label, a colon, one target and an
		// optional title. Prose that opens with a bracketed label is no definition.
		{"bracketed-label-in-prose", map[string]string{"a/SKILL.md": head + "[WARNING]: do not edit the generated block.\n\n[1]: See the Go specification, section 6.\n"}},
		// The links checked are the body's: the frontmatter is YAML, not Markdown.
		{"bracketed-label-in-the-frontmatter", map[string]string{"a/SKILL.md": "---\nname: a\ndescription: |\n  [scope]: Go code only\n---\nbody\n"}},
		{"tilde-fence-info-with-backticks", map[string]string{"a/SKILL.md": head + "~~~ `x`\n[ref](references/gone.md)\n~~~\n"}},
		// Plain YAML scalars may span lines; a hand-written parser of single-line pairs refused this.
		{"multi-line-description", map[string]string{"a/SKILL.md": "---\nname: a\ndescription: d\n  continued\n---\n"}},
		{"crlf-frontmatter", map[string]string{"a/SKILL.md": "---\r\nname: a\r\ndescription: d\r\n---\r\nbody\r\n"}},
		{"frontmatter-after-a-byte-order-mark", map[string]string{"a/SKILL.md": "\xef\xbb\xbf---\nname: a\ndescription: d\n---\nbody\n"}},
		{"quoted-description-with-a-colon", map[string]string{"a/SKILL.md": "---\nname: a\ndescription: \"Does a thing: well.\"\n---\n"}},
		{"description-at-the-limit", map[string]string{"a/SKILL.md": "---\nname: a\ndescription: " + strings.Repeat("d", maxDescriptionLen) + "\n---\n"}},
		{"name-at-the-limit", map[string]string{strings.Repeat("a", maxNameLen) + "/SKILL.md": "---\nname: " + strings.Repeat("a", maxNameLen) + "\ndescription: d\n---\n"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsys := fstest.MapFS{}
			for name, body := range tt.files {
				fsys[name] = &fstest.MapFile{Data: []byte(body)}
			}
			if _, err := newCatalog(fsys); err != nil {
				t.Errorf("newCatalog: %v", err)
			}
		})
	}
}

// A skill may ship scripts. They are served and listed like any file, with the digest
// of their bytes and a MIME type that says what they are; a host runs one only with
// the user's approval (the extension's security rules), so the server only serves.
func TestNewCatalogServesScripts(t *testing.T) {
	fsys := fstest.MapFS{
		"a/SKILL.md":            {Data: []byte("---\nname: a\ndescription: d\n---\nRun `scripts/run.sh`.\n")},
		"a/scripts/run.sh":      {Data: []byte("#!/bin/sh\necho hi\n")},
		"a/scripts/run.ps1":     {Data: []byte("Write-Output hi\n")},
		"a/scripts/VERSION":     {Data: []byte("v1\n")},
		"a/references/guide.md": {Data: []byte("g")},
	}
	c, err := newCatalog(fsys)
	if err != nil {
		t.Fatalf("newCatalog: %v", err)
	}
	want := map[string]string{
		"skill://a/SKILL.md":            "text/markdown",
		"skill://a/references/guide.md": "text/markdown",
		"skill://a/scripts/VERSION":     "text/plain",
		"skill://a/scripts/run.ps1":     "text/plain",
		"skill://a/scripts/run.sh":      "text/x-shellscript",
	}
	listed := map[string]skillResource{}
	for _, r := range c.skills[0].Resources {
		listed[r.URI] = r
	}
	for uri, mime := range want {
		if got := c.files[uri].mimeType; got != mime {
			t.Errorf("%s mimeType = %q, want %q", uri, got, mime)
		}
		sum := sha256.Sum256(c.files[uri].data)
		if r, ok := listed[uri]; !ok || r.Digest != "sha256:"+hex.EncodeToString(sum[:]) || r.Size != int64(len(c.files[uri].data)) {
			t.Errorf("manifest entry for %s = %+v (listed %t), want its digest and size", uri, r, ok)
		}
	}
	if len(listed) != len(want) {
		t.Errorf("manifest lists %d files, want %d", len(listed), len(want))
	}
}

func TestNewCatalogEnforcesSkillLimits(t *testing.T) {
	head := []byte("---\nname: big\ndescription: d\n---\n")
	withFiles := func(n int) fstest.MapFS {
		fsys := fstest.MapFS{"big/SKILL.md": {Data: head}}
		for i := range n {
			fsys[fmt.Sprintf("big/f%04d", i)] = &fstest.MapFile{Data: []byte("x")}
		}
		return fsys
	}
	t.Run("over-512-resources", func(t *testing.T) {
		fsys := withFiles(maxResources)                                                                // plus SKILL.md is 513
		if _, err := newCatalog(fsys); err == nil || !strings.Contains(err.Error(), "513 resources") { //nolint:tricorder // errstrcmp: the operator-facing message is under test
			t.Errorf("error = %v, want one naming 513 resources", err)
		}
	})
	t.Run("exactly-512-resources", func(t *testing.T) {
		if _, err := newCatalog(withFiles(maxResources - 1)); err != nil {
			t.Errorf("newCatalog: %v", err)
		}
	})
	t.Run("over-16-MiB", func(t *testing.T) {
		fsys := fstest.MapFS{
			"big/SKILL.md": {Data: head},
			"big/blob":     {Data: make([]byte, maxSkillBytes-int64(len(head))+1)},
		}
		if _, err := newCatalog(fsys); err == nil || !strings.Contains(err.Error(), "16777217 bytes") { //nolint:tricorder // errstrcmp: the operator-facing message is under test
			t.Errorf("error = %v, want one naming 16777217 bytes", err)
		}
	})
	t.Run("exactly-16-MiB", func(t *testing.T) {
		fsys := fstest.MapFS{
			"big/SKILL.md": {Data: head},
			"big/blob":     {Data: make([]byte, maxSkillBytes-int64(len(head)))},
		}
		if _, err := newCatalog(fsys); err != nil {
			t.Errorf("newCatalog: %v", err)
		}
	})
}

// Quoting is how an author says a value is a string, and the published frontmatter
// carries exactly what was written.
func TestNewCatalogKeepsQuotedLookalikes(t *testing.T) {
	fsys := fstest.MapFS{"a/SKILL.md": {Data: []byte(`---
name: a
description: "yes"
license: '0755'
compatibility: !!str 1.0
metadata:
  version: "1.0"
  "n": 'no'
  count: "3"
---
`)}}
	c, err := newCatalog(fsys)
	if err != nil {
		t.Fatalf("newCatalog: %v", err)
	}
	fm := c.skills[0].Frontmatter
	meta, _ := fm["metadata"].(map[string]any)
	topOK := fm["description"] == "yes" && fm["license"] == "0755" && fm["compatibility"] == "1.0"
	metaOK := meta["version"] == "1.0" && meta["n"] == "no" && meta["count"] == "3"
	if !topOK || !metaOK {
		t.Errorf("frontmatter = %v, want every value as the string written", fm)
	}
}

// A file name that does not make a plain skill:// URI is an error from New. The SDK
// panics on a resource URI that is not a valid URL, so one such file in a skill must
// not reach it.
func TestNewReturnsAnErrorForAFileNameThatIsNoURI(t *testing.T) {
	for _, name := range []string{"100%.md", "my file.md", "a#b.md", "what?.md", "bad%zz"} {
		t.Run(name, func(t *testing.T) {
			fsys := fstest.MapFS{
				"a/SKILL.md": {Data: []byte("---\nname: a\ndescription: d\n---\n")},
				"a/" + name:  {Data: []byte("x")},
			}
			if _, err := New(fsys, "v0", nil); err == nil || !strings.Contains(err.Error(), "a/"+name) { //nolint:tricorder // errstrcmp: the operator-facing message must name the file to rename
				t.Errorf("New error = %v, want one naming a/%s", err, name)
			}
		})
	}
}
