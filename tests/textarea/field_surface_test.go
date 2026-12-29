package textarea_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTextAreaEditableWhiteAndLockedGrayAcrossModes(t *testing.T) {
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			editVal := ui.NewSignal("")
			roVal := ui.NewSignal("")
			disVal := ui.NewSignal("")
			bareVal := ui.NewSignal("")

			h := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(12),
					s.Gap(8),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					textarea.TextArea(editVal, textarea.Options{Label: prop.Str("EditTA"), MinLines: 2, MaxLines: 2})
					textarea.TextArea(roVal, textarea.Options{Label: prop.Str("ROTA"), MinLines: 2, MaxLines: 2, ReadOnly: prop.True})
					textarea.TextArea(disVal, textarea.Options{Label: prop.Str("DisTA"), MinLines: 2, MaxLines: 2}).Disabled(true)
					textarea.TextArea(bareVal, textarea.Options{Label: prop.Str("BareTA"), MinLines: 2, MaxLines: 2, Borderless: true})
				})
			}, testkit.WithSize(300, 360), testkit.WithMode(mode))
			h.Frame()

			tok := h.Tokens().Peek()
			img := h.Image()
			inset := testkit.ColorFromStyle(tok.Surface.Inset)
			dis := testkit.ColorFromStyle(tok.Disabled.Surface)
			canvas := testkit.ColorFromStyle(tok.Surface.Canvas)
			wantEdit := inset
			if mode == theme.AppearanceLight {
				wantEdit = white
			}

			sample := func(name string) color.RGBA {
				t.Helper()
				box := h.MustFind(name)
				return img.RGBAAt(int(box.X+box.W-12), int(box.Y+12))
			}

			if got := sample("EditTA"); got != wantEdit {
				t.Errorf("%s editable textarea = %v, want %v", mode, got, wantEdit)
			}
			if got := sample("ROTA"); got != dis {
				t.Errorf("%s readonly textarea = %v, want Disabled.Surface %v", mode, got, dis)
			}
			if got := sample("DisTA"); got != dis {
				t.Errorf("%s disabled textarea = %v, want Disabled.Surface %v", mode, got, dis)
			}
			if got := sample("BareTA"); got != canvas {
				t.Errorf("%s borderless textarea = %v, want canvas %v", mode, got, canvas)
			}
		})
	}
}
