package repo

import (
	"iter"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// markdownLines yields each line of markdown text, its newline kept, and whether the
// line is part of a fenced code block, the opening and closing fence lines included.
//
// The rule is CommonMark 0.31.2, 4.5 Fenced code blocks:
//   - a fence is a run of at least three backticks or at least three tildes, after
//     leading spaces;
//   - after a backtick fence the info string may not contain a backtick, else the line
//     opens nothing; a tilde fence's info string may;
//   - the block closes on a fence of the same character, at least as long as the
//     opening one, followed only by spaces or tabs (the line's newline aside); a
//     shorter run, the other character, or a run followed by text does not close it;
//   - an unclosed block runs to the end of text.
//
// Deviation: any number of leading spaces is accepted, where the spec allows up to
// three, because a fence inside a list item is indented by the item's content and
// these helpers do not parse lists.
func markdownLines(text string) iter.Seq2[string, bool] {
	return func(yield func(string, bool) bool) {
		var open string // the run of fence characters that opened the current block
		for line := range strings.Lines(text) {
			trimmed := strings.TrimLeft(line, " ")
			run := ""
			if trimmed != "" && (trimmed[0] == '`' || trimmed[0] == '~') {
				run = trimmed[:len(trimmed)-len(strings.TrimLeft(trimmed, trimmed[:1]))]
			}
			rest := trimmed[len(run):]
			fenced := open != ""
			switch {
			case len(run) < 3:
			case !fenced:
				if run[0] != '`' || !strings.Contains(rest, "`") {
					open, fenced = run, true
				}
			case run[0] == open[0] && len(run) >= len(open) && strings.Trim(rest, " \t\r\n") == "":
				open = ""
			}
			if !yield(line, fenced) {
				return
			}
		}
	}
}

func TestMarkdownLines(t *testing.T) {
	tests := []struct {
		name, text string
		want       []bool
	}{
		{"fence", "a\n```go\nb\n```\nc\n", []bool{false, true, true, true, false}},
		{"indented", "- a\n  ```sh\n  # b\n  ```\nc\n", []bool{false, true, true, true, false}},
		{"longer-fence", "````markdown\n```\n# b\n```\n````\nc\n", []bool{true, true, true, true, true, false}},
		{"backtick-info", "```foo```\n# b\n", []bool{false, false}},
		{"close-takes-only-spaces", "```\n``` go\n```\nc\n", []bool{true, true, true, false}},
		{"close-tab", "```\na\n```\t\nb\n", []bool{true, true, true, false}},
		{"tilde", "~~~\n```\n~~~\nc\n", []bool{true, true, true, false}},
		{"tilde-info-backtick", "~~~ `x`\nb\n~~~\n", []bool{true, true, true}},
		{"unclosed", "```\na\n", []bool{true, true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []bool
			for _, fenced := range markdownLines(tt.text) {
				got = append(got, fenced)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("markdownLines(%q) fenced = %v, want %v", tt.text, got, tt.want)
			}
		})
	}
}

// stripCodeSpans returns text with every code span, its backtick strings included,
// replaced by spaces, line endings kept, so byte offsets and line numbers still hold.
//
// The rule is CommonMark 0.31.2, 6.1 Code spans, and 2.4 Backslash escapes:
//   - a backtick string is a maximal run of backticks; a span begins at one and ends at
//     the next backtick string of the same length; a backtick string with no such
//     closer is literal text and scanning continues after it;
//   - outside a span, a backslash followed by an ASCII punctuation character escapes
//     it, so \` starts no span and \\ is an escaped backslash; inside a span a
//     backslash is literal.
func stripCodeSpans(text string) string {
	out := []byte(text)
	for i := 0; i < len(text); {
		switch {
		case text[i] == '\\' && i+1 < len(text) && isASCIIPunct(text[i+1]):
			i += 2
		case text[i] == '`':
			n := backtickRun(text, i)
			end := -1
			for j := i + n; j < len(text) && end < 0; {
				if text[j] != '`' {
					j++
					continue
				}
				m := backtickRun(text, j)
				if m == n {
					end = j + m
				}
				j += m
			}
			if end < 0 {
				i += n
				continue
			}
			for k := i; k < end; k++ {
				if out[k] != '\n' && out[k] != '\r' {
					out[k] = ' '
				}
			}
			i = end
		default:
			i++
		}
	}
	return string(out)
}

// backtickRun returns the length of the run of backticks of text at i.
func backtickRun(text string, i int) int {
	return len(text[i:]) - len(strings.TrimLeft(text[i:], "`"))
}

func isASCIIPunct(c byte) bool {
	return strings.IndexByte("!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~", c) >= 0
}

// inlineBlocks yields each run of lines of text outside code fences whose inline
// content a code span may cross, with the 1-based number of its first line, the lines
// joined with their newlines.
//
// The rule:
//   - a blank line (only spaces or tabs) or a fenced line ends the block and belongs
//     to none (CommonMark 0.31.2, 4.8 Paragraphs);
//   - a list item line (after any spaces: -, * or +, or 1 to 9 digits then . or ); then
//     a space, a tab or the end of the line) starts a new block (5.3 Lists: a list can
//     interrupt a paragraph);
//   - an ATX heading line (after any spaces: 1 to 6 # then a space, a tab or the end
//     of the line; 4.2 ATX headings) and a table row (after any spaces, starts with |;
//     GFM 0.29-gfm, 4.10 Tables extension, where every row's cells are parsed on
//     their own), a thematic break (3 or more -, * or _, optionally separated by spaces
//     or tabs; 4.1 Thematic breaks) and a setext heading underline (only = or only -;
//     4.3 Setext headings), each with optional trailing spaces or tabs, are each a
//     block of one line;
//   - every other line continues the current block.
//
// Simplification: block quotes, HTML blocks and indented code are not recognised.
func inlineBlocks(text string) iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		var block strings.Builder
		first, n := 0, 0
		flush := func() bool {
			if block.Len() == 0 {
				return true
			}
			s := block.String()
			block.Reset()
			return yield(first, s)
		}
		for line, fenced := range markdownLines(text) {
			n++
			trimmed := strings.TrimLeft(line, " ")
			single := isATXHeading(trimmed) || strings.HasPrefix(trimmed, "|") || isRule(trimmed)
			switch {
			case fenced || strings.Trim(line, " \t\r\n") == "":
				if !flush() {
					return
				}
				continue
			case single, isListItem(trimmed):
				if !flush() {
					return
				}
			}
			if block.Len() == 0 {
				first = n
			}
			block.WriteString(line)
			if single {
				if !flush() {
					return
				}
			}
		}
		flush()
	}
}

