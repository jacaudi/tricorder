# Group A: repo-structure checker (A1–A12)

Checked on 2026-11-09 against go-tricorder `main` at d44891f (extracted to `/tmp/p6-followups/A/gt`) and the corpora in `/tmp/go-tricorder-5dg/corpora/`. Tool versions: go1.27.3, stock golangci-lint v2.15.0, Task v3.54.0. The probe modules are in `/tmp/p6-followups/A/`: `cgoprobe`, `cgogroup`, `exprobe`, `pkgprobe`, `caseprobe`, and a copy of `fleet-cli`.

## Cross-cutting

1. **Every item has a go-standards source, so none reaches step 3.** A8 and A9 are also Go team practice. A12 is Go team practice in its corrected reading.
2. **Existing tools already cover part of the list in repos that use the github-actions-align templates:**
   - A8 is the `tidy:check` task.
   - A9 is the `vuln` task.
   - A4's "a `ci` task exists" clause is covered because `ci-test.yml` runs `task ci`, and Task exits 200 when a task is missing.
   - A3's "the example compiles" clause is covered by `go test ./...`.
   - A5 needs one flag on golangci-lint.
   - fleet-cli is on GitLab and has neither `.taskfiles/` nor a tidy check. A4 is the item that brings A8 and A9 to it.
3. **Two stated mechanisms are wrong:** A10's `go list -f '{{.CgoFiles}}'`, and A12 read as "the directory must exist". Corrections are under each item.
4. **Recommended home for each check.** The checker is "not yet designed", so this is input to its design, not a decision.
   - **A1, A2, A3 as tricorder-module rules.** These checks are about Go packages and allow justified variations.
     - D234 already expects this: "D234's layout lets its checks join `tricorder-module` later as new rule packages".
     - `//tricorder:ignore <rule> // <why>` gives the justification §2 asks for.
     - A2 can share `versionvars`' exemption list instead of copying it into shell (DRY tier A: one path contract).
   - **A4, A5, A7, A10, A11, A12 as tasks in the fleet `.taskfiles/` templates and in go-tricorder's own copy.** These checks are about files, git and the toolchain.
   - A1–A3 reach the fleet only after B6 wires tricorder-module in.
5. **RULES.md coverage.** Only GS-36 names the repo checker; SR-7 names "taskfile `test`". A1–A9, A11 and A12 have no row. Each check that ships should add a GS row in the same commit, as RULES.md's maintenance rule requires.

### A1: no `pkg/`
- **Objective:** report a generic `pkg/` directory that holds library packages.
- **Step:** 2
- **Verdict:** APPLY
- **Evidence:**
  - go-standards §2:92: "Library code lives in named domain packages (`core/`, `sdk/`, `engine/`), **not** a generic `pkg/`."
  - go-standards §2:72: "Variations are allowed but must be justified."
  - Step 1 checked and not met:
    - https://go.dev/doc/modules/layout never mentions `pkg/`.
    - rsc, golang-standards/project-layout#117 (2021-04-09): "the vast majority of packages in the Go ecosystem do not put the importable packages in a pkg subdirectory". This describes common practice; it is not a rule.
- **Existing coverage:** none.
  - revive v1.17.0 is the version golangci-lint v2.14.0 uses. Its `package-naming` rule (`rule/package_naming.go:76-79,265`) forbids only a package *named* `pkg` in a directory not named `pkg`.
  - In `pkgprobe` (stock golangci-lint 2.15.0), `pkg/doc.go` (`package pkg`) and `pkg/foo` were not reported. Only `pkgtop/doc.go` was.
  - No sample repo has `pkg/` (0 of 4), so this check is preventive.
- **What to do:**
  - Add a tricorder-module rule, for example `pkgdir`.
  - It reports each main-module package whose module-relative path contains a `pkg` element at any depth (so `internal/pkg/` counts too). The finding sits at the package clause of the package's first file.
  - Size M: rule package, fixture module, Doc, generated TM row, GS row.
  - Lands in: tricorder-module.
- **Unverified:** the "any depth" scope is my reading of "a generic `pkg/`".

