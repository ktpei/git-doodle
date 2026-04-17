package github

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/kevinpei/git-doodle/internal/canvas"
	"github.com/kevinpei/git-doodle/internal/graph"
)

// graphQLResponse represents the GitHub GraphQL API response for contributions.
type graphQLResponse struct {
	Data struct {
		User struct {
			ContributionsCollection struct {
				ContributionCalendar struct {
					Weeks []struct {
						ContributionDays []struct {
							ContributionCount int    `json:"contributionCount"`
							Date              string `json:"date"`
							Weekday           int    `json:"weekday"`
						} `json:"contributionDays"`
					} `json:"weeks"`
				} `json:"contributionCalendar"`
			} `json:"contributionsCollection"`
		} `json:"user"`
	} `json:"data"`
}

// FetchContributions fetches the contribution data for a GitHub user.
// If year is 0, fetches the past 365 days (rolling). Otherwise fetches the specific year.
func FetchContributions(username string, year int) (*canvas.Canvas, error) {
	if _, err := exec.LookPath("gh"); err != nil {
		return nil, fmt.Errorf("gh CLI not found")
	}

	var from, to string
	if year == 0 {
		now := time.Now().UTC()
		from = now.AddDate(-1, 0, 0).Format("2006-01-02") + "T00:00:00Z"
		to = now.Format("2006-01-02") + "T23:59:59Z"
	} else {
		from = fmt.Sprintf("%d-01-01T00:00:00Z", year)
		to = fmt.Sprintf("%d-12-31T23:59:59Z", year)
	}

	query := fmt.Sprintf(`query {
  user(login: "%s") {
    contributionsCollection(from: "%s", to: "%s") {
      contributionCalendar {
        weeks {
          contributionDays {
            contributionCount
            date
            weekday
          }
        }
      }
    }
  }
}`, username, from, to)

	cmd := exec.Command("gh", "api", "graphql", "-f", "query="+query)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("GitHub API query failed: %w", err)
	}

	var resp graphQLResponse
	if err := json.Unmarshal(out, &resp); err != nil {
		return nil, fmt.Errorf("parsing GitHub response: %w", err)
	}

	// Map contributions to a canvas.
	var grid graph.YearGrid
	if year == 0 {
		grid = graph.NewRollingGrid(time.Now())
	} else {
		grid = graph.NewYearGrid(year)
	}
	c := canvas.New(grid.NumWeeks)

	weeks := resp.Data.User.ContributionsCollection.ContributionCalendar.Weeks
	for _, week := range weeks {
		for _, day := range week.ContributionDays {
			// Parse date.
			parts := strings.Split(day.Date, "-")
			if len(parts) != 3 {
				continue
			}

			// Map contribution count to intensity (0-4).
			intensity := countToIntensity(day.ContributionCount)

			// Find grid position for this date.
			t, err := time.Parse("2006-01-02", day.Date)
			if err != nil {
				continue
			}
			cell, ok := grid.DateToCell(t)
			if ok {
				c.Set(cell.Row, cell.Col, intensity)
			}
		}
	}

	return c, nil
}

// GetUsername returns the authenticated GitHub username from gh CLI.
func GetUsername() (string, error) {
	cmd := exec.Command("gh", "api", "user", "--jq", ".login")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("getting GitHub username: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// countToIntensity maps a contribution count to a 0-4 intensity.
func countToIntensity(count int) int {
	switch {
	case count == 0:
		return 0
	case count <= 3:
		return 1
	case count <= 6:
		return 2
	case count <= 10:
		return 3
	default:
		return 4
	}
}