// markdownHeadings yields the 1-based line and the text of each heading of markdown
// text outside code fences, in document order, read from inlineBlocks' blocks:
//   - an ATX heading (CommonMark 0.31.2, 4.2 ATX headings) is a one-line block of at
//     most 3 leading spaces, 1 to 6 #, then a space, a tab or the end of the line; its
//     text is the rest, its leading and trailing spaces and tabs cut, without an
//     optional closing sequence: a run of # that is the whole text or follows a space
//     or tab (## A ## → A; ## A ## b → A ## b; # foo# → foo#);
//   - a setext heading (4.3 Setext headings) is a paragraph followed directly by an
//     underline, a line of at most 3 leading spaces, then only = or only -, then only
//     spaces or tabs. The paragraph is the block ending on the line above, whose first
//     line is no list item, ATX heading, table row, thematic break or underline, or
//     block quote (5.1 Block quotes, a > after the leading spaces). The heading's line
//     is the paragraph's first; its text is the paragraph's lines, each with leading
//     and trailing spaces and tabs cut, joined by "\n" (6.8 Soft line breaks).
//
// Simplifications:
//   - YAML front matter, a leading --- … --- block that GitHub renders as a table,
//     reads as a setext heading of its lines;
//   - list items' content is not parsed as blocks: a setext heading inside an item
//     (- Foo, then   ---) is missed, and a paragraph of an item's later block reads as
//     a top-level one (- item, a blank line,   text, then --- gives the heading text,
//     where GitHub ends the list and draws a thematic break);
//   - a tab before an underline counts as indentation of up to 3 (Foo, then a tab
//     and ---, gives the heading Foo, where GitHub reads the line as paragraph text);
//   - inlineBlocks' own simplifications (HTML blocks, indented code) apply.
func markdownHeadings(text string) iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		prev, prevFirst, prevPara := "", 0, false // the block before the current one
		for first, block := range inlineBlocks(text) {
			trimmed := strings.TrimLeft(block, " ")
			s := strings.Trim(trimmed, " \t\r\n")
			head, _, _ := strings.Cut(trimmed, "\n")
			para := !isListItem(head) && !isATXHeading(head) && !strings.HasPrefix(head, "|") && !isRule(head) && !strings.HasPrefix(head, ">")
			line, title, ok := first, "", false
			switch {
			case len(block)-len(trimmed) > 3:
			case isATXHeading(trimmed):
				title, ok = strings.Trim(strings.TrimLeft(s, "#"), " \t"), true
				if open := strings.TrimRight(title, "#"); open == "" || strings.HasSuffix(open, " ") || strings.HasSuffix(open, "\t") {
					title = strings.TrimRight(open, " \t")
				}
			case (strings.Trim(s, "=") == "" || strings.Trim(s, "-") == "") && prevPara && prevFirst+strings.Count(prev, "\n") == first:
				var lines []string
				for l := range strings.Lines(prev) {
					lines = append(lines, strings.Trim(l, " \t\r\n"))
				}
				line, title, ok = prevFirst, strings.Join(lines, "\n"), true
			}
			if ok && !yield(line, title) {
				return
			}
			prev, prevFirst, prevPara = block, first, para
		}
	}
}

