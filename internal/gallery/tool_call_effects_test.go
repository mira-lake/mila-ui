package gallery

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func galleryRegionPixels(tt *ui.Tester, left, top, right, bottom int) []byte {
	im := tt.Image()
	left = max(0, min(left, im.Rect.Dx()))
	right = max(0, min(right, im.Rect.Dx()))
	top = max(0, min(top, im.Rect.Dy()))
	bottom = max(top, min(bottom, im.Rect.Dy()))
	out := make([]byte, 0, (bottom-top)*(right-left)*4)
	for y := top; y < bottom; y++ {
		i, j := im.PixOffset(left, y), im.PixOffset(right, y)
		out = append(out, im.Pix[i:j]...)
	}
	return out
}

func TestExecutionEffectsTransitionWorkbenchUsesDefaultArcAndSettles(t *testing.T) {
	var d executionEffectsDemo
	builds := 0
	showArcRef := false
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(true))
		tok := theme.TokensFor(c.Theme())
		ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(8).Gap(12).Children(func() {
			d.render(c, nil, true)
			if showArcRef {
				ui.Box(c.Key("arc-ref-bg")).Background(tok.Surface.Base).Padding(4).Children(func() {
					spinner.Spinner(c.Key("arc-ref"), spinner.Options{
						Size:  spinner.Small,
						Color: tok.Status.Info.Mark,
						Label: "ArcRef",
					})
				})
			}
		})
	}, 780, 1200)

	// Resting page must schedule no frames on initial mount.
	if tt.FramePending() {
		t.Fatal("ToolCall-05 scheduled frames at rest on initial mount")
	}
	tt.SetLocale("en")
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("ToolCall-05 scheduled frames at rest after locale switch")
	}

	// Replay Transition transitions and verify an expanded streaming card remains open through completion.
	mustClick(t, tt, "Replay all")
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText(galleryText("en", "callEffectRunTests")) {
		t.Fatalf("Transition replay did not enter running summary: %v", tt.Texts())
	}
	if tt.HasText("callHeadEditName") {
		t.Fatal("untranslated locale key leaked into Transition workbench")
	}

	// Expand the first streaming row while running and verify PASS does not print early.
	d.transitionOpen[0] = true
	showArcRef = true
	tt.Frame()
	if !tt.HasText("$ go test -v ./tests/card ./tests/spinner") {
		t.Fatal("expanded streaming Transition row did not show updated repo test command")
	}
	refNode, ok1 := tt.AccessByRole(ui.RoleProgress, "ArcRef")
	headLabel := galleryText("en", "callCommand") + " " + galleryText("en", "callEffectRunTests") + " " + galleryText("en", "callBusy") + " " + toolCallElapsed(200*time.Millisecond)
	headRect, ok2 := tt.Find(headLabel)
	if !ok1 || !ok2 {
		t.Fatalf("missing elements for default-Arc parity check: ref=%v head=%v", ok1, ok2)
	}
	slotX := int(headRect.X+headRect.W) - 8 - 13 - 6 - 16
	slotY := int(headRect.Y + (headRect.H-16)/2)
	gotSlot := galleryRegionPixels(tt, slotX, slotY, slotX+16, slotY+16)
	wantSlot := galleryRegionPixels(tt, int(refNode.Bounds.X), int(refNode.Bounds.Y), int(refNode.Bounds.X)+16, int(refNode.Bounds.Y)+16)
	if !bytes.Equal(gotSlot, wantSlot) {
		t.Fatalf("running ToolCall-05 status slot did not match public Arc spinner at identical phase (slot=(%d,%d) ref=%v)", slotX, slotY, refNode.Bounds)
	}

	showArcRef = false
	// Let the 160 ms detail-reveal transition finish while active, then test window-inactive pause.
	tt.Advance(220 * time.Millisecond)
	// Inactivating the window during replay must pause the 100 ms replay clock with zero view rebuilds.
	tt.SetWindowActive(false)
	tt.Frame()
	buildsWhenPaused := builds
	tt.Advance(600 * time.Millisecond)
	if builds != buildsWhenPaused {
		t.Fatalf("ToolCall-05 replay clock rebuilt the view %d times while window was inactive", builds-buildsWhenPaused)
	}
	tt.SetWindowActive(true)
	tt.Frame()

	// At 1.52 s total active elapsed time (0.2s + 0.22s + 1.1s), the 2.0 s success row is still running
	// and MUST NOT show the final PASS line yet.
	tt.Advance(1100 * time.Millisecond)
	if !tt.HasText(galleryText("en", "callEffectRunTests")) {
		t.Fatal("2.0 s success scenario finished earlier than expected")
	}
	if tt.HasText("--- PASS:") {
		t.Fatal("streaming detail printed PASS line before the 2.0 s completion receipt arrived")
	}

	// Let all staggered rows finish (remaining 1.0s + 680ms handoff).
	tt.Advance(2400 * time.Millisecond)
	if !d.transitionOpen[0] {
		t.Fatal("Transition completion closed an expanded card")
	}
	if !tt.HasText("--- PASS:") {
		t.Fatal("PASS line did not appear when the 2.0 s completion receipt arrived")
	}
	if !tt.HasText(galleryText("en", "callEffectTestsPassed")) {
		t.Fatalf("Transition success row did not reach settled summary: %v", tt.Texts())
	}
	if tt.FramePending() {
		t.Fatal("ToolCall-05 Transition workbench did not settle with zero pending frames after replay")
	}

	// Toggle ActivityMarkerOnly and replay again to confirm clean settle.
	mustClick(t, tt, "Marker only (ActivityMarkerOnly)")
	if !d.markerOnly {
		t.Fatal("marker-only checkbox did not toggle")
	}
	mustClick(t, tt, "Replay all")
	tt.Advance(3600 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("ToolCall-05 Transition workbench did not settle after marker-only replay")
	}
}

func TestSpinnerDotMatrixSectionRestsStaticUntilToggled(t *testing.T) {
	s := New()
	s.locale = "en"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(12).Children(func() {
			for _, sec := range s.spinnerSections() {
				if sec.ID == "dot-matrix" {
					sec.Body(c, 680)
				}
			}
		})
	}, 720, 420)
	tt.SetLocale("en")
	tt.Frame()

	// Retained DotMatrix showcase must schedule zero frames until explicitly played.
	if tt.FramePending() {
		t.Fatal("Spinner-01 dot-matrix section scheduled frames at rest before preview motion was enabled")
	}
	still := bytes.Clone(tt.Image().Pix)
	tt.Advance(400 * time.Millisecond)
	if tt.FramePending() || !bytes.Equal(still, tt.Image().Pix) {
		t.Fatal("Spinner-01 dot-matrix section animated without explicit opt-in")
	}

	mustClick(t, tt, galleryText("en", "spinnerDotMatrixPlay"))
	if !s.Spinner.dotMatrixPlaying || !tt.FramePending() {
		t.Fatalf("enabling DotMatrix preview motion did not start paint animation (playing=%v pending=%v)", s.Spinner.dotMatrixPlaying, tt.FramePending())
	}
}
