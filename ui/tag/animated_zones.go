package tag

import (
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderAnimatedSelectedZone(rt *animatedTagsRuntime) {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(22), s.Align(s.Center), s.Gap(theme.SpaceTight)).Children(func() {
			ui.Text(rt.labels.selTitle).Style(s.Dynamic(func() s.Attr {
				tok := rt.tokens.Get()
				return s.Of(
					s.FontSize(tok.Typography.Caption),
					s.FontWeight(s.Semibold),
					s.TextColor(tok.Text.Secondary),
					s.NoWrap(true),
					s.MaxLines(1),
				)
			}))
			animatedCountBadge(
				rt,
				func() int { return len(rt.part.Get().selectedItems) },
				func() bool { return len(rt.part.Get().selectedItems) > 0 },
			)
			ui.Box().Style(s.Grow(1))

			showClear := ui.NewMemo(func() bool {
				return rt.readShowClr() && len(rt.part.Get().selectedItems) > 0
			})
			ui.Show(showClear, func() {
				renderAnimatedClearButton(rt)
			})
		})

		ui.Column().Style(s.Dynamic(func() s.Attr {
			tok := *rt.tokens.Get()
			trayBg, trayEdge := tok.Surface.Inset, tok.Border.Subtle
			if tok.Traits.FlatRestingSurfaces {
				trayBg, trayEdge = tok.Surface.Canvas, tok.Border.Base
			}
			if rt.readDisabled() {
				trayEdge = tok.Disabled.Border
			}
			return s.Of(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.MinHeight(animatedTagTrayMinH),
				s.Padding(animatedTagTrayPad, animatedTagTrayPad),
				s.Radius(tok.Radius.Panel),
				s.Background(trayBg),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(trayEdge),
				s.Disabled(s.BorderColor(tok.Disabled.Border)),
				animatedMotionAttr(rt.readReduced(), animatedTrayTransition, s.Attr{}, s.Attr{}),
			)
		})).Children(func() {
			isEmpty := ui.NewMemo(func() bool { return len(rt.part.Get().selectedItems) == 0 })
			renderAnimatedZoneGrid(rt, rt.labels.selEmpty, isEmpty, func() {
				ui.For(rt.selectedIDs, func(id string) string { return id }, func(id string) {
					lastItem := rt.part.Peek().byID[id]
					readItem := func() AnimatedItem {
						if it, ok := rt.part.Get().byID[id]; ok {
							lastItem = it
							return it
						}
						return lastItem
					}
					btn, isBlocked := renderAnimatedSelectedPill(rt, id, readItem)
					removeFn := func() {
						if rt.selected == nil || isBlocked() {
							return
						}
						cur := rt.selected.Peek()
						if !slices.Contains(cur, id) {
							return
						}
						p := rt.part.Peek()
						idx, ok := p.selectedIndex[id]
						if !ok {
							return
						}
						next := slices.DeleteFunc(slices.Clone(cur), func(x string) bool { return x == id })
						rt.selected.Set(next)
						rt.focus.request(nextNeighborFocus(p.selectedItems, idx, zoneSelected, zoneAvailable, id))
						if rt.opts.OnChange != nil {
							rt.opts.OnChange(slices.Clone(next))
						}
					}
					btn.OnClick(removeFn)
					btn.OnShortcut(0, ui.KeyDelete, removeFn)
					btn.OnShortcut(0, ui.KeyBackspace, removeFn)
				})
			})
		})
	})
}

func renderAnimatedAvailableZone(rt *animatedTagsRuntime) {
	// Available zone glides synchronously with Selected tray height changes.
	ui.Column().Style(s.Dynamic(func() s.Attr {
		return s.Of(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(theme.SpaceTight),
			animatedMotionAttr(rt.readReduced(), animatedAvailZoneTransition, s.Attr{}, s.Attr{}),
		)
	})).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(20), s.Align(s.Center), s.Gap(theme.SpaceTight)).Children(func() {
			ui.Text(rt.labels.availTitle).Style(s.Dynamic(func() s.Attr {
				tok := rt.tokens.Get()
				return s.Of(
					s.FontSize(tok.Typography.Caption),
					s.FontWeight(s.Semibold),
					s.TextColor(tok.Text.Secondary),
					s.NoWrap(true),
					s.MaxLines(1),
				)
			}))
			animatedCountBadge(
				rt,
				func() int { return len(rt.part.Get().availableItems) },
				constFalse,
			)
		})

		isEmpty := ui.NewMemo(func() bool { return len(rt.part.Get().availableItems) == 0 })
		renderAnimatedZoneGrid(rt, rt.labels.availEmpty, isEmpty, func() {
			ui.For(rt.availableIDs, func(id string) string { return id }, func(id string) {
				lastItem := rt.part.Peek().byID[id]
				readItem := func() AnimatedItem {
					if it, ok := rt.part.Get().byID[id]; ok {
						lastItem = it
						return it
					}
					return lastItem
				}
				btn, isBlocked := renderAnimatedAvailablePill(rt, id, readItem)
				btn.OnClick(func() {
					if rt.selected == nil || isBlocked() {
						return
					}
					cur := rt.selected.Peek()
					if slices.Contains(cur, id) {
						return
					}
					p := rt.part.Peek()
					idx, ok := p.availableIndex[id]
					if !ok {
						return
					}
					next := append(slices.Clone(cur), id)
					rt.selected.Set(next)
					rt.focus.request(nextNeighborFocus(p.availableItems, idx, zoneAvailable, zoneSelected, id))
					if rt.opts.OnChange != nil {
						rt.opts.OnChange(slices.Clone(next))
					}
				})
			})
		})
	})
}

