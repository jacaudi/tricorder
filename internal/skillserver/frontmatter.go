package skillserver

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"slices"

	"go.yaml.in/yaml/v3"
	sigsyaml "sigs.k8s.io/yaml"
)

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
//
// The catalog is the one validator of a skill: tricorder-mcp refuses to start on a
// skill that fails it, and internal/repo's tests build the catalog from skills.FS.
var yamlTyped = regexp.MustCompile(`(?i)^(?:|~|null|y|n|yes|no|true|false|on|off|` +
	`[-+]?(?:0x[0-9a-f_]+|0o[0-7_]+|0b[01_]+|\d[\d_]*\.?(?:e[-+]?\d+)?|(?:\d[\d_]*)?\.\d[\d_]*(?:e[-+]?\d+)?|\.(?:inf|nan))|` +
	`\d{4}-\d\d?-\d\d?(?:[t ]\d\d?:\d\d:\d\d\S*)?)$`)

const quotedStyles = yaml.DoubleQuotedStyle | yaml.SingleQuotedStyle | yaml.LiteralStyle | yaml.FoldedStyle

// parseFrontmatter returns the YAML frontmatter of a SKILL.md as the JSON-shaped
// map skills/list publishes, and the Markdown body after it. What a skill author wrote
// is what a host sees: it rejects a duplicate key, a merge key, and a key or a string
// field that YAML would coerce.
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
	var fm map[string]any
	if err := sigsyaml.UnmarshalStrict(block, &fm); err != nil {
		return nil, fmt.Errorf("parse frontmatter: %w", err)
	}
	// The JSON form has lost what YAML 1.1 coerced, so check the source.
	var doc yaml.Node
	if err := yaml.Unmarshal(block, &doc); err != nil {
		return nil, fmt.Errorf("parse frontmatter: %w", err)
	}
	if len(doc.Content) == 1 {
		if err := checkMapping(doc.Content[0], "", false); err != nil {
			return nil, err
		}
	}
	return fm, nil
}

// checkMapping walks the mappings of the frontmatter: every key must read as the
// string written, as must the value of each string field and of each entry of
// metadata. path is the dotted name of n, empty at the top; strValues is set inside
// metadata. Other fields may hold any YAML value.
func checkMapping(n *yaml.Node, path string, strValues bool) error {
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

// checkString requires n, the key or value called label, to be a scalar that reads
// as the string written: quoted, an explicit !!str, or plain and not one YAML types
// as null, a boolean, a number or a timestamp.
func checkString(n *yaml.Node, label string) error {
	switch {
	case n.Kind != yaml.ScalarNode:
		return fmt.Errorf("frontmatter %s must be a string", label)
	case n.Style&yaml.TaggedStyle != 0:
		if n.Tag != "!!str" {
			return fmt.Errorf("frontmatter %s has the explicit tag %s, which turns it into something other than the string written; remove the tag", label, n.Tag)
		}
	case n.Style&quotedStyles == 0 && yamlTyped.MatchString(n.Value):
		return fmt.Errorf("frontmatter %s: the plain value %q is read as a YAML boolean, number, date or null, not a string; quote it", label, n.Value)
	}
	return nil
}

// isDelim reports whether line, with its line ending, is a --- delimiter line.
func isDelim(line []byte) bool {
	return string(bytes.TrimRight(line, "\r\n")) == frontmatterDelim
}
