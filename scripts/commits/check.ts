// Fails when a commit body line in BASE..HEAD would make release-please emit an extra changelog
// entry (#54): #41's wrapped "deps: prefix, …" line did. The parse is release-please's own, at the
// version the pinned release-please-action resolves (keep package.json in step with ci-release.yml).
// Usage: bun check.ts <base>
import { parseConventionalCommits } from "release-please/build/src/commit";
import config from "../../.github/release-please-config.json";

export type Entry = { line: number; type: string; text: string };

// The types release-please's changelog shows: every non-hidden changelog-sections entry.
export function entryTypes(): Set<string> {
  const sections: { type: string; hidden?: boolean }[] = config.packages["."]["changelog-sections"];
  return new Set(sections.filter((s) => !s.hidden).map((s) => s.type));
}

// The commits release-please parses from message beyond the subject's own that become changelog
// entries: a shown type (matched case-insensitively, as conventional-changelog does) or a breaking
// change, which BREAKING CHANGES shows whatever the type.
export function extraEntries(message: string, types: Set<string>): Entry[] {
  const lines = message.split(/\r?\n/);
  const parsed = parseConventionalCommits([{ sha: "", message }]);
  const own = parsed.findIndex((c) => c.message === lines[0]);
  const used = new Set<number>();
  const entries: Entry[] = [];
  for (const [i, c] of parsed.entries()) {
    if (i === own || !(types.has(c.type.toLowerCase()) || c.breaking)) continue;
    // The parsed header normalises spacing, so find the line by its type token instead. A nested
    // commit (BEGIN_NESTED_COMMIT) may start on no line of its own: report line 0 and the header.
    const n = lines.findIndex((l, j) => j > 0 && !used.has(j) && l.startsWith(c.type) && "(!:".includes(l[c.type.length]));
    used.add(n);
    entries.push({ line: n + 1, type: c.type, text: n < 0 ? c.message : lines[n] });
  }
  return entries;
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
  }
  if (failed) process.exit(1);
  console.log(`${records.length} commit(s) in ${base}..HEAD: no body line becomes a changelog entry`);
}
