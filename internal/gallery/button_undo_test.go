package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"image/color"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestUndoButtonGalleryFormsAndReceipts(t *testing.T) {
	for _, id := range []string{"button-undo-icon", "button-undo-text", "button-undo-row"} {
		for _, locale := range []string{"zh-Hans", "en"} {
			for _, width := range []int{390, 1440} {
				for _, dark := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/%s/%d/%v", id, locale, width, dark), func(t *testing.T) {
						s := New()
						t.Cleanup(s.Close)
						s.ComponentsOnly, s.Dark = true, dark
						s.RestoreBrowserLocation("#components/" + id)
						tt := newGalleryTester(t, s.View, float32(width), 844)
						tt.SetLocale(locale)
						label := galleryText(locale, "undoArchive")
						minTarget := float32(36)
						if id == "button-undo-row" {
							minTarget = 28
						}
						a, ok := tt.AccessByRole(ui.RoleButton, label)
						if !ok || a.Bounds.W < minTarget || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width) || a.Bounds.Y+a.Bounds.H > 844 {
							t.Fatalf("first example is not usable: %+v", a)
						}
						mustClick(t, tt, label)
						mustClick(t, tt, galleryText(locale, "undoCancel"))
						d := buttonExampleState(&s.ButtonFamily.Examples, id)
						if d.Undo.Phase() != button.UndoIdle || d.UndoTicket != 0 {
							t.Fatal("undo failed")
						}
						mustClick(t, tt, label)
						tt.MoveTo(ui.Point{X: 0, Y: 0})
						tt.Advance(1250 * time.Millisecond)
						if dir := os.Getenv("MILA_UNDO_EVIDENCE"); dir != "" {
							name := fmt.Sprintf("%s-%s-%d-dark%v.png", id, locale, width, dark)
							saveNativeEvidence(t, tt, dir, name)
						}
						tt.Advance(1250 * time.Millisecond)
						if d.Undo.Phase() != button.UndoCommitting {
							t.Fatal("full reservoir did not submit")
						}
						tt.Advance(400 * time.Millisecond)
						if d.Undo.Phase() != button.UndoSucceeded || d.Undo.Settled() {
							t.Fatal("receipt did not show success feedback")
						}
						tt.Advance(900 * time.Millisecond)
						if !d.Undo.Settled() {
							t.Fatal("success did not settle")
						}
						if id == "button-undo-row" {
							if _, exists := tt.AccessByRole(ui.RoleButton, galleryText(locale, "undoArchived")); exists {
								t.Fatal("completed row did not collapse")
							}
						}
						mustClick(t, tt, galleryText(locale, "undoReset"))
						d.UndoFail.Set(true)
						d.UndoFast.Set(true)
						tt.Frame()
						tt.Advance(300 * time.Millisecond)
						mustClick(t, tt, label)
						tt.Advance(2400 * time.Millisecond)
						if d.Undo.Phase() != button.UndoFailed || d.Undo.Settled() {
							t.Fatal("simulated failure claimed success")
						}
						mustClick(t, tt, galleryText(locale, "undoFailed"))
						if d.Undo.Phase() != button.UndoPending {
							t.Fatal("failed example is not retryable")
						}
						if buttonExampleState(&s.ButtonFamily.Previews, id).Undo.Phase() != button.UndoIdle {
							t.Fatal("document state leaked into directory preview")
						}
					})
				}
			}
		}
	}
}

