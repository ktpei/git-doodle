package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/kevinpei/git-doodle/internal/gitops"
)

var wipeForceFlag bool

var wipeCmd = &cobra.Command{
	Use:   "wipe",
	Short: "Delete all commits and force push (clean slate)",
	Long:  "Removes all commit history from the doodle repo and force pushes to origin. Use this to start fresh.",
	RunE:  runWipe,
}

func init() {
	wipeCmd.Flags().BoolVar(&wipeForceFlag, "force", false, "skip confirmation prompt")
	rootCmd.AddCommand(wipeCmd)
}

func runWipe(cmd *cobra.Command, args []string) error {
	repo, repoName, err := resolveRepo()
	if err != nil {
		return err
	}

	if err := gitops.VerifyRepo(repo.Path); err != nil {
		return err
	}

	if !wipeForceFlag {
		fmt.Printf("WARNING: This will delete ALL commits in %s and force push.\n", repoName)
		fmt.Print("Type 'yes' to confirm: ")
		reader := bufio.NewReader(os.Stdin)
		response, _ := reader.ReadString('\n')
		response = strings.TrimSpace(response)
		if response != "yes" {
			fmt.Println("Aborted.")
			return nil
		}
	}

	fmt.Println("Wiping...")
	if err := gitops.Wipe(repo.Path); err != nil {
		return fmt.Errorf("wipe failed: %w", err)
	}

	fmt.Println("Done! All commits removed and force pushed.")
	return nil
}
