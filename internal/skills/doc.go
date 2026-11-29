// Package skills embeds go-tricorder's Agent Skills (https://agentskills.io), the
// directories under internal/skills/, so that tricorder-mcp can serve them. It exists
// for that one consumer and exports only FS. List each skill directory in the embed
// line of skills.go: a file outside it is not served, and TestSkillsFSHoldsEveryFile
// fails until it is.
package skills
