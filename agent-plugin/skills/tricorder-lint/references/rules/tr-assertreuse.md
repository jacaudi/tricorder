| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-assertreuse"></a>TR-assertreuse | reports a parent test's assert.New(t) or require.New(t) value used inside a t.Run subtest | samber/cc-skills-golang `testing SKILL.md:121`; go-standards §8.2; Phase 3 design §7.4 | tricorder `assertreuse` | ENFORCED | P3 |
