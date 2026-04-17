package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/kevinpei/git-doodle/internal/config"
)

var initCmd = &cobra.Command{
	Use:   "init [name]",
	Short: "Create a new private doodle repo on GitHub",
	Long:  "Creates a private GitHub repo using the gh CLI, clones it locally, and registers it in your config.",
	Args:  cobra.ExactArgs(1),
	RunE:  runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	name := args[0]

	// Check gh is available.
	if _, err := exec.LookPath("gh"); err != nil {
		return fmt.Errorf("gh CLI not found — install it from https://cli.github.com")
	}

	// Check gh auth status.
	authCmd := exec.Command("gh", "auth", "status")
	authCmd.Stderr = os.Stderr
	if err := authCmd.Run(); err != nil {
		return fmt.Errorf("gh is not authenticated — run 'gh auth login' first")
	}

	// Create the repo.
	fmt.Printf("Creating private repo %s...\n", name)
	createCmd := exec.Command("gh", "repo", "create", name, "--private", "--clone")
	createCmd.Stdout = os.Stdout
	createCmd.Stderr = os.Stderr
	if err := createCmd.Run(); err != nil {
		return fmt.Errorf("creating repo: %w", err)
	}

	// Get the full path.
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	repoPath := filepath.Join(cwd, name)

	// Create an initial empty commit so the repo isn't bare.
	initCommit := exec.Command("git", "commit", "--allow-empty", "-m", "init")
	initCommit.Dir = repoPath
	if err := initCommit.Run(); err != nil {
		return fmt.Errorf("creating initial commit: %w", err)
	}

	// Push.
	pushCmd := exec.Command("git", "push", "origin", "main")
	pushCmd.Dir = repoPath
	pushCmd.Stdout = os.Stdout
	pushCmd.Stderr = os.Stderr
	if err := pushCmd.Run(); err != nil {
		// Try "master" if "main" fails.
		pushCmd2 := exec.Command("git", "push", "origin", "master")
		pushCmd2.Dir = repoPath
		pushCmd2.Stdout = os.Stdout
		pushCmd2.Stderr = os.Stderr
		if err := pushCmd2.Run(); err != nil {
			return fmt.Errorf("pushing initial commit: %w", err)
		}
	}

	// Get the remote URL.
	remoteCmd := exec.Command("git", "remote", "get-url", "origin")
	remoteCmd.Dir = repoPath
	remoteOut, err := remoteCmd.Output()
	if err != nil {
		return fmt.Errorf("getting remote URL: %w", err)
	}
	remote := string(remoteOut)
	if len(remote) > 0 && remote[len(remote)-1] == '\n' {
		remote = remote[:len(remote)-1]
	}

	// Register in config.
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}
	cfg.AddRepo(name, repoPath, remote)
	if err := cfg.Save(); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	fmt.Printf("\nDone! Repo %q created and registered as active.\n", name)
	fmt.Printf("  Path:   %s\n", repoPath)
	fmt.Printf("  Remote: %s\n", remote)
	fmt.Println("\nRun 'git-doodle editor' to start drawing!")

	return nil
}
