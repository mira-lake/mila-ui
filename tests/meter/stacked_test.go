package meter_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStackedReadingFullWidthAndUpdatesInPlace(t *testing.T) {
	mounted := ui.NewSignal(true)
	unknown := ui.NewSignal(false)
	meta := ui.NewSignal("6h")
	alert := ui.NewSignal(false)
	ref := 42.0
	var tertiary, warning s.Color

	h := testkit.New(t, func() {
		tokens := theme.TokensOf()
		tok := tokens.Peek()
		tertiary, warning = tok.Text.Tertiary, tok.Status.Warning.Text
		ui.Show(mounted, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceTight)).Children(func() {
				for _, label := range []string{"Storage", "Archive across all regions"} {
					meter.ReadingRow(0, 100, meter.ReadingRowOptions{
						Stacked: true, Label: prop.Str(label), Meta: meta.Get, MetaWidth: 76, MetaTooltip: prop.Str("At midnight"),
						Status:     func() { ui.Show(unknown.Get, func() { ui.Text("Paused") }) },
						ValueLabel: prop.Str("Left"), ValueText: prop.Str("100%"),
						ValueColor: func() s.Color {
							if alert.Get() {
								return tokens.Get().Status.Warning.Text
							}
							return s.Color{}
						},
						UnknownText: prop.Str("N/A"),
						Bar: meter.CapacityBarOptions{Unknown: unknown.Get, Size: meter.CapacityBarCompact,
							Reference: func() *float64 { return &ref }, Text: prop.Str("Elapsed 42%")},
					})
				}
			})
		})
	}, testkit.WithSize(520, 280))

	for _, width := range []float32{520, 330, 640} {
		h.Resize(width, 280)
		h.SettleFrames(3)
		first := h.MustAccessByRole(ui.RoleMeter, "Storage · 0.0% · Elapsed 42%")
		last := h.MustAccessByRole(ui.RoleMeter, "Archive across all regions · 0.0% · Elapsed 42%")
		if first.Now != 0 || first.Bounds.W < width-2 || first.Bounds.W != last.Bounds.W || first.Bounds.X != last.Bounds.X {
			t.Fatalf("stacked rails must span full width and align: width=%v first=%v last=%v", width, first.Bounds, last.Bounds)
		}
		heading, timeLbl, value := h.MustFind("Storage"), h.MustFind("6h"), h.MustFind("Left 100%")
		if heading.Y+heading.H > first.Bounds.Y || value.Y+value.H > first.Bounds.Y || timeLbl.Y+timeLbl.H > first.Bounds.Y {
			t.Fatalf("heading, value and time must share one header above the full-width rail: %v %v %v bar=%v", heading, value, timeLbl, first.Bounds)
		}
		if heading.X+heading.W > value.X || value.X+value.W > timeLbl.X || timeLbl.X+timeLbl.W > width+1 {
			t.Fatalf("header order or bounds invalid: %v %v %v", heading, value, timeLbl)
		}
	}

	if !h.AreaHasColor(h.MustFind("Left 100%"), tertiary, 8) {
		t.Fatal("default stacked value did not render with quiet Text.Tertiary ink")
	}

	alert.Set(true)
	h.SettleFrames(3)
	if !h.AreaHasColor(h.MustFind("Left 100%"), warning, 8) {
		t.Fatal("semantic ValueColor override did not apply to stacked row")
	}

	meta.Set("5h")
	unknown.Set(true)
	h.SettleFrames(3)
	if !h.HasExactText("Left N/A") || !h.HasExactText("Paused") || !h.HasExactText("5h") || h.HasExactText("Left 100%") {
		t.Fatal(h.Texts())
	}
	for _, node := range h.AccessAll() {
		if node.Role == ui.RoleMeter {
			t.Fatal("missing observation reported as measured zero")
		}
	}
	unknown.Set(false)
	alert.Set(false)
	testkit.Settle(t, h, 350)
	if !h.HasExactText("Left 100%") || h.HasExactText("Paused") {
		t.Fatal("missing state survived a new observation")
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}

func TestCapacityLegendTracksItsLabels(t *testing.T) {
	fill, tick := ui.NewSignal("Used"), ui.NewSignal("Elapsed")
	h := testkit.New(t, func() {
		meter.CapacityLegend(meter.CapacityLegendOptions{Fill: fill.Get, Reference: tick.Get})
	}, testkit.WithSize(300, 120))
	used, elapsed := h.MustFind("Used"), h.MustFind("Elapsed")
	if used.Y != elapsed.Y || used.X+used.W >= elapsed.X {
		t.Fatal("legend labels do not fit", used, elapsed)
	}
	fill.Set("")
	tick.Set("Target")
	h.SettleFrames(4)
	if h.MustFind("Target").X >= elapsed.X || h.HasExactText("Elapsed") {
		t.Fatal("hiding a legend item left a gap")
	}
	h.AssertZeroIdleRepaints(100)
}

