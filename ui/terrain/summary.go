package terrain

import (
	"fmt"
	"math"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func terrainSummary(s *ActivityTerrainState, o ActivityTerrainOptions, m *terrainMotion, wide, narrow bool, ownUnavailable, unavailablePeek func() bool, revision ui.Reader[uint64]) {
	c := ui.Current()
	tokens := theme.TokensOf()
	stats := ui.Column().Style(mygostyle.Gap(16), mygostyle.MinWidth(0))
	if wide {
		stats.Style(mygostyle.Width(210), mygostyle.NoShrink(true), mygostyle.Padding(8, 0, 0, 20), mygostyle.BorderWidth(0, 0, 0, 1), paintutil.BorderHairline(tokens))
	} else {
		stats.Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(16, 0, 0, 0), mygostyle.BorderWidth(1, 0, 0, 0), paintutil.BorderHairline(tokens))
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
				ui.Text(func() string {
					revision.Get()
					key := "terrainTotal"
					if s.summary.KnownHours < 168 {
						key = "terrainKnownTotal"
					}
					return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
				}).Style(paintutil.Caption(tokens))
				motion.NumericText(value, amount, motion.NumericOptions{
					Animation:            &ui.Animation{Duration: 350 * time.Millisecond},
					InheritFontFeatures:  true,
					AnimateFormatChanges: true,
					RollUpOnly:           true,
				}).Style(mygostyle.FontSize(26), mygostyle.FontWeight(600), mygostyle.NoWrap(true), paintutil.PrimaryText(tokens))
				mount.Text(o.Unit, paintutil.Caption(tokens))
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
				ui.Text(i18n.Live(c, "terrainBusiest")).Style(paintutil.Caption(tokens))
				ui.Text(s.adopted.days[busiest]).Style(paintutil.BodySize(tokens), mygostyle.FontWeight(500))
				ui.Text(func() string {
					return terrainQuantityText(terrainValue(o, s.summary.DayTotals[busiest]), prop.ReadText(o.Unit))
				}).Style(paintutil.Caption(tokens))
			})
		}
		peaksBlock := func() {
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MaxWidth(260), mygostyle.MinWidth(0), mygostyle.Gap(4)).Children(func() {
				ui.Text(i18n.Live(c, "terrainPeaks")).Style(paintutil.Caption(tokens), mygostyle.Margin(4, 0, 4, 0))
				ui.Show(func() bool { revision.Get(); return s.summary.ActiveHours == 0 }, func() {
					ui.Text(i18n.Live(c, "terrainNoPeak")).Style(paintutil.Caption(tokens))
				})
				// Keep focus and native button identity with the hour as ranks change.
				mount.ForStrings(func() []string {
					revision.Get()
					ids := make([]string, min(len(s.peaks), s.summary.ActiveHours))
					for i := range ids {
						ids[i] = s.peaks[i].ID
					}
					return ids
				}, func(hourID string) {
					current := func() int {
						revision.Get()
						for _, hour := range s.peaks {
							if hour.ID == hourID {
								return hour.Day*24 + hour.Hour
							}
						}
						return -1
					}
					on := ui.NewSignal(false).OwnedWrite()
					readers.WatchBool(func() bool { cell := current(); return m.fly.Get() == cell && cell >= 0 }, func(v, _ bool) { on.Set(v) })
					label := func() string { return terrainHourLabel(s, current(), o, prop.ReadText(o.Unit)) }
					button.ToggleButton(on, label, button.Options{
						Style: button.Style{
							Size:    button.Small,
							Variant: button.Quiet,
						},
						Content: func() {
							ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(theme.SpaceInline)).Children(func() {
								ui.Box().Style(
									mygostyle.Width(6),
									mygostyle.Height(6),
									mygostyle.Radius(theme.RadiusPill),
									mygostyle.NoShrink(true),
									mygostyle.Background(func() mygostyle.Color {
										if s.selSig.Get() != hourID {
											return mygostyle.Transparent
										}
										tok := tokens.Get()
										if ownUnavailable() {
											return tok.Disabled.Icon
										}
										return tok.Selection.Mark
									}),
								).AccessHidden(true)
								ui.Text(func() string {
									cell := current()
									if cell < 0 {
										return ""
									}
									return fmt.Sprintf("%s %02d:00", s.adopted.days[cell/24], cell%24)
								}).Style(paintutil.CaptionSize(tokens), mygostyle.Grow(1), mygostyle.MinWidth(0))
								ui.Text(func() string {
									cell := current()
									if cell < 0 {
										return ""
									}
									return terrainValue(o, s.adopted.hours[cell].Value)
								}).Style(paintutil.CaptionSize(tokens), mygostyle.FontWeight(500), mygostyle.NoWrap(true))
							})
						},
					}).Disabled(ownUnavailable).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(7, 6)).OnChange(func() {
						cell := ui.Untrack(current)
						if !unavailablePeek() && cell >= 0 && s.adopted.hours[cell].ID == hourID {
							m.keyboard = true
							m.activate(s, cell, o)
							m.refresh()
						}
					})
				})
			})
		}
		if wide {
			totalBlock()
			peaksBlock()
			ui.Dynamic(func() { revision.Get(); busiestBlock() })
		} else {
			line := ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(24), mygostyle.Align(mygostyle.Start))
			if narrow {
				line.Style(mygostyle.Direction(mygostyle.Vertical), mygostyle.Align(mygostyle.Stretch), mygostyle.Gap(16))
			}
			line.Children(func() { totalBlock(); ui.Dynamic(func() { revision.Get(); busiestBlock() }) })
			peaksBlock()
		}
	})
}
