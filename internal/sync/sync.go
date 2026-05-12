package sync

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/rouguangruye/skill-sync/internal/agent"
	"github.com/rouguangruye/skill-sync/internal/config"
	"github.com/rouguangruye/skill-sync/internal/skill"
)

var (
	successStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	warnStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	infoStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	dimStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
)

type SyncTarget struct {
	AgentName string
	Dir       string
	Scope     string   // "global" or "project"
	Project   string   // project path if scope is "project"
	Skills    []string // subscribed skills (empty = nothing to sync)
}

type SyncOptions struct {
	Force    bool
	DiffOnly bool
	Skills   []string // CLI-level skill filter, overrides subscription
}

func ResolveTargets(cfg *config.Config, agentNames []string, projectPaths []string, all bool, useDefaults bool) []SyncTarget {
	var targets []SyncTarget

	if all {
		for name, ag := range cfg.Agents {
			globalDir := config.ResolveGlobalPath(ag)
			targets = append(targets, SyncTarget{AgentName: name, Dir: globalDir, Scope: "global", Skills: cfg.ResolveGlobalSkills(name)})
		}
		for _, proj := range cfg.Projects {
			agents := proj.AllProjectAgents()
			if len(agents) == 0 {
				agents = agent.DetectProjectAgents(proj.Path, cfg.Agents)
			}
			for _, agName := range agents {
				dir := agent.ResolveProjectSkillsDir(proj.Path, agName, cfg.Agents)
				if dir != "" {
					targets = append(targets, SyncTarget{
						AgentName: agName,
						Dir:       dir,
						Scope:     "project",
						Project:   proj.Path,
						Skills:    proj.ResolveProjectSkills(agName),
					})
				}
			}
		}
		return targets
	}

	if len(projectPaths) > 0 {
		for _, projPath := range projectPaths {
			absPath, _ := filepath.Abs(config.ExpandPath(projPath))
			// Find matching project config for subscriptions
			var projCfg *config.ProjectConfig
			for i := range cfg.Projects {
				if cfg.Projects[i].Path == absPath {
					projCfg = &cfg.Projects[i]
					break
				}
			}

			agentsToUse := agentNames
			if len(agentsToUse) == 0 {
				if projCfg != nil {
					agentsToUse = projCfg.AllProjectAgents()
				}
				if len(agentsToUse) == 0 {
					agentsToUse = agent.DetectProjectAgents(absPath, cfg.Agents)
				}
			}
			for _, agName := range agentsToUse {
				dir := agent.ResolveProjectSkillsDir(absPath, agName, cfg.Agents)
				if dir != "" {
					var skills []string
					if projCfg != nil {
						skills = projCfg.ResolveProjectSkills(agName)
					}
					targets = append(targets, SyncTarget{
						AgentName: agName,
						Dir:       dir,
						Scope:     "project",
						Project:   absPath,
						Skills:    skills,
					})
				}
			}
		}
		return targets
	}

	if len(agentNames) > 0 {
		for _, name := range agentNames {
			resolved := resolveAgentName(name, cfg.Agents)
			if resolved == "" {
				fmt.Fprintf(os.Stderr, "  Warning: unknown agent %q, skipping\n", name)
				continue
			}
			ag := cfg.Agents[resolved]
			globalDir := config.ResolveGlobalPath(ag)
			targets = append(targets, SyncTarget{AgentName: resolved, Dir: globalDir, Scope: "global", Skills: cfg.ResolveGlobalSkills(resolved)})
		}
		return targets
	}

	if useDefaults {
		if len(cfg.Sync.DefaultAgents) > 0 {
			for _, name := range cfg.Sync.DefaultAgents {
				ag, ok := cfg.Agents[name]
				if !ok {
					continue
				}
				globalDir := config.ResolveGlobalPath(ag)
				targets = append(targets, SyncTarget{AgentName: name, Dir: globalDir, Scope: "global", Skills: cfg.ResolveGlobalSkills(name)})
			}
		}

		// Also include registered projects in default scan
		for _, proj := range cfg.Projects {
			projPath := config.ExpandPath(proj.Path)
			agents := proj.AllProjectAgents()
			if len(agents) == 0 {
				agents = agent.DetectProjectAgents(projPath, cfg.Agents)
			}
			for _, agName := range agents {
				dir := agent.ResolveProjectSkillsDir(projPath, agName, cfg.Agents)
				if dir != "" {
					targets = append(targets, SyncTarget{
						AgentName: agName,
						Dir:       dir,
						Scope:     "project",
						Project:   projPath,
						Skills:    proj.ResolveProjectSkills(agName),
					})
				}
			}
		}
	}

	return targets
}