### A2: `cmd/<bin>/main.go`
- **Objective:** every binary's main package sits at `cmd/<bin>/` and has a `main.go`.
- **Step:** 2
- **Verdict:** APPLY
- **Evidence:**
  - go-standards §2:76: "`cmd/<binary>/        # main.go entry points, one dir per binary`".
  - go-standards §6:302: "**Root command** lives in `cmd/<binary>/main.go`."
  - go-standards §2:72: variations must be justified.
  - Step 1 checked and not met. go.dev/doc/modules/layout:
    - It allows a main at the root: "The simplest program can consist of a single Go file where `func main` is defined."
    - It treats the file name as a convention: "this is just a convention. The “main” file can also be called `modname.go` … or anything else."
    - It recommends `cmd/` only for some repos: "it’s very useful in a mixed repository that has both commands and importable packages".
- **Existing coverage:**
  - Nothing enforces the location.
  - `versionvars` already decides which `package main` is a released binary. Its `exempt` function (`analyzers/versionvars/versionvars.go:79-90`) skips the path elements `examples`, `tools`, `hack` and `internal`.
  - Sample: fleet-cli's only binary is a root `main.go` (`go list` shows `example.com/fleet-cli [main.go]`). go-tricorder, stormglass and diyddns conform.
- **What to do:**
  - Add a tricorder-module rule, for example `cmdlayout`.
  - It reports a non-test `package main` that is not exempt and either:
    - does not sit at `…/cmd/<name>/`, or
    - has no `main.go` that declares `func main`.
  - The finding sits at the package clause.
  - Move `exempt` into a shared internal helper that both rules use. Note that it matches the module path as well (`exempt(pass.Pkg.Path())`).
  - Recommendation: treat any directory whose parent is named `cmd` as valid. go-tricorder's `docs/proposed/snippets/cmd/server` then passes. A strict "module-root `cmd/`" reading would report it.
  - For fleet-cli: run `git mv main.go cmd/fleet-cli/main.go` and update its build path, or add a justified directive.
  - Size M.
  - Lands in: tricorder-module, plus a helper shared with versionvars.
- **Unverified:** none.

### A3: `examples/<name>/` as `package main` in the main module, with a README (D24)
- **Objective:** `examples/<name>/` is `package main` inside the main module (no nested go.mod) and has a README.
- **Step:** 2
- **Verdict:** APPLY
- **Evidence:**
  - go-standards §2:94: "Larger runnable programs live in `examples/<name>/` as `package main` **inside the main module** — no nested `go.mod`…"
  - go-standards §11.4:600-601: "Lives inside the main module as `package main` (no nested `go.mod`)." and "Has a short README explaining what it demonstrates."
  - D24 (`docs/designs/2026-09-27-go-tricorder-design.md:78`): "User decision".
  - No Go team source prescribes an `examples/` directory.
- **Existing coverage:**
  - Compiling is already enforced. In `exprobe`, a type error in an in-module `examples/broken/main.go` makes `go test ./...` exit 1 with "[build failed]", and `go vet` fails too.
  - The baseline lints `examples/` (`config/golangci.yml:471`; floor-check item 8).
  - Not covered: a nested module escapes every check. With `examples/nested/go.mod` and a type error, `go test ./...` and `go build ./...` both exit 0, and `go list ./...` leaves it out.
  - No sample repo has `examples/` (0 of 4).
- **What to do:**
  - Add a tricorder-module rule, for example `examplelayout`, over `<module root>/examples/*`. It reports:
    - a `go.mod` in any example directory, with no suppression (D24 is a user decision);
    - a Go package directly in `examples/<name>/` that is not `package main`;
    - an `examples/<name>/` with no `README.md`.
  - Size M.
  - Lands in: tricorder-module.
- **Unverified:** whether tricorder-module's text and SARIF output render a finding positioned in `go.mod` (a non-Go file) cleanly. Not tested.

### A4: lowercase `taskfile.yml` + `.taskfiles/` (D11)
- **Objective:** a lowercase `taskfile.yml` plus `.taskfiles/`, following the github-actions-align contract (`task ci`).
- **Step:** 2
- **Verdict:** APPLY
- **Evidence:**
  - go-standards §2:95: "Every project has a lowercase `taskfile.yml` (plus `.taskfiles/`) implementing the github-actions-align contract: `task ci` runs everything CI runs, and `build`, `test`, `lint` exist."
  - go-standards toolchain table, line 26.
  - D11 (design doc, line 65): "User decision". It has no restriction on where the repo is hosted.
  - Step 1 checked and not met. Task v3.54.0 docs (`running-tasks.md`): "Task looks for these names in order of priority: `Taskfile.yml`, `taskfile.yml`, `Taskfile.yaml`, …". Task's own convention is the capitalised name.
