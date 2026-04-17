package cmd

import (
	"github.com/spf13/cobra"
)

var (
	repoFlag string
	yearFlag int
	webFlag  bool
	portFlag int
)

var rootCmd = &cobra.Command{
	Use:   "git-doodle",
	Short: "Draw on your GitHub contribution graph",
	Long:  "git-doodle creates backdated empty commits to draw text, patterns, and art on your GitHub contribution graph.",
	RunE:  runEditor, // Running with no subcommand opens the editor.
}

func init() {
	rootCmd.PersistentFlags().StringVar(&repoFlag, "repo", "", "repo alias from config (default: active repo)")
	rootCmd.PersistentFlags().IntVar(&yearFlag, "year", 0, "target year (default: rolling past year)")
	rootCmd.PersistentFlags().BoolVar(&webFlag, "web", false, "use browser-based editor instead of TUI")
	rootCmd.PersistentFlags().IntVar(&portFlag, "port", 3000, "web editor port (when using --web)")
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}
