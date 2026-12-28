package quotapool

import (
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type reading struct {
	proj      metercore.WindowProjection
	text, tip string
}

func projectReading(locale string, warnAt, dangerAt float64, w Window, mode DisplayMode) reading {
	proj := metercore.ProjectWindow(metercore.WindowInput{
		ID:         w.ID,
		Label:      w.Label,
		Remaining:  w.Remaining,
		Unknown:    w.Unknown,
		ValueText:  w.ValueText,
		ValueLabel: w.ValueLabel,
		Elapsed:    w.Elapsed,
		Detail:     w.Detail,
		Meta:       w.Meta,
		WarnAt:     w.WarnAt,
		DangerAt:   w.DangerAt,
	}, warnAt, dangerAt, metercore.DisplayMode(mode))

	var elapsedText string
	if proj.HasElapsed {
		elapsedText = i18n.TextFor(locale, "quotaPoolCycleElapsed", map[string]any{"percent": proj.ElapsedRounded})
	}

	var activeTip, otherTip, activeScale string
	if proj.Tier != metercore.HealthUnknown {
		if proj.IsRemaining {
			activeScale = i18n.TextFor(locale, "quotaPoolLeft", nil)
			activeTip = i18n.TextFor(locale, "quotaPoolRemainingTip", map[string]any{"value": proj.ActivePercentText})
			otherTip = i18n.TextFor(locale, "quotaPoolUsedTip", map[string]any{"value": proj.UsedPercentText})
		} else {
			activeScale = i18n.TextFor(locale, "quotaPoolUsed", nil)
			activeTip = i18n.TextFor(locale, "quotaPoolUsedTip", map[string]any{"value": proj.ActivePercentText})
			otherTip = i18n.TextFor(locale, "quotaPoolRemainingTip", map[string]any{"value": proj.RemainingPercentText})
		}
	}

	// Explicit semantic reading for CapacityBar so screen readers unambiguously
	// match the plotted scale with its complement and cycle elapsed.
	var readingBuf [3]string
	readingParts := readingBuf[:0]
	if proj.Tier == metercore.HealthUnknown {
		readingParts = append(readingParts, i18n.TextFor(locale, "quotaPoolUnknown", nil))
	} else {
		readingParts = append(readingParts, activeScale, otherTip)
	}
	if proj.HasElapsed {
		readingParts = append(readingParts, elapsedText)
	}
	barText := strings.Join(readingParts, " · ")

	var tipBuf [6]string
	tipParts := tipBuf[:0]
	if w.Label != "" {
		tipParts = append(tipParts, w.Label)
	}
	if proj.Tier == metercore.HealthUnknown {
		tipParts = append(tipParts, i18n.TextFor(locale, "quotaPoolUnknown", nil))
	} else {
		tipParts = append(tipParts, activeTip, otherTip)
	}
	if proj.HasElapsed {
		tipParts = append(tipParts, elapsedText)
	}
	if w.Detail != "" {
		tipParts = append(tipParts, w.Detail)
	}
	if w.Meta != "" {
		tipParts = append(tipParts, w.Meta)
	}
	barTip := strings.Join(tipParts, " · ")

	return reading{proj, barText, barTip}
}

func resolvedGroups(locale string, pool Pool) []Group {
	if len(pool.Groups) > 0 {
		return pool.Groups
	}
	wins := []Window{
		{
			ID:        "primary",
			Label:     i18n.TextFor(locale, "quotaPoolPrimaryWindow", nil),
			Remaining: pool.Primary,
			Unknown:   pool.PrimaryUnknown,
			Color:     pool.Color,
			WarnAt:    pool.WarnAt,
			DangerAt:  pool.DangerAt,
		},
	}
	if pool.HasSecondary {
		wins = append(wins, Window{
			ID:        "secondary",
			Label:     i18n.TextFor(locale, "quotaPoolSecondaryWindow", nil),
			Remaining: pool.Secondary,
			Unknown:   pool.SecondaryUnknown,
			Color:     pool.SecondaryColor,
			WarnAt:    pool.WarnAt,
			DangerAt:  pool.DangerAt,
		})
	}
	return []Group{{ID: "default", Windows: wins}}
}

type cardRowKey metercore.OccurrenceKey

// String returns the compact key shown in the automation tree.
func (k cardRowKey) String() string {
	return keyutil.HashKey("quota-card-", strconv.FormatBool(k.Explicit), k.ID, strconv.Itoa(k.Occ))
}

type occurrenceTable struct {
	keys    []string
	index   map[string]int
	rows    []metercore.OccurrenceKey
	groups  []Group
	windows []Window
}

func occurrenceSource(read func() ([]Group, []Window)) ui.Reader[*occurrenceTable] {
	var table *occurrenceTable
	return readers.MemoFunc(func() *occurrenceTable {
		groups, windows := read()
		if table != nil && len(groups) == len(table.groups) && len(windows) == len(table.windows) {
			if sameGroups(groups, table.groups) && slices.EqualFunc(windows, table.windows, sameWindow) {
				return table
			}
			if slices.EqualFunc(groups, table.groups, func(a, b Group) bool { return a.ID == b.ID }) && slices.EqualFunc(windows, table.windows, func(a, b Window) bool { return a.ID == b.ID }) {
				next := *table
				next.groups, next.windows = groups, windows
				table = &next
				return table
			}
		}
		table = occurrences(groups, windows)
		return table
	}, func(a, b *occurrenceTable) bool { return a == b })
}

func occurrences(groups []Group, windows []Window) *occurrenceTable {
	ids := make([]string, len(groups)+len(windows))
	for i, g := range groups {
		ids[i] = g.ID
	}
	for i, w := range windows {
		ids[i] = w.ID
	}
	keys, _ := metercore.ResolveOccurrenceKeys(nil, nil, ids)
	table := &occurrenceTable{keys: make([]string, len(keys)), index: make(map[string]int, len(keys)), rows: keys, groups: groups, windows: windows}
	for i, k := range keys {
		id := cardRowKey(k).String()
		table.keys[i], table.index[id] = id, i
	}
	return table
}

func eachOccurrence(prefix string, data ui.Reader[*occurrenceTable], render func(string, string)) {
	mount.ForStrings(func() []string { return data.Get().keys }, func(id string) {
		rows := data.Peek()
		render(cardOccurrenceKeyString(prefix, rows.rows[rows.index[id]]), id)
	})
}

func (card *detail) groups() {
	groups := occurrenceSource(func() ([]Group, []Window) {
		return resolvedGroups(i18n.ResolveLocaleIn(card.c), card.pool.Get()), nil
	})
	var curThresholds [2]float64
	var hasThresholds bool
	thresholdsVer := readers.VersionMemo(func() bool {
		p := card.pool.Get()
		next := [2]float64{p.WarnAt, p.DangerAt}
		if !hasThresholds || !equalNumber(curThresholds[0], next[0]) || !equalNumber(curThresholds[1], next[1]) {
			curThresholds = next
			hasThresholds = true
			return true
		}
		return false
	})
	thresholds := func() [2]float64 {
		thresholdsVer.Get()
		return curThresholds
	}
	resets := card.resetClock(groups)
	tokens := card.host.tokens
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(13)).Children(func() {
		eachOccurrence("group", groups, func(key, id string) {
			group := func() Group {
				t := groups.Get()
				if i, ok := t.index[id]; ok {
					return t.groups[i]
				}
				return Group{}
			}
			afterFirst := func() bool { return groups.Get().index[id] > 0 }
			ui.Show(afterFirst, func() { divider.Divider(divider.Options{Hairline: true, Decorative: true}) })
			ui.Column().Key(key).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Baseline), s.Gap(6)).
					Hidden(func() bool {
						return group().Title == "" && group().Subtitle == ""
					}).Children(func() {
					ui.Text(func() string { return group().Title }).Hidden(func() bool { return group().Title == "" }).Style(
						s.MinWidth(0), s.Shrink(1), s.SingleLine(true), s.Ellipsis("…"), s.FontWeight(600),
						paintutil.CaptionSize(tokens), paintutil.PrimaryText(tokens))
					ui.Text(func() string { return group().Subtitle }).Hidden(func() bool { return group().Subtitle == "" }).Style(
						s.Grow(1), s.Basis(0), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.TextAlign(s.End),
						paintutil.Caption(tokens))
				})
				windows := occurrenceSource(func() ([]Group, []Window) { return nil, group().Windows })
				eachOccurrence("window", windows, func(key, id string) {
					var current Window
					version := readers.VersionMemo(func() bool {
						t := windows.Get()
						if i, ok := t.index[id]; ok {
							next := t.windows[i]
							if !sameWindow(current, next) {
								current = next
								return true
							}
						}
						return false
					})
					card.window(key, resets, thresholds, func() Window {
						version.Get()
						return current
					})
				})
			})
		})
	})
}

