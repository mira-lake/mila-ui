package gallery

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

const maxPreviewInkImbalance = 48

func absDiffUint8(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func previewInkGaps(im *image.RGBA, r ui.Rect, bg color.RGBA) (left, right float32, ok bool) {
	x0 := max(0, int(math.Ceil(float64(r.X)))+1)
	x1 := min(im.Bounds().Dx()-1, int(math.Floor(float64(r.X+r.W)))-1)
	y0 := max(58, int(math.Ceil(float64(r.Y)))+1)
	y1 := min(im.Bounds().Dy()-1, int(math.Floor(float64(r.Y+r.H)))-1)
	if x1-x0 < 80 || y1-y0 < 20 || r.Y+r.H/2 > float32(im.Bounds().Dy()) {
		return 0, 0, false
	}
	minX, maxX := x1+1, x0-1
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			px := im.RGBAAt(x, y)
			if absDiffUint8(px.R, bg.R) > 8 || absDiffUint8(px.G, bg.G) > 8 || absDiffUint8(px.B, bg.B) > 8 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
			}
		}
	}
	if maxX < minX {
		return 0, 0, false
	}
	return float32(minX) - r.X, r.X + r.W - float32(maxX), true
}

// galleryPreviewCenteringAllowlist lists forms whose rendered preview is
// semantically directional (for example user-authored chat bubbles that align
// to the trailing edge of a conversation lane) rather than horizontally centered.
var galleryPreviewCenteringAllowlist = map[string]string{
	"SpeechBubble-01": "user message bubble aligns to trailing edge of conversation lane",
	"SpeechBubble-03": "long user message bubble aligns to trailing edge of conversation lane",
}

func TestGalleryAllPreviewsHorizontallyCentered(t *testing.T) {
	type offCenterHit struct {
		code, module, stageID string
		customSection         bool
		stageW, contentW      float32
		leftGap, rightGap     float32
		asym                  float32
	}
	var hits []offCenterHit
	checkedStages := 0
	checkedPages := 0

	s := New()
	defer s.Close()
	defer func() { s.Browser.documentStageProbe = nil }()
	s.ComponentsOnly = true
	tt := newGalleryTester(t, s.View, 1920, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	for _, entry := range Catalog() {
		if entry.Legacy || entry.NavigationGroup == "" || entry.NavigationModule == "" {
			continue
		}
		if _, allowed := galleryPreviewCenteringAllowlist[entry.Code]; allowed {
			continue
		}
		checkedPages++
		var stages map[string]ui.Element
		var secBoxes map[string]ui.Element
		s.Browser.documentStageProbe = func(id string, box ui.Element) {
			if strings.HasPrefix(id, "section:") {
				if secBoxes == nil {
					secBoxes = map[string]ui.Element{}
				}
				secBoxes[strings.TrimPrefix(id, "section:")] = box
			} else {
				if stages == nil {
					stages = map[string]ui.Element{}
				}
				stages[id] = box
			}
		}
		s.RestoreBrowserLocation("#components/" + entry.Code)
		tt.Frame()
		tt.Frame()
		// Drain transient initial programmatic ScrollTo overlay scrollbar flashes before measuring ink bounds.
		tt.Advance(time.Second)
		im := tt.Image()
		bg := im.RGBAAt(400, 120)

		analyze := func(stageID string, r ui.Rect, custom bool) {
			leftGap, rightGap, ok := previewInkGaps(im, r, bg)
			if !ok {
				return
			}
			checkedStages++
			asym := rightGap - leftGap
			if math.Abs(float64(asym)) > maxPreviewInkImbalance {
				hits = append(hits, offCenterHit{
					code: entry.Code, module: entry.NavigationModule, stageID: stageID,
					customSection: custom,
					stageW:        r.W, contentW: r.W - leftGap - rightGap,
					leftGap: leftGap, rightGap: rightGap, asym: asym,
				})
			}
		}

		if len(stages) > 0 {
			for id, box := range stages {
				analyze(id, box.Bounds(), false)
			}
		} else {
			for id, box := range secBoxes {
				if id == "contract" || id == "api" || id == "usage" || id == "composition" {
					continue
				}
				analyze(id, box.Bounds(), true)
			}
		}
	}

	if checkedPages == 0 || checkedStages == 0 {
		t.Fatalf("centering audit did not inspect pages/stages: pages=%d stages=%d", checkedPages, checkedStages)
	}
	if len(hits) == 0 {
		return
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].module != hits[j].module {
			return hits[i].module < hits[j].module
		}
		if hits[i].code != hits[j].code {
			return hits[i].code < hits[j].code
		}
		return hits[i].stageID < hits[j].stageID
	})
	var b strings.Builder
	fmt.Fprintf(&b, "found %d off-center preview stages across %d pages (%d stages checked):\n", len(hits), checkedPages, checkedStages)
	for _, h := range hits {
		tag := "docEx"
		if h.customSection {
			tag = "CUSTOM"
		}
		fmt.Fprintf(&b, "  [%s] %-12s %-24s stage=%-28s W=%.0f content=%.0f L=%.0f R=%.0f asym=%+.0f\n",
			tag, h.module, h.code, h.stageID, h.stageW, h.contentW, h.leftGap, h.rightGap, h.asym)
	}
	t.Fatal(b.String())
}
