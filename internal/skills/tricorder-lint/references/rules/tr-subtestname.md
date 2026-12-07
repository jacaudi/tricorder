| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-subtestname"></a>TR-subtestname | reports a t.Run or b.Run subtest name with a space, a slash or a non-printing character | GD#subtest-names, TC#choose-human-readable-subtest-names; D167, D228; Phase 5dg addendum §5.1; commit a03a82e (spaces-only fix, the one exception to D154) | tricorder `subtestname` | ENFORCED | P5 |