func checkReadingTip(t *testing.T, h *testkit.Harness, used float64, label string) {
	t.Helper()
	h.SettleFrames(2)
	n := h.MustAccessByRole(ui.RoleMeter, label)
	if n.Now != used || n.Max != 100 {
		t.Errorf("unexpected native reading %v/%v", n.Now, n.Max)
	}
	h.MoveTo(ui.Point{X: n.Bounds.X + n.Bounds.W/2, Y: n.Bounds.Y + n.Bounds.H/2})
	h.Advance(time.Second)
	// The meter and the tooltip have separate nodes. Checking the
	// accessible meter alone misses a stale tooltip after an update.
	if _, ok := h.AccessByRole(ui.RoleText, label); !ok {
		t.Errorf("hover over %q shows %v", label, h.Texts())
	}
}

func TestStackedReadingKeepsOneBarDescription(t *testing.T) {
	used, note := ui.NewSignal(32.0), ui.NewSignal("Elapsed 42%")
	h := testkit.New(t, func() {
		meter.ReadingRow(used, 100, meter.ReadingRowOptions{
			Stacked: true, Label: prop.Str("Weekly"), ValueText: prop.Str("available"),
			Bar: meter.CapacityBarOptions{Text: note.Get},
		})
	}, testkit.WithSize(460, 160))
	checkReadingTip(t, h, 32, "Weekly · 32.0% · Elapsed 42%")
	used.Set(47)
	checkReadingTip(t, h, 47, "Weekly · 47.0% · Elapsed 42%")
	note.Set("")
	checkReadingTip(t, h, 47, "Weekly · 47.0% · available")
}

func TestReadingBarUsesHostValueOnlyOnce(t *testing.T) {
	note := ui.NewSignal("Used 32% · Elapsed 42%")
	h := testkit.New(t, func() {
		meter.ReadingRow(32, 100, meter.ReadingRowOptions{
			Stacked: true, Label: prop.Str("Weekly"), ValueText: prop.Str("68% left"),
			Bar: meter.CapacityBarOptions{Text: note.Get, TextIncludesValue: true},
		})
	}, testkit.WithSize(460, 160))
	checkReadingTip(t, h, 32, "Weekly · Used 32% · Elapsed 42%")
	note.Set("Used 32% · Elapsed 43%")
	checkReadingTip(t, h, 32, "Weekly · Used 32% · Elapsed 43%")
	note.Set("")
	checkReadingTip(t, h, 32, "Weekly · 32.0%")
}

func TestReadingValueInkFallbacks(t *testing.T) {
	color := ui.NewSignal(s.Transparent)
	var primary, tertiary, accent s.Color
	h := testkit.New(t, func() {
		tok := theme.TokensOf().Peek()
		primary, tertiary, accent = tok.Text.Primary, tok.Text.Tertiary, tok.Accent.Blue.Text
		ui.Column().Style(s.Width(s.Fill), s.TextColor(tok.Text.Secondary)).Children(func() {
			meter.ReadingRow(88, 100, meter.ReadingRowOptions{
				Label: prop.Str("Inline"), ValueText: prop.Str("88 GB"), ValueColor: color.Get,
			})
			meter.ReadingRow(88, 100, meter.ReadingRowOptions{
				Stacked: true, Label: prop.Str("Stacked"), ValueText: prop.Str("88%"), ValueColor: color.Get,
			})
		})
	}, testkit.WithSize(480, 210))
	for _, ink := range []s.Color{s.Transparent, {}, s.RGBA(244, 55, 80, 0), accent} {
		color.Set(ink)
		h.SettleFrames(3)
		wantInline, wantStacked := primary, tertiary
		if ink == accent {
			wantInline, wantStacked = accent, accent
		}
		if !h.AreaHasColor(h.MustFind("88 GB"), wantInline, 5) {
			t.Errorf("inline row with %v lost its ink", ink)
		}
		if !h.AreaHasColor(h.MustFind("88%"), wantStacked, 6) {
			t.Errorf("stacked row with %v lost its ink", ink)
		}
	}

	darkAccent := theme.Resolve(theme.AppearanceDark, false).Status.Warning.Text
	color.Set(s.LightDark(s.Transparent, darkAccent))
	h.SettleFrames(3)
	if !h.AreaHasColor(h.MustFind("88 GB"), primary, 5) {
		t.Errorf("inline row with LightDark(Transparent, dark) lost its light fallback ink")
	}
	if !h.AreaHasColor(h.MustFind("88%"), tertiary, 6) {
		t.Errorf("stacked row with LightDark(Transparent, dark) lost its light fallback ink")
	}
}

