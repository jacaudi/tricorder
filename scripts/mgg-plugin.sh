# Sourced by mgg-snapshot.sh and mgg-skill-sync.sh: find the newest installed
# modern-go-guidelines plugin (JetBrains' use-modern-go skill) so the two agree on which
# copy they read. Sets mgg_skill_dir (its skills/use-modern-go directory) and
# mgg_plugin_version. MGG_CACHE overrides where Claude Code installs plugins, for tests.
MGG_CACHE="${MGG_CACHE:-${HOME}/.claude/plugins/cache/goland-claude-marketplace/modern-go-guidelines}"

mgg_tool=$(find "${MGG_CACHE}" -path '*/skills/use-modern-go/scripts/run-tool.sh' 2>/dev/null | sort -V | tail -1)
[ -n "${mgg_tool}" ] || { echo "use-modern-go CLI not found under ${MGG_CACHE}" >&2; exit 1; }
mgg_skill_dir=$(dirname "$(dirname "${mgg_tool}")")
mgg_plugin_version=$(basename "$(dirname "$(dirname "${mgg_skill_dir}")")")