func TestReversibleActionRowHoverFocusAndProportions(t *testing.T) {
	shotDir := os.Getenv("MILA_HOLD_SHOTS")
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%t", mode, highContrast), func(t *testing.T) {
				s := New()
				t.Cleanup(s.Close)
				s.ComponentsOnly = true
				s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast}))
				s.RestoreBrowserLocation("#components/ReversibleAction-01")
				tt := newGalleryTester(t, s.View, 1280, 844)
				tt.SetLocale("zh-Hans")
				tok := s.Appearance.Tokens()

				label := galleryText("zh-Hans", "undoArchive")
				btn, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok {
					t.Fatalf("missing archive button %q", label)
				}
				r := btn.Bounds
				if r.W != 28 || r.H != 28 {
					t.Fatalf("archive button bounds = %.0fx%.0f, want 28x28", r.W, r.H)
				}
				// Verify vertical centering inside the 44 DIP archive row by locating
				// the row's top and bottom borders around the button's horizontal span.
				idleImg := cloneRGBA(tt.Image())
				if shotDir != "" && !highContrast {
					saveNativeEvidence(t, tt, shotDir, fmt.Sprintf("undo-row-%s-idle.png", mode))
				}
				// Sample canvas color well above the row to locate exact row top/bottom edges.
				canvasPx := idleImg.RGBAAt(int(r.X+r.W/2), int(r.Y)-24)
				rowTop, rowBot := -1, -1
				probeX := int(r.X) - 20
				for y := int(r.Y) - 16; y <= int(r.Y); y++ {
					if idleImg.RGBAAt(probeX, y) != canvasPx {
						rowTop = y
						break
					}
				}
				for y := int(r.Y+r.H) + 16; y >= int(r.Y+r.H); y-- {
					if idleImg.RGBAAt(probeX, y) != canvasPx {
						rowBot = y
						break
					}
				}
				rowH := rowBot - rowTop + 1
				if rowH < 43 || rowH > 45 {
					t.Fatalf("archive row rendered height = %d (y=%d..%d), want 44", rowH, rowTop, rowBot)
				}
				rowCenterY := float64(rowTop+rowBot) / 2.0
				btnCenterY := float64(r.Y) + float64(r.H)/2.0
				if math.Abs(btnCenterY-rowCenterY) > 1.0 {
					t.Fatalf("archive button vertically off-center: btnCenterY=%.1f rowCenterY=%.1f", btnCenterY, rowCenterY)
				}

				// Hover must change pixels inside the button bounds in ALL 3 themes
				// while keeping hit bounds and undo phase stable.
				tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
				tt.Advance(180 * time.Millisecond)
				hoverImg := cloneRGBA(tt.Image())
				if shotDir != "" && !highContrast {
					saveNativeEvidence(t, tt, shotDir, fmt.Sprintf("undo-row-%s-hover.png", mode))
				}
				changed := 0
				for y := int(r.Y); y < int(r.Y+r.H); y++ {
					for x := int(r.X); x < int(r.X+r.W); x++ {
						if idleImg.RGBAAt(x, y) != hoverImg.RGBAAt(x, y) {
							changed++
						}
					}
				}
				if changed < 40 {
					t.Fatalf("%s hover changed only %d pixels inside archive button, want visible hover feedback", mode, changed)
				}
				afterHover, _ := tt.AccessByRole(ui.RoleButton, label)
				d := buttonExampleState(&s.ButtonFamily.Examples, "button-undo-row")
				if afterHover.Bounds != r || d.Undo.Phase() != button.UndoIdle {
					t.Fatalf("hover moved button or mutated phase: bounds %v->%v phase=%v", r, afterHover.Bounds, d.Undo.Phase())
				}

				// Move pointer off, Tab to focus the archive button, and confirm an
				// unclipped focus ring outside the button bounds (bottom edge is clear
				// of the tooltip floating above the button).
				tt.MoveTo(ui.Point{X: 0, Y: 0})
				tt.Frame()
				var focusedRect ui.Rect
				focused := false
				for range 40 {
					tt.Key(0, ui.KeyTab)
					if info, ok := tt.AccessByRole(ui.RoleButton, label); ok && info.Focused {
						focused = true
						focusedRect = info.Bounds
						break
					}
				}
				if !focused {
					t.Fatal("could not reach archive button by keyboard Tab")
				}
				focusImg := cloneRGBA(tt.Image())
				if shotDir != "" && !highContrast {
					saveNativeEvidence(t, tt, shotDir, fmt.Sprintf("undo-row-%s-focus.png", mode))
				}
				ringWant := color.RGBA{R: tok.Focus.Ring.R, G: tok.Focus.Ring.G, B: tok.Focus.Ring.B, A: 255}
				ringPixels := 0
				for y := int(focusedRect.Y+focusedRect.H) + 1; y < int(focusedRect.Y+focusedRect.H)+7; y++ {
					if focusImg.RGBAAt(int(focusedRect.X+focusedRect.W/2), y) == ringWant {
						ringPixels++
					}
				}
				if ringPixels < int(tok.Focus.Width) {
					t.Fatalf("focus ring pixels below archive button = %d, want at least %g (ring %v)", ringPixels, tok.Focus.Width, ringWant)
				}

				// Click -> 2.5s bottom-up reservoir fill -> pending hover check -> commit -> check -> collapse.
				mustClick(t, tt, label)
				tt.MoveTo(ui.Point{X: 0, Y: 0})
				tt.Advance(400 * time.Millisecond)
				earlyUndo := cloneRGBA(tt.Image())
				// Hovering the active OLED reservoir must visibly upgrade its border.
				if mode == theme.AppearanceBlack {
					midX, topEdgeY := int(r.X+r.W/2), int(r.Y)
					restingTop := earlyUndo.RGBAAt(midX, topEdgeY)
					tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
					tt.Frame()
					hoveredTop := tt.Image().RGBAAt(midX, topEdgeY)
					if restingTop == hoveredTop {
						t.Fatalf("OLED pending hover lost border feedback at (%d,%d): %v", midX, topEdgeY, hoveredTop)
					}
					tt.MoveTo(ui.Point{X: 0, Y: 0})
					tt.Frame()
				}
				tt.Advance(1200 * time.Millisecond)
				lateUndo := cloneRGBA(tt.Image())
				if shotDir != "" && !highContrast {
					saveNativeEvidence(t, tt, shotDir, fmt.Sprintf("undo-row-%s-undo-mid.png", mode))
				}
				risingChanged := 0
				for y := int(r.Y) + 2; y < int(r.Y+r.H)-2; y++ {
					for x := int(r.X) + 2; x < int(r.X+r.W)-2; x++ {
						if earlyUndo.RGBAAt(x, y) != lateUndo.RGBAAt(x, y) {
							risingChanged++
						}
					}
				}
				if risingChanged < 20 {
					t.Fatalf("%s undo reservoir did not visibly rise (%d changed pixels)", mode, risingChanged)
				}
				pendingBtn, _ := tt.AccessByRole(ui.RoleButton, galleryText("zh-Hans", "undoCancel"))
				if pendingBtn.Bounds != r {
					t.Fatalf("pending phase changed hit bounds: %v -> %v", r, pendingBtn.Bounds)
				}
				tt.Advance(900 * time.Millisecond)
				if d.Undo.Phase() != button.UndoCommitting {
					t.Fatalf("phase at 2.5s = %v, want UndoCommitting", d.Undo.Phase())
				}
				tt.Advance(400 * time.Millisecond)
				if d.Undo.Phase() != button.UndoSucceeded {
					t.Fatalf("phase after receipt = %v, want UndoSucceeded", d.Undo.Phase())
				}
				succImg := tt.Image()
				interiorPx := succImg.RGBAAt(int(r.X)+3, int(r.Y)+3)
				interiorColor := style.RGB(interiorPx.R, interiorPx.G, interiorPx.B)
				if mode == theme.AppearanceBlack {
					wantBorder := color.RGBA{R: tok.Status.Success.Border.R, G: tok.Status.Success.Border.G, B: tok.Status.Success.Border.B, A: 255}
					borderHits := 0
					for x := int(r.X) + 6; x < int(r.X+r.W)-6; x++ {
						if succImg.RGBAAt(x, int(r.Y)) == wantBorder || succImg.RGBAAt(x, int(r.Y)+1) == wantBorder {
							borderHits++
						}
					}
					if borderHits < 4 {
						t.Fatalf("OLED success border missing on ReversibleAction-01: hits=%d want >= 4", borderHits)
					}
					if interiorColor != tok.Status.Success.SurfaceHover {
						t.Fatalf("OLED success interior = %v, want Status.Success.SurfaceHover %v", interiorColor, tok.Status.Success.SurfaceHover)
					}
				}
				peakContrast := 1.0
				for y := int(r.Y) + 3; y < int(r.Y+r.H)-3; y++ {
					for x := int(r.X) + 3; x < int(r.X+r.W)-3; x++ {
						p := succImg.RGBAAt(x, y)
						if cr := theme.ContrastRatio(style.RGB(p.R, p.G, p.B), interiorColor); cr > peakContrast {
							peakContrast = cr
						}
					}
				}
				if peakContrast < theme.ContrastNormalText {
					t.Fatalf("%s success check contrast = %.2f (on %v), want >= 4.5:1", mode, peakContrast, interiorColor)
				}
				if shotDir != "" && !highContrast {
					saveNativeEvidence(t, tt, shotDir, fmt.Sprintf("undo-row-%s-success.png", mode))
				}
				tt.Advance(900 * time.Millisecond)
				if !d.Undo.Settled() {
					t.Fatal("success did not settle")
				}
				if _, exists := tt.AccessByRole(ui.RoleButton, galleryText("zh-Hans", "undoArchived")); exists {
					t.Fatal("completed row did not collapse")
				}
				if shotDir != "" && !highContrast {
					saveNativeEvidence(t, tt, shotDir, fmt.Sprintf("undo-row-%s-collapsed.png", mode))
				}
			})
		}
	}
}

