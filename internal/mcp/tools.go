package mcp

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	agentpkg "github.com/rouguangruye/skill-sync/internal/agent"
	"github.com/rouguangruye/skill-sync/internal/config"
	"github.com/rouguangruye/skill-sync/internal/registry"
	skillpkg "github.com/rouguangruye/skill-sync/internal/skill"
	"github.com/rouguangruye/skill-sync/internal/source"
	syncpkg "github.com/rouguangruye/skill-sync/internal/sync"

	mcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

func handleList(ctx context.Context, req *mcp.CallToolRequest, input ListInput) (*mcp.CallToolResult, ListOutput, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, ListOutput{}, err
	}

	var skills []agentpkg.SkillInfo

	if input.Global {
		skills, err = agentpkg.ListGlobalSkills(cfg)
	} else if input.Project != "" {
		projCfg := &config.Config{
			Agents: cfg.Agents,
			Projects: []config.ProjectConfig{
				{Path: input.Project},
			},
		}
		skills, err = agentpkg.ListProjectSkills(projCfg)
	} else {
		skills, err = agentpkg.ListAllSkills(cfg)
	}
	if err != nil {
		return nil, ListOutput{}, err
	}

	if input.Agent != "" {
		var filtered []agentpkg.SkillInfo
		for _, s := range skills {
			if s.Agent == input.Agent || s.Scope == "central" {
				filtered = append(filtered, s)
			}
		}
		skills = filtered
	}

	entries := make([]SkillEntry, 0, len(skills))
	for _, s := range skills {
		entries = append(entries, SkillEntry{
			Name:    s.Name,
			Path:    s.Path,
			Agent:   s.Agent,
			Scope:   s.Scope,
			Project: s.Project,
		})
	}

	return nil, ListOutput{Skills: entries}, nil
}

func handleFind(ctx context.Context, req *mcp.CallToolRequest, input FindInput) (*mcp.CallToolResult, FindOutput, error) {
	if input.Query == "" {
		return nil, FindOutput{}, fmt.Errorf("query is required")
	}
	limit := input.Limit
	if limit <= 0 {
		limit = 10
	}

	results, err := registry.SearchSkills(input.Query, limit)
	if err != nil {
		return nil, FindOutput{}, err
	}

	out := FindOutput{}
	for _, r := range results {
		pkg := r.Source
		if pkg == "" {
			pkg = r.Slug
		}
		out.Results = append(out.Results, FindResult{
			Name:     r.Name,
			Slug:     r.Slug,
			Source:   pkg,
			Installs: registry.FormatInstalls(r.Installs),
			URL:      "https://skills.sh/" + r.Slug,
		})
	}
	return nil, out, nil
}

