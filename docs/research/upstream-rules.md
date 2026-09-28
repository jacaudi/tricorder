> **Provenance:** research report produced 2026-09-27 during go-tricorder design (Go 1.27.1, golangci-lint 2.13.2 local; target v2.14.0). Paths under `/tmp/claude-501/...scratchpad/` referenced below were throwaway and no longer exist; re-run the described commands to reproduce.

## Mechanically-checkable Go style rules, from six upstream sources

All 8 pages were downloaded on 2026-09-27 and read from the saved copies, not from memory. None failed. The Uber guide was fetched from raw.githubusercontent.com/uber-go/guide/master/style.md, which is the same file as the blob URL. Section anchors were checked against the `id=` attributes in the downloaded HTML, and against Uber's own table-of-contents links.

I also ran `go vet` on a small test file to check which rules vet already covers (go1.27.1). Vet flags four of them: `composites`, `copylocks` (including value receivers), `printf` (non-constant format string) and `testinggoroutine`. `stdmethods` does **not** flag `String(int)` or `ToString`. Rows marked [vet] are already handled by vet.

The critical-thinking tool was not used; I reasoned directly.

**Source abbreviations** (cite as `KEY#anchor`):
- EG = https://go.dev/doc/effective_go
- CRC = https://go.dev/wiki/CodeReviewComments
- GG = https://google.github.io/styleguide/go/guide
- GD = https://google.github.io/styleguide/go/decisions
- GB = https://google.github.io/styleguide/go/best-practices
- U = https://github.com/uber-go/guide/blob/master/style.md
- TC = https://go.dev/wiki/TestComments
- DC = https://go.dev/doc/comment

