| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-nolintdupl"></a>TR-nolintdupl | reports a //nolint:dupl off the line before package, or whose reason names no twin file | go-standards §8.5 (twins by design); commit f858dac (the twin pattern from the nextdns v1.0.0 build: one `//nolint:dupl` on the line before `package`, naming the twin and its twin-lock test, or saying the shapes match by coincidence) | tricorder `nolintdupl` | ENFORCED | review adoptions (2026-11-29) |
