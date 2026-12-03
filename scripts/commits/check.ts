// Fails on a commit in BASE..HEAD that release-please would misread (#54, #66): a body line that
// becomes an extra changelog entry, as #41's wrapped "deps: prefix, …" line did, or a message the
// parser cannot read at all, which drops the commit and its own entry, as #44's line 123 did. The
// parse is release-please's own, at the version the pinned release-please-action resolves (keep
// package.json in step with ci-release.yml).
// Usage: bun check.ts <base>
import { parseConventionalCommits } from "release-please/build/src/commit";
import config from "../../.github/release-please-config.json";

export type Entry = { line: number; type: string; text: string };
export type Failure = { line: number; type: string; error: string };

// The types release-please's changelog shows: every non-hidden changelog-sections entry.
export function entryTypes(): Set<string> {
  const sections: { type: string; hidden?: boolean }[] = config.packages["."]["changelog-sections"];
  return new Set(sections.filter((s) => !s.hidden).map((s) => s.type));
}

// release-please's parse of message, with the parser errors it would only log at debug level.
function parse(message: string) {
  const debug: string[] = [];
  const skip = () => {};
  const logger = { debug: (m: string) => debug.push(m), error: skip, warn: skip, info: skip, trace: skip };
  const commits = parseConventionalCommits([{ sha: "", message }], logger);
  const errors = debug.filter((m) => m.startsWith("error message: Error: ")).map((m) => m.slice("error message: Error: ".length));
  return { commits, errors };
}

// The commits release-please parses from message beyond the subject's own that become changelog
// entries: a shown type (matched case-insensitively, as conventional-changelog does) or a breaking
// change, which BREAKING CHANGES shows whatever the type.
export function extraEntries(message: string, types: Set<string>): Entry[] {
  const lines = message.split(/\r?\n/);
  const parsed = parse(message).commits;
  // The parsed header normalises spacing, so the subject's own commit is found by parsing it alone.
  const subject = parse(lines[0]).commits[0];
  const own = parsed.findIndex((c) => c.message === subject?.message);
  const used = new Set<number>();
  const entries: Entry[] = [];
  for (const [i, c] of parsed.entries()) {
    if (i === own || !(types.has(c.type.toLowerCase()) || c.breaking)) continue;
    // Find the line by its type token. A nested commit (BEGIN_NESTED_COMMIT) may start on no line
    // of its own: report line 0 and the header.
    const n = lines.findIndex((l, j) => j > 0 && !used.has(j) && l.startsWith(c.type) && "(!:".includes(l[c.type.length]));
    used.add(n);
    entries.push({ line: n + 1, type: c.type, text: n < 0 ? c.message : lines[n] });
  }
  return entries;
}

// A message whose subject parses on its own but whose whole parse lacks the subject's own commit:
// release-please drops that entry from the changelog and the version bump. The line is the parser's,
// from its first error; a BEGIN_NESTED_COMMIT block above the bad line shifts it, as release-please cuts it out first.
export function parseFailure(message: string): Failure | undefined {
  const subject = parse(message.split(/\r?\n/)[0]).commits[0];
  const { commits, errors } = parse(message);
  if (!subject || commits.some((c) => c.message === subject.message)) return undefined;
  return { line: Number(errors[0]?.match(/ at (\d+):\d+/)?.[1] ?? 0), type: subject.type, error: errors[0] ?? "" };
}

if (import.meta.main) {
  const base = process.argv[2];
  const log = Bun.spawnSync(["git", "log", "-z", "--format=%h%n%B", `${base}..HEAD`], { stderr: "inherit" });
  if (!log.success) process.exit(1);
  const types = entryTypes();
  const records = log.stdout.toString().split("\0").filter(Boolean);
  let failed = 0;
  for (const record of records) {
    const [sha, message] = [record.slice(0, record.indexOf("\n")), record.slice(record.indexOf("\n") + 1)];
    for (const e of extraEntries(message, types)) {
      failed++;
      console.error(`${sha} line ${e.line}: "${e.text}" would become an extra "${e.type}" changelog entry; reword or rewrap so the line does not start with "${e.type}:"`);
    }
    const f = parseFailure(message);
    if (f) {
      failed++;
      console.error(`${sha} line ${f.line}: release-please cannot parse this message ("${f.error}"), so the commit and its own "${f.type}" entry would be dropped from the changelog; reword the line`);
    }
  }
  if (failed) process.exit(1);
  console.log(`${records.length} commit(s) in ${base}..HEAD: release-please reads every message, and no body line becomes a changelog entry`);
}
