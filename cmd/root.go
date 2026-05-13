package cmd

import (
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/rouguangruye/skill-sync/internal/config"
	"github.com/spf13/cobra"
)

var Version = "0.3.0"

var (
	titleStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Bold(true)
	dimStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	textStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("7"))
)

var logoLines = []string{
	"███████╗██╗ ██╗██╗██╗ ██╗ ███████╗",
	"██╔════╝██║ ██╔╝██║██║ ██║ ██╔════╝",
	"███████╗█████╔╝ ██║██║ ██║ ███████╗",
	"╚════██║██╔═██╗ ██║██║ ██║ ╚════██║",
	"███████║██║ ██╗██║███████╗███████╗███████║",
	"╚══════╝╚═╝ ╚═╝╚═╝╚══════╝╚══════╝╚══════╝",
}

var grays = []lipgloss.Color{"250", "248", "245", "243", "240", "238"}

func showLogo() {
	fmt.Println()
	for i, line := range logoLines {
		style := lipgloss.NewStyle().Foreground(grays[i])
		fmt.Println(style.Render(line))
	}
}

func showBanner() {
	showLogo()
	fmt.Println()
	fmt.Println(dimStyle.Render("The open agent skills management tool"))
	fmt.Println()
	fmt.Printf("  %s %s  %s\n", dimStyle.Render("$"), textStyle.Render("skill-sync add <source>"), dimStyle.Render("Add a skill from GitHub"))
	fmt.Printf("  %s %s      %s\n", dimStyle.Render("$"), textStyle.Render("skill-sync find"), dimStyle.Render("Search for skills"))
	fmt.Printf("  %s %s      %s\n", dimStyle.Render("$"), textStyle.Render("skill-sync list"), dimStyle.Render("List installed skills"))
	fmt.Printf("  %s %s      %s\n", dimStyle.Render("$"), textStyle.Render("skill-sync scan"), dimStyle.Render("Scan agents (dry-run)"))
	fmt.Printf("  %s %s      %s\n", dimStyle.Render("$"), textStyle.Render("skill-sync pull"), dimStyle.Render("Pull skills from agents"))
	fmt.Printf("  %s %s      %s\n", dimStyle.Render("$"), textStyle.Render("skill-sync push"), dimStyle.Render("Push skills to agents"))
	fmt.Println()
	fmt.Printf("  %s %s     %s\n", dimStyle.Render("$"), textStyle.Render("skill-sync check"), dimStyle.Render("Check for updates"))
	fmt.Printf("  %s %s    %s\n", dimStyle.Render("$"), textStyle.Render("skill-sync update"), dimStyle.Render("Update all skills"))
	fmt.Printf("  %s %s     %s\n", dimStyle.Render("$"), textStyle.Render("skill-sync config"), dimStyle.Render("Manage configuration"))
	fmt.Println()
	fmt.Printf("  Discover skills at %s\n", textStyle.Render("https://skills.sh/"))
	fmt.Println()
}

var rootCmd = &cobra.Command{
	Use:     "skill-sync",
	Short:   "The open agent skills management tool",
	Version: Version,
	Run: func(cmd *cobra.Command, args []string) {
		showBanner()
	},
}

func Execute() {
	if err := config.EnsureDirs(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	}
	registerCompletions()
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(Version)
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(scanCmd)
	rootCmd.AddCommand(pullCmd)
	rootCmd.AddCommand(pushCmd)
	rootCmd.AddCommand(findCmd)
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(checkCmd)
	rootCmd.AddCommand(updateCmd)
	rootCmd.AddCommand(initSkillCmd)
	rootCmd.AddCommand(removeCmd)
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(serveCmd)
	rootCmd.AddCommand(versionCmd)
}
