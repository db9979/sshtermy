package gui

import (
	"image/color"
	"strings"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"

	"github.com/db9979/sshtermy/internal/gfx"
)

// grid baut Zellen aus Textzeilen (alle gleich breit).
func grid(lines ...string) ([]uv.Cell, int, int) {
	w := len([]rune(lines[0]))
	cells := make([]uv.Cell, 0, w*len(lines))
	for _, l := range lines {
		for _, r := range l {
			cells = append(cells, uv.Cell{Content: string(r), Width: 1})
		}
	}
	return cells, w, len(lines)
}

func plainColors(c *uv.Cell) (color.RGBA, color.RGBA, bool) {
	fg, bg, set := cellColors(&c.Style, defaultFg, defaultBg)
	return fg, bg, set
}

func TestFindFrameWithTitle(t *testing.T) {
	cells, w, h := grid(
		"            ",
		" ╭─ Titel ─╮",
		" │  Inhalt │",
		" ╰─────────╯",
	)
	sh := findShapes(cells, w, h, nil, plainColors)
	if len(sh.frames) != 1 {
		t.Fatalf("Rahmen: %d, erwartet 1", len(sh.frames))
	}
	f := sh.frames[0]
	if f.x0 != 1 || f.y0 != 1 || f.x1 != 11 || f.y1 != 3 {
		t.Fatalf("Rahmen an %+v", f)
	}
	if len(f.title) != 7 { // " Titel "
		t.Fatalf("Titelspalten %v", f.title)
	}
	// Ecken und Kanten werden gemalt, Titel und Inhalt bleiben Schrift
	if sh.flag[1*w+1]&skipGlyph == 0 || sh.flag[3*w+5]&skipGlyph == 0 || sh.flag[2*w+11]&skipBorder == 0 {
		t.Fatal("Rand nicht markiert")
	}
	if sh.flag[1*w+5] != 0 || sh.flag[2*w+4] != skipInner {
		t.Fatal("Titel oder Inhalt fälschlich markiert")
	}
}

func TestTableIsNoFrame(t *testing.T) {
	// Tabellen mit Kreuzungen sind keine Rahmen
	cells, w, h := grid(
		"┌──┬──┐",
		"│a │b │",
		"├──┼──┤",
		"│c │d │",
		"└──┴──┘",
	)
	if sh := findShapes(cells, w, h, nil, plainColors); len(sh.frames) != 0 {
		t.Fatalf("Tabelle als Rahmen erkannt: %+v", sh.frames)
	}
}

func TestRawAreaUntouched(t *testing.T) {
	cells, w, h := grid(
		"╭────╮",
		"│ mc │",
		"╰────╯",
	)
	raw := func(x, y int) bool { return true } // alles Server-Ausgabe
	if sh := findShapes(cells, w, h, raw, plainColors); len(sh.frames) != 0 {
		t.Fatal("Rahmen in Server-Ausgabe umgemalt")
	}
}

func TestFindShadeBar(t *testing.T) {
	cells, w, h := grid("██████░░░░ 60%")
	green := color.RGBA{0x9e, 0xce, 0x6a, 0xff}
	for i := 0; i < 6; i++ {
		cells[i].Style.Fg = green
	}
	sh := findShapes(cells, w, h, nil, plainColors)
	if len(sh.bars) != 1 {
		t.Fatalf("Balken: %d", len(sh.bars))
	}
	b := sh.bars[0]
	if b.x0 != 0 || b.x1 != 9 || b.fill != 6 || b.fillC != green {
		t.Fatalf("Balken %+v", b)
	}
	if sh.flag[11] != 0 {
		t.Fatal("Prozentangabe markiert")
	}
}

func TestFindSmoothBar(t *testing.T) {
	cells, w, h := grid("███▌    ")
	fg, bg := color.RGBA{0x7a, 0xa2, 0xf7, 0xff}, color.RGBA{0x2b, 0x30, 0x49, 0xff}
	for i := range cells {
		cells[i].Style.Fg, cells[i].Style.Bg = fg, bg
	}
	sh := findShapes(cells, w, h, nil, plainColors)
	if len(sh.bars) != 1 || sh.bars[0].fill != 3.5 || sh.bars[0].trackC != bg {
		t.Fatalf("Balken %+v", sh.bars)
	}
}

