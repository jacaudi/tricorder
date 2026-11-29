## Appendix H: README Template

**Referenced by:** §11.1 (README structure)

This shows the recommended README structure with all seven sections.

```markdown
# projectname

One-sentence description of what this project does and why it exists.

## Quick Start

\`\`\`bash
go install github.com/acme/projectname/cmd/projectname@latest
projectname init --name my-stack
projectname plan
projectname apply
\`\`\`

## Prerequisites

- Go 1.22+
- golangci-lint (for development)
- Docker (for integration tests)

## Examples

See [`examples/`](./examples/) for runnable examples:

- [`examples/basic/`](./examples/basic/) — minimal setup
- [`examples/advanced/`](./examples/advanced/) — multi-resource with dependencies

## Architecture

\`\`\`
cmd/projectname/     CLI entry point
  core/              Types, interfaces, scheduler
  internal/planner/  Plan computation
  internal/executor/ Plan execution with dependency ordering
\`\`\`

## Installation

\`\`\`bash
go install github.com/acme/projectname/cmd/projectname@latest
\`\`\`

Or build from source:

\`\`\`bash
task build
\`\`\`

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) for development setup and guidelines.
```