- **Existing coverage:** partial.
  - `templates/workflows/ci-test.yml` runs `task "${TASK}"` with the default `ci`, and `task nosuchtask` exits 200. So "a `ci` task exists" is enforced wherever those workflows are installed.
  - The github-actions-align audit mode reports "`taskfile.yml` casing and required targets", but someone has to run it by hand.
  - Nothing enforces the casing, `.taskfiles/`, or the `lint`, `test` and `build` tasks.
  - Sample: stormglass and diyddns pass. fleet-cli (GitLab CI) has no `.taskfiles/`, no `ci` task, and no tidy check.
- **What to do:**
  - Add a task to `.taskfiles/repo.yml`, run from `repo:ci`. It checks three things:
    1. `git ls-files --error-unmatch taskfile.yml` succeeds, and none of Task's other seven file names is tracked at the root. Use git, not `test -f`:
       - On this Mac's APFS, `test -f taskfile.yml` is true when the file is `Taskfile.yml`.
       - Task's JSON reports go-tricorder's `taskfile.yml` as `Taskfile.yml`.
    2. `.taskfiles/repo.yml` is tracked, and `.taskfiles/go.yml` is tracked when there is a `go.mod`.
    3. `task --list-all --json | jq` lists `ci`, `lint`, `test` and `build`.
  - fleet-cli adopts the contract (one repo of churn).
  - Size S.
  - Lands in: the fleet template `.taskfiles/repo.yml` and go-tricorder's copy.
- **Unverified:** that jq ships on ubuntu-latest. I inferred it from `ci-build.yml` calling `jq`.

### A5: `.golangci.yml` at the repo root
- **Objective:** the repo root holds `.golangci.yml`.
- **Step:** 2
- **Verdict:** APPLY, by enabling an existing tool.
- **Evidence:** go-standards §8.5:406: "Every project includes `.golangci.yml` (copied from go-tricorder's `config/golangci.yml` …) and `.custom-gcl.yml`".
- **Existing coverage:** golangci-lint fails open today.
  - With no config, `golangci-lint run` exits 0 using its defaults ("No issues found").
  - Its config search climbs to `/` and `$HOME` (`-v` shows "Config search paths: [./ … /tmp / ~]").
  - With `-c .golangci.yml`, a missing file exits 3: "can't read viper config: open .golangci.yml: no such file or directory".
  - `.custom-gcl.yml` is already enforced: without it, `golangci-lint custom` exits 3 with "configuration file not found".
  - All four sample repos have a root `.golangci.yml`; go-tricorder's is a symlink.
- **What to do:**
  - Add `-c .golangci.yml` to `lint`, `fmt` and `fmt:check` in the fleet `.taskfiles/go.yml` and in go-tricorder's copy. No checker code is needed.
  - Checking that the file *is* the tricorder baseline belongs to fleet integration (D12). The yq approach in `floor-check.sh` could serve later.
  - Size S.
  - Lands in: the fleet template and go-tricorder's `.taskfiles/go.yml`.
- **Unverified:** the flag on `bin/custom-gcl`. I tested only the stock v2.15.0 binary.

### A6: README section order (§11.1)
- **Objective:** READMEs follow the section order in go-standards §11.1.
- **Step:** 2
- **Verdict:** ASK
- **Evidence:**
  - go-standards §11.1:565: "Every project's README opens with:" then seven items: hook, Quick Start, Prerequisites, link to `examples/`, Architecture, Installation/build, Contributing.
  - Appendix H gives the headings: `## Quick Start`, `## Prerequisites`, `## Examples`, `## Architecture`, `## Installation`, `## Contributing`.
  - No Go team or Go linter source prescribes README sections.
  - An existing tool does this: markdownlint MD043 (`doc/md043.md`): "This rule is triggered when the headings in a file do not match the array of headings passed to the rule". `match_case` defaults to false, and `*` means "zero or more unspecified headings".
  - Sample: 0 of 4 READMEs follow §11.1.
    - go-tricorder: Quick start / Suppress or disable a rule / tricorder-module / Development
    - stormglass: What it does / Features / Quick start / How it works / Documentation / Credits
    - fleet-cli: Install / Commands / Documentation / Module path / Container image
    - diyddns: Table of Contents / What It Does / Quick Start / How It Works / Development / Documentation / Credits / License