// Keep the wrapping row continuously mounted in grid cell (1, 1) so even the
// first entering item plays its full soft-focus entrance without remount snapping.
func renderAnimatedZoneGrid(
	rt *animatedTagsRuntime,
	readEmptyText func() string,
	isEmpty *ui.Memo[bool],
	renderItems func(),
) {
	ui.Box().Style(
		s.Columns(s.Tracks(s.Fr(1))),
		s.Width(s.Fill),
		s.MinWidth(0),
	).Children(func() {
		ui.Show(isEmpty, func() {
			ui.Row().Style(s.Dynamic(func() s.Attr {
				return s.Of(
					s.ColumnStart(1),
					s.RowStart(1),
					s.Width(s.Fill),
					s.MinWidth(0),
					s.MinHeight(animatedTagHeight),
					s.Align(s.Center),
					animatedMotionAttr(rt.readReduced(), animatedEmptyTransition, animatedEmptyEnterAttr, animatedEmptyExitAttr),
				)
			})).Children(func() {
				ui.Text(readEmptyText).Style(s.Dynamic(func() s.Attr {
					tok := rt.tokens.Get()
					return s.Of(
						s.FontSize(tok.Typography.Caption),
						s.TextColor(tok.Text.Muted),
						s.MinWidth(0),
					)
				}))
			})
		})
		ui.Row().Style(
			s.ColumnStart(1),
			s.RowStart(1),
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Wrap(true),
			s.Gap(animatedTagGap),
			s.Align(s.Center),
		).Children(renderItems)
	})
}

func renderAnimatedClearButton(rt *animatedTagsRuntime) {
	clearDisabled := ui.NewMemo(func() bool {
		if rt.readDisabled() {
			return true
		}
		return rt.opts.OnClear == nil && !rt.part.Get().hasRemovableSelected
	})
	btn := button.Button(rt.labels.clearLabel, button.Options{
		Icon: icons.RotateCcw(),
		Style: button.Style{
			Variant:          button.Quiet,
			Size:             button.Compact,
			DisabledFunc:     clearDisabled.Get,
			ReduceMotionFunc: rt.readReduced,
		},
	})
	rt.focus.clear.Bind(btn)
	clearGuard := attachReleaseGuard(btn, func() bool {
		return ui.Untrack(clearDisabled.Get) || rt.probe.DisabledPeek()
	})
	btn.Style(s.Dynamic(func() s.Attr {
		return s.Of(
			s.Height(22),
			animatedMotionAttr(rt.readReduced(), animatedClearTransition, animatedClearEnterAttr, animatedClearExitAttr),
		)
	}))
	btn.OnClick(func() {
		if rt.selected == nil || ui.Untrack(clearDisabled.Get) || clearGuard.consumeBlocked() {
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
			if it, ok := p.byID[id]; ok && it.Disabled {
				next = append(next, id)
			} else {
				changed = true
			}
		}
		if !changed {
			return
		}
		rt.selected.Set(next)
		if firstID := firstEnabledCatalogID(p.catalog, next); firstID != "" {
			rt.focus.request(pendingTagFocus{zone: zoneAvailable, id: firstID})
		}
		if rt.opts.OnChange != nil {
			rt.opts.OnChange(slices.Clone(next))
		}
	})
}

func animatedCountBadge(rt *animatedTagsRuntime, readCount func() int, readEmphasized func() bool) {
	ui.Row().Style(s.Dynamic(func() s.Attr {
		tok := *rt.tokens.Get()
		dis := rt.readDisabled()
		bg, edge, fg := tok.RestingSurface(tok.Surface.Base), tok.Border.Subtle, tok.Text.Muted
		if readEmphasized() && !dis {
			bg, edge, fg = tok.Selection.Surface, tok.Selection.Border, tok.Selection.Text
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
		countStyle := s.Dynamic(func() s.Attr {
			tok := rt.tokens.Get()
			return s.Of(
				s.FontSize(tok.Typography.Micro),
				s.FontWeight(s.Semibold),
				s.NoWrap(true),
				s.MaxLines(1),
			)
		})
		readCountText := func() string { return strconv.Itoa(readCount()) }
		ui.Show(rt.readReduced, func() {
			ui.Text(readCountText).Style(s.FontFeatures("tnum"), countStyle)
		}, func() {
			motion.NumericText(
				readCountText,
				func() float64 { return float64(readCount()) },
				motion.NumericOptions{
					Tempo:            motion.NumericCompact,
					ReduceMotionFunc: rt.readReduced,
				},
			).Style(countStyle)
		})
	})
}
