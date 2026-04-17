package canvas

import "encoding/json"

// Canvas is a 2D grid of contribution intensities.
type Canvas struct {
	Rows  int     `json:"rows"`
	Cols  int     `json:"cols"`
	Cells [][]int `json:"cells"`
}

// New creates a blank canvas (all zeros) with 7 rows and the given number of columns.
func New(cols int) *Canvas {
	cells := make([][]int, 7)
	for r := range cells {
		cells[r] = make([]int, cols)
	}
	return &Canvas{Rows: 7, Cols: cols, Cells: cells}
}

// Set sets the intensity at (row, col). Clamps to 0-4. Out-of-bounds is a no-op.
func (c *Canvas) Set(row, col, intensity int) {
	if row < 0 || row >= 7 || col < 0 || col >= c.Cols {
		return
	}
	if intensity < 0 {
		intensity = 0
	}
	if intensity > 4 {
		intensity = 4
	}
	c.Cells[row][col] = intensity
}

// Get returns the intensity at (row, col). Out-of-bounds returns 0.
func (c *Canvas) Get(row, col int) int {
	if row < 0 || row >= 7 || col < 0 || col >= c.Cols {
		return 0
	}
	return c.Cells[row][col]
}

// Toggle cycles the intensity at (row, col): 0->1->2->3->4->0.
func (c *Canvas) Toggle(row, col int) {
	if row < 0 || row >= 7 || col < 0 || col >= c.Cols {
		return
	}
	c.Cells[row][col] = (c.Cells[row][col] + 1) % 5
}

// SetIfZero sets the cell only if it is currently 0. Used by fill to avoid overwriting.
func (c *Canvas) SetIfZero(row, col, intensity int) {
	if row < 0 || row >= 7 || col < 0 || col >= c.Cols {
		return
	}
	if c.Cells[row][col] == 0 {
		c.Set(row, col, intensity)
	}
}

// Stamp composites another canvas onto this one at the given offset.
// Non-zero cells in the stamp overwrite cells in the receiver.
func (c *Canvas) Stamp(stamp *Canvas, rowOffset, colOffset int) {
	for r := 0; r < stamp.Rows; r++ {
		for col := 0; col < stamp.Cols; col++ {
			v := stamp.Get(r, col)
			if v > 0 {
				c.Set(r+rowOffset, col+colOffset, v)
			}
		}
	}
}

// ActiveCell represents a non-zero cell with its coordinates.
type ActiveCell struct {
	Row       int `json:"row"`
	Col       int `json:"col"`
	Intensity int `json:"intensity"`
}

// ActiveCells returns all cells with intensity > 0.
func (c *Canvas) ActiveCells() []ActiveCell {
	var cells []ActiveCell
	for r := 0; r < 7; r++ {
		for col := 0; col < c.Cols; col++ {
			if c.Cells[r][col] > 0 {
				cells = append(cells, ActiveCell{Row: r, Col: col, Intensity: c.Cells[r][col]})
			}
		}
	}
	return cells
}

// Clone returns a deep copy of the canvas.
func (c *Canvas) Clone() *Canvas {
	n := New(c.Cols)
	for r := 0; r < 7; r++ {
		copy(n.Cells[r], c.Cells[r])
	}
	return n
}

// Clear resets all cells to 0.
func (c *Canvas) Clear() {
	for r := 0; r < 7; r++ {
		for col := 0; col < c.Cols; col++ {
			c.Cells[r][col] = 0
		}
	}
}

// ToJSON serializes the canvas to JSON bytes.
func (c *Canvas) ToJSON() ([]byte, error) {
	return json.Marshal(c)
}

// FromJSON deserializes a canvas from JSON bytes.
func FromJSON(data []byte) (*Canvas, error) {
	var c Canvas
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	return &c, nil
}
