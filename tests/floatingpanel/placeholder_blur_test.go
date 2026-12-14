package floatingpanel_test

import (
	"image"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func countInteriorInk(img *image.RGBA, bounds ui.Rect, bg color.RGBA) int {
	ink := 0
	for y := int(bounds.Y + 6); y < int(bounds.Y+bounds.H-6); y++ {
		for x := int(bounds.X + 14); x < int(bounds.X+bounds.W-14); x++ {
			if img.RGBAAt(x, y) != bg {
				ink++
			}
		}
	}
	return ink
}

func TestTextPanelPlaceholderSurvivesFocusBlurAndCompositionCancel(t *testing.T) {
	var state floatingpanel.State
	var anchor floatingpanel.Anchor
	src := floatingpanel.Source{ID: "quick-note", Revision: 1, Value: ""}

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := app.Tokens()
	insetBg := color.RGBA{R: tok.Surface.Inset.R, G: tok.Surface.Inset.G, B: tok.Surface.Inset.B, A: 255}

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(tok.Surface.Canvas)).Children(func() {
			anchor.Bind(ui.Button("Open note").OnClick(func() {
				state.OpenDraft(&anchor, src)
			}))
			floatingpanel.TextPanel(&state, constSource(src), floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title: prop.Str("Add note"),
					Width: 360,
				},
				Label:       prop.Str("Note"),
				Placeholder: prop.Str("Write a quick note for later"),
				Multiline:   true,
				MinLines:    3,
				MaxLines:    5,
				CancelLabel: prop.Str("Cancel"),
			}).Key("note-panel")
		})
	}, testkit.WithSize(720, 480), testkit.WithMode(theme.AppearanceDark), testkit.WithPreferences(ui.Preferences{ReduceMotion: true}))
	tt.SetLocale("en")
	tt.Frame()

	// 1. Open panel -> editor is focused and empty; shifted placeholder must be visible.
	if err := tt.Click("Open note"); err != nil {
		t.Fatalf("open panel: %v", err)
	}
	tt.Frame()
	ed, ok := tt.AccessByRole(ui.RoleTextField, "Note")
	if !ok || !ed.Focused {
		t.Fatalf("multiline editor did not open focused: ok=%v %+v", ok, ed)
	}
	if focusedInk := countInteriorInk(tt.Image(), ed.Bounds, insetBg); focusedInk == 0 {
		t.Fatal("focused empty TextPanel rendered no placeholder ink")
	}

	// 2. Move focus to Cancel button (blurring editor without closing panel) -> native placeholder must restore cleanly.
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	edBlurred, ok := tt.AccessByRole(ui.RoleTextField, "Note")
	if !ok || edBlurred.Focused {
		t.Fatalf("editor did not blur on Tab: ok=%v focused=%v", ok, edBlurred.Focused)
	}
	if blurredInk := countInteriorInk(tt.Image(), edBlurred.Bounds, insetBg); blurredInk == 0 {
		t.Fatal("blurred empty TextPanel lost its placeholder (remained transparent after focus)")
	}

	// 3. Refocus editor, start IME composition, then cancel composition -> placeholder must return.
	tt.ClickAt(ui.Point{X: edBlurred.Bounds.X + edBlurred.Bounds.W/2, Y: edBlurred.Bounds.Y + edBlurred.Bounds.H/2})
	tt.Frame()
	tt.Compose("ni", 2)
	tt.Frame()
	tt.Compose("", 0)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	edAfterIME, ok := tt.AccessByRole(ui.RoleTextField, "Note")
	if !ok {
		t.Fatal("missing editor after IME cancel")
	}
	if afterIMEInk := countInteriorInk(tt.Image(), edAfterIME.Bounds, insetBg); afterIMEInk == 0 {
		t.Fatal("empty TextPanel lost its placeholder after IME composition cancel and blur")
	}
}
