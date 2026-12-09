package tui

import (
	_ "embed"
	"image/color"
	"math"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

// Maple, the project's emblem. maple.txt is written by the web page's sprite builder
// (package/frontend/scripts/mascot/build-sprite.mjs) from the same 64 x 64 drawing the
// page shows, with its colours and the frames of her eyes, so the two never drift apart.
//
// The terminal draws her at two sizes. The large emblem puts two pixels in each cell,
// one above the other, with the half-block glyphs ▀ ▄ █: 64 x 32 cells and exactly the
// web picture. The medium emblem halves her height first and then packs 2 x 2 of those
// keys into each cell with the quadrant glyphs ▘ ▝ ▖ ▗ ▌ ▐ ▀ ▄ ▚ ▞ ▙ ▛ ▜ ▟ █: 32 x 16 cells.
// A cell shows at most two colours (the glyph and its background), so where a block
// holds more, the two that lose least are kept, favouring her eyes, mouth and outline.
// Consoles that draw block glyphs two cells wide get mosaics of coloured spaces at the
// same sizes instead.
//
//go:embed maple.txt
var artSource string

const blank = '.' // the terminal's own background

// quadrants holds the glyph for each set of lit quarters of a cell:
// 1 upper left, 2 upper right, 4 lower left, 8 lower right.
var quadrants = [16]string{" ", "▘", "▝", "▀", "▖", "▌", "▞", "▛", "▗", "▚", "▐", "▜", "▄", "▙", "▟", "█"}

// cell is one character of the emblem: a glyph drawn in fg over bg, where a
// zero key leaves the terminal's colour.
type cell struct {
	glyph  string
	fg, bg byte
}

// picture is the parsed maple.txt: the drawing with her eyes open and blinking.
type picture struct {
	colors map[byte]color.Color
	rgb    map[byte][3]float64
	frames [2][][]byte // eyes open, eyes shut
}

func parsePicture(text string) picture {
	p := picture{colors: map[byte]color.Color{}, rgb: map[byte][3]float64{}}
	var grid [][]byte
	frames := map[string][][]byte{}
	var eyes [4]int
	var frame string
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimRight(line, " ")
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
		case strings.HasPrefix(line, "@color "):
			f := strings.Fields(line)
			if len(f) == 3 && len(f[1]) == 1 {
				p.colors[f[1][0]] = lipgloss.Color(f[2])
				v, _ := strconv.ParseUint(strings.TrimPrefix(f[2], "#"), 16, 32)
				p.rgb[f[1][0]] = [3]float64{float64(v >> 16 & 0xff), float64(v >> 8 & 0xff), float64(v & 0xff)}
			}
		case strings.HasPrefix(line, "@eyes "):
			for i, f := range strings.Fields(line)[1:] {
				if i < 4 {
					eyes[i], _ = strconv.Atoi(f)
				}
			}
		case strings.HasPrefix(line, "@frame "):
			frame = strings.Fields(line)[1]
		case frame != "":
			frames[frame] = append(frames[frame], []byte(line))
		default:
			grid = append(grid, []byte(line))
		}
	}
	p.frames[0] = grid
	p.frames[1] = withEyes(grid, eyes, frames["blink"])
	return p
}

// withEyes returns grid with both eyes cleared to skin and frame drawn over them: the
// left eye as given, the right one mirrored. "." in the frame keeps the skin.
func withEyes(grid [][]byte, eyes [4]int, frame [][]byte) [][]byte {
	out := make([][]byte, len(grid))
	for y := range grid {
		out[y] = append([]byte(nil), grid[y]...)
	}
	if len(frame) == 0 || len(grid) == 0 {
		return out
	}
	x0, y0, w, h := eyes[0], eyes[1], eyes[2], eyes[3]
	right := len(grid[0]) - x0 - w
	for dy := 0; dy < h && y0+dy < len(out); dy++ {
		for dx := 0; dx < w; dx++ {
			for _, x := range []int{x0 + dx, right + dx} {
				if isEye(out[y0+dy][x]) {
					out[y0+dy][x] = 'K'
				}
			}
			if dy < len(frame) && dx < len(frame[dy]) {
				if k := frame[dy][dx]; k != blank {
					out[y0+dy][x0+dx] = k
				}
				if k := frame[dy][w-1-dx]; dx < len(frame[dy]) && k != blank {
					out[y0+dy][right+dx] = k
				}
			}
		}
	}
	return out
}