func handleAdd(ctx context.Context, req *mcp.CallToolRequest, input AddInput) (*mcp.CallToolResult, AddOutput, error) {
	if input.Source == "" {
		return nil, AddOutput{}, fmt.Errorf("source is required")
	}

	ps := source.Parse(input.Source)
	ownerRepo := source.GetOwnerRepo(ps)

	tmpDir, skills, err := source.FetchSkills(ps)
	if err != nil {
		return nil, AddOutput{}, fmt.Errorf("failed to fetch skills: %w", err)
	}
	defer source.Cleanup(tmpDir, ps)

	if len(skills) == 0 {
		return nil, AddOutput{}, fmt.Errorf("no skills found in source")
	}

	if len(input.Skills) > 0 {
		filterSet := make(map[string]bool)
		for _, s := range input.Skills {
			filterSet[s] = true
		}
		var filtered []*skillpkg.Skill
		for _, s := range skills {
			if filterSet[s.Name] {
				filtered = append(filtered, s)
			}
		}
		skills = filtered
		if len(skills) == 0 {
			return nil, AddOutput{}, fmt.Errorf("no matching skills found for the specified filter")
		}
	}

	centralDir := config.SkillsHome()
	lock, _ := config.LoadLock()

	var installed, failed []string
	for _, s := range skills {
		dstDir := filepath.Join(centralDir, s.Name)
		os.RemoveAll(dstDir)
		if err := skillpkg.CopyDir(s.Path, dstDir); err != nil {
			failed = append(failed, s.Name)
			continue
		}

		lock.AddSkill(s.Name, config.SkillLockEntry{
			Source:     ownerRepo,
			SourceType: string(ps.Type),
			SourceURL:  ps.URL,
			SkillPath:  getRelSkillPath(tmpDir, s.Path),
		})
		installed = append(installed, s.Name)
	}

	if err := config.SaveLock(lock); err != nil {
		return nil, AddOutput{}, fmt.Errorf("failed to save lock file: %w", err)
	}

	if len(installed) > 0 && (len(input.Agents) > 0 || input.Global || input.All) {
		cfg, err := config.Load()
		if err != nil {
			return nil, AddOutput{Installed: installed, Failed: failed}, nil
		}

		agents := input.Agents
		if input.Global || input.All {
			for name := range cfg.Agents {
				agents = append(agents, name)
			}
		}

		targets := syncpkg.ResolveTargets(cfg, agents, nil, input.All, false)
		if len(targets) > 0 {
			syncpkg.Push(targets, syncpkg.SyncOptions{
				Force:  true,
				Skills: installed,
			})
		}
	}

	return nil, AddOutput{Installed: installed, Failed: failed}, nil
}

func handleRemove(ctx context.Context, req *mcp.CallToolRequest, input RemoveInput) (*mcp.CallToolResult, RemoveOutput, error) {
	if len(input.Skills) == 0 {
		return nil, RemoveOutput{}, fmt.Errorf("at least one skill name is required")
	}

	centralDir := config.SkillsHome()
	lock, _ := config.LoadLock()

	var removed, failed []string
	for _, name := range input.Skills {
		dir := filepath.Join(centralDir, name)
		if err := skillpkg.RemoveSkillDir(dir); err != nil && !os.IsNotExist(err) {
			failed = append(failed, name)
			continue
		}
		lock.RemoveSkill(name)
		removed = append(removed, name)
	}

	config.SaveLock(lock)
	return nil, RemoveOutput{Removed: removed, Failed: failed}, nil
}

func handlePush(ctx context.Context, req *mcp.CallToolRequest, input PushInput) (*mcp.CallToolResult, PushOutput, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, PushOutput{}, err
	}

	targets := syncpkg.ResolveTargets(cfg, input.Agents, input.Projects, input.All, false)
	if len(targets) == 0 {
		return nil, PushOutput{}, fmt.Errorf("no targets to push to; specify agents, projects, or use all")
	}

	centralDir := config.SkillsHome()
	var results []SyncResult

	for _, t := range targets {
		sr := SyncResult{
			Agent:   t.AgentName,
			Scope:   t.Scope,
			Project: t.Project,
			Dir:     t.Dir,
		}

		if !dirExists(t.Dir) {
			if t.Scope == "project" {
				if err := os.MkdirAll(t.Dir, 0o755); err != nil {
					sr.Errors = append(sr.Errors, fmt.Sprintf("failed to create directory: %v", err))
					results = append(results, sr)
					continue
				}
			} else {
				sr.Skipped = append(sr.Skipped, "directory does not exist")
				results = append(results, sr)
				continue
			}
		}

		skillNames, err := agentpkg.ScanSkillsInDir(centralDir)
		if err != nil {
			sr.Errors = append(sr.Errors, err.Error())
			results = append(results, sr)
			continue
		}

		filtered := filterSkillsForMCP(skillNames, t.Skills, input.Skills)
		if len(filtered) == 0 {
			sr.Skipped = append(sr.Skipped, "no skills to push")
			results = append(results, sr)
			continue
		}

		for _, name := range filtered {
			srcDir := filepath.Join(centralDir, name)
			dstDir := filepath.Join(t.Dir, name)

			if dirExists(dstDir) {
				hasDiff, _ := skillpkg.HasDifferences(srcDir, dstDir)
				if !hasDiff {
					sr.Synced = append(sr.Synced, name)
					continue
				}
				if !input.Force {
					sr.Conflicts = append(sr.Conflicts, Conflict{Skill: name})
					continue
				}
			}

			os.RemoveAll(dstDir)
			if err := skillpkg.CopyDir(srcDir, dstDir); err != nil {
				sr.Errors = append(sr.Errors, fmt.Sprintf("%s: %v", name, err))
				continue
			}
			sr.Synced = append(sr.Synced, name)
		}

		results = append(results, sr)
	}

	return nil, PushOutput{Targets: results}, nil
}

