| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-ptrstringer"></a>TR-ptrstringer | reports a value printed with a String or Error method declared only on its pointer type, which fmt then skips; pass a pointer | Effective Go #printing; D200; Phase 5c addendum §5.2 | tricorder `ptrstringer` | ENFORCED | P5 |
