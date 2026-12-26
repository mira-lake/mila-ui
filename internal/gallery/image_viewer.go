package gallery

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var imageViewerIDs = []string{
	"image-viewer-standard",
	"image-viewer-bounds",
}

var imageViewerCodes = []string{
	"ImageViewer-01",
	"ImageViewer-02",
}

const imageViewerBasePage = 709

func imageViewerIndex(id string) int { return stringIndex(imageViewerIDs, id) }

func imageViewerCopy(language, key string, args ...map[string]any) string {
	return galleryText(language, "imageViewerDemo"+key, args...)
}

type imageViewerDemo struct {
	Viewer                 imageviewer.State
	Specimen               *ui.Signal[string]
	ShowCaption, Reduced   *ui.Signal[bool]
	OpenCount, ActionCount *ui.Signal[int]
	LastTitleKey           string
}

type imageViewerFamily struct {
	Forms    [2]imageViewerDemo
	Modules  [2]imageViewerDemo
	Previews [2]imageViewerDemo
}

func (f *imageViewerFamily) close() {
	for i := range f.Forms {
		f.Forms[i].Viewer.Dismiss()
		f.Modules[i].Viewer.Dismiss()
		f.Previews[i].Viewer.Dismiss()
	}
}

func (d *imageViewerDemo) ensureSeeded() {
	if d.Specimen != nil {
		return
	}
	d.Specimen = ui.NewSignal("tall")
	d.ShowCaption = ui.NewSignal(true)
	d.Reduced = ui.NewSignal(false)
	d.OpenCount, d.ActionCount = ui.NewSignal(0), ui.NewSignal(0)
}

type imageViewerAssetSet struct {
	standard *ui.Bitmap
	tall     *ui.Bitmap
	wide     *ui.Bitmap
	compact  *ui.Bitmap
}

var sharedImageViewerAssets = sync.OnceValue(func() imageViewerAssetSet {
	return imageViewerAssetSet{
		standard: buildStandardPipelineBitmap(),
		tall:     buildTallTraceBitmap(),
		wide:     buildWideTopologyBitmap(),
		compact:  buildCompactEmblemBitmap(),
	}
})

// Tiny crisp 3x5 bitmap glyphs for procedural technical diagram labels.
var miniGlyphs = map[rune][5]uint8{
	'0': {0b111, 0b101, 0b101, 0b101, 0b111},
	'1': {0b010, 0b110, 0b010, 0b010, 0b111},
	'2': {0b111, 0b001, 0b111, 0b100, 0b111},
	'3': {0b111, 0b001, 0b111, 0b001, 0b111},
	'4': {0b101, 0b101, 0b111, 0b001, 0b001},
	'5': {0b111, 0b100, 0b111, 0b001, 0b111},
	'6': {0b111, 0b100, 0b111, 0b101, 0b111},
	'7': {0b111, 0b001, 0b010, 0b010, 0b010},
	'8': {0b111, 0b101, 0b111, 0b101, 0b111},
	'9': {0b111, 0b101, 0b111, 0b001, 0b111},
	'A': {0b010, 0b101, 0b111, 0b101, 0b101},
	'B': {0b110, 0b101, 0b110, 0b101, 0b110},
	'C': {0b011, 0b100, 0b100, 0b100, 0b011},
	'D': {0b110, 0b101, 0b101, 0b101, 0b110},
	'E': {0b111, 0b100, 0b110, 0b100, 0b111},
	'F': {0b111, 0b100, 0b110, 0b100, 0b100},
	'G': {0b011, 0b100, 0b101, 0b101, 0b011},
	'H': {0b101, 0b101, 0b111, 0b101, 0b101},
	'I': {0b111, 0b010, 0b010, 0b010, 0b111},
	'K': {0b101, 0b101, 0b110, 0b101, 0b101},
	'L': {0b100, 0b100, 0b100, 0b100, 0b111},
	'M': {0b101, 0b111, 0b111, 0b101, 0b101},
	'N': {0b101, 0b111, 0b111, 0b111, 0b101},
	'O': {0b010, 0b101, 0b101, 0b101, 0b010},
	'P': {0b110, 0b101, 0b110, 0b100, 0b100},
	'Q': {0b010, 0b101, 0b101, 0b011, 0b001},
	'R': {0b110, 0b101, 0b110, 0b101, 0b101},
	'S': {0b011, 0b100, 0b010, 0b001, 0b110},
	'T': {0b111, 0b010, 0b010, 0b010, 0b010},
	'U': {0b101, 0b101, 0b101, 0b101, 0b111},
	'V': {0b101, 0b101, 0b101, 0b101, 0b010},
	'W': {0b101, 0b101, 0b111, 0b111, 0b101},
	'X': {0b101, 0b101, 0b010, 0b101, 0b101},
	'Y': {0b101, 0b101, 0b010, 0b010, 0b010},
	'Z': {0b111, 0b001, 0b010, 0b100, 0b111},
	'.': {0b000, 0b000, 0b000, 0b000, 0b010},
	':': {0b000, 0b010, 0b000, 0b010, 0b000},
	'-': {0b000, 0b000, 0b111, 0b000, 0b000},
	'/': {0b001, 0b001, 0b010, 0b100, 0b100},
	'%': {0b101, 0b001, 0b010, 0b100, 0b101},
}