- **Why ASK:**
  - Every sampled README would be rewritten (large fleet churn).
  - §11.1 leaves the check's spec open:
    - exact headings or synonyms such as "Install" or "How it works";
    - whether other sections may sit between the required ones;
    - whether `## Examples` is required in a repo with no `examples/`.
- **Question:** "No README in the sample follows §11.1. Should the check require Appendix H's six `##` headings, in order, in every repo (which rewrites all four READMEs), and with which leniencies?"
- **Recommendation:**
  - Yes. Run markdownlint-cli2 with only MD043 enabled on `README.md`.
  - Headings: `["?", "*", "## Quick Start", "*", "## Prerequisites", "*", "## Examples", "*", "## Architecture", "*", "## Installation", "*", "## Contributing", "*"]`, case-insensitive.
  - Drop `## Examples` from the repo's copy when the repo has no `examples/`.
  - Pin the tool in the setup action. This adds a Node tool to the fleet.
  - Size: S for the task, M for the four README rewrites.
  - Lands in: the fleet `.taskfiles/repo.yml`.
- **Unverified:**
  - MD043 was not run against these READMEs (it needs npm from the network).
  - Whether `?` matches the H1 title.
  - Whether Node is on ubuntu-latest.

### A7: no `vendor/`
- **Objective:** no `vendor/` directory in committed code.
- **Step:** 2
- **Verdict:** APPLY
- **Evidence:**
  - go-standards §10:495: "**No vendored directories** in committed code. Use Go modules."
  - Step 1 checked and not met. https://go.dev/ref/mod#vendoring treats vendoring as supported: "Vendoring may be used to allow interoperation with older versions of Go, or to ensure that all files used for a build are stored in a single file tree."
  - The same page sets the scope:
    - "the `go` command ignores vendor directories in locations other than the main module's root directory"
    - a root `vendor` "will be used automatically if the `go` version … is `1.14` or higher".
- **Existing coverage:** preventive only.
  - The fleet `gitignore.go` fragment lists `vendor/`, and stormglass and diyddns carry it at line 51.
  - That does not stop `git add -f`. In the probe, `git ls-files -- vendor` listed a force-added file.
  - No linter checks this. No sample repo has `vendor/` (0 of 4).
- **What to do:**
  - Add a task to the fleet `.taskfiles/go.yml`, run from `go:ci`.
  - It fails if `git ls-files -- vendor` prints anything at the root of any tracked `go.mod` outside `testdata/`.
  - Size S.
  - Lands in: the fleet template.
- **Unverified:** none.

### A8: `go mod tidy -diff` is clean
- **Objective:** go.mod and go.sum are tidy.
- **Step:** 1
- **Verdict:** APPLY. It is already enforced.
- **Evidence:**
  - https://go.dev/doc/modules/managing-dependencies: "To keep your managed dependency set tidy, use the `go mod tidy` command."
  - `go help mod tidy`: "The -diff flag causes tidy not to modify go.mod or go.sum but instead print the necessary changes as a unified diff. It exits with a non-zero code if the diff is not empty."
  - go-standards §10:494.
- **Existing coverage:** full wherever the template is installed.
  - The template's `tidy:check` task runs `go mod tidy -diff` in `go:ci`. go-tricorder runs it, as do stormglass (line 32) and diyddns (line 51).
  - fleet-cli has no tidy check at all; A4 fixes that.
- **What to do:**
  - Build nothing, and don't re-run tidy from the checker (one runner).
  - Add a RULES.md GS row ("taskfile `tidy:check`", NOT-STATIC, like SR-7).
  - Size S.
  - Lands in: docs.
- **Unverified:** none.

### A9: `govulncheck` passes
- **Objective:** govulncheck reports no vulnerabilities.
- **Step:** 1
- **Verdict:** APPLY. It is already enforced.
- **Evidence:**
  - https://go.dev/doc/security/best-practices: "You can use govulncheck, backed by the Go vulnerability database, to scan your code for vulnerabilities…" and "Govulncheck can also be integrated into CI/CD flows."
  - https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck: "exits unsuccessfully if there are [vulnerabilities]", but "also exits successfully if the 'format -json' ('-json'), '-format sarif', or '-format openvex' is provided".
  - go-standards §15:866.
