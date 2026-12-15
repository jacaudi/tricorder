| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-printfstyle"></a>TR-printfstyle | reports '%s' or "%s" in a printf call where %q fits, a constant format held in a variable, and a printf call with nothing to format | GD#use-q, U#format-strings-outside-printf, GD#logging; D153, D191; Phase 5c addendum §5.1 | tricorder `printfstyle` | ENFORCED | P5 |
