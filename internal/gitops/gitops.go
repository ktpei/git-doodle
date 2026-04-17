package gitops

import (
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"

	"github.com/kevinpei/git-doodle/internal/canvas"
	"github.com/kevinpei/git-doodle/internal/graph"
)

// CommitPlan is a single date + number of commits to create.
type CommitPlan struct {
	Date  time.Time
	Count int
}

// BuildCommitPlan converts active cells to a sorted list of commit plans.
// Intensity maps to commit count: {1:1, 2:3, 3:6, 4:10}.
func BuildCommitPlan(c *canvas.Canvas, grid graph.YearGrid) []CommitPlan {
	intensityToCommits := map[int]int{1: 1, 2: 3, 3: 6, 4: 10}

	var plans []CommitPlan
	for _, cell := range c.ActiveCells() {
		date := grid.CellToDate(graph.Cell{Row: cell.Row, Col: cell.Col})
		count := intensityToCommits[cell.Intensity]
		if count == 0 {
			count = 1
		}
		plans = append(plans, CommitPlan{Date: date, Count: count})
	}

	sort.Slice(plans, func(i, j int) bool {
		return plans[i].Date.Before(plans[j].Date)
	})

	return plans
}

// TotalCommits returns the total number of commits in a plan.
func TotalCommits(plans []CommitPlan) int {
	total := 0
	for _, p := range plans {
		total += p.Count
	}
	return total
}

// Execute creates backdated empty commits for the given plan.
// It prints progress to stderr.
func Execute(repoPath string, plans []CommitPlan) error {
	total := TotalCommits(plans)
	current := 0

	for _, plan := range plans {
		timestamp := plan.Date.Format("2006-01-02") + "T12:00:00"
		for i := 0; i < plan.Count; i++ {
			current++
			fmt.Fprintf(os.Stderr, "\r[%d/%d] Committing %s...", current, total, plan.Date.Format("2006-01-02"))

			cmd := exec.Command("git", "commit", "--allow-empty", "-m", "git-doodle")
			cmd.Dir = repoPath
			cmd.Env = append(os.Environ(),
				"GIT_AUTHOR_DATE="+timestamp,
				"GIT_COMMITTER_DATE="+timestamp,
			)
			cmd.Stdout = nil
			cmd.Stderr = nil

			if err := cmd.Run(); err != nil {
				return fmt.Errorf("commit failed for %s: %w", plan.Date.Format("2006-01-02"), err)
			}
		}
	}

	fmt.Fprintln(os.Stderr)
	return nil
}

// Push pushes the current branch to origin.
func Push(repoPath string) error {
	branch, err := CurrentBranch(repoPath)
	if err != nil {
		return err
	}
	cmd := exec.Command("git", "push", "origin", branch)
	cmd.Dir = repoPath
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// ForcePush force-pushes the current branch to origin.
func ForcePush(repoPath string) error {
	branch, err := CurrentBranch(repoPath)
	if err != nil {
		return err
	}
	cmd := exec.Command("git", "push", "--force", "origin", branch)
	cmd.Dir = repoPath
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Wipe deletes all commits and force-pushes (clean slate).
func Wipe(repoPath string) error {
	branch, err := CurrentBranch(repoPath)
	if err != nil {
		return err
	}

	steps := []struct {
		name string
		args []string
	}{
		{"create orphan branch", []string{"checkout", "--orphan", "temp-wipe-branch"}},
		{"create initial commit", []string{"commit", "--allow-empty", "-m", "init"}},
		{"delete old branch", []string{"branch", "-D", branch}},
		{"rename branch", []string{"branch", "-m", branch}},
		{"force push", []string{"push", "--force", "origin", branch}},
	}

	for _, step := range steps {
		cmd := exec.Command("git", step.args...)
		cmd.Dir = repoPath
		cmd.Stdout = nil
		cmd.Stderr = nil
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s: %w", step.name, err)
		}
	}

	return nil
}

// CurrentBranch returns the name of the current git branch.
// Uses `git branch --show-current` which works even on orphan branches with no commits.
func CurrentBranch(repoPath string) (string, error) {
	cmd := exec.Command("git", "branch", "--show-current")
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("getting current branch: %w", err)
	}
	branch := strings.TrimSpace(string(out))
	if branch == "" {
		return "main", nil // default fallback
	}
	return branch, nil
}

// VerifyRepo checks that the path is inside a git repository.
func VerifyRepo(repoPath string) error {
	cmd := exec.Command("git", "rev-parse", "--is-inside-work-tree")
	cmd.Dir = repoPath
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s is not a git repository", repoPath)
	}
	return nil
}

// LoadExistingCommits scans the git log and reconstructs a canvas from existing commits.
func LoadExistingCommits(repoPath string, grid graph.YearGrid) *canvas.Canvas {
	c := canvas.New(grid.NumWeeks)

	cmd := exec.Command("git", "log", "--format=%ad", "--date=short")
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		return c // Return empty canvas if git log fails.
	}

	// Count commits per date.
	dateCounts := make(map[string]int)
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		dateCounts[line]++
	}

	// Map counts to grid cells.
	for dateStr, count := range dateCounts {
		t, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			continue
		}
		cell, ok := grid.DateToCell(t)
		if !ok {
			continue
		}
		intensity := countToIntensity(count)
		c.Set(cell.Row, cell.Col, intensity)
	}

	return c
}

// countToIntensity maps a commit count to a 0-4 intensity.
func countToIntensity(count int) int {
	switch {
	case count == 0:
		return 0
	case count <= 2:
		return 1
	case count <= 5:
		return 2
	case count <= 9:
		return 3
	default:
		return 4
	}
}
