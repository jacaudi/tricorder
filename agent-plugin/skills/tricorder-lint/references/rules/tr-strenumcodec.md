| ID | Rule | Source(s) | Enforced by | Status | Phase |
|---|---|---|---|---|---|
| <a id="tr-strenumcodec"></a>TR-strenumcodec | reports a string enum that declares MarshalJSON, UnmarshalJSON or a MarshalText without UnmarshalText | go-standards §4.3; D71, D92; Phase 3 design §5.3; issue #150 (MarshalText beside UnmarshalText is not reported: flag.TextVar takes its default as an encoding.TextMarshaler) | tricorder `strenumcodec` | ENFORCED | P3 |
