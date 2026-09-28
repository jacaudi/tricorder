package up123

import (
	"errors"
	"testing"
)

var errNegative = errors.New("negative")

func half(n int) (int, error) {
	if n < 0 {
		return 0, errNegative
	}
	return n / 2, nil
}

func TestHalf(t *testing.T) {
	tests := []struct {
		name     string
		give     int
		wantErr  bool
		wantZero bool                        // UP-123: second branching bool
		check    func(t *testing.T, got int) // UP-123: func-typed field
	}{
		{name: "negative", give: -1, wantErr: true},
		{name: "zero", give: 0, wantZero: true},
		{name: "four", give: 4, check: func(t *testing.T, got int) {
			t.Helper()
			if got != 2 {
				t.Errorf("half(4) = %d, want 2", got)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := half(tt.give)
			if tt.wantErr {
				if err == nil {
					t.Errorf("half(%d) error = nil, want error", tt.give)
				}
				return
			}
			if err != nil {
				t.Fatalf("half(%d) error = %v", tt.give, err)
			}
			if tt.wantZero {
				if got != 0 {
					t.Errorf("half(%d) = %d, want 0", tt.give, got)
				}
				return
			}
			tt.check(t, got)
		})
	}
}
