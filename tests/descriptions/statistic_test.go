package descriptions_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStatisticKeepsLabelsAndValuesAligned(t *testing.T) {
	value, detail := ui.NewSignal("$0.00"), ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Start)).Children(func() {
			descriptions.Statistic(value, descriptions.StatisticOptions{
				Label: prop.Str("Cost"), Detail: detail.Get, ValueEnd: true,
				Color: theme.Color(func(tok *theme.Tokens) s.Color { return tok.Accent.Blue.Text }),
			}).Style(s.Grow(1))
			descriptions.Statistic("—", descriptions.StatisticOptions{
				Label: prop.Str("Budget"), Detail: prop.Str("Unavailable"), ValueEnd: true,
			}).Style(s.Grow(1))
		})
		descriptions.Statistic("1,234", descriptions.StatisticOptions{Compact: true})
	}, testkit.WithSize(340, 300))
	first, other := h.MustFind("$0.00"), h.MustFind("—")
	if first.Y != other.Y || first.X+first.W > other.X || h.MustFind("Cost").Y >= first.Y || h.MustFind("1,234").H >= first.H {
		t.Fatalf("wrong value alignment or scale: %v %v", first, other)
	}
	next := h.MustFind("1,234").Y
	value.Set("$4.50")
	detail.Set("Today")
	h.SettleFrames(3)
	if h.MustFind("$4.50").Y != first.Y || h.MustFind("Today").Y != h.MustFind("Unavailable").Y || h.MustFind("1,234").Y != next {
		t.Fatal("first note shifted adjacent values")
	}
	const long = "1,234,567,890.12 units"
	value.Set(long)
	detail.Set("Counted across several service regions")
	h.SetMode(theme.AppearanceBlack)
	h.Resize(260, 360)
	h.SettleFrames(3)
	text := h.MustAccessByRole(ui.RoleText, long)
	if math.Abs(float64(text.Bounds.H-first.H)) > .01 || text.Bounds.W > 130 || h.MustFind("1,234").Y <= next {
		t.Fatal("a long value must stay within its column and allow a wrapping note", text.Bounds, first, next, h.MustFind("1,234"))
	}
	h.AssertZeroIdleRepaints(100)
}

func TestStatisticKeepsItsPrimaryInk(t *testing.T) {
	ink := ui.NewSignal(s.Transparent)
	var primary s.Color
	h := testkit.New(t, func() {
		tok := theme.TokensOf().Peek()
		primary = tok.Text.Primary
		ui.Row().Style(s.TextColor(tok.Text.Secondary)).Children(func() {
			descriptions.Statistic("88%", descriptions.StatisticOptions{Color: ink.Get})
		})
	}, testkit.WithSize(220, 120))
	for _, c := range []s.Color{s.Transparent, {}} {
		ink.Set(c)
		h.SettleFrames(3)
		if !h.AreaHasColor(h.MustFind("88%"), primary, 4) {
			t.Errorf("missing primary value ink for %v", c)
		}
	}
}
