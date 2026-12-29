package input_test

import (
	"fmt"
	"math"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestInputFocusRingOffsetFromOuterBorder(t *testing.T) {
	for _, scale := range []float32{1, 1.5, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			var slot ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(20), theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Background(tok.Surface.Canvas)
				})).Children(func() {
					// A tight slot measures the whole control, including its border.
					slot = ui.Column().Style(s.Width(s.Fill))
					slot.Children(func() {
						input.Input(ui.NewSignal(""), input.Options{Label: prop.Str("Draft")})
					})
				})
			}, testkit.WithMode(theme.AppearanceBlack), testkit.WithSize(320, 100))
			h.SetScale(scale)
			h.Key(0, ui.KeyTab)
			if !h.Focused("Draft") {
				t.Fatal("input did not receive focus")
			}
			testkit.AssertSingleRingInputFocus(t, h, slot.Bounds(), scale)
		})
	}
}

func TestInputGroupFocusRingClosedAndSingleSeamAcrossModes(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, dynamic := range []bool{false, true} {
			name := fmt.Sprintf("%s/dynamic=%t", mode, dynamic)
			t.Run(name, func(t *testing.T) {
				area := ui.NewSignal("0571")
				mid := ui.NewSignal("10")
				phone := ui.NewSignal("26888888")
				disabled := ui.NewSignal(false)
				var areaRef, midRef, phoneRef ui.Element
				var groupEl ui.Element

				makeSegments := func() []input.InputSegment {
					return []input.InputSegment{
						{ID: "area", Value: area, Width: 88, Ref: &areaRef, Disabled: disabled.Get, Options: input.Options{Label: prop.Str("Area")}},
						{ID: "mid", Value: mid, Width: 64, Ref: &midRef, Disabled: disabled.Get, Options: input.Options{Label: prop.Str("Middle")}},
						{ID: "phone", Value: phone, Ref: &phoneRef, Disabled: disabled.Get, Options: input.Options{Label: prop.Str("Phone")}},
					}
				}
				segSig := ui.NewSignalFunc(makeSegments(), func(_, _ []input.InputSegment) bool { return false })

				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill), s.Padding(20), theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Background(tok.Surface.Canvas)
					})).Children(func() {
						if dynamic {
							groupEl = input.Group("Contact", segSig)
						} else {
							groupEl = input.Group("Contact", makeSegments())
						}
					})
				}, testkit.WithMode(mode), testkit.WithSize(360, 100))

				tok := h.Tokens().Peek()
				ringRGBA := testkit.ColorFromStyle(tok.Focus.Ring)
				borderRGBA := testkit.ColorFromStyle(tok.Border.Control)
				insetRGBA := testkit.ColorFromStyle(tok.FieldSurface())

				gb := groupEl.Bounds()
				seam1X := int(gb.X + 88) // right edge of area / left edge of mid
				seam2X := int(gb.X + 88 + 64)
				cy := int(gb.Y + gb.H/2)

				// Unfocused seams must be a single 1-DIP border, never doubled.
				unfocused := h.Image()
				for _, sx := range []int{seam1X, seam2X} {
					if got := unfocused.RGBAAt(sx-1, cy); got != borderRGBA {
						t.Fatalf("unfocused seam left pixel (%d,%d) = %v, want border %v", sx-1, cy, got, borderRGBA)
					}
					if got := unfocused.RGBAAt(sx, cy); got != insetRGBA {
						t.Fatalf("unfocused seam right pixel (%d,%d) = %v, want inset %v (double border)", sx, cy, got, insetRGBA)
					}
				}

				assertFourSides := func(step string, segRect ui.Rect, trail bool) {
					t.Helper()
					img := h.Image()
					cx := int(segRect.X + segRect.W/2)
					cy := int(segRect.Y + segRect.H/2)
					topY := int(segRect.Y)
					botY := int(segRect.Y+segRect.H) - 1
					leftX := int(segRect.X)
					if trail {
						leftX--
					}
					rightX := int(segRect.X+segRect.W) - 1
					for _, pt := range []struct {
						side string
						x, y int
					}{
						{"top", cx, topY},
						{"top-inner", cx, topY + 1},
						{"bottom", cx, botY},
						{"bottom-inner", cx, botY - 1},
						{"left", leftX, cy},
						{"left-inner", leftX + 1, cy},
						{"right", rightX, cy},
						{"right-inner", rightX - 1, cy},
					} {
						if got := img.RGBAAt(pt.x, pt.y); got != ringRGBA {
							t.Errorf("%s: missing %s single-ring focus edge at (%d,%d) = %v, want %v (seg=%v)", step, pt.side, pt.x, pt.y, got, ringRGBA, segRect)
						}
					}
					// No stray outer gap ring above the segment.
					if got := img.RGBAAt(cx, topY-int(tok.Focus.Offset)-1); got == ringRGBA {
						t.Errorf("%s: unexpected outer gap ring above focused segment", step)
					}
				}

				segRects := [3]ui.Rect{
					{X: gb.X, Y: gb.Y, W: 88, H: gb.H},
					{X: gb.X + 88, Y: gb.Y, W: 64, H: gb.H},
					{X: gb.X + 88 + 64, Y: gb.Y, W: gb.W - 88 - 64, H: gb.H},
				}

				// Click left segment, then Tab through middle and right, then Shift+Tab back to left.
				if err := h.Click("Area"); err != nil {
					t.Fatal(err)
				}
				if !h.Focused("Area") {
					t.Fatal("Area did not take focus on click")
				}
				assertFourSides("click-left", segRects[0], false)

				// Moving focus across segments must not trigger layout work.
				h.AssertBudget("tab-to-middle-no-layout", testkit.Budget{Measured: testkit.Zero}, func() {
					h.Key(0, ui.KeyTab)
				})
				if !h.Focused("Middle") {
					t.Fatal("Tab did not focus Middle")
				}
				assertFourSides("tab-middle", segRects[1], true)

				h.Key(0, ui.KeyTab)
				if !h.Focused("Phone") {
					t.Fatal("Tab did not focus Phone")
				}
				assertFourSides("tab-right", segRects[2], true)
				// Focused right segment's 2-DIP single-ring border overlays the shared seam cleanly
				// without encroaching into the middle segment's interior.
				if got := h.Image().RGBAAt(seam2X-2, cy); got != insetRGBA {
					t.Fatalf("focused right seam encroached left into middle segment: got %v, want inset %v", got, insetRGBA)
				}
				if got := h.Image().RGBAAt(seam2X+1, cy); got != insetRGBA {
					t.Fatalf("focused right seam left extra stroke past 2-DIP border: got %v, want inset %v", got, insetRGBA)
				}

				h.Key(ui.Shift, ui.KeyTab)
				if !h.Focused("Middle") {
					t.Fatal("Shift+Tab did not return to Middle")
				}
				assertFourSides("shift-tab-middle", segRects[1], true)

				h.Key(ui.Shift, ui.KeyTab)
				if !h.Focused("Area") {
					t.Fatal("Shift+Tab did not return to Area")
				}
				assertFourSides("shift-tab-left", segRects[0], false)

				// Verify independent typing and undo still work after focus cycling.
				h.Type("9")
				h.Key(ui.Ctrl, ui.KeyZ)
				if area.Peek() != "0571" || mid.Peek() != "10" || phone.Peek() != "26888888" {
					t.Fatalf("unexpected values after undo: %q %q %q", area.Peek(), mid.Peek(), phone.Peek())
				}

				// Disabling clears focus ring and preserves single seam.
				disabled.Set(true)
				h.Frame()
				h.Frame()
				disImg := h.Image()
				disSurfColor := theme.Composite(tok.Disabled.Surface, tok.Surface.Canvas)
				disSurf := testkit.ColorFromStyle(disSurfColor)
				disBorder := testkit.ColorFromStyle(theme.Composite(tok.Disabled.Border, disSurfColor))
				if got := disImg.RGBAAt(seam1X-1, cy); got != disBorder {
					t.Fatalf("disabled seam left pixel = %v, want %v", got, disBorder)
				}
				if got := disImg.RGBAAt(seam1X, cy); got != disSurf {
					t.Fatalf("disabled seam right pixel = %v, want %v", got, disSurf)
				}
				if got := disImg.RGBAAt(seam1X+int(tok.Focus.Offset), cy); got == ringRGBA {
					t.Fatal("disabled segment retained focus ring")
				}

				// Reordering dynamic segments keeps the moved focused segment's ring closed.
				if dynamic {
					disabled.Set(false)
					h.Frame()
					h.Frame()
					if err := h.Click("Phone"); err != nil {
						t.Fatal(err)
					}
					reordered := slices.Clone(segSig.Peek())
					reordered[0], reordered[2] = reordered[2], reordered[0]
					segSig.Set(reordered)
					h.Frame()
					if !h.Focused("Phone") {
						t.Fatal("dynamic reorder lost focus on Phone")
					}
					// Phone is now first (left) and shares space (flexible width).
					phoneAccess, ok := h.AccessByRole(ui.RoleTextField, "Phone")
					if !ok {
						t.Fatal("missing Phone after reorder")
					}
					phoneFrame := ui.Rect{X: gb.X, Y: gb.Y, W: gb.W - 88 - 64, H: gb.H}
					if phoneAccess.Bounds.X < phoneFrame.X || phoneAccess.Bounds.X+phoneAccess.Bounds.W > phoneFrame.X+phoneFrame.W {
						t.Fatalf("reordered Phone bounds %v outside expected left segment %v", phoneAccess.Bounds, phoneFrame)
					}
					assertFourSides("reordered-left", phoneFrame, false)
				}
			})
		}
	}
}

