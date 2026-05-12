package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/rouguangruye/skill-sync/internal/config"
	"github.com/rouguangruye/skill-sync/internal/skill"
	"github.com/rouguangruye/skill-sync/internal/source"
	syncer "github.com/rouguangruye/skill-sync/internal/sync"
	"github.com/spf13/cobra"
)

var (
	addGlobal bool
	addAgent  []string
	addSkill  []string
	addYes    bool
	addCopy   bool
	addAll    bool
)

var addCmd = &cobra.Command{
	Use:   "add <source>",
	Short: "Install a skill from GitHub, GitLab, or local path",
	Long: `Install skills from various sources:
  skill-sync add owner/repo              # GitHub shorthand
  skill-sync add https://github.com/o/r  # GitHub URL
  skill-sync add ./local-skills          # Local path
  skill-sync add owner/repo --skill name # Specific skill`,
	Args: cobra.ExactArgs(1),
	RunE: runAdd,
}

func init() {
	addCmd.Flags().BoolVarP(&addGlobal, "global", "g", false, "Install to global skills directory")
	addCmd.Flags().StringSliceVarP(&addAgent, "agent", "a", nil, "Target agent(s)")
	addCmd.Flags().StringSliceVarP(&addSkill, "skill", "s", nil, "Specific skill name(s) to install")
	addCmd.Flags().BoolVarP(&addYes, "yes", "y", false, "Skip confirmation prompts")
	addCmd.Flags().BoolVar(&addCopy, "copy", false, "Copy files instead of symlinking")
	addCmd.Flags().BoolVar(&addAll, "all", false, "Install all skills to all agents")
}

func runAdd(cmd *cobra.Command, args []string) error {
	return runAddWithArgs(args[0], "")
}

func runAddWithArgs(src string, skillFilter string) error {
	showLogo()
	fmt.Println()

	ps := source.Parse(src)
	ownerRepo := source.GetOwnerRepo(ps)

	okStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("2"))

	fmt.Println(titleStyle.Render("  Installing skills"))
	if ownerRepo != "" {
		fmt.Println(dimStyle.Render(fmt.Sprintf("  Source: %s", ownerRepo)))
	}
	fmt.Println()

	if skillFilter != "" && len(addSkill) == 0 {
		addSkill = []string{skillFilter}
	}

	if ps.SkillFilter != "" && len(addSkill) == 0 {
		addSkill = []string{ps.SkillFilter}
	}
	if addCopy {
		fmt.Println(dimStyle.Render("  Note: files are copied by default; --copy is kept for compatibility."))
		fmt.Println()
	}

	tmpDir, skills, err := source.FetchSkills(ps)
	if err != nil {
		return fmt.Errorf("failed to fetch skills: %w", err)
	}
	defer source.Cleanup(tmpDir, ps)

	if len(skills) == 0 {
		fmt.Println(dimStyle.Render("  No skills found in source"))
		searchPath := tmpDir
		if ps.Type == source.SourceLocal {
			searchPath = ps.LocalPath
		}
		if ps.Subpath != "" {
			searchPath = filepath.Join(searchPath, ps.Subpath)
		}
		diagnostics := skill.DiagnoseInvalidSkills(searchPath)
		if len(diagnostics) > 0 {
			fmt.Println()
			fmt.Println(lipgloss.NewStyle().Foreground(lipgloss.Color("3")).Render("  Found invalid SKILL.md files:"))
			limit := 5
			if len(diagnostics) < limit {
				limit = len(diagnostics)
			}
			for i := 0; i < limit; i++ {
				fmt.Printf("    - %s\n", diagnostics[i])
			}
			if len(diagnostics) > limit {
				fmt.Printf("    ... and %d more\n", len(diagnostics)-limit)
			}
		}
		return nil
	}

	if len(addSkill) > 0 {
		filterSet := make(map[string]bool)
		for _, s := range addSkill {
			filterSet[s] = true
		}
		var filtered []*skill.Skill
		for _, s := range skills {
			if filterSet[s.Name] {
				filtered = append(filtered, s)
			}
		}
		skills = filtered
		if len(skills) == 0 {
			fmt.Println(dimStyle.Render("  No matching skills found for the specified filter"))
			return nil
		}
	}

	fmt.Printf("  Found %d skill(s):\n", len(skills))
	for _, s := range skills {
		fmt.Printf("    %s - %s\n", titleStyle.Render(s.Name), dimStyle.Render(s.Description))
	}
	fmt.Println()

	if !addYes && !addAll && len(skills) > 1 {
		var selectedNames []string
		var options []huh.Option[string]
		for _, s := range skills {
			options = append(options, huh.NewOption(fmt.Sprintf("%s - %s", s.Name, s.Description), s.Name))
		}

		err := huh.NewMultiSelect[string]().
			Title("Select skills to install:").
			Options(options...).
			Value(&selectedNames).
			Run()
		if err != nil {
			return nil
		}

		nameSet := make(map[string]bool)
		for _, n := range selectedNames {
			nameSet[n] = true
		}
		var selected []*skill.Skill
		for _, s := range skills {
			if nameSet[s.Name] {
				selected = append(selected, s)
			}
		}
		skills = selected
	}

	centralDir := config.SkillsHome()
	lock, _ := config.LoadLock()
	installed := make([]string, 0, len(skills))

	for _, s := range skills {
		dstDir := filepath.Join(centralDir, s.Name)
		os.RemoveAll(dstDir)
		if err := skill.CopyDir(s.Path, dstDir); err != nil {
			fmt.Println(lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Render(
				fmt.Sprintf("  ✗ %s: %v", s.Name, err)))
			continue
		}

		lock.AddSkill(s.Name, config.SkillLockEntry{
			Source:     ownerRepo,
			SourceType: string(ps.Type),
			SourceURL:  ps.URL,
			SkillPath:  getRelSkillPath(tmpDir, s.Path),
		})
		installed = append(installed, s.Name)
		fmt.Println(okStyle.Render(fmt.Sprintf("  ✓ %s", s.Name)))
	}

	if err := config.SaveLock(lock); err != nil {
		fmt.Println(dimStyle.Render(fmt.Sprintf("  Warning: failed to save lock file: %v", err)))
	}

	fmt.Println()
	fmt.Println(okStyle.Render("  Done!"))
	fmt.Println(dimStyle.Render("  Review skills before use; they run with full agent permissions."))

	if len(installed) > 0 {
		if err := pushInstalledSkills(installed); err != nil {
			return err
		}
	}
	fmt.Println()
	return nil
}

func pushInstalledSkills(installed []string) error {
	agents := append([]string{}, addAgent...)
	if addAll || addGlobal {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config for agent sync: %w", err)
		}
		if len(agents) == 0 {
			agents = make([]string, 0, len(cfg.Agents))
			for name := range cfg.Agents {
				agents = append(agents, name)
			}
			sort.Strings(agents)
		}
	}
	if len(agents) == 0 {
		return nil
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config for agent sync: %w", err)
	}
	targets := syncer.ResolveTargets(cfg, agents, nil, false, false)
	if len(targets) == 0 {
		fmt.Println()
		fmt.Println(dimStyle.Render("  No valid agent targets found for post-install sync."))
		return nil
	}

	fmt.Println()
	fmt.Println(titleStyle.Render("  Syncing installed skills to agent directories"))
	fmt.Println()

	return syncer.Push(targets, syncer.SyncOptions{
		Force:    addYes,
		DiffOnly: false,
		Skills:   installed,
	})
}

func getRelSkillPath(base, skillPath string) string {
	rel, err := filepath.Rel(base, skillPath)
	if err != nil {
		return skillPath
	}
	return rel
}
