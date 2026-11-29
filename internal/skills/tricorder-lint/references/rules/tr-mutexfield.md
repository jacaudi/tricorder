| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-mutexfield"></a>TR-mutexfield | reports a named struct field of type *sync.Mutex or *sync.RWMutex; use a value mutex | U#zero-value-mutexes-are-valid; Phase 5 design §7.7 | tricorder `mutexfield` | ENFORCED | P5 |
