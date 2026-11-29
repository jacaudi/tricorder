| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-boundarycopy"></a>TR-boundarycopy | reports a method that locks and returns a receiver slice or map field, or an exported method that stores a slice or map parameter in one; copy it | U#copy-slices-and-maps-at-boundaries; D153, D192; Phase 5c addendum §5.6 | tricorder `boundarycopy` | ENFORCED | P5 |
