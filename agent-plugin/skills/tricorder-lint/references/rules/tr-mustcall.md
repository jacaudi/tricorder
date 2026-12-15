| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-mustcall"></a>TR-mustcall | reports a Must* call or a constant regexp compile inside a function body, or a package-level Must* that reads files | GD#must-functions; go-standards §4.5, §5.4; Uber "Avoid init()"; D155, D156, D173, D178; Phase 5 design §6.5; D186; Phase 5a.1 addendum §4.1; Phase 7 D8 | tricorder `mustcall` | ENFORCED | P5 |