func Pull(targets []SyncTarget, opts SyncOptions) error {
	centralDir := config.SkillsHome()
	if err := os.MkdirAll(centralDir, 0o755); err != nil {
		return err
	}

	for _, t := range targets {
		label := t.AgentName
		if t.Scope == "project" {
			label = fmt.Sprintf("%s @ %s", t.AgentName, agent.ShortenPath(t.Project))
		}

		if !dirExists(t.Dir) {
			fmt.Println(dimStyle.Render(fmt.Sprintf("  Skipping %s: directory not found (%s)", label, agent.ShortenPath(t.Dir))))
			continue
		}

		skillNames, err := agent.ScanSkillsInDir(t.Dir)
		if err != nil {
			fmt.Println(warnStyle.Render(fmt.Sprintf("  Skipping %s (%s): %v", label, t.Dir, err)))
			continue
		}
		if len(skillNames) == 0 {
			fmt.Println(dimStyle.Render(fmt.Sprintf("  Skipping %s: no skills found in %s", label, agent.ShortenPath(t.Dir))))
			continue
		}

		if len(opts.Skills) > 0 {
			skillNames = filterSkills(skillNames, nil, opts.Skills)
			if len(skillNames) == 0 {
				fmt.Println(dimStyle.Render(fmt.Sprintf("  Skipping %s: specified skill(s) not found in %s", label, agent.ShortenPath(t.Dir))))
				continue
			}
		}

		fmt.Println(infoStyle.Render(fmt.Sprintf("  Pulling from %s (%d skills)", label, len(skillNames))))

		for _, name := range skillNames {
			srcDir := filepath.Join(t.Dir, name)
			dstDir := filepath.Join(centralDir, name)

			if dirExists(dstDir) {
				hasDiff, _ := skill.HasDifferences(srcDir, dstDir)
				if !hasDiff {
					fmt.Println(dimStyle.Render(fmt.Sprintf("    %s (up to date)", name)))
					continue
				}

				diffs, _ := skill.CompareSkillDirs(srcDir, dstDir)
				fmt.Println(warnStyle.Render(fmt.Sprintf("    %s (conflict)", name)))
				fmt.Print(skill.FormatDiff(diffs))

				if opts.DiffOnly {
					continue
				}

				if !opts.Force {
					action, err := promptConflict(name)
					if err != nil || action == "skip" {
						fmt.Println(dimStyle.Render("    Skipped"))
						continue
					}
					if action == "keep" {
						fmt.Println(dimStyle.Render("    Kept existing"))
						continue
					}
				}
			}

			if opts.DiffOnly {
				fmt.Println(infoStyle.Render(fmt.Sprintf("    %s (would copy)", name)))
				continue
			}

			os.RemoveAll(dstDir)
			if err := skill.CopyDir(srcDir, dstDir); err != nil {
				fmt.Println(errorStyle.Render(fmt.Sprintf("    %s: copy failed: %v", name, err)))
				continue
			}
			fmt.Println(successStyle.Render(fmt.Sprintf("    %s ✓", name)))
		}
	}
	return nil
}

