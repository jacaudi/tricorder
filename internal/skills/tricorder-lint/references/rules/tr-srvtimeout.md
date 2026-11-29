| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-srvtimeout"></a>TR-srvtimeout | reports an http.Server literal that does not set all four timeouts, or sets one to zero or less | go-standards §13.1; D83; Phase 3 design §5.4 | tricorder `srvtimeout` | ENFORCED | P3 |