func TestChartFromRegistry(t *testing.T) {
	gfx.Enable()
	t.Cleanup(func() { gfx.SetOff(false); gfx.Disable() })
	gfx.SetOff(false)
	lines := []string{"⠀⠀⣀⣤⣶⣿", "⣀⣤⣿⣿⣿⣿"}
	want := gfx.Chart{Vals: []float64{0.1, 0.2, 0.4, 0.6, 0.8, 1}, Slots: 12}
	gfx.PutChart(lines, want)
	cells, w, h := grid(append([]string{"CPU 37 %"}, lines[0]+"  ", lines[1]+"  ")...)
	sh := findShapes(cells, w, h, nil, plainColors)
	if len(sh.charts) != 1 {
		t.Fatalf("Kurven: %d", len(sh.charts))
	}
	c := sh.charts[0]
	if c.x0 != 0 || c.x1 != 5 || c.y0 != 1 || c.y1 != 2 || c.data == nil || len(c.data.Vals) != 6 {
		t.Fatalf("Kurve %+v", c)
	}
	// ohne Eintrag: aus den Punkten gelesen
	other := []string{"⣀⣀⣀⣀", "⣿⣿⣿⣿"}
	cells, w, h = grid(other...)
	sh = findShapes(cells, w, h, nil, plainColors)
	if len(sh.charts) != 1 || sh.charts[0].data != nil || len(sh.charts[0].vals) != 8 {
		t.Fatalf("Kurve ohne Werte %+v", sh.charts)
	}
	for _, v := range sh.charts[0].vals {
		if v < 0.6 || v > 0.7 { // 5 von 8 Punkten
			t.Fatalf("Wert %v aus %q", v, strings.Join(other, "|"))
		}
	}
}

func TestSpinnerIsNoChart(t *testing.T) {
	cells, w, h := grid("⠋ verbinde …")
	if sh := findShapes(cells, w, h, nil, plainColors); len(sh.charts) != 0 {
		t.Fatal("Spinner als Kurve erkannt")
	}
}

// Leerer Balken aus smoothBar (unsichtbares ▏, Farbe = Grund) ist ein
// Balken ohne Füllung, keine runde Fläche.
func TestFindEmptySmoothBar(t *testing.T) {
	cells, w, h := grid("▏       ")
	bg := color.RGBA{0x2b, 0x30, 0x49, 0xff}
	for i := range cells {
		cells[i].Style.Fg, cells[i].Style.Bg = bg, bg
	}
	sh := findShapes(cells, w, h, nil, plainColors)
	if len(sh.bars) != 1 || sh.bars[0].fillC != sh.bars[0].trackC || sh.bars[0].x1 != 7 {
		t.Fatalf("Balken %+v", sh.bars)
	}
	if b := findBlocks(cells, w, h, nil, plainColors, sh.flag, nil); len(b) != 0 {
		t.Fatalf("leerer Balken wurde Fläche: %+v", b)
	}
}

// Balken in einem Rahmen (Panel) werden genauso erkannt.
func TestShadeBarInsideFrame(t *testing.T) {
	cells, w, h := grid(
		"╭──────────╮",
		"│ ██░░░░░  │",
		"╰──────────╯",
	)
	sh := findShapes(cells, w, h, nil, plainColors)
	if len(sh.frames) != 1 || len(sh.bars) != 1 || sh.bars[0].fill != 2 {
		t.Fatalf("Rahmen %d, Balken %+v", len(sh.frames), sh.bars)
	}
}

// Zwei einzeln gemeldete Kurvenzeilen untereinander bleiben zwei Kurven.
func TestSingleRowChartsStaySeparate(t *testing.T) {
	gfx.Enable()
	defer gfx.Disable()
	cells, w, h := grid("⣀⣀⣤⣤", "⣤⣤⣀⣀")
	gfx.PutChart([]string{"⣀⣀⣤⣤"}, gfx.Chart{Vals: []float64{0.2, 0.5}, Slots: 8})
	gfx.PutChart([]string{"⣤⣤⣀⣀"}, gfx.Chart{Vals: []float64{0.5, 0.2}, Slots: 8})
	sh := findShapes(cells, w, h, nil, plainColors)
	if len(sh.charts) != 2 || sh.charts[0].data == nil || sh.charts[1].data == nil {
		t.Fatalf("Kurven %+v", sh.charts)
	}
}

// Rahmen direkt unter einer Leiste mit Chips: Die Randzellen nehmen den
// Grund, der außen an der Kante überwiegt, nicht den Chip direkt darüber
// (sonst standen unter jedem Chip helle Streifen über dem Rahmen).
func TestEdgeBgMajority(t *testing.T) {
	const cw, ch = 10, 4
	cells := make([]uv.Cell, cw*ch)
	bar := color.RGBA{30, 30, 40, 255}
	chip := color.RGBA{60, 60, 90, 255}
	for x := 0; x < cw; x++ {
		cells[x].Style.Bg = bar
	}
	cells[6].Style.Bg, cells[7].Style.Bg = chip, chip // Chip über der Kante
	sh := &shapes{flag: make([]uint8, cw*ch), frames: []frameShape{{x0: 1, y0: 1, x1: 8, y1: 3}}}
	w := &window{}
	dFg, dBg := color.RGBA{200, 200, 200, 255}, color.RGBA{10, 10, 10, 255}
	if got := w.borderBg(sh, cells, cw, ch, 7, 1, dFg, dBg); got != bar {
		t.Fatalf("Randzelle unter dem Chip: %v, erwartet %v", got, bar)
	}
}