func fillRect(img *image.RGBA, x0, y0, w, h int, c color.RGBA) {
	b := img.Bounds()
	x1 := min(b.Max.X, x0+w)
	y1 := min(b.Max.Y, y0+h)
	x0 = max(b.Min.X, x0)
	y0 = max(b.Min.Y, y0)
	for y := y0; y < y1; y++ {
		row := img.PixOffset(x0, y)
		for x := x0; x < x1; x++ {
			off := row + (x-x0)*4
			if c.A == 255 {
				img.Pix[off] = c.R
				img.Pix[off+1] = c.G
				img.Pix[off+2] = c.B
				img.Pix[off+3] = 255
			} else if c.A > 0 {
				a := uint32(c.A)
				inv := 255 - a
				img.Pix[off] = uint8((uint32(c.R)*a + uint32(img.Pix[off])*inv) / 255)
				img.Pix[off+1] = uint8((uint32(c.G)*a + uint32(img.Pix[off+1])*inv) / 255)
				img.Pix[off+2] = uint8((uint32(c.B)*a + uint32(img.Pix[off+2])*inv) / 255)
				img.Pix[off+3] = 255
			}
		}
	}
}

func fillRoundCard(img *image.RGBA, x0, y0, w, h, r int, fill, border color.RGBA) {
	b := img.Bounds()
	for y := max(b.Min.Y, y0); y < min(b.Max.Y, y0+h); y++ {
		for x := max(b.Min.X, x0); x < min(b.Max.X, x0+w); x++ {
			dx := 0
			if x < x0+r {
				dx = (x0 + r) - x
			} else if x >= x0+w-r {
				dx = x - (x0 + w - r - 1)
			}
			dy := 0
			if y < y0+r {
				dy = (y0 + r) - y
			} else if y >= y0+h-r {
				dy = y - (y0 + h - r - 1)
			}
			dist := math.Hypot(float64(dx), float64(dy))
			if dx > 0 && dy > 0 && dist > float64(r)+0.5 {
				continue
			}
			onEdge := x == x0 || x == x0+w-1 || y == y0 || y == y0+h-1 || (dx > 0 && dy > 0 && dist >= float64(r)-0.9)
			col := fill
			if onEdge && border.A > 0 {
				col = border
			}
			fillRect(img, x, y, 1, 1, col)
		}
	}
}

func drawMiniText(img *image.RGBA, x, y, scale int, text string, c color.RGBA) {
	cx := x
	for _, ch := range strings.ToUpper(text) {
		if ch == ' ' {
			cx += 3 * scale
			continue
		}
		glyph, ok := miniGlyphs[ch]
		if !ok {
			cx += 4 * scale
			continue
		}
		for row := range 5 {
			bits := glyph[row]
			for col := range 3 {
				if (bits>>(2-col))&1 != 0 {
					fillRect(img, cx+col*scale, y+row*scale, scale, scale, c)
				}
			}
		}
		cx += 4 * scale
	}
}

