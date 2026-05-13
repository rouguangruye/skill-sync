package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/charmbracelet/lipgloss"
	"github.com/rouguangruye/skill-sync/internal/agent"
	"github.com/rouguangruye/skill-sync/internal/config"
	"github.com/rouguangruye/skill-sync/internal/skill"
	syncer "github.com/rouguangruye/skill-sync/internal/sync"
	"github.com/spf13/cobra"
)

var (
	scanAgent   []string
	scanProject []string
	scanAll     bool
	scanDiff    bool
)

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Scan agent directories for skills without pulling",
	Long: `Scan global agent directories and/or project-level agent directories,
showing discovered skills and their sync status against the central store.
No files are copied or modified.`,
	RunE: runScan,
}

func init() {
	scanCmd.Flags().StringSliceVarP(&scanAgent, "agent", "a", nil, "Agent(s) to scan")
	scanCmd.Flags().StringSliceVarP(&scanProject, "project", "p", nil, "Project path(s) to scan")
	scanCmd.Flags().BoolVar(&scanAll, "all", false, "Scan all registered projects and global agents")
	scanCmd.Flags().BoolVar(&scanDiff, "diff", false, "Show diff details for modified skills")
}

func runScan(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	targets := syncer.ResolveTargets(cfg, scanAgent, scanProject, scanAll, true)
	if len(targets) == 0 {
		fmt.Println(dimStyle.Render("No targets to scan."))
		fmt.Println(dimStyle.Render("Use --agent, --project, or --all to specify sources."))
		fmt.Println(dimStyle.Render("Or configure default_agents in: ") + textStyle.Render(config.ConfigPath()))
		return nil
	}

	showLogo()
	fmt.Println()
	fmt.Println(titleStyle.Render("  Scanning agent directories"))
	fmt.Println()

	centralDir := config.SkillsHome()
	newStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Bold(true)
	modifiedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("3")).Bold(true)
	syncedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	warnStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	centralOnlyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("5")).Bold(true)

	var totalSkills, totalNew, totalModified, totalSynced int
	agentSkillSet := make(map[string]bool)

	for _, t := range targets {
		skillNames, err := agent.ScanSkillsInDir(t.Dir)
		if err != nil {
			fmt.Println(warnStyle.Render(fmt.Sprintf("  Skipping %s (%s): %v", t.AgentName, t.Dir, err)))
			continue
		}
		if len(skillNames) == 0 {
			continue
		}

		label := t.AgentName
		if t.Scope == "project" {
			label = fmt.Sprintf("%s @ %s", t.AgentName, agent.ShortenPath(t.Project))
		}

		fmt.Println(titleStyle.Render(fmt.Sprintf("  [%s] %s", t.Scope, label)))
		fmt.Println(dimStyle.Render(fmt.Sprintf("  %s", agent.ShortenPath(t.Dir))))
		fmt.Println()

		for _, name := range skillNames {
			totalSkills++
			agentSkillSet[name] = true
			srcDir := filepath.Join(t.Dir, name)
			dstDir := filepath.Join(centralDir, name)

			if !dirExists(dstDir) {
				totalNew++
				fmt.Printf("    %s  %s\n", newStyle.Render("NEW"), textStyle.Render(name))
				continue
			}

			hasDiff, _ := skill.HasDifferences(srcDir, dstDir)
			if hasDiff {
				totalModified++
				fmt.Printf("    %s  %s\n", modifiedStyle.Render("MOD"), textStyle.Render(name))
				if scanDiff {
					diffs, _ := skill.CompareSkillDirs(srcDir, dstDir)
					fmt.Print(skill.FormatDiff(diffs))
				}
			} else {
				totalSynced++
				fmt.Printf("    %s   %s\n", syncedStyle.Render("OK "), textStyle.Render(name))
			}
		}
		fmt.Println()
	}

	centralSkills, _ := agent.ScanSkillsInDir(centralDir)
	var centralOnlySkills []string
	for _, name := range centralSkills {
		if !agentSkillSet[name] {
			centralOnlySkills = append(centralOnlySkills, name)
		}
	}

	fmt.Println(titleStyle.Render("  [central] Central Store"))
	fmt.Println(dimStyle.Render(fmt.Sprintf("  %s", agent.ShortenPath(centralDir))))
	fmt.Println()

	if len(centralSkills) == 0 {
		fmt.Println(dimStyle.Render("    (empty)"))
	} else {
		for _, name := range centralSkills {
			if agentSkillSet[name] {
				fmt.Printf("    %s   %s\n", syncedStyle.Render("OK "), textStyle.Render(name))
			} else {
				fmt.Printf("    %s  %s\n", centralOnlyStyle.Render("CTR"), textStyle.Render(name))
			}
		}
	}
	fmt.Println()

	fmt.Println(dimStyle.Render("  ─────────────────────────────"))
	fmt.Printf("  Total: %s  ", textStyle.Render(fmt.Sprintf("%d skill(s)", totalSkills)))
	if totalNew > 0 {
		fmt.Printf("%s  ", newStyle.Render(fmt.Sprintf("%d new", totalNew)))
	}
	if totalModified > 0 {
		fmt.Printf("%s  ", modifiedStyle.Render(fmt.Sprintf("%d modified", totalModified)))
	}
	if totalSynced > 0 {
		fmt.Printf("%s", syncedStyle.Render(fmt.Sprintf("%d synced", totalSynced)))
	}
	fmt.Println()
	if len(centralOnlySkills) > 0 {
		fmt.Printf("  Central: %s\n", centralOnlyStyle.Render(fmt.Sprintf("%d only in central store", len(centralOnlySkills))))
	}

	if totalNew > 0 || totalModified > 0 {
		fmt.Println()
		fmt.Println(dimStyle.Render("  Run ") + textStyle.Render("skill-sync pull -a <agent>") + dimStyle.Render(" to pull these skills to the central store."))
	}
	if len(centralOnlySkills) > 0 {
		fmt.Println(dimStyle.Render("  Run ") + textStyle.Render("skill-sync push -a <agent>") + dimStyle.Render(" to push central skills to agent directories."))
	}
	fmt.Println()

	return nil
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
