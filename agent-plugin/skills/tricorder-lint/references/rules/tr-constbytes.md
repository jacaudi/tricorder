| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-constbytes"></a>TR-constbytes | reports a []byte conversion of a constant string in a loop whose result escapes; convert it once before the loop | U#avoid-repeated-string-to-byte-conversions; D200; Phase 5c addendum §5.3 | tricorder `constbytes` | ENFORCED | P5 |
