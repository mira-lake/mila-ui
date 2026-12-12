package paintutil_test

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSupportingTypeTracksLocalTokens(t *testing.T) {
	base := theme.Resolve(theme.AppearanceLight, false)
	other := *theme.Resolve(theme.AppearanceBlack, false)
	other.Typography.Caption += 3
	other.Typography.Micro += 2
	other.Radius.Control += 4

	render := func(shared bool) [][]byte {
		local := ui.NewSignal(base)
		tt := ui.NewTester(func() {
			ui.Column().Children(func() {
				text := func(label string, style s.Attr) { ui.Text(label).Style(style) }
				if shared {
					text("Caption", paintutil.Caption(local))
					text("Micro", paintutil.MicroCaption(local))
					text("Notice", paintutil.DangerCaption(local))
					text("Label", paintutil.PrimaryLabel(local))
					ui.Box().Style(s.Size(56, 32), s.Background(base.Text.Primary), paintutil.ControlRadius(local))
					return
				}
				ui.DynamicOn(local.Get, func(t *theme.Tokens) {
					text("Caption", s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Tertiary)))
					text("Micro", s.Of(s.FontSize(t.Typography.Micro), s.TextColor(t.Text.Tertiary)))
					text("Notice", s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Status.Danger.Text)))
					text("Label", s.Of(s.FontSize(t.Typography.Label), s.TextColor(t.Text.Primary)))
					ui.Box().Style(s.Size(56, 32), s.Background(base.Text.Primary), s.Radius(t.Radius.Control))
				})
			})
		}, 180, 200)
		defer tt.Close()
		var frames [][]byte
		for _, next := range []*theme.Tokens{base, &other, base} {
			local.Set(next)
			tt.Frame()
			frames = append(frames, tt.Image().Pix)
		}
		return frames
	}
	want, got := render(false), render(true)
	if bytes.Equal(want[0], want[1]) {
		t.Fatal("local token change did not affect reference pixels")
	}
	for i := range want {
		if !bytes.Equal(got[i], want[i]) {
			t.Errorf("shared styles differ from local tokens in frame %d", i)
		}
	}
}
