package cmd

import (
	"context"

	mcpserver "github.com/rouguangruye/skill-sync/internal/mcp"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start MCP server (stdio transport)",
	Long: `Start the skill-sync MCP server using stdio transport.

This allows AI agents to interact with skill-sync through the Model Context
Protocol (MCP). Configure your MCP client to run:

  skill-sync serve

Example MCP client configuration:
  {
    "mcpServers": {
      "skill-sync": {
        "command": "skill-sync",
        "args": ["serve"]
      }
    }
  }`,
	RunE: func(cmd *cobra.Command, args []string) error {
		srv := mcpserver.NewServer(Version)
		return srv.Run(context.Background(), &mcp.StdioTransport{})
	},
}
