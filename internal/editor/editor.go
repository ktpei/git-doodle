package editor

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/kevinpei/git-doodle/internal/canvas"
	"github.com/kevinpei/git-doodle/internal/fill"
	"github.com/kevinpei/git-doodle/internal/font"
	"github.com/kevinpei/git-doodle/internal/graph"
	"github.com/kevinpei/git-doodle/internal/pattern"
	"github.com/kevinpei/git-doodle/internal/preview"
)

// Tool represents the active editing tool.
type Tool int

const (
	ToolDraw Tool = iota
	ToolText
	ToolFill
	ToolPattern
)

// LoadCanvasFunc loads a background canvas for a given grid.
type LoadCanvasFunc func(grid graph.YearGrid) *canvas.Canvas

// Model is the bubbletea model for the editor.
type Model struct {
	background *canvas.Canvas // read-only: real GitHub contributions
	doodle     *canvas.Canvas // editable: what gets committed

	overlay  *canvas.Canvas // floating text/pattern overlay (nil if none)
	overlayR int
	overlayC int

	cursorRow int
	cursorCol int
	intensity int
	tool      Tool
	saved     bool
	quitting  bool
	width     int
	height    int
	repoName  string
	grid      graph.YearGrid
	painting  bool

	// Text tool state.
	textBuf   string // current text being typed
	textTyping bool  // true when typing text
	textScale int

	// Fill tool state.
	fillIdx int // index into fill profile list

	// Pattern tool state.
	patternIdx int // index into bundled pattern list

	loadCanvas LoadCanvasFunc
}

// New creates a new editor with a background canvas and empty doodle layer.
func New(background *canvas.Canvas, grid graph.YearGrid, repoName string) Model {
	return Model{
		background: background,
		doodle:     canvas.New(grid.NumWeeks),
		intensity:  4,
		tool:       ToolDraw,
		repoName:   repoName,
		grid:       grid,
		textScale:  2,
	}
}

// Doodle returns the doodle layer canvas (for committing).
func (m Model) Doodle() *canvas.Canvas {
	return m.doodle
}

// Saved returns whether the user chose to save.
func (m Model) Saved() bool {
	return m.saved
}

// SetLoadFunc sets the callback for reloading background when cycling years.
func (m *Model) SetLoadFunc(fn LoadCanvasFunc) {
	m.loadCanvas = fn
}

// Grid returns the current grid.
func (m Model) Grid() graph.YearGrid {
	return m.grid
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	case tea.MouseClickMsg:
		return m.handleMouseClick(msg)
	case tea.MouseMotionMsg:
		return m.handleMouseMotion(msg)
	case tea.MouseReleaseMsg:
		m.painting = false
		return m, nil
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// If typing text, handle text input.
	if m.textTyping {
		return m.handleTextInput(key)
	}

	// Global keys.
	switch key {
	case "ctrl+s":
		if m.overlay != nil {
			m.doodle.Stamp(m.overlay, m.overlayR, m.overlayC)
			m.overlay = nil
		}
		m.saved = true
		m.quitting = true
		return m, tea.Quit

	case "esc":
		if m.overlay != nil {
			m.overlay = nil
			return m, nil
		}
		m.saved = false
		m.quitting = true
		return m, tea.Quit

	case "ctrl+c":
		m.saved = false
		m.quitting = true
		return m, tea.Quit

	case "q":
		if m.overlay != nil {
			m.overlay = nil
			return m, nil
		}
		m.saved = false
		m.quitting = true
		return m, tea.Quit
	}

	// Tool switching (only when no overlay is active).
	if m.overlay == nil {
		switch key {
		case "D":
			m.tool = ToolDraw
			return m, nil
		case "T":
			m.tool = ToolText
			m.textTyping = true
			m.textBuf = ""
			return m, nil
		case "F":
			m.tool = ToolFill
			m.applyFill()
			m.tool = ToolDraw
			return m, nil
		case "P":
			m.tool = ToolPattern
			m.loadPattern()
			return m, nil
		}
	}

	// If overlay is active, handle overlay movement.
	if m.overlay != nil {
		switch key {
		case "up", "k":
			if m.overlayR > 0 {
				m.overlayR--
			}
		case "down", "j":
			if m.overlayR < 6 {
				m.overlayR++
			}
		case "left", "h":
			if m.overlayC > 0 {
				m.overlayC--
			}
		case "right", "l":
			maxC := m.doodle.Cols - m.overlay.Cols
			if maxC < 0 {
				maxC = 0
			}
			if m.overlayC < maxC {
				m.overlayC++
			}
		case "enter", "space":
			m.doodle.Stamp(m.overlay, m.overlayR, m.overlayC)
			m.overlay = nil
			m.textBuf = ""
		case "+", "=":
			m.textScale++
			if m.textScale > 3 {
				m.textScale = 3
			}
			m.rebuildTextOverlay()
		case "-":
			m.textScale--
			if m.textScale < 1 {
				m.textScale = 1
			}
			m.rebuildTextOverlay()
		}
		return m, nil
	}

	// Draw mode keys.
	switch key {
	case "up", "k":
		if m.cursorRow > 0 {
			m.cursorRow--
		}
	case "down", "j":
		if m.cursorRow < 6 {
			m.cursorRow++
		}
	case "left", "h":
		if m.cursorCol > 0 {
			m.cursorCol--
		}
	case "right", "l":
		if m.cursorCol < m.doodle.Cols-1 {
			m.cursorCol++
		}
	case "space", "enter":
		cur := m.doodle.Get(m.cursorRow, m.cursorCol)
		if cur == 0 {
			m.doodle.Set(m.cursorRow, m.cursorCol, m.intensity)
		} else {
			m.doodle.Set(m.cursorRow, m.cursorCol, 0)
		}
	case "x":
		m.doodle.Set(m.cursorRow, m.cursorCol, m.intensity)
	case "c":
		m.doodle.Clear() // Only clears doodle layer.
	case "1", "2", "3", "4":
		m.intensity = int(key[0] - '0')
	case "tab":
		m.intensity = (m.intensity % 4) + 1
	case "[":
		m.switchGrid(m.grid.PreviousGrid())
	case "]":
		m.switchGrid(m.grid.NextGrid())
	}

	return m, nil
}

