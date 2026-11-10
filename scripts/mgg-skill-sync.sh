#!/bin/sh
# Re-copy skills/use-modern-go/ from the newest installed modern-go-guidelines plugin and
# rewrite its PROVENANCE.md. Everything but LICENSE (the upstream Apache-2.0 text, kept
# as committed) and PROVENANCE.md is replaced, so a file upstream drops disappears here.
set -eu

. "$(dirname "$0")/mgg-plugin.sh"

OUT="${MGG_SKILL_DIR:-skills/use-modern-go}"

mkdir -p "${OUT}"
find "${OUT}" -mindepth 1 -maxdepth 1 ! -name LICENSE ! -name PROVENANCE.md -exec rm -rf {} +
cp -R "${mgg_skill_dir}/." "${OUT}/"

cli_version=$(tr -d '[:space:]' < "${OUT}/scripts/VERSION" 2>/dev/null || true)
cat > "${OUT}/PROVENANCE.md" <<PROVENANCE
# Provenance

This directory is a copy of the \`use-modern-go\` skill of JetBrains' \`go-modern-guidelines\`
plugin, vendored so go-tricorder serves it beside its own skills (Apache-2.0 §4).

- Upstream: https://github.com/JetBrains/go-modern-guidelines, \`plugin/skills/use-modern-go/\`
- Plugin version: ${mgg_plugin_version}
- CLI version (\`scripts/VERSION\`): ${cli_version:-unknown}
- Copied: $(date -u +%Y-%m-%d) by \`task skills:mgg\`, from the installed plugin
- Changes: none. \`SKILL.md\` and \`scripts/\` are the upstream files byte for byte. \`LICENSE\`
  and this file are the only additions.
- License: Apache-2.0, in \`LICENSE\`.
- NOTICE: the upstream repository had no NOTICE file when this was vendored (checked
  2026-11-10). If it adds one, copy it here (Apache-2.0 §4(d)).
PROVENANCE
echo "synced ${OUT} from the modern-go-guidelines plugin ${mgg_plugin_version}"
