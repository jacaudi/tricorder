## Appendix F: Table-Driven Tests

**Referenced by:** §8.1 (testing conventions)

This shows the table-driven test pattern for a `MergeConfigs` function: test cases as a slice of structs, iterated with `t.Run` for clear subtests.

```go
package config

import (
    "testing"
)

func TestMergeConfigs(t *testing.T) {
    tests := []struct {
        name     string
        base     map[string]string
        override map[string]string
        want     map[string]string
    }{
        {
            name:     "empty_base_and_override",
            base:     nil,
            override: nil,
            want:     map[string]string{},
        },
        {
            name:     "override_wins_on_conflict",
            base:     map[string]string{"key": "base"},
            override: map[string]string{"key": "override"},
            want:     map[string]string{"key": "override"},
        },
        {
            name:     "disjoint_keys_are_merged",
            base:     map[string]string{"a": "1"},
            override: map[string]string{"b": "2"},
            want:     map[string]string{"a": "1", "b": "2"},
        },
        {
            name:     "nil_override_preserves_base",
            base:     map[string]string{"key": "value"},
            override: nil,
            want:     map[string]string{"key": "value"},
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := MergeConfigs(tt.base, tt.override)
            if len(got) != len(tt.want) {
                t.Fatalf("MergeConfigs() returned %d entries, want %d", len(got), len(tt.want))
            }
            for k, want := range tt.want {
                if got[k] != want {
                    t.Errorf("MergeConfigs()[%q] = %q, want %q", k, got[k], want)
                }
            }
        })
    }
}
```

---