func TestUndoButtonUsageTracksConfiguration(t *testing.T) {
	for _, id := range []string{"button-undo-icon", "button-undo-text", "button-undo-row"} {
		d := newButtonExample()
		for _, locale := range []string{"en", "zh-Hans"} {
			for _, setting := range []bool{false, true, false} {
				d.Disabled.Set(setting)
				d.Reduced.Set(setting)
				d.UndoFast.Set(setting)
				d.UndoFail.Set(setting)
				source := d.undoCode(id, locale)
				if !strings.Contains(source, fmt.Sprintf(".Disabled(%t)", setting)) ||
					!strings.Contains(source, fmt.Sprintf("theme.WithReducedMotion(ui.NewSignal(%t)", setting)) ||
					!strings.Contains(source, fmt.Sprintf("SimulateFailure = %t", setting)) ||
					(setting && !strings.Contains(source, "2 * time.Second")) {
					t.Fatal("source ignored current settings")
				}
				if _, err := parser.ParseFile(token.NewFileSet(), "undo.go", "package example\nfunc view() {\n"+source+"\n}", 0); err != nil {
					t.Fatal(err)
				}
				if n := testing.AllocsPerRun(100, func() { d.undoCode(id, locale) }); n != 0 {
					t.Fatalf("unchanged source regenerated: %g allocations", n)
				}
			}
		}
	}
}

