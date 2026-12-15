| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-tlsfloor"></a>TR-tlsfloor | reports a tls.Config whose MinVersion is missing or below TLS 1.3 | go-standards §15.1; D22; design §6.5; home-ops review 2026-11-28 §5 (a TLS 1.2 floor not taken) | tricorder `tlsfloor` | ENFORCED | P1 |
