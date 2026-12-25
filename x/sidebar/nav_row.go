package sidebar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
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

func (v *navView) mountNavigationBadges(item func() navItem) {
	ui.Show(func() bool {
		n := item().node()
		return n.Icon == nil && n.IconBadge != nil
	}, func() {
		ui.Dynamic(func() {
			it := item()
			n := it.node()
			if n.Icon != nil || n.IconBadge == nil {
				return
			}
			bo := *n.IconBadge
			bo.Size = badge.Small
			bo.Decorative = true
			bo.NoCutout = true
			badge.Count(bo.Count, sidebarBadgeOptions(bo)).Disabled(it.disabled || v.disReader.Get())
		})
	})

	ui.Show(func() bool { return item().node().TrailingBadge != nil }, func() {
		ui.Dynamic(func() {
			it := item()
			n := it.node()
			if n.TrailingBadge == nil {
				return
			}
			bo := *n.TrailingBadge
			bo.Size = badge.Small
			bo.Decorative = true
			bo.NoCutout = true
			badge.Count(bo.Count, sidebarBadgeOptions(bo)).Disabled(it.disabled || v.disReader.Get())
		})
	})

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
		).AccessHidden(true)
	})

	ui.Show(func() bool { return item().node().Status != "" }, func() {
		ui.Dynamic(func() {
			it, tok := item(), v.tokens.Get()
			n := it.node()
			if n.Status == "" {
				return
			}
			rowDisabled := it.disabled || v.disReader.Get()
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
			chip := tag.Tag(n.Status, opts).Disabled(rowDisabled).Style(s.Height(18), s.Padding(0, 6), s.Justify(s.Center), s.Background(statusBg)).AccessHidden(true)
			if black {
				chip.Style(s.BorderWidth(1), s.BorderColor(tok.Border.Subtle))
			}
		})
	})
}
