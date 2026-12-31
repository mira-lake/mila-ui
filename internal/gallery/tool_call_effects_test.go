package gallery

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/toolcall"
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
	showArcRef := ui.NewSignal(false)
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		builds++
		c.SetTheme(theme.Theme(true))
		tok := theme.TokensOf().Peek()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(8), s.Gap(12)).Children(func() {
			d.render(nil, true)
			ui.Show(showArcRef, func() {
				// Anchor to the viewport so text reflow above the reference
				// cannot offset the Arc by a fraction of a pixel.
				ui.Box().Key("arc-ref-bg").Style(
					s.Position(s.Absolute), s.Bottom(0), s.Padding(4),
					tok.RunningFrameStyle(tok.Surface.Base),
				).Children(func() {
					spinner.Spinner(spinner.Options{
						Size:  spinner.Small,
						Color: func() s.Color { return tok.Status.Info.Mark },
						Label: prop.Str("ArcRef"),
					})
				})
			})
		})
	}, 780, 1800)

	// Settle the first in-view notification and inspect the resting page.
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("ToolCall-06 scheduled frames at rest on initial mount")
	}
	tt.SetLocale("en")
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("ToolCall-06 scheduled frames at rest after locale switch")
	}

	// Replay handoff transitions and verify an expanded streaming card remains open through completion.
	mustClick(t, tt, galleryText("en", "callEffectReplayAll"))
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText(galleryText("en", "callEffectRunTests")) {
		t.Fatalf("handoff replay did not enter running summary: %v", tt.Texts())
	}
	if tt.HasText("callHeadEditName") {
		t.Fatal("untranslated locale key leaked into handoff workbench")
	}

	// Expand the first streaming row while running and verify PASS does not print early.
	d.handoffOpen[0].Set(true)
	showArcRef.Set(true)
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
	slotX := galleryPixel(headRect.X+headRect.W) - 8 - 13 - 6 - 16
	slotY := galleryPixel(headRect.Y + (headRect.H-16)/2)
	gotSlot := galleryRegionPixels(tt, slotX, slotY, slotX+16, slotY+16)
	refX, refY := galleryPixel(refNode.Bounds.X), galleryPixel(refNode.Bounds.Y)
	wantSlot := galleryRegionPixels(tt, refX, refY, refX+16, refY+16)
	// Identical Arc polylines at shifted screen coordinates can differ slightly on
	// antialiased edges from float32 vertex rounding while staying visually identical.
	if ok, diffPx, maxDiff := galleryRegionsMatchArc(gotSlot, wantSlot, 8, 16); !ok {
		t.Fatalf("running ToolCall-06 status slot did not match public Arc spinner at identical phase (slot=(%d,%d) ref=%v diffPx=%d maxDiff=%d)", slotX, slotY, refNode.Bounds, diffPx, maxDiff)
	}

	showArcRef.Set(false)
	// Let the 160 ms detail-reveal transition finish while active, then test window-inactive pause.
	tt.Advance(220 * time.Millisecond)
	// Inactivating the window during replay must pause the 100 ms replay clock with zero view rebuilds.
	tt.SetWindowActive(false)
	tt.Frame()
	buildsWhenPaused := builds
	tt.Advance(600 * time.Millisecond)
	if builds != buildsWhenPaused || tt.Timers() != 0 {
		t.Fatalf("ToolCall-06 replay clock rebuilt the view %d times while window was inactive", builds-buildsWhenPaused)
	}
	tt.SetWindowHidden(true)
	tt.SetWindowHidden(false)
	tt.Advance(3 * time.Second)
	if builds != buildsWhenPaused || tt.Timers() != 0 {
		t.Fatal("showing the inactive window resumed the handoff clock")
	}
	tt.SetWindowActive(true)
	tt.Frame()
	if !tt.HasText(galleryText("en", "callEffectRunTests")) || tt.HasText("--- PASS:") {
		t.Fatal("time spent visible without focus advanced the handoff")
	}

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
	if !d.handoffOpen[0].Peek() {
		t.Fatal("handoff completion closed an expanded card")
	}
	if !tt.HasText("--- PASS:") {
		t.Fatal("PASS line did not appear when the 2.0 s completion receipt arrived")
	}
	if !tt.HasText(galleryText("en", "callEffectTestsPassed")) {
		t.Fatalf("handoff success row did not reach settled summary: %v", tt.Texts())
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("ToolCall-06 handoff workbench did not settle with zero pending frames after replay")
	}

	// Toggle ActivityMarkerOnly and replay again to confirm clean settle.
	mustClick(t, tt, "Marker only (ActivityMarkerOnly)")
	if !d.markerOnly.Peek() {
		t.Fatal("marker-only checkbox did not toggle")
	}
	mustClick(t, tt, galleryText("en", "callEffectReplayAll"))
	tt.Advance(3600 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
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
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		tok := theme.TokensOf().Peek()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(8)).Children(func() {
			d.render(&prefs, true)
		})
	}, 780, 1800)

	tt.SetLocale("en")
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("semantic icons workbench scheduled frames at rest")
	}

	// Run all 14 rows (13 animated + 1 static fallback) and verify frames advance.
	mustClick(t, tt, galleryText("en", "callEffectIconsRunAll"))
	if !tt.FrameRequested() && tt.Timers() == 0 {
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
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("semantic icons workbench still had pending frames after Stop all settled")
	}

	// Hover a resting semantic icon row: one-shot micro-motion plays and stops cleanly.
	rowLabel := galleryText("en", "callEffectIconSyncName") + " " + galleryText("en", "callEffectIconSyncSummary") + " " + galleryText("en", "callDone")
	rowRect, ok := tt.Find(rowLabel)
	if !ok {
		t.Fatalf("missing semantic icon row %q", rowLabel)
	}
	tt.MoveTo(ui.Point{X: rowRect.X + rowRect.W/2, Y: rowRect.Y + rowRect.H/2})
	if !tt.FrameRequested() && tt.Timers() == 0 {
		t.Fatal("hovering resting Sync workspace row did not trigger one-shot icon pulse")
	}
	tt.Advance(600 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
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
			prefs.tones[i].Set(uint8(toolcall.IconExecute))
		}
		prefs.busyIconAccent.Set(accent)
	}

	renderRunning := func(t *testing.T, accent bool, draw func(prefs *toolCallIconSettings, frame toolReplayFrame)) []byte {
		t.Helper()
		var prefs toolCallIconSettings
		initPrefs(&prefs, accent)
		var clock toolReplayClock
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(theme.Theme(true))
			tok := theme.TokensOf().Peek()
			frame := clock.toolFrame(true)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(12)).Children(func() {
				draw(&prefs, frame)
			})
		}, 540, 120)
		tt.SetLocale("en")
		tt.Frame()
		if !tt.FrameRequested() && tt.Timers() == 0 {
			t.Fatal("expected running ToolCall-02 card to be in Busy state")
		}
		return iconSlice(tt)
	}

	t.Run("commandOutputReplay", func(t *testing.T) {
		render := func(accent bool) []byte {
			r := commandOutputReplay{restart: true}
			return renderRunning(t, accent, func(prefs *toolCallIconSettings, frame toolReplayFrame) {
				r.render(92, prefs, frame)
			})
		}
		if bytes.Equal(render(false), render(true)) {
			t.Fatal("commandOutputReplay running icon did not respond to BusyIconAccent")
		}
	})

	t.Run("summaryReplay", func(t *testing.T) {
		render := func(accent bool) []byte {
			r := summaryReplay{restart: true}
			return renderRunning(t, accent, func(prefs *toolCallIconSettings, frame toolReplayFrame) {
				r.render(92, prefs, frame)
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
			return renderRunning(t, accent, func(prefs *toolCallIconSettings, frame toolReplayFrame) {
				r.render(92, recapMat, prefs, frame)
			})
		}
		if bytes.Equal(render(false), render(true)) {
			t.Fatal("recapReplay running icon did not respond to BusyIconAccent")
		}
	})

	t.Run("inventoryRunningMaterial", func(t *testing.T) {
		runningMat := inventoryMaterials["callTraceRead"]
		runningMat.Status = "running"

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
			var clock toolReplayClock
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(true))
				tok := theme.TokensOf().Peek()
				frame := clock.toolFrame(true)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(12)).Children(func() {
					demo.renderRecord(head, runningMat, 92, true, frame)
				})
			}, 540, 120)
			tt.SetLocale("en")
			tt.Frame()
			if !tt.FrameRequested() && tt.Timers() == 0 {
				t.Fatal("expected generic inventory Read card to be in Busy state")
			}
			return iconSlice(tt)
		}
		if bytes.Equal(render(false), render(true)) {
			t.Fatal("generic ToolCall-02 inventory running card did not respond to BusyIconAccent")
		}
	})
}

