| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-cobractx"></a>TR-cobractx | reports a cobra handler that calls context.Background or context.TODO instead of cmd.Context() | GD#contexts, GB#complex-command-line-interfaces; go-standards §6; Phase 3 design §6.5 | tricorder `cobractx` | ENFORCED | P3 |
