import { expect, test } from "bun:test";
import { entryTypes, extraEntries, parseFailure } from "./check";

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

test("an entry on no line of its own is reported on line 0 with its parsed header", () => {
  expect(extraEntries("feat: add a rule\n\nBEGIN_NESTED_COMMIT\n  fix: an indented nested commit\nEND_NESTED_COMMIT\n", types)).toEqual([
    { line: 0, type: "fix", text: "fix: an indented nested commit" },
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
