| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-newval"></a>TR-newval | reports a variable declared only to take its address; use new(expr), &T{...} or new(T) | modern-go-guidelines Go 1.26; D143; design §6.7; Phase 4 design §7.3; EG#allocation_new, GB#vardeclzero (follow-up D2, D3); commit bf2c1f0 (no `new(T)` for a slice, map or chan `T`: `initstyle` reports it, and accepts `var x T; &x`) | tricorder `newval` | ENFORCED | P1 |
