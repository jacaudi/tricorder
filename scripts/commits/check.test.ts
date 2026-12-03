import { expect, test } from "bun:test";
import { tmpdir } from "node:os";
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

// f858dac, #44's squash commit on main: line 123 stops the parser, so release-please dropped the whole commit.
test("#44's message is unparsable at line 123, losing its feat entry", async () => {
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
  await Bun.write(file, "feat: add a rule\n\nSome prose.\n\nRefs #54\n");
  expect(cli(file).exitCode).toBe(0);
});

// #41's body alone, as `gh pr merge --body-file` takes it.
const pr41Body = pr41.split("\n").slice(2).join("\n");
const notSubject = (file: string, text: string) =>
  `${file} line 1: "${text}" is not a conventional commit subject; release-please would drop the whole commit; put the squash subject on line 1`;

test("a squash message file that is only a body fails on line 1", () => {
  expect(checkMessage("m.txt", pr41Body, types)).toEqual([
    notSubject("m.txt", "tricorder adopts nextdns-operator's pipeline (305dd2b): ci.yaml runs task ci on every branch push,"),
  ]);
});

test("a squash message file with a subject that is not conventional fails on line 1", () => {
  expect(checkMessage("m.txt", `Adopt the pipeline (#41)\n\n${pr41Body}`, types)).toEqual([notSubject("m.txt", "Adopt the pipeline (#41)")]);
});

test("a squash message file with a conventional subject gets both rules", () => {
  expect(checkMessage("m.txt", `ci: adopt the pipeline (#41)\n\n${pr41Body}`, types)).toEqual([
    'm.txt line 9: "deps: prefix, holds for the modules TestGoModPins caps; no automerge yet)." would become an extra "deps" changelog entry; reword or rewrap so the line does not start with "deps"',
  ]);
});

test("a commit with a conventional subject is checked as it is", () => {
  expect(commitProblems("87b0c08", pr41, types)).toEqual([
    '87b0c08 line 9: "deps: prefix, holds for the modules TestGoModPins caps; no automerge yet)." would become an extra "deps" changelog entry; reword or rewrap so the line does not start with "deps"',
  ]);
});

test("a commit without a conventional subject has its body checked as a squash would copy it", () => {
  expect(commitProblems("abc1234", "wip\n\nSome prose that wraps\nfix: onto this line.\n", types)).toEqual([
    'abc1234 (body as a squash copies it) line 4: "fix: onto this line." would become an extra "fix" changelog entry; reword or rewrap so the line does not start with "fix"',
  ]);
});

test("an unparsable body under a subject that is not conventional is reported", () => {
  const message = "Apply suggestions from code review\n\nstrings.Contains(pair()) has one argument, a multi-value call, so the\n";
  expect(commitProblems("abc1234", message, types)).toEqual([
    `abc1234 (body as a squash copies it) line 3: release-please cannot parse this message ("unexpected token '(' at 3:22, valid tokens [)]"), so the commit would be dropped from the release; reword the line`,
  ]);
});

test("a commit without a conventional subject and a clean body passes", () => {
  expect(commitProblems("abc1234", "wip\n\nSome prose.\n", types)).toEqual([]);
});

test.each(["BREAKING CHANGE: the config key moved", "BREAKING-CHANGE: the config key moved", "Release-As: 1.2.3"])(
  "footer %p under a subject that is not conventional is not reported",
  (footer) => {
    expect(commitProblems("abc1234", `wip\n\nSome prose.\n\n${footer}\n`, types)).toEqual([]);
  },
);