func Push(targets []SyncTarget, opts SyncOptions) error {
	centralDir := config.SkillsHome()
	skillNames, err := agent.ScanSkillsInDir(centralDir)
	if err != nil {
		return fmt.Errorf("failed to scan central skills: %w", err)
	}
	if len(skillNames) == 0 {
		fmt.Println(dimStyle.Render("  No skills in central directory to push"))
		return nil
	}

	for _, t := range targets {
		label := t.AgentName
		if t.Scope == "project" {
			label = fmt.Sprintf("%s @ %s", t.AgentName, agent.ShortenPath(t.Project))
		}
		if !dirExists(t.Dir) {
			if opts.DiffOnly {
				fmt.Println(dimStyle.Render(fmt.Sprintf("  Skipping %s: directory does not exist (%s)", label, t.Dir)))
				continue
			}
			if t.Scope == "project" {
				if err := os.MkdirAll(t.Dir, 0o755); err != nil {
					fmt.Println(errorStyle.Render(fmt.Sprintf("  Skipping %s: failed to create directory %s: %v", label, t.Dir, err)))
					continue
				}
				fmt.Println(dimStyle.Render(fmt.Sprintf("  Created directory: %s", agent.ShortenPath(t.Dir))))
			} else {
				fmt.Println(dimStyle.Render(fmt.Sprintf("  Skipping %s: directory does not exist (%s)", label, t.Dir)))
				continue
			}
		}

		filtered := filterSkills(skillNames, t.Skills, opts.Skills)
		if len(filtered) == 0 {
			fmt.Println(dimStyle.Render(fmt.Sprintf("  Skipping %s: no skills to push (no subscription or filter)", label)))
			continue
		}

		fmt.Println(infoStyle.Render(fmt.Sprintf("  Pushing to %s (%d skills)", label, len(filtered))))

		for _, name := range filtered {
			srcDir := filepath.Join(centralDir, name)
			dstDir := filepath.Join(t.Dir, name)

			if dirExists(dstDir) {
				hasDiff, _ := skill.HasDifferences(srcDir, dstDir)
				if !hasDiff {
					fmt.Println(dimStyle.Render(fmt.Sprintf("    %s (up to date)", name)))
					continue
				}

				diffs, _ := skill.CompareSkillDirs(srcDir, dstDir)
				fmt.Println(warnStyle.Render(fmt.Sprintf("    %s (conflict)", name)))
				fmt.Print(skill.FormatDiff(diffs))

				if opts.DiffOnly {
					continue
				}

				if !opts.Force {
					action, err := promptConflict(name)
					if err != nil || action == "skip" {
						fmt.Println(dimStyle.Render("    Skipped"))
						continue
					}
					if action == "keep" {
						fmt.Println(dimStyle.Render("    Kept existing"))
						continue
					}
				}
			}

			if opts.DiffOnly {
				fmt.Println(infoStyle.Render(fmt.Sprintf("    %s (would copy)", name)))
				continue
			}

			os.RemoveAll(dstDir)
			if err := skill.CopyDir(srcDir, dstDir); err != nil {
				fmt.Println(errorStyle.Render(fmt.Sprintf("    %s: copy failed: %v", name, err)))
				continue
			}
			fmt.Println(successStyle.Render(fmt.Sprintf("    %s ✓", name)))
		}
	}
	return nil
}

// resolveAgentName returns the exact key in agents that matches name, trying
// exact match first, then prefix match (e.g. "claude" → "claude-code").
// If multiple agents match the prefix, it returns empty string (ambiguous).
func resolveAgentName(name string, agents map[string]config.AgentConfig) string {
	if _, ok := agents[name]; ok {
		return name
	}
	var match string
	for key := range agents {
		if strings.HasPrefix(key, name) {
			if match != "" {
				// Ambiguous: multiple agents match the prefix
				return ""
			}
			match = key
		}
	}
	return match
}

// filterSkills applies skill filtering with priority: cliFilter > subscription.
// - If cliFilter is set, only skills matching it are kept.
// - Else if subscription is set, only skills matching it are kept.
// - If neither is set (no subscription), returns empty — nothing to sync.
func filterSkills(allSkills, subscription, cliFilter []string) []string {
	filter := cliFilter
	if len(filter) == 0 {
		filter = subscription
	}
	if len(filter) == 0 {
		// No subscription and no CLI filter: nothing to sync
		return nil
	}
	filterSet := make(map[string]bool, len(filter))
	for _, s := range filter {
		filterSet[s] = true
	}
	var result []string
	for _, s := range allSkills {
		if filterSet[s] {
			result = append(result, s)
		}
	}
	return result
}

func promptConflict(skillName string) (string, error) {
	var action string
	err := huh.NewSelect[string]().
		Title(fmt.Sprintf("Conflict: %s already exists. What to do?", skillName)).
		Options(
			huh.NewOption("Overwrite with source", "overwrite"),
			huh.NewOption("Keep existing", "keep"),
			huh.NewOption("Skip", "skip"),
		).
		Value(&action).
		Run()
	return action, err
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
