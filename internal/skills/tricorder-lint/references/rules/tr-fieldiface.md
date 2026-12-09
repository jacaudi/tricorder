| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-fieldiface"></a>TR-fieldiface | reports an exported field of an exported struct type whose type is an unexported interface of the same package | go-standards §12 (carve-out), §1; GD#interfaces, GB#interface-ownership-and-visibility; Go spec, Exported identifiers (a field name is an exported identifier); `net/http` `Client.Jar CookieJar`; issue #160 (iface `unexported` v1.5.3 checks `FuncDecl` signatures only; 0 reports on std and on tricorder) | tricorder `fieldiface` | ENFORCED | v1.0.0 |
