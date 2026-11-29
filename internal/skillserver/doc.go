// Package skillserver serves Agent Skills (https://agentskills.io) over MCP,
// following the MCP Skills extension, io.modelcontextprotocol/skills: skills/list,
// skills/get, and every skill file as a skill:// resource. A server built over an
// fs.FS answers from the bytes it read at startup, so the digests it publishes
// always match the content it serves.
package skillserver
