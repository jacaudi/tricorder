| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-fatalloop"></a>TR-fatalloop | reports t.Fatal, t.Fatalf or t.FailNow in a loop outside a t.Run subtest | TC#keep-going, GD#keep-going, GB#terror-vs-tfatal; go-standards §8.1; D69; Phase 3 design §7.5; D221; Phase 5dg addendum §5.3 | tricorder `fatalloop` | ENFORCED | P3 |
