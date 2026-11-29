| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-lockdefer"></a>TR-lockdefer | reports a sync lock still held at an exit; defer the unlock | U#defer-to-clean-up, Effective Go #defer; D180; Phase 5 design §7.1; Phase 7 E3, E4; issue #20 (a labeled unlock reached by goto, and an unlock or defer in a bare block, release the lock) | tricorder `lockdefer` | ENFORCED | P5 |