func buildStandardPipelineBitmap() *ui.Bitmap {
	const w, h = 1600, 1000
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	bgTop := color.RGBA{R: 18, G: 23, B: 34, A: 255}
	bgBot := color.RGBA{R: 25, G: 31, B: 45, A: 255}
	for y := range h {
		t := float64(y) / float64(h-1)
		c := color.RGBA{
			R: uint8(float64(bgTop.R)*(1-t) + float64(bgBot.R)*t),
			G: uint8(float64(bgTop.G)*(1-t) + float64(bgBot.G)*t),
			B: uint8(float64(bgTop.B)*(1-t) + float64(bgBot.B)*t),
			A: 255,
		}
		fillRect(img, 0, y, w, 1, c)
	}

	// Fine 40px and major 200px inspection grid.
	minor := color.RGBA{R: 255, G: 255, B: 255, A: 10}
	major := color.RGBA{R: 255, G: 255, B: 255, A: 22}
	for x := 0; x < w; x += 40 {
		col := minor
		if x%200 == 0 {
			col = major
		}
		fillRect(img, x, 0, 1, h, col)
	}
	for y := 0; y < h; y += 40 {
		col := minor
		if y%200 == 0 {
			col = major
		}
		fillRect(img, 0, y, w, 1, col)
	}

	// Header banner inside schematic.
	fillRoundCard(img, 64, 52, w-128, 92, 16, color.RGBA{R: 30, G: 38, B: 56, A: 235}, color.RGBA{R: 92, G: 114, B: 156, A: 120})
	drawMiniText(img, 96, 74, 4, "RENDER PIPELINE INSPECTION", color.RGBA{R: 236, G: 242, B: 252, A: 255})
	drawMiniText(img, 96, 108, 3, "BUDGET 16.6MS   P50 3.1MS   P99 6.8MS   SCALE 1600X1000", color.RGBA{R: 148, G: 166, B: 198, A: 255})
	fillRoundCard(img, w-292, 74, 196, 48, 12, color.RGBA{R: 40, G: 92, B: 74, A: 220}, color.RGBA{R: 88, G: 204, B: 152, A: 190})
	drawMiniText(img, w-264, 90, 3, "60 FPS LOCKED", color.RGBA{R: 162, G: 244, B: 206, A: 255})

	// Four pipeline stages connected by horizontal buses.
	stages := []struct {
		title  string
		metric string
		sub    string
		accent color.RGBA
	}{
		{"01 INPUT", "0.42 MS", "HIT TEST + FOCUS", color.RGBA{R: 94, G: 168, B: 250, A: 255}},
		{"02 LAYOUT", "1.18 MS", "FLEX + TEXT RUNS", color.RGBA{R: 232, G: 168, B: 86, A: 255}},
		{"03 PAINT", "0.94 MS", "DISPLAY LISTS", color.RGBA{R: 146, G: 132, B: 246, A: 255}},
		{"04 GPU", "0.61 MS", "ATLAS + COMPOSITE", color.RGBA{R: 82, G: 206, B: 150, A: 255}},
	}
	cardW := 326
	gap := 56
	startX := 64
	stageY := 196
	fillRect(img, startX+cardW/2, stageY+108, w-128-cardW, 4, color.RGBA{R: 94, G: 168, B: 250, A: 90})

	for i, st := range stages {
		cx := startX + i*(cardW+gap)
		fillRoundCard(img, cx, stageY, cardW, 216, 18, color.RGBA{R: 28, G: 35, B: 50, A: 248}, st.accent)
		fillRect(img, cx+24, stageY+24, 52, 8, st.accent)
		drawMiniText(img, cx+24, stageY+48, 4, st.title, color.RGBA{R: 240, G: 245, B: 255, A: 255})
		drawMiniText(img, cx+24, stageY+88, 5, st.metric, st.accent)
		drawMiniText(img, cx+24, stageY+136, 3, st.sub, color.RGBA{R: 154, G: 170, B: 198, A: 255})
		// Mini utilization bar inside each stage card.
		fillRoundCard(img, cx+24, stageY+168, cardW-48, 20, 6, color.RGBA{R: 17, G: 22, B: 32, A: 255}, color.RGBA{})
		barFill := int(float64(cardW-56) * (0.34 + float64((i*2+1)%5)*0.12))
		fillRoundCard(img, cx+28, stageY+172, barFill, 12, 4, st.accent, color.RGBA{})
	}

	// Lower telemetry panel: 48-frame timing distribution & reticle markers.
	panelY := 464
	panelH := 476
	fillRoundCard(img, 64, panelY, w-128, panelH, 18, color.RGBA{R: 24, G: 31, B: 45, A: 245}, color.RGBA{R: 78, G: 96, B: 132, A: 120})
	drawMiniText(img, 96, panelY+32, 4, "FRAME TIMING DISTRIBUTION  00-47", color.RGBA{R: 232, G: 239, B: 252, A: 255})
	drawMiniText(img, 96, panelY+64, 3, "ZOOM TO 100% OR 200% TO INSPECT SUB-FRAME SPANS AND THRESHOLD LINES", color.RGBA{R: 138, G: 156, B: 188, A: 255})

	// 16.6ms & 8.3ms reference lines.
	chartX, chartY := 112, panelY+116
	chartW, chartH := w-224, 304
	fillRect(img, chartX, chartY+56, chartW, 2, color.RGBA{R: 232, G: 168, B: 86, A: 140})
	drawMiniText(img, chartX+8, chartY+36, 2, "8.3MS TARGET", color.RGBA{R: 232, G: 168, B: 86, A: 230})
	fillRect(img, chartX, chartY+164, chartW, 2, color.RGBA{R: 94, G: 168, B: 250, A: 110})
	drawMiniText(img, chartX+8, chartY+144, 2, "4.0MS BASELINE", color.RGBA{R: 94, G: 168, B: 250, A: 220})
	fillRect(img, chartX, chartY+chartH, chartW, 2, color.RGBA{R: 120, G: 138, B: 172, A: 160})

	barPitch := chartW / 48
	for i := range 48 {
		bx := chartX + i*barPitch + 4
		bw := max(8, barPitch-8)
		wave := 0.36 + 0.24*math.Sin(float64(i)*0.42) + 0.14*math.Cos(float64(i)*0.95)
		totalH := int(float64(chartH-24) * wave)
		gpuH := totalH / 3
		layoutH := totalH / 3
		inputH := totalH - gpuH - layoutH
		baseY := chartY + chartH
		fillRect(img, bx, baseY-inputH, bw, inputH, color.RGBA{R: 94, G: 168, B: 250, A: 235})
		fillRect(img, bx, baseY-inputH-layoutH-2, bw, layoutH, color.RGBA{R: 232, G: 168, B: 86, A: 235})
		fillRect(img, bx, baseY-totalH-4, bw, gpuH, color.RGBA{R: 82, G: 206, B: 150, A: 235})
		if i%4 == 0 {
			drawMiniText(img, bx, baseY+12, 2, fmt.Sprintf("%02d", i), color.RGBA{R: 132, G: 150, B: 182, A: 255})
		}
	}

	return ui.NewBitmap(img)
}

