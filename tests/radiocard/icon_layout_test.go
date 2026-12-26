package radiocard_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/radiocard"
)

func TestRadioCardsInlineIconGivesDescriptionFullContentWidth(t *testing.T) {
	selected := ui.NewSignal("iconed")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			radiocard.RadioCards(selected, []radiocard.Option{
				{ID: "iconed", Label: "Starter", Description: "Shared compute for small personal workflows.", Icon: icons.Sun()},
				{ID: "plain", Label: "Team", Description: "Dedicated workers for collaborative workspaces."},
			}, radiocard.Options{
				Label:  prop.Str("Plan"),
				Layout: radiocard.List,
			})
		})
	}, testkit.WithSize(420, 300))

	iconDesc := h.MustFind("Shared compute for small personal workflows.")
	plainDesc := h.MustFind("Dedicated workers for collaborative workspaces.")

	if math.Abs(float64(iconDesc.X-plainDesc.X)) > 2 {
		t.Fatalf("iconed radio card indented description below icon: iconDesc.X=%.1f plainDesc.X=%.1f", iconDesc.X, plainDesc.X)
	}
	if math.Abs(float64(iconDesc.W-plainDesc.W)) > 2 {
		t.Fatalf("iconed radio card narrowed description width: iconDesc.W=%.1f plainDesc.W=%.1f", iconDesc.W, plainDesc.W)
	}
}

func TestNarrowListSeparatesTitleAndMetadata(t *testing.T) {
	for _, width := range []int{100, 120, 360} {
		label := ui.NewSignal("M")
		h := testkit.New(t, func() {
			radiocard.RadioCards(ui.NewSignal("a"), func() []radiocard.Option {
				return []radiocard.Option{{ID: "a", Label: label.Get(), Icon: icons.Sun(), Description: "Details", Meta: "Monthly"}}
			}, radiocard.Options{Layout: radiocard.List})
		}, testkit.WithSize(float32(width), 300))
		h.Frame()
		meta := h.MustFind("Monthly")
		before := h.Image()
		label.Set("W")
		h.Frame()
		after := h.Image()
		changed, overlap := 0, 0
		for y := range after.Bounds().Dy() {
			for x := range after.Bounds().Dx() {
				if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
					changed++
					if float32(x) >= meta.X && float32(y) >= meta.Y && float32(y) < meta.Y+meta.H {
						overlap++
					}
				}
			}
		}
		if changed == 0 || overlap != 0 {
			t.Errorf("width %d: %d of %d title pixels overlap metadata %+v", width, overlap, changed, meta)
		}
	}
}

func TestUnsupportedLayoutUsesGrid(t *testing.T) {
	h := testkit.New(t, func() {
		radiocard.RadioCards(ui.NewSignal("a"), []radiocard.Option{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}, radiocard.Options{Layout: 255})
	}, testkit.WithSize(460, 400))
	if radioMotionBounds(t, h, "A").Y != radioMotionBounds(t, h, "B").Y {
		t.Fatal("unsupported layout did not use grid")
	}
}
