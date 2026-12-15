## Appendix H: README Template

**Referenced by:** §11.1 (README structure)

This shows the §11.1 sections in order, for a CLI with a `docs/` folder and an upstream.

```markdown
# projectname

projectname plans and applies a stack of resources in dependency order. It is
not a provisioning service: it runs once, from your machine or CI.

## What It Does

You describe a stack once. projectname computes the plan, shows every change,
and applies the resources in the order their dependencies need.

## Features

- **Dependency ordering** — applies resources in the order their
  dependencies need.
- **Dry runs** — `projectname plan` shows every change before it is made.

## Quick Start

Requires Go 1.26 or later.

\`\`\`bash
go install github.com/acme/projectname/cmd/projectname@latest
projectname init --name my-stack
projectname plan
\`\`\`

`projectname plan` prints the resources it would create.

## How It Works

![The CLI reads the stack file, the planner computes the plan, and the executor applies it in dependency order.](docs/images/architecture.svg)

| Component | Role |
|---|---|
| `cmd/projectname` | CLI entry point |
| `internal/planner` | Plan computation |
| `internal/executor` | Plan execution in dependency order |

## Documentation

- [Configuration](docs/configuration.md) — every setting and its default.

**Project**

- [Issues](https://github.com/acme/projectname/issues) — questions and bug reports.
- [CONTRIBUTING.md](CONTRIBUTING.md) — development setup and guidelines.

## Credits

- [upstream/planner](https://github.com/upstream/planner) — the planning engine this project forks.

## License

[MIT](LICENSE) © 2026 acme
```
