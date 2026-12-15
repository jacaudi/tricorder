#!/usr/bin/env bash
# The single generation entry point: `task generate` runs it, and Renovate's postUpgradeTasks
# (.github/renovate.json) call it after moving skillCommit in internal/gen/mgg/main.go. The
# self-hosted Renovate runner allowlists exactly `./hack/regenerate.sh` (RENOVATE_ALLOWED_COMMANDS
# in home-ops), so keep this no-argument form doing everything. It uses `go` only: the runner
# has no `task`.
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

go generate ./internal/gen/mgg
