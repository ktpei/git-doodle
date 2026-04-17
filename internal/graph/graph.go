package graph

import (
	"fmt"
	"time"
)

// YearGrid holds the geometry for a specific year's contribution graph.
type YearGrid struct {
	Year     int
	Origin   time.Time // the Sunday that starts week-column 0
	NumWeeks int       // 52 or 53
}

// Cell represents a position on the contribution graph.
type Cell struct {
	Row int // 0=Sunday (top), 6=Saturday (bottom)
	Col int // 0=first week
}

// NewYearGrid computes the graph grid for the given year.
// The GitHub contribution graph starts on the Sunday on or before Jan 1 of the year.
func NewYearGrid(year int) YearGrid {
	jan1 := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)

	// Roll back to the preceding Sunday (or stay if Jan 1 is a Sunday).
	weekday := jan1.Weekday() // Sunday=0
	origin := jan1.AddDate(0, 0, -int(weekday))

	// End is the Saturday on or after Dec 31.
	dec31 := time.Date(year, time.December, 31, 0, 0, 0, 0, time.UTC)
	endWeekday := dec31.Weekday()
	end := dec31.AddDate(0, 0, int(time.Saturday-endWeekday))

	totalDays := int(end.Sub(origin).Hours()/24) + 1
	numWeeks := (totalDays + 6) / 7

	return YearGrid{
		Year:     year,
		Origin:   origin,
		NumWeeks: numWeeks,
	}
}

// CellToDate converts a grid cell to a calendar date.
func (g YearGrid) CellToDate(c Cell) time.Time {
	days := c.Col*7 + c.Row
	return g.Origin.AddDate(0, 0, days)
}

// DateToCell converts a calendar date to a grid cell.
// Returns the cell and a bool indicating whether the date falls within the grid.
func (g YearGrid) DateToCell(t time.Time) (Cell, bool) {
	// Normalize to midnight UTC for comparison.
	t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	delta := int(t.Sub(g.Origin).Hours() / 24)
	if delta < 0 || delta >= g.NumWeeks*7 {
		return Cell{}, false
	}
	return Cell{Row: delta % 7, Col: delta / 7}, true
}

// NewRollingGrid computes a rolling 52-week grid ending on the current week.
// This matches GitHub's default "past year" view on a profile.
func NewRollingGrid(referenceDate time.Time) YearGrid {
	// Find the Saturday of the current week (end of the graph).
	weekday := referenceDate.Weekday() // Sunday=0
	daysToSat := int(time.Saturday - weekday)
	if daysToSat < 0 {
		daysToSat += 7
	}
	end := referenceDate.AddDate(0, 0, daysToSat)

	// Origin is 52 weeks before the end's Sunday.
	// 52 weeks = 364 days. The origin Sunday is 52*7 - 1 = 363 days before end Saturday.
	origin := end.AddDate(0, 0, -52*7+1)

	return YearGrid{
		Year:     0, // 0 means "rolling" — not a specific year
		Origin:   origin,
		NumWeeks: 52,
	}
}

// MonthLabel returns the month name for the first day of the given week column.
func (g YearGrid) MonthLabel(col int) string {
	d := g.CellToDate(Cell{Row: 0, Col: col})
	return d.Format("Jan")
}

// Label returns a display label for this grid (e.g. "2025" or "Past year").
func (g YearGrid) Label() string {
	if g.Year == 0 {
		return "Past year"
	}
	return fmt.Sprintf("%d", g.Year)
}

// PreviousGrid returns the grid for the previous period.
// From rolling → previous calendar year. From a year → year-1.
func (g YearGrid) PreviousGrid() YearGrid {
	if g.Year == 0 {
		// Rolling → go to last full calendar year.
		return NewYearGrid(time.Now().Year() - 1)
	}
	return NewYearGrid(g.Year - 1)
}

// NextGrid returns the grid for the next period.
// From a year → year+1, but cap at rolling (current).
func (g YearGrid) NextGrid() YearGrid {
	if g.Year == 0 {
		return g // Already at most recent.
	}
	nextYear := g.Year + 1
	if nextYear >= time.Now().Year() {
		return NewRollingGrid(time.Now())
	}
	return NewYearGrid(nextYear)
}
