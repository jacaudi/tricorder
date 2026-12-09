package skillserver

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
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
// The catalog is the one validator of a skill: tricorder mcp refuses to start on a
// skill that fails it, and internal/repo's tests build the catalog from skills.FS.
var yamlTyped = regexp.MustCompile(`(?i)^(?:|~|null|y|n|yes|no|true|false|on|off|` +
	`[-+]?(?:0x[0-9a-f_]+|0o[0-7_]+|0b[01_]+|\d[\d_]*\.?(?:e[-+]?\d+)?|(?:\d[\d_]*)?\.\d[\d_]*(?:e[-+]?\d+)?|\.(?:inf|nan))|` +
	`\d{4}-\d\d?-\d\d?(?:[t ]\d\d?:\d\d:\d\d\S*)?)$`)

const quotedStyles = yaml.DoubleQuotedStyle | yaml.SingleQuotedStyle | yaml.LiteralStyle | yaml.FoldedStyle

// parseFrontmatter returns the YAML frontmatter of a SKILL.md as the JSON-shaped
// map skills/list publishes, and the Markdown body after it. What a skill author wrote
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
	// Unmarshal, unlike Load, takes an empty block as no frontmatter.
	var doc yaml.Node
	if err := yaml.Unmarshal(block, &doc); err != nil {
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
			return nil, fmt.Errorf("frontmatter holds a value JSON cannot carry, and skills/list publishes JSON: %w", err)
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
