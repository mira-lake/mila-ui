package gallery

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func galleryRegionsMatchArc(a, b []byte, maxChannelDiff int, maxDiffPixels int) (ok bool, diffPixels, maxDiff int) {
	if len(a) == 0 || len(a) != len(b) || len(a)%4 != 0 {
		return false, 0, 0
	}
	nonUniform := false
	for i := 0; i < len(a); i += 4 {
		if i > 0 && !nonUniform && (a[i] != a[0] || a[i+1] != a[1] || a[i+2] != a[2] || a[i+3] != a[3]) {
			nonUniform = true
		}
		pxDiff := 0
		for k := 0; k < 4; k++ {
			d := absDiffUint8(a[i+k], b[i+k])
			if d > pxDiff {
				pxDiff = d
			}
		}
		if pxDiff > 0 {
			diffPixels++
			if pxDiff > maxDiff {
				maxDiff = pxDiff
			}
		}
	}
	return nonUniform && maxDiff <= maxChannelDiff && diffPixels <= maxDiffPixels, diffPixels, maxDiff
}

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

func TestExecutionEffectsHandoffWorkbenchUsesDefaultArcAndSettles(t *testing.T) {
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
				// Paint the default spinner on the same background as the open card.
				ui.Box(c.Key("arc-ref-bg")).Background(tok.Surface.Base).Padding(4).Children(func() {
					spinner.Spinner(c.Key("arc-ref"), spinner.Options{
						Size:  spinner.Small,
						Color: tok.Status.Info.Mark,
						Label: "ArcRef",
					})
				})
			}
		})
	}, 780, 1800)

	// Resting page must schedule no frames on initial mount.
	if tt.FramePending() {
		t.Fatal("ToolCall-06 scheduled frames at rest on initial mount")
	}
	tt.SetLocale("en")
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("ToolCall-06 scheduled frames at rest after locale switch")
	}

	// Replay handoff transitions and verify an expanded streaming card remains open through completion.
	mustClick(t, tt, "Replay all")
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText(galleryText("en", "callEffectRunTests")) {
		t.Fatalf("handoff replay did not enter running summary: %v", tt.Texts())
	}
	if tt.HasText("callHeadEditName") {
		t.Fatal("untranslated locale key leaked into handoff workbench")
	}

	// Expand the first streaming row while running and verify PASS does not print early.
	d.handoffOpen[0] = true
	showArcRef = true
	tt.Frame()
	if !tt.HasText("$ go test -v ./tests/card ./tests/spinner") {
		t.Fatal("expanded streaming handoff row did not show updated repo test command")
	}
	// Compare the running slot with the default spinner at the same animation phase.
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
	// Identical Arc polylines at shifted screen coordinates can differ slightly on
	// antialiased edges from float32 vertex rounding while staying visually identical.
	if ok, diffPx, maxDiff := galleryRegionsMatchArc(gotSlot, wantSlot, 8, 16); !ok {
		t.Fatalf("running ToolCall-06 status slot did not match public Arc spinner at identical phase (slot=(%d,%d) ref=%v diffPx=%d maxDiff=%d)", slotX, slotY, refNode.Bounds, diffPx, maxDiff)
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
		t.Fatalf("ToolCall-06 replay clock rebuilt the view %d times while window was inactive", builds-buildsWhenPaused)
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
	if !d.handoffOpen[0] {
		t.Fatal("handoff completion closed an expanded card")
	}
	if !tt.HasText("--- PASS:") {
		t.Fatal("PASS line did not appear when the 2.0 s completion receipt arrived")
	}
	if !tt.HasText(galleryText("en", "callEffectTestsPassed")) {
		t.Fatalf("handoff success row did not reach settled summary: %v", tt.Texts())
	}
	if tt.FramePending() {
		t.Fatal("ToolCall-06 handoff workbench did not settle with zero pending frames after replay")
	}

	// Toggle ActivityMarkerOnly and replay again to confirm clean settle.
	mustClick(t, tt, "Marker only (ActivityMarkerOnly)")
	if !d.markerOnly {
		t.Fatal("marker-only checkbox did not toggle")
	}
	mustClick(t, tt, "Replay all")
	tt.Advance(3600 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("ToolCall-06 handoff workbench did not settle after marker-only replay")
	}
}

