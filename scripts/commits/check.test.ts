import { expect, test } from "bun:test";
import { tmpdir } from "node:os";
import { DefaultChangelogNotes } from "release-please/build/src/changelog-notes/default";
import { parseConventionalCommits } from "release-please/build/src/commit";
import { buildStrategy } from "release-please/build/src/factory";
import { Manifest } from "release-please/build/src/manifest";
import { setLogger } from "release-please/build/src/util/logger";
import { PullRequestTitle } from "release-please/build/src/util/pull-request-title";
import { TagName } from "release-please/build/src/util/tag-name";
import { Version } from "release-please/build/src/version";
import config from "../../.github/release-please-config.json";
import { checkMessage, commitProblems, entryTypes, extraEntries, parseFailure, problems } from "./check";

const types = entryTypes();

// 87b0c08, #41's squash commit on main: its wrapped line 9 became a "deps" changelog entry.
const pr41 = `ci: adopt the nextdns-operator pipeline and publish a container image (#41)

tricorder adopts nextdns-operator's pipeline (305dd2b): ci.yaml runs task ci on every branch push,
builds and smokes a multi-arch image for open PRs and main, and on main runs release-please, then
the release image and its smoke. release.yml is gone; release-please reads .github/. The image
ghcr.io/jacaudi/tricorder (radar's Dockerfile: BUILDPLATFORM cross-compile, distroless
static:nonroot, CMD ["mcp"]) runs tricorder mcp; task smoke checks version, stdio and HTTP.
go.mod gains toolchain go1.27.4; .github/renovate.json adds Renovate (base, go, helm presets,
deps: prefix, holds for the modules TestGoModPins caps; no automerge yet).

Follow-ups: #40.

Co-Authored-By: Claude Opus <noreply@anthropic.com>
`;

test("#41's wrapped deps: line is its only extra entry, on line 9", () => {
  expect(extraEntries(pr41, types)).toEqual([
    { line: 9, type: "deps", text: "deps: prefix, holds for the modules TestGoModPins caps; no automerge yet)." },
  ]);
});

test.each([
  "BREAKING CHANGE: the config key moved",
  "Co-Authored-By: Claude Opus <noreply@anthropic.com>",
  "Signed-off-by: jacaudi <jacaudi@example.com>",
  "Refs #40",
  "Closes #12",
  "Release-As: 1.2.3",
  "Co-authored-by: Claude Opus <noreply@anthropic.com>",
  "BREAKING-CHANGE: the config key moved",
  "Fixes: #12",
])("footer %p is not an entry", (footer) => {
  expect(extraEntries(`feat: add a rule\n\nSome prose.\n\n${footer}\n`, types)).toEqual([]);
});

test("a hidden type ending a paragraph is not an entry", () => {
  expect(extraEntries("feat: add a rule\n\nSome prose that wraps\nchore: onto this line.\n", types)).toEqual([]);
});

test("a fix: line ending a body paragraph is an entry", () => {
  expect(extraEntries("feat: add a rule\n\nSome prose that wraps\nfix: onto this line.\n", types)).toEqual([
    { line: 4, type: "fix", text: "fix: onto this line." },
  ]);
});

test("a feat(scope): paragraph after a blank line is an entry", () => {
  expect(extraEntries("fix: a bug\n\nSome prose.\n\nfeat(cmd): a second change\n", types)).toEqual([
    { line: 5, type: "feat", text: "feat(cmd): a second change" },
  ]);
});

test("a type in another case is an entry", () => {
  expect(extraEntries("feat: add a rule\n\nSome prose that wraps\nFix: onto this line.\n", types)).toEqual([
    { line: 4, type: "Fix", text: "Fix: onto this line." },
  ]);
});

test("a nested commit is reported on its own line", () => {
  expect(extraEntries("feat: add a rule\n\nBEGIN_NESTED_COMMIT\n  fix: an indented nested commit\nEND_NESTED_COMMIT\n", types)).toEqual([
    { line: 4, type: "fix", text: "  fix: an indented nested commit" },
  ]);
});

test("an entry on no line of its own is reported on line 0 with its parsed header", () => {
  const twice = "BEGIN_NESTED_COMMITfix: twice END_NESTED_COMMIT BEGIN_NESTED_COMMITfix: twice END_NESTED_COMMIT";
  expect(extraEntries(`feat: add a rule\n\n${twice}\n`, types)).toEqual([
    { line: 3, type: "fix", text: twice },
    { line: 0, type: "fix", text: "fix: twice" },
  ]);
});