func handlePull(ctx context.Context, req *mcp.CallToolRequest, input PullInput) (*mcp.CallToolResult, PullOutput, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, PullOutput{}, err
	}

	targets := syncpkg.ResolveTargets(cfg, input.Agents, input.Projects, false, false)
	if len(targets) == 0 {
		return nil, PullOutput{}, fmt.Errorf("no targets to pull from; specify agents or projects")
	}

	centralDir := config.SkillsHome()
	if err := os.MkdirAll(centralDir, 0o755); err != nil {
		return nil, PullOutput{}, err
	}

	var results []SyncResult

	for _, t := range targets {
		sr := SyncResult{
			Agent:   t.AgentName,
			Scope:   t.Scope,
			Project: t.Project,
			Dir:     t.Dir,
		}

		if !dirExists(t.Dir) {
			sr.Skipped = append(sr.Skipped, "directory not found")
			results = append(results, sr)
			continue
		}

		skillNames, err := agentpkg.ScanSkillsInDir(t.Dir)
		if err != nil {
			sr.Errors = append(sr.Errors, err.Error())
			results = append(results, sr)
			continue
		}
		if len(skillNames) == 0 {
			sr.Skipped = append(sr.Skipped, "no skills found")
			results = append(results, sr)
			continue
		}

		if len(input.Skills) > 0 {
			skillNames = filterSkillsForMCP(skillNames, nil, input.Skills)
		}

		for _, name := range skillNames {
			srcDir := filepath.Join(t.Dir, name)
			dstDir := filepath.Join(centralDir, name)

			if dirExists(dstDir) {
				hasDiff, _ := skillpkg.HasDifferences(srcDir, dstDir)
				if !hasDiff {
					sr.Synced = append(sr.Synced, name)
					continue
				}
				if !input.Force {
					sr.Conflicts = append(sr.Conflicts, Conflict{Skill: name})
					continue
				}
			}

			os.RemoveAll(dstDir)
			if err := skillpkg.CopyDir(srcDir, dstDir); err != nil {
				sr.Errors = append(sr.Errors, fmt.Sprintf("%s: %v", name, err))
				continue
			}
			sr.Synced = append(sr.Synced, name)
		}

		results = append(results, sr)
	}

	return nil, PullOutput{Targets: results}, nil
}

