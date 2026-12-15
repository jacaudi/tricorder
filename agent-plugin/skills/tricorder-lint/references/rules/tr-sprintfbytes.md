| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-sprintfbytes"></a>TR-sprintfbytes | suggests fmt.Appendf over []byte(fmt.Sprintf(...)) and append(b, fmt.Sprintf(...)...) | modern-go-guidelines Go 1.19; D7, D34, D141; design §6.10; Phase 4 design §7.1 | tricorder `sprintfbytes` | ENFORCED | P1 |
