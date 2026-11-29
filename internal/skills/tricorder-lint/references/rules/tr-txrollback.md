| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-txrollback"></a>TR-txrollback | reports a transaction from Begin that an exit leaves neither committed nor rolled back | go-standards §10 (Databases); `database/sql` Tx doc; samber/cc-skills-golang `golang-database SKILL.md:45`; issue #9 (owner decision 2026-11-29: structural Begin* scope) | tricorder `txrollback` | ENFORCED | review adoptions (2026-11-29) |
