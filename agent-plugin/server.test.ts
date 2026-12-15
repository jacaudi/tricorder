import { describe, expect, test } from "bun:test"
import { existsSync, mkdtempSync, readFileSync, statSync, writeFileSync } from "node:fs"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { installError, makePlugin, type Lock } from "./server.ts"

const sha = (s: string) => new Bun.CryptoHasher("sha256").update(s).digest("hex")

const bodies: Record<string, string> = {
  "SKILL.md": "---\nname: use-modern-go\ndescription: test\n---\nbody\n",
  "scripts/VERSION": "v0.0.9\n",
  "scripts/run-tool.sh": "#!/bin/sh\n",
  "scripts/run-tool.ps1": "#ps\n",
  "references/example.sh": "#!/bin/sh\n",
}
const testLock: Lock = {
  version: "v0.0.9",
  commit: "c0ffee",
  dir: "plugin/skills/use-modern-go",
  files: Object.fromEntries(Object.entries(bodies).map(([f, b]) => [f, sha(b)])),
}
const base = `https://raw.githubusercontent.com/JetBrains/go-modern-guidelines/c0ffee/plugin/skills/use-modern-go/`

type Override = (file: string) => Response | Promise<Response> | undefined
function fakeFetch(override?: Override) {
  const urls: string[] = []
  const f = (async (url: string) => {
    urls.push(url)
    const file = url.slice(base.length)
    return override?.(file) ?? new Response(bodies[file])
  }) as unknown as typeof fetch
  return Object.assign(f, { urls })
}

function run(fetchFn: typeof fetch, cacheDir = mkdtempSync(join(tmpdir(), "trc-")), editor = new Map<string, any>()) {
  const ctx = {
    skill: {
      transform: async (cb: (e: any) => void) =>
        cb({ get: (id: string) => editor.get(id) ?? null, add: (s: any) => editor.set(s.id, s), list: () => [...editor.values()] }),
    },
  }
  const setup = () => makePlugin({ fetch: fetchFn, cacheDir, lock: testLock, timeoutMs: 50 }).setup(ctx)
  return { setup, cacheDir, editor, dir: join(cacheDir, "use-modern-go", "c0ffee") }
}

describe("tricorder OpenCode plugin", () => {
  test("empty cache: fetches the pinned files, writes them and registers three skills", async () => {
    const f = fakeFetch()
    const r = run(f)
    await r.setup()
    expect(f.urls.sort()).toEqual(Object.keys(bodies).sort().map((x) => base + x))
    for (const [file, body] of Object.entries(bodies)) expect(readFileSync(join(r.dir, file), "utf8")).toBe(body)
    expect(statSync(join(r.dir, "scripts/run-tool.sh")).mode & 0o777).toBe(0o755)
    expect(statSync(join(r.dir, "references/example.sh")).mode & 0o111).toBe(0)
    expect([...r.editor.keys()].sort()).toEqual(["go-standards", "tricorder-lint", "use-modern-go"])
    for (const s of r.editor.values()) {
      expect(s.path.startsWith("/")).toBe(true)
      expect(s.path.endsWith("/SKILL.md")).toBe(true)
      expect(s.content.startsWith("---")).toBe(false)
    }
    expect(r.editor.get("use-modern-go").path).toBe(join(r.dir, "SKILL.md"))
  })

  test("warm cache: a second start with a fresh editor fetches nothing and registers the three skills", async () => {
    const f = fakeFetch()
    const r = run(f)
    await r.setup()
    f.urls.length = 0
    const again = run(f, r.cacheDir)
    await again.setup()
    expect(f.urls).toHaveLength(0)
    expect([...again.editor.keys()].sort()).toEqual(["go-standards", "tricorder-lint", "use-modern-go"])
  })

  test("a corrupted cached file is fetched again and replaced", async () => {
    const f = fakeFetch()
    const r = run(f)
    await r.setup()
    writeFileSync(join(r.dir, "SKILL.md"), "tampered")
    f.urls.length = 0
    await r.setup()
    expect(f.urls).toHaveLength(1)
    expect(readFileSync(join(r.dir, "SKILL.md"), "utf8")).toBe(bodies["SKILL.md"])
  })

  test("a digest mismatch writes nothing and registers nothing", async () => {
    const r = run(fakeFetch((file) => (file === "SKILL.md" ? new Response("evil") : undefined)))
    await expect(r.setup()).rejects.toThrow(installError("SKILL.md", "sha256 mismatch"))
    expect(existsSync(join(r.dir, "SKILL.md"))).toBe(false)
    expect(r.editor.size).toBe(0)
  })

  test("a network error and an HTTP error name the file and the reason", async () => {
    const down = run(fakeFetch(() => { throw new TypeError("fetch failed") }))
    await expect(down.setup()).rejects.toThrow(installError("SKILL.md", "fetch failed"))
    const missing = run(fakeFetch(() => new Response("nope", { status: 404 })))
    await expect(missing.setup()).rejects.toThrow(installError("SKILL.md", "HTTP 404"))
    expect(down.editor.size + missing.editor.size).toBe(0)
  })

  test("an existing use-modern-go entry is kept", async () => {
    const mine = { id: "use-modern-go", name: "use-modern-go", description: "mine", path: "/x/SKILL.md", content: "mine" }
    const r = run(fakeFetch(), undefined, new Map([["use-modern-go", mine]]))
    await r.setup()
    expect(r.editor.get("use-modern-go")).toBe(mine)
    expect(r.editor.size).toBe(3)
  })

  test("a fetch that never resolves fails the start within a second", async () => {
    const r = run((() => new Promise(() => {})) as unknown as typeof fetch)
    const t0 = performance.now()
    await expect(r.setup()).rejects.toThrow(installError("SKILL.md", "timeout"))
    expect(performance.now() - t0).toBeLessThan(1000)
  })

  test("a SKILL.md without frontmatter fails naming the file", async () => {
    const body = "no frontmatter\n"
    const lock: Lock = { ...testLock, files: { "SKILL.md": sha(body) } }
    const cacheDir = mkdtempSync(join(tmpdir(), "trc-"))
    const get = (async () => new Response(body)) as unknown as typeof fetch
    const plugin = makePlugin({ fetch: get, cacheDir, lock })
    await expect(plugin.setup({ skill: { transform: async () => {} } })).rejects.toThrow(
      `${join(cacheDir, "use-modern-go", "c0ffee", "SKILL.md")}: no frontmatter`,
    )
  })
})
