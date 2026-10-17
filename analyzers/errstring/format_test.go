package errstring

import (
	"slices"
	"testing"
)

func TestScan(t *testing.T) {
	tests := []struct {
		format string
		nargs  int
		want   []verb
		wantOK bool
	}{
		{format: "", nargs: 0, wantOK: true},
		{format: "plain text", nargs: 0, wantOK: true},
		{format: "%d", nargs: 1, want: []verb{{r: 'd', arg: 0, end: 2}}, wantOK: true},
		{format: "100%%", nargs: 0, wantOK: true},
		{format: "%5%", nargs: 0, wantOK: true},
		{format: "%-+# 05.2f", nargs: 1, want: []verb{{r: 'f', arg: 0, end: 10}}, wantOK: true},
		{format: "%*d", nargs: 2, want: []verb{{r: 'd', arg: 1, end: 3}}, wantOK: true},
		{format: "%.*f %w", nargs: 3, want: []verb{{r: 'f', arg: 1, end: 4}, {r: 'w', arg: 2, end: 7}}, wantOK: true},
		{format: "%[2]d %[1]s", nargs: 2, want: []verb{{r: 'd', arg: 1, end: 5}, {r: 's', arg: 0, end: 11}}, wantOK: true},
		{format: "%[2]*[1]d", nargs: 2, want: []verb{{r: 'd', arg: 0, end: 9}}, wantOK: true},
		{format: "%[1]d", nargs: 2, want: []verb{{r: 'd', arg: 0, end: 5}}, wantOK: true},
		{format: "%[1]d %v", nargs: 2, want: []verb{{r: 'd', arg: 0, end: 5}, {r: 'v', arg: 1, end: 8}}, wantOK: true},
		{format: "é%w", nargs: 1, want: []verb{{r: 'w', arg: 0, end: 4}}, wantOK: true},
		{format: "%é", nargs: 1, want: []verb{{r: 'é', arg: 0, end: 3}}, wantOK: true},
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
		got, ok := scan(tt.format, tt.nargs)
		if ok != tt.wantOK || !slices.Equal(got, tt.want) {
			t.Errorf("scan(%q, %d) = %v, %t; want %v, %t", tt.format, tt.nargs, got, ok, tt.want, tt.wantOK)
		}
	}
}
