| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-sortedkeys"></a>TR-sortedkeys | reports a loop that collects map keys or values; use slices.Collect or slices.Sorted with maps.Keys or maps.Values | modern-go-guidelines Go 1.23; D132, D140; Phase 4 design §6.3; Phase 7 D5 (reported when slices or maps is shadowed, as modernize does) | tricorder `sortedkeys` | ENFORCED | P4 |