func buildTallTraceBitmap() *ui.Bitmap {
	const w, h = 920, 2640
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	fillRect(img, 0, 0, w, h, color.RGBA{R: 19, G: 24, B: 35, A: 255})
	for y := 0; y < h; y += 40 {
		a := uint8(10)
		if y%220 == 0 {
			a = 26
		}
		fillRect(img, 0, y, w, 1, color.RGBA{R: 255, G: 255, B: 255, A: a})
	}
	fillRoundCard(img, 40, 36, w-80, 96, 14, color.RGBA{R: 31, G: 40, B: 58, A: 245}, color.RGBA{R: 94, G: 168, B: 250, A: 180})
	drawMiniText(img, 68, 58, 4, "VERTICAL TRACE CAPTURE", color.RGBA{R: 238, G: 244, B: 255, A: 255})
	drawMiniText(img, 68, 94, 3, "920 X 2640   PRESS 1:1 AND DRAG VERTICALLY", color.RGBA{R: 150, G: 170, B: 204, A: 255})

	palette := []color.RGBA{
		{R: 94, G: 168, B: 250, A: 255},
		{R: 82, G: 206, B: 150, A: 255},
		{R: 232, G: 168, B: 86, A: 255},
		{R: 156, G: 136, B: 248, A: 255},
	}
	for band := range 11 {
		by := 168 + band*220
		accent := palette[band%len(palette)]
		fillRoundCard(img, 40, by, w-80, 188, 14, color.RGBA{R: 27, G: 34, B: 49, A: 245}, color.RGBA{R: accent.R, G: accent.G, B: accent.B, A: 150})
		drawMiniText(img, 68, by+26, 4, fmt.Sprintf("SPAN %02d   T+%03dMS", band+1, band*20), color.RGBA{R: 236, G: 242, B: 252, A: 255})
		drawMiniText(img, 68, by+62, 3, "COMMITTED UI THREAD WORKLOAD AND COMPOSITOR HANDOFF", color.RGBA{R: 142, G: 160, B: 192, A: 255})
		for row := range 3 {
			ry := by + 98 + row*24
			offset := ((band*3 + row*5) % 7) * 44
			spanW := 240 + ((band*5+row*3)%6)*72
			fillRoundCard(img, 68+offset, ry, min(spanW, w-156-offset), 14, 5, accent, color.RGBA{})
		}
	}
	return ui.NewBitmap(img)
}

