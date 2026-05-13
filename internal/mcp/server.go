package mcp

import (
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func NewServer(version string) *mcpsdk.Server {
	server := mcpsdk.NewServer(&mcpsdk.Implementation{
		Name:    "skill-sync",
		Version: version,
	}, nil)

	mcpsdk.AddTool(server, &mcpsdk.Tool{
		Name:        "skill_sync_list",
		Description: "List installed skills across central store, global agent directories, and project directories",
	}, handleList)

	mcpsdk.AddTool(server, &mcpsdk.Tool{
		Name:        "skill_sync_find",
		Description: "Search for skills on skills.sh by keyword",
	}, handleFind)

	mcpsdk.AddTool(server, &mcpsdk.Tool{
		Name:        "skill_sync_add",
		Description: "Install a skill from GitHub (owner/repo), GitLab URL, or local path into the central store",
	}, handleAdd)

	mcpsdk.AddTool(server, &mcpsdk.Tool{
		Name:        "skill_sync_remove",
		Description: "Remove installed skills from the central store",
	}, handleRemove)

	mcpsdk.AddTool(server, &mcpsdk.Tool{
		Name:        "skill_sync_push",
		Description: "Push skills from central store to agent directories (global or project-level). Only subscribed skills are pushed unless specific skills are provided.",
	}, handlePush)

	mcpsdk.AddTool(server, &mcpsdk.Tool{
		Name:        "skill_sync_pull",
		Description: "Pull skills from agent directories into the central store. Pulls all skills from the target directory.",
	}, handlePull)

	mcpsdk.AddTool(server, &mcpsdk.Tool{
		Name:        "skill_sync_scan",
		Description: "Scan agent directories and compare skills against central store. Returns sync status (new, modified, synced) for each skill without making changes.",
	}, handleScan)

	mcpsdk.AddTool(server, &mcpsdk.Tool{
		Name:        "skill_sync_check",
		Description: "Check if installed skills have updates available on their remote source",
	}, handleCheck)

	mcpsdk.AddTool(server, &mcpsdk.Tool{
		Name:        "skill_sync_update",
		Description: "Update all installed skills that have updates available",
	}, handleUpdate)

	mcpsdk.AddTool(server, &mcpsdk.Tool{
		Name:        "skill_sync_config_show",
		Description: "Show the current skill-sync configuration including agents, projects, and sync settings",
	}, handleConfigShow)

	mcpsdk.AddTool(server, &mcpsdk.Tool{
		Name:        "skill_sync_config_list_agents",
		Description: "List all configured agents with their paths and subscriptions",
	}, handleConfigListAgents)

	mcpsdk.AddTool(server, &mcpsdk.Tool{
		Name:        "skill_sync_config_subscribe",
		Description: "Set skill subscriptions for an agent. This determines which skills are synced during push. This replaces the existing subscription list.",
	}, handleConfigSubscribe)

	return server
}