func (card *detail) window(key string, resets func() resetClock, thresholds func() [2]float64, win func() Window) {
	tokens := card.host.tokens
	data := readers.MemoFunc(func() *reading {
		th := thresholds()
		value := projectReading(i18n.ResolveLocaleIn(card.c), th[0], th[1], win(), card.mode())
		return &value
	}, func(a, b *reading) bool { return *a == *b })
	label := func() string { return win().Label }
	note := func() string { return data.Get().proj.InlineNote }
	caption := s.Of(s.SingleLine(true), paintutil.CaptionSize(tokens), s.LineHeight(theme.LineHeightCaption))
	muted := s.Of(caption, paintutil.MutedText(tokens))
	window := ui.Column().Key(key).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(5))
	window.Children(func() {
		row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Baseline), s.Gap(theme.SpaceControl))
		row.Children(func() {
			ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Overflow(s.Clip), s.Align(s.Baseline), s.Gap(5)).Children(func() {
				ui.Text(label).Style(caption, s.MinWidth(0), s.Shrink(2), s.Ellipsis("…"), s.FontWeight(500))
				ui.Text("·").Style(muted, s.NoShrink(true)).Hidden(func() bool { return note() == "" }).AccessHidden(true)
				ui.Text(note).Style(muted, s.MinWidth(0), s.Shrink(1), s.Ellipsis("…")).Hidden(func() bool { return note() == "" })
			})
			ui.Row().Style(s.MinWidth(0), s.Shrink(1), s.Align(s.Baseline), s.Gap(theme.SpaceInline)).Children(func() {
				ui.Text(func() string { return win().ValueLabel }).Style(muted, s.MinWidth(0), s.Shrink(2), s.Ellipsis("…")).Hidden(func() bool { return win().ValueLabel == "" })
				ui.Text(func() string { return data.Get().proj.ValueText }).Style(caption, s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"), s.FontWeight(600), s.FontFeatures("tnum"))
			})
			card.resetColumn(window, win, resets, muted)
		})
		var bar ui.Element
		theme.WithReducedMotion(card.still, func() {
			bar = meter.CapacityBar(
				func() float64 { return data.Get().proj.BarValue },
				100.0,
				meter.CapacityBarOptions{
					Label:   label,
					Text:    func() string { return data.Get().text },
					Unknown: func() bool { return data.Get().proj.Tier == metercore.HealthUnknown },
					Reference: func() *float64 {
						d := data.Get()
						if !d.proj.HasElapsed {
							return nil
						}
						return &d.proj.ReferenceMarker
					},
					Color: func() s.Color {
						tok := tokens.Get()
						return detailBarTone(tok, data.Get().proj.Tier, win().Color)
					},
					Size: meter.CapacityBarCompact,
				},
			)
		}).Style(s.Width(s.Fill), s.MinWidth(0))
		// Keep the meter's own live tooltip description separate from
		// the elapsed marker and the expanded reading.
		bar.Children(func() {
			track := ui.Box().Style(s.Position(s.Absolute), s.Insets(0)).AccessHidden(true)
			size := bar.Size()
			overTick := ui.NewSignal(false)
			track.Children(func() {
				const tickWidth = 12
				tick := ui.Box().Key("elapsed-tick").Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(tickWidth),
					s.Left(func() s.Length {
						marker := data.Get().proj.ReferenceMarker
						if card.host.rtl.Get() {
							marker = 100 - marker
						}
						x, _ := metercore.ElapsedTickLeft(size.Get().Width, marker, tickWidth)
						return s.Px(x)
					})).Hidden(func() bool { return !data.Get().proj.HasElapsed }).AccessHidden(true)
				tick.OnHover(overTick.Set)
			})

			hint := func() string {
				if !overTick.Get() || !data.Get().proj.HasElapsed {
					return data.Get().tip
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(card.c), "quotaPoolCycleElapsedTip", map[string]any{"percent": data.Get().proj.ElapsedRounded})
			}
			track.OnPointerMove(func(_, _ float32) { card.moveToTip() }).TooltipPlacement(edgePlacement(false, theme.SpaceInline))
			ui.TooltipBase(track, hint, func(tip ui.Element) {
				card.prepareTip(tip)
				card.placeReadingTip(tip, window)
			})
		})
	})
}

