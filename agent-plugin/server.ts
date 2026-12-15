import { chmodSync, existsSync } from "node:fs"
import { homedir } from "node:os"
import { join } from "node:path"
import defaultLock from "./use-modern-go.lock.json"

export type Lock = { version: string; commit: string; dir: string; files: Record<string, string> }

export const installError = (file: string, reason: string) =>
  `tricorder could not install JetBrains' use-modern-go skill (${file}: ${reason}); check the network and restart OpenCode`

const sha256 = (b: ArrayBuffer | Uint8Array) => new Bun.CryptoHasher("sha256").update(b).digest("hex")

export function makePlugin(deps: { fetch?: typeof fetch; cacheDir?: string; lock?: Lock; timeoutMs?: number } = {}) {
  const { fetch: get = fetch, lock = defaultLock as Lock, timeoutMs = 30_000 } = deps
  const cacheDir = deps.cacheDir ?? join(process.env.XDG_CACHE_HOME || join(homedir(), ".cache"), "opencode-tricorder")
  const dir = join(cacheDir, "use-modern-go", lock.commit)

  // Keeps a cached file whose digest matches; otherwise downloads it and writes it only if the digest matches.
  async function ensure(file: string, want: string) {
    const dest = join(dir, file)
    if (existsSync(dest) && sha256(await Bun.file(dest).bytes()) === want) return
    const signal = AbortSignal.timeout(timeoutMs)
    const aborted = new Promise<never>((_, reject) => signal.addEventListener("abort", () => reject(signal.reason)))
    let body: ArrayBuffer
    try {
      // The race bounds a fetch that ignores the signal, as well as one that honors it.
      const res = await Promise.race([get(`https://raw.githubusercontent.com/JetBrains/go-modern-guidelines/${lock.commit}/${lock.dir}/${file}`, { signal }), aborted])
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      body = await Promise.race([res.arrayBuffer(), aborted])
    } catch (e: any) {
      throw new Error(installError(file, e?.name === "AbortError" || e?.name === "TimeoutError" ? "timeout" : (e?.message ?? String(e))))
    }
    if (sha256(body) !== want) throw new Error(installError(file, "sha256 mismatch"))
    await Bun.write(dest, body)
    if (file.startsWith("scripts/") && file.endsWith(".sh")) chmodSync(dest, 0o755)
  }

  async function skill(skillDir: string) {
    const path = join(skillDir, "SKILL.md")
    const match = (await Bun.file(path).text()).match(/^---\n([\s\S]*?)\n---\n([\s\S]*)$/)
    if (!match) throw new Error(`${path}: no frontmatter`)
    const [, front, content] = match
    const { name, description } = Bun.YAML.parse(front) as { name: string; description: string }
    return { id: name, name, description, path, content }
  }

  return {
    id: "tricorder" as const,
    async setup(ctx: any) {
      for (const [file, want] of Object.entries(lock.files).sort(([a], [b]) => (a < b ? -1 : 1))) await ensure(file, want)
      const skills = await Promise.all([dir, ...["tricorder-lint", "go-standards"].map((s) => join(import.meta.dir, "skills", s))].map(skill))
      await ctx.skill.transform((editor: any) => {
        for (const s of skills) if (!editor.get(s.id)) editor.add(s)
      })
    },
  }
}

export default makePlugin()