func TestUndoButtonStageDefersUsageUntilDetail(t *testing.T) {
	for _, id := range []string{"button-undo-icon", "button-undo-text", "button-undo-row"} {
		t.Run(id, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly, s.Browser.ModuleStageOnly = true, true
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				s.locale = c.Locale()
				s.renderDocumentDetail(s.undoButtonDetail(id), 390)
			}, 390, 320)
			tt.SetLocale("en")
			d := buttonExampleState(&s.ButtonFamily.Modules, id)
			if d.undoSource.ready {
				t.Fatal("pure style stage materialized unused usage")
			}
			mustClick(t, tt, galleryText("en", "undoArchive"))
			tt.Advance(750 * time.Millisecond)
			if d.Undo.Phase() != button.UndoPending || d.undoSource.ready {
				t.Fatal("stage lost interaction or generated hidden usage")
			}
			d.resetUndo()
			s.Browser.ModuleStageOnly = false
			s.RestoreBrowserLocation("#components/" + id)
			detail := newGalleryTester(t, s.View, 1280, 900)
			detail.SetLocale("en")
			form := s.buttonExample(id)
			if form == d || form.Undo.Phase() != button.UndoIdle || d.undoSource.ready {
				t.Fatal("module state leaked into detail")
			}
			entry, _ := LookupCatalogID(id)
			copyLabel := galleryText("en", "codeAction", map[string]any{
				"action": galleryText("en", "documentCodeCopy"), "example": entry.Code + " · Go",
			})
			s.documentState().Scroll.ScrollTo(0, s.documentState().Scroll.MaxY())
			detail.Frame()
			mustClick(t, detail, copyLabel)
			code := detail.Clipboard()
			if !form.undoSource.ready || !strings.Contains(code, "button.UndoButton(") || form.undoSource.text != code {
				t.Fatal("detail did not supply its matching usage")
			}
		})
	}
}