test("a breaking hidden type is an entry, under BREAKING CHANGES", () => {
  expect(extraEntries("feat: add a rule\n\nSome prose that wraps\nchore!: onto this line.\n", types)).toEqual([
    { line: 4, type: "chore", text: "chore!: onto this line." },
  ]);
});

test("a subject with spacing the parser normalises is its own entry, not an extra", () => {
  expect(extraEntries("fix:  a bug\n\nSome prose.\n", types)).toEqual([]);
});

// f858dac, the squash commit on main: line 123 stops the parser, so release-please dropped the whole commit.
test("f858dac's message is unparsable at line 123, losing its feat entry", async () => {
  expect(parseFailure(await Bun.file(`${import.meta.dir}/testdata/f858dac.txt`).text())).toEqual({
    line: 123,
    type: "feat",
    error: "unexpected token '(' at 123:22, valid tokens [)]",
  });
});

test("an unparsable subject paragraph is a failure even when a later paragraph parses", () => {
  expect(parseFailure("feat: add a rule\n\nstrings.Contains(pair()) has one argument.\n\nfeat(cmd): a second change\n")).toEqual({
    line: 3,
    type: "feat",
    error: "unexpected token '(' at 3:22, valid tokens [)]",
  });
});

test("an unparsable message with a subject that is not conventional is not a failure", () => {
  expect(parseFailure("Merge pull request #1 from jacaudi/topic\n\nstrings.Contains(pair()) has one argument.\n")).toBeUndefined();
});

test("a parsable message is not a failure", () => {
  expect(parseFailure("feat: add a rule\n\nSome prose.\n")).toBeUndefined();
});

test("a type line in the middle of a paragraph is not an entry", () => {
  expect(extraEntries("feat: add a rule\n\nSome prose\nfix: in the middle\nmore prose.\n", types)).toEqual([]);
});

test("an entry is reported on the line release-please reads, not an earlier mid-paragraph one", () => {
  expect(extraEntries("feat: a\n\nprose\nfix: mid line\nmore prose\n\nother prose\nfix: ends para\n", types)).toEqual([
    { line: 8, type: "fix", text: "fix: ends para" },
  ]);
});

test("a hidden type carrying a Release-As note is an entry", () => {
  expect(extraEntries("feat: add a rule\n\nSome prose.\n\nchore: tidy\n\nRelease-As: 1.2.3\n", types)).toEqual([
    { line: 5, type: "chore", text: "chore: tidy" },
  ]);
});

test("an extra entry's problem names the label, the line and the type token", () => {
  expect(problems("msg.txt", "feat: add a rule\n\nSome prose.\n\nfeat(cmd): a second change\n", types)).toEqual([
    'msg.txt line 5: "feat(cmd): a second change" would become an extra "feat" changelog entry; reword or rewrap so the line does not start with "feat"',
  ]);
});

test("an unparsable message with a shown subject type loses its changelog entry", async () => {
  expect(problems("f858dac", await Bun.file(`${import.meta.dir}/testdata/f858dac.txt`).text(), types)).toEqual([
    `f858dac line 123: release-please cannot parse this message ("unexpected token '(' at 123:22, valid tokens [)]"), so the commit and its own "feat" entry would be dropped from the changelog; reword the line`,
  ]);
});

test("an unparsable message with a hidden subject type is dropped from the release", () => {
  expect(problems("x", "chore: tidy\n\nstrings.Contains(pair()) has one argument.\n", types)).toEqual([
    `x line 3: release-please cannot parse this message ("unexpected token '(' at 3:22, valid tokens [)]"), so the commit would be dropped from the release; reword the line`,
  ]);
});

const cli = (file: string) =>
  Bun.spawnSync(["bun", "check.ts", "--message-file", file], { cwd: import.meta.dir, stdout: "pipe", stderr: "pipe" });

test("--message-file fails on a message release-please misreads, naming the file", () => {
  const run = cli("testdata/f858dac.txt");
  expect(run.exitCode).toBe(1);
  expect(run.stderr.toString()).toStartWith("testdata/f858dac.txt line 123: release-please cannot parse this message");
});

test("--message-file passes a clean message", async () => {
  const file = `${tmpdir()}/commits-check-clean.txt`;
  await Bun.write(file, "feat(rules): add a rule\n\nSome prose.\n\nRefs #54\n");
  expect(cli(file).exitCode).toBe(0);
});

