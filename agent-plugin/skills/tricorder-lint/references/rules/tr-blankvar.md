| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-blankvar"></a>TR-blankvar | reports an interface assertion var _ I = v that builds a value, and a var _ = x, var _ T or _ = x placeholder that silences the compiler | U#verify-interface-compliance, Effective Go #blank_unused; D200; Phase 5c addendum §5.4 | tricorder `blankvar` | ENFORCED | P5 |