func TestInputGroupRTLSeamFocusAtScaleAndHighContrast(t *testing.T) {
	for _, scale := range []float32{1, 2} {
		for _, hc := range []bool{false, true} {
			for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceBlack} {
				name := fmt.Sprintf("scale=%.0f/hc=%t/%s", scale, hc, mode)
				t.Run(name, func(t *testing.T) {
					lead := ui.NewSignal("0571")
					mid := ui.NewSignal("10")
					tail := ui.NewSignal("2688")
					var groupEl ui.Element

					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
							groupEl = input.Group("RTLContact", []input.InputSegment{
								{ID: "lead", Value: lead, Width: 80, Options: input.Options{Label: prop.Str("Lead")}},
								{ID: "mid", Value: mid, Width: 80, Options: input.Options{Label: prop.Str("Middle")}},
								{ID: "tail", Value: tail, Width: 80, Options: input.Options{Label: prop.Str("Tail")}},
							})
						})
					},
						testkit.WithSize(360, 140),
						testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: mode, HighContrast: hc}),
						testkit.WithReduceMotion(true),
					)
					h.SetScale(scale)
					h.SetDirection(ui.RightToLeft)
					h.Frame()

					tok := h.Tokens().Peek()
					ringRGBA := testkit.ColorFromStyle(tok.Focus.Ring)
					canvasRGBA := testkit.ColorFromStyle(tok.Surface.Canvas)
					insetRGBA := testkit.ColorFromStyle(theme.Composite(tok.FieldSurface(), tok.Surface.Canvas))

					// In RTL, logical order [Lead, Middle, Tail] lays out physically right-to-left
					// from the group's right edge: Tail (leftmost), Middle (center), Lead (rightmost).
					gb := groupEl.Bounds()
					leadRect := ui.Rect{X: gb.X + gb.W - 80, Y: gb.Y, W: 80, H: gb.H}
					midRect := ui.Rect{X: gb.X + gb.W - 160, Y: gb.Y, W: 80, H: gb.H}
					tailRect := ui.Rect{X: gb.X + gb.W - 240, Y: gb.Y, W: 80, H: gb.H}
					leadAcc, okL := h.AccessByRole(ui.RoleTextField, "Lead")
					midAcc, okM := h.AccessByRole(ui.RoleTextField, "Middle")
					tailAcc, okT := h.AccessByRole(ui.RoleTextField, "Tail")
					if !okL || !okM || !okT {
						t.Fatalf("%s: missing RTL segment access info (%v %v %v)", name, okL, okM, okT)
					}
					if !(tailAcc.Bounds.X < midAcc.Bounds.X && midAcc.Bounds.X < leadAcc.Bounds.X) {
						t.Fatalf("%s: segments not laid out right-to-left: tail=%v mid=%v lead=%v", name, tailAcc.Bounds, midAcc.Bounds, leadAcc.Bounds)
					}
					if midAcc.Bounds.X < midRect.X || midAcc.Bounds.X+midAcc.Bounds.W > midRect.X+midRect.W ||
						leadAcc.Bounds.X < leadRect.X || tailAcc.Bounds.X < tailRect.X {
						t.Fatalf("%s: computed RTL frames mismatch access bounds: gb=%v mid=%v/%v tail=%v/%v", name, gb, midRect, midAcc.Bounds, tailRect, tailAcc.Bounds)
					}

					if err := h.Click("Middle"); err != nil {
						t.Fatalf("click Middle: %v", err)
					}
					if !h.Focused("Middle") {
						t.Fatal("Middle did not receive focus in RTL")
					}
					img := h.Image()
					midPR := h.PixelRect(midRect)
					cy := int(midPR.Y + midPR.H/2)
					bwPx := max(1, int(math.Round(float64(theme.BorderWidthBase*scale))))

					// Middle is a trailing segment in RTL: its physical RIGHT seam (Lead's left border at rightSeamX)
					// must be covered by Focus.Ring, while Tail's rightmost interior pixel (leftEdgeX-bwPx) must NOT be invaded.
					rightSeamX := int(math.Round(float64(midPR.X + midPR.W)))
					if got := img.RGBAAt(rightSeamX, cy); got != ringRGBA {
						t.Fatalf("%s: focused RTL Middle missing focus ring on physical right seam x=%d: got %v, want ring %v", name, rightSeamX, got, ringRGBA)
					}
					leftEdgeX := int(math.Round(float64(midPR.X)))
					if got := img.RGBAAt(leftEdgeX, cy); got != ringRGBA {
						t.Fatalf("%s: focused RTL Middle missing focus ring on physical left edge x=%d: got %v, want ring %v", name, leftEdgeX, got, ringRGBA)
					}
					if got := img.RGBAAt(leftEdgeX-bwPx, cy); got != insetRGBA {
						t.Fatalf("%s: focused RTL Middle encroached left into Tail at x=%d: got %v, want inset %v", name, leftEdgeX-bwPx, got, insetRGBA)
					}

					// Focus Tail (physical leftmost trailing segment in RTL): its physical RIGHT seam
					// (Middle's left border at tailRightSeamX) must carry Focus.Ring, and canvas outside
					// its physical LEFT edge (tailLeftX-bwPx) must remain completely clean.
					if err := h.Click("Tail"); err != nil {
						t.Fatalf("click Tail: %v", err)
					}
					if !h.Focused("Tail") {
						t.Fatal("Tail did not receive focus in RTL")
					}
					img = h.Image()
					tailPR := h.PixelRect(tailRect)
					tailRightSeamX := int(math.Round(float64(tailPR.X + tailPR.W)))
					if got := img.RGBAAt(tailRightSeamX, cy); got != ringRGBA {
						t.Fatalf("%s: focused RTL Tail missing focus ring on physical right seam x=%d: got %v, want ring %v", name, tailRightSeamX, got, ringRGBA)
					}
					tailLeftX := int(math.Round(float64(tailPR.X)))
					if got := img.RGBAAt(tailLeftX, cy); got != ringRGBA {
						t.Fatalf("%s: focused RTL Tail missing focus ring on physical left edge x=%d: got %v, want ring %v", name, tailLeftX, got, ringRGBA)
					}
					if got := img.RGBAAt(tailLeftX-bwPx, cy); got != canvasRGBA {
						t.Fatalf("%s: focused RTL Tail bled left into canvas at x=%d: got %v, want canvas %v", name, tailLeftX-bwPx, got, canvasRGBA)
					}
				})
			}
		}
	}
}
