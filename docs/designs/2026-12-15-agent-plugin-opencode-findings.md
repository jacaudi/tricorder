# OpenCode plugin verification: findings

Date: 2026-12-15 · Settles design §5.3 open items 1–5 · OpenCode 2.4.2, bun 1.4.5.

**Isolation.** Every probe ran under `env -i` with:

- a private `HOME`;
- private `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_CACHE_HOME` and `XDG_STATE_HOME` under `/mnt/scratch/oc-verify`;
- no `OPENCODE_*` variables.

Servers were either `opencode api --standalone` or `opencode serve --port 47811 --hostname 127.0.0.1`, stopped by PID. The image's read-only `/etc/opencode/opencode.json` still loads, so the sandbox saw its plugins (superpowers, memini). Nothing reached the live service: `opencode plugin list` without `--standalone` failed with "Managed service port 49374 … is already in use", which shows it never connected.

The probe repo had the design §5.3 root `package.json` (`files`, `exports`, `packageManager`) and one skill.

Skill lists were read with `GET /api/skill?location[directory]=<dir>` and plugin status with `GET /api/plugin?location[directory]=<dir>`, using the server's printed password over basic auth (user `opencode`).

## Item 3: a plain default export

**Observed:** `export default { id: "probe", async setup(ctx) { … } }` loads. Its `ctx.skill.transform(e => e.add({ id, name, description, path, content }))` registration appears in `/api/skill`.

**Decision:** the design default holds. There is no `@opencode/plugin` dependency and no root `bun.lock`.

## Item 1: what `setup` and the transform editor see

**Observed:** with a dummy `use-modern-go/SKILL.md` on disk:

| Where | Skill ids seen | `use-modern-go` |
|---|---|---|
| `setup` → `ctx.skill.list()` | `opencode`, `report` (2) | no |
| transform editor `list()` / `get("use-modern-go")` (each replay) | `opencode`, `report` / `null` | no |
| `ctx.skill.list()` 3 s after `setup` returned (`setTimeout`) | 21, all of them | **yes** |
| `GET /api/skill` after start-up | all, including `probe` and `use-modern-go` | yes |

A `setup` that polled `ctx.skill.list()` for up to 8 s never returned a result. The skill registry is built only after every plugin's `setup` returns, so waiting inside `setup` blocks start-up.

**Decision (owner, 2026-12-15): the plugin installs use-modern-go itself.** A start-up check can't work, and the owner rejected docs-only, per-session notes and silent withdrawal. Instead, `setup` downloads JetBrains' skill files at a pinned commit, checks each sha256, caches them, and registers the skill. Probe results in the sandbox:

1. **Clean sandbox (no `use-modern-go` on disk).** The first start fetched `SKILL.md`, `scripts/run-tool.sh`, `scripts/run-tool.ps1` and `scripts/VERSION` from `https://raw.githubusercontent.com/JetBrains/go-modern-guidelines/937827b86eeff98f45150ce00236bc34a30ed20f/plugin/skills/use-modern-go/<file>`. All four digests matched, and `/api/skill` lists `use-modern-go`.
2. **Second start.** The files came from the cache (`$XDG_CACHE_HOME/opencode-tricorder/use-modern-go/<commit>/`), with no fetch.
3. **The user has their own copy** (`~/.config/opencode/skills/use-modern-go`). `/api/skill` holds one `use-modern-go`: the user's (path under `skills/`). The plugin's registration doesn't duplicate it.
4. **Offline first start.** `setup` throws, so (item 4) the plugin shows `failed` with the error and its skills are rolled back. The next start retries.
5. **Where the pin comes from.** `go mod download -json github.com/JetBrains/go-modern-guidelines@v0.1.1` reports `Origin.Hash = 937827b86eeff98f45150ce00236bc34a30ed20f`, and its `Dir` holds the same four files with the same sha256. So `go generate` can derive the pin from Go's checksum-verified module cache. The pinned digests are:

   | File | sha256 |
   |---|---|
   | `SKILL.md` | `333346bebb212d7acded062cdeb1f5a01e421ebdab976c4c4fcb02cca31508f7` |
   | `scripts/run-tool.sh` | `a593b2484834fc7d068e7cbe1a09f92b149ed61b9a07556ea50790d95f50a25b` |
   | `scripts/run-tool.ps1` | `7bd7bd8c8394e9cdbd290251b143e54639e527d52a1099135f1ba91edb5a677b` |
   | `scripts/VERSION` | `d0b4f9120ba026c00fa23cb84b4e1620a2e6436592e58155a5151653179572c0` |

