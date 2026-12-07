| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-nogoinctor"></a>TR-nogoinctor | reports a goroutine started in a library constructor or Build method | go-standards §13, §5.2; design §6.8; commit f858dac (`context.AfterFunc` in a constructor is reported even when `stop` is kept, since `stop` does not wait for `f`: GD#goroutine-lifetimes, U#dont-fire-and-forget-goroutines; owner decision 2026-11-30) | tricorder `nogoinctor` | ENFORCED | P1 |
