package cmd

import (
	"os"
	"sort"
	"strings"

	"github.com/rouguangruye/skill-sync/internal/agent"
	"github.com/rouguangruye/skill-sync/internal/config"
	"github.com/spf13/cobra"
)

var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish|powershell]",
	Short: "Generate shell completion script",
	Long: `Generate shell completion script for skill-sync.

To load completions:

Bash:
  $ source <(skill-sync completion bash)

  To load completions for each session, execute once:
  Linux:
    $ skill-sync completion bash > /etc/bash_completion.d/skill-sync
  macOS:
    $ skill-sync completion bash > $(brew --prefix)/etc/bash_completion.d/skill-sync

Zsh:
  If shell completion is not already enabled in your environment,
  you will need to enable it. You can execute the following once:
  $ echo "autoload -U compinit; compinit" >> ~/.zshrc

  To load completions for each session, execute once:
  $ skill-sync completion zsh > "${fpath[1]}/_skill-sync"

  You will need to start a new shell for this setup to take effect.

Fish:
  $ skill-sync completion fish | source

  To load completions for each session, execute once:
  $ skill-sync completion fish > ~/.config/fish/completions/skill-sync.fish

PowerShell:
  PS> skill-sync completion powershell | Out-String | Invoke-Expression

  To load completions for every new session, run:
  PS> skill-sync completion powershell > skill-sync.ps1
  and source this file from your PowerShell profile.
`,
	DisableFlagsInUseLine: true,
	ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
	Args:                  cobra.ExactValidArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		switch args[0] {
		case "bash":
			cmd.Root().GenBashCompletion(os.Stdout)
		case "zsh":
			cmd.Root().GenZshCompletion(os.Stdout)
		case "fish":
			cmd.Root().GenFishCompletion(os.Stdout, true)
		case "powershell":
			cmd.Root().GenPowerShellCompletionWithDesc(os.Stdout)
		}
	},
}

func noFileComp(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	return nil, cobra.ShellCompDirectiveNoFileComp
}

func agentNamesCompletion(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	cfg, err := config.Load()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}
	var names []string
	for name := range cfg.Agents {
		if strings.HasPrefix(name, toComplete) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names, cobra.ShellCompDirectiveNoFileComp
}

func skillNamesCompletion(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	centralDir := config.SkillsHome()
	skillNames, err := agent.ScanSkillsInDir(centralDir)
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}
	var matched []string
	for _, name := range skillNames {
		if strings.HasPrefix(name, toComplete) {
			matched = append(matched, name)
		}
	}
	sort.Strings(matched)
	return matched, cobra.ShellCompDirectiveNoFileComp
}

func projectPathsCompletion(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	cfg, err := config.Load()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}
	var paths []string
	for _, proj := range cfg.Projects {
		if strings.HasPrefix(proj.Path, toComplete) {
			paths = append(paths, proj.Path)
		}
	}
	sort.Strings(paths)
	return paths, cobra.ShellCompDirectiveNoFileComp
}

func init() {
	rootCmd.AddCommand(completionCmd)
}

func registerCompletions() {
	pushCmd.ValidArgsFunction = agentNamesCompletion
	_ = pushCmd.RegisterFlagCompletionFunc("agent", agentNamesCompletion)
	_ = pushCmd.RegisterFlagCompletionFunc("project", projectPathsCompletion)
	_ = pushCmd.RegisterFlagCompletionFunc("skill", skillNamesCompletion)

	pullCmd.ValidArgsFunction = noFileComp
	_ = pullCmd.RegisterFlagCompletionFunc("agent", agentNamesCompletion)
	_ = pullCmd.RegisterFlagCompletionFunc("project", projectPathsCompletion)
	_ = pullCmd.RegisterFlagCompletionFunc("skill", skillNamesCompletion)

	scanCmd.ValidArgsFunction = noFileComp
	_ = scanCmd.RegisterFlagCompletionFunc("agent", agentNamesCompletion)
	_ = scanCmd.RegisterFlagCompletionFunc("project", projectPathsCompletion)

	listCmd.ValidArgsFunction = noFileComp
	_ = listCmd.RegisterFlagCompletionFunc("agent", agentNamesCompletion)

	addCmd.ValidArgsFunction = func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return nil, cobra.ShellCompDirectiveDefault
	}
	_ = addCmd.RegisterFlagCompletionFunc("agent", agentNamesCompletion)
	_ = addCmd.RegisterFlagCompletionFunc("skill", skillNamesCompletion)

	removeCmd.ValidArgsFunction = skillNamesCompletion

	findCmd.ValidArgsFunction = noFileComp

	checkCmd.ValidArgsFunction = noFileComp
	updateCmd.ValidArgsFunction = noFileComp
	initSkillCmd.ValidArgsFunction = noFileComp
	versionCmd.ValidArgsFunction = noFileComp

	configRemoveAgentCmd.ValidArgsFunction = agentNamesCompletion
	configShowAgentCmd.ValidArgsFunction = agentNamesCompletion
	configUnsubscribeCmd.ValidArgsFunction = agentNamesCompletion
	configRemoveProjectCmd.ValidArgsFunction = projectPathsCompletion

	configSubscribeCmd.ValidArgsFunction = func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) == 0 {
			return agentNamesCompletion(cmd, args, toComplete)
		}
		return skillNamesCompletion(cmd, args, toComplete)
	}
	_ = configSubscribeCmd.RegisterFlagCompletionFunc("skill", skillNamesCompletion)
}
