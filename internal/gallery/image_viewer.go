package gallery

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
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

const imageViewerBasePage = 709

func imageViewerIndex(id string) int { return slices.Index(imageViewerIDs, id) }

func imageViewerCopy(language, key string, args ...map[string]any) string {
	return galleryText(language, "imageViewerDemo"+key, args...)
}

type imageViewerCodeKey struct {
	Locale      string
	Specimen    string
	ShowCaption bool
	Reduced     bool
}

type imageViewerDemo struct {
	Seeded      bool
	Viewer      imageviewer.State
	Specimen    string
	ShowCaption bool
	Reduced     bool
	OpenCount   int
	ActionCount int
	LastOpened  string
	code        exampleCodeCache[imageViewerCodeKey]
}

type imageViewerFamily struct {
	Forms    [2]imageViewerDemo
	Modules  [2]imageViewerDemo
	Previews [2]imageViewerDemo
}

func (f *imageViewerFamily) close() {
	for i := range f.Forms {
		f.Forms[i].Viewer.Close()
		f.Modules[i].Viewer.Close()
		f.Previews[i].Viewer.Close()
	}
}

func (d *imageViewerDemo) ensureSeeded() {
	if d.Seeded {
		return
	}
	d.Specimen = "tall"
	d.ShowCaption = true
	d.Seeded = true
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

func (d *imageViewerDemo) specimenItem(index int, language string, windowKey string) (imageviewer.Item, float32, float32) {
	assets := sharedImageViewerAssets()
	if index == 0 {
		return imageviewer.Item{
			Origin: imageviewer.Origin{
				Window: windowKey,
				Source: "pipeline-note",
				Item:   "latency-schematic",
			},
			Image:    assets.standard,
			Title:    imageViewerCopy(language, "StdTitle"),
			Caption:  imageViewerCopy(language, "StdCaption"),
			Metadata: "1600 × 1000",
		}, 420, 248
	}
	switch d.Specimen {
	case "wide":
		return imageviewer.Item{
			Origin: imageviewer.Origin{
				Window: windowKey,
				Source: "bounds-stage",
				Item:   "wide-topology",
			},
			Image:    assets.wide,
			Title:    imageViewerCopy(language, "WideTitle"),
			Caption:  imageViewerCopy(language, "WideCaption"),
			Metadata: "2400 × 860",
		}, 440, 172
	case "compact":
		return imageviewer.Item{
			Origin: imageviewer.Origin{
				Window: windowKey,
				Source: "bounds-stage",
				Item:   "compact-emblem",
			},
			Image:    assets.compact,
			Title:    imageViewerCopy(language, "CompactTitle"),
			Caption:  imageViewerCopy(language, "CompactCaption"),
			Metadata: "72 × 72",
		}, 96, 96
	default:
		return imageviewer.Item{
			Origin: imageviewer.Origin{
				Window: windowKey,
				Source: "bounds-stage",
				Item:   "tall-trace",
			},
			Image:    assets.tall,
			Title:    imageViewerCopy(language, "TallTitle"),
			Caption:  imageViewerCopy(language, "TallCaption"),
			Metadata: "920 × 2640",
		}, 236, 292
	}
}

func renderImageViewerPreview(c *ui.Context, index int, d *imageViewerDemo, app *theme.Appearance) {
	d.ensureSeeded()
	locale := c.Locale()
	item, _, _ := d.specimenItem(index, locale, fmt.Sprintf("preview-%d", index))
	thumbW, thumbH := float32(232), float32(132)
	fit := ui.Cover
	if index == 1 {
		thumbW, thumbH = 188, 132
		fit = ui.Contain
	}
	ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
		c.Key("preview-thumb")
		imageviewer.Thumbnail(c, &d.Viewer, item, imageviewer.ThumbnailOptions{
			Width:        thumbW,
			Height:       thumbH,
			Fit:          fit,
			Radius:       10,
			ReduceMotion: d.Reduced,
		})
		imageviewer.Viewer(c, &d.Viewer, imageviewer.Options{
			Appearance:   app,
			ReduceMotion: d.Reduced,
			HideCaption:  !d.ShowCaption,
		})
	})
}

