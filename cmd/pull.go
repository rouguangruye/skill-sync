package cmd

import (
	"fmt"

	"github.com/rushteam/skills-cli/internal/config"
	syncer "github.com/rushteam/skills-cli/internal/sync"
	"github.com/spf13/cobra"
)

var (
	pullAgent   []string
	pullProject []string
	pullForce   bool
	pullDiff    bool
	pullSkills  []string
)

var pullCmd = &cobra.Command{
	Use:   "pull",
	Short: "Pull skills from agent directories to central store",
	Long: `Pull skills from global agent directories and/or project-level agent directories
into the central skills store (~/.skills-cli/skills/).

You must specify at least one target with --agent or --project.
Use --skill to pull only specific skills from the target.

Examples:
  skills-cli pull -a cursor              Pull all skills from cursor's global dir
  skills-cli pull -p ~/myproject         Pull all skills from project's agent dirs
  skills-cli pull -a cursor -s QQ邮箱    Pull specific skill from cursor
  skills-cli pull -p ~/myproject -s QQ邮箱  Pull specific skill from project`,
	RunE: runPull,
}

func init() {
	pullCmd.Flags().StringSliceVarP(&pullAgent, "agent", "a", nil, "Agent(s) to pull from")
	pullCmd.Flags().StringSliceVarP(&pullProject, "project", "p", nil, "Project path(s) to pull from")
	pullCmd.Flags().BoolVar(&pullForce, "force", false, "Skip conflict prompts, overwrite directly")
	pullCmd.Flags().BoolVar(&pullDiff, "diff", false, "Show diff only, do not sync (dry-run)")
	pullCmd.Flags().StringSliceVarP(&pullSkills, "skill", "s", nil, "Skill(s) to pull (filters which skills to pull)")
}

func runPull(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	targets := syncer.ResolveTargets(cfg, pullAgent, pullProject, false, false)
	if len(targets) == 0 {
		fmt.Println(dimStyle.Render("No targets to pull from."))
		fmt.Println(dimStyle.Render("Use --agent or --project to specify sources."))
		return nil
	}

	showLogo()
	fmt.Println()
	fmt.Println(titleStyle.Render("  Pulling skills to central store"))
	fmt.Println()

	return syncer.Pull(targets, syncer.SyncOptions{
		Force:    pullForce,
		DiffOnly: pullDiff,
		Skills:   pullSkills,
	})
}