func handleScan(ctx context.Context, req *mcp.CallToolRequest, input ScanInput) (*mcp.CallToolResult, ScanOutput, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, ScanOutput{}, err
	}

	targets := syncpkg.ResolveTargets(cfg, input.Agents, input.Projects, input.All, true)
	if len(targets) == 0 {
		return nil, ScanOutput{}, fmt.Errorf("no targets to scan; specify agents, projects, or use all")
	}

	centralDir := config.SkillsHome()
	var scanTargets []ScanTarget

	for _, t := range targets {
		st := ScanTarget{
			Agent:   t.AgentName,
			Scope:   t.Scope,
			Project: t.Project,
			Dir:     t.Dir,
		}

		skillNames, err := agentpkg.ScanSkillsInDir(t.Dir)
		if err != nil {
			scanTargets = append(scanTargets, st)
			continue
		}

		for _, name := range skillNames {
			dstDir := filepath.Join(centralDir, name)
			if !dirExists(dstDir) {
				st.Skills = append(st.Skills, ScanSkillEntry{Name: name, Status: "new"})
				continue
			}
			hasDiff, _ := skillpkg.HasDifferences(filepath.Join(t.Dir, name), dstDir)
			if hasDiff {
				st.Skills = append(st.Skills, ScanSkillEntry{Name: name, Status: "modified"})
			} else {
				st.Skills = append(st.Skills, ScanSkillEntry{Name: name, Status: "synced"})
			}
		}

		scanTargets = append(scanTargets, st)
	}

	return nil, ScanOutput{Targets: scanTargets}, nil
}

func handleCheck(ctx context.Context, req *mcp.CallToolRequest, input CheckInput) (*mcp.CallToolResult, CheckOutput, error) {
	lock, err := config.LoadLock()
	if err != nil {
		return nil, CheckOutput{}, err
	}

	if len(lock.Skills) == 0 {
		return nil, CheckOutput{}, fmt.Errorf("no skills tracked in lock file")
	}

	var updates, upToDate, skipped, errors []string

	for name, entry := range lock.Skills {
		if entry.SkillFolderHash == "" || entry.SkillPath == "" || entry.Source == "" {
			skipped = append(skipped, name)
			continue
		}

		latestHash, err := registry.FetchSkillFolderHash(entry.Source, entry.SkillPath, "")
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", name, err))
			continue
		}

		if latestHash != entry.SkillFolderHash {
			updates = append(updates, name)
		} else {
			upToDate = append(upToDate, name)
		}
	}

	sort.Strings(updates)
	sort.Strings(upToDate)
	sort.Strings(skipped)
	sort.Strings(errors)

	return nil, CheckOutput{
		UpdatesAvailable: updates,
		UpToDate:         upToDate,
		Skipped:          skipped,
		Errors:           errors,
	}, nil
}

func handleUpdate(ctx context.Context, req *mcp.CallToolRequest, input UpdateInput) (*mcp.CallToolResult, UpdateOutput, error) {
	lock, err := config.LoadLock()
	if err != nil {
		return nil, UpdateOutput{}, err
	}

	if len(lock.Skills) == 0 {
		return nil, UpdateOutput{}, fmt.Errorf("no skills tracked in lock file")
	}

	centralDir := config.SkillsHome()
	var updated, failed []string

	for name, entry := range lock.Skills {
		if entry.SkillFolderHash == "" || entry.SkillPath == "" || entry.Source == "" {
			continue
		}
		latestHash, err := registry.FetchSkillFolderHash(entry.Source, entry.SkillPath, "")
		if err != nil {
			continue
		}
		if latestHash == entry.SkillFolderHash {
			continue
		}

		ps := source.Parse(entry.SourceURL)
		if ps.Type == source.SourceGit || ps.Type == source.SourceGitHub || ps.Type == source.SourceGitLab {
			if entry.SkillPath != "" {
				ps.Subpath = filepath.Dir(entry.SkillPath)
			}
		}

		tmpDir, skills, err := source.FetchSkills(ps)
		if err != nil {
			failed = append(failed, name)
			continue
		}

		var found *skillpkg.Skill
		for _, s := range skills {
			if s.Name == name {
				found = s
				break
			}
		}

		if found == nil {
			source.Cleanup(tmpDir, ps)
			failed = append(failed, name)
			continue
		}

		dstDir := filepath.Join(centralDir, name)
		os.RemoveAll(dstDir)
		if err := skillpkg.CopyDir(found.Path, dstDir); err != nil {
			source.Cleanup(tmpDir, ps)
			failed = append(failed, name)
			continue
		}

		newHash, _ := registry.FetchSkillFolderHash(entry.Source, entry.SkillPath, "")
		if newHash != "" {
			entry.SkillFolderHash = newHash
		}
		lock.AddSkill(name, entry)
		source.Cleanup(tmpDir, ps)
		updated = append(updated, name)
	}

	config.SaveLock(lock)
	return nil, UpdateOutput{Updated: updated, Failed: failed}, nil
}

