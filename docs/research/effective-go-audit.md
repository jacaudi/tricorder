> **Provenance:** full Effective Go audit (131 practices) vs go-standards, design @ 86fb148, and lint configs; 2026-09-27. Scratchpad paths were throwaway.

## Effective Go audit against go-standards, the design, and our lint configs

I read Effective Go (EG) from a fresh fetch of go.dev/doc/effective_go. The saved copy in `docs/research/sources/effective_go.md` is current: it already has the Go 1.26 `new(expr)` note and the Go 1.22 loop-variable note. The page's own caveat (eg.html:467-470): *"written for Go's release in 2009 and is not actively updated… does not cover significant changes to the language (generics), ecosystem (modules), or libraries."*

**How I checked.** golangci-lint 2.13.2 on go1.27.1, run on a fixture module containing EG's own snippets:
- **[M]** is the merged config: baseline + fleet floor + the design §8 additions, with D26 applied.
- **[C]** is [M] plus candidate linters. It flagged the same things [M] did, plus the items marked [C].
- **[∅]** means neither config flagged it.
- The critical-thinking tool was not used; I reasoned directly.

Scratchpad: `/tmp/claude-501/-tmp-spike-go-lint/22482401-cfad-4f66-bc41-bf9df9229df1/scratchpad/eg/`
- `merged.golangci.yml` and `candidates.golangci.yml`; both pass `config verify`.
- `merged.out` and `cand.out`: the raw run output.
- `fx/`: the fixture module (`egfx/`, `cmd/web/`, `closep/`, `probe2/`, `gen/`, and the package-name probe dirs).
- `secret/main.go`: the Secret leak probe.
- `gf/a.go`: the gofmt probe.
- `eg.txt`: the fetched EG text.

### 1) Counts (131 practices)

| Class | Count |
|---|---|
| ENFORCED (incl. planned tricorder analyzers) | 40 |
| ENFORCEABLE-NOT-ENABLED | 11 |
| GAP | 12 |
| IN-STANDARDS-ONLY | 9 |
| NOT-STATIC | 39 |
| CONFLICT | 12 |
| OUTDATED (primary class) | 8 |

17 items are outdated in total; 9 of them also sit in another class (§4).

### 2) CONFLICT (most important first)