- **Existing coverage:** full wherever the template is installed.
  - The template's `vuln` task runs `govulncheck ./...` in text mode.
  - The setup action pins it (`VERSION: v1.1.4`, with a `# renovate:` annotation).
  - fleet-cli runs its own pinned copy (v1.7.0).
- **What to do:**
  - Build nothing.
  - Add a GS row ("taskfile `vuln`") that notes the JSON/SARIF exit-0 trap.
  - Size S.
  - Lands in: docs.
- **Unverified:** none.

### A10: no cgo (GS-36)
- **Objective:** no cgo, checked with `go list -f '{{.CgoFiles}}'`.
- **Step:** 2
- **Verdict:** APPLY, with a corrected mechanism.
- **Evidence:**
  - go-standards §9.3:472: "**`CGO_ENABLED=0` by default.**"
  - go-standards §9.3:478: "CGO is permitted only when there is no pure-Go alternative for a hard requirement. Adding CGO requires explicit justification in a commit message or ADR." So justified exceptions are allowed.
  - §9.3's examples are dependencies ("SQLite → `modernc.org/sqlite` (not `mattn/go-sqlite3`)"), so dependencies are in scope.
- **Existing coverage:**
  - GS-36 (RULES.md:242) names `go list -f '{{.CgoFiles}}'` and nothing runs it. depguard cannot do this (coverage.md:30).
  - Probes show the stated command misses cgo in several cases:
    - **Cgo turned off:** the `cmd/cgo` doc says cgo "is disabled by default when cross-compiling as well as when the CC environment variable is unset and the default C compiler … cannot be found". With `CGO_ENABLED=0`, the listing drops a cgo-only package entirely, and an optional cgo file moves to IgnoredGoFiles.
    - **Another GOOS:** on darwin, a `//go:build linux` file with `import "C"` is ignored.
    - **Dependencies:** in a fleet-cli copy, `./...` CgoFiles is empty. But `go list -deps -f '{{if and (not .Standard) .CgoFiles}}…'` finds `github.com/1password/onepassword-sdk-go/internal [shared_lib_core_unix.go]`. fleet-cli sets `CGO_ENABLED: '1'`, and its README says "CGO is required (the the signing agent SDK forces it on darwin/linux)".
    - **grep is no substitute:** a grouped import that includes `"C"` compiles, and `grep '^import "C"'` misses it.
    - **A11's matrix doesn't catch it either:** `CGO_ENABLED=0 go build ./...` skips an unimported cgo-only package and exits 0.
- **What to do:**
  - Add a task to the fleet `.taskfiles/go.yml`, for example `cgo:check`, run from `go:ci`:
    - For each GOOS in linux and darwin, run `CGO_ENABLED=1 GOOS=$os go list -e -deps -f '{{if and (not .Standard) .CgoFiles}}{{.ImportPath}} {{.CgoFiles}}{{end}}' ./...` and take the union of the output.
    - Fail on any line that is not in a per-repo allowlist variable. Each allowlist entry carries a `# why` comment, which is §9.3's justification.
  - `go list` needs no C compiler: with `CC=/nonexistent/cc`, all three probe packages were listed and the command exited 0.
  - `not .Standard` is required, because with cgo on, `runtime/cgo`, `net` and `os/user` all have CgoFiles.
  - Update GS-36.
  - Size S.
  - Lands in: the fleet template.
  - Related template gap: §9.3 says built binaries stay `CGO_ENABLED=0`, but the template's `build` task sets no `CGO_ENABLED`. Appendix G does set it. This is a fleet integration item, size S.
- **Unverified:**
  - That a linux binary built with `CGO_ENABLED=1` that imports `net` is dynamically linked. I did not build one.
  - That the the signing agent SDK is fleet-cli's only cgo path.

### A11: cross-compile matrix
- **Objective:** every binary cross-compiles to the four required targets.
- **Step:** 2
- **Verdict:** APPLY
- **Evidence:**
  - go-standards §9.4:486: "All binaries must cross-compile to at least `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64` without code changes."
  - `go help build`: build "discards the resulting object, serving only as a check that the packages can be built."