// isListItem reports whether line, its leading spaces cut, starts a list item.
func isListItem(line string) bool {
	if line != "" && strings.IndexByte("-*+", line[0]) >= 0 {
		return endsMarker(line[1:])
	}
	digits := len(line) - len(strings.TrimLeft(line, "0123456789"))
	return digits >= 1 && digits <= 9 && digits < len(line) && (line[digits] == '.' || line[digits] == ')') && endsMarker(line[digits+1:])
}

// isRule reports whether line, its leading spaces cut, is a thematic break or a
// setext heading underline.
func isRule(line string) bool {
	s := strings.TrimRight(line, " \t\r\n")
	if strings.Trim(s, "=") == "" || strings.Trim(s, "-") == "" {
		return true
	}
	c := strings.ReplaceAll(strings.ReplaceAll(s, " ", ""), "\t", "")
	return len(c) >= 3 && strings.IndexByte("-*_", c[0]) >= 0 && strings.Trim(c, c[:1]) == ""
}

// isATXHeading reports whether line, its leading spaces cut, is an ATX heading.
func isATXHeading(line string) bool {
	hashes := len(line) - len(strings.TrimLeft(line, "#"))
	return hashes >= 1 && hashes <= 6 && endsMarker(line[hashes:])
}

// endsMarker reports whether rest, what follows a block marker, is empty or starts
// with a space, a tab or a line ending.
func endsMarker(rest string) bool {
	return rest == "" || strings.IndexByte(" \t\r\n", rest[0]) >= 0
}

