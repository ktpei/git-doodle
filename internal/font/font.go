package font

import "github.com/kevinpei/git-doodle/internal/canvas"

// Glyph is a 5-wide x 7-tall bitmap.
// Each element is one row; the lower 5 bits encode pixels left-to-right.
// Bit 4 (0x10) = column 0 (leftmost), bit 0 (0x01) = column 4 (rightmost).
type Glyph [7]uint8

// PixelAt returns whether pixel (row, col) is set in the glyph.
func (g Glyph) PixelAt(row, col int) bool {
	if row < 0 || row >= 7 || col < 0 || col >= 5 {
		return false
	}
	return g[row]&(1<<uint(4-col)) != 0
}

// Width returns the glyph width (always 5 for medium, 3 for small space).
func (g Glyph) Width() int {
	return 5
}

// SmallGlyph is a 3-wide x 5-tall bitmap for compact rendering.
type SmallGlyph [5]uint8

// PixelAt returns whether pixel (row, col) is set.
func (g SmallGlyph) PixelAt(row, col int) bool {
	if row < 0 || row >= 5 || col < 0 || col >= 3 {
		return false
	}
	return g[row]&(1<<uint(2-col)) != 0
}

// Medium 5x7 glyphs.
var glyphs = map[rune]Glyph{
	'A': {0b01110, 0b10001, 0b10001, 0b11111, 0b10001, 0b10001, 0b10001},
	'B': {0b11110, 0b10001, 0b10001, 0b11110, 0b10001, 0b10001, 0b11110},
	'C': {0b01110, 0b10001, 0b10000, 0b10000, 0b10000, 0b10001, 0b01110},
	'D': {0b11100, 0b10010, 0b10001, 0b10001, 0b10001, 0b10010, 0b11100},
	'E': {0b11111, 0b10000, 0b10000, 0b11110, 0b10000, 0b10000, 0b11111},
	'F': {0b11111, 0b10000, 0b10000, 0b11110, 0b10000, 0b10000, 0b10000},
	'G': {0b01110, 0b10001, 0b10000, 0b10111, 0b10001, 0b10001, 0b01110},
	'H': {0b10001, 0b10001, 0b10001, 0b11111, 0b10001, 0b10001, 0b10001},
	'I': {0b01110, 0b00100, 0b00100, 0b00100, 0b00100, 0b00100, 0b01110},
	'J': {0b00111, 0b00010, 0b00010, 0b00010, 0b00010, 0b10010, 0b01100},
	'K': {0b10001, 0b10010, 0b10100, 0b11000, 0b10100, 0b10010, 0b10001},
	'L': {0b10000, 0b10000, 0b10000, 0b10000, 0b10000, 0b10000, 0b11111},
	'M': {0b10001, 0b11011, 0b10101, 0b10101, 0b10001, 0b10001, 0b10001},
	'N': {0b10001, 0b11001, 0b10101, 0b10011, 0b10001, 0b10001, 0b10001},
	'O': {0b01110, 0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b01110},
	'P': {0b11110, 0b10001, 0b10001, 0b11110, 0b10000, 0b10000, 0b10000},
	'Q': {0b01110, 0b10001, 0b10001, 0b10001, 0b10101, 0b10010, 0b01101},
	'R': {0b11110, 0b10001, 0b10001, 0b11110, 0b10100, 0b10010, 0b10001},
	'S': {0b01110, 0b10001, 0b10000, 0b01110, 0b00001, 0b10001, 0b01110},
	'T': {0b11111, 0b00100, 0b00100, 0b00100, 0b00100, 0b00100, 0b00100},
	'U': {0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b01110},
	'V': {0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b01010, 0b00100},
	'W': {0b10001, 0b10001, 0b10001, 0b10101, 0b10101, 0b11011, 0b10001},
	'X': {0b10001, 0b10001, 0b01010, 0b00100, 0b01010, 0b10001, 0b10001},
	'Y': {0b10001, 0b10001, 0b01010, 0b00100, 0b00100, 0b00100, 0b00100},
	'Z': {0b11111, 0b00001, 0b00010, 0b00100, 0b01000, 0b10000, 0b11111},
	'0': {0b01110, 0b10001, 0b10011, 0b10101, 0b11001, 0b10001, 0b01110},
	'1': {0b00100, 0b01100, 0b00100, 0b00100, 0b00100, 0b00100, 0b01110},
	'2': {0b01110, 0b10001, 0b00001, 0b00010, 0b00100, 0b01000, 0b11111},
	'3': {0b01110, 0b10001, 0b00001, 0b00110, 0b00001, 0b10001, 0b01110},
	'4': {0b00010, 0b00110, 0b01010, 0b10010, 0b11111, 0b00010, 0b00010},
	'5': {0b11111, 0b10000, 0b11110, 0b00001, 0b00001, 0b10001, 0b01110},
	'6': {0b01110, 0b10000, 0b10000, 0b11110, 0b10001, 0b10001, 0b01110},
	'7': {0b11111, 0b00001, 0b00010, 0b00100, 0b01000, 0b01000, 0b01000},
	'8': {0b01110, 0b10001, 0b10001, 0b01110, 0b10001, 0b10001, 0b01110},
	'9': {0b01110, 0b10001, 0b10001, 0b01111, 0b00001, 0b00001, 0b01110},
	' ': {0b00000, 0b00000, 0b00000, 0b00000, 0b00000, 0b00000, 0b00000},
	'.': {0b00000, 0b00000, 0b00000, 0b00000, 0b00000, 0b01100, 0b01100},
	'!': {0b00100, 0b00100, 0b00100, 0b00100, 0b00100, 0b00000, 0b00100},
	'?': {0b01110, 0b10001, 0b00001, 0b00010, 0b00100, 0b00000, 0b00100},
	'-': {0b00000, 0b00000, 0b00000, 0b11111, 0b00000, 0b00000, 0b00000},
	'_': {0b00000, 0b00000, 0b00000, 0b00000, 0b00000, 0b00000, 0b11111},
	'#': {0b01010, 0b01010, 0b11111, 0b01010, 0b11111, 0b01010, 0b01010},
	':': {0b00000, 0b01100, 0b01100, 0b00000, 0b01100, 0b01100, 0b00000},
	'/': {0b00001, 0b00010, 0b00010, 0b00100, 0b01000, 0b01000, 0b10000},
	'(': {0b00010, 0b00100, 0b01000, 0b01000, 0b01000, 0b00100, 0b00010},
	')': {0b01000, 0b00100, 0b00010, 0b00010, 0b00010, 0b00100, 0b01000},
	'+': {0b00000, 0b00100, 0b00100, 0b11111, 0b00100, 0b00100, 0b00000},
	'=': {0b00000, 0b00000, 0b11111, 0b00000, 0b11111, 0b00000, 0b00000},
	'<': {0b00010, 0b00100, 0b01000, 0b10000, 0b01000, 0b00100, 0b00010},
	'>': {0b01000, 0b00100, 0b00010, 0b00001, 0b00010, 0b00100, 0b01000},
	'@': {0b01110, 0b10001, 0b10111, 0b10101, 0b10111, 0b10000, 0b01110},
	'*': {0b00000, 0b10101, 0b01110, 0b11111, 0b01110, 0b10101, 0b00000},
}

