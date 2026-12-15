| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-testpanic"></a>TR-testpanic | reports a panic in a test file outside functions that recover it | U#dont-panic; go-standards §8.1; D63, D88, D111; Phase 3 design §7.6; home-ops review 2026-11-28 §5 (forcetypeassert kept in tests for the same reason) | tricorder `testpanic` | ENFORCED | P3 |