func TestToolCallVisibleInteractivePlaybackKeepsOwnTime(t *testing.T) {
	var effects executionEffectsDemo
	var interactive toolReplayClock
	command := commandOutputReplay{restart: true}
	tt := newGalleryTester(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			command.render(92, nil, interactive.toolFrame(true))
			effects.render(nil, true)
		})
	}, 780, 1900)
	tt.SetLocale("en")
	mustClick(t, tt, galleryText("en", "callEffectReplayAll"))
	tt.Advance(200 * time.Millisecond)
	tt.SetWindowActive(false)
	tt.SetWindowHidden(true)
	applied := command.applied
	tt.Advance(15 * time.Second)
	if command.applied != applied || tt.Timers() != 0 {
		t.Fatal("a hidden replay advanced or kept a timer")
	}
	tt.SetWindowHidden(false)
	tt.Advance(3 * time.Second)
	if command.applied <= applied || command.applied == len(commandStream.Deltas) {
		t.Fatal("visible interactive playback lost its own recorded interval")
	}
	tt.SetWindowActive(true)
	if !tt.HasText(galleryText("en", "callEffectRunTests")) {
		t.Fatal("interactive playback advanced the paused handoff")
	}
	tt.Advance(15 * time.Second)
	if !tt.HasText(galleryText("en", "callEffectTestsPassed")) || command.applied != len(commandStream.Deltas) || tt.Timers() != 0 {
		t.Fatal("independent replays did not finish and settle")
	}
}

