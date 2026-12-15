| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-initstyle"></a>TR-initstyle | reports new([]T), new(T) or &T{} filled field by field, var x = v in a function, and x := T{} for a zero value | Effective Go #allocation_make, Effective Go #composite_literals, U#local-variable-declarations, GB#initialization, U#use-var-for-zero-value-structs, GB#declaring-variables-with-zero-values; D199; Phase 5c addendum §5.5 | tricorder `initstyle` | ENFORCED | P5 |