func isEye(k byte) bool { return strings.IndexByte("PEIiyL", k) >= 0 }

// weight is how much a key matters when cells have to give some up: the eyes and their
// shine first, then the mouth and the outline, then shading, then flat colour.
func weight(k byte) float64 {
	switch k {
	case 'P', 'L':
		return 10
	case 'E', 'M', 'F':
		return 8
	case 'I', 'n', 'o':
		return 7
	case 'i', 'y', 'T', 'B':
		return 5
	case 'd', 'q', 'g', 'Y', 'G':
		return 3
	case blank:
		return 1.5
	}
	return 1
}

// emblem is Maple drawn at one size, open-eyed and blinking.
type emblem struct {
	cells      [2][][]cell
	cols, rows int
}

// size picks one of the drawings the terminal knows.
type size int

const (
	sizeMedium size = iota // 32 x 16 cells
	sizeLarge              // 64 x 32 cells
)

type art struct {
	pic   picture
	sizes [2][2]emblem // by size, then [glyphs, mosaic]
}

func newArt(text string) art {
	a := art{pic: parsePicture(text)}
	for i, grid := range a.pic.frames {
		halved := halve(grid)
		a.sizes[sizeLarge][0].cells[i] = halfBlocks(grid)
		a.sizes[sizeLarge][1].cells[i] = mosaic(halved)
		a.sizes[sizeMedium][0].cells[i] = a.blocks(halved)
		a.sizes[sizeMedium][1].cells[i] = mosaic(shrink(grid, 2, 4))
	}
	for s := range a.sizes {
		for m := range a.sizes[s] {
			e := &a.sizes[s][m]
			e.rows = len(e.cells[0])
			if e.rows > 0 {
				e.cols = len(e.cells[0][0])
			}
		}
	}
	return a
}

// emblem returns Maple at a size, as glyphs or (ascii) as a mosaic.
func (a art) emblem(s size, ascii bool) emblem {
	if ascii {
		return a.sizes[s][1]
	}
	return a.sizes[s][0]
}

// halve merges each pair of rows into one, keeping the key that matters more, so a
// one-pixel outline or eyelash survives.
func halve(grid [][]byte) [][]byte {
	out := make([][]byte, 0, (len(grid)+1)/2)
	for y := 0; y < len(grid); y += 2 {
		row := append([]byte(nil), grid[y]...)
		if y+1 < len(grid) {
			for x, k := range grid[y+1] {
				if x < len(row) && weight(k) > weight(row[x]) {
					row[x] = k
				}
			}
		}
		out = append(out, row)
	}
	return out
}

// halfBlocks draws each pair of rows as one row of cells, the upper pixel and the lower
// one in each: two colours a cell at most, so nothing is lost.
func halfBlocks(grid [][]byte) [][]cell {
	var rows [][]cell
	for y := 0; y+1 < len(grid); y += 2 {
		row := make([]cell, len(grid[y]))
		for x := range row {
			t, b := grid[y][x], grid[y+1][x]
			row[x] = quadrantCell([4]byte{t, t, b, b})
		}
		rows = append(rows, row)
	}
	return rows
}

// shrink turns each w x h block into the one key that stands for it best: the most
// common, with features such as the eyes and the mouth counting for a little more.
func shrink(grid [][]byte, w, h int) [][]byte {
	var out [][]byte
	for y := 0; y+h <= len(grid); y += h {
		var row []byte
		for x := 0; x+w <= len(grid[y]); x += w {
			score := map[byte]float64{}
			var best byte
			for dy := range h {
				for dx := range w {
					k := grid[y+dy][x+dx]
					score[k] += math.Sqrt(weight(k))
					if best == 0 || score[k] > score[best] || (score[k] == score[best] && weight(k) > weight(best)) {
						best = k
					}
				}
			}
			row = append(row, best)
		}
		out = append(out, row)
	}
	return out
}

