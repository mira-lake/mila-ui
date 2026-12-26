package tag

import (
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func animatedHeading(rt *animatedTagsRuntime, label func() string) {
	ui.Text(label).Style(
		s.FontSize(func() float32 { return rt.tokens.Get().Typography.Caption }),
		s.FontWeight(s.Semibold),
		s.TextColor(func() s.Color { return rt.tokens.Get().Text.Secondary }),
		s.MinWidth(0), s.Shrink(1),
		s.NoWrap(true), s.MaxLines(1), s.Ellipsis("…"),
	)
}

func renderAnimatedSelectedHeader(rt *animatedTagsRuntime) {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(22), s.Padding(0, animatedTagInset), s.Align(s.Center), s.Gap(theme.SpaceTight)).Children(func() {
		animatedHeading(rt, rt.labels.selTitle)
		animatedCountBadge(rt, func() int { return rt.part.Get().selected }, true)
		ui.Box().Style(s.Grow(1))
		if rt.opts.ShowClear {
			rt.show(func() bool {
				return rt.part.Get().selected > 0
			}, func() ui.Element {
				return renderAnimatedClearButton(rt)
			})
		}
	})
}

// One keyed flow lets Position carry a button across the full-width heading
// and retarget it in place. The tray follows the heading's painted position,
// so changing the number of lines needs only one layout.
func renderAnimatedFlow(rt *animatedTagsRuntime) {
	const beforeHeading = animatedTagInset - animatedTagGap
	flow := ui.Row().Style(
		s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Align(s.Center),
		s.Padding(animatedTagInset, animatedTagInset, 0), s.Gap(animatedTagGap),
	)
	rt.flow = flow
	flow.Draw(func(p *ui.Painter, r ui.Rect) {
		if !rt.heading.Valid() || !flow.Valid() {
			return
		}
		_, y, ok := flow.WindowToLocal(rt.heading.LocalToWindow(0, 0))
		if !ok {
			return
		}
		r.H = max(0, y+beforeHeading)
		tok := paintutil.PaintTokens(rt.tokens.Peek(), p.Theme())
		bg, edge := tok.RestingSurface(tok.Surface.Inset), tok.Border.Quiet
		if p.Disabled() {
			edge = tok.Disabled.Border
		}
		p.Fill(r, bg, tok.Radius.Panel)
		p.Border(r, edge, theme.BorderWidthBase, tok.Radius.Panel)
	}).Children(func() {
		rt.show(func() bool { return rt.part.Get().selected == 0 }, func() ui.Element {
			return renderAnimatedHint(rt, rt.labels.selEmpty)
		})
		mount.ForStrings(rt.order.Get, func(id string) {
			if id != "" {
				renderAnimatedPill(rt, id)
				return
			}
			// The count and title must not intercept a reversal mid-flight.
			rt.heading = ui.Row().IgnoreInput(true).Style(
				s.Width(s.Percent(100)), s.MinWidth(0), s.Gap(theme.SpaceTight), s.Align(s.Center),
				s.Padding(beforeHeading+theme.SpaceGroup, 0, theme.SpaceTight-animatedTagGap),
				s.Dynamic(func() s.Attr {
					if rt.readReduced() {
						return ui.Animate(nil)
					}
					return ui.Animate(animatedAvailZoneTransition)
				}),
			).Children(func() {
				animatedHeading(rt, rt.labels.availTitle)
				animatedCountBadge(rt, func() int { return rt.part.Get().available() }, false)
			})
		})
		rt.show(func() bool { return rt.part.Get().available() == 0 }, func() ui.Element {
			return renderAnimatedHint(rt, rt.labels.availEmpty)
		})
	})
}

func renderAnimatedHint(rt *animatedTagsRuntime, label func() string) ui.Element {
	return ui.Row().IgnoreInput(true).Style(
		s.Width(s.Percent(100)), s.MinWidth(0), s.MinHeight(animatedTagHeight), s.Align(s.Center),
		s.Dynamic(func() s.Attr {
			return animatedMotionAttr(rt.readReduced(), animatedEmptyTransition, animatedEmptyEnterAttr, animatedEmptyExitAttr)
		}),
	).Children(func() {
		ui.Text(label).Style(s.MinWidth(0), paintutil.MutedCaption(rt.tokens))
	})
}

type clearTargetEntry struct {
	id      string
	present bool
	locked  bool
}

