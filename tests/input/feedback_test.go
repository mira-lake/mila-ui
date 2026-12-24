package input_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFieldMarkFeedback(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		mounted, reduced, reveal := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Show(mounted, func() {
				theme.WithReducedMotion(reduced, func() {
					ui.Column().Style(s.Width(260)).Children(func() {
						input.SearchInput(query, input.SearchOptions{})
						input.PasswordInput(ui.NewSignal(""), input.Options{Reveal: reveal})
					})
				})
			})
		}, testkit.WithSize(320, 128), testkit.WithMode(mode))
		h.SetLocale("en")
		h.SettleFrames(4)
		check := func() {
			t.Helper()
			h.SettleFrames(2)
			mid := h.Image()
			h.SettleFrames(24)
			if testkit.ImagesEqual(mid, h.Image()) != reduced.Peek() {
				t.Fatalf("unexpected field transition, mode=%v reduced=%t", mode, reduced.Peek())
			}
			h.AssertZeroIdleRepaints(100)
		}
		query.Set("a")
		check()
		query.Set("")
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleButton, "Clear search"); ok {
			t.Fatal("retiring button remains accessible")
		}
		check()
		masked := h.Image()
		reveal.Set(true)
		check()
		if testkit.ImagesEqual(masked, h.Image()) {
			t.Fatal("the revealed password did not change the eye")
		}
		hide, ok := h.AccessByRole(ui.RoleButton, "Hide password")
		if !ok {
			t.Fatal("missing hide action on the revealed password")
		}
		// The slash crosses the pupil when the action changes to Hide.
		center := hide.Bounds.Center()
		x, y := int(center.X), int(center.Y)
		if masked.RGBAAt(x, y) == h.Image().RGBAAt(x, y) {
			t.Fatalf("password slash missed the center of the eye in mode %v", mode)
		}
		reveal.Set(false)
		check()
		reduced.Set(true)
		query.Set("b")
		reveal.Set(true)
		check()
		reduced.Set(false)
		h.Frame()
		reveal.Set(false)
		h.Frame()
		h.AssertCleanUnmount(mounted)
	}
}