// blocks packs each 2 x 2 block of keys into a quadrant cell, first reducing a block
// with more than two keys to the two that lose least.
func (a art) blocks(grid [][]byte) [][]cell {
	var rows [][]cell
	for y := 0; y+1 < len(grid); y += 2 {
		var row []cell
		for x := 0; x+1 < len(grid[y]); x += 2 {
			q := a.reduce([4]byte{grid[y][x], grid[y][x+1], grid[y+1][x], grid[y+1][x+1]})
			row = append(row, quadrantCell(q))
		}
		rows = append(rows, row)
	}
	return rows
}

// reduce keeps at most two keys in a block: the pair whose nearest stand-ins cost the
// least colour difference, weighted by how much each lost key matters.
func (a art) reduce(q [4]byte) [4]byte {
	var keys []byte
	for _, k := range q {
		if strings.IndexByte(string(keys), k) < 0 {
			keys = append(keys, k)
		}
	}
	if len(keys) <= 2 {
		return q
	}
	cost := func(k, by byte) float64 {
		if k == by {
			return 0
		}
		if k == blank || by == blank {
			return 300
		}
		c, d := a.pic.rgb[k], a.pic.rgb[by]
		return math.Sqrt((c[0]-d[0])*(c[0]-d[0])*0.3 + (c[1]-d[1])*(c[1]-d[1])*0.59 + (c[2]-d[2])*(c[2]-d[2])*0.11)
	}
	bestCost := math.Inf(1)
	var pair [2]byte
	for i := range keys {
		for j := i + 1; j < len(keys); j++ {
			total := 0.0
			for _, k := range q {
				total += weight(k) * math.Min(cost(k, keys[i]), cost(k, keys[j]))
			}
			if total < bestCost {
				bestCost, pair = total, [2]byte{keys[i], keys[j]}
			}
		}
	}
	for i, k := range q {
		if cost(k, pair[0]) <= cost(k, pair[1]) {
			q[i] = pair[0]
		} else {
			q[i] = pair[1]
		}
	}
	return q
}

func quadrantCell(q [4]byte) cell {
	var keys []byte
	count := map[byte]int{}
	for _, k := range q {
		if count[k] == 0 {
			keys = append(keys, k)
		}
		count[k]++
	}
	mask := func(key byte) int {
		m := 0
		for i, k := range q {
			if k == key {
				m |= 1 << i
			}
		}
		return m
	}
	var opaque []byte
	for _, k := range keys {
		if k != blank {
			opaque = append(opaque, k)
		}
	}
	switch {
	case len(opaque) == 0:
		return cell{glyph: " "}
	case len(opaque) == 1 && count[blank] == 0:
		return cell{glyph: " ", bg: opaque[0]}
	case len(opaque) == 1 || count[blank] > 0:
		// Over the terminal background only one colour can show; reduce keeps it so.
		return cell{glyph: quadrants[mask(opaque[0])], fg: opaque[0]}
	}
	a, b := opaque[0], opaque[1]
	if count[a] > count[b] {
		a, b = b, a
	}
	return cell{glyph: quadrants[mask(a)], fg: a, bg: b}
}

// mosaic draws one key per cell as a coloured space.
func mosaic(grid [][]byte) [][]cell {
	rows := make([][]cell, len(grid))
	for y, line := range grid {
		for _, k := range line {
			c := cell{glyph: " "}
			if k != blank {
				c.bg = k
			}
			rows[y] = append(rows[y], c)
		}
	}
	return rows
}

// lines renders the emblem as styled strings, every row cols wide (for plain output).
func (e emblem) lines(colors map[byte]color.Color, blink bool) []string {
	cells := e.cells[0]
	if blink {
		cells = e.cells[1]
	}
	lines := make([]string, len(cells))
	for r, row := range cells {
		var b strings.Builder
		for i := 0; i < len(row); {
			j := i + 1
			for j < len(row) && row[j].fg == row[i].fg && row[j].bg == row[i].bg {
				j++
			}
			var run strings.Builder
			for _, c := range row[i:j] {
				run.WriteString(c.glyph)
			}
			text := run.String()
			if row[i].fg != 0 || row[i].bg != 0 {
				style := lipgloss.NewStyle()
				if row[i].fg != 0 {
					style = style.Foreground(colors[row[i].fg])
				}
				if row[i].bg != 0 {
					style = style.Background(colors[row[i].bg])
				}
				text = style.Render(text)
			}
			b.WriteString(text)
			i = j
		}
		lines[r] = b.String()
	}
	return lines
}
