| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-ifassign"></a>TR-ifassign | reports an if/else that assigns one variable in both branches, and an error variable declared just before the only if that uses it | U#unnecessary-else, U#reduce-scope-of-variables; D209, D220; Phase 5dg addendum §5.7 | tricorder `ifassign` | ENFORCED | P5 |