| # | EG says | Standards / design says | Pros / cons | Recommendation |
|---|---|---|---|---|
| 1 | **#init**: "a common use of `init` functions is to verify or repair correctness of the program state". **#panic**: "if the library truly cannot set itself up, it might be reasonable to panic" (inside `init`) | D26: "No `init()` functions … `gochecknoinits` on everywhere", one plugin exception. [M] fires at `initmeth.go:16` and `cmd/web/main.go:29` | EG: ordering is guaranteed and nobody forgets to call it. Against: side effects on import, runs inside tests, reads env vars, and hides failures. Uber (U#avoid-init) agrees with D26. revive `deep-exit` exempts `init` (`deep_exit.go:89`), so `log.Fatal` inside `init` is caught only by gochecknoinits | **Keep D26.** Map EG's uses: validate in `run()`/main (§15.3), pure `var x = f()` for tables, flags through Cobra |
| 2 | **#printing**: `%#v` prints "the value in full Go syntax"; `String` is used only "when it wants a string" | §15.2 `Secret` "Prevent accidental secret exposure in logs, JSON, and fmt output" | **The standard is wrong. Verified by running it:** `%#v` prints `"hunter2"`, and `%d` prints `%!d(main.Secret=hunter2)`. When a Secret sits in an unexported struct field, it leaks under `%v`, `%+v` and slog (`cfg="{… password:hunter2 …}"`). Adding `GoString` + `Format` fixed the direct and exported-field cases. Unexported fields still leak, because fmt can't call methods on them | **Fix §15.2:** add `GoString()` and `Format(fmt.State, rune)`, and a rule that a struct holding an unexported `Secret` must implement `String`/`LogValue`. GAP analyzer for that last case |
| 3 | **#generality**: "the constructor should return an interface value rather than the implementing type" (`crc32.NewIEEE`) | §12 "Accept interfaces, return structs" and "Do not export an interface if only one implementation exists". Linters: ireturn, iface `opaque` | Verified: returning an **own** interface is flagged by both ireturn and iface opaque (`ifaces.go:44`). Returning a **stdlib** interface (`hash.Hash32`) with an unexported implementation passes both (`gen/a.go`, `ifaces.go:32`), because of ireturn `allow: [stdlib]`. EG's point: algorithms become swappable. Against: new methods can't be added, and callers lose concrete behavior (CRC#interfaces) | **Keep §12,** but write the carve-out the config already allows: "returning a stdlib interface (hash, cipher, io) from a constructor is fine" |
| 4 | **#recover**: `safelyDo` "shut down a failing goroutine inside a server without killing the other executing goroutines" | D20: "no blanket `recover()`". No linter checks this: `SafelyDo` is [∅] at `conc.go:87` | GB#program-checks-and-panics: "resist the temptation to recover panics… net/http… historical mistake". net/http itself recovers handler panics (`go doc net/http.Handler`). EG's point: availability. Against: corrupted state and held locks | **Keep D20** and put it in go-standards text. Allow only (a) turning a panic into an error inside a package (EG's regexp pattern) and (b) log-then-re-panic or exit. GAP analyzer: a `recover()` whose result is only logged |
| 5 | **#defer**: canonical `defer f.Close()` | errcheck (floor): [M] flags `functions.go:77` | Close errors matter for writes, not for reads. If `check-blank` is turned on (ENE #1), `defer func(){ _ = f.Close() }()` is flagged too (`closep/a.go:15` [C]) | Keep errcheck. Document two idioms: `defer func(){ err = errors.Join(err, f.Close()) }()` for writes (silent under both configs), and `//nolint:errcheck // read-only` for reads |
| 6 | **#constants**: `_ = iota; KB ByteSize = 1 << (10 * iota)` | Baseline `iotamixing` flags it ([M] `initmeth.go:33`) | iota-mixing only recognizes a bare `iota` ident (`analyzer.go:93`). A computed iota counts as a "non-iota r-val", so this is a false positive on EG's idiom | Write it as `KB ByteSize = 1 << (10 * (iota + 1))` with no `_` line (no bare iota, so it passes; this is the D30 form), or turn iotamixing off. Put the idiom in §4.2 |
| 7 | **#recover**: `err = e.(Error) // Will re-panic if not a parse error` | forcetypeassert (design §8): [M] flags `conc.go:119` | EG itself notes the re-panic "changes the panic value" | Keep forcetypeassert. Standard idiom: `pe, ok := e.(Error); if !ok { panic(e) }`, which also keeps the original panic value |
| 8 | **#variables**: `var home = os.Getenv("HOME")` at package level | gochecknoglobals ([M] `initmeth.go:11-13`), §5.4 no singletons, D13 Viper | EG: simple. Against: 12-factor says validate at startup (§15.3) | Keep ours |
| 9 | **#commentary**: block comments "useful … to disable large swaths of code" | gocritic `commentedOutCode` (enable-all) flags `/* */` and `//` code ([M] `comments.go:6,12`) | Dead code belongs in git history | Keep the linter; note it in RULES.md as a deliberate deviation from EG |
| 10 | **#embedding**: `Job{Command; *log.Logger}` | §7: loggers passed explicitly, slog, library code logs below Info | Example-level only | Keep §7. `depguard log$` would catch the import (ENE #4) |
| 11 | **#blank_implements**: `var _ I = (*T)(nil)` "only when there are no static conversions… rare"; "Don't do this for every type" | D31: "allowed, not required" | Weak. gochecknoglobals doesn't flag `var _` (`ifaces.go:69` [∅]) | Keep D31. Optionally add EG's "only when nothing else checks it" to go-standards |
| 12 | **#panic** (library): "real library functions should avoid `panic`" | go-standards has no panic rule at all (grep found none); D26 removes the "panic in init" escape | Not a contradiction but a hole | Add a §4.4 line "no panic in library code except `Must*`" plus the GAP analyzer below |

