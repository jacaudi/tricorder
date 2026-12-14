# Developing tricorder

This page is a task guide for working on tricorder itself: the tools it needs, the commands CI
runs, where the code lives, and how to add a rule.

## Prerequisites

- Go 1.26 or later.
- [Task](https://taskfile.dev) 3.x, yq v4, govulncheck, yamllint, Node.js (`npx`), and the
  network.
- [Bun](https://bun.sh), the version `packageManager` names in `scripts/commits/package.json`:
  `task ci` installs and tests the commit message check with it.

## Build and Test

`task ci` runs everything CI runs, except the commit check: `task ci` runs only its unit tests,
and CI's `commits` job runs the check on the branch's commits and on main's squash message. Build tricorder's own binaries into `bin/` with `task build`.
What is done and what is next is in the [roadmap](roadmap.md).

## Continuous Integration

`.github/workflows/ci.yaml` runs on every branch push. `commits` runs first and checks the
branch's commit messages (see [Commit Messages](#commit-messages)). `test` runs `task ci`, which also audits
the workflows with zizmor when they change. When the branch has an open pull request (a draft counts), or
on `main`, `build` builds the multi-arch image to GHCR, signs it with keyless cosign and attaches an SBOM
per platform and SLSA provenance as attestations (go-standards §9.5;
[Verify the Image](deployment.md#verify-the-image)), and
`smoke` runs `task smoke` against it: `tricorder version`, then an MCP `initialize` over stdio and
over HTTP, with `/healthz` and `/readyz`. On `main`, `release` runs release-please; when it cuts a
release, the tagged image is built and smoked again. `ci` is the one check to require: it fails
unless every stage passed, or build and smoke were skipped because no PR is open. Renovate puts patch
updates and digest updates of 1.0+ versions on branches of their own, never with a minor or major
update, and turns on GitHub auto-merge for them, so GitHub merges each PR as soon as `ci` passes
and the branch is up to date; 0.x, minor and major updates wait for the owner. Renovate leaves
alone the direct requires that golangci-lint's own `go.mod` also requires, because `TestGoModPins`
caps them; they move by hand with a golangci-lint bump (`docs/roadmap.md`, "Bumping
golangci-lint"). Patch updates wait three days after release, but that minimum release age does not
protect digest updates: a force-pushed tag ages from its original release date. Renovate opens a
security PR for a vulnerable require, direct or indirect, from OSV; it also reads GitHub's
Dependabot alerts as a second source once the owner turns on the dependency graph and Dependabot
alerts. The PR opens at once, without the three-day wait, and waits for the owner, except a Go
toolchain patch (below). The ten modules
the `enabled: false` rule lists, eight direct and two indirect, get none. Another capped indirect
require (`golang.org/x/text`, `golang.org/x/sys` and others at golangci-lint's version) does get
one; a fix past that version fails `TestGoModPins` until the golangci-lint bump, and the failing
PR is the signal. A Go standard-library advisory raises a security PR for the `toolchain` line
alone, outside the `go-toolchain` group. A patch-level one (1.27.4 to 1.27.5) turns on GitHub
auto-merge like any patch update, so it lands once `ci` passes: until it does, govulncheck fails
every PR. If that toolchain needs a newer golangci-lint, the PR fails CI and waits for the owner to
move golangci-lint and govulncheck with it. `task ci`'s
govulncheck fails only when tricorder calls the vulnerable code; it counts the rest in its summary.

Run the smoke locally with a release-shaped version (main.go's default, `dev`, fails the smoke's
version check):

```sh
podman build --build-arg VERSION=v0.0.0-dev -t localhost/tricorder:dev .
CONTAINER_CLI=podman IMAGE=localhost/tricorder:dev task smoke
```

If host port 18080 is busy, pick another with `SMOKE_PORT`, for example `SMOKE_PORT=18081`.

`build` pushes the image, and its tags (`sha-…`, `latest` on `main`, the version tags on a release)
move to the new digest before the SBOM, attestation and signing steps run. A Sigstore, GitHub
attestation API or GHCR outage in those steps therefore fails the job and leaves the tags on an
unsigned, unattested digest. Re-run the failed job with `gh run rerun <run-id> --failed`. For a
release, `release-republish` with mode `rebuild` also repairs the image (a retag would copy that
release run's `sha-…` image, which the outage left unsigned), but not the chart: `release-chart`
needs `release-image` and `release-republish` never publishes the chart, so only re-running the
failed run publishes it. A re-run builds a new digest, because the build
stamps the run's time into the binary (`DATE`, `ci-build.yml`), and moves the tags to it. That
follows from the workflow; it has not been watched on a live re-run.

## Commit Messages

Every commit subject is `type(scope): subject`: the PR title, the squash subject and every branch
commit ([go-standards §9.6](standards/go-standards.md#96-commit-messages)). This is jacaudi's rule
on top of [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/#specification),
where the scope is optional. The check fails a subject with no scope or a blank one (`fix: x`,
`deps( ): x`), one with no description after `: ` (`feat(cmd):`), and a branch commit whose
subject is not conventional at all (`wip`, a merge, `Apply suggestions from code review`). The
bots follow it: Renovate writes `deps(<manager>): …` (`deps(gomod):`, `deps(dockerfile):`),
except that a package rule scopes updates from the custom regex manager by datasource
(`deps(github-releases): …`), and release-please titles its PR
`chore(release): release <version>`. An update only CI uses reads `ci(<manager or datasource>): …`
instead, hidden, and one the image or chart uses stays `deps`, decided by output as `build` is
below; the publish-path actions are `deps` in a group of their own and the go-toolchain group is
`deps` as a whole, since Renovate types a group with one `ci` update `ci` (#122). Update a
branch that falls behind main by rebase (`gh pr update-branch --rebase`, or Renovate's and
release-please's own rebase), never with a merge commit, the release PR included: the check fails
a `Merge branch …` subject, and `ci`, which needs `commits`, is the required check. GitHub's
Revert button and `git revert` write `Revert "<original subject>"`, which the check fails:
reword it to `revert(<scope>): <original description>`, naming the reverted commit in a
`Refs: <sha>` footer or a `This reverts commit <sha>.` body line, as the
[Conventional Commits FAQ](https://www.conventionalcommits.org/en/v1.0.0/#how-does-conventional-commits-handle-revert-commits)
recommends; `revert` is a shown changelog section here.

`build` and `ci` classify changes to the build and release machinery; a change to the product's
code or documentation keeps its own type (`feat`, `fix`, `perf`, `refactor`, `docs`, `test`), even
documentation the image embeds, such as the skills' references. Among machinery changes, `build`
is decided by output, not by which file changed: a changelog lists notable changes
([Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/)), and a release whose outputs are
identical has none. `feat`, `fix` and `perf` describe the product and come first; adding an
artifact users install or run, such as the Helm chart, is `feat`. `build(<scope>)` is any other
change to what users get: an artifact's contents, its signatures, SBOMs or provenance, or where and
under which tags it is published (#102's signed images with SBOM and provenance would have been
`build(supply-chain)`). The release notes show it under "Build and Release", and a build-only
change opens a release PR for a patch bump. `ci(<scope>)` is a change to the build machinery that
leaves those outputs the same (a stricter Dockerfile check, a `.dockerignore` line that drops
nothing shipped), plus test and lint jobs, lint settings for this repo's own checks (hadolint,
yamllint, zizmor and the like), the commit check, this repo's Renovate config (which writes the
`deps` and `ci` types) and release-PR mechanics; the notes hide it, with `test`, `chore` and
`style`. `docs` is shown: `docs(standards)` and `docs(rules)` under "Standards", any other scope
under "Documentation" (the scope match is exact), and any `docs` commit opens a release PR for a
patch bump, since the skills embed the standards and `RULES.md` and ship in the binary.
`CHANGELOG.md` is the record of a standards change; its reason goes in the PR body and the
commit body (#155).
`config/golangci.yml` ships to consumers, the baseline they copy, so a change to it, comments
included, is `feat(config)` or `fix(config)`, whatever else the commit does. Split a change that
fits more than one type into separate PRs whenever possible
([Conventional Commits FAQ](https://www.conventionalcommits.org/en/v1.0.0/#what-do-i-do-if-the-commit-conforms-to-more-than-one-of-the-commit-types)).
A commit that still mixes types takes the one the release notes show, the first of `feat`,
`fix`, `perf`, `build`, `refactor`: a `docs` change that also refactors code is `refactor`, and a
change that touches what users get is `build`. This is jacaudi's rule (#111), adapted from Angular's guidelines with three
departures: dependency bumps are `deps`, workflow changes to what users get are `build`, and build
machinery that leaves the outputs the same is `ci`. The check cannot tell which type a change needs
(go-standards §9.6), but on branches and on main's squash message it fails a body line that
parses as a header of a shown type (`build`, `deps`, `docs`, `feat`, `fix`, `perf`,
`refactor`, `revert`), or of any type when it carries a `BREAKING CHANGE` or `Release-As` note, which
release-please would read as its own changelog entry, and any message that does not parse.

Reverting `pull-request-title-pattern` in `.github/release-please-config.json` to an unscoped
pattern while a `chore(release): release <version>` PR is merged but not yet tagged strands that
release: the restored pattern no longer parses the PR's title, and release-please's fallback,
`chore: release ${branch}`, does not match a scoped title (release-please 17.6.0
`strategies/base.js:364-370`). Revert the pattern only when no release PR is merged and untagged.
To recover a stranded release, retitle the merged release PR to match the restored pattern and
re-run the release job of main's CI run.

release-please builds the changelog from main's commit messages with its own parser. No body
line may be one that parser reads as a commit header, and every message must parse, or the
changelog gains an entry or loses one. `task repo:commits:check` checks a branch's commits;
main gets the squash message written at merge time, so save that subject and body to a file and
run `task repo:commits:check-message FILE=<file>` on it before `gh pr merge`.

## Repository Layout

```text
config/                  the baseline golangci.yml that repos copy
plugin/                  the golangci-lint module plugin, tricorder: the one public package
internal/analyzers/      one analyzer per rule, which the plugin runs
cmd/tricorder/           tricorder module, the rules that need the whole module (internal/modrules/),
                         and tricorder mcp, an MCP server for the Agent Skills in internal/skills/
docs/examples/           custom-gcl.yml and the config, CI and deployment examples; task examples:check
                         renders the chart with helm-values.yaml
docs/standards/          go-standards, the canonical copy; snippets/ is its compiled reference code
                         (kept beside the text it illustrates: a justified §2 variation)
```

A golangci-lint plugin sees one package at a time, so rules such as "an exported interface with
one implementation" run in `tricorder module` instead. The skills and the server are described in
[Skills](skills.md) and [MCP Server](mcp-server.md).

## Add a Rule

A new rule is a package under `internal/analyzers/` (or `internal/modrules/` for a module-wide
rule), one line in its `All()`, and its `RULES.md` row, in one commit. The rule's `Doc` is one
sentence, a blank line, then the detail; the `RULES.md` tables come from the titles, and
`go test -run TestRulesTableIsCurrent ./internal/repo -update` regenerates them.

[← Back to README](../README.md)