func (m Model) handleTextInput(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "enter":
		m.textTyping = false
		if m.textBuf != "" {
			m.overlay = m.renderTextAtScale()
			m.overlayR = 0
			m.overlayC = 0
		}
		m.tool = ToolDraw
		return m, nil
	case "esc":
		m.textTyping = false
		m.textBuf = ""
		m.tool = ToolDraw
		return m, nil
	case "backspace":
		if len(m.textBuf) > 0 {
			m.textBuf = m.textBuf[:len(m.textBuf)-1]
		}
		return m, nil
	default:
		if len(key) == 1 && key[0] >= 32 && key[0] <= 126 {
			m.textBuf += key
		}
		return m, nil
	}
}

func (m *Model) renderTextAtScale() *canvas.Canvas {
	switch m.textScale {
	case 1:
		return font.RenderTextSmall(m.textBuf, 1, m.intensity)
	case 3:
		return font.RenderText(m.textBuf, 2, m.intensity)
	default: // scale 2
		return font.RenderText(m.textBuf, 1, m.intensity)
	}
}

func (m *Model) rebuildTextOverlay() {
	if m.textBuf == "" || m.overlay == nil {
		return
	}
	m.overlay = m.renderTextAtScale()
	if m.overlayC+m.overlay.Cols > m.doodle.Cols {
		m.overlayC = m.doodle.Cols - m.overlay.Cols
		if m.overlayC < 0 {
			m.overlayC = 0
		}
	}
}

func (m *Model) applyFill() {
	profiles := fill.ProfileNames()
	if len(profiles) == 0 {
		return
	}
	name := profiles[m.fillIdx%len(profiles)]
	m.fillIdx++
	profile := fill.ProfileByName(name)
	if profile == nil {
		return
	}
	import_time_seed := int64(m.grid.Year)*1000 + int64(m.fillIdx)
	filled := fill.Generate(*profile, m.grid, import_time_seed)
	// Only fill cells that don't already have a doodle.
	for r := 0; r < 7; r++ {
		for c := 0; c < filled.Cols && c < m.doodle.Cols; c++ {
			if m.doodle.Get(r, c) == 0 && filled.Get(r, c) > 0 {
				m.doodle.Set(r, c, filled.Get(r, c))
			}
		}
	}
}

func (m *Model) loadPattern() {
	names := pattern.BundledNames()
	if len(names) == 0 {
		return
	}
	name := names[m.patternIdx%len(names)]
	m.patternIdx++
	p, err := pattern.Load(name)
	if err != nil {
		return
	}
	m.overlay = p
	m.overlayR = 0
	m.overlayC = 0
}

func (m *Model) switchGrid(newGrid graph.YearGrid) {
	m.grid = newGrid
	m.doodle = canvas.New(newGrid.NumWeeks)
	if m.loadCanvas != nil {
		m.background = m.loadCanvas(newGrid)
	} else {
		m.background = canvas.New(newGrid.NumWeeks)
	}
	if m.cursorCol >= m.doodle.Cols {
		m.cursorCol = m.doodle.Cols - 1
	}
	m.overlay = nil
}

func (m Model) handleMouseClick(msg tea.MouseClickMsg) (tea.Model, tea.Cmd) {
	if msg.Button != tea.MouseLeft {
		return m, nil
	}

	row, col, ok := m.screenToGrid(msg.X, msg.Y)
	if !ok {
		return m, nil
	}

	if m.overlay != nil {
		m.overlayC = col
		m.overlayR = row
		m.doodle.Stamp(m.overlay, m.overlayR, m.overlayC)
		m.overlay = nil
		return m, nil
	}

	m.cursorRow = row
	m.cursorCol = col
	m.painting = true

	cur := m.doodle.Get(row, col)
	if cur == 0 {
		m.doodle.Set(row, col, m.intensity)
	} else {
		m.doodle.Set(row, col, 0)
	}

	return m, nil
}