func buildWideTopologyBitmap() *ui.Bitmap {
	const w, h = 2400, 860
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	fillRect(img, 0, 0, w, h, color.RGBA{R: 18, G: 25, B: 34, A: 255})
	for x := 0; x < w; x += 60 {
		a := uint8(10)
		if x%300 == 0 {
			a = 24
		}
		fillRect(img, x, 0, 1, h, color.RGBA{R: 255, G: 255, B: 255, A: a})
	}
	fillRoundCard(img, 56, 44, w-112, 88, 14, color.RGBA{R: 29, G: 39, B: 54, A: 245}, color.RGBA{R: 82, G: 206, B: 150, A: 170})
	drawMiniText(img, 88, 66, 4, "WIDE MULTI-NODE TOPOLOGY   2400 X 860", color.RGBA{R: 238, G: 244, B: 252, A: 255})
	drawMiniText(img, 88, 98, 3, "ZOOM IN AND PAN HORIZONTALLY ACROSS UPSTREAM AND EDGE STAGES", color.RGBA{R: 146, G: 168, B: 196, A: 255})

	fillRect(img, 160, 468, w-320, 6, color.RGBA{R: 82, G: 206, B: 150, A: 120})
	nodes := []string{"INGRESS", "PARSER", "INDEXER", "PLANNER", "VERIFIER", "REPLICA"}
	for i, name := range nodes {
		nx := 72 + i*384
		ny := 236
		accent := color.RGBA{R: uint8(82 + i*24), G: uint8(196 - i*10), B: uint8(160 + i*14), A: 255}
		fillRoundCard(img, nx, ny, 328, 460, 18, color.RGBA{R: 26, G: 35, B: 48, A: 248}, accent)
		fillRect(img, nx+28, ny+28, 64, 8, accent)
		drawMiniText(img, nx+28, ny+58, 4, fmt.Sprintf("NODE 0%d", i+1), accent)
		drawMiniText(img, nx+28, ny+98, 5, name, color.RGBA{R: 242, G: 246, B: 255, A: 255})
		drawMiniText(img, nx+28, ny+154, 3, fmt.Sprintf("LATENCY %d.%dMS", i+1, (i*3+2)%9), color.RGBA{R: 150, G: 170, B: 198, A: 255})
		for b := range 5 {
			bw := 110 + ((i*3+b*4)%6)*28
			fillRoundCard(img, nx+28, ny+212+b*42, bw, 22, 6, color.RGBA{R: accent.R, G: accent.G, B: accent.B, A: 205}, color.RGBA{})
		}
	}
	return ui.NewBitmap(img)
}

func buildCompactEmblemBitmap() *ui.Bitmap {
	const s = 72
	img := image.NewRGBA(image.Rect(0, 0, s, s))
	fillRoundCard(img, 0, 0, s, s, 16, color.RGBA{R: 26, G: 36, B: 54, A: 255}, color.RGBA{R: 94, G: 168, B: 250, A: 255})
	fillRoundCard(img, 14, 14, 44, 44, 10, color.RGBA{R: 38, G: 58, B: 88, A: 255}, color.RGBA{R: 232, G: 168, B: 86, A: 255})
	drawMiniText(img, 23, 29, 3, "1:1", color.RGBA{R: 244, G: 248, B: 255, A: 255})
	return ui.NewBitmap(img)
}

