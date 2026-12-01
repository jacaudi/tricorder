package main

import "github.com/spf13/cobra"

func newMCPCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Serve tricorder's Agent Skills over MCP",
		Long: `tricorder mcp serves tricorder's Agent Skills (tricorder-lint, go-standards and
use-modern-go) to MCP clients, as the MCP Skills extension defines: skills/list,
skills/get, and every skill file as a skill:// resource.

It speaks MCP over stdio. Set TRICORDER_MCP_ADDR (mcp.addr) to serve Streamable
HTTP at /mcp instead: a bare port or ":port" listens on 127.0.0.1, and host:port
listens on that host. The listener is plaintext; terminate TLS in front of it when
it is exposed. The HTTP server also answers GET /healthz with 200 while the process
serves, and GET /readyz with 200 while ready and 503 from the first signal.

Over HTTP, SIGINT or SIGTERM marks the server not ready, waits TRICORDER_MCP_DRAIN
(mcp.drain, default 0s), then stops it after in-flight requests finish. Over stdio,
either signal stops it at once.

  tricorder mcp
  TRICORDER_MCP_ADDR=8080 tricorder mcp`,
		Example: `  tricorder mcp
  TRICORDER_MCP_ADDR=127.0.0.1:8080 tricorder mcp`,
		Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := loadConfig[mcpSection](cmd.Flags())
			if err != nil {
				return err
			}
			if err := cfg.MCP.validate(); err != nil {
				return usageError{err}
			}
			return run(cmd, cfg.MCP)
		},
	}
}
