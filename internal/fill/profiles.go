package fill

import (
	"math/rand"

	"github.com/kevinpei/git-doodle/internal/canvas"
	"github.com/kevinpei/git-doodle/internal/graph"
)

// Profile defines a fill pattern configuration.
type Profile struct {
	Name          string
	Density       float64 // 0.0-1.0: probability a cell is filled
	MinIntensity  int     // 1-4
	MaxIntensity  int     // 1-4
	WeekdayWeight float64 // multiplier for Mon-Fri density (1.0 = normal)
	WeekendWeight float64 // multiplier for Sat-Sun density (1.0 = normal)
}

// Built-in profiles.
var (
	Realistic = Profile{
		Name:          "realistic",
		Density:       0.55,
		MinIntensity:  1,
		MaxIntensity:  3,
		WeekdayWeight: 1.2,
		WeekendWeight: 0.3,
	}
	Hardcore = Profile{
		Name:          "hardcore",
		Density:       0.95,
		MinIntensity:  3,
		MaxIntensity:  4,
		WeekdayWeight: 1.0,
		WeekendWeight: 1.0,
	}
	Casual = Profile{
		Name:          "casual",
		Density:       0.18,
		MinIntensity:  1,
		MaxIntensity:  1,
		WeekdayWeight: 1.3,
		WeekendWeight: 0.2,
	}
	Weekend = Profile{
		Name:          "weekend",
		Density:       0.45,
		MinIntensity:  2,
		MaxIntensity:  3,
		WeekdayWeight: 0.15,
		WeekendWeight: 1.5,
	}
)

// ProfileByName returns a profile by name, or nil if not found.
func ProfileByName(name string) *Profile {
	switch name {
	case "realistic":
		p := Realistic
		return &p
	case "hardcore":
		p := Hardcore
		return &p
	case "casual":
		p := Casual
		return &p
	case "weekend":
		p := Weekend
		return &p
	default:
		return nil
	}
}

// ProfileNames returns all available profile names.
func ProfileNames() []string {
	return []string{"realistic", "hardcore", "casual", "weekend"}
}

// Generate fills a canvas using the given profile and year grid.
func Generate(profile Profile, grid graph.YearGrid, seed int64) *canvas.Canvas {
	rng := rand.New(rand.NewSource(seed))
	c := canvas.New(grid.NumWeeks)

	for col := 0; col < grid.NumWeeks; col++ {
		for row := 0; row < 7; row++ {
			// Determine effective density based on day of week.
			density := profile.Density
			if row == 0 || row == 6 { // Sunday or Saturday
				density *= profile.WeekendWeight
			} else {
				density *= profile.WeekdayWeight
			}

			// Clamp density to [0, 1].
			if density > 1.0 {
				density = 1.0
			}
			if density < 0.0 {
				density = 0.0
			}

			if rng.Float64() < density {
				intensity := profile.MinIntensity
				if profile.MaxIntensity > profile.MinIntensity {
					intensity += rng.Intn(profile.MaxIntensity - profile.MinIntensity + 1)
				}
				c.Set(row, col, intensity)
			}
		}
	}

	return c
}
