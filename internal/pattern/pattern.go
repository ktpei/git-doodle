package pattern

import (
	"embed"
	"fmt"
	"strings"

	"github.com/kevinpei/git-doodle/internal/canvas"
)

//go:embed patterns/*.txt
var bundledFS embed.FS

// Load loads a pattern by name (from bundled patterns) or from a file path.
func Load(nameOrPath string) (*canvas.Canvas, error) {
	// Try bundled first.
	data, err := bundledFS.ReadFile("patterns/" + nameOrPath + ".txt")
	if err == nil {
		return Parse(string(data))
	}

	// Not in the pattern package's embedded FS — caller should handle file reads.
	return nil, fmt.Errorf("pattern %q not found (bundled patterns: %s)", nameOrPath, strings.Join(BundledNames(), ", "))
}

// Parse parses pattern text content into a Canvas.
// Format: lines of characters where . = empty, X/x = intensity 1, 1-4 = intensity level.
// Lines starting with # are comments. Blank lines are ignored.
// Maximum 7 rows, variable width.
func Parse(content string) (*canvas.Canvas, error) {
	var rows []string
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimRight(line, "\r\n\t ")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		rows = append(rows, line)
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("pattern is empty")
	}
	if len(rows) > 7 {
		return nil, fmt.Errorf("pattern has %d rows, maximum is 7", len(rows))
	}

	// Find max width.
	maxWidth := 0
	for _, row := range rows {
		if len(row) > maxWidth {
			maxWidth = len(row)
		}
	}

	c := canvas.New(maxWidth)
	for r, row := range rows {
		for col, ch := range row {
			switch {
			case ch == '.' || ch == ' ':
				// empty
			case ch == 'X' || ch == 'x':
				c.Set(r, col, 1)
			case ch >= '1' && ch <= '4':
				c.Set(r, col, int(ch-'0'))
			default:
				return nil, fmt.Errorf("invalid character %q at row %d, col %d", string(ch), r+1, col+1)
			}
		}
	}

	return c, nil
}

// BundledNames returns the names of all bundled patterns (without .txt extension).
func BundledNames() []string {
	entries, err := bundledFS.ReadDir("patterns")
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		name := e.Name()
		if strings.HasSuffix(name, ".txt") {
			names = append(names, strings.TrimSuffix(name, ".txt"))
		}
	}
	return names
}