func TestStripCodeSpans(t *testing.T) {
	tests := []struct{ name, text, want string }{
		{"span", "a `b` c", "a     c"},
		{"across-lines", "a `b\nc` d", "a   \n   d"},
		{"longer-run", "``a ` b`` c", strings.Repeat(" ", 10) + "c"},
		{"unclosed", "a ` b", "a ` b"},       // guard: passes against an identity stub
		{"unequal-runs", "``a` b", "``a` b"}, // guard: passes against an identity stub
		{"escaped", "\\`a` b", "\\`a` b"},    // guard: passes against an identity stub
		{"escaped-backslash", "\\\\`a`", `\\   `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stripCodeSpans(tt.text); got != tt.want {
				t.Errorf("stripCodeSpans(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}

// hasAnchor reports whether fragment, a link's #fragment without the #, lands on a
// place in markdown text as GitHub shows it; plain is whether the link asks for
// GitHub's source view (?plain=1). As the HTML Living Standard's "select the
// indicated part" does, the fragment is tried as written, then percent-decoded
// (url.PathUnescape; a fragment that does not unescape is tried only as written).
// It lands on:
//   - in the source view, a line anchor, L<n> or L<n>-L<m>: GitHub Docs, "Creating a
//     permanent link to a code snippet", Linking to Markdown, gives line links only
//     with ?plain=1, as the rendered view shows no line numbers;
//   - in the rendered view, a heading slug, or the id or name attribute of an HTML
//     start tag outside code fences and code spans, compared exactly;
//   - in either view, top in any ASCII case, the top of the document ("select the
//     indicated part").
func hasAnchor(text, fragment string, plain bool) bool {
	decoded, err := url.PathUnescape(fragment)
	if err != nil {
		decoded = fragment
	}
	var anchors []string // the rendered view's heading slugs, HTML ids and names
	if !plain {
		anchors = headingSlugs(text)
		for _, block := range inlineBlocks(text) {
			for _, tag := range htmlStartTag.FindAllString(stripCodeSpans(block), -1) {
				for _, m := range htmlIDAttr.FindAllStringSubmatch(tag, -1) {
					anchors = append(anchors, m[1]+m[2])
				}
			}
		}
	}
	for _, f := range []string{fragment, decoded} {
		if strings.EqualFold(f, "top") || slices.Contains(anchors, f) || plain && lineAnchor.MatchString(f) {
			return true
		}
	}
	return false
}

// lineAnchor matches the line anchors of GitHub's source view, L<n> and L<n>-L<m>.
var lineAnchor = regexp.MustCompile(`^L\d+(?:-L\d+)?$`)

// htmlStartTag matches an HTML start tag on one line, CommonMark 0.31.2, 6.6 Raw HTML.
var htmlStartTag = regexp.MustCompile(`<[A-Za-z][^>]*>`)

// htmlIDAttr matches an id or name attribute inside a start tag: group 1 is a
// double-quoted value, group 2 a single-quoted one; an unquoted value is not recognised.
var htmlIDAttr = regexp.MustCompile(`(?i)\s(?:id|name)\s*=\s*(?:"([^"]*)"|'([^']*)')`)

func TestHasAnchor(t *testing.T) {
	tests := []struct {
		name, text, fragment string
		plain, want          bool
	}{
		{"heading", "## Quick Start\n", "quick-start", false, true},
		{"repeated-heading", "## A\n## A\n", "a-1", false, true},
		{"html-id", "| <a id=\"tr-x\"></a> | y |\n", "tr-x", false, true},
		{"html-name", "<a name='n'></a>\n", "n", false, true},
		{"line", "x\n", "L12", true, true},
		{"line-range", "x\n", "L1-L3", true, true},
		{"renamed-heading", "## tricorder analyzers\n", "go-tricorder-analyzers", false, false},
		{"fenced-id", "```\n<a id=\"f\"></a>\n```\n", "f", false, false},
		{"code-span-id", "See `<a id=\"x\"></a>` here.\n", "x", false, false},
		{"case", "## A\n", "A", false, false},
		{"not-a-line", "x\n", "L", false, false},
		{"line-rendered", "x\n", "L12", false, false},
		{"heading-plain", "## A\n", "a", true, false},
		{"encoded", "## Café\n", "caf%C3%A9", false, true},
		{"bad-escape", "## A\n", "%zz", false, false},
		{"as-written-first", "<a id=\"a%20b\"></a>\n", "a%20b", false, true},
		{"top", "x\n", "Top", false, true},
		{"top-plain", "x\n", "top", true, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hasAnchor(tt.text, tt.fragment, tt.plain); got != tt.want {
				t.Errorf("hasAnchor(%q, %q, %t) = %t, want %t", tt.text, tt.fragment, tt.plain, got, tt.want)
			}
		})
	}
}
