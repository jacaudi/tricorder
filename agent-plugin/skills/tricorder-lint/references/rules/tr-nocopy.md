| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-nocopy"></a>TR-nocopy | reports a copy of a value, such as a bytes.Buffer or strings.Builder, whose methods use a pointer receiver | CRC#copying, GD#copying; D182; Phase 5 design §7.4; Phase 7 E5, E6 | tricorder `nocopy` | ENFORCED | P5 |