func (m Model) handleMouseMotion(msg tea.MouseMotionMsg) (tea.Model, tea.Cmd) {
	if !m.painting {
		return m, nil
	}

	row, col, ok := m.screenToGrid(msg.X, msg.Y)
	if !ok {
		return m, nil
	}

	m.cursorRow = row
	m.cursorCol = col
	m.doodle.Set(row, col, m.intensity)

	return m, nil
}

func (m Model) screenToGrid(x, y int) (int, int, bool) {
	gridStartY := 3
	gridStartX := 4

	row := y - gridStartY
	col := (x - gridStartX) / 2

	if row < 0 || row >= 7 || col < 0 || col >= m.doodle.Cols {
		return 0, 0, false
	}

	return row, col, true
}

func (m Model) View() tea.View {
	var b strings.Builder

	// Title.
	b.WriteString(fmt.Sprintf(" git-doodle | %s", m.grid.Label()))
	if m.repoName != "" {
		b.WriteString(fmt.Sprintf(" | repo: %s", m.repoName))
	}
	b.WriteString("  [/]: years\n")

	// Month labels.
	b.WriteString("    ")
	lastMonth := ""
	for col := 0; col < m.doodle.Cols; col++ {
		month := m.grid.MonthLabel(col)
		if month != lastMonth {
			b.WriteString(month)
			lastMonth = month
		} else {
			b.WriteString("  ")
		}
	}
	b.WriteString("\n")

	// Grid rows.
	dayLabels := [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	for row := 0; row < 7; row++ {
		b.WriteString(dayLabels[row])
		b.WriteString(" ")
		for col := 0; col < m.doodle.Cols; col++ {
			bgVal := m.background.Get(row, col)
			doodleVal := m.doodle.Get(row, col)

			// Check overlay.
			overlayVal := 0
			if m.overlay != nil {
				oRow := row - m.overlayR
				oCol := col - m.overlayC
				if oRow >= 0 && oRow < m.overlay.Rows && oCol >= 0 && oCol < m.overlay.Cols {
					overlayVal = m.overlay.Get(oRow, oCol)
				}
			}

			// Merged display: max of all layers.
			displayVal := bgVal
			if doodleVal > displayVal {
				displayVal = doodleVal
			}
			if overlayVal > displayVal {
				displayVal = overlayVal
			}

			isCursor := (m.overlay == nil && row == m.cursorRow && col == m.cursorCol)
			isDoodle := doodleVal > 0
			isOverlay := overlayVal > 0

			bg := preview.CellBG(displayVal)
			if isCursor {
				b.WriteString(bg)
				b.WriteString("\033[37;4m[]")
				b.WriteString(preview.Reset())
			} else if isOverlay {
				b.WriteString(bg)
				b.WriteString("\033[97m::")
				b.WriteString(preview.Reset())
			} else if isDoodle {
				b.WriteString(bg)
				b.WriteString("\033[97m::")
				b.WriteString(preview.Reset())
			} else {
				b.WriteString(bg)
				b.WriteString("  ")
				b.WriteString(preview.Reset())
			}
		}
		b.WriteString("\n")
	}

	// Status bar.
	b.WriteString("\n")
	active := m.doodle.ActiveCells()
	totalCommits := 0
	for _, c := range active {
		totalCommits += c.Intensity
	}

	intensityBar := strings.Repeat("●", m.intensity) + strings.Repeat("○", 4-m.intensity)

	toolName := "Draw"
	switch m.tool {
	case ToolText:
		toolName = "Text"
	case ToolFill:
		toolName = "Fill"
	case ToolPattern:
		toolName = "Pattern"
	}

	status := fmt.Sprintf(" [%s] Brush: %s (%d)  Pos: (%d,%d)  Doodle: %d cells  ~%d commits",
		toolName, intensityBar, m.intensity, m.cursorRow, m.cursorCol, len(active), totalCommits)
	b.WriteString(status)
	b.WriteString("\n")

	// Text input prompt.
	if m.textTyping {
		b.WriteString(fmt.Sprintf(" Type text: %s_\n", m.textBuf))
	}

	// Overlay info.
	if m.overlay != nil {
		b.WriteString(fmt.Sprintf(" Overlay at (%d,%d) | arrows: move | +/-: scale | enter: place | q: cancel\n",
			m.overlayR, m.overlayC))
	}

	// Fill cycling info.
	if m.tool == ToolFill {
		profiles := fill.ProfileNames()
		nextIdx := m.fillIdx % len(profiles)
		b.WriteString(fmt.Sprintf(" Press F again for: %s\n", profiles[nextIdx]))
	}

	// Help bar.
	b.WriteString("\n")
	b.WriteString(" D:draw T:text F:fill P:pattern | space:toggle x:paint 1-4:intensity c:clear")
	b.WriteString("\n ctrl+s: save & push | esc: quit | --web flag: browser editor")

	v := tea.NewView(b.String())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}
