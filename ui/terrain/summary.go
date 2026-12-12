package terrain

import (
	"math"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func terrainSummary(s *ActivityTerrainState, o ActivityTerrainOptions, m *terrainMotion, wide, narrow bool, reduced, unavailable func() bool, revision ui.Reader[uint64]) {

	tokens := theme.TokensOf()
	tok := tokens.Get()
	stats := ui.Column().Style(mygostyle.Gap(16), mygostyle.MinWidth(0))
	if wide {
		stats.Style(mygostyle.Width(210), mygostyle.NoShrink(true), mygostyle.Padding(8, 0, 0, 20), mygostyle.BorderWidth(0, 0, 0, 1), mygostyle.BorderColor(tok.Border.Hairline))
	} else {
		stats.Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(16, 0, 0, 0), mygostyle.BorderWidth(1, 0, 0, 0), mygostyle.BorderColor(tok.Border.Hairline))
	}
	stats.Children(func() {
		totalBlock := func() {
			block := ui.Column().Style(mygostyle.MinWidth(0), mygostyle.Gap(6))
			if !wide && !narrow {
				block.Style(mygostyle.Grow(1))
			}
			block.Children(func() {
				amount := func() float64 {
					revision.Get()
					if s.summary.KnownHours == 0 {
						return math.NaN()
					}
					return s.summary.Total
				}
				value := func() string {
					v := amount()
					if math.IsNaN(v) {
						return "—"
					}
					return terrainValue(o, v)
				}
				ui.Dynamic(func() {
					revision.Get()
					tok := tokens.Get()
					key := "terrainTotal"
					if s.summary.KnownHours < 168 {
						key = "terrainKnownTotal"
					}
					ui.Text(i18n.Text(key, nil)).Style(mygostyle.FontSize(tok.Typography.Caption), mygostyle.TextColor(tok.Text.Tertiary))
				})
				motion.NumericText(value, amount, motion.NumericOptions{
					Animation:            &ui.Animation{Duration: 350 * time.Millisecond},
					InheritFontFeatures:  true,
					AnimateFormatChanges: true,
					RollUpOnly:           true,
					ReduceMotionFunc:     func() bool { return reduced() || unavailable() },
				}).Style(mygostyle.FontSize(26), mygostyle.FontWeight(600), mygostyle.NoWrap(true), mygostyle.TextColor(tok.Text.Primary))
				ui.Text(o.UnitFunc).Style(mygostyle.FontSize(tok.Typography.Caption), mygostyle.TextColor(tok.Text.Tertiary))
			})
		}
		busiestBlock := func() {
			if s.summary.ActiveHours == 0 {
				return
			}
			busiest := 0
			for day, value := range s.summary.DayTotals {
				if value > s.summary.DayTotals[busiest] {
					busiest = day
				}
			}
			block := ui.Column().Style(mygostyle.MinWidth(0), mygostyle.Gap(6))
			if !wide && !narrow {
				block.Style(mygostyle.Grow(1))
			}
			block.Children(func() {
				ui.Text(i18n.Text("terrainBusiest", nil)).Style(mygostyle.FontSize(tok.Typography.Caption), mygostyle.TextColor(tok.Text.Tertiary))
				ui.Text(s.adopted.days[busiest]).Style(mygostyle.FontSize(tok.Typography.Body), mygostyle.FontWeight(500))
				ui.Text(func() string {
					return terrainValue(o, s.summary.DayTotals[busiest]) + " " + o.UnitFunc()
				}).Style(mygostyle.FontSize(tok.Typography.Caption), mygostyle.TextColor(tok.Text.Tertiary))
			})
		}
		peaksBlock := func() {
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MaxWidth(260), mygostyle.MinWidth(0), mygostyle.Gap(4)).Children(func() {
				ui.Text(i18n.Text("terrainPeaks", nil)).Style(mygostyle.FontSize(tok.Typography.Caption), mygostyle.TextColor(tok.Text.Tertiary), mygostyle.Margin(4, 0, 4, 0))
				if s.summary.ActiveHours == 0 {
					ui.Text(i18n.Text("terrainNoPeak", nil)).Style(mygostyle.FontSize(tok.Typography.Caption), mygostyle.TextColor(tok.Text.Tertiary))
				}
				for _, hour := range s.peaks[:min(len(s.peaks), s.summary.ActiveHours)] {
					cell := hour.Day*24 + hour.Hour
					on := ui.NewSignal(m.Fly == cell).OwnedWrite()
					ui.Watch(func() bool { return m.fly.Get() == cell }, func(v, _ bool) { on.Set(v) })

					label := func() string { return terrainHourLabel(s, cell, o, o.UnitFunc()) }
					button.ToggleButton(on, label, button.Options{
						Style: button.Style{
							Size:             button.Small,
							Variant:          button.Quiet,
							DisabledFunc:     unavailable,
							ReduceMotionFunc: reduced,
						},
						Content: func() {
							ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(theme.SpaceInline)).Children(func() {
								ui.Textf("%s %02d:00", s.adopted.days[hour.Day], hour.Hour).Style(mygostyle.FontSize(tok.Typography.Caption), mygostyle.Grow(1), mygostyle.MinWidth(0))
								ui.Text(terrainValue(o, hour.Value)).Style(mygostyle.FontSize(tok.Typography.Caption), mygostyle.FontWeight(500), mygostyle.NoWrap(true))
							})
						},
					}).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(7, 6)).OnChange(func() {
						if !unavailable() && s.adopted.hours[cell].ID == hour.ID {
							m.keyboard = true
							m.activate(s, cell, o)
							m.refresh()
						}
					})
				}
			})
		}
		if wide {
			totalBlock()
			ui.Dynamic(func() { revision.Get(); peaksBlock() })
			ui.Dynamic(func() { revision.Get(); busiestBlock() })
		} else {
			line := ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(24), mygostyle.Align(mygostyle.Start))
			if narrow {
				line.Style(mygostyle.Direction(mygostyle.Vertical), mygostyle.Align(mygostyle.Stretch), mygostyle.Gap(16))
			}
			line.Children(func() { totalBlock(); ui.Dynamic(func() { revision.Get(); busiestBlock() }) })
			ui.Dynamic(func() { revision.Get(); peaksBlock() })
		}
	})
}
