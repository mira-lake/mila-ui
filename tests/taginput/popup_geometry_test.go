package taginput_test

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/taginput"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSuggestionsPopupAnchorsToWholeFrameAndClearsFocusRing(t *testing.T) {
	for _, opts := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceLight, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%t", opts.Mode, opts.HighContrast), func(t *testing.T) {
			var state taginput.State
			values := ui.NewSignalFunc([]string{"release", "web"}, slices.Equal)
			narrow := ui.NewSignal(false)
			var slot ui.Element

			h := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(24, 32),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					slot = ui.Column().Style(s.Width(func() float32 {
						if narrow.Get() {
							return 240
						}
						return 460
					}))
					slot.Children(func() {
						taginput.Input(&state, values, taginput.Options{
							Suggestions: func() []string {
								return []string{"design-system", "design-review", "product-design", "accessibility"}
							},
						})
					})
				})
			}, testkit.WithSize(680, 420), testkit.WithAppearanceOptions(opts), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			editor, ok := h.AccessByRole(ui.RoleComboBox, "")
			if !ok {
				t.Fatal("missing combobox editor")
			}
			h.ClickAt(testkit.AccessCenter(editor))
			h.Type("d")

			frameRect := slot.Bounds()
			panel, ok := h.AccessByRole(ui.RoleList, "")
			if !ok {
				t.Fatal("suggestions popup did not open")
			}

			// Popup must match the whole frame left-to-right, not shift to the inner editor.
			if editor.Bounds.X <= frameRect.X+40 {
				t.Fatalf("expected tags to offset inner editor from frame left: frame=%v editor=%v", frameRect, editor.Bounds)
			}
			if panel.Bounds.X != frameRect.X || panel.Bounds.W != frameRect.W {
				t.Fatalf("popup did not align to whole frame: panel=%v frame=%v editor=%v", panel.Bounds, frameRect, editor.Bounds)
			}

			// Popup must stay clear of the bottom outer focus ring and halo.
			tok := h.Tokens().Peek()
			ringOutset := tok.Focus.Offset + tok.Focus.Width - theme.BorderWidthBase
			_, halo := tok.PaintedFocusColors(false)
			if halo.A > 0 {
				ringOutset += 2
			}
			if wantTop := frameRect.Y + frameRect.H + ringOutset; panel.Bounds.Y <= wantTop {
				t.Fatalf("popup overlapped bottom focus ring: panel.Y=%v want > %v (frame=%v outset=%v)", panel.Bounds.Y, wantTop, frameRect, ringOutset)
			}
			// Verify focus ring pixels remain visibly rendered along the bottom edge midpoint
			// (unoccluded by the popup's opaque surface or border; Black has no drop shadow).
			ringRGBA := testkit.ColorFromStyle(tok.Focus.Ring)
			canvasRGBA := testkit.ColorFromStyle(tok.Surface.Canvas)
			overlayRGBA := testkit.ColorFromStyle(tok.Surface.Overlay)
			floatBorderRGBA := testkit.ColorFromStyle(tok.Border.Floating)
			bottomRingY := int(frameRect.Y+frameRect.H+tok.Focus.Offset-theme.BorderWidthBase) + int(tok.Focus.Width/2)
			cx := int(frameRect.X + frameRect.W/2)
			got := h.Image().RGBAAt(cx, bottomRingY)
			if got == canvasRGBA || got == overlayRGBA || got == floatBorderRGBA {
				t.Fatalf("bottom focus ring pixel (%d,%d) = %v was occluded (canvas=%v overlay=%v panel=%v)", cx, bottomRingY, got, canvasRGBA, overlayRGBA, panel.Bounds)
			}
			if opts.Mode == theme.AppearanceBlack && got != ringRGBA {
				t.Fatalf("black bottom focus ring pixel (%d,%d) = %v, want %v", cx, bottomRingY, got, ringRGBA)
			}

			// Adding tags and wrapping in narrow width must keep the popup anchored to the frame without horizontal drift.
			narrow.Set(true)
			h.Frame()
			h.Key(0, ui.KeyEnter) // commits "design-system"
			h.Type("d")
			wrappedFrame := slot.Bounds()
			wrappedEditor, ok := h.AccessByRole(ui.RoleComboBox, "")
			if !ok {
				t.Fatal("missing editor after wrap")
			}
			wrappedPanel, ok := h.AccessByRole(ui.RoleList, "")
			if !ok {
				t.Fatal("popup did not reopen after adding tag")
			}
			if wrappedPanel.Bounds.X != wrappedFrame.X || wrappedPanel.Bounds.W != wrappedFrame.W {
				t.Fatalf("wrapped popup drifted from frame: panel=%v frame=%v editor=%v", wrappedPanel.Bounds, wrappedFrame, wrappedEditor.Bounds)
			}
			if wantTop := wrappedFrame.Y + wrappedFrame.H + ringOutset; wrappedPanel.Bounds.Y <= wantTop {
				t.Fatalf("wrapped popup overlapped bottom focus ring: panel.Y=%v want > %v", wrappedPanel.Bounds.Y, wantTop)
			}
		})
	}
}