func TestExecutionEffectsSemanticIconsRunStopAndHover(t *testing.T) {
	// Ensure the ToolCall-06 workbench covers every registered animated recipe plus a static fallback.
	animatedCount := 0
	for _, row := range semanticIconRows {
		if _, ok := icons.AnimatedFor(row.icon()); ok {
			animatedCount++
		}
	}
	if animatedCount != len(icons.AnimatedNames()) {
		t.Fatalf("semanticIconRows covers %d animated icons, want all %d registered recipes", animatedCount, len(icons.AnimatedNames()))
	}

	var d executionEffectsDemo
	var prefs toolCallIconSettings
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		tok := theme.TokensFor(c.Theme())
		ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(8).Children(func() {
			d.render(c, &prefs, true)
		})
	}, 780, 1800)

	tt.SetLocale("en")
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("semantic icons workbench scheduled frames at rest")
	}

	// Run all 14 rows (13 animated + 1 static fallback) and verify frames advance.
	mustClick(t, tt, galleryText("en", "callEffectIconsRunAll"))
	if !tt.FramePending() {
		t.Fatal("clicking Run all icons did not schedule animation frames")
	}
	tt.Advance(450 * time.Millisecond)
	if !tt.HasText(galleryText("en", "callEffectIconsStopAll")) {
		t.Fatal("toggle button did not switch to Stop all while icons are running")
	}

	// Toggle running icon accent checkbox and verify it syncs into ToolCall-07 preferences.
	mustClick(t, tt, galleryText("en", "callIconBusyAccentTitle"))
	if !prefs.busyIconAccentEnabled() {
		t.Fatal("ToolCall-06 busy-icon-accent checkbox did not sync to toolCallIconSettings")
	}
	mustClick(t, tt, galleryText("en", "callIconBusyAccentTitle"))
	if prefs.busyIconAccentEnabled() {
		t.Fatal("ToolCall-06 busy-icon-accent checkbox did not toggle back off")
	}

	// Stop all rows and verify every icon + completion handoff settles cleanly to 0 pending frames.
	mustClick(t, tt, galleryText("en", "callEffectIconsStopAll"))
	tt.Advance(900 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("semantic icons workbench still had pending frames after Stop all settled")
	}

	// Hover a resting semantic icon row: one-shot micro-motion plays and stops cleanly.
	rowLabel := galleryText("en", "callEffectIconSyncName") + " " + galleryText("en", "callEffectIconSyncSummary") + " " + galleryText("en", "callDone")
	rowRect, ok := tt.Find(rowLabel)
	if !ok {
		t.Fatalf("missing semantic icon row %q", rowLabel)
	}
	tt.Move(rowRect.X+rowRect.W/2, rowRect.Y+rowRect.H/2)
	if !tt.FramePending() {
		t.Fatal("hovering resting Sync workspace row did not trigger one-shot icon pulse")
	}
	tt.Advance(600 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("hovering Sync workspace row kept scheduling frames after one-shot pulse ended")
	}

	// Verify Chinese locale renders cleanly without leaking untranslated keys.
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText(galleryText("zh-Hans", "callEffectIconGroup")) {
		t.Fatal("Chinese locale missing semantic tool icons group heading")
	}
}

