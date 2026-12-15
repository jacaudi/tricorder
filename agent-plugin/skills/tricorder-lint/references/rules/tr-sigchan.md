| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-sigchan"></a>TR-sigchan | reports a chan bool whose values are never read; use chan struct{}, close or a context.Context | Effective Go #channels; go-standards §13; Phase 5 design §7.5 | tricorder `sigchan` | ENFORCED | P5 |