func TestUndoButtonGalleryStopsHiddenAndReconcilesOnReturn(t *testing.T) {
	for _, mode := range []string{"route-away", "window-hidden"} {
		for _, fail := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/fail=%v", mode, fail), func(t *testing.T) {
				s := New()
				t.Cleanup(s.Close)
				s.ComponentsOnly = true
				const route = "#components/Button-16"
				s.RestoreBrowserLocation(route)
				builds := 0
				tt := newGalleryTester(t, func() {
					builds++
					s.View()
				}, 1280, 900, reducedMotionTesterOptions)
				tt.SetLocale("zh-Hans")

				d := buttonExampleState(&s.ButtonFamily.Examples, "button-undo-icon")
				d.UndoFast.Set(true)
				d.UndoFail.Set(fail)
				tt.Frame()

				archiveLabel := galleryText("zh-Hans", "undoArchive")
				mustClick(t, tt, archiveLabel)
				tt.Advance(2100 * time.Millisecond)
				if d.UndoTicket == 0 || d.Undo.Phase() != button.UndoCommitting {
					t.Fatalf("undo did not commit: ticket=%d phase=%v", d.UndoTicket, d.Undo.Phase())
				}
				ticket, due := d.UndoTicket, d.UndoAt.Peek()

				if mode == "route-away" {
					s.RestoreBrowserLocation("#components?q=unmatched-component")
				} else {
					tt.SetWindowHidden(true)
				}
				tt.Frame()
				tt.Advance(100 * time.Millisecond)
				before := builds
				assertButtonStageIdle(t, tt, 500*time.Millisecond)
				if builds != before {
					t.Fatalf("hidden undo receipt woke gallery: %d -> %d pending=%v", before, builds, tt.FrameRequested())
				}
				if d.UndoTicket != ticket || d.UndoAt.Peek() != due || d.Undo.Phase() != button.UndoCommitting {
					t.Fatalf("hidden undo receipt advanced off-stage: ticket=%d phase=%v", d.UndoTicket, d.Undo.Phase())
				}
				// Even an unrelated rebuild while still hidden must retain the ticket.
				tt.Frame()
				if d.UndoTicket != ticket || d.Undo.Phase() != button.UndoCommitting {
					t.Fatalf("unrelated hidden frame completed undo receipt: ticket=%d phase=%v", d.UndoTicket, d.Undo.Phase())
				}

				if mode == "route-away" {
					s.RestoreBrowserLocation(route)
				} else {
					tt.SetWindowHidden(false)
				}
				tt.Frame()
				wantPhase := button.UndoSucceeded
				if fail {
					wantPhase = button.UndoFailed
				}
				if d.UndoTicket != 0 || !d.UndoAt.Peek().IsZero() || d.Undo.Phase() != wantPhase {
					t.Fatalf("visible return did not reconcile receipt: ticket=%d phase=%v want=%v", d.UndoTicket, d.Undo.Phase(), wantPhase)
				}
				if !fail {
					tt.Advance(900 * time.Millisecond)
					if !d.Undo.Settled() {
						t.Fatal("reconciled success receipt did not settle after visible feedback")
					}
				}

				// Reset and replay on the visible stage to confirm clean reuse.
				mustClick(t, tt, galleryText("zh-Hans", "undoReset"))
				if d.Undo.Phase() != button.UndoIdle || d.UndoTicket != 0 || !d.UndoAt.Peek().IsZero() {
					t.Fatalf("reset left stale undo state: phase=%v ticket=%d", d.Undo.Phase(), d.UndoTicket)
				}
				mustClick(t, tt, archiveLabel)
				tt.Advance(2450 * time.Millisecond)
				if d.Undo.Phase() != wantPhase || d.UndoTicket != 0 {
					t.Fatalf("replayed undo did not complete cleanly: phase=%v want=%v ticket=%d", d.Undo.Phase(), wantPhase, d.UndoTicket)
				}
			})
		}
	}
}