// #41's body alone, as `gh pr merge --body-file` takes it.
const pr41Body = pr41.split("\n").slice(2).join("\n");
const notSubject = (file: string, text: string) =>
  `${file} line 1: "${text}" is not a conventional commit subject; release-please would drop the whole commit; put the squash subject on line 1`;
const notTyped = (sha: string, text: string) => `${sha} line 1: "${text}" is not a type(scope): subject`;

test("a squash message file that is only a body fails on line 1", () => {
  expect(checkMessage("m.txt", pr41Body, types)).toEqual([
    notSubject("m.txt", "tricorder adopts nextdns-operator's pipeline (305dd2b): ci.yaml runs task ci on every branch push,"),
  ]);
});

test("a squash message file with a subject that is not conventional fails on line 1", () => {
  expect(checkMessage("m.txt", `Adopt the pipeline (#41)\n\n${pr41Body}`, types)).toEqual([notSubject("m.txt", "Adopt the pipeline (#41)")]);
});

test("a squash message file with a conventional subject gets both rules", () => {
  expect(checkMessage("m.txt", `ci(pipeline): adopt the pipeline (#41)\n\n${pr41Body}`, types)).toEqual([
    'm.txt line 9: "deps: prefix, holds for the modules TestGoModPins caps; no automerge yet)." would become an extra "deps" changelog entry; reword or rewrap so the line does not start with "deps"',
  ]);
});

test("a commit with a conventional subject is checked as it is", () => {
  expect(commitProblems("87b0c08", pr41.replace(/^ci:/, "ci(pipeline):"), types)).toEqual([
    '87b0c08 line 9: "deps: prefix, holds for the modules TestGoModPins caps; no automerge yet)." would become an extra "deps" changelog entry; reword or rewrap so the line does not start with "deps"',
  ]);
});

test("a commit without a conventional subject fails, and its body is checked as a squash would copy it", () => {
  expect(commitProblems("abc1234", "wip\n\nSome prose that wraps\nfix: onto this line.\n", types)).toEqual([
    notTyped("abc1234", "wip"),
    'abc1234 (body as a squash copies it) line 4: "fix: onto this line." would become an extra "fix" changelog entry; reword or rewrap so the line does not start with "fix"',
  ]);
});

test("an unparsable body under a subject that is not conventional is reported", () => {
  const message = "Apply suggestions from code review\n\nstrings.Contains(pair()) has one argument, a multi-value call, so the\n";
  expect(commitProblems("abc1234", message, types)).toEqual([
    notTyped("abc1234", "Apply suggestions from code review"),
    `abc1234 (body as a squash copies it) line 3: release-please cannot parse this message ("unexpected token '(' at 3:22, valid tokens [)]"), so the commit would be dropped from the release; reword the line`,
  ]);
});

test("a commit without a conventional subject and a clean body fails on its subject alone", () => {
  expect(commitProblems("abc1234", "wip\n\nSome prose.\n", types)).toEqual([notTyped("abc1234", "wip")]);
});

test.each(["BREAKING CHANGE: the config key moved", "BREAKING-CHANGE: the config key moved", "Release-As: 1.2.3"])(
  "footer %p under a subject that is not conventional is not reported",
  (footer) => {
    expect(commitProblems("abc1234", `wip\n\nSome prose.\n\n${footer}\n`, types)).toEqual([notTyped("abc1234", "wip")]);
  },
);

// jacaudi's rule (#112): every subject is type(scope): subject. Conventional Commits 1.0.0 makes the
// scope optional, so a subject can parse and still fail here. The scope is the one release-please parses.
const noScope = (label: string, text: string) =>
  `${label} line 1: "${text}" has no scope; write type(scope): subject (jacaudi's rule on top of Conventional Commits 1.0.0, where the scope is optional)`;

test("a squash subject without a scope fails, and the body is still checked", () => {
  expect(checkMessage("m.txt", `ci: adopt the pipeline (#41)\n\n${pr41Body}`, types)).toEqual([
    noScope("m.txt", "ci: adopt the pipeline (#41)"),
    'm.txt line 9: "deps: prefix, holds for the modules TestGoModPins caps; no automerge yet)." would become an extra "deps" changelog entry; reword or rewrap so the line does not start with "deps"',
  ]);
});

test("a squash subject with a blank scope fails", () => {
  expect(checkMessage("m.txt", "deps( ): upgrade x\n", types)).toEqual([noScope("m.txt", "deps( ): upgrade x")]);
});

