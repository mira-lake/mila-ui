package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/undobutton"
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
						s.RestoreBrowserLocation("#components/" + codeForKeyForTest(id))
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
						if d.Undo.Phase() != undobutton.Idle || d.UndoTicket != 0 {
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
						if d.Undo.Phase() != undobutton.Committing {
							t.Fatal("full reservoir did not submit")
						}
						tt.Advance(400 * time.Millisecond)
						if d.Undo.Phase() != undobutton.Succeeded || d.Undo.Settled() {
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
						mustClick(t, tt, galleryText(locale, "codeBlockReset"))
						d.UndoFail.Set(true)
						d.UndoFast.Set(true)
						tt.Frame()
						tt.Advance(300 * time.Millisecond)
						mustClick(t, tt, label)
						tt.Advance(2400 * time.Millisecond)
						if d.Undo.Phase() != undobutton.Failed || d.Undo.Settled() {
							t.Fatal("simulated failure claimed success")
						}
						mustClick(t, tt, galleryText(locale, "undoFailed"))
						if d.Undo.Phase() != undobutton.Pending {
							t.Fatal("failed example is not retryable")
						}
						if buttonExampleState(&s.ButtonFamily.Previews, id).Undo.Phase() != undobutton.Idle {
							t.Fatal("document state leaked into directory preview")
						}
					})
				}
			}
		}
	}
}

func undoCheckContrast(img *image.RGBA, r ui.Rect) (style.Color, float64) {
	// Measure only the centered check, sampling the fill one DIP above
	// its box so the rounded border cannot contribute to either color.
	size := theme.ControlSmall.IconSize()
	center := r.Center()
	left, top := galleryPixel(center.X-size/2), galleryPixel(center.Y-size/2)
	fill := img.RGBAAt(galleryPixel(center.X), top-1)
	interiorColor := style.RGB(fill.R, fill.G, fill.B)
	peakContrast := 1.0
	for y := top; y < top+int(size); y++ {
		for x := left; x < left+int(size); x++ {
			p := img.RGBAAt(x, y)
			peakContrast = max(peakContrast, theme.ContrastRatio(style.RGB(p.R, p.G, p.B), interiorColor))
		}
	}
	return interiorColor, peakContrast
}