func TestStackedReadingLightDarkFallbackAndNarrowMeta(t *testing.T) {
	mounted := ui.NewSignal(true)
	metaFixed := ui.NewSignal("2d")
	metaAuto := ui.NewSignal("4h")

	lightTok := theme.Resolve(theme.AppearanceLight, false)
	darkTok := theme.Resolve(theme.AppearanceDark, false)
	lightTertiary := lightTok.Text.Tertiary
	darkWarning := darkTok.Status.Warning.Text
	lightDarkColor := s.LightDark(s.Transparent, darkWarning)
	ink := ui.NewSignal(lightDarkColor)

	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceTight)).Children(func() {
				meter.ReadingRow(40, 100, meter.ReadingRowOptions{
					Stacked:    true,
					Label:      prop.Str("Very long multi-word workspace capacity heading that must stay single line"),
					ValueText:  prop.Str("60%"),
					ValueColor: ink.Get,
					Meta:       metaFixed.Get,
					MetaWidth:  140,
					Bar:        meter.CapacityBarOptions{Size: meter.CapacityBarCompact},
				})
				meter.ReadingRow(50, 100, meter.ReadingRowOptions{
					Stacked:   true,
					Label:     prop.Str("Sibling"),
					ValueText: prop.Str("50%"),
					Meta:      prop.Str("6d"),
					MetaWidth: 140,
					Bar:       meter.CapacityBarOptions{Size: meter.CapacityBarCompact},
				})
				meter.ReadingRow(30, 100, meter.ReadingRowOptions{
					Stacked:   true,
					Label:     prop.Str("AutoMeta"),
					ValueText: prop.Str("70%"),
					Meta:      metaAuto.Get,
					Bar:       meter.CapacityBarOptions{Size: meter.CapacityBarCompact},
				})
			})
		})
	}, testkit.WithSize(460, 220))

	// Compare the same glyphs against an explicit ink. A small glyph
	// need not contain a single fully covered pixel.
	checkInk := func(want s.Color) bool {
		t.Helper()
		bounds := h.MustFind("60%")
		before := testkit.CropRGBA(h.Image(), bounds)
		ink.Set(h.Tokens().Peek().Text.Primary)
		h.SettleFrames(3)
		if testkit.ImagesEqual(before, testkit.CropRGBA(h.Image(), bounds)) {
			t.Fatal("value did not respond to a different ink")
		}
		ink.Set(want)
		h.SettleFrames(3)
		equal := testkit.ImagesEqual(before, testkit.CropRGBA(h.Image(), bounds))
		ink.Set(lightDarkColor)
		h.SettleFrames(3)
		return equal
	}
	if !checkInk(lightTertiary) {
		t.Fatal("LightDark transparent light branch did not fall back to Text.Tertiary")
	}

	// Clearing Meta with fixed MetaWidth keeps Value aligned with sibling; auto Meta hides cleanly.
	valAutoBefore := h.MustFind("70%")
	metaFixed.Set("")
	metaAuto.Set("")
	h.SettleFrames(3)
	valFixedAfter := h.MustFind("60%")
	siblingVal := h.MustFind("50%")
	if valFixedAfter.X+valFixedAfter.W != siblingVal.X+siblingVal.W {
		t.Fatalf("empty Meta with fixed MetaWidth broke Value alignment: %v vs %v", valFixedAfter, siblingVal)
	}
	if valAutoAfter := h.MustFind("70%"); valAutoAfter.X <= valAutoBefore.X {
		t.Fatalf("empty auto Meta did not hide and release space: before=%v after=%v", valAutoBefore, valAutoAfter)
	}

	// Switch to Dark mode: LightDark resolves to darkWarning.
	h.SetMode(theme.AppearanceDark)
	h.SettleFrames(3)
	if !checkInk(darkWarning) {
		t.Fatal("LightDark dark branch did not apply warning ink")
	}

	// Narrow width smaller than MetaWidth: single-line label must not wrap and values stay in bounds.
	metaFixed.Set("2d 18h")
	h.Resize(180, 220)
	h.SettleFrames(3)
	longLbl := h.MustFind("Very long multi-word workspace capacity heading that must stay single line")
	narrowVal := h.MustFind("60%")
	narrowMeta := h.MustFind("2d 18h")
	if longLbl.H > 22 {
		t.Fatalf("stacked label wrapped to multiple lines: %v", longLbl)
	}
	if narrowVal.X+narrowVal.W > 181 || narrowMeta.X+narrowMeta.W > 181 {
		t.Fatalf("stacked row overflowed narrow container (180px): val=%v meta=%v", narrowVal, narrowMeta)
	}

	testkit.Settle(t, h, 350)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