func TestSuggestionsPopupFlipAboveClearsTopFocusRingAndWindowMargin(t *testing.T) {
	for _, opts := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
	} {
		t.Run(fmt.Sprint(opts.Mode), func(t *testing.T) {
			var state taginput.State
			values := ui.NewSignalFunc([]string{"release", "web"}, slices.Equal)
			var slot ui.Element

			const winW, winH = float32(600), float32(340)
			h := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(24),
					s.Justify(s.End),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					slot = ui.Column().Style(s.Width(420))
					slot.Children(func() {
						taginput.Input(&state, values, taginput.Options{
							Suggestions: func() []string {
								return []string{
									"design-system", "design-review", "product-design",
									"accessibility", "interaction-spec", "icon-assets",
									"content-strategy", "brand-guide", "user-research",
								}
							},
						})
					})
				})
			}, testkit.WithSize(winW, winH), testkit.WithAppearanceOptions(opts), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			editor, ok := h.AccessByRole(ui.RoleComboBox, "")
			if !ok {
				t.Fatal("missing combobox editor")
			}
			h.ClickAt(testkit.AccessCenter(editor))
			h.Key(0, ui.KeyDown)

			frameRect := slot.Bounds()
			panel, ok := h.AccessByRole(ui.RoleList, "")
			if !ok {
				t.Fatal("flipped suggestions popup did not open")
			}
			tok := h.Tokens().Peek()
			ringOutset := tok.Focus.Offset + tok.Focus.Width - theme.BorderWidthBase

			// Flipped popup must align to whole frame, stay inside top window margin, and clear the top focus ring.
			if panel.Bounds.X != frameRect.X || panel.Bounds.W != frameRect.W {
				t.Fatalf("flipped popup misaligned with frame: panel=%v frame=%v", panel.Bounds, frameRect)
			}
			if panel.Bounds.Y < 4 || panel.Bounds.X < 4 || panel.Bounds.X+panel.Bounds.W > winW-4 {
				t.Fatalf("flipped popup violated window margin: panel=%v", panel.Bounds)
			}
			if wantBottom := frameRect.Y - ringOutset; panel.Bounds.Y+panel.Bounds.H >= wantBottom {
				t.Fatalf("flipped popup overlapped top focus ring: panel.Bottom=%v want < %v (frame=%v outset=%v)",
					panel.Bounds.Y+panel.Bounds.H, wantBottom, frameRect, ringOutset)
			}
			ringRGBA := testkit.ColorFromStyle(tok.Focus.Ring)
			canvasRGBA := testkit.ColorFromStyle(tok.Surface.Canvas)
			overlayRGBA := testkit.ColorFromStyle(tok.Surface.Overlay)
			floatBorderRGBA := testkit.ColorFromStyle(tok.Border.Floating)
			topRingY := int(frameRect.Y-tok.Focus.Offset+theme.BorderWidthBase) - int(tok.Focus.Width/2) - 1
			cx := int(frameRect.X + frameRect.W/2)
			got := h.Image().RGBAAt(cx, topRingY)
			if got == canvasRGBA || got == overlayRGBA || got == floatBorderRGBA {
				t.Fatalf("top focus ring pixel (%d,%d) = %v was occluded (canvas=%v overlay=%v panel=%v)", cx, topRingY, got, canvasRGBA, overlayRGBA, panel.Bounds)
			}
			if opts.Mode == theme.AppearanceBlack && got != ringRGBA {
				t.Fatalf("black top focus ring pixel (%d,%d) = %v, want %v", cx, topRingY, got, ringRGBA)
			}
		})
	}
}