### Naming
| Rule | Source | Checkable how | Conf |
|---|---|---|---|
| Receiver name is short (1–2 letters), abbreviates the type, is never `this`/`self`/`me`, and is never `_` (omit it if unused) | CRC#receiver-names, GD#receiver-names | FuncDecl.Recv ident: denylist, length, `_` | high |
| Receiver name is the same across all methods of a type | CRC#receiver-names, GD#receiver-names, DC#func | Group methods by receiver's named type; compare names | high |
| MixedCaps, no underscores in identifiers (exempt: Test/Benchmark/Example funcs in `_test.go`; cgo/syscall) | EG#mixed-caps, GG#mixedcaps, GD#underscores, CRC#mixed-caps, U#function-names | Declared idents containing `_` | high |
| No ALL_CAPS or `k`-prefixed constant names | CRC#mixed-caps, GG#mixedcaps, GD#constant-names | Const ident regex `^[A-Z0-9_]*_` or `^k[A-Z]` | high |
| Initialisms keep one case (URL, ID, HTTP, DB; DDoS, iOS and gRPC per GD's table); generated protobuf code is exempt | CRC#initialisms, GD#initialisms | Split ident into words, match against initialism list | high |
| No `Get` prefix on getters (exception: HTTP GET) | EG#Getters, GD#getters, GB#naming-conventions | Func/method `^Get[A-Z]`, 0 params, ≥1 result | high |
| One-method interfaces named with `-er` | EG#interface-names | 1-method interface whose name ≠ method+"er" | low |
| Canonical method names and signatures (`String` not `ToString`; `Read`/`Write`/`Close`/`Flush`/`String` only with canonical signatures) | EG#interface-names | Method-name denylist plus signature compare (vet stdmethods skips these) | high |
| Package name is lowercase letters/digits only: no `_`, no mixedCaps (`_test` excepted) | EG#package-names, GD#package-names, U#package-names | ast.File.Name | high |
| No uninformative package names: util, utility, common, misc, helper, shared, lib, api, types, interfaces, model, testhelper | CRC#package-names, GD#package-names, GB#util-packages, U#package-names | Denylist | high |
| Package name not plural | U#package-names | Trailing-`s` heuristic plus allowlist | low |
| Package name equals the last import-path element (and the directory) | EG#package-names, U#import-aliasing | `types.Package.Name()` vs `path.Base` (strip `/vN`) | high |
| No stutter with the package name (`chubby.ChubbyFile`, `widget.NewWidget` → `New`) | CRC#package-names, EG#package-names, GD#repetitive-with-package, GB#avoid-repetition | Exported name has package name as prefix | high |
| Method name doesn't repeat the receiver type; function name doesn't repeat param/result names | GB#avoid-repetition | Substring match on name vs receiver/param/result types | med |
| Variable name doesn't repeat its type (`nameString`, `primaryProject *Project`) | GD#repetitive-with-type | Ident suffix matches type name | med |
| Don't shadow predeclared identifiers (`len`, `error`, `new`, `string`, …) | U#avoid-using-built-in-names | Declared name found in `types.Universe` | high |
| Local variables don't shadow imported package names (`url`, `path`); package names avoid common variable names | GB#shadowing, GD#package-names | Local name == imported package name in scope | high |
| Error variables prefixed `Err`/`err`; error types end in `Error` | U#error-naming | Package-level var of type `error`; types implementing `error` | high |
| Functions that stop the program on error are named `Must*`, and are called only at package init or in tests | GD#must-functions | Call-site location of `Must*`; name of funcs that panic on error | med |
| Printf-style wrappers have names ending in `f` | U#naming-printf-style-functions | Func with `(format string, args ...any)` that forwards to a `*printf` call | high |
| Renamed-import local names follow package-name rules and are the same across files; proto imports use a `pb` suffix; collisions use a `pkg` suffix (`urlpkg`) | GD#import-renaming, GB#protocol-buffer-messages-and-stubs | ImportSpec.Name checks plus per-package alias map | high |

### Imports
| Rule | Source | Checkable how | Conf |
|---|---|---|---|
| Rename imports only to resolve a collision (or when the package name doesn't match the path) | CRC#imports, GD#import-renaming, U#import-aliasing | Alias present, no collision, alias == pkg name | high |
| Import groups separated by blank lines, stdlib first (Uber: 2 groups; Google: std / other / proto / side-effect) | CRC#imports, U#import-group-ordering, GD#import-grouping | Group ImportSpecs by blank lines, classify each group | high |
| Blank imports only in `package main` or tests (exception: `embed` with `//go:embed`) | CRC#import-blank, GD#import-blank-import-_, EG#blank_import | Name `_`, package not main, file not `_test.go` | high |
| No dot imports | CRC#import-dot, EG#package-names, GD#import-dot-import- | Name `.` | high |

### Doc comments
| Rule | Source | Checkable how | Conf |
|---|---|---|---|
| Every exported top-level name has a doc comment | CRC#doc-comments, GD#doc-comments, DC (intro) | Exported decl with nil Doc | high |
| Doc comment begins with the symbol name, is a full sentence, and ends with a period | CRC#comment-sentences, GD#doc-comments, GD#comment-sentences, DC#type, DC#func | First word(s) and last character of Doc text | high |
| Package comment: exactly one file has it, adjacent to the `package` clause, starts with "Package <name>"; for `main` it starts with the capitalized command name | CRC#package-comments, GD#package-comments, DC#package, DC#cmd | Per-package scan of File.Doc | high |
| Functions returning bool are documented with "reports whether", without "or not" | DC#func | Regex on Doc of single-bool-result funcs | med |
| Deprecation notice is a paragraph starting exactly `Deprecated: ` | DC#deprecations | Detect `DEPRECATED` / `Deprecated.` / `@deprecated` variants | high |
| Headings use `# ` syntax; notes use `MARKER(uid):` with MARKER of 2+ uppercase letters; no accidental code blocks (indented wrapped lines); no nested lists | DC#headings, DC#notes, DC#mistakes | Parse with go/doc/comment; flag 1-line Code blocks inside prose | med |
| Wrap long comment lines (80–100 common; no fixed number) | GD#comment-line-length | Comment line width over a configurable threshold | med |
| Runnable `Example*` funcs belong in `_test.go` files; new packages should have examples | GD#examples, CRC#examples | `func Example*` in non-test file; package with no Example | high / med |

### Errors
| Rule | Source | Checkable how | Conf |
|---|---|---|---|
| Error strings not capitalized (unless proper noun, acronym or exported name) and no trailing punctuation | CRC#error-strings, GD#error-strings | Constant string arg of `errors.New` / `fmt.Errorf` | high |
| Error strings identify their origin (`"image: unknown format"`) | EG#errors | Prefix heuristic | low |
| Don't discard errors with `_`; Google allows it only with a comment explaining why | CRC#handle-errors, GD#handle-errors, EG#blank_assign | Error-typed result assigned to `_`, or an ExprStmt call that returns an error | high |
| `error` is the last result | GD#returning-errors | Result tuple where `error` is not last | high |
| Exported funcs return the `error` interface, not a concrete error type | GD#returning-errors | Exported result type implements error but isn't `error` | high |
| No `else` after an if-block that ends in return/break/continue/goto/panic | CRC#indent-error-flow, GD#indent-error-flow, EG#if, U#reduce-nesting | IfStmt with terminating body and non-nil Else | high |
| Use an extra bool/error result instead of in-band sentinels (-1, "") | CRC#in-band-errors, GD#in-band-errors | Returns of -1 or "" alongside failure paths | low |
| No "failed to" / "error" filler in wrap context | U#error-wrapping, GB#adding-information-to-errors | `fmt.Errorf` format prefix regex | high |
| Put `%w` at the end (`": %w"`), except when wrapping a sentinel as a category | GB#placement-of-w-in-errors, GB#sentinel-error-placement | `%w` position in format; is the arg a package-level error var | med |
| Don't distinguish errors by their string | GB#error-structure, TC#test-error-semantics, GD#test-error-semantics | `err.Error() ==` or `strings.Contains(err.Error(), …)` | high |
| Handle an error once: don't log and also return it | U#handle-errors-once, GB#logging-errors | In an `if err != nil` block: a log call using err plus `return …err` | med |
| Static message → `errors.New`, not `fmt.Errorf` without verbs | U#error-types | `fmt.Errorf` with a constant, verb-free format and no args | high |
| Use comma-ok type assertions | U#handle-type-assertion-failures | Single-value TypeAssertExpr outside a type switch | high |

### Panic / exit
| Rule | Source | Checkable how | Conf |
|---|---|---|---|
| No panic for normal error handling or in libraries (init / `Must*` / internal panic-recover excepted); panics must not escape the package | CRC#dont-panic, GD#dont-panic, EG#panic, EG#recover, U#dont-panic, GB#when-to-panic | `panic()` in a non-main package outside init/`Must*`; exported func with no recover | med |
| In tests, use `t.Fatal`/`t.FailNow`, not panic | U#dont-panic | `panic()` in `_test.go` Test funcs | high |
| `os.Exit` / `log.Fatal*` only in `main()`, and at most once there (the `run()` pattern) | U#exit-in-main, U#exit-once | Call sites outside `main.main`; count inside it | high |
| Don't exit in a function that has pending defers (they are skipped) | U#exit-in-main, GB#cleanup (cites GoTip #110) | Func containing both `defer` and `os.Exit`/`log.Fatal` | high |

### Context
| Rule | Source | Checkable how | Conf |
|---|---|---|---|
| `ctx context.Context` is the first parameter; test helpers use ctx, then t, then the rest | CRC#contexts, GD#contexts, GD#test-helpers | Parameter index of `context.Context` / `testing.TB` | high |
| No `context.Context` struct fields, including option structs (exemption: signature forced by an interface) | CRC#contexts, GD#contexts, GB#option-structure | Field type is `context.Context` | high |
| No custom context types, and no interfaces other than `context.Context` in signatures | CRC#contexts, GD#custom-contexts | Params of named types embedding or wrapping Context | med |
| No `context.Background()` mid-callchain in libraries; tests use `t.Context()`; cobra uses `cmd.Context()` | GD#contexts, GB#complex-command-line-interfaces | `Background`/`TODO` calls in non-main funcs that have a ctx in scope, and in Test funcs | high (tests) / med |
| A func taking ctx should usually return `error` | GD#returning-errors | Has a ctx param but no error result | med |

### Concurrency / receivers
| Rule | Source | Checkable how | Conf |
|---|---|---|---|
| Channel buffer size is 0 or 1 | U#channel-size-is-one-or-none | `make(chan T, n)` where n is not constant 0 or 1 | high |
| Don't embed `sync.Mutex`/`RWMutex` (even in unexported types); no `*sync.Mutex` fields | U#zero-value-mutexes-are-valid, U#embedding-in-structs | Embedded or pointer field of a sync lock type | high |
| Don't copy locks, or values whose methods are on `*T` (e.g. `bytes.Buffer`) | CRC#copying, GD#copying | [vet copylocks] for locks; extend to types with pointer-only method sets | high / med |
| Pointer receiver when the struct has a mutex or the method mutates it; no pointer receivers on map/func/chan types; don't mix pointer and value receivers | CRC#receiver-type, GD#receiver-type | Receiver kind vs underlying type; mixed kinds per type ([vet copylocks] covers the mutex case) | high |
| No goroutines in `init()` | U#no-goroutines-in-init | GoStmt inside `func init` | high |
| Every goroutine has an obvious exit and a way to wait (WaitGroup, done chan, ctx); prefer synchronous APIs | CRC#goroutine-lifetimes, GD#goroutine-lifetimes, U#dont-fire-and-forget-goroutines, CRC#synchronous-functions | `go` stmt with no WaitGroup / done / ctx in the closure | low |
| No `t.Fatal`/`FailNow` from spawned goroutines | GB#dont-call-tfatal-from-separate-goroutines | [vet testinggoroutine] | high |
| Specify channel direction on parameters | GB#channel-direction | Bidirectional chan param that is only sent to or only received from | high |
| Typed atomics instead of raw `atomic.AddInt32`-style calls on plain ints | U#use-gouberorgatomic | Calls to sync/atomic function-style APIs | high* |
| `defer` for cleanup (Unlock, Close) | U#defer-to-clean-up | `Lock()` / `Open` without a matching defer in the same func | med |

### Globals / init
| Rule | Source | Checkable how | Conf |
|---|---|---|---|
| Avoid `init()`; when used, keep it deterministic: no env, I/O, `os.Args` or working directory | U#avoid-init | `func init` present; calls to `os.Getenv`/`Open`, `net.*`, `os.Args` inside it | high |
| Avoid mutable globals (including func vars); libraries shouldn't export behaviour-controlling package vars | U#avoid-mutable-globals, GB#global-state | Package-level vars assigned inside funcs; exported non-const vars | med |
| Flags defined only in `package main` | GD#flags | `flag.String` / `Int` / `Var` / … calls in a non-main package | high |
| Top-level `var`: omit the type when it matches the expression | U#top-level-variable-declarations | ValueSpec Type identical to the Value's type | high |
| Unexported globals prefixed `_` (conflicts with GD#underscores) | U#prefix-unexported-globals-with-_ | Unexported package-level var/const without `_` | high (opt-in) |

### Types / API shape
| Rule | Source | Checkable how | Conf |
|---|---|---|---|
| No pointers to interfaces; don't pass `*string` just to save bytes | U#pointers-to-interfaces, CRC#pass-values, GD#pass-values | `*I` where I is an interface; pointer param only ever dereferenced | high / med |
| Interface assertion `var _ I = (*T)(nil)` uses a zero-value RHS | U#verify-interface-compliance | RHS form check | high |
| Accept interfaces, return concrete types; no producer-side interfaces "for mocking"; don't export test doubles | CRC#interfaces, GD#interfaces, GB#avoid-unnecessary-interfaces, GB#designing-effective-interfaces | Exported func returns a same-package interface (non-error) with one implementor in the package | med |
| Keep interfaces small, and unexported if only used internally | GD#interfaces, GB#interface-ownership-and-visibility | Method count threshold; exported interface referenced only in its own package | med |
| Don't embed types in exported structs | U#avoid-embedding-types-in-public-structs | Exported struct with an embedded field | high |
| Embedded fields first, followed by a blank line | U#embedding-in-structs | Field order and line positions | high |
| Enums start at `iota + 1` unless zero is the meaningful default | U#start-enums-at-one | Typed const block whose first value is bare `iota` | high |
| Use `time.Duration`/`time.Time` for time; if an int is unavoidable, put the unit in the name | U#use-time-to-handle-time | int/float params or fields named `*timeout*`, `*interval*`, `*delay*` with no unit suffix | med |
| Tag fields of marshaled structs | U#use-field-tags-in-marshaled-structs | Structs reaching `json`/`yaml` Marshal/Unmarshal with exported, untagged fields | med |
| Use `any`, not `interface{}` | GD#use-any | Empty InterfaceType | high |
| Type aliases only for migration | GD#type-aliases | TypeSpec with `=` | med |
| Don't write generics with only one instantiation | GD#generics | Whole-program instantiation count | low |
| Many params → option struct or functional options (Uber: ≥3 args); options take a value (`FailFast(bool)`) | U#functional-options, GB#function-argument-lists, GB#variadic-options | Param-count threshold on exported funcs | low |
| Copy slices/maps at API boundaries | U#copy-slices-and-maps-at-boundaries | Param slice/map stored to a field; field returned from an exported method | med |

### Declarations / literals / control flow
| Rule | Source | Checkable how | Conf |
|---|---|---|---|
| `:=` for explicit non-zero initialization in funcs | U#local-variable-declarations, GB#initialization | DeclStmt `var x = v` inside a func | high |
| Zero values via `var x T`, not `x := T{}` / `[]T{}` (JSON `[]` exception) | CRC#declaring-empty-slices, U#use-var-for-zero-value-structs, GB#declaring-variables-with-zero-values, GD#nil-slices | Empty CompositeLit in `:=` | high |
| Return `nil`, not `[]T{}`; test emptiness with `len(s) == 0`, not `s == nil` | U#nil-is-a-valid-slice, GD#nil-slices | ReturnStmt with empty slice literal; `slice == nil` BinaryExpr | high |
| `&T{}` rather than `new(T)`; `make` for empty maps | U#initializing-struct-references, U#initializing-maps | `new(struct)` calls; empty map literals | high (see conflicts) |
| Keyed struct literals (Google: required for types from other packages) | GD#field-names, U#use-field-names-to-initialize-structs, GB#use-field-names-in-struct-literals | [vet composites] for imported types; extend to local types | high |
| Omit zero-value fields in keyed literals (test tables excepted) | U#omit-zero-value-fields-in-structs, GD#zero-value-fields | KeyValue with a zero literal | high |
| Closing brace of a multi-line literal on its own line; cuddled braces only in limited cases | GD#matching-braces, GD#cuddled-braces | Rbrace line vs last element line | high |
| Omit repeated type names in slice/map literals | GD#repeated-type-names | `gofmt -s` simplification applies | high |
| Group adjacent related const/var/type/import declarations | U#group-similar-declarations | Consecutive single-spec GenDecls | med |
| Same variable assigned in both branches → default value plus a single `if` | U#unnecessary-else | If/else where both bodies assign the same var | high |
| Reduce variable scope (if-init) without adding nesting | U#reduce-scope-of-variables | Var used only inside the following `if` | med |
| Raw strings to avoid escaping; backticks for multi-line constants | U#use-raw-string-literals-to-avoid-escaping, GB#constant-strings | BasicLit containing `\"` / `\\`, or `"\n"` concatenations | high |
| No Yoda conditions (constant on the left) | GD#conditionals-and-loops | `==`/`!=` with a literal/const on the LHS | high |
| Don't line-break `if` conditions, function signatures or `switch`/`case` lines | GD#conditionals-and-loops, GD#function-formatting, GD#indentation-confusion | Node spans multiple lines before `{` | high |
| No redundant unlabeled `break` at the end of a `switch` case | GD#switch-and-break | Last stmt of a CaseClause is a bare break | high |
| Naked returns only in short funcs; don't name results just for naked returns or when the name repeats the type | CRC#named-result-parameters, CRC#naked-returns, GD#named-result-parameters | Bare ReturnStmt in func over N lines; result name == lower(type) | high / med |
| Naked bool arguments are unclear (see conflicts for the fix) | U#avoid-naked-parameters | Bool literal call args | high (detect) |
| File order: types/const/var, then exported funcs; constructor after its type; methods grouped by receiver | U#function-grouping-and-ordering | Declaration order per file | med |
| Limit nesting depth | U#reduce-nesting | Block depth over a threshold | med |
| gofmt-clean | GG#formatting, CRC#gofmt, EG#formatting | `format.Source` diff | high |
| Line length (Uber: soft limit 99) | U#avoid-overly-long-lines | Column count | high (opt-in; conflicts) |

### Strings / fmt / performance
| Rule | Source | Checkable how | Conf |
|---|---|---|---|
| Use `%q` rather than `'%s'` or `"\"%s\""` | GD#use-q | Format-string regex | high |
| Format strings are constants | U#format-strings-outside-printf | [vet printf] (non-constant format) | high |
| Use the non-`f` variant when there's nothing to format | GD#logging | `*f` call with a verb-free constant format and no args | high |
| `strconv` over `fmt` for primitive conversions | U#prefer-strconv-over-fmt | `fmt.Sprint(x)` / `Sprintf("%d", x)` with a basic-typed arg | high |
| Don't repeat `[]byte("const")` conversions in loops | U#avoid-repeated-string-to-byte-conversions | Conversion of a const string inside a `for` | high |
| `strings.Builder` for piecemeal building; `fmt.Fprintf` to writers | GB#prefer-stringsbuilder-for-constructing-a-string-piecemeal, GB#prefer-fmtsprintf-when-formatting | `s +=` inside a loop; `w.Write([]byte(fmt.Sprintf(…)))` | high |
| Capacity hints for `make` | U#prefer-specifying-container-capacity, GB#size-hints | `make` without cap followed by an append loop over a known length | med (see conflicts) |
| `crypto/rand`, not `math/rand` (or `/v2`), for keys | CRC#crypto-rand, GD#cryptorand | math/rand used in funcs/vars named key/token/secret/nonce | med |

### Tests
| Rule | Source | Checkable how | Conf |
|---|---|---|---|
| No assertion libraries or third-party test frameworks | TC#assert-libraries, GD#assertion-libraries, GD#use-package-testing | Import-path denylist (testify, gomega, …) | high (see conflicts) |
| Failure message: got before want, using "got/want" (not expected/actual), and name the function: `F(%v) = %v, want %v` | CRC#useful-test-failures, TC#got-before-want, TC#identify-the-function, GD#got-before-want, GD#identify-the-function | `t.Errorf` format regex and argument order | med |
| Don't identify table rows by index | TC#identify-the-input, GD#identifying-the-row | Range index var among Errorf args | high |
| Keep going: `t.Error` + `continue` in non-subtest loops; `t.Fatal` only for setup or inside `t.Run` | TC#keep-going, GD#keep-going, GB#terror-vs-tfatal | `t.Fatal*` inside a range loop that isn't inside a `t.Run` closure | med |
| Helpers that take `testing.TB` and report failures call `t.Helper()` | TC#mark-test-helpers, GD#test-helpers | Non-Test func calling `Error`/`Fatal` without `t.Helper()` | high |
| `cmp.Equal`/`cmp.Diff`, not `reflect.DeepEqual`; diffs carry a `(-want +got)` legend | TC#equality-comparison-and-diffs, TC#print-diffs, GD#equality-comparison-and-diffs, GD#print-diffs | `reflect.DeepEqual` in tests; `cmp.Diff` result formatted without a legend | high / med |
| Compare full structs, not field by field; don't compare serialized bytes | TC#compare-full-structures, TC#compare-stable-results, GD#full-structure-comparisons | Multiple `got.F != want.F`; string compare on `json.Marshal` output | med |
| Subtest names have no spaces, slashes or non-printing characters | TC#choose-human-readable-subtest-names, GD#subtest-names | Literal first arg of `t.Run` | high |
| Table-test conventions: `tests`, `tt`, `give`/`want` | U#test-tables | Identifier names | high (Uber-only) |
| No conditional logic or func-typed fields in test tables (one `shouldErr` is OK) | U#test-tables, GD#table-driven-tests, TC#table-driven-tests-vs-multiple-test-functions | Table struct with func fields or several branching bools | med |
| Same-package tests don't import the package under test | GD#tests-in-the-same-package | `_test.go` in package foo importing foo | high |

\* The Uber section title literally recommends `go.uber.org/atomic`. The stdlib equivalents (`atomic.Int64` etc., Go 1.19+) come from my own knowledge and were not checked on any fetched page.

### Conflicts between sources
1. **`_` prefix on unexported globals:** U#prefix-unexported-globals-with-_ requires it. GD#underscores forbids underscores in names, and globals are not among its 3 exceptions. EG#mixed-caps also says no underscores.
2. **Line length:** U#avoid-overly-long-lines sets a soft 99-column limit. EG#formatting, CRC#line-length and GG#line-length say there is no limit, and GG#local-consistency lists "line length restrictions" as an *invalid* local style.
3. **Import groups:** U#import-group-ordering uses 2 groups; GD#import-grouping uses 4 (std, other, proto, side-effect).
4. **Dot imports:** CRC#import-dot and EG#package-names allow them in external tests to break import cycles. GD#import-dot-import- bans them outright.
5. **Constructors returning interfaces:** EG#generality says return the interface when the type exists only to implement it (e.g. `crc32.NewIEEE`). CRC#interfaces and GD#interfaces say return concrete types. GB#designing-effective-interfaces lists exceptions.
6. **Compile-time interface assertions:** U#verify-interface-compliance encourages them. EG#interface_checks says "Don't do this for every type", only when no static conversion exists.
7. **Naked bool arguments:** U#avoid-naked-parameters says add `/* name */` comments. GD#function-formatting says avoid inline argument comments and use an option struct.
8. **`&T{}` vs `new(T)`, map literal vs `make`, `errors.New` vs verb-free `fmt.Errorf`:** Uber prescribes one form (U#initializing-struct-references, U#initializing-maps, U#error-types). GD#non-decisions and GB#composite-literals call them equivalent.
9. **Capacity hints:** U#prefer-specifying-container-capacity says "where possible". GB#size-hints says most code doesn't need them and over-allocation can hurt.
10. **`%w` default:** U#error-wrapping calls `%w` "a good default". GB#adding-information-to-errors uses `%v` for simple annotation, `%w` only for programmatic inspection, and translates errors at system boundaries.
11. **Assertion libraries:** Uber's own examples use testify `assert`/`require` (U#test-tables, U#avoid-mutable-globals). TC#assert-libraries and GD#assertion-libraries forbid them.
12. **Where to exit:** U#exit-in-main allows `os.Exit`/`log.Fatal` only in `main`. GD#dont-panic and GD#handle-errors allow `log.Fatal` for "impossible" conditions anywhere (Google's `log` is glog-style).
13. **`init()`:** U#avoid-init says avoid it. EG#init treats it as normal, including for verifying or repairing state.
14. **`recover`:** EG#recover shows a server recovering failing goroutines. GB#program-checks-and-panics says resist recovering panics, and calls net/http's recover a "historical mistake".
15. **Doc comment first word:** CRC#comment-sentences says begin with the name. GD#doc-comments allows a leading article ("A", "An", "The").
16. **Keyed literals:** U#use-field-names-to-initialize-structs says almost always (test tables with ≤3 fields exempt). GD#field-names requires them only for types from other packages.
17. **Weaker conflicts:**
    - Channel buffering: U#channel-size-is-one-or-none says 0 or 1, while GG#local-consistency lists "buffered channels in lieu of mutexes" as a valid local choice.
    - Underscores in test package names: GD#package-names allows names like `linked_list_service_test` for integration tests, while U#package-names says no underscores.

### Verification notes
- Every rule above was read on the live page (via the downloaded copies). Nothing in the table comes from memory, with two exceptions:
  - the stdlib typed-atomics replacement for `U#use-gouberorgatomic`;
  - my conclusion that U#test-tables' "Parallel Tests" loop-variable capture advice is obsolete under Go ≥1.22 per-iteration loop variables. That rule is omitted from the table for this reason.
- Vet coverage was checked by running `go vet` on a probe file:
  - It confirmed `composites`, `copylocks` (value receivers), `printf` (non-constant format) and `testinggoroutine`.
  - It also confirmed `stdmethods` does **not** check `String`/`ToString`.
- Google's glog-specific advice (`log.Exit` vs `log.Fatal`, `log.V` levels) was left out as not generally applicable.
- Anchor quirk: GD also has alias anchors `#assert`, `#mark-test-helpers` and `#repetitive-with-package`/`-type`/`-in-context`. GB links to `decisions#assert` and `#test-helper-error-handling`; the latter is only a cross-link — its heading anchor in GB is `#error-handling-in-test-helpers`.
- Downloaded pages and the vet probe are in `/tmp/claude-501/-tmp-spike-go-lint/22482401-cfad-4f66-bc41-bf9df9229df1/scratchpad/src/` and `…/scratchpad/vetprobe/`.
