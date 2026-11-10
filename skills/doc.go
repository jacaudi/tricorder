// Package skills embeds go-tricorder's Agent Skills (https://agentskills.io), the
// directories under skills/, so that tricorder-mcp can serve them. It exists for
// that one consumer and exports only FS; the same directories are also the Claude
// Code plugin's skills. List each skill directory in skills.go's go:embed line: a
// file outside it is not served, and TestSkillsFSHoldsEveryFile fails until it is.
package skills