func handleConfigShow(ctx context.Context, req *mcp.CallToolRequest, input ConfigShowInput) (*mcp.CallToolResult, ConfigShowOutput, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, ConfigShowOutput{}, err
	}

	agents := make(map[string]AgentInfo)
	for name, ag := range cfg.Agents {
		agents[name] = AgentInfo{
			Path:          ag.Path,
			ProjectPath:   ag.ProjectPath,
			Subscriptions: ag.Subscriptions,
		}
	}

	projects := make([]ProjectInfo, 0, len(cfg.Projects))
	for _, p := range cfg.Projects {
		projects = append(projects, ProjectInfo{
			Path:          p.Path,
			Subscriptions: p.Subscriptions,
		})
	}

	return nil, ConfigShowOutput{
		Agents:   agents,
		Projects: projects,
		Sync: SyncInfo{
			DefaultAgents: cfg.Sync.DefaultAgents,
		},
	}, nil
}

func handleConfigListAgents(ctx context.Context, req *mcp.CallToolRequest, input ConfigListAgentsInput) (*mcp.CallToolResult, ConfigListAgentsOutput, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, ConfigListAgentsOutput{}, err
	}

	var names []string
	for n := range cfg.Agents {
		names = append(names, n)
	}
	sort.Strings(names)

	agents := make([]AgentDetail, 0, len(names))
	for _, n := range names {
		ag := cfg.Agents[n]
		agents = append(agents, AgentDetail{
			Name:          n,
			Path:          ag.Path,
			ProjectPath:   ag.ProjectPath,
			Subscriptions: ag.Subscriptions,
		})
	}

	return nil, ConfigListAgentsOutput{Agents: agents}, nil
}

func handleConfigSubscribe(ctx context.Context, req *mcp.CallToolRequest, input ConfigSubscribeInput) (*mcp.CallToolResult, ConfigSubscribeOutput, error) {
	if input.Agent == "" {
		return nil, ConfigSubscribeOutput{}, fmt.Errorf("agent name is required")
	}
	if len(input.Skills) == 0 {
		return nil, ConfigSubscribeOutput{}, fmt.Errorf("at least one skill is required")
	}

	cfg, err := config.Load()
	if err != nil {
		return nil, ConfigSubscribeOutput{}, err
	}

	ag, ok := cfg.Agents[input.Agent]
	if !ok {
		return nil, ConfigSubscribeOutput{}, fmt.Errorf("agent %q not found; use skill_sync_config_list_agents to see available agents", input.Agent)
	}

	ag.Subscriptions = input.Skills
	cfg.Agents[input.Agent] = ag

	if err := cfg.Save(); err != nil {
		return nil, ConfigSubscribeOutput{}, err
	}

	return nil, ConfigSubscribeOutput{Agent: input.Agent, Skills: input.Skills}, nil
}

func getRelSkillPath(base, skillPath string) string {
	rel, err := filepath.Rel(base, skillPath)
	if err != nil {
		return skillPath
	}
	return rel
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func filterSkillsForMCP(allSkills, subscription, cliFilter []string) []string {
	filter := cliFilter
	if len(filter) == 0 {
		filter = subscription
	}
	if len(filter) == 0 {
		return nil
	}
	filterSet := make(map[string]bool, len(filter))
	for _, s := range filter {
		filterSet[strings.TrimSpace(s)] = true
	}
	var result []string
	for _, s := range allSkills {
		if filterSet[s] {
			result = append(result, s)
		}
	}
	return result
}