func TestSuggestionsPreserveEditingAndActiveOption(t *testing.T) {
	var state taginput.State
	values := ui.NewSignalFunc([]string{"web"}, slices.Equal)
	options := make([]string, 40)
	for i := range options {
		options[i] = fmt.Sprintf("Choice %02d", i+1)
	}
	h := testkit.New(t, func() {
		taginput.Input(&state, values, taginput.Options{
			Label:       func() string { return "Tags" },
			Suggestions: func() []string { return options },
		})
	}, testkit.WithSize(420, 460), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Tags")

	// Showing the empty result must not make a later locale change remount the editor.
	h.Type("web")
	h.Key(0, ui.KeyEscape)
	h.SetLocale("zh-Hans")
	h.Frame()
	h.Command("undo")
	if !h.Focused("Tags") || state.Draft.Peek() != "" {
		t.Fatalf("lost focus or history after locale change: draft=%q", state.Draft.Peek())
	}

	// Moving to the final option and stepping back sets an explicit highlight.
	// Changing the halo around the frame may reattach the popup.
	h.Key(0, ui.KeyEscape)
	h.Key(0, ui.KeyUp)
	h.Key(0, ui.KeyUp)
	check := func() {
		t.Helper()
		h.Frame()
		row := h.MustAccessByRole(ui.RoleListItem, "Choice 39")
		if !row.Focused || row.Offscreen {
			t.Fatalf("active option not visible: focused=%t bounds=%v", row.Focused, row.Bounds)
		}
	}
	check()
	h.SetPreferences(ui.Preferences{HighContrast: true, ReduceMotion: true})
	check()
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(values.Peek(), []string{"web", "Choice 39"}) {
		t.Fatalf("committed tags = %q", values.Peek())
	}
}

func TestSuggestionsActiveOptionScrollsIntoViewOnReorder(t *testing.T) {
	var state taginput.State
	values := ui.NewSignalFunc([]string{"web"}, slices.Equal)
	initial := make([]string, 40)
	for i := range initial {
		initial[i] = fmt.Sprintf("Choice %02d", i)
	}
	options := ui.NewSignalFunc(initial, slices.Equal)
	h := testkit.New(t, func() {
		taginput.Input(&state, values, taginput.Options{
			Label:       func() string { return "Tags" },
			Suggestions: options.Get,
		})
	}, testkit.WithSize(420, 240), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Tags")

	h.Type("Ch")
	h.Key(0, ui.KeyDown)
	h.Frame()
	row := h.MustAccessByRole(ui.RoleListItem, "Choice 01")
	if !row.Focused || row.Offscreen {
		t.Fatalf("initial active option not visible: focused=%t offscreen=%t bounds=%v", row.Focused, row.Offscreen, row.Bounds)
	}

	// Move first two items to the end of the catalog while Choice 01 is active.
	reordered := append(slices.Clone(initial[2:]), initial[0], initial[1])
	options.Set(reordered)
	h.SettleFrames(3)

	row = h.MustAccessByRole(ui.RoleListItem, "Choice 01")
	if !row.Focused || row.Offscreen {
		t.Fatalf("reordered active option moved offscreen: focused=%t offscreen=%t bounds=%v", row.Focused, row.Offscreen, row.Bounds)
	}
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(values.Peek(), []string{"web", "Choice 01"}) {
		t.Fatalf("committed tags = %q", values.Peek())
	}
}
