| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-boolassert"></a>TR-boolassert | reports a bool assertion whose argument hides the value that failed | CRC#useful-test-failures, GD#got-before-want, TC#got-before-want; go-standards §8.2; issue #4 (matryer/is#63 still open on 2026-11-29, so the `%` check stays; Equal, NotEqual and Contains advised for basic operands only: they compare with `reflect.DeepEqual`; a `!=` against a constant or nil hides nothing) | tricorder `boolassert` | ENFORCED | review adoptions (2026-11-29) |