func renderImageViewerStage(c *ui.Context, index int, d *imageViewerDemo, app *theme.Appearance, windowKey string) {
	d.ensureSeeded()
	t := c.Theme()
	pal := theme.Colors(t.Dark)
	locale := c.Locale()
	winW, _ := c.Size()
	item, cardW, cardH := d.specimenItem(index, locale, windowKey)
	if winW > 0 && winW < 560 {
		maxCardW := max(float32(180), winW-88)
		if cardW > maxCardW {
			cardH = max(float32(132), cardH*(maxCardW/cardW))
			cardW = maxCardW
		}
	}

	fitMode := ui.Cover
	if index == 1 && d.Specimen == "compact" {
		fitMode = ui.Contain
	}

	ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Children(func() {
		surface.Card(c, surface.CardInfo).FillWidth().MaxWidth(548).MinWidth(0).Padding(16).Gap(12).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, icons.Image()).Size(15, 15).Shrink(0).TextColor(pal.Brand)
				ui.Text(c, item.Title).Grow(1).MinWidth(0).FontSize(13).FontWeight(600).SingleLine().Ellipsis("…")
				tag.Tag(c, item.Metadata, tag.TagOptions{Tone: tag.TagNeutral})
			})

			ui.Text(c, imageViewerCopy(locale, fmt.Sprintf("Lead%d", index))).
				FontSize(13).LineHeight(1.55).TextColor(pal.Secondary)

			ui.Row(c).FillWidth().MinWidth(0).Justify(ui.Start).Children(func() {
				c.Key(item.Origin.Item)
				imageviewer.Thumbnail(c, &d.Viewer, item, imageviewer.ThumbnailOptions{
					Width:        cardW,
					Height:       cardH,
					Fit:          fitMode,
					Radius:       10,
					ReduceMotion: d.Reduced,
					OnOpen: func(req imageviewer.Request) {
						d.OpenCount++
						d.LastOpened = req.Origin.Item
					},
				})
			})

			ui.Text(c, item.Caption).
				FontSize(theme.FontCaption).LineHeight(1.5).TextColor(t.TextMuted)
		})

		var actions func()
		if index == 0 {
			actions = func() {
				c.Key("bookmark-figure")
				button.StyleButton(c, ui.Button(c, imageViewerCopy(locale, "PinAction")), button.ButtonStyle{
					Variant: button.Quiet,
					Size:    button.Small,
				}).
					OnClick(func() {
						d.ActionCount++
					})
			}
		}
		imageviewer.Viewer(c, &d.Viewer, imageviewer.Options{
			Appearance:   app,
			ReduceMotion: d.Reduced,
			HideCaption:  !d.ShowCaption,
			Actions:      actions,
		})
	})
}

func imageViewerSource(index int, language string, key imageViewerCodeKey) string {
	if index == 1 {
		itemID := "tall-trace"
		meta := "920 × 2640"
		titleKey := "TallTitle"
		w, h := 236, 292
		switch key.Specimen {
		case "wide":
			itemID = "wide-topology"
			meta = "2400 × 860"
			titleKey = "WideTitle"
			w, h = 440, 172
		case "compact":
			itemID = "compact-emblem"
			meta = "72 × 72"
			titleKey = "CompactTitle"
			w, h = 96, 96
		}
		return fmt.Sprintf(`item := imageviewer.Item{
    Origin:   imageviewer.Origin{Window: windowID, Source: "inspection-stage", Item: %q},
    Image:    bitmap,
    Title:    %q,
    Metadata: %q,
}
c.Key(item.Origin.Item)
imageviewer.Thumbnail(c, &viewerState, item, imageviewer.ThumbnailOptions{
    Width:        %d,
    Height:       %d,
    ReduceMotion: %t,
})
imageviewer.Viewer(c, &viewerState, imageviewer.Options{
    Appearance:   app,
    ReduceMotion: %t,
    HideCaption:  %t,
})`, itemID, imageViewerCopy(language, titleKey), meta, w, h, key.Reduced, key.Reduced, !key.ShowCaption)
	}

	return fmt.Sprintf(`item := imageviewer.Item{
    Origin:   imageviewer.Origin{Window: windowID, Source: "pipeline-note", Item: "latency-schematic"},
    Image:    schematicBitmap,
    Title:    %q,
    Caption:  %q,
    Metadata: "1600 × 1000",
}
c.Key("latency-schematic")
imageviewer.Thumbnail(c, &viewerState, item, imageviewer.ThumbnailOptions{
    Width:        420,
    Height:       248,
    ReduceMotion: %t,
})
imageviewer.Viewer(c, &viewerState, imageviewer.Options{
    Appearance:   app,
    ReduceMotion: %t,
    HideCaption:  %t,
    Actions: func() {
        c.Key("pin")
        button.StyleButton(c, ui.Button(c, %q), button.ButtonStyle{
            Variant: button.Quiet,
            Size:    button.Small,
        }).OnClick(pinFigure)
    },
})`, imageViewerCopy(language, "StdTitle"), imageViewerCopy(language, "StdCaption"), key.Reduced, key.Reduced, !key.ShowCaption, imageViewerCopy(language, "PinAction"))
}

