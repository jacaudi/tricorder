| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-testrelpath"></a>TR-testrelpath | reports a test that writes to a constant relative path outside testdata instead of a t.TempDir() directory | go-standards §8.1; Phase 3 design §7.3 | tricorder `testrelpath` | ENFORCED | P3 |
