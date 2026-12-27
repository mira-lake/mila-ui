package picker_test

import (
	"fmt"
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSelectValueTooltipOnlyWhenTruncated(t *testing.T) {
	shortLabel := "Qwen"
	longLabel := "Preview — extended seasonal observations and reference appendices"
	choices := []picker.SelectOption{
		{ID: "short", Label: shortLabel},
		{ID: "long", Label: longLabel},
	}

	t.Run("standard select suppresses short tooltip and shows truncated tooltip", func(t *testing.T) {
		selected := ui.NewSignal("short")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(24)).Children(func() {
				picker.Select(selected, choices, picker.SelectOptions{
					Label: prop.Str("Model"),
				})
			})
		}, testkit.WithSize(260, 260), testkit.WithMode(theme.AppearanceDark))
		h.SetLocale("en")

		// Keyboard selection of a short value must not pop a redundant tooltip.
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnter)
		h.Key(0, ui.KeyEnter)
		h.Advance(time.Second)
		if _, ok := h.AccessByRole(ui.RoleTooltip, shortLabel); ok {
			t.Fatalf("short value %q unexpectedly showed tooltip after keyboard confirmation", shortLabel)
		}

		// Hovering a short value must not pop a redundant tooltip either.
		trigger := h.MustAccessByRole(ui.RolePopUpButton, "Model")
		h.MoveTo(ui.Point{X: trigger.Bounds.X + 24, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
		h.Advance(time.Second)
		if _, ok := h.AccessByRole(ui.RoleTooltip, shortLabel); ok {
			t.Fatalf("short value %q unexpectedly showed tooltip on hover", shortLabel)
		}

		// Selecting a long truncated value must expose its full text via tooltip on hover.
		selected.Set("long")
		h.Frame()
		h.MoveTo(ui.Point{X: 2, Y: 2})
		h.Advance(100 * time.Millisecond)
		trigger = h.MustAccessByRole(ui.RolePopUpButton, "Model")
		h.MoveTo(ui.Point{X: trigger.Bounds.X + 24, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
		h.Advance(time.Second)
		if _, ok := h.AccessByRole(ui.RoleTooltip, longLabel); !ok {
			t.Fatalf("truncated value %q did not show full tooltip on hover", longLabel)
		}
	})

	t.Run("minimal searchable select suppresses short tooltip and shows truncated tooltip", func(t *testing.T) {
		selected := ui.NewSignal("short")
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(24)).Children(func() {
				ui.Box().Style(s.Width(180)).Children(func() {
					picker.Select(selected, choices, picker.SelectOptions{
						Label:        prop.Str("Channel"),
						Variant:      picker.SelectMinimal,
						FlushLeading: true,
						Clearable:    true,
						Query:        query,
					})
				})
			})
		}, testkit.WithSize(280, 260), testkit.WithMode(theme.AppearanceDark))
		h.SetLocale("en")

		shortRect := h.MustFind(shortLabel)
		h.MoveTo(ui.Point{X: shortRect.X + shortRect.W/2, Y: shortRect.Y + shortRect.H/2})
		h.Advance(time.Second)
		if _, ok := h.AccessByRole(ui.RoleTooltip, shortLabel); ok {
			t.Fatalf("short minimal searchable value %q unexpectedly showed tooltip on hover", shortLabel)
		}

		selected.Set("long")
		h.Frame()
		h.MoveTo(ui.Point{X: 2, Y: 2})
		h.Advance(100 * time.Millisecond)
		longRect := h.MustFind(longLabel)
		h.MoveTo(ui.Point{X: longRect.X + 24, Y: longRect.Y + longRect.H/2})
		h.Advance(time.Second)
		if _, ok := h.AccessByRole(ui.RoleTooltip, longLabel); !ok {
			t.Fatalf("truncated minimal searchable value %q did not show full tooltip on hover (longRect=%+v)", longLabel, longRect)
		}
	})
}