func (s *State) imageViewerSections(index int) []documentSection {
	d := &s.ImageViewers.Forms[index]
	windowKey := fmt.Sprintf("form-%d", index)
	if s.Browser.ModuleStageOnly {
		d = &s.ImageViewers.Modules[index]
		windowKey = fmt.Sprintf("module-%d", index)
	}
	d.ensureSeeded()
	id := imageViewerIDs[index]

	return []documentSection{
		{ID: "usage", Title: imageViewerCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
			locale := c.Locale()
			key := imageViewerCodeKey{
				Locale:      locale,
				Specimen:    d.Specimen,
				ShowCaption: d.ShowCaption,
				Reduced:     d.Reduced,
			}
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = d.code.get(key, func() string {
					return imageViewerSource(index, locale, key)
				})
				ui.Text(c, imageViewerCopy(locale, fmt.Sprintf("Desc%d", index))).
					FontSize(theme.FontBody).LineHeight(1.6).TextColor(c.Theme().TextMuted)
			}
			app := s.Appearance
			opts := documentExampleOptions{
				ID:    id,
				Label: imageViewerCopy(locale, "Usage"),
				Code:  code,
				Preview: func() {
					renderImageViewerStage(c, index, d, app, windowKey)
				},
				Settings: func() {
					ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
						if index == 1 {
							prevOrigin, _, _ := d.specimenItem(1, locale, windowKey)
							c.Key("specimen-switcher")
							segmented.Segmented(c, &d.Specimen, []segmented.SegmentOption{
								{ID: "tall", Label: imageViewerCopy(locale, "SpecTall")},
								{ID: "wide", Label: imageViewerCopy(locale, "SpecWide")},
								{ID: "compact", Label: imageViewerCopy(locale, "SpecCompact")},
							}, segmented.SegmentedOptions{
								Label:        imageViewerCopy(locale, "SpecLabel"),
								Size:         button.Small,
								ReduceMotion: d.Reduced,
								OnChange: func(_ string) {
									d.Viewer.Invalidate(prevOrigin.Origin)
								},
							})
						}
						checkbox.Checkbox(c, &d.ShowCaption, checkbox.CheckboxOptions{Label: imageViewerCopy(locale, "ShowCaption")})
						checkbox.Checkbox(c, &d.Reduced, checkbox.CheckboxOptions{Label: imageViewerCopy(locale, "Reduced")})
					})
				},
				Feedback: func() {
					t := c.Theme()
					pal := theme.Colors(t.Dark)
					msg := imageViewerCopy(locale, "FeedbackIdle")
					active := d.OpenCount > 0 || d.ActionCount > 0
					if active {
						msg = imageViewerCopy(locale, "FeedbackStats", map[string]any{
							"target":  d.LastOpened,
							"opens":   d.OpenCount,
							"actions": d.ActionCount,
						})
					}
					col := t.TextMuted
					if active {
						col = pal.Secondary
					}
					ui.Text(c, msg).Role(ui.RoleStatus).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(col)
				},
			}
			s.documentExample(c, opts)
		}},
		{ID: "contract", Title: imageViewerCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, imageViewerCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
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
		Doc:              "docs/components/image-viewer.md",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.imageViewerSections(index) },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.imageViewerSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