// Small 3x5 glyphs for compact rendering.
var smallGlyphs = map[rune]SmallGlyph{
	'A': {0b010, 0b101, 0b111, 0b101, 0b101},
	'B': {0b110, 0b101, 0b110, 0b101, 0b110},
	'C': {0b011, 0b100, 0b100, 0b100, 0b011},
	'D': {0b110, 0b101, 0b101, 0b101, 0b110},
	'E': {0b111, 0b100, 0b110, 0b100, 0b111},
	'F': {0b111, 0b100, 0b110, 0b100, 0b100},
	'G': {0b011, 0b100, 0b101, 0b101, 0b011},
	'H': {0b101, 0b101, 0b111, 0b101, 0b101},
	'I': {0b111, 0b010, 0b010, 0b010, 0b111},
	'J': {0b001, 0b001, 0b001, 0b101, 0b010},
	'K': {0b101, 0b110, 0b100, 0b110, 0b101},
	'L': {0b100, 0b100, 0b100, 0b100, 0b111},
	'M': {0b101, 0b111, 0b101, 0b101, 0b101},
	'N': {0b101, 0b111, 0b111, 0b101, 0b101},
	'O': {0b010, 0b101, 0b101, 0b101, 0b010},
	'P': {0b110, 0b101, 0b110, 0b100, 0b100},
	'Q': {0b010, 0b101, 0b101, 0b110, 0b011},
	'R': {0b110, 0b101, 0b110, 0b101, 0b101},
	'S': {0b011, 0b100, 0b010, 0b001, 0b110},
	'T': {0b111, 0b010, 0b010, 0b010, 0b010},
	'U': {0b101, 0b101, 0b101, 0b101, 0b010},
	'V': {0b101, 0b101, 0b101, 0b010, 0b010},
	'W': {0b101, 0b101, 0b101, 0b111, 0b101},
	'X': {0b101, 0b101, 0b010, 0b101, 0b101},
	'Y': {0b101, 0b101, 0b010, 0b010, 0b010},
	'Z': {0b111, 0b001, 0b010, 0b100, 0b111},
	'0': {0b010, 0b101, 0b101, 0b101, 0b010},
	'1': {0b010, 0b110, 0b010, 0b010, 0b111},
	'2': {0b110, 0b001, 0b010, 0b100, 0b111},
	'3': {0b110, 0b001, 0b010, 0b001, 0b110},
	'4': {0b101, 0b101, 0b111, 0b001, 0b001},
	'5': {0b111, 0b100, 0b110, 0b001, 0b110},
	'6': {0b011, 0b100, 0b110, 0b101, 0b010},
	'7': {0b111, 0b001, 0b010, 0b010, 0b010},
	'8': {0b010, 0b101, 0b010, 0b101, 0b010},
	'9': {0b010, 0b101, 0b011, 0b001, 0b110},
	' ': {0b000, 0b000, 0b000, 0b000, 0b000},
	'.': {0b000, 0b000, 0b000, 0b000, 0b010},
	'!': {0b010, 0b010, 0b010, 0b000, 0b010},
	'-': {0b000, 0b000, 0b111, 0b000, 0b000},
}

