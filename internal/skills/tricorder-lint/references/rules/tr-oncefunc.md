| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-oncefunc"></a>TR-oncefunc | reports a sync.Once that only guards one function; use sync.OnceFunc, OnceValue or OnceValues | modern-go-guidelines Go 1.21; D132, D139; Phase 4 design §6.2; Phase 7 D5 (reported when sync is shadowed, as modernize does) | tricorder `oncefunc` | ENFORCED | P4 |