test.each([
  "feat(rules): add a rule (#7)",
  "feat(cmd)!: drop a flag (#8)",
  "deps(gomod): upgrading github.com/modelcontextprotocol/go-sdk from v1.8.0 to v1.9.0 (#121)",
  "chore(release): release 0.8.5 (#120)",
])("squash subject %p passes", (subject) => {
  expect(checkMessage("m.txt", `${subject}\n\nSome prose.\n`, types)).toEqual([]);
});

// Conventional Commits 1.0.0 items 1 and 5: a description follows ": ". release-please's parser takes
// "feat(cmd):" and "feat(cmd):x", so the check asks for it itself.
const noDescription = (label: string, text: string) =>
  `${label} line 1: "${text}" has no description after ": "; write type(scope): subject (Conventional Commits 1.0.0 items 1 and 5)`;

test.each(["feat(cmd):", "feat(cmd):x", "feat(cmd): "])("subject %p without a description fails on both paths", (subject) => {
  expect(checkMessage("m.txt", `${subject}\n`, types)).toEqual([noDescription("m.txt", subject)]);
  expect(commitProblems("abc1234", `${subject}\n`, types)).toEqual([noDescription("abc1234", subject)]);
});

// The range path CI runs on every branch push, run as CI runs it: bun check.ts <base> in a repo.
const git = (dir: string, ...args: string[]) => {
  const run = Bun.spawnSync(["git", "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", ...args], {
    cwd: dir,
    stdout: "pipe",
    stderr: "pipe",
  });
  if (!run.success) throw new Error(run.stderr.toString());
  return run.stdout.toString().trim();
};
const range = (dir: string, base: string) =>
  Bun.spawnSync(["bun", `${import.meta.dir}/check.ts`, base], { cwd: dir, stdout: "pipe", stderr: "pipe" });

test("the range path passes a clean range and fails an unscoped commit by its sha", () => {
  const dir = `${tmpdir()}/commits-check-range-${process.pid}`;
  Bun.spawnSync(["rm", "-rf", dir]);
  try {
    git(tmpdir(), "init", "-q", dir);
    git(dir, "commit", "-q", "--allow-empty", "-m", "chore(test): base");
    const base = git(dir, "rev-parse", "HEAD");
    git(dir, "commit", "-q", "--allow-empty", "-m", "fix(x): ok");
    expect(range(dir, base).exitCode).toBe(0);
    git(dir, "commit", "-q", "--allow-empty", "-m", "fix: no scope");
    const run = range(dir, base);
    expect(run.exitCode).toBe(1);
    expect(run.stderr.toString()).toContain(`${git(dir, "rev-parse", "--short", "HEAD")} line 1: "fix: no scope" has no scope`);
  } finally {
    Bun.spawnSync(["rm", "-rf", dir]);
  }
});

test("a branch commit without a scope fails, labelled by its sha", () => {
  expect(commitProblems("abc1234", "fix: a bug\n\nSome prose.\n", types)).toEqual([noScope("abc1234", "fix: a bug")]);
});

test("a branch commit with a scope passes", () => {
  expect(commitProblems("abc1234", "fix(rules): a bug\n\nSome prose.\n", types)).toEqual([]);
});

test("--message-file fails an unscoped subject", async () => {
  const file = `${tmpdir()}/commits-check-unscoped.txt`;
  await Bun.write(file, "feat: add a rule\n\nSome prose.\n");
  const run = cli(file);
  expect(run.exitCode).toBe(1);
  expect(run.stderr.toString()).toStartWith(noScope(file, "feat: add a rule"));
});

// The release PR's title is its squash subject on main, so it needs a scope too (#112). release-please
// finds a merged release PR by label and cuts its tag only if it can parse the title with the
// configured pattern (or its default): a merged release PR whose title neither parses is not
// tagged (release-please 17.6.0 util/pull-request-title.js:34-44, strategies/base.js:364-370). These
// tests guard that risk, which #34 item 1 described for #16 (#16 merged parsed, and v0.8.0 was cut).
// They run release-please's own title code on the config's pattern.
const titlePattern = config["pull-request-title-pattern"];

test("release-please parses a chore(release): release PR title back to its version", () => {
  expect(PullRequestTitle.parse("chore(release): release 0.8.5", titlePattern)?.getVersion()?.toString()).toBe("0.8.5");
});