func TestSelectMatchHighlightVisibleOnActiveRow(t *testing.T) {
	choices := []picker.SelectOption{
		{ID: "openai", Label: "OpenAI"},
		{ID: "kimi", Label: "Kimi"},
		{ID: "claude", Label: "Claude"},
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			selected := ui.NewSignal("claude")
			query := ui.NewSignal("")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Dynamic(func() s.Attr {
					return s.Of(s.Size(s.Fill, s.Fill), s.Background(theme.TokensOf().Get().Surface.Canvas), s.Padding(20))
				})).Children(func() {
					picker.Select(selected, choices, picker.SelectOptions{
						Label: prop.Str("Provider"),
						Query: query,
					})
				})
			}, testkit.WithSize(360, 320), testkit.WithMode(mode))
			h.SetLocale("en")

			pickerClickRole(t, h.Tester, ui.RoleComboBox, "Provider")
			h.Type("i")
			if selected.Peek() != "claude" {
				t.Fatalf("typing query mutated selected value: %q", selected.Peek())
			}
			activeRow := h.MustAccessByRole(ui.RoleListItem, "OpenAI")
			h.SettleMotion(time.Second)
			img := h.Image()
			tok := h.Tokens().Peek()
			r := activeRow.Bounds

			// Measure distinct match highlight pixels inside the active row's text band.
			// On Light/Dark, MatchSurface + Info.Text introduce blue-biased pixels;
			// on OLED monochrome, MatchSurface renders a distinct lifted neutral pill.
			neutralBg := img.RGBAAt(int(r.X+r.W-10), int(r.Y+r.H/2))
			matchPill := theme.Composite(tok.Selection.MatchSurface, s.RGB(neutralBg.R, neutralBg.G, neutralBg.B))
			accentHits := 0
			for y := int(r.Y) + 4; y < int(r.Y+r.H)-4; y++ {
				for x := int(r.X) + 8; x < int(r.X+r.W/2); x++ {
					p := img.RGBAAt(x, y)
					if p == neutralBg {
						continue
					}
					if tok.Traits.FlatRestingSurfaces {
						dr := int(p.R) - int(matchPill.R)
						dg := int(p.G) - int(matchPill.G)
						db := int(p.B) - int(matchPill.B)
						if dr >= -2 && dr <= 2 && dg >= -2 && dg <= 2 && db >= -2 && db <= 2 {
							accentHits++
						}
					} else if int(p.B)-int(p.R) >= 18 {
						accentHits++
					}
				}
			}
			if accentHits < 12 {
				t.Fatalf("mode=%s active highlighted row %v lacks distinct match highlight pixels (info=%v match=%v): hits=%d",
					mode, r, tok.Status.Info.Text, tok.Selection.MatchSurface, accentHits)
			}

			h.Key(0, ui.KeyEnter)
			if selected.Peek() != "openai" {
				t.Fatalf("mode=%s Enter did not commit highlighted OpenAI row: selected=%q", mode, selected.Peek())
			}
		})
	}
}