func TestExecutionEffectsReplayButtonScopedInsideTransitionsGroup(t *testing.T) {
	for _, tc := range []struct {
		name   string
		locale string
		width  float32
	}{
		{"en-wide", "en", 780},
		{"zh-wide", "zh-Hans", 780},
		{"en-narrow", "en", 390},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d executionEffectsDemo
			var prefs toolCallIconSettings
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(true))
				tok := theme.TokensOf().Peek()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(8)).Children(func() {
					d.render(&prefs, true)
				})
			}, tc.width, 1900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Frame()

			text := func(key string) string { return galleryText(tc.locale, key) }
			groupHead, ok := tt.AccessByRole(ui.RoleDisclosure, text("callEffectTransitionGroup"))
			if !ok || !groupHead.Expanded {
				t.Fatalf("missing expanded transition group header: ok=%v expanded=%v", ok, groupHead.Expanded)
			}
			replayBtn, ok := tt.AccessByRole(ui.RoleButton, text("callEffectReplayAll"))
			if !ok {
				t.Fatalf("missing transition replay button %q", text("callEffectReplayAll"))
			}
			markerBox, ok := tt.AccessByRole(ui.RoleCheckBox, text("callEffectMarkerOnly"))
			if !ok {
				t.Fatalf("missing marker-only checkbox")
			}
			firstRow, ok := tt.Find(text("callEffectTestsPassed"))
			if !ok {
				t.Fatalf("missing first transition row")
			}

			// Replay sits inside the transition group below its header and above its rows.
			if replayBtn.Bounds.Y < groupHead.Bounds.Y+groupHead.Bounds.H-1 {
				t.Fatalf("replay button sits above transition group header: replay=%+v header=%+v", replayBtn.Bounds, groupHead.Bounds)
			}
			if replayBtn.Bounds.Y+replayBtn.Bounds.H > firstRow.Y+1 {
				t.Fatalf("replay button does not precede transition rows: replay=%+v firstRow=%+v", replayBtn.Bounds, firstRow)
			}
			if replayBtn.Bounds.X < 0 || replayBtn.Bounds.X+replayBtn.Bounds.W > tc.width+1 {
				t.Fatalf("replay button clipped at width %.0f: %+v", tc.width, replayBtn.Bounds)
			}
			if tc.width >= 780 && replayBtn.Bounds.X <= markerBox.Bounds.X+markerBox.Bounds.W {
				t.Fatalf("expected replay button at right edge on wide layout: replay=%+v marker=%+v", replayBtn.Bounds, markerBox.Bounds)
			}

			// Clicking Replay triggers only the transition rows, not the top execution effects.
			tt.ClickAt(replayBtn.Bounds.Center())
			tt.Advance(200 * time.Millisecond)
			if !tt.HasText(text("callEffectRunTests")) || d.active != "" {
				t.Fatalf("transition replay had wrong scope: active=%q texts=%v", d.active, tt.Texts())
			}
			tt.Advance(3 * time.Second)

			// Folding the transition group hides its replay button while top row play controls stay visible.
			tt.ClickAt(ui.Point{X: groupHead.Bounds.X + 18, Y: groupHead.Bounds.Y + groupHead.Bounds.H/2})
			if _, stillVisible := tt.AccessByRole(ui.RoleButton, text("callEffectReplayAll")); stillVisible {
				t.Fatal("folding transition group left its replay button visible")
			}
		})
	}
}

func (s *toolCallIconSettings) busyIconAccentEnabled() bool { return ui.Untrack(s.readBusyAccent) }

func TestExecutionEffectsFailedReplayGroup(t *testing.T) {
	var d executionEffectsDemo
	var mark s.Color
	tt := newGalleryTester(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		mark = theme.TokensOf().Peek().Status.Danger.Mark
		d.render(nil, true)
	}, 780, 1800)
	tt.SetLocale("en")
	text := func(k string) string { return galleryText("en", k) }
	mustClick(t, tt, galleryText("en", "callEffectReplayRow", map[string]any{"name": text("callCommand") + " handoff-failed"}))
	tt.Advance(1700 * time.Millisecond)
	head, ok := tt.AccessByRole(ui.RoleDisclosure, text("callEffectTransitionGroup"))
	if !ok {
		t.Fatal("missing transition group")
	}
	b := head.Bounds
	pixels := galleryRegionPixels(tt, int(b.X+b.W)-60, int(b.Y), int(b.X+b.W), int(b.Y+b.H))
	if !bytes.Contains(pixels, bytes.Repeat([]byte{mark.R, mark.G, mark.B, mark.A}, 3)) {
		t.Fatal("missing failure marker after replay")
	}
}
