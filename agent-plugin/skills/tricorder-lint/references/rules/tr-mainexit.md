| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-mainexit"></a>TR-mainexit | reports a func main that exits more than once, or exits every cobra Execute error with the same code | U#exit-once; go-standards §6.3; D159; Phase 5 design §6.6 | tricorder `mainexit` | ENFORCED | P5 |