func TestSelectClearButtonShowsDistinctHoverAndFocusFeedback(t *testing.T) {
	choices := []picker.SelectOption{
		{ID: "claude", Label: "Claude"},
		{ID: "openai", Label: "OpenAI"},
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			selected := ui.NewSignal("claude")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Dynamic(func() s.Attr {
					return s.Of(s.Size(s.Fill, s.Fill), s.Background(theme.TokensOf().Get().Surface.Canvas), s.Padding(24))
				})).Children(func() {
					picker.Select(selected, choices, picker.SelectOptions{
						Label:     prop.Str("Model"),
						Clearable: true,
					})
				})
			}, testkit.WithSize(360, 200), testkit.WithMode(mode))
			h.SetLocale("en")

			trigger := h.MustAccessByRole(ui.RolePopUpButton, "Model")
			clearBtn := h.MustAccessByRole(ui.RoleButton, "Clear selection")
			h.MoveTo(ui.Point{X: 2, Y: 2})
			h.SettleMotion(time.Second)

			patchStats := func(r ui.Rect) (corner color.RGBA, maxDiff int) {
				img := h.Image()
				corner = img.RGBAAt(int(r.X+3), int(r.Y+3))
				for y := int(r.Y + 4); y < int(r.Y+r.H-4); y++ {
					for x := int(r.X + 4); x < int(r.X+r.W-4); x++ {
						p := img.RGBAAt(x, y)
						d := absInt(int(p.R)-int(corner.R)) + absInt(int(p.G)-int(corner.G)) + absInt(int(p.B)-int(corner.B))
						if d > maxDiff {
							maxDiff = d
						}
					}
				}
				return corner, maxDiff
			}

			// Hover the trigger body first so the field itself enters hover state.
			h.MoveTo(ui.Point{X: trigger.Bounds.X + 24, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
			h.SettleMotion(time.Second)
			fieldHoverClearBg, fieldHoverIconContrast := patchStats(clearBtn.Bounds)

			// Now move onto the Clear button itself (off-center edge hit too).
			h.MoveTo(ui.Point{X: clearBtn.Bounds.X + clearBtn.Bounds.W - 5, Y: clearBtn.Bounds.Y + 5})
			h.SettleMotion(time.Second)
			directHoverClearBg, directHoverIconContrast := patchStats(clearBtn.Bounds)
			borderTop := h.Image().RGBAAt(int(clearBtn.Bounds.X+clearBtn.Bounds.W/2), int(clearBtn.Bounds.Y))

			bgChanged := directHoverClearBg != fieldHoverClearBg || borderTop != fieldHoverClearBg
			inkChanged := directHoverIconContrast > fieldHoverIconContrast+15
			if !bgChanged || !inkChanged {
				t.Fatalf("mode=%s clear button lacked distinct hover feedback inside hovered field: bg %v->%v border=%v iconContrast %d->%d",
					mode, fieldHoverClearBg, directHoverClearBg, borderTop, fieldHoverIconContrast, directHoverIconContrast)
			}

			// Keyboard Tab focuses Clear cleanly, and clicking Clear does not open the popup.
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyTab)
			if !h.Focused("Clear selection") {
				t.Fatalf("mode=%s could not Tab to Clear selection button", mode)
			}
			h.ClickAt(ui.Point{X: clearBtn.Bounds.X + 5, Y: clearBtn.Bounds.Y + clearBtn.Bounds.H - 5})
			if selected.Peek() != "" {
				t.Fatalf("mode=%s clear click did not clear selection: %q", mode, selected.Peek())
			}
			if n, _ := h.AccessByRole(ui.RolePopUpButton, "Model"); n.Expanded {
				t.Fatalf("mode=%s clear click unexpectedly opened dropdown", mode)
			}
		})
	}
}