func TestUndoCheckContrastRejectsFaintInkBesideBrightStroke(t *testing.T) {
	// A bright corner stroke must not count as ink in the centered icon.
	img := image.NewRGBA(image.Rect(0, 0, 28, 29))
	draw.Draw(img, img.Bounds(), image.Black, image.Point{}, draw.Src)
	img.SetRGBA(3, 3, color.RGBA{255, 255, 255, 255})
	img.SetRGBA(14, 14, color.RGBA{100, 100, 100, 255})
	_, ratio := undoCheckContrast(img, ui.Rect{Y: 0.51, W: 28, H: 28})
	if ratio <= 1 || ratio >= theme.ContrastNormalText {
		t.Fatalf("faint check on black measured %.2f:1, want visible but below 4.5:1", ratio)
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
				s.RestoreBrowserLocation("#components/UndoButton-03")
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
				if afterHover.Bounds != r || d.Undo.Phase() != undobutton.Idle {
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
					midX, topEdgeY := int(r.X+r.W/2), galleryPixel(r.Y)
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
				if d.Undo.Phase() != undobutton.Committing {
					t.Fatalf("phase at 2.5s = %v, want Committing", d.Undo.Phase())
				}
				tt.Advance(400 * time.Millisecond)
				if d.Undo.Phase() != undobutton.Succeeded {
					t.Fatalf("phase after receipt = %v, want Succeeded", d.Undo.Phase())
				}
				succImg := tt.Image()
				interiorColor, peakContrast := undoCheckContrast(succImg, r)
				if mode == theme.AppearanceBlack {
					wantBorder := color.RGBA{R: tok.Status.Success.Border.R, G: tok.Status.Success.Border.G, B: tok.Status.Success.Border.B, A: 255}
					borderHits := 0
					top := galleryPixel(r.Y)
					for x := int(r.X) + 6; x < int(r.X+r.W)-6; x++ {
						if succImg.RGBAAt(x, top) == wantBorder || succImg.RGBAAt(x, top+1) == wantBorder {
							borderHits++
						}
					}
					if borderHits < 4 {
						t.Fatalf("OLED success border missing on UndoButton-03: hits=%d want >= 4", borderHits)
					}
					if interiorColor != tok.Status.Success.SurfaceHover {
						t.Fatalf("OLED success interior = %v, want Status.Success.SurfaceHover %v", interiorColor, tok.Status.Success.SurfaceHover)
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
	s := New()
	defer s.Close()
	for _, tc := range []struct {
		id, code string
	}{
		{"button-undo-icon", "UndoButton-01"},
		{"button-undo-text", "UndoButton-02"},
		{"button-undo-row", "UndoButton-03"},
	} {
		want := compiledExample(tc.code)
		if _, err := parser.ParseFile(token.NewFileSet(), "undo.go", "package example\nfunc view() {\n"+want+"\n}", 0); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(want, "undobutton.Button(") {
			t.Fatalf("%s missing undobutton.Button", tc.code)
		}
		d := s.buttonExample(tc.id)
		for _, locale := range []string{"en", "zh-Hans"} {
			s.locale = locale
			for _, setting := range []bool{false, true} {
				d.Disabled.Set(setting)
				d.Reduced.Set(setting)
				d.UndoFast.Set(setting)
				d.UndoFail.Set(setting)
				detail := s.undoButtonDetail(tc.id)
				if detail.BuildCode != nil || detail.resolveCode() != want {
					t.Fatalf("%s snippet drifted (lang=%s setting=%t dynamic=%v)", tc.code, locale, setting, detail.BuildCode != nil)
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
			mustClick(t, tt, galleryText("en", "undoArchive"))
			tt.Advance(750 * time.Millisecond)
			if d.Undo.Phase() != undobutton.Pending {
				t.Fatal("stage lost interaction")
			}
			d.resetUndo()
			s.Browser.ModuleStageOnly = false
			s.RestoreBrowserLocation("#components/" + codeForKeyForTest(id))
			detail := newGalleryTester(t, s.View, 1280, 900)
			detail.SetLocale("en")
			form := s.buttonExample(id)
			if form == d || form.Undo.Phase() != undobutton.Idle {
				t.Fatal("module state leaked into detail")
			}
			entry, _ := lookupCatalogKeyForTest(id)
			copyLabel := galleryText("en", "codeAction", map[string]any{
				"action": galleryText("en", "documentCodeCopy"), "example": entry.Code + " · Go",
			})
			s.documentState().Scroll.ScrollTo(0, s.documentState().Scroll.MaxY())
			detail.Frame()
			mustClick(t, detail, copyLabel)
			code := detail.Clipboard()
			if want := compiledExample(entry.Code); code != want {
				t.Fatalf("detail copied code mismatch:\ngot:\n%s\nwant:\n%s", code, want)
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
				const route = "#components/UndoButton-01"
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
				if d.UndoTicket == 0 || d.Undo.Phase() != undobutton.Committing {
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
				if d.UndoTicket != ticket || d.UndoAt.Peek() != due || d.Undo.Phase() != undobutton.Committing {
					t.Fatalf("hidden undo receipt advanced off-stage: ticket=%d phase=%v", d.UndoTicket, d.Undo.Phase())
				}
				// Even an unrelated rebuild while still hidden must retain the ticket.
				tt.Frame()
				if d.UndoTicket != ticket || d.Undo.Phase() != undobutton.Committing {
					t.Fatalf("unrelated hidden frame completed undo receipt: ticket=%d phase=%v", d.UndoTicket, d.Undo.Phase())
				}

				if mode == "route-away" {
					s.RestoreBrowserLocation(route)
				} else {
					tt.SetWindowHidden(false)
				}
				tt.Frame()
				wantPhase := undobutton.Succeeded
				if fail {
					wantPhase = undobutton.Failed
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
				mustClick(t, tt, galleryText("zh-Hans", "codeBlockReset"))
				if d.Undo.Phase() != undobutton.Idle || d.UndoTicket != 0 || !d.UndoAt.Peek().IsZero() {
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
		if d.UndoTicket == 0 || d.Undo.Phase() != undobutton.Committing {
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
	if d.UndoTicket != first || d.Undo.Phase() != undobutton.Committing {
		t.Fatal("hidden receipt advanced")
	}
	hidden.Set(false)
	tt.Frame()
	if d.Undo.Phase() != undobutton.Succeeded || d.UndoTicket != 0 {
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
	if d.Undo.Phase() != undobutton.Failed || d.UndoTicket != 0 || !tt.HasText(galleryText("en", "undoFailed")) {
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
		if d.Undo.Phase() != undobutton.Committing || d.UndoTicket == 0 {
			t.Fatal("missing archive receipt")
		}
	}
	start()
	tt.Advance(400 * time.Millisecond)
	if d.Undo.Phase() != undobutton.Succeeded || d.Undo.Settled() {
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
	if tt.Timers() != 0 || d.UndoTicket != ticket || !d.Undo.Complete(ticket, nil) {
		t.Fatalf("unmounted row lost its committing ticket: timers=%d ticket=%d phase=%v", tt.Timers(), d.UndoTicket, d.Undo.Phase())
	}
	tt.Advance(700 * time.Millisecond)
	if !d.Undo.Settled() || tt.Timers() != 0 {
		t.Fatalf("unmounted success did not settle cleanly: settled=%v timers=%d", d.Undo.Settled(), tt.Timers())
	}
	d.resetUndo()
	mounted.Set(true)
	tt.Frame()
	if b, ok := tt.AccessByRole(ui.RoleButton, archive); !ok || b.Disabled {
		t.Fatal("new row was not usable")
	}
}

func TestUndoButtonItemRowAndResetDistinction(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run("UndoButton-01/"+locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.locale = locale
			s.RestoreBrowserLocation("#components/UndoButton-01")
			tt := newGalleryTester(t, s.View, 1280, 900)
			tt.SetLocale(locale)

			sample, ok := tt.AccessNamed(galleryText(locale, "undoSample"))
			if !ok {
				t.Fatal("missing sample item row in UndoButton-01")
			}
			btn, ok := tt.AccessByRole(ui.RoleButton, galleryText(locale, "undoArchive"))
			if !ok || btn.Bounds.W != 36 || btn.Bounds.H != 36 {
				t.Fatalf("UndoButton-01 archive action = (%v, %+v), want 36x36", ok, btn)
			}
			if btn.Bounds.X <= sample.Bounds.X {
				t.Fatalf("archive icon should sit at row end: sample=%+v btn=%+v", sample.Bounds, btn.Bounds)
			}
			resetBtn, ok := tt.AccessByRole(ui.RoleButton, galleryText(locale, "codeBlockReset"))
			if !ok || !resetBtn.Disabled {
				t.Fatalf("reset action should start disabled while idle: (%v, %+v)", ok, resetBtn)
			}
		})

		t.Run("UndoButton-03/"+locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.locale = locale
			s.RestoreBrowserLocation("#components/UndoButton-03")
			tt := newGalleryTester(t, s.View, 1280, 900)
			tt.SetLocale(locale)

			resetLabel := galleryText(locale, "codeBlockReset")
			retryLabel := galleryText(locale, "undoFailed")
			if resetLabel == retryLabel || resetLabel == galleryText(locale, "undoReset") {
				t.Fatalf("reset label %q should stay distinct from retry %q", resetLabel, retryLabel)
			}
			resetIdle, ok := tt.AccessByRole(ui.RoleButton, resetLabel)
			if !ok || !resetIdle.Disabled {
				t.Fatalf("reset should be disabled before trying: (%v, %+v)", ok, resetIdle)
			}

			mustClick(t, tt, galleryText(locale, "undoFast"))
			mustClick(t, tt, galleryText(locale, "undoSimulateFailure"))
			mustClick(t, tt, galleryText(locale, "undoArchive"))
			tt.Advance(2450 * time.Millisecond)

			retryBtn, ok := tt.AccessByRole(ui.RoleButton, retryLabel)
			if !ok || retryBtn.Disabled {
				t.Fatalf("row retry button missing after failure: (%v, %+v)", ok, retryBtn)
			}
			restored := galleryText(locale, "undoRowFailed")
			if !tt.HasText(restored) || !tt.HasText(galleryText(locale, "undoSample")) {
				t.Fatal("failed archive did not show the original row and its recovery message")
			}
			resetFailed, ok := tt.AccessByRole(ui.RoleButton, resetLabel)
			if !ok || resetFailed.Disabled {
				t.Fatalf("reset button should enable after failure: (%v, %+v)", ok, resetFailed)
			}
			mustClick(t, tt, resetLabel)
			if tt.HasText(restored) {
				t.Fatal("reset left the failed archive message visible")
			}
			if after, ok := tt.AccessByRole(ui.RoleButton, resetLabel); !ok || !after.Disabled {
				t.Fatalf("reset should return to disabled idle state: (%v, %+v)", ok, after)
			}
		})
	}
}

func TestUndoButtonGalleryHidesDisabledHint(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/UndoButton-02")
	tt := newGalleryTester(t, s.View, 1280, 900)
	mustClick(t, tt, galleryText("zh-Hans", "undoArchive"))
	d := s.buttonExample("button-undo-text")
	for _, disabled := range []bool{true, false} {
		d.Disabled.Set(disabled)
		tt.Frame()
		if tt.HasText(galleryText("zh-Hans", "undoWaiting")) == disabled || d.Undo.Phase() != undobutton.Pending {
			t.Fatalf("disabled=%v: wrong undo hint or countdown interrupted", disabled)
		}
	}
}
