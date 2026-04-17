package preview

import (
	"fmt"
	"strings"

	"github.com/kevinpei/git-doodle/internal/canvas"
	"github.com/kevinpei/git-doodle/internal/graph"
)

// GitHub contribution graph colors (hex).
var LevelColors = [5]string{
	"#161b22", // level 0: gray (empty)
	"#0e4429", // level 1: dark green
	"#006d32", // level 2: medium green
	"#26a641", // level 3: bright green
	"#39d353", // level 4: brightest green
}

// RGB values for ANSI rendering.
var levelRGB = [5][3]int{
	{22, 27, 34},   // level 0
	{14, 68, 41},   // level 1
	{0, 109, 50},   // level 2
	{38, 166, 65},  // level 3
	{57, 211, 83},  // level 4
}

// CursorRGB is the color used for the cursor highlight.
var CursorRGB = [3]int{255, 255, 255}

// DayLabels for the left column.
var DayLabels = [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}

// CellBG returns the ANSI escape sequence to set background color for a cell intensity.
func CellBG(intensity int) string {
	if intensity < 0 || intensity > 4 {
		intensity = 0
	}
	rgb := levelRGB[intensity]
	return fmt.Sprintf("\033[48;2;%d;%d;%dm", rgb[0], rgb[1], rgb[2])
}

// Reset returns the ANSI reset sequence.
func Reset() string {
	return "\033[0m"
}

// Render returns a string containing the ANSI-colored grid preview.
func Render(c *canvas.Canvas, grid *graph.YearGrid) string {
	var b strings.Builder

	// Month labels along top.
	b.WriteString("    ") // padding for day labels
	lastMonth := ""
	for col := 0; col < c.Cols; col++ {
		var month string
		if grid != nil {
			month = grid.MonthLabel(col)
		}
		if month != lastMonth {
			b.WriteString(month)
			lastMonth = month
			// Pad to fill the remaining space of the label.
			remaining := 2 - len(month)%2
			if remaining > 0 && remaining < 3 {
				b.WriteString(strings.Repeat(" ", remaining))
			}
		} else {
			b.WriteString("  ")
		}
	}
	b.WriteString("\n")

	// Grid rows.
	for row := 0; row < 7; row++ {
		b.WriteString(DayLabels[row])
		b.WriteString(" ")
		for col := 0; col < c.Cols; col++ {
			intensity := c.Get(row, col)
			b.WriteString(CellBG(intensity))
			b.WriteString("  ")
			b.WriteString(Reset())
		}
		b.WriteString("\n")
	}

	return b.String()
}

// Show prints the preview to stdout with summary info.
func Show(c *canvas.Canvas, grid *graph.YearGrid, repoName string) {
	active := c.ActiveCells()
	totalCommits := 0
	for _, cell := range active {
		totalCommits += cell.Intensity
	}

	fmt.Println()
	fmt.Println(Render(c, grid))
	fmt.Printf("  %d active cells | ~%d commits", len(active), totalCommits)
	if repoName != "" {
		fmt.Printf(" | repo: %s", repoName)
	}
	fmt.Println()
}