type imageViewerSpecimen struct {
	id, source, title, caption, metadata string
	width, height                        int
}

var standardImageSpecimen = imageViewerSpecimen{"latency-schematic", "pipeline-note", "StdTitle", "StdCaption", "1600 × 1000", 420, 248}

var boundsImageSpecimens = map[string]imageViewerSpecimen{
	"wide":    {"wide-topology", "bounds-stage", "WideTitle", "WideCaption", "2400 × 860", 440, 172},
	"compact": {"compact-emblem", "bounds-stage", "CompactTitle", "CompactCaption", "72 × 72", 72, 72},
	"tall":    {"tall-trace", "bounds-stage", "TallTitle", "TallCaption", "920 × 2640", 236, 292},
}

func imageSpecimen(index int, selection string) imageViewerSpecimen {
	if index == 0 {
		return standardImageSpecimen
	}
	if specimen, ok := boundsImageSpecimens[selection]; ok {
		return specimen
	}
	return boundsImageSpecimens["tall"]
}

func (d *imageViewerDemo) specimenItem(index int, language string, windowKey string) (imageviewer.Item, float32, float32) {
	d.ensureSeeded()
	specimen := imageSpecimen(index, d.Specimen.Get())
	assets := sharedImageViewerAssets()
	bitmap := assets.tall
	switch specimen.id {
	case "latency-schematic":
		bitmap = assets.standard
	case "wide-topology":
		bitmap = assets.wide
	case "compact-emblem":
		bitmap = assets.compact
	}
	return imageviewer.Item{
		Origin:   imageviewer.Origin{Window: windowKey, Source: specimen.source, Item: specimen.id},
		Image:    bitmap,
		Title:    imageViewerCopy(language, specimen.title),
		Caption:  imageViewerCopy(language, specimen.caption),
		Metadata: specimen.metadata,
	}, float32(specimen.width), float32(specimen.height)
}

func renderImageViewerPreview(index int, d *imageViewerDemo) {
	c := ui.Current()
	d.ensureSeeded()
	key := fmt.Sprintf("preview-%d", index)
	thumbW, fit := float32(232), ui.Cover
	if index == 1 {
		thumbW, fit = 188, ui.Contain
	}
	galleryWithReduced(d.Reduced, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(8)).Children(func() {
			imageviewer.Thumbnail(&d.Viewer, func() imageviewer.Item {
				item, _, _ := d.specimenItem(index, c.Locale(), key)
				return item
			}, imageviewer.ThumbnailOptions{Width: thumbW, Height: 132, Fit: fit, Radius: 10}).Key("preview-thumb")
			d.mountViewer(nil)
		})
	}, style.Width(style.Fill), style.MinWidth(0))
}

func (d *imageViewerDemo) mountViewer(actions func()) {
	ui.DynamicOn(d.ShowCaption.Get, func(showCaption bool) {
		// The thumbnail can still be visible after the top of its preview scrolls away.
		imageviewer.Viewer(&d.Viewer, imageviewer.Options{HideCaption: !showCaption, Actions: actions}).
			Style(style.Height(style.Percent(100))).IgnoreInput(true)
	})
}

func imageViewerCaption(getItem func() imageviewer.Item, reserve bool) {
	textStyle := style.Of(mediaCaption(), style.LineHeight(1.5))
	if !reserve {
		ui.Text(func() string { return getItem().Caption }).Style(textStyle)
		return
	}

	// Measure the actual alternatives at the card's current width. Only the
	// selected caption participates in flow and accessibility.
	c := ui.Current()
	slot := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
	slot.Children(func() {
		captions := make([]ui.Element, 0, len(boundsImageSpecimens))
		for _, spec := range boundsImageSpecimens {
			spec := spec
			caption := ui.Text(func() string { return imageViewerCopy(c.Locale(), spec.caption) }).Style(textStyle).
				Hidden(func() bool { return getItem().Origin.Item != spec.id })
			captions = append(captions, caption)
		}
		slot.Measure(func(maxW, maxH float32) (w, h float32) {
			for _, caption := range captions {
				cw, ch := caption.MeasureWithin(maxW, maxH)
				w, h = max(w, cw), max(h, ch)
			}
			return w, h
		})
	})
}