func TestMinimalFlushLeadingFocusOutlineClearsText(t *testing.T) {
	choices := []picker.SelectOption{
		{ID: "preview", Label: "Preview — extended seasonal observations"},
		{ID: "stable", Label: "Stable release"},
	}
	for _, search := range []bool{false, true} {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			t.Run(fmt.Sprintf("search=%t/%s", search, mode), func(t *testing.T) {
				selected := ui.NewSignal("preview")
				query := ui.NewSignal("")
				h := testkit.New(t, func() {
					ui.Column().Style(s.Dynamic(func() s.Attr {
						return s.Of(s.Size(s.Fill, s.Fill), s.Background(theme.TokensOf().Get().Surface.Canvas), s.Padding(24))
					}), s.Gap(8)).Children(func() {
						ui.Text("Plain sibling").Style(s.SingleLine(true))
						o := picker.SelectOptions{
							Label:        prop.Str("Channel"),
							Variant:      picker.SelectMinimal,
							FlushLeading: true,
							Clearable:    true,
						}
						if search {
							o.Query = query
						}
						picker.Select(selected, choices, o)
					})
				}, testkit.WithSize(320, 200), testkit.WithMode(mode))
				h.SetLocale("en")

				plainRect := h.MustFind("Plain sibling")
				valRect := h.MustFind("Preview — extended seasonal observations")
				if math.Abs(float64(valRect.X-plainRect.X)) > 1 {
					t.Fatalf("FlushLeading value X=%.1f misaligned with plain sibling X=%.1f", valRect.X, plainRect.X)
				}

				h.Key(0, ui.KeyTab)
				h.SettleMotion(time.Second)

				// Focus ring must paint left of valRect.X (leaving breathing room before the first glyph),
				// NOT overlapping valRect.X.
				tok := h.Tokens().Peek()
				ringRGBA := pickerPixel(tok.Focus.Ring)
				img := h.Image()
				midY := int(valRect.Y + valRect.H/2)
				ringLeftHits := 0
				for x := int(valRect.X) - 7; x <= int(valRect.X)-3; x++ {
					p := img.RGBAAt(x, midY)
					if absInt(int(p.R)-int(ringRGBA.R))+absInt(int(p.G)-int(ringRGBA.G))+absInt(int(p.B)-int(ringRGBA.B)) <= 24 {
						ringLeftHits++
					}
				}
				if ringLeftHits == 0 {
					t.Fatalf("search=%t mode=%s FlushLeading focus outline did not outset left of text X=%.1f (ring=%v)",
						search, mode, valRect.X, ringRGBA)
				}
			})
		}
	}

	t.Run("local RTL override outsets to trailing edge and press paints pressed surface", func(t *testing.T) {
		selected := ui.NewSignal("stable")
		h := testkit.New(t, func() {
			ui.Column().Direction(ui.RightToLeft).Style(s.Dynamic(func() s.Attr {
				return s.Of(s.Size(s.Fill, s.Fill), s.Background(theme.TokensOf().Get().Surface.Canvas), s.Padding(24))
			})).Children(func() {
				picker.Select(selected, choices, picker.SelectOptions{
					Label:        prop.Str("Channel"),
					Variant:      picker.SelectMinimal,
					FlushLeading: true,
				})
			})
		}, testkit.WithSize(320, 200), testkit.WithMode(theme.AppearanceDark))
		h.SetLocale("en")

		grp := h.MustAccessByRole(ui.RoleGroup, "Channel")
		h.Key(0, ui.KeyTab)
		h.SettleMotion(time.Second)

		tok := h.Tokens().Peek()
		ringRGBA := pickerPixel(tok.Focus.Ring)
		img := h.Image()
		midY := int(grp.Bounds.Y + grp.Bounds.H/2)
		rightEdge := int(grp.Bounds.X + grp.Bounds.W)
		ringRightHits := 0
		for x := rightEdge + 1; x <= rightEdge+7; x++ {
			p := img.RGBAAt(x, midY)
			if absInt(int(p.R)-int(ringRGBA.R))+absInt(int(p.G)-int(ringRGBA.G))+absInt(int(p.B)-int(ringRGBA.B)) <= 24 {
				ringRightHits++
			}
		}
		if ringRightHits == 0 {
			t.Fatalf("local RTL FlushLeading focus outline did not outset past right edge %d (bounds=%v ring=%v)",
				rightEdge, grp.Bounds, ringRGBA)
		}

		// Pressing the FlushLeading minimal trigger must paint Surface.Pressed over the outset region.
		outside := ui.Point{X: max(float32(2), grp.Bounds.X-16), Y: grp.Bounds.Y + grp.Bounds.H + 16}
		h.MoveTo(outside)
		h.ClickAt(outside)
		h.SettleMotion(time.Second)
		pt := ui.Point{X: grp.Bounds.X + grp.Bounds.W/2, Y: grp.Bounds.Y + grp.Bounds.H/2}
		h.MoveTo(pt)
		h.SettleMotion(time.Second)
		hoverPx := h.Image().RGBAAt(rightEdge+2, midY)
		h.Press(pt, 0)
		h.SettleMotion(time.Second)
		pressPx := h.Image().RGBAAt(rightEdge+2, midY)
		h.Release(pt)
		if pressPx == hoverPx {
			t.Fatalf("FlushLeading press did not paint distinct Surface.Pressed in outset region: hover=%v press=%v", hoverPx, pressPx)
		}
	})
}

