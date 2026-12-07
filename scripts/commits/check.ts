// Fails on a commit message release-please would misread (#54, #66): a body line that becomes an
// extra changelog entry, as #41's wrapped "deps: prefix, …" line did, or a message the parser cannot
// read, which drops the commit and its own entry, as f858dac's line 123 did. The parse is
// release-please's own, at the version the pinned release-please-action resolves (keep package.json
// in step with ci-release.yml).
// It also fails a subject that is not type(scope): subject (#112): jacaudi's rule on top of
// Conventional Commits 1.0.0, where the scope is optional.
// Known limits: an extra paragraph that itself fails to parse is dropped silently, not reported; a
// SHA whose changelog entry was fixed with BEGIN_COMMIT_OVERRIDE stays red if its main run is re-run.
// Usage: bun check.ts <base>                  every commit in <base>..HEAD; a subject that is not
//                                             conventional fails, and its body is read as a squash copies it
//        bun check.ts --message-file <path>   one squash message, subject on line 1, before merging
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
// entries: a shown type (matched case-insensitively, as conventional-changelog does), or any type
// carrying a note (BREAKING CHANGE or RELEASE AS), which the changelog writer keeps whatever the type.
export function extraEntries(message: string, types: Set<string>): Entry[] {
  const lines = message.split(/\r?\n/);
  const parsed = parse(message).commits;
  // The parsed header normalises spacing, so the subject's own commit is found by parsing it alone.
  const subject = parse(lines[0]).commits[0];
  const own = parsed.findIndex((c) => c.message === subject?.message);
  const used = new Set<number>();
  const entries: Entry[] = [];
  for (const [i, c] of parsed.entries()) {
    if (i === own || !(types.has(c.type.toLowerCase()) || c.notes.length > 0)) continue;
    // The line is one whose own parse gives this header, so a mid-paragraph look-alike that
    // release-please does not read is passed over. A nested commit (BEGIN_NESTED_COMMIT) may start
    // on no line of its own: report line 0 and the header.
    const n = lines.findIndex((l, j) => j > 0 && !used.has(j) && parse(l).commits[0]?.message === c.message);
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

// One line per way release-please would misread message; label names the commit or file.
export function problems(label: string, message: string, types: Set<string>): string[] {
  const out = extraEntries(message, types).map(
    (e) => `${label} line ${e.line}: "${e.text}" would become an extra "${e.type}" changelog entry; reword or rewrap so the line does not start with "${e.type}"`,
  );
  const f = parseFailure(message);
  if (f) {
    const lost = types.has(f.type.toLowerCase()) ? `the commit and its own "${f.type}" entry would be dropped from the changelog` : "the commit would be dropped from the release";
    out.push(`${label} line ${f.line}: release-please cannot parse this message ("${f.error}"), so ${lost}; reword the line`);
  }
  return out;
}

const conventional = (subject: string) => parse(subject).commits.length > 0;

// jacaudi's rule (#112): a conventional subject must also carry a non-blank scope, as release-please
// parses it, and a description after ": ", which the parser does not require (Conventional Commits 1.0.0 items 1, 5).
function subjectProblem(label: string, subject: string): string[] {
  if (!parse(subject).commits[0]?.scope?.trim()) {
    return [`${label} line 1: "${subject}" has no scope; write type(scope): subject (jacaudi's rule on top of Conventional Commits 1.0.0, where the scope is optional)`];
  }
  if (!/^[^(]*\([^)]*\)!?: \S/.test(subject)) {
    return [`${label} line 1: "${subject}" has no description after ": "; write type(scope): subject (Conventional Commits 1.0.0 items 1 and 5)`];
  }
  return [];
}

// A squash message from a file: release-please drops the whole commit unless line 1 is a
// conventional subject, so that is checked first; a body alone (gh pr merge --body-file) fails it.
export function checkMessage(file: string, message: string, types: Set<string>): string[] {
  const subject = message.split(/\r?\n/)[0];
  if (!conventional(subject)) {
    return [`${file} line 1: "${subject}" is not a conventional commit subject; release-please would drop the whole commit; put the squash subject on line 1`];
  }
  return [...subjectProblem(file, subject), ...problems(file, message, types)];
}

// A branch commit. One without a conventional subject (wip, "Apply suggestions from code review",
// a merge) fails, and still lends its body to a squash, which puts it under the PR title: check the
// body under a hidden-type placeholder subject that adds no entry itself, keeping the line numbers.
export function commitProblems(sha: string, message: string, types: Set<string>): string[] {
  const lines = message.split(/\r?\n/);
  if (conventional(lines[0])) return [...subjectProblem(sha, lines[0]), ...problems(sha, message, types)];
  return [
    `${sha} line 1: "${lines[0]}" is not a type(scope): subject`,
    ...problems(`${sha} (body as a squash copies it)`, ["chore: squash", ...lines.slice(1)].join("\n"), types),
  ];
}

if (import.meta.main) {
  const types = entryTypes();
  let found: string[] = [];
  let summary: string;
  if (process.argv[2] === "--message-file") {
    const file = process.argv[3];
    found = checkMessage(file, await Bun.file(file).text(), types);
    summary = `${file}: the subject is type(scope): subject, release-please reads the message, and no body line becomes a changelog entry`;
  } else {
    const base = process.argv[2];
    const log = Bun.spawnSync(["git", "log", "-z", "--format=%h%n%B", `${base}..HEAD`], { stderr: "inherit" });
    if (!log.success) process.exit(1);
    const records = log.stdout.toString().split("\0").filter(Boolean);
    for (const record of records) {
      const i = record.indexOf("\n");
      found.push(...commitProblems(record.slice(0, i), record.slice(i + 1), types));
    }
    summary = `${records.length} commit(s) in ${base}..HEAD: every subject is type(scope): subject, release-please reads every message, and no body line becomes a changelog entry`;
  }
  for (const p of found) console.error(p);
  if (found.length) process.exit(1);
  console.log(summary);
}
