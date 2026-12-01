package repo

import (
	"iter"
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
