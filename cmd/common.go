package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/kevinpei/git-doodle/internal/canvas"
	"github.com/kevinpei/git-doodle/internal/config"
	"github.com/kevinpei/git-doodle/internal/editor"
	"github.com/kevinpei/git-doodle/internal/github"
	"github.com/kevinpei/git-doodle/internal/gitops"
	"github.com/kevinpei/git-doodle/internal/graph"
)

func resolveGrid() graph.YearGrid {
	if yearFlag != 0 {
		return graph.NewYearGrid(yearFlag)
	}
	return graph.NewRollingGrid(time.Now())
}

func resolveRepo() (*config.Repo, string, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, "", fmt.Errorf("loading config: %w", err)
	}
	return cfg.ResolveRepo(repoFlag)
}

func loadBaseCanvas(repoPath string, grid graph.YearGrid) *canvas.Canvas {
	username, err := github.GetUsername()
	if err == nil && username != "" {
		c, err := github.FetchContributions(username, grid.Year)
		if err == nil {
			return c
		}
	}
	return gitops.LoadExistingCommits(repoPath, grid)
}

func makeLoadFunc(repoPath string) editor.LoadCanvasFunc {
	return func(grid graph.YearGrid) *canvas.Canvas {
		return loadBaseCanvas(repoPath, grid)
	}
}

func launchEditor(m editor.Model, grid graph.YearGrid, repoPath, repoName string) error {
	m.SetLoadFunc(makeLoadFunc(repoPath))

	p := tea.NewProgram(m)
	finalModel, err := p.Run()
	if err != nil {
		return fmt.Errorf("editor error: %w", err)
	}

	em := finalModel.(editor.Model)
	if !em.Saved() {
		fmt.Println("Cancelled.")
		return nil
	}

	// Commit only the doodle layer, using the grid the editor ended on.
	return commitAndPush(em.Doodle(), em.Grid(), repoPath, repoName)
}

func commitAndPush(c *canvas.Canvas, grid graph.YearGrid, repoPath, repoName string) error {
	plans := gitops.BuildCommitPlan(c, grid)
	total := gitops.TotalCommits(plans)

	if total == 0 {
		fmt.Println("No cells to commit.")
		return nil
	}

	fmt.Printf("\nCreate %d commits and push to %s? [y/N] ", total, repoName)
	reader := bufio.NewReader(os.Stdin)
	response, _ := reader.ReadString('\n')
	response = strings.TrimSpace(strings.ToLower(response))

	if response != "y" && response != "yes" {
		fmt.Println("Cancelled.")
		return nil
	}

	if err := gitops.Execute(repoPath, plans); err != nil {
		return fmt.Errorf("committing: %w", err)
	}

	fmt.Println("Pushing to origin...")
	if err := gitops.Push(repoPath); err != nil {
		return fmt.Errorf("pushing: %w", err)
	}

	fmt.Printf("Done! %d commits pushed to %s.\n", total, repoName)
	return nil
}