**Candidates I checked that are not conflicts with ours:**
- **Named results / naked returns.** EG endorses both. Neither standards nor design say anything, and nothing enforces them. `nakedret` at its default of 30 lines flags long functions but not EG's `ReadFull` (see ENE #2).
- **`new` vs `&T{}`, keyed literals.** EG calls `new(File)` and `&File{}` equivalent, and design §5 doesn't enforce either. EG's positional literal of a local type (`&File{fd,…}`) passes vet `composites`, consistent with D31. EG documents `new(expr)`, which matches `newval`.
- **Getters.** EG's `Owner`/`SetOwner` sits fine with §5.1's `WithFoo` (§5.1 is about options only). It is just a GAP.
- **Embedding vs Uber's "avoid embedding in public structs".** Ours is silent and no linter checks it. `embeddedstructfieldcheck` only checks field order. **This needs your decision.**
- **"Share memory by communicating" vs §13 errgroup.** No real conflict. EG itself says "This approach can be taken too far" and allows a mutex, and errgroup is structured communication.
- **Line length.** EG ("no line length limit") and design §5 (`lll` stays off) agree.

### 3a) ENFORCEABLE-NOT-ENABLED (ranked by value)

| # | Practice | EG anchor | Linter + setting | Evidence |
|---|---|---|---|---|
| 1 | Never discard errors with `_` | #blank_assign | errcheck `check-blank: true` | [C] `ifaces.go:48` `fi, _ := os.Stat`. Side effect: CONFLICT #5 |
| 2 | Naked returns only in short functions | #named-results | `nakedret` (default 30 lines). Do **not** use revive `bare-return`: it also flags EG's `ReadFull` (`functions.go:31`) | [C] `functions.go:68` "34 lines"; `ReadFull` is silent |
| 3 | Use `runtime.GOMAXPROCS(0)`, not `NumCPU` | #parallel | forbidigo `^runtime\.NumCPU$` | [C] `conc.go:42`. Stronger since Go 1.25's container-aware default (`go doc runtime.GOMAXPROCS`) |
| 4 | Use log/slog, not `log` (§7; EG uses `log` everywhere) | #web_server, #recover | depguard `pkg: log$` | [C] 4 files, including `cmd/web/main.go:7` |
| 5 | No `else` after break/continue/goto (floor `indent-error-flow` covers only `return`) | #if | revive `superfluous-else` | [C] `control.go:20,33` |
| 6 | Replace `os.IsNotExist` etc. with `errors.Is(err, fs.ErrNotExist)` | #blank_assign | forbidigo `^os\.Is(NotExist\|Exist\|Permission\|Timeout)$` | [C] `ifaces.go:54`. The os doc says it "predates errors.Is" |
| 7 | Name same-type results as documentation | #named-results | revive `confusing-results` (narrower than gocritic `unnamedResult`, which the baseline disables) | [C] `functions.go:13` |
| 8 | `recover` only works directly in a deferred function | #recover | revive `defer` | [C] `conc.go:126` |
| 9 | Package name = directory base name | #package-names | revive `package-directory-mismatch` | [C] `dirname/a.go:2` |
| 10 | Blank imports only in main/tests, or with a justifying comment | #blank_import | revive `blank-imports` | [C] `probe2/a.go:7,8`; the commented one is silent. gosec G108 already fires for pprof ([M] `ifaces.go:15`) |
| 11 | Explicit mux, not `DefaultServeMux` | #interface_methods, #web_server | forbidigo `^http\.(Handle\|HandleFunc)$` | [C] `cmd/web/main.go:17` |

### 3b) GAP (ranked by value; nothing fired under either config)

| # | Practice | EG anchor | Analyzer sketch | Evidence |
|---|---|---|---|---|
| 1 | Getters without `Get` | #Getters | Method `^Get[A-Z]`, 0 params, ≥1 result, not an HTTP handler | `names.go:12`. revive `get-return` checks the opposite (`get_return.go:12`) |
| 2 | Canonical names only with canonical signatures (Read/Write/Close/Flush/String); `String`, not `ToString` | #interface-names | Name→signature table plus a `ToString` ban | `names.go:21,27,30`. vet `stdmethods` covers 19 names, none of these (`stdmethods.go:46-70`) |
| 3 | Error struct with an `error` field but no `Unwrap() error` | #errors | Type implements `error`, has an `error` field, lacks `Unwrap` | `conc.go:45` |
| 4 | Library code avoids `panic` | #panic | `panic(` in non-main, non-test code, outside `Must*` and panic-to-error functions | `conc.go:83` |
| 5 | Unexported `Secret` field in a struct without `String`/`LogValue` | #printing / §15.2 | Field-type check | `secret/main.go` run |
| 6 | Value receiver for `String` when T values are printed | #printing | `String`/`Error` on `*T` while a `T` value reaches fmt | `probe2/a.go:14,17` |
| 7 | `Lock()` without `defer Unlock()` | #defer | Same-function pairing | `functions.go:104` |
| 8 | Debug placeholders `var _ = pkg.X`, `var _ pkg.T`, `_ = v` | #blank_unused | Blank var whose value is an imported selector, not an interface check | `ifaces.go:60-61` |
| 9 | Composite literal instead of `new` + field assignments | #composite_literals | `x := new(T)` followed by ≥2 `x.f =` | `data.go:21` |
| 10 | `slices.Reverse` / `slices.Min` loops (already a GAP in coverage.md) | #for, #printing | Loop shape match | `control.go:75`, `data.go:82` |
| 11 | Sole exported type `T` with `NewT` → `New` | #package-names | Package-level scan | `names.go:39` |
| 12 | `chan bool` used only as a signal → `chan struct{}`/close or ctx | #channels | Sent values are constant, receives are discarded | `probe2/a.go:20` |