func clearTargetGeneration(rt *animatedTagsRuntime) func() uint64 {
	var (
		gen     uint64 = 1
		snap    []clearTargetEntry
		hasSnap bool
	)
	readers.Watch(func() bool {
		p := rt.part.Get()
		var sel []string
		if rt.selected != nil {
			sel = rt.selected.Get()
		}
		if !hasSnap || len(snap) != len(sel) {
			return false
		}
		for i, id := range sel {
			it, ok := p.entry(id)
			if snap[i] != (clearTargetEntry{id: id, present: ok, locked: ok && it.item.Disabled}) {
				return false
			}
		}
		return true
	}, func() {
		p := rt.part.Peek()
		var sel []string
		if rt.selected != nil {
			sel = rt.selected.Peek()
		}
		oldLen := len(snap)
		if cap(snap) < len(sel) {
			snap = slices.Grow(snap, len(sel)-oldLen)
		}
		snap = snap[:len(sel)]
		for i, id := range sel {
			it, ok := p.entry(id)
			snap[i] = clearTargetEntry{id: id, present: ok, locked: ok && it.item.Disabled}
		}
		if len(sel) < oldLen {
			clear(snap[len(sel):oldLen])
		}
		hasSnap = true
		gen++
	})
	return func() uint64 { return gen }
}

func renderAnimatedClearButton(rt *animatedTagsRuntime) ui.Element {
	clearDisabled := ui.NewMemo(func() bool {
		return rt.opts.OnClear == nil && !rt.part.Get().hasRemovableSelected
	})
	btn := button.Button(rt.labels.clearLabel, button.Options{
		Icon: icons.RotateCcw,
		Style: button.Style{
			Variant: button.Quiet,
			Size:    button.Compact,
		},
	}).Disabled(clearDisabled.Get)
	btn.Style(s.Dynamic(func() s.Attr {
		return s.Of(
			s.Height(22), s.MinWidth(0), s.MaxWidth(s.Percent(50)), s.Shrink(1),
			animatedMotionAttr(rt.readReduced(), animatedClearTransition, animatedClearEnterAttr, animatedClearExitAttr),
		)
	}))
	bindAnimatedAction(rt, btn, clearTargetGeneration(rt), func(pointer bool) {
		if clearDisabled.Peek() || !rt.opts.ShowClear || rt.part.Peek().selected == 0 {
			return
		}
		if rt.opts.OnClear != nil {
			rt.opts.OnClear()
			return
		}
		p := rt.part.Peek()
		cur := rt.selected.Peek()
		next := make([]string, 0, len(cur))
		changed := false
		for _, id := range cur {
			if it, ok := p.entry(id); !ok || it.item.Disabled {
				next = append(next, id)
			} else {
				changed = true
			}
		}
		if !changed {
			return
		}
		focus := p.firstEnabled
		if pointer && !btn.Focused() {
			focus = ""
		}
		rt.change(next, focus)
	})
	return btn
}

func animatedCountBadge(rt *animatedTagsRuntime, readCount func() int, selected bool) {
	ui.Row().Style(s.Dynamic(func() s.Attr {
		tok := *rt.tokens.Get()
		dis := rt.readDisabled()
		bg, edge, fg := tok.RestingSurface(tok.Surface.Base), tok.Border.Subtle, tok.Text.Muted
		if selected && readCount() > 0 && !dis {
			bg, edge, fg = tok.RestingSurface(tok.Surface.Inset), tok.Border.Control, tok.Text.Primary
		} else if dis {
			bg, edge, fg = tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Text
		}
		return s.Of(
			s.MinHeight(18),
			s.Padding(0, 6),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(theme.RadiusPill),
			s.Background(bg),
			s.TextColor(fg),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(edge),
			s.Disabled(
				s.Background(tok.Disabled.Surface),
				s.BorderColor(tok.Disabled.Border),
				s.TextColor(tok.Disabled.Text),
			),
		)
	})).DimDisabled(false).Children(func() {
		countStyle := s.Of(
			s.FontSize(func() float32 { return rt.tokens.Get().Typography.Micro }),
			s.FontWeight(s.Semibold),
			s.NoWrap(true),
			s.MaxLines(1),
		)
		readCountText := func() string { return strconv.Itoa(readCount()) }
		ui.Show(rt.readReduced, func() {
			ui.Text(readCountText).Style(s.FontFeatures("tnum"), countStyle)
		}, func() {
			motion.NumericText(
				readCountText,
				func() float64 { return float64(readCount()) },
				motion.NumericOptions{
					Tempo: motion.NumericCompact,
				},
			).Style(countStyle)
		})
	})
}