6. **Superseded pin: owner, 2026-12-15, after the plan gate.** At the `v0.1.1` tag, the skill's `scripts/VERSION` still says `v0.1.0`; JetBrains bumped it later.
   - Their plugin release 1.1.1 is commit `40781f167719913666fe2a7dc1c77ea6f256df0a` (2026-08-19, untagged). Its `scripts/VERSION` says `v0.1.1`, and Claude Code users get that release from JetBrains' marketplace.
   - The pin is therefore that commit. `go mod download …@40781f1…` resolves `v0.1.2-0.20260819173952-40781f167719` with `Origin.Hash` equal to the commit.
   - `raw.githubusercontent.com` serves byte-identical files at that commit. The pinned digests are:

   | File | sha256 |
   |---|---|
   | `SKILL.md` | `7a94e3467b184953584c66a96e9afcb35f04c80446369be860e82627a8a61c86` |
   | `scripts/VERSION` | `588f5d8e92b8639ca0f92b568a7f881a32531a06112de4bb7705f4fbeede5ae5` |
   | `scripts/run-tool.ps1` | `7bd7bd8c8394e9cdbd290251b143e54639e527d52a1099135f1ba91edb5a677b` |
   | `scripts/run-tool.sh` | `a593b2484834fc7d068e7cbe1a09f92b149ed61b9a07556ea50790d95f50a25b` |

   The CLI version (`v0.1.1`) is read from that `scripts/VERSION` (design §5.7).

## Item 4: where a thrown `setup` error shows

**Observed:** with `setup` throwing `probe: missing prerequisite`:

- `GET /api/plugin` lists `{"id": "probe", "status": {"status": "failed", "error": "Error: probe: missing prerequisite\n at setup (…server.ts:13:76) …"}}`;
- the server log has `level=WARN message="failed to load plugin" plugin.id=probe cause="…probe: missing prerequisite"`;
- the skill `probe`, registered before the throw, is **removed** from `/api/skill`.

**Decision:** a throw is visible: as the plugin's failed status in the API, which plugin lists and settings read, and in the log. OpenCode also rolls back the plugin's skills. That makes a failed download (item 1's decision) fail cleanly.

## Item 2: where `npx skills add … -g` installs

**Observed:** `npx --yes skills add JetBrains/go-modern-guidelines --skill use-modern-go -g -y` prints `✓ use-modern-go (copied) → ~/.agents/skills/use-modern-go`. The next server start lists `use-modern-go` in `/api/skill`. `-y` skips the prompt.

**Decision:** not needed. The plugin installs the skill itself (item 1), so the docs have no `npx skills add` step. A user who installs it this way anyway gets their copy preferred (item 1, probe 3).

## Item 5: `#semver:^1.1.0`

**Observed:**

- With a `v1.1.0` tag, `opencode plugin add "git+file://<repo>#semver:^1.1.0"` installs, and is recorded verbatim in `plugins`.
- With only `v1.0.0`, the same command fails: `NpmInstallFailedError: … No matching version found for undefined@^1.1.0.`

**Decision:** the design default holds. The docs use `opencode plugin add 'github:jacaudi/tricorder#semver:^1.1.0'`. Before 1.1.0 is tagged it fails cleanly instead of installing a broken plugin.

Amended 2026-12-15 (owner): the OpenCode install line is an exact `#vX.Y.Z` pin inside release-please start/end blocks (README, docs/skills.md, tricorder-lint SKILL.md), and Renovate tracks `skillCommit` via git-refs on JetBrains' main monthly, running `./hack/regenerate.sh` as an allowlisted postUpgradeTask; the JetBrains rule is last with automerge false and minimumReleaseAge null.

Verified 2026-12-15 (controller, same env -i sandbox method): `opencode plugin add "git+file://<repo>#v1.1.0"` against a repo tagged v1.1.0 installs and is recorded verbatim in `plugins`; `#v1.2.0` (no such tag) fails with `NpmInstallFailedError: … The git reference could not be found`.

## Also observed

- `opencode plugin add` has no `--standalone` flag. It writes the sandbox's `opencode.json` and installs into the sandbox's `XDG_CACHE_HOME`.
- A local plugin directory in `plugins` (an absolute path) loads through its `package.json` `exports`, without an install step.