func (d *imageViewerDemo) pinAction() {
	c := ui.Current()
	req := d.Viewer.Request()
	button.Button(func() string { return imageViewerCopy(c.Locale(), "PinAction") }, button.Options{
		Style: button.Style{Variant: button.Quiet, Size: button.Small},
	}).Key("bookmark-figure").OnClick(func() {
		if d.Viewer.Request() == req {
			d.ActionCount.Set(d.ActionCount.Peek() + 1)
		}
	})
}

func renderImageViewerStage(index int, d *imageViewerDemo, windowKey string, actions func(), detail bool) {
	c := ui.Current()
	d.ensureSeeded()
	var curItem imageviewer.Item
	var hasItem bool
	itemVer := memoVersion(func() bool {
		next, _, _ := d.specimenItem(index, c.Locale(), windowKey)
		if !hasItem || next != curItem {
			curItem, hasItem = next, true
			return true
		}
		return false
	})
	getItem := func() imageviewer.Item { itemVer.Get(); return curItem }
	ui.Watch(d.Specimen.Get, func(_, previous string) {
		if previous != "" {
			old := imageSpecimen(index, previous)
			d.Viewer.Invalidate(imageviewer.Origin{Window: windowKey, Source: old.source, Item: old.id})
		}
	})
	type thumbSpec struct {
		w, h       int
		actualSize bool
		titleKey   string
	}
	thumbKey := func() thumbSpec {
		spec := imageSpecimen(index, d.Specimen.Get())
		w, h := float32(spec.width), float32(spec.height)
		iw, ih := ui.ImageSize(getItem().Image)
		actual := iw > 0 && ih > 0 && iw <= w && ih <= h
		if actual {
			w, h = iw, ih
		}
		return thumbSpec{
			w:          int(math.Round(float64(w))),
			h:          int(math.Round(float64(h))),
			actualSize: actual,
			titleKey:   spec.title,
		}
	}
	galleryWithReduced(d.Reduced, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center)).Children(func() {
			surface.Card(surface.CardInfo).Style(style.Width(style.Fill), style.MaxWidth(548), style.MinWidth(0), style.Padding(16), style.Gap(12)).Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8), style.Align(style.Center)).Children(func() {
					ui.Icon(icons.Image()).Style(style.Size(15), style.Shrink(0), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Brand.Primary })))
					ui.Text(func() string { return getItem().Title }).Style(style.Grow(1), style.MinWidth(0), style.FontSize(13), style.FontWeight(style.Semibold), style.SingleLine(true), style.Ellipsis("…"))
					tag.Tag(func() string { return getItem().Metadata }, tag.Options{Tone: func() tag.Tone { return tag.Neutral }})
				})
				leadKey := fmt.Sprintf("Lead%d", index)
				ui.Text(func() string { return imageViewerCopy(c.Locale(), leadKey) }).Style(style.FontSize(13), style.LineHeight(1.55), paintutil.SecondaryText(theme.TokensOf()))
				tray := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(theme.SpaceControl), style.Justify(style.Center), style.Align(style.Center), theme.Style(func(t *theme.Tokens) style.Attr {
					return style.Of(style.Radius(t.Radius.Card), style.Background(t.Surface.Subtle), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(t.Border.Hairline))
				}))
				reserve := detail && index == 1
				if reserve {
					// Keep the settings still without enlarging the trigger or its flight bounds.
					var tallest int
					for _, spec := range boundsImageSpecimens {
						tallest = max(tallest, spec.height)
					}
					tray.Style(style.MinHeight(float32(tallest) + 2*(theme.SpaceControl+theme.BorderWidthBase)))
				}
				tray.Children(func() {
					ui.DynamicOn(thumbKey, func(ts thumbSpec) {
						fit := ui.Cover
						if ts.actualSize {
							fit = ui.Contain
						}
						thumb := imageviewer.Thumbnail(&d.Viewer, getItem, imageviewer.ThumbnailOptions{
							Width: float32(ts.w), Height: float32(ts.h), Fit: fit, Radius: 10,
							OnOpen: func(imageviewer.Request) {
								d.LastTitleKey = ts.titleKey
								d.OpenCount.Set(d.OpenCount.Peek() + 1)
							},
						}).Key("specimen")
						if ts.actualSize {
							thumb.Style(
								style.Width(style.Fill),
								style.BorderWidth(0),
								style.Background(style.Transparent),
								style.Disabled(style.Background(style.Transparent)),
							)
						} else {
							// Fit the tray in layout so resizing keeps the same focus and flight target.
							thumb.Style(style.MaxWidth(style.Percent(100)), style.Height(style.Auto),
								style.AspectRatio(float32(ts.w)/float32(ts.h)), style.MinHeight(132))
						}
					})
				})
				imageViewerCaption(getItem, reserve)
			})
			d.mountViewer(actions)
		})
	}, style.Width(style.Fill), style.MinWidth(0))
}

