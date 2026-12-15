## Appendix G: Version Injection Taskfile

**Referenced by:** §9.2 (version injection)

This shows `.taskfiles/go.yml` build and test tasks (github-actions-align contract) with `-ldflags` version injection, `-trimpath`, and the race detector.

```yaml
version: '3'

vars:
  BINARY: infra
  VERSION: {sh: git describe --tags --always --dirty}
  COMMIT: {sh: git rev-parse --short HEAD}
  DATE: {sh: date -u +%Y-%m-%dT%H:%M:%SZ}

tasks:
  build:
    desc: Build the binary into ./bin/
    env:
      CGO_ENABLED: '0'
    cmds:
      - go build -trimpath -ldflags "-X main.version={{.VERSION}} -X main.commit={{.COMMIT}} -X main.date={{.DATE}}" -o bin/{{.BINARY}} ./cmd/{{.BINARY}}

  test:
    desc: Run tests with the race detector (needs cgo on linux, §9.3)
    env:
      CGO_ENABLED: '1'
    cmds:
      - go test ./... -race

  lint:
    desc: golangci-lint with the tricorder plugin (§8.5)
    cmds:
      - bin/custom-gcl run
```

---

