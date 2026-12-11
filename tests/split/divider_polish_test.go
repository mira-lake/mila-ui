package split_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestShellDividersLocalizedLabelsAndUnifiedHoverColor(t *testing.T) {
	for _, tc := range []struct {
		name      string
		mode      theme.AppearanceMode
		locale    string
		wantNav   string
		wantTool  string
		wantColor func(*theme.Tokens) s.Color
	}{
		{"light-en", theme.AppearanceLight, "en", "Navigation divider", "Tool divider", func(tok *theme.Tokens) s.Color { return tok.Action.Primary }},
		{"dark-zh", theme.AppearanceDark, "zh-Hans", "导航分隔条", "工具分隔条", func(tok *theme.Tokens) s.Color { return tok.Action.Primary }},
		{"oled-en", theme.AppearanceBlack, "en", "Navigation divider", "Tool divider", func(tok *theme.Tokens) s.Color { return tok.Border.Strong }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			navW := ui.NewSignal(float32(220))
			toolW := ui.NewSignal(float32(260))
			tok := theme.Resolve(tc.mode, false)
			h := testkit.New(t, func() {
				split.ShellLayout(split.ShellLayoutOptions{
					Width:           1000,
					NavigationWidth: navW,
					ToolWidth:       toolW,
					NavigationMin:   120,
					ConversationMin: 160,
					ToolMin:         160,
					ReduceMotion:    true,
				}, split.ShellLayoutSlots{
					Navigation:   func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas)) },
					Conversation: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas)) },
					Tool:         func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas)) },
				}).Style(s.Height(s.Fill))
			}, testkit.WithSize(1000, 320), testkit.WithMode(tc.mode), testkit.WithReduceMotion(true))

			h.SetLocale(tc.locale)
			h.Frame()

			navDiv, okNav := h.AccessByRole(ui.RoleSplitter, tc.wantNav)
			toolDiv, okTool := h.AccessByRole(ui.RoleSplitter, tc.wantTool)
			if !okNav || !okTool {
				t.Fatalf("missing localized splitters: nav(%q)=%v tool(%q)=%v", tc.wantNav, okNav, tc.wantTool, okTool)
			}
			if navDiv.Bounds.X == toolDiv.Bounds.X {
				t.Fatalf("navigation and tool splitters collided: nav=%+v tool=%+v", navDiv.Bounds, toolDiv.Bounds)
			}

			// Hover navigation divider and confirm unified hover line color.
			cx := navDiv.Bounds.X + navDiv.Bounds.W/2
			cy := navDiv.Bounds.Y + navDiv.Bounds.H/2
			h.MoveTo(ui.Point{X: cx, Y: cy})
			h.Frame()
			img := h.Image()
			want := tc.wantColor(tok)
			if tok.Native != nil && want.Themed() {
				want = tok.Native.Resolve(want)
			}
			wantRGBA := color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}
			found := false
			for dx := -1; dx <= 1; dx++ {
				if img.RGBAAt(int(cx)+dx, int(cy)) == wantRGBA {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("divider hover pixel at x=%.0f did not match unified color %v (got %v)", cx, wantRGBA, img.RGBAAt(int(cx), int(cy)))
			}
		})
	}
}