- **Existing coverage:**
  - None for Go code. The template's `ci-build.yml` builds images only, for `linux/amd64,linux/arm64`, and only in service repos.
  - Cost on go-tricorder: 1–2 s per target, and about 1 s total for all four with a warm cache. All exited 0.
- **What to do:**
  - Add a task to the fleet `.taskfiles/go.yml` in `go:ci`: `for t in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do CGO_ENABLED=0 GOOS=${t%/*} GOARCH=${t#*/} go build ./... || exit 1; done`.
  - Set `CGO_ENABLED=0` explicitly, because cgo defaults on for the native target and off for the others.
  - Build `./...`, not `./cmd/...`, because library repos have no `cmd/`.
  - The matrix cannot see a cgo need that only shows at run time. The SDK's `client_builder_no_cgo.go:1,10` is a `!cgo` stub that compiles and returns "requires CGO" when called. A10 catches that case.
  - Size S.
  - Lands in: the fleet template.
- **Unverified:** the cold-cache time.

### A12: `testdata/fuzz` committed
- **Objective:** keep `testdata/fuzz` committed.
- **Step:** 1, in the corrected reading below.
- **Verdict:** APPLY
- **Evidence:**
  - https://go.dev/doc/security/fuzz/ says the seed corpus includes "the files in the testdata/fuzz/{FuzzTestName} directory … run by default with `go test`, whether fuzzing or not".
  - On a failure, the same page says "The fuzzing engine wrote this failing input to the seed corpus … serving as a regression test", and to "submit the patch with the new testdata file acting as your regression test".
  - Its glossary says the generated corpus "is stored in `$GOCACHE`/fuzz. These entries are only used while fuzzing."
  - go-standards §8.6:418.
- **Correction:** the directory appears only after a fuzzing failure, so "committed" cannot mean "must exist".
- **Existing coverage:** none.
  - The fleet `.gitignore` template ignores neither `testdata/` nor corpus file names.
  - No `func Fuzz` exists in the corpora, so this check is preventive.
- **What to do:**
  - Add a task to the fleet `.taskfiles/go.yml` in `go:ci`. It checks two things:
    1. For each directory with a `_test.go` that declares `func FuzzXxx(… *testing.F)`, `git check-ignore -q <dir>/testdata/fuzz/<FuzzXxx>/x` must exit 1. This works on paths that don't exist yet (probe).
    2. `git ls-files --others --exclude-standard -- ':(glob)**/testdata/fuzz/**'` must print nothing. It lists only untracked files, not staged ones (probe). It catches problems on local `task ci` runs; a CI checkout has no untracked files.
  - The "parsers get a Fuzz test" clause stays NOT-STATIC.
  - Size S.
  - Lands in: the fleet template.
- **Unverified:** none.

## Summary

| ID | Step | Verdict | Size | Lands in |
|---|---|---|---|---|
| A1 | 2 | APPLY | M | tricorder-module rule |
| A2 | 2 | APPLY | M | tricorder-module rule + helper shared with versionvars |
| A3 | 2 | APPLY | M | tricorder-module rule |
| A4 | 2 | APPLY | S | fleet `.taskfiles/repo.yml` |
| A5 | 2 | APPLY | S | `-c` flag in fleet and own `.taskfiles/go.yml` |
| A6 | 2 | ASK | S + M | fleet `.taskfiles/repo.yml` (MD043) |
| A7 | 2 | APPLY | S | fleet `.taskfiles/go.yml` |
| A8 | 1 | APPLY (already enforced) | S | docs (RULES.md row) |
| A9 | 1 | APPLY (already enforced) | S | docs (RULES.md row) |
| A10 | 2 | APPLY (corrected mechanism) | S | fleet `.taskfiles/go.yml`; GS-36 |
| A11 | 2 | APPLY | S | fleet `.taskfiles/go.yml` |
| A12 | 1 | APPLY (corrected reading) | S | fleet `.taskfiles/go.yml` |

**Step 3 items:** none.
**ASK:** A6.

**Parked:**
- `versionvars.exempt` also matches the module path, so a module path that contains `tools`, `hack`, `examples` or `internal` exempts every main package. I read this in the source but did not probe it.
- Freshness of the template's govulncheck pin (v1.1.4) is unchecked; use renovate-local.
- The template's `build` task lacks `CGO_ENABLED=0` (see A10).