Lower value: one-method interface not named `-er` (`names.go:33`); `new()` of a slice/map/chan type (`data.go:36`, only QF1011 fired); fire-and-forget `go` (low confidence; goleak §8.6 covers it at runtime).

### 4) OUTDATED (verified)

1. `interface{}` / `...interface{}` → `any`. Go 1.18 release notes: "any is an alias for the empty interface". Enforced by modernize `any` and revive `use-any` (`data.go:93`).
2. "You can't actually write a function in Go where the type T is determined by the caller" → generics (1.18 release notes, "Generics").
3. Hand-written `Min` and `int(^uint(0) >> 1)` → builtin `min` (1.21 release notes), `slices.Min` (`api/go1.21.txt`), `math.MaxInt` (`api/go1.17.txt`). gocritic `builtinShadow` flags EG's `min :=` (`data.go:83`).
4. Parallel-assignment reverse loop → `slices.Reverse` (`go1.21.txt`). GAP.
5. `sort.Sort` / `sort.IntSlice(s).Sort()` → `slices.Sort`/`SortFunc` (`go1.21.txt`; `go doc sort.Sort`: "newer slices.SortFunc… more ergonomic and runs faster"). revive `use-slices-sort` flags `sort.Sort` (`data.go:123`) but not the `IntSlice` conversion (`data.go:137`).
6. C-style counted loops → range over int (1.22 release notes); modernize `rangeint` fires. EG already carries the 1.22 loop-variable note.
7. Error inspection by `err.(*os.PathError)` and `==` → `errors.Is`/`errors.As` (`go1.13.txt`) and `errors.AsType` (`go1.26.txt`). errorlint fires (`conc.go:62`).
8. `os.IsNotExist` → `errors.Is(err, fs.ErrNotExist)` (`fs.ErrNotExist` is in `go1.16.txt`). ENE #6.
9. `PathError` with no `Unwrap` → the Unwrap convention (`go1.13.txt`). GAP #3.
10. The manual read loop in `Contents` → `os.ReadFile` (`go1.16.txt`).
11. The `log` package → `log/slog` (`go1.21.txt`, §7).
12. "GOMAXPROCS … defaults to the value of runtime.NumCPU" → container-aware default (1.25 release notes, "Container-aware GOMAXPROCS").
13. `quit chan bool` shutdown → `context` (`go1.7.txt`, §13).
14. `str +=` in a loop (EG itself calls it O(N²)) → `strings.Builder` (`go1.10.txt`). modernize `stringsbuilder` fires (`data.go:127`).
15. The leaky-buffer free list → `sync.Pool` (`go1.3.txt`). Soft: the channel version is still valid for bounded pools.
16. The web server's `chart.apis.google.com` QR endpoint returns HTTP 404 today (curl, both schemes), and it uses `http://`. revive `unsecure-url-scheme` misses it because the URL is mid-string.
17. Omissions, not wrong advice: `errors.Join` (`go1.20.txt`), range-over-func (1.23 release notes), modules.

### 5) Per-section table

E = ENFORCED, ENE = enforceable but not enabled, ISO = in standards only, NS = not static, CONF = conflict, OUT = outdated.