func TestToolCall02RunningReplayRespectsBusyIconAccent(t *testing.T) {
	iconSlice := func(tt *ui.Tester) []byte {
		img := tt.Image()
		// Leading 14-DIP icon sits at Padding(12) + header PaddingStart(10).
		x0, y0, x1, y1 := 14, 14, 42, 46
		var buf []byte
		for y := max(0, y0); y < min(img.Bounds().Max.Y, y1); y++ {
			i := img.PixOffset(max(0, x0), y)
			j := img.PixOffset(min(img.Bounds().Max.X, x1), y)
			buf = append(buf, img.Pix[i:j]...)
		}
		return buf
	}

	initPrefs := func(prefs *toolCallIconSettings, accent bool) {
		prefs.ensureInit()
		for i := range prefs.tones {
			prefs.tones[i] = card.ToolIconExecute
		}
		prefs.busyIconAccent = accent
	}

	renderRunning := func(t *testing.T, accent bool, draw func(c *ui.Context, prefs *toolCallIconSettings, frame toolReplayFrame)) []byte {
		t.Helper()
		var prefs toolCallIconSettings
		initPrefs(&prefs, accent)
		var clock stageClock
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			tok := theme.TokensFor(c.Theme())
			frame := clock.toolFrame(c, true)
			ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(12).Children(func() {
				draw(c, &prefs, frame)
			})
		}, 540, 120)
		tt.SetLocale("en")
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("expected running ToolCall-02 card to be in Busy state")
		}
		return iconSlice(tt)
	}

	t.Run("commandOutputReplay", func(t *testing.T) {
		render := func(accent bool) []byte {
			r := commandOutputReplay{restart: true}
			return renderRunning(t, accent, func(c *ui.Context, prefs *toolCallIconSettings, frame toolReplayFrame) {
				r.render(c, 92, prefs, frame)
			})
		}
		if bytes.Equal(render(false), render(true)) {
			t.Fatal("commandOutputReplay running icon did not respond to BusyIconAccent")
		}
	})

	t.Run("summaryReplay", func(t *testing.T) {
		render := func(accent bool) []byte {
			r := summaryReplay{restart: true}
			return renderRunning(t, accent, func(c *ui.Context, prefs *toolCallIconSettings, frame toolReplayFrame) {
				r.render(c, 92, prefs, frame)
			})
		}
		if bytes.Equal(render(false), render(true)) {
			t.Fatal("summaryReplay running icon did not respond to BusyIconAccent")
		}
	})

	t.Run("recapReplay", func(t *testing.T) {
		recapMat := inventoryMaterials["callHeadRecap"]
		render := func(accent bool) []byte {
			r := recapReplay{event: recapMat.Event, session: recapMat.Session, restart: true}
			return renderRunning(t, accent, func(c *ui.Context, prefs *toolCallIconSettings, frame toolReplayFrame) {
				r.render(c, 92, recapMat, prefs, frame)
			})
		}
		if bytes.Equal(render(false), render(true)) {
			t.Fatal("recapReplay running icon did not respond to BusyIconAccent")
		}
	})

	t.Run("inventoryRunningMaterial", func(t *testing.T) {
		orig := inventoryMaterials["callTraceRead"]
		runningMat := orig
		runningMat.Status = "running"
		inventoryMaterials["callTraceRead"] = runningMat
		defer func() { inventoryMaterials["callTraceRead"] = orig }()

		var head recordedToolHead
		found := false
		for _, h := range recordedToolHeads {
			if h.key == "callTraceRead" {
				head = h
				found = true
				break
			}
		}
		if !found {
			t.Fatal("missing callTraceRead recordedToolHead")
		}
		render := func(accent bool) []byte {
			var demo toolCallDemo
			initPrefs(&demo.iconSettings, accent)
			var clock stageClock
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				tok := theme.TokensFor(c.Theme())
				frame := clock.toolFrame(c, true)
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(12).Children(func() {
					demo.renderMaterial(c, head, 92, true, frame)
				})
			}, 540, 120)
			tt.SetLocale("en")
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("expected generic inventory Read card to be in Busy state")
			}
			return iconSlice(tt)
		}
		if bytes.Equal(render(false), render(true)) {
			t.Fatal("generic ToolCall-02 inventory running card did not respond to BusyIconAccent")
		}
	})
}