func TestUndoButtonStageReceiptVisibilityAndReset(t *testing.T) {
	d := newButtonExample()
	d.Reduced.Set(true)
	d.UndoFast.Set(true)
	hidden := ui.NewSignal(false)
	tt := newGalleryTester(t, func() {
		ui.Column().Hidden(hidden).Children(func() { renderUndoButton("button-undo-text", d) })
	}, 420, 150)
	tt.SetLocale("en")
	archive := galleryText("en", "undoArchive")
	start := func() uint64 {
		t.Helper()
		mustClick(t, tt, archive)
		tt.MoveTo(ui.Point{X: 400, Y: 130})
		tt.Advance(2100 * time.Millisecond)
		if d.UndoTicket == 0 || d.Undo.Phase() != button.UndoCommitting {
			t.Fatal("missing commit")
		}
		return d.UndoTicket
	}
	first := start()
	hidden.Set(true)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatalf("hidden receipt timers: %d", tt.Timers())
	}
	tt.Advance(time.Second)
	if d.UndoTicket != first || d.Undo.Phase() != button.UndoCommitting {
		t.Fatal("hidden receipt advanced")
	}
	hidden.Set(false)
	tt.Frame()
	if d.Undo.Phase() != button.UndoSucceeded || d.UndoTicket != 0 {
		t.Fatal("return did not deliver the preserved receipt")
	}
	tt.Advance(time.Second)
	if !d.Undo.Settled() {
		t.Fatal("returned receipt never settled")
	}
	d.resetUndo()
	tt.Frame()
	second := start()
	d.resetUndo()
	tt.Frame()
	if tt.Timers() != 0 || d.Undo.Complete(second, nil) {
		t.Fatalf("reset left timers=%d phase=%v ticket=%d", tt.Timers(), d.Undo.Phase(), d.UndoTicket)
	}
	d.UndoFail.Set(true)
	third := start()
	if second == third || d.Undo.Complete(second, nil) {
		t.Fatal("stale success replaced the retry")
	}
	tt.Advance(450 * time.Millisecond)
	if d.Undo.Phase() != button.UndoFailed || d.UndoTicket != 0 || !tt.HasText(galleryText("en", "undoFailed")) {
		t.Fatal("failed receipt did not reach the button")
	}
}

func TestUndoButtonStageRowCollapsesAndReopens(t *testing.T) {
	d := newButtonExample()
	mounted := ui.NewSignal(true)
	tt := newGalleryTester(t, func() {
		ui.Show(mounted, func() { renderUndoButton("button-undo-row", d) })
	}, 520, 140)
	tt.SetLocale("en")
	archive := galleryText("en", "undoArchive")
	idle, ok := tt.AccessByRole(ui.RoleButton, archive)
	if !ok || idle.Bounds.W != 28 || idle.Bounds.H != 28 {
		t.Fatalf("archive button: %+v", idle)
	}
	start := func() {
		t.Helper()
		mustClick(t, tt, archive)
		tt.MoveTo(ui.Point{X: 500, Y: 120})
		tt.Advance(2500 * time.Millisecond)
		if d.Undo.Phase() != button.UndoCommitting || d.UndoTicket == 0 {
			t.Fatal("missing archive receipt")
		}
	}
	start()
	tt.Advance(400 * time.Millisecond)
	if d.Undo.Phase() != button.UndoSucceeded || d.Undo.Settled() {
		t.Fatal("row skipped success")
	}
	tt.Advance(900 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleButton, galleryText("en", "undoArchived")); ok || !d.Undo.Settled() {
		t.Fatal("row did not collapse")
	}
	d.resetUndo()
	tt.Advance(300 * time.Millisecond)
	if b, ok := tt.AccessByRole(ui.RoleButton, archive); !ok || b.Bounds != idle.Bounds {
		t.Fatal("row did not recover its hit area")
	}
	start()
	ticket := d.UndoTicket
	mounted.Set(false)
	tt.Advance(100 * time.Millisecond)
	if tt.Timers() != 0 || d.UndoTicket != 0 || d.Undo.Complete(ticket, nil) {
		t.Fatal("unmounted row accepted a stale result")
	}
	mounted.Set(true)
	tt.Frame()
	if b, ok := tt.AccessByRole(ui.RoleButton, archive); !ok || b.Disabled {
		t.Fatal("new row was not usable")
	}
}
