package sidebar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// StyleNavigationRow gives sidebar destinations and tree rows a shared 34-DIP
// full-width hit/hover/selection geometry. Apply before adding row content.
func StyleNavigationRow[B ui.BoolValue](row ui.Element, depth int, selected B) ui.Element {
	return navrow.StyleNavigationRow(row, depth, selected)
}

func sidebarBadgeOptions(v badge.Item) badge.Options {
	var iconFn func() *ui.SVG
	if v.Icon != nil {
		ic := v.Icon
		iconFn = func() *ui.SVG { return ic }
	}
	var presFn func() badge.BadgePresence
	if v.Presence != badge.PresenceNone {
		p := v.Presence
		presFn = func() badge.BadgePresence { return p }
	}
	var toneFn func() badge.Tone
	if v.Tone != 0 {
		t := v.Tone
		toneFn = func() badge.Tone { return t }
	}
	var colFn func() s.Color
	if v.Color.IsSet() {
		col := v.Color
		colFn = func() s.Color { return col }
	}
	var cutFn func() s.Color
	if v.CutoutColor.IsSet() {
		cut := v.CutoutColor
		cutFn = func() s.Color { return cut }
	}
	return badge.Options{
		Max:         v.Max,
		ShowZero:    v.ShowZero,
		Text:        prop.Str(v.Text),
		Icon:        iconFn,
		Subtle:      v.Subtle,
		Dot:         v.Dot,
		Presence:    presFn,
		Invisible:   prop.Flag(v.Invisible),
		Tone:        toneFn,
		Color:       colFn,
		Size:        v.Size,
		Anchor:      v.Anchor,
		Overlap:     v.Overlap,
		Offset:      v.Offset,
		CutoutColor: cutFn,
		NoCutout:    v.NoCutout,
		Label:       prop.Str(v.Label),
		Decorative:  v.Decorative,
	}
}

// Keep the value snapshot separate from the host's mutable badge pointer.
func mountSmallBadge(read func() *badge.Item, build func(badge.Item)) {
	var cur badge.Item
	ver := readers.VersionMemo(func() bool {
		src := read()
		if src == nil || *src == cur {
			return false
		}
		cur = *src
		return true
	})
	ui.Dynamic(func() {
		ver.Get()
		bo := cur
		bo.Size = badge.Small
		bo.Decorative = true
		readers.Untrack(func() { build(bo) })
	})
}

func (v *navView) mountNavigationBadges(item func() navItem) {
	disabled := func() bool { return item().disabled || v.disReader.Get() }
	mountInlineBadge := func(read func() *badge.Item) {
		ui.Show(func() bool { return read() != nil }, func() {
			mountSmallBadge(read, func(bo badge.Item) {
				bo.NoCutout = true
				badge.Count(bo.Count, sidebarBadgeOptions(bo)).Disabled(disabled).IgnoreInput(true)
			})
		})
	}
	mountInlineBadge(func() *badge.Item {
		n := item().node()
		if n.Icon != nil {
			return nil
		}
		return n.IconBadge
	})
	mountInlineBadge(func() *badge.Item { return item().node().TrailingBadge })

	ui.Show(func() bool { return item().node().Badge != "" }, func() {
		ui.Text(func() string { return item().node().Badge }).Style(
			s.FontSize(func() float32 { return v.tokens.Get().Typography.Caption - 0.5 }),
			s.FontFeatures("tnum"),
			s.TextColor(func() s.Color {
				it, tok := item(), v.tokens.Get()
				if it.disabled || v.disReader.Get() {
					return tok.Disabled.Text
				}
				if it.selected {
					return tok.Text.Secondary
				}
				return tok.Text.Muted
			}),
			s.NoShrink(true),
		).IgnoreInput(true).AccessHidden(true)
	})

	ui.Show(func() bool { return item().node().Status != "" }, func() {
		ui.Dynamic(func() {
			tok := v.tokens.Get()
			black := tok.Traits.StrokeElevation
			tone := tok.TintTone(tok.Accent.Blue, theme.Tint{})
			opts := tag.Options{
				Tone:       func() tag.Tone { return tag.Neutral },
				Size:       tag.Micro,
				Borderless: !black,
			}
			statusBg := tone.Surface
			if black {
				statusBg = tok.Surface.Canvas
			} else {
				mark := tone.Mark
				opts.Color = func() s.Color { return mark }
			}
			chip := tag.Tag(func() string { return item().node().Status }, opts).Disabled(disabled).Style(s.Height(18), s.Padding(0, 6), s.Justify(s.Center), s.Background(statusBg)).IgnoreInput(true).AccessHidden(true)
			if black {
				chip.Style(s.BorderWidth(1), s.BorderColor(tok.Border.Subtle))
			}
		})
	})
}
