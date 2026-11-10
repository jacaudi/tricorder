#!/bin/sh
# Regenerate docs/standards/modern-go-guidelines.md's generated block from the
# use-modern-go CLI (design §9.1, D29). Only the block between the markers changes.
set -eu

OUT="docs/standards/modern-go-guidelines.md"
GO_VERSION="${GO_VERSION:-1.27}"
CACHE="${HOME}/.claude/plugins/cache/goland-claude-marketplace/modern-go-guidelines"

tool=$(find "${CACHE}" -path '*/skills/use-modern-go/scripts/run-tool.sh' 2>/dev/null | sort -V | tail -1)
[ -n "${tool}" ] || { echo "use-modern-go CLI not found under ${CACHE}" >&2; exit 1; }
plugin_version=$(basename "$(dirname "$(dirname "$(dirname "$(dirname "${tool}")")")")")

block=$(mktemp)
trap 'rm -f "${block}"' EXIT
{
	echo "<!-- BEGIN GENERATED -->"
	echo "Generated $(date -u +%Y-%m-%d) by \`task docs:mgg\` from the use-modern-go CLI"
	echo "(modern-go-guidelines plugin ${plugin_version}), \`list --go-version ${GO_VERSION}\`."
	echo "Run \`explain <id>\` on that CLI for the details and examples of one guideline."
	echo
	echo '```text'
	sh "${tool}" list --go-version "${GO_VERSION}"
	echo '```'
	echo "<!-- END GENERATED -->"
} > "${block}"

[ -f "${OUT}" ] || { echo "${OUT} missing; create it with the markers first" >&2; exit 1; }
awk -v block="${block}" '
	/^<!-- BEGIN GENERATED -->$/ { while ((getline line < block) > 0) print line; skip = 1; next }
	/^<!-- END GENERATED -->$/ { skip = 0; next }
	!skip { print }
' "${OUT}" > "${OUT}.tmp"
mv "${OUT}.tmp" "${OUT}"
echo "regenerated ${OUT} (plugin ${plugin_version}, Go ${GO_VERSION})"
