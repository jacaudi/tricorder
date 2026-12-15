| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-gofatal"></a>TR-gofatal | reports t.Fatal or another test-stopping call inside a goroutine run by WaitGroup.Go, errgroup, time.AfterFunc or context.AfterFunc | GB#dont-call-tfatal-from-separate-goroutines; D170, D173; Phase 5 design §7.2; commit f858dac (`context.AfterFunc` added to `objident.Spawner`, owner decision 2026-11-30) | tricorder `gofatal` | ENFORCED | P5 |
