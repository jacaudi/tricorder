| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-golife"></a>TR-golife | reports a go statement whose goroutine has no way to stop or be waited for | CRC#goroutine-lifetimes, GD#goroutine-lifetimes, U#dont-fire-and-forget-goroutines; go-standards §13; D153, D170; Phase 5 design §7.3 | tricorder `golife` | ENFORCED | P5 |
