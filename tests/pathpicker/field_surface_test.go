package pathpicker_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPathInputEditableWhiteAndLockedSurfacesAcrossModes(t *testing.T) {
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			editState := pathpicker.NewState("~/workspaces")
			roState := pathpicker.NewState("~/workspaces")
			disState := pathpicker.NewState("~/workspaces")
			t.Cleanup(editState.Close)
			t.Cleanup(roState.Close)
			t.Cleanup(disState.Close)

			editVal := ui.NewSignal("")
			roVal := ui.NewSignal("")
			disVal := ui.NewSignal("")

			var editFrame, roFrame, disFrame ui.Element
			h := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(16),
					s.Gap(12),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					editFrame = pathpicker.PathInput(editVal, editState, pathpicker.InputOptions{
						Options: pathpicker.Options{Title: prop.Str("EditPath")},
					})
					roFrame = pathpicker.PathInput(roVal, roState, pathpicker.InputOptions{
						Options:  pathpicker.Options{Title: prop.Str("ReadOnlyPath")},
						ReadOnly: prop.True,
					})
					disFrame = pathpicker.PathInput(disVal, disState, pathpicker.InputOptions{
						Options: pathpicker.Options{Title: prop.Str("DisabledPath")},
					}).Disabled(true)
				})
			}, testkit.WithSize(420, 240), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			tok := h.Tokens().Peek()
			img := h.Image()
			sample := func(el ui.Element) color.RGBA {
				b := el.Bounds()
				return img.RGBAAt(int(b.X+b.W/2), int(b.Y+4))
			}

			wantEdit := opaquePixel(tok.Surface.Base)
			switch mode {
			case theme.AppearanceLight:
				wantEdit = white
			case theme.AppearanceBlack:
				wantEdit = opaquePixel(tok.Surface.Canvas)
			}
			wantRO := opaquePixel(tok.Surface.Canvas)
			wantDis := opaquePixel(tok.Disabled.Surface)
			if mode == theme.AppearanceBlack {
				wantDis = opaquePixel(tok.Surface.Canvas)
			}

			if got := sample(editFrame); got != wantEdit {
				t.Errorf("%s editable PathInput = %v, want %v", mode, got, wantEdit)
			}
			if got := sample(roFrame); got != wantRO {
				t.Errorf("%s readonly PathInput = %v, want host canvas %v", mode, got, wantRO)
			}
			if got := sample(disFrame); got != wantDis {
				t.Errorf("%s disabled PathInput = %v, want disabled %v", mode, got, wantDis)
			}
		})
	}
}