func (d *imageViewerDemo) feedback(withPin bool) {
	c := ui.Current()

	active := func() bool { return d.OpenCount.Get() > 0 || d.ActionCount.Get() > 0 }
	ui.Text(func() string {
		locale := c.Locale()
		if !active() {
			return imageViewerCopy(locale, "FeedbackIdle")
		}
		args := map[string]any{"target": imageViewerCopy(locale, d.LastTitleKey), "opens": d.OpenCount.Get()}
		if withPin {
			args["actions"] = d.ActionCount.Get()
			return imageViewerCopy(locale, "FeedbackStats", args)
		}
		return imageViewerCopy(locale, "FeedbackOpens", args)
	}).Role(ui.RoleStatus).Style(style.FontFeatures("tnum"), theme.Style(func(t *theme.Tokens) style.Attr {
		ink := style.Palette.TextMuted
		if active() {
			ink = t.Text.Secondary
		}
		return style.Of(style.FontSize(t.Typography.Caption), style.TextColor(ink))
	}))
}

func (s *State) imageViewerSections(index int) documentDetail {
	d := &s.ImageViewers.Forms[index]
	windowKey := fmt.Sprintf("form-%d", index)
	if s.Browser.ModuleStageOnly {
		d = &s.ImageViewers.Modules[index]
		windowKey = fmt.Sprintf("module-%d", index)
	}
	d.ensureSeeded()
	detail := !s.Browser.ModuleStageOnly
	var actions func()
	if index == 0 {
		actions = d.pinAction
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: imageViewerCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				renderImageViewerStage(index, d, windowKey, actions, detail)
			},
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					if index == 1 {
						galleryWithReduced(d.Reduced, func() {
							segmented.Segmented(d.Specimen, func() []segmented.SegmentOption {
								locale := c.Locale()
								return []segmented.SegmentOption{
									{ID: "tall", Label: imageViewerCopy(locale, "SpecTall")},
									{ID: "wide", Label: imageViewerCopy(locale, "SpecWide")},
									{ID: "compact", Label: imageViewerCopy(locale, "SpecCompact")},
								}
							}, segmented.Options{
								Label: func() string { return imageViewerCopy(c.Locale(), "SpecLabel") },
								Size:  button.Small,
							}).Key("specimen-switcher")
						})
					}
					checkbox.Checkbox(d.ShowCaption, checkbox.Options{Label: func() string { return imageViewerCopy(c.Locale(), "ShowCaption") }})
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: func() string { return imageViewerCopy(c.Locale(), "Reduced") }})
				})
			},
			Feedback: func() { d.feedback(actions != nil) },
		}},
		Code: compiledExample(imageViewerCodes[index]),
	}
}

func imageViewerCatalogEntry(index int) CatalogEntry {
	id := imageViewerIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{
		Index:            imageViewerBasePage + index,
		ID:               id,
		Name:             galleryText("zh-Hans", key+"_name"),
		ShortName:        galleryText("zh-Hans", key+"_short"),
		Purpose:          galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "图片查看器",
		Category:         "数据展示",
		Topic:            "image-viewer", Guide: "image-viewer",
		sourceFile:  "image_viewer.go",
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.imageViewerSections(index) },
	}
}