| ID | Practice | EG anchor | Class | Enforced by / notes |
|---|---|---|---|---|
| F1 | gofmt everything; don't work around it | #formatting | E | Floor formatters gofmt+goimports ([M] `control.go:55`) |
| F2 | Align field comments | #formatting | E | gofmt (`gf/a.go` diff) |
| F3 | Tabs | #formatting | E | gofmt |
| F4 | No line limit; wrap with an extra tab | #formatting | NS | Design §5: lll off (agrees) |
| F5 | No parens in control clauses; spacing shows precedence | #formatting | E | gofmt removes `(x > 0)`, keeps `x<<8 + y<<16` |
| C1 | Line comments are the norm | #commentary | NS | — |
| C2 | Block comments to disable code | #commentary | CONF | #9 |
| C3 | Doc comments precede top-level declarations | #commentary | E | revive exported, godoclint, §11.2 |
| N1 | Lowercase single-word package names | #package-names | E | ST1003 (`badpkg_name`, `mixedPkg`) |
| N2 | Package name = directory | #package-names | ENE | ENE #9 |
| N3 | Short names; don't pre-worry about collisions | #package-names | ISO | §3 |
| N4 | No dot imports except tests | #package-names | E | ST1001 (exempts tests, `st1001.go:65`) + revive dot-imports (`names.go:5`) |
| N5 | Use the package name to avoid repetition | #package-names | E | revive stutter (`names.go:36`), §3 |
| N6 | Sole type's constructor is `New` | #package-names | GAP | GAP #11 |
| N7 | Long names ≠ readable; prefer doc comments | #package-names | NS | Could go in go-standards |
| N8 | No `Get` prefix | #Getters | GAP | GAP #1 |
| N9 | Setter `SetX` | #Getters | NS | Compatible with §5.1 |
| N10 | One-method interface named with `-er` | #interface-names | GAP | Low value |
| N11 | Canonical method names and signatures | #interface-names | GAP | GAP #2 |
| N12 | MixedCaps | #mixed-caps | E | revive var-naming, ST1003 (`names.go:41`) |
| S1 | No semicolons; one statement per line | #semicolons | E | gofmt splits `a := 1; b := 2` |
| S2 | Brace on the same line | #semicolons | E | Compiler + gofmt |
| CS1 | Multi-line if bodies | #if | E | gofmt |
| CS2 | if/switch init statement scopes locals | #if | NS | Keep `noinlineerr` off (it bans this) |
| CS3 | No else after return | #if | E | revive indent-error-flow (`control.go:9`) |
| CS4 | …after break/continue/goto | #if | ENE | ENE #5 |
| CS5 | Guard clauses; success path runs down the page | #if | E | indent-error-flow, partial; revive early-return is available |
| CS6 | `:=` redeclaration and scope | #redeclaration | NS | govet `shadow` deliberately disabled in the baseline |
| CS7 | Three for forms; prefer range | #for | E | modernize rangeint (`control.go:67`) |
| CS8 | Drop unused range variables | #for | E | gofmt simplify (default true, `formatters_settings.go:5`) + S1005 (`control.go:55,58`) |
| CS9 | range over string yields runes | #for | NS | — |
| CS10 | Parallel assignment (reverse) | #for | OUT | slices.Reverse; GAP |
| CS11 | if-else chain → switch | #switch | E | gocritic ifElseChain (`control.go:42`) |
| CS12 | Comma-separated cases, no fallthrough | #switch | NS | — |
| CS13 | Labeled break out of a loop | #switch | E | SA4011 + S1023 (`control.go:87`) |
| CS14 | Type switch with binding | #type_switch | E | gocritic typeSwitchVar + S1034 (`control.go:95`) |
| FN1 | Multiple returns instead of in-band errors or out-pointers | #multiple-returns | NS | Belongs in §4.4 |
| FN2 | Named results as documentation | #named-results | ENE | ENE #7 |
| FN3 | Naked returns | #named-results | ENE | ENE #2 |
| FN4 | Defer Unlock/Close near acquisition | #defer | GAP | bodyclose/sqlclosecheck cover HTTP/SQL only; GAP #7 |
| FN5 | `defer f.Close()` | #defer | CONF | #5 |
| FN6 | Defer semantics (args evaluated at defer, LIFO) | #defer | E | gocritic deferInLoop flags EG's own loop (`functions.go:97`) |
| FN7 | `defer un(trace())` idiom | #defer | NS | — |
| FN8 | Manual read loop | #defer | OUT | os.ReadFile |
| D1 | Make the zero value useful | #allocation_new | NS | **Add to go-standards §5** (only enum zero value D15 and §5.1 exist) |
| D2 | `new(expr)` | #allocation_new | E | Planned tricorder `newval` + modernize newexpr |
| D3 | Composite literal over `new` + assignments | #composite_literals | GAP | GAP #9 |
| D4 | Returning the address of a local is fine | #composite_literals | NS | — |
| D5 | Keyed fields when omitting | #composite_literals | E | vet composites for imported types (D31); local positional allowed |
| D6 | `new(T)` ≡ `&T{}` | #composite_literals | NS | Design §5 not enforced (agrees) |
| D7 | Index-keyed array/slice/map literals | #composite_literals | NS | — |
| D8 | `make` only for slice/map/chan; no `new([]T)` | #allocation_make | GAP | Only QF1011 fired (`data.go:36`) |
| D9 | Omit redundant make capacity | #allocation_make | E | S1019 (`data.go:37`) |
| D10 | Slices, not pointers to arrays | #arrays | NS | — |
| D11 | Slice bounds as Read limit | #slices | NS | — |
| D12 | Use append's result | #append | E | SA4006/ineffassign (`data.go:64`), gocritic appendAssign |
| D13 | 2-D allocation strategies | #two_dimensional_slices | NS | — |
| D14 | Comma-ok for map presence | #maps | NS | — |
| D15 | delete is safe on a missing key | #maps | E | S1033 (`data.go:69`) |
| D16 | Verbs match argument types | #printing | E | vet printf, SA5009 (`data.go:99`) |
| D17 | `%v` / `%+v` / `%#v` / `%T` semantics | #printing | CONF | #2 (Secret leak) |
| D18 | `String()` for custom formatting | #printing | E | §4.2; tricorder enumstringer (int enums, D21) |
| D19 | Value receiver for String | #printing | GAP | GAP #6 |
| D20 | No recursive Sprintf in String | #printing | E | vet printf (`data.go:78`) |
| D21 | Forward variadics with `v...` | #printing | E | vet printf (`data.go:94`) |
| D22 | `...interface{}` | #printing | OUT | → any; modernize/revive enforce |
| D23 | Hand-written Min | #printing | OUT | → min / slices.Min |
| D24 | `append(x, y...)` | #append | NS | Compiler |
| D25 | "append must be built in" (no generics) | #append | OUT | Generics, 1.18 |
| I1 | iota enumerators | #constants | ISO | §4.2; exhaustive |
| I2 | ByteSize `_ = iota` block | #constants | CONF | #6 |
| I3 | String on scalar types | #constants | E | enumstringer (planned) |
| I4 | Package vars from runtime expressions | #variables | CONF | #8 |
| I5 | init() for setup, log.Fatal, flags | #init | CONF | #1 |
| M1 | Methods on any named type | #pointers_vs_values | NS | — |
| M2 | Pointer receiver to mutate | #pointers_vs_values | E | SA4005 (`initmeth.go:68`); recvcheck for mixed kinds (`:53`) |
| M3 | Match standard interface signatures (Write) | #pointers_vs_values | NS | vet stdmethods is partial |
| IF1 | Small interfaces named after the method | #interfaces | E | interfacebloat max 5 (§12) |
| IF2 | One type, several interfaces | #interfaces | NS | — |
| IF3 | Conversion to reach a method set (sort.IntSlice) | #conversions | OUT | → slices.Sort |
| IF4 | Avoid O(N²) string building | #conversions | E | modernize stringsbuilder (`data.go:127`) |
| IF5 | Mix concrete and interface cases in a type switch | #interface_conversions | NS | — |
| IF6 | Comma-ok assertions | #interface_conversions | E | forcetypeassert (`ifaces.go:19`) |
| IF7 | If-else assertion chain → type switch | #interface_conversions | E | gocritic typeAssertChain (`ifaces.go:23`) |
| IF8 | Return the interface, hide the type | #generality | CONF | #3 |
| IF9 | Compose through interfaces (Block → Stream) | #generality | NS | Matches §12 "accept interfaces" |
| IF10 | Methods on func/chan/int types (HandlerFunc) | #interface_methods | NS | — |
| IF11 | Protect shared counters | #interface_methods | NS | `-race` at runtime (D19) |
| B1 | `_` for irrelevant values | #blank_assign | NS | — |
| B2 | Never discard errors | #blank_assign | ENE | ENE #1 |
| B3 | Delete debug placeholders | #blank_unused | GAP | GAP #8 |
| B4 | Blank import for side effects only | #blank_import | ENE | ENE #10; gosec G108 enforced |
| B5 | Runtime `_, ok := v.(I)` check | #blank_implements | NS | — |
| B6 | Compile-time assertion only when needed | #blank_implements | CONF | #11 (weak) |
| B7 | `os.IsNotExist` | #blank_assign | ENE | ENE #6; also OUT |
| E1 | Interface embedding | #embedding | NS | Appendix A uses it |
| E2 | Struct embedding to promote methods | #embedding | NS | Uber opposes; ours silent → **decide** |
| E3 | Embed `*log.Logger` | #embedding | CONF | #10 |
| E4 | Embedded field name = type name | #embedding | NS | — |
| E5 | Name-conflict rules | #embedding | NS | — |
| E6 | Named, not embedded, mutex | #allocation_new | E | gocritic exposedSyncMutex (`ifaces.go:96`) |
| CC1 | Share by communicating; mutex is OK | #sharing | NS | Not a conflict with §13 |
| CC2 | Goroutine completion signalling | #goroutines | ISO | §13 no fire-and-forget; §8.6 goleak |
| CC3 | Closures and loop variables | #goroutines | E | modernize forvar; 1.22 |
| CC4 | Buffered channel as semaphore | #channels | ISO | §13 errgroup (SetLimit) |
| CC5 | Bound goroutine creation | #channels | ISO | §13 |
| CC6 | Worker pool over a channel | #channels | E | Planned tricorder chandir flags `handle(queue chan *Request)` |
| CC6b | `quit chan bool` | #channels | GAP | GAP #12 |
| CC7 | Channels of channels | #chan_of_chan | NS | — |
| CC8 | GOMAXPROCS(0) | #parallel | ENE | ENE #3 |
| CC9 | Concurrency ≠ parallelism | #parallel | NS | — |
| CC10 | Leaky-buffer free list | #leaky_buffer | NS | sync.Pool note |
| ER1 | Return detailed errors | #errors | ISO | §4.4 |
| ER2 | Custom error types with context | #errors | ISO | §4.4 / Appendix B; errname enforces naming |
| ER3 | Expose wrapped Err (Unwrap) | #errors | GAP | GAP #3 |
| ER4 | Error strings name their origin | #errors | ISO | §4.4 "actionable"; heuristic only |
| ER5 | Inspect errors by assertion | #errors | OUT | errorlint enforces errors.As/Is |
| ER6 | Libraries avoid panic | #panic | GAP | GAP #4 (not in standards) |
| ER7 | Panic in init if setup fails | #panic | CONF | #1 |
| ER8 | Recover in server goroutines | #recover | CONF | #4 |
| ER9 | recover only works in a defer | #recover | ENE | ENE #8 |
| ER10 | Internal panic → error; never expose panics | #recover | NS | **Add to go-standards** |
| ER11 | Re-panic via unchecked assertion | #recover | CONF | #7 |
| ER12 | A method named `error` is fine | #recover | NS | — |
| W1 | `flag` globals in main | #web_server | ISO | §6 Cobra; gochecknoglobals is excluded under `cmd/` |
| W2 | ListenAndServe with no timeouts or graceful stop | #web_server | E | gosec G114 (`main.go:18`); §13.1 |
| W3 | DefaultServeMux | #web_server | ENE | ENE #11 |
| W4 | Ignored `templ.Execute` error | #web_server | E | errcheck (`main.go:26`) |
| W5 | html/template auto-escaping | #web_server | NS | — |
| W6 | chart.apis.google.com over http | #web_server | OUT | 404; scheme not caught |
| W7 | `log.Fatal` only in main | #web_server | E | revive deep-exit |
| W8 | `log` vs slog | #web_server | ENE | ENE #4 |

**Not-static items that belong in go-standards:** D1 (zero value useful), ER6/ER10 (panic policy), FN1 (no in-band errors), N7 (name length), W3 (explicit mux), the D20 recover rule as text, and the §15.2 Secret fix.

**Next (under 2 minutes):** decide whether to switch on ENE #1 (errcheck `check-blank`). It forces the CONFLICT #5 idiom choice for `defer f.Close()`.
