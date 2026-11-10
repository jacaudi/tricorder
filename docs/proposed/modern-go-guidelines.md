# Modern Go Guidelines

The source of truth is the **use-modern-go CLI** (JetBrains `modern-go-guidelines` plugin), which
agents run before editing Go code. This file is a dated snapshot of its guidance for offline
reading, plus the local deltas that go-standards and go-tricorder apply on top. Do not edit the
generated block by hand: run `task docs:mgg` in go-tricorder to refresh it (design D29).

<!-- BEGIN GENERATED -->
Generated 2026-09-28 by `task docs:mgg` from the use-modern-go CLI
(modern-go-guidelines plugin 1.1.1), `list --go-version 1.27`.
Run `explain <id>` on that CLI for the details and examples of one guideline.

```text
generic_methods: Use generic methods instead of package-level generic helper functions when the operation naturally belongs to the type itself.
json_v2: Use encoding/json/v2 for new JSON code in Go 1.27+; leave existing encoding/json code unchanged unless migration is explicitly requested.
promoted_field_literals: Set embedded struct fields directly with promoted field names in Go 1.27+ struct literals instead of constructing the embedded struct explicitly.
strings_bytes_cut_last: Use strings.CutLast and bytes.CutLast instead of LastIndex plus manual slicing around the last separator.
stdlib_uuid: Use the standard library uuid package instead of third-party libraries or custom UUID implementations when targeting Go 1.27+.
url_clone: Use net/url URL.Clone and Values.Clone methods to copy URLs and URL values instead of manual copying.
new_expression: Use new(value) for pointer fields or arguments instead of generic/type-specific pointer helper functions or temporary variables used only for &value.
errors_as_type: Use errors.AsType[T](err) when checking whether an error matches a specific type.
sync_waitgroup_go: Use wg.Go when spawning goroutines tracked by a sync.WaitGroup.
testing_t_context: Use t.Context() when a test function needs a context tied to the test lifetime.
json_omitzero: Use omitzero on JSON-tagged bool, numeric, struct, and time fields whose zero value should be omitted; keep omitempty for empty strings, slices, and maps.
testing_b_loop: Use b.Loop() for the main loop in benchmark functions.
strings_split_seq: Use strings or bytes SplitSeq and FieldsSeq helpers when iterating over split results.
maps_keys_values_iter: Use maps.Keys or maps.Values directly as iterators instead of manually looping over a map.
slices_collect: Use slices.Collect to build a slice from an iterator.
slices_sorted: Use slices.Sorted to collect and sort iterator values in one step.
time_tick_gc: Use time.Tick when it fits; Go 1.23 can recover unreferenced tickers without requiring Stop for GC.
range_over_int: Use for i := range n when iterating from 0 to n-1.
loopvar_capture: Do not add redundant loop-variable copies before closures or taking addresses; Go 1.22 gives each iteration its own variables.
cmp_or: Use cmp.Or to pick the first non-zero value from a fallback chain.
reflect_type_for: Use reflect.TypeFor[T]() instead of reflect.TypeOf((*T)(nil)).Elem().
http_servemux_patterns: Use method-aware ServeMux patterns and r.PathValue for path parameters.
min_max: Use built-in min and max instead of handwritten comparisons.
clear: Use clear(m) to delete all map entries or clear(s) to zero slice elements.
slices_contains: Use slices.Contains instead of a manual search loop.
slices_index: Use slices.Index to find the index of an element, returning -1 when absent.
slices_index_func: Use slices.IndexFunc to find an element by predicate.
slices_sort_func: Use slices.SortFunc with cmp.Compare instead of sort.Slice for typed comparisons.
slices_sort: Use slices.Sort for slices of ordered values.
slices_max_min: Use slices.Max and slices.Min instead of manual loops over ordered values.
slices_reverse: Use slices.Reverse instead of a manual swap loop.
slices_compact: Use slices.Compact to remove consecutive duplicates in place.
slices_clip: Use slices.Clip to remove unused capacity.
slices_clone: Use slices.Clone to copy a slice.
maps_clone: Use maps.Clone instead of manual map iteration.
maps_copy: Use maps.Copy to copy entries from one map into another.
maps_delete_func: Use maps.DeleteFunc to delete map entries that match a predicate.
sync_once_func: Use sync.OnceFunc instead of sync.Once plus a wrapper closure.
sync_once_value: Use sync.OnceValue to memoize a computed value.
context_after_func: Use context.AfterFunc to run cleanup when a context is canceled.
context_timeout_deadline_cause: Use timeout and deadline contexts with causes when callers need to inspect the cancellation reason.
strings_clone: Use strings.Clone to copy a string without retaining shared backing memory.
bytes_clone: Use bytes.Clone to copy a byte slice.
strings_cut_prefix_suffix: Use strings.CutPrefix or strings.CutSuffix when you need both the trimmed result and whether it matched.
errors_join: Use errors.Join to combine multiple errors while preserving error matching.
context_cancel_cause: Use context.WithCancelCause and context.Cause when cancellation needs to carry an error cause.
fmt_appendf: Use fmt.Appendf when appending formatted text to a byte slice and an intermediate fmt.Sprintf string is unnecessary.
atomic_types: Use typed atomics such as atomic.Bool, atomic.Int64, and atomic.Pointer[T] instead of untyped atomic functions.
any: Use any instead of interface{}.
bytes_cut: Use bytes.Cut instead of bytes.Index plus manual slicing.
strings_cut: Use strings.Cut instead of strings.Index plus manual slicing.
errors_is: Use errors.Is(err, target) instead of err == target so wrapped errors are handled correctly.
time_until: Use time.Until(deadline) instead of deadline.Sub(time.Now()).
time_since: Use time.Since(start) instead of time.Now().Sub(start).
```
<!-- END GENERATED -->