test("release-please titles a release PR chore(release): release <version>", () => {
  expect(PullRequestTitle.ofVersion(Version.parse("0.8.5"), titlePattern).toString()).toBe("chore(release): release 0.8.5");
});

// #111: a hidden build type dropped every build commit from the notes, and a release whose only
// changes are build commits opened no release PR: the Go strategy opens one only when buildNotes
// gives more than its version line (release-please 17.6.0 strategies/base.js:171-174, changelogEmpty
// at 316-318). These tests pin the config's mechanics: which types are shown, and that a commit typed
// build is shown. Which type a change takes is go-standards §9.6's rule, not something they check;
// #102 is its model build case (typed ci on main, retyped here).
test("the changelog shows exactly build, deps, docs, feat, fix, perf, refactor and revert", () => {
  expect([...types].sort()).toEqual(["build", "deps", "docs", "feat", "fix", "perf", "refactor", "revert"]);
});

test("release-please writes a build commit under Build and Release and drops ci and test commits", async () => {
  const raw = [
    { sha: "68cdc334d524176fb96e1bbb9ef4f8ed05144fc0", message: "build(supply-chain): sign images, attest SBOMs and provenance, audit workflows (#102)" },
    { sha: "abef43feb262fa53d27327cdfde7dbf3ec346e2e", message: "ci(renovate): open security PRs for vulnerable requires from OSV (#98)" },
    { sha: "8b9d3158dabb99031e1c506e3d03f1cab24c4b3c", message: "test(repo): check anchor-only links, decoded anchors and setext headings (#97)" },
  ];
  const notes = await new DefaultChangelogNotes().buildNotes(parseConventionalCommits(raw), {
    owner: "jacaudi",
    repository: "tricorder",
    version: "0.8.5",
    previousTag: "v0.8.4",
    currentTag: "v0.8.5",
    targetBranch: "main",
    changelogSections: config.packages["."]["changelog-sections"],
    commits: raw,
  });
  expect(notes).toContain("### Build and Release");
  expect(notes).toContain("**supply-chain:** sign images");
  expect(notes).not.toContain("open security PRs");
  expect(notes).not.toContain("Continuous Integration");
  expect(notes).not.toContain("anchor-only links");
});

// #155 (F6): with go-standards §17 retired, CHANGELOG.md is the record of a standards change. A
// docs(standards) or docs(rules) commit is listed under Standards, any other docs commit under
// Documentation, and either opens a patch release PR, since the skills ship in the binary. The
// section's scope key is undocumented in release-please, which passes changelog-sections through to
// the preset (17.6.0 changelog-notes/default.js:40); the preset matches the scope exactly and takes
// the first matching row (conventional-changelog-conventionalcommits 6.1.0 writer-opts.js:60-71).
// This replays release-please's own config path (Manifest.fromManifest, buildStrategy,
// buildReleasePullRequest) on the real config, faking only GitHub's file reads, so a release-please
// bump that drops the pass-through fails here.
async function releasePullRequest(message: string) {
  const quiet = { debug() {}, info() {}, warn() {}, error() {}, trace() {} };
  setLogger(quiet); // the title pattern has no ${scope} or ${component}, which release-please warns about on its global logger
  const github = {
    repository: { owner: "jacaudi", repo: "tricorder", defaultBranch: "main" },
    getFileJson: async (path: string) => (path === "config" ? config : { ".": "0.8.5" }),
  };
  const manifest = await Manifest.fromManifest(github as never, "main", "config", "manifest", { logger: quiet });
  const strategy = await buildStrategy({ github: github as never, ...manifest.repositoryConfig["."], logger: quiet, targetBranch: "main" });
  const latest = { tag: new TagName(Version.parse("0.8.5"), "", "-", true), sha: "base", notes: "" };
  return strategy.buildReleasePullRequest(parseConventionalCommits([{ sha: "0000000", message }], quiet), latest);
}

test.each([
  ["docs(standards): x", "Standards"],
  ["docs(rules): x", "Standards"],
  ["docs(readme): x", "Documentation"],
  ["docs(go-standards): x", "Documentation"], // the scope match is exact
])("release-please lists %s under %s and opens a patch release PR", async (message, section) => {
  const pr = await releasePullRequest(message);
  expect(pr?.version?.toString()).toBe("0.8.6");
  expect(pr?.body.toString().split("\n").filter((l) => l.startsWith("### "))).toEqual([`### ${section}`]);
});