func edgePlacement(rtl bool, gap float32) ui.Placement {
	side := ui.SideRight
	if rtl {
		side = ui.SideLeft
	}
	return ui.Placement{Side: side, Align: s.Center, Offset: gap}
}

// Use the native layer's measured size. Only the visible hint follows
// layout, including scroll and card motion, without requesting idle frames.
func (card *detail) placeReadingTip(tip, window ui.Element) {
	pose := ui.NewSignal(s.Transform{})
	ready := ui.NewSignal(float32(0))
	tip.Style(ui.LivePose(pose), ui.LiveOpacity(ready))
	ui.AfterFrame(func() {
		box, row, b := card.root.Bounds(), window.Bounds(), tip.LayoutBounds()
		if box.Empty() || row.Empty() || b.Empty() {
			return
		}
		view := card.c.Size().Peek()
		// Reserve the native tip width so moving between the marker and
		// the longer reading does not switch edges on narrow cards.
		const gap, maxWidth = theme.SpaceInline, 320
		left, right := box.X, view.Width-box.X-box.W
		above, below := box.Y, view.Height-box.Y-box.H
		vertical := max(above, below) >= b.H+2*gap
		room := b.W + 2*gap
		if vertical {
			room = max(room, maxWidth+2*gap)
		}
		x := box.X + box.W + gap
		y := max(gap, min(row.Center().Y-b.H/2, view.Height-b.H-gap))
		if max(left, right) >= room {
			if right < room || card.host.rtl.Peek() && left >= room {
				x = box.X - gap - b.W
			}
		} else {
			margin := min(gap, (view.Width-b.W)/2)
			x = max(margin, min(box.Center().X-b.W/2, view.Width-b.W-margin))
			anchor := box
			up := above >= b.H+2*gap && (below < b.H+2*gap || row.Center().Y < box.Center().Y)
			if !vertical {
				// No free edge. Keep the entire active window clear.
				anchor = row
				up = row.Y > view.Height-row.Y-row.H
			}
			y = anchor.Y + anchor.H + gap
			if up {
				y = anchor.Y - gap - b.H
			}
		}
		pose.Set(s.Transform{X: x - b.X, Y: y - b.Y})
		ready.Set(1)
	})
}
