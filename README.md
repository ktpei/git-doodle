# git-doodle

Draw on your GitHub contribution graph.

git-doodle gives you a visual editor (terminal or browser) to design patterns on a 7×52 grid that maps to your GitHub contribution graph. Once you're happy with your design, it creates backdated commits to make it show up on your profile.

## Install

```bash
go install github.com/kevinpei/git-doodle@latest
```

Or build from source:

```bash
git clone https://github.com/kevinpei/git-doodle.git
cd git-doodle
go build
```

## Quick Start

```bash
# Point git-doodle at a repo (create an empty one on GitHub first)
git-doodle init myrepo /path/to/repo

# Open the terminal editor
git-doodle

# Or use the browser editor
git-doodle --web
```

## Usage

```
git-doodle                        # Open the TUI editor
git-doodle --web                  # Open the browser editor
git-doodle --web --port 8080      # Browser editor on a custom port
git-doodle --year 2024            # Target a specific year
git-doodle --repo myrepo          # Use a specific configured repo
git-doodle wipe                   # Remove all doodle commits
git-doodle version                # Print version
```

## Editor Tools

- **Draw** — click or freehand draw on the grid with four intensity levels
- **Text** — render text onto the grid at different scales
- **Fill** — apply preset fill patterns across the canvas
- **Pattern** — stamp built-in patterns (skull, heart, star, smiley, etc.)

The editor shows your real GitHub contributions as a background layer so you can see how your doodle will look alongside existing activity.

## How It Works

Each cell in the 7×52 grid corresponds to a day on GitHub's contribution graph. Intensity levels (1–4) map to different commit counts. When you commit your design, git-doodle creates empty commits with backdated timestamps on the appropriate dates, then pushes to your remote. GitHub picks up the commits and renders them on your profile.

## Requirements

- Go 1.22+
- Git
- A dedicated repository on GitHub (recommended: create an empty repo just for doodling)