## Local deltas

- **`b.Loop()` (Go 1.24).** Prefer it for benchmark loops. go-tricorder's `benchloop` reports a
  `b.N` loop with **no auto-fix** (design D7). Do not convert a loop that calls `b.StopTimer`,
  `b.StartTimer` or `b.ResetTimer` (golang/go#74967), and keep `b.N` for nanosecond-scale
  benchmarks, where `b.Loop` overhead skews results; suppress those with
  `//nolint:tricorder // benchloop: <why>`. After the loop, `b.N` holds the total iteration
  count, so reading it there (for `b.ReportMetric`) is fine.
- **`fmt.Appendf` (Go 1.19).** go-tricorder's `sprintfbytes` reports `[]byte(fmt.Sprintf(...))`
  without an auto-fix: upstream removed that rewrite (golang/go#77581), and the nil semantics
  differ (golang/go#77557). When the bytes go straight to a writer, prefer `fmt.Fprintf(w, ...)`.
  The append form `append(b, fmt.Sprintf(...)...)` is reported suggesting `fmt.Appendf(b, ...)`,
  also without a fix. `Appendf(nil, …)` returns nil, not an empty slice, when the output is
  empty.
- **`time.Tick` (Go 1.23).** Unreferenced tickers are only collected when the main module's
  `go.mod` says `go 1.23` or later.
- **`new(expr)` (Go 1.26).** go-tricorder's `newval` reports `x := <constant>; ... &x`, and
  `x := <value>` immediately followed by the one statement that takes `&x`. It auto-fixes literal
  cases only.
- **`slices.Clone` / `bytes.Clone` (Go 1.21).** go-tricorder's `appendclone` reports
  `append(s[:0:0], s...)` and `append([]T(nil), s...)`, without a fix. The second differs for an
  empty non-nil `s`: `Clone` returns an empty non-nil slice, the append returns nil.
  `append([]T{}, s...)` is not reported: it returns a non-nil empty slice for a nil `s`, which is
  often deliberate (JSON `[]`), and upstream's rewrite of it broke callers (golang/go#73557).
- **`clear` (Go 1.21).** `clearloop` reports a delete-every-key loop and a zero-every-element
  loop. Maps whose keys can hold NaN are not reported: `clear` also removes NaN keys, which a
  `delete` loop cannot. A zero-every-element loop over an array, or a pointer to one, is reported
  with `clear(a[:])`, since `clear` takes only a map or a slice.
- **`slices.Index` / `IndexFunc`, `slices.Max` / `Min`, `slices.Reverse` (Go 1.21).**
  `sliceindex`, `minmaxloop` and `reverseloop` report the canonical hand loops. Float Max/Min
  loops are not reported: a NaN makes the loop and `slices.Max` disagree. `slices.Max` panics on
  an empty slice, as `s[0]` does.
- **`maps.DeleteFunc` (Go 1.21).** `deletefunc` reports
  `for k, v := range m { if cond { delete(m, k) } }`.
- **`sync.OnceFunc` / `OnceValue` / `OnceValues` (Go 1.21).** `oncefunc` reports a package-level
  or local `sync.Once` that guards one parameterless getter. Unlike `Once.Do`, the `Once*`
  functions re-panic on every call after the function panics. A `sync.Once` struct field is not
  reported: the replacement needs a func field set in a constructor, which breaks zero-value use.
  The rewrite of the package-level shape still leaves one package-level variable, which
  gochecknoglobals reports outside `cmd/` and tests. Nothing is reported in `_test.go` files, nor
  for a `Do` literal that can stop a test, because the `Once*` functions turn `runtime.Goexit`
  (`t.Fatal`, `t.Skip`) into a panic.
- **`cmp.Or` (Go 1.22).** `cmpor` reports `if x == <zero> { x = d }` and chains of them. `cmp.Or`
  writes `x` even when it is already set, so it is reported only for locals, parameters and
  fields of local values, and not when a function literal captures `x` or its address is taken; a package-level variable or a field reached through a pointer may be
  shared, and the extra write can race. An `error` accumulator is not a default and is not
  reported.
- **`slices.Collect` / `slices.Sorted` with `maps.Keys` (Go 1.23).** `sortedkeys` reports the
  append-keys loop, sorted or not. Both functions return nil for an empty map, where a
  `make(…)` seed gives an empty slice. A `[]K{}` seed is not reported, for the same reason as
  `append([]T{}, …)`.