func TestMinimalSearchKeepsClearButtonStableAndHidesClosedCaret(t *testing.T) {
	longLabel := "Preview — extended seasonal observations and reference appendices"
	choices := []picker.SelectOption{
		{ID: "stable", Label: "Stable release"},
		{ID: "preview", Label: longLabel},
		{ID: "archived", Label: "Archived build", Disabled: true},
	}

	t.Run("medium value keeps clear button stable", func(t *testing.T) {
		selected := ui.NewSignal("stable")
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Dynamic(func() s.Attr {
				return s.Of(s.Size(s.Fill, s.Fill), s.Background(theme.TokensOf().Get().Surface.Canvas), s.Padding(24))
			})).Children(func() {
				ui.Box().Style(s.Width(192)).Children(func() {
					picker.Select(selected, choices, picker.SelectOptions{
						Label:        prop.Str("Channel"),
						Variant:      picker.SelectMinimal,
						FlushLeading: true,
						Clearable:    true,
						Query:        query,
					})
				})
			})
		}, testkit.WithSize(320, 320), testkit.WithMode(theme.AppearanceDark))
		h.SetLocale("en")

		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Channel")
		openClear := h.MustAccessByRole(ui.RoleButton, "Clear selection")

		h.Type("arch")
		archClear := h.MustAccessByRole(ui.RoleButton, "Clear selection")
		if math.Abs(float64(archClear.Bounds.X-openClear.Bounds.X)) > 1 {
			t.Fatalf("typing short query shifted Clear button left: open=%.1f arch=%.1f", openClear.Bounds.X, archClear.Bounds.X)
		}

		h.Key(ui.Cmd, ui.KeyA)
		h.Type("seasonal")
		seasonalClear := h.MustAccessByRole(ui.RoleButton, "Clear selection")
		if math.Abs(float64(seasonalClear.Bounds.X-openClear.Bounds.X)) > 1 {
			t.Fatalf("typing medium query shifted Clear button: open=%.1f seasonal=%.1f", openClear.Bounds.X, seasonalClear.Bounds.X)
		}
	})

	t.Run("reopened long value keeps clear button stable", func(t *testing.T) {
		selected := ui.NewSignal("preview")
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Dynamic(func() s.Attr {
				return s.Of(s.Size(s.Fill, s.Fill), s.Background(theme.TokensOf().Get().Surface.Canvas), s.Padding(24))
			})).Children(func() {
				ui.Box().Style(s.Width(220)).Children(func() {
					picker.Select(selected, choices, picker.SelectOptions{
						Label:        prop.Str("Channel"),
						Variant:      picker.SelectMinimal,
						FlushLeading: true,
						Clearable:    true,
						Query:        query,
					})
				})
			})
		}, testkit.WithSize(320, 320), testkit.WithMode(theme.AppearanceDark))
		h.SetLocale("en")

		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Channel")
		openClear := h.MustAccessByRole(ui.RoleButton, "Clear selection")

		h.Type("st")
		typedClear := h.MustAccessByRole(ui.RoleButton, "Clear selection")
		grp := h.MustAccessByRole(ui.RoleGroup, "Channel")
		if math.Abs(float64(typedClear.Bounds.X-openClear.Bounds.X)) > 1 {
			t.Fatalf("typing short query on reopened long value shifted Clear button: open=%.1f typed=%.1f", openClear.Bounds.X, typedClear.Bounds.X)
		}
		if grp.Bounds.W > 221 || typedClear.Bounds.X+typedClear.Bounds.W > grp.Bounds.X+grp.Bounds.W+1 {
			t.Fatalf("reopened long value escaped parent width: grp=%v clear=%v", grp.Bounds, typedClear.Bounds)
		}
	})

	t.Run("short CJK value keeps clear button stable and grows on long query", func(t *testing.T) {
		cjkChoices := []picker.SelectOption{
			{ID: "stable", Label: "稳定"},
			{ID: "preview", Label: "预览 — 扩展观测与附录说明"},
		}
		selected := ui.NewSignal("stable")
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Dynamic(func() s.Attr {
				return s.Of(s.Size(s.Fill, s.Fill), s.Background(theme.TokensOf().Get().Surface.Canvas), s.Padding(24))
			})).Children(func() {
				ui.Box().Style(s.Width(260)).Children(func() {
					picker.Select(selected, cjkChoices, picker.SelectOptions{
						Label:        prop.Str("发布通道"),
						Variant:      picker.SelectMinimal,
						FlushLeading: true,
						Clearable:    true,
						Query:        query,
					})
				})
			})
		}, testkit.WithSize(360, 320), testkit.WithMode(theme.AppearanceDark))
		h.SetLocale("zh-Hans")

		pickerClickRole(t, h.Tester, ui.RoleComboBox, "发布通道")
		openClear := h.MustAccessByRole(ui.RoleButton, "清空选择")

		h.Type("稳")
		shortClear := h.MustAccessByRole(ui.RoleButton, "清空选择")
		if math.Abs(float64(shortClear.Bounds.X-openClear.Bounds.X)) > 1 {
			t.Fatalf("typing short query on short CJK value shifted Clear button: open=%.1f short=%.1f", openClear.Bounds.X, shortClear.Bounds.X)
		}

		h.Type("定版本扩展查询")
		longClear := h.MustAccessByRole(ui.RoleButton, "清空选择")
		grp := h.MustAccessByRole(ui.RoleGroup, "发布通道")
		if longClear.Bounds.X <= openClear.Bounds.X+20 {
			t.Fatalf("long query did not grow minimal editor past short CJK summary: open=%.1f long=%.1f", openClear.Bounds.X, longClear.Bounds.X)
		}
		if grp.Bounds.W > 261 || longClear.Bounds.X+longClear.Bounds.W > grp.Bounds.X+grp.Bounds.W+1 {
			t.Fatalf("long query escaped parent width: grp=%v clear=%v", grp.Bounds, longClear.Bounds)
		}
	})

	t.Run("closed focused combobox hides stray caret", func(t *testing.T) {
		selected := ui.NewSignal("stable")
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Dynamic(func() s.Attr {
				return s.Of(s.Size(s.Fill, s.Fill), s.Background(theme.TokensOf().Get().Surface.Canvas), s.Padding(24))
			})).Children(func() {
				ui.Box().Style(s.Width(192)).Children(func() {
					picker.Select(selected, choices, picker.SelectOptions{
						Label:        prop.Str("Channel"),
						Variant:      picker.SelectMinimal,
						FlushLeading: true,
						Clearable:    true,
						Query:        query,
					})
				})
			})
		}, testkit.WithSize(320, 320), testkit.WithMode(theme.AppearanceDark))
		h.SetLocale("en")

		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Channel")
		h.Type("seasonal")
		h.Key(0, ui.KeyEnter)
		if selected.Peek() != "preview" {
			t.Fatalf("expected preview selected, got %q", selected.Peek())
		}
		cb := h.MustAccessByRole(ui.RoleComboBox, "Channel")
		if cb.Expanded || !cb.Focused {
			t.Fatalf("expected closed focused combobox after confirmation: expanded=%t focused=%t", cb.Expanded, cb.Focused)
		}
		h.Frame()

		// The 2-DIP collapsed editor slot after the truncated summary must not paint a stray text caret.
		img := h.Image()
		tok := h.Tokens().Peek()
		caretInk := pickerPixel(tok.Text.Primary)
		caretHits := 0
		for y := int(cb.Bounds.Y) + 4; y < int(cb.Bounds.Y+cb.Bounds.H)-4; y++ {
			for x := int(cb.Bounds.X); x < int(cb.Bounds.X+cb.Bounds.W)+1; x++ {
				p := img.RGBAAt(x, y)
				if absInt(int(p.R)-int(caretInk.R))+absInt(int(p.G)-int(caretInk.G))+absInt(int(p.B)-int(caretInk.B)) <= 24 {
					caretHits++
				}
			}
		}
		if caretHits > 0 {
			t.Fatalf("closed minimal searchable combobox painted %d stray caret pixels in %v", caretHits, cb.Bounds)
		}

		// Typing immediately still reopens and searches.
		h.Type("st")
		if query.Peek() != "st" {
			t.Fatalf("typing from closed focused combobox failed: query=%q", query.Peek())
		}
	})
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
