package mcp

type SkillEntry struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Path        string `json:"path,omitempty"`
	Agent       string `json:"agent,omitempty"`
	Scope       string `json:"scope"`
	Project     string `json:"project,omitempty"`
}

type ListInput struct {
	Agent   string `json:"agent,omitempty" jsonschema:"filter by agent name"`
	Global  bool   `json:"global,omitempty" jsonschema:"list only global agent skills"`
	Project string `json:"project,omitempty" jsonschema:"list only skills from a specific project"`
}

type ListOutput struct {
	Skills []SkillEntry `json:"skills"`
}

type FindInput struct {
	Query string `json:"query" jsonschema:"search keyword for skills on skills.sh"`
	Limit int    `json:"limit,omitempty" jsonschema:"max number of results, default 10"`
}

type FindOutput struct {
	Results []FindResult `json:"results"`
}

type FindResult struct {
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Source   string `json:"source"`
	Installs string `json:"installs,omitempty"`
	URL      string `json:"url"`
}

type AddInput struct {
	Source string   `json:"source" jsonschema:"GitHub shorthand (owner/repo), URL, or local path"`
	Skills []string `json:"skills,omitempty" jsonschema:"specific skill name(s) to install"`
	Agents []string `json:"agents,omitempty" jsonschema:"target agent(s) to push to after install"`
	Global bool     `json:"global,omitempty" jsonschema:"push to all agents' global directories after install"`
	All    bool     `json:"all,omitempty" jsonschema:"push to all agents (global + project) after install"`
}

type AddOutput struct {
	Installed []string `json:"installed"`
	Failed    []string `json:"failed,omitempty"`
}

type RemoveInput struct {
	Skills []string `json:"skills" jsonschema:"skill name(s) to remove"`
}

type RemoveOutput struct {
	Removed []string `json:"removed"`
	Failed  []string `json:"failed,omitempty"`
}

type PushInput struct {
	Agents   []string `json:"agents,omitempty" jsonschema:"agent name(s) to push to"`
	Projects []string `json:"projects,omitempty" jsonschema:"project path(s) to push to"`
	All      bool     `json:"all,omitempty" jsonschema:"push to all agents and projects"`
	Skills   []string `json:"skills,omitempty" jsonschema:"specific skill(s) to push, overrides subscription"`
	Force    bool     `json:"force,omitempty" jsonschema:"skip conflict prompts, overwrite directly"`
}

type PushOutput struct {
	Targets []SyncResult `json:"targets"`
}

type PullInput struct {
	Agents   []string `json:"agents,omitempty" jsonschema:"agent name(s) to pull from"`
	Projects []string `json:"projects,omitempty" jsonschema:"project path(s) to pull from"`
	Skills   []string `json:"skills,omitempty" jsonschema:"specific skill(s) to pull"`
	Force    bool     `json:"force,omitempty" jsonschema:"skip conflict prompts, overwrite directly"`
}

type PullOutput struct {
	Targets []SyncResult `json:"targets"`
}

type SyncResult struct {
	Agent    string       `json:"agent"`
	Scope    string       `json:"scope"`
	Project  string       `json:"project,omitempty"`
	Dir      string       `json:"dir"`
	Synced   []string     `json:"synced,omitempty"`
	Conflicts []Conflict  `json:"conflicts,omitempty"`
	Skipped  []string     `json:"skipped,omitempty"`
	Errors   []string     `json:"errors,omitempty"`
}

type Conflict struct {
	Skill string `json:"skill"`
}

type ScanInput struct {
	Agents   []string `json:"agents,omitempty" jsonschema:"agent name(s) to scan"`
	Projects []string `json:"projects,omitempty" jsonschema:"project path(s) to scan"`
	All      bool     `json:"all,omitempty" jsonschema:"scan all agents and projects"`
}

type ScanOutput struct {
	Targets []ScanTarget `json:"targets"`
}

type ScanTarget struct {
	Agent   string           `json:"agent"`
	Scope   string           `json:"scope"`
	Project string           `json:"project,omitempty"`
	Dir     string           `json:"dir"`
	Skills  []ScanSkillEntry `json:"skills"`
}

type ScanSkillEntry struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

type CheckInput struct{}

type CheckOutput struct {
	UpdatesAvailable []string `json:"updates_available,omitempty"`
	UpToDate         []string `json:"up_to_date,omitempty"`
	Skipped          []string `json:"skipped,omitempty"`
	Errors           []string `json:"errors,omitempty"`
}

type UpdateInput struct{}

type UpdateOutput struct {
	Updated []string `json:"updated,omitempty"`
	Failed  []string `json:"failed,omitempty"`
}

type ConfigShowInput struct{}

type ConfigShowOutput struct {
	Agents   map[string]AgentInfo `json:"agents"`
	Projects []ProjectInfo        `json:"projects,omitempty"`
	Sync     SyncInfo             `json:"sync"`
}

type AgentInfo struct {
	Path          string   `json:"path"`
	ProjectPath   string   `json:"project_path"`
	Subscriptions []string `json:"subscriptions,omitempty"`
}

type ProjectInfo struct {
	Path          string              `json:"path"`
	Subscriptions map[string][]string `json:"subscriptions,omitempty"`
}

type SyncInfo struct {
	DefaultAgents []string `json:"default_agents,omitempty"`
}

type ConfigListAgentsInput struct{}

type ConfigListAgentsOutput struct {
	Agents []AgentDetail `json:"agents"`
}

type AgentDetail struct {
	Name          string   `json:"name"`
	Path          string   `json:"path"`
	ProjectPath   string   `json:"project_path"`
	Subscriptions []string `json:"subscriptions,omitempty"`
}

type ConfigSubscribeInput struct {
	Agent  string   `json:"agent" jsonschema:"agent name to set subscriptions for"`
	Skills []string `json:"skills" jsonschema:"skill name(s) to subscribe"`
}

type ConfigSubscribeOutput struct {
	Agent  string   `json:"agent"`
	Skills []string `json:"skills"`
}
