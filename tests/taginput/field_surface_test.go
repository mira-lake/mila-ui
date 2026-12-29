package taginput_test

import (
	"image/color"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/taginput"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTagInputEditableWhiteAndLockedGrayAcrossModes(t *testing.T) {
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			var editSt, roSt, disSt taginput.State
			editVals := ui.NewSignalFunc([]string(nil), slices.Equal)
			roVals := ui.NewSignalFunc([]string(nil), slices.Equal)
			disVals := ui.NewSignalFunc([]string(nil), slices.Equal)
			ancestorDis := ui.NewSignal(false)

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
					ui.Box().Disabled(ancestorDis).Style(s.Width(s.Fill)).Children(func() {
						taginput.Input(&editSt, editVals, taginput.Options{Label: prop.Str("EditTags")})
					})
					taginput.Input(&roSt, roVals, taginput.Options{Label: prop.Str("ReadOnlyTags"), ReadOnly: prop.True})
					taginput.Input(&disSt, disVals, taginput.Options{Label: prop.Str("DisabledTags")}).Disabled(true)
				})
			}, testkit.WithSize(320, 260), testkit.WithMode(mode), testkit.WithReduceMotion(true))

			tok := h.Tokens().Peek()
			inset := color.RGBA{R: tok.Surface.Inset.R, G: tok.Surface.Inset.G, B: tok.Surface.Inset.B, A: 255}
			wantEdit := inset
			if mode == theme.AppearanceLight {
				wantEdit = white
			}

			sample := func(label string) color.RGBA {
				t.Helper()
				ed := h.MustAccessByRole(ui.RoleTextField, label)
				return h.Image().RGBAAt(int(ed.Bounds.X+ed.Bounds.W-6), int(ed.Bounds.Y+ed.Bounds.H/2))
			}

			if got := sample("EditTags"); got != wantEdit {
				t.Errorf("%s editable taginput = %v, want %v", mode, got, wantEdit)
			}
			if got := sample("ReadOnlyTags"); got != inset {
				t.Errorf("%s readonly taginput = %v, want Surface.Inset %v", mode, got, inset)
			}
			if got := sample("DisabledTags"); got != inset {
				t.Errorf("%s disabled taginput = %v, want Surface.Inset %v", mode, got, inset)
			}

			// Ancestor disable and restore must apply on the very first frame without lag.
			ancestorDis.Set(true)
			h.Frame()
			if got := sample("EditTags"); got != inset {
				t.Errorf("%s ancestor-disabled frame 1 taginput = %v, want Surface.Inset %v", mode, got, inset)
			}
			h.Frame()
			if got := sample("EditTags"); got != inset {
				t.Errorf("%s ancestor-disabled settled taginput = %v, want Surface.Inset %v", mode, got, inset)
			}

			ancestorDis.Set(false)
			h.Frame()
			if got := sample("EditTags"); got != wantEdit {
				t.Errorf("%s ancestor-restore frame 1 taginput = %v, want %v", mode, got, wantEdit)
			}
			h.Frame()
			if got := sample("EditTags"); got != wantEdit {
				t.Errorf("%s ancestor-restore settled taginput = %v, want %v", mode, got, wantEdit)
			}
		})
	}
}
