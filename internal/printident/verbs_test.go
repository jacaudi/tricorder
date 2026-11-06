package printident

import (
	"slices"
	"testing"
)

func TestVerbs(t *testing.T) {
	tests := []struct {
		format string
		nargs  int
		want   []Verb
		wantOK bool
	}{
		{format: "", nargs: 0, wantOK: true},
		{format: "plain text", nargs: 0, wantOK: true},
		{format: "%d", nargs: 1, want: []Verb{{R: 'd', Arg: 0, End: 2}}, wantOK: true},
		{format: "100%%", nargs: 0, wantOK: true},
		{format: "%5%", nargs: 0, wantOK: true},
		{format: "%-+# 05.2f", nargs: 1, want: []Verb{{R: 'f', Arg: 0, End: 10, Sharp: true}}, wantOK: true},
		{format: "%*d", nargs: 2, want: []Verb{{R: 'd', Arg: 1, End: 3}}, wantOK: true},
		{format: "%.*f %w", nargs: 3, want: []Verb{{R: 'f', Arg: 1, End: 4}, {R: 'w', Arg: 2, End: 7}}, wantOK: true},
		{format: "%[2]d %[1]s", nargs: 2, want: []Verb{{R: 'd', Arg: 1, End: 5}, {R: 's', Arg: 0, End: 11}}, wantOK: true},
		{format: "%[2]*[1]d", nargs: 2, want: []Verb{{R: 'd', Arg: 0, End: 9}}, wantOK: true},
		{format: "%[1]d", nargs: 2, want: []Verb{{R: 'd', Arg: 0, End: 5}}, wantOK: true},
		{format: "%[1]d %v", nargs: 2, want: []Verb{{R: 'd', Arg: 0, End: 5}, {R: 'v', Arg: 1, End: 8}}, wantOK: true},
		{format: "é%w", nargs: 1, want: []Verb{{R: 'w', Arg: 0, End: 4}}, wantOK: true},
		{format: "%é", nargs: 1, want: []Verb{{R: 'é', Arg: 0, End: 3}}, wantOK: true},
		{format: "%d", nargs: 0},
		{format: "%d", nargs: 2},
		{format: "%*d", nargs: 1},
		{format: "%", nargs: 0},
		{format: "%-5", nargs: 1},
		{format: "%[0]d", nargs: 1},
		{format: "%[3]d", nargs: 2},
		{format: "%[x]d", nargs: 1},
		{format: "%[1d", nargs: 1},
		{format: "%[+1]d", nargs: 1},
	}
	for _, tt := range tests {
		got, ok := Verbs(tt.format, tt.nargs)
		if ok != tt.wantOK || !slices.Equal(got, tt.want) {
			t.Errorf("Verbs(%q, %d) = %v, %t; want %v, %t", tt.format, tt.nargs, got, ok, tt.want, tt.wantOK)
		}
	}
}