// Lookup returns the medium glyph for a rune. Unknown runes return a solid block.
func Lookup(r rune) Glyph {
	if g, ok := glyphs[r]; ok {
		return g
	}
	// Solid block for unknown characters.
	return Glyph{0b11111, 0b11111, 0b11111, 0b11111, 0b11111, 0b11111, 0b11111}
}

// LookupSmall returns the small glyph for a rune.
func LookupSmall(r rune) SmallGlyph {
	if g, ok := smallGlyphs[r]; ok {
		return g
	}
	return SmallGlyph{0b111, 0b111, 0b111, 0b111, 0b111}
}

// RenderText renders a string onto a canvas at the given position.
// scale=1 means each pixel is 1 column wide. scale=2 means double-wide, etc.
// spacing is blank columns between glyphs.
// Returns the canvas containing just the rendered text (for use as a floating overlay).
func RenderText(text string, scale int, intensity int) *canvas.Canvas {
	if scale < 1 {
		scale = 1
	}
	if intensity < 1 {
		intensity = 1
	}
	if intensity > 4 {
		intensity = 4
	}

	text = toUpper(text)

	// Calculate total width.
	glyphWidth := 5 * scale
	spacing := scale // spacing scales with size
	totalWidth := 0
	for i, r := range text {
		if r == ' ' {
			totalWidth += 3 * scale // space is narrower
		} else {
			totalWidth += glyphWidth
		}
		if i < len([]rune(text))-1 {
			totalWidth += spacing
		}
	}

	c := canvas.New(totalWidth)
	col := 0
	for i, r := range text {
		g := Lookup(r)
		charWidth := glyphWidth
		if r == ' ' {
			charWidth = 3 * scale
		}

		for row := 0; row < 7; row++ {
			for px := 0; px < 5; px++ {
				if g.PixelAt(row, px) {
					for s := 0; s < scale; s++ {
						c.Set(row, col+px*scale+s, intensity)
					}
				}
			}
		}

		col += charWidth
		if i < len([]rune(text))-1 {
			col += spacing
		}
	}

	return c
}

// RenderTextSmall renders text using the compact 3x5 font.
// Returns a 7-row canvas with text vertically centered (offset by 1 row).
func RenderTextSmall(text string, scale int, intensity int) *canvas.Canvas {
	if scale < 1 {
		scale = 1
	}
	if intensity < 1 {
		intensity = 1
	}
	if intensity > 4 {
		intensity = 4
	}

	text = toUpper(text)

	glyphWidth := 3 * scale
	spacing := scale
	totalWidth := 0
	for i, r := range text {
		if r == ' ' {
			totalWidth += 2 * scale
		} else {
			totalWidth += glyphWidth
		}
		if i < len([]rune(text))-1 {
			totalWidth += spacing
		}
	}

	c := canvas.New(totalWidth)
	col := 0
	rowOffset := 1 // vertically center in 7-row grid

	for i, r := range text {
		g := LookupSmall(r)
		charWidth := glyphWidth
		if r == ' ' {
			charWidth = 2 * scale
		}

		for row := 0; row < 5; row++ {
			for px := 0; px < 3; px++ {
				if g.PixelAt(row, px) {
					for s := 0; s < scale; s++ {
						c.Set(row+rowOffset, col+px*scale+s, intensity)
					}
				}
			}
		}

		col += charWidth
		if i < len([]rune(text))-1 {
			col += spacing
		}
	}

	return c
}

func toUpper(s string) string {
	runes := []rune(s)
	for i, r := range runes {
		if r >= 'a' && r <= 'z' {
			runes[i] = r - 32
		}
	}
	return string(runes)
}
