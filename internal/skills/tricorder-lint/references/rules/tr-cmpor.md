| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-cmpor"></a>TR-cmpor | reports a zero-value default written as an if statement; use cmp.Or | modern-go-guidelines Go 1.22; D132, D138; Phase 4 design §6.1; Phase 7 D5 (reported when cmp is shadowed, as modernize does) | tricorder `cmpor` | ENFORCED | P4 |
