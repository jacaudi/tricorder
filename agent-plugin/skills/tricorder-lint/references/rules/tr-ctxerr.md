| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-ctxerr"></a>TR-ctxerr | reports a function that takes a context.Context, returns no error, and hides a cancellation or failure | GD#returning-errors; go-standards §13; D153, D181; Phase 5 design §7.9; Phase 7 E8 | tricorder `ctxerr` | ENFORCED | P5 |
