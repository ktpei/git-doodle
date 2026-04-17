package cmd

import (
	"github.com/spf13/cobra"

	"github.com/kevinpei/git-doodle/internal/editor"
	"github.com/kevinpei/git-doodle/internal/server"
)

var editorCmd = &cobra.Command{
	Use:   "editor",
	Short: "Open the interactive grid editor",
	Long:  "Opens the TUI editor (or web editor with --web) with all drawing tools.",
	RunE:  runEditor,
}

func init() {
	rootCmd.AddCommand(editorCmd)
}

func runEditor(cmd *cobra.Command, args []string) error {
	grid := resolveGrid()

	repo, repoName, err := resolveRepo()
	if err != nil {
		return err
	}

	bg := loadBaseCanvas(repo.Path, grid)

	if webFlag {
		s := server.New(bg, grid, repo.Path, repoName, portFlag)
		return s.Start()
	}

	m := editor.New(bg, grid, repoName)
	return launchEditor(m, grid, repo.Path, repoName)
}
