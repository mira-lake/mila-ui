package statusbar

import (
	"fmt"
	"maps"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// LegendOptions configures a standalone or shared status legend.
// Pass the same *Inspection to [Legend] and one or more [Bar] controls
// to coordinate hover, keyboard focus, and click-to-pin status spotlighting.
type LegendOptions struct {
	// Counts optionally supplies per-status segment totals (for example from
	// [CountSegments]). When nil or returning nil, both ShowCounts and
	// HideZero have no effect.
	Counts func() map[StatusID]int
	// Style selects slim strip swatches ([StyleStrip], default) or square
	// block swatches ([StyleBlock]).
	Style Style
	// ShowCounts displays numeric count badges beside each legend item when
	// Counts returns a non-nil map.
	ShowCounts bool
	// HideZero omits legend items whose count is zero when Counts returns a
	// non-nil map.
	HideZero bool
	// Inspection coordinates spotlighting with connected [Bar] controls. When
	// nil, Legend falls back to component-local inspection state so hover,
	// focus, and pin highlights still work locally without linking to external
	// bars.
	Inspection *Inspection
}

// Legend renders a compact horizontal status legend with optional per-status
// counts and bidirectional spotlight highlighting. Hovering or focusing an item
// highlights matching segments across connected [Bar] instances; clicking pins
// that status until clicked again, cleared with Escape within the legend's
// scope, or reconciled away if the pinned status is removed from statuses.
// While legend hover, active legend focus, or pinning is active, reverse
// bar-segment highlighting yields to the legend spotlight. Passing a nil
// Inspection uses component-local state so the legend remains locally
// interactive without affecting external bars.
func Legend[V ui.ListValue[Status]](statuses V, o LegendOptions) ui.Element {
	return mountBarLegend(readers.SplitList[Status](statuses), o)
}

func mountBarLegend(source readers.List[Status], o LegendOptions) ui.Element {
	c := ui.Current()
	readStatuses, _, _ := readers.InitialSlice(source.Static, source.Live)
	return mountBarLegendWithTable(c, o, func(tokens ui.Reader[*theme.Tokens]) ui.Reader[*barStatusTable] {
		return barTableMemo(c, tokens, readStatuses)
	})
}

func barTableMemo(c *ui.Context, tokens ui.Reader[*theme.Tokens], read func() []Status) ui.Reader[*barStatusTable] {
	var cache barStatusCache
	return ui.NewMemoFunc(func() *barStatusTable {
		table := cache.get(c, *tokens.Get(), read())
		return &table
	}, nil)
}

func mountBarLegendWithTable(c *ui.Context, o LegendOptions, tableFor func(ui.Reader[*theme.Tokens]) ui.Reader[*barStatusTable]) ui.Element {
	insp := o.Inspection
	if insp == nil {
		insp = &Inspection{}
	}

	var readCounts func() map[StatusID]int
	if o.Counts == nil || !(o.HideZero || o.ShowCounts) {
		readCounts = func() map[StatusID]int { return nil }
	} else {
		countsMemo := ui.NewMemoFunc(func() map[StatusID]int {
			return maps.Clone(o.Counts())
		}, nil)
		readCounts = countsMemo.Get
	}

	root := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Wrap(true),
		s.Gap(theme.SpaceMicro),
		s.Align(s.Center),
	).Role(ui.RoleGroup).
		Label(i18n.Live(c, "statusBarLegendLabel")).
		FocusGroup(ui.Horizontal | ui.Vertical)

	tokens, effDisabled, availability, reducedMemo := observeBar(c, root, motion.Reduced())

	ownerID := root.ID()
	tableMemo := tableFor(tokens)
	var group barLegendGroup
	if o.Inspection != nil {
		group = barWindowTooltipFor(c).registerLegend(insp, root, tableMemo)
	}

	var (
		hoveredID StatusID
		focusedID StatusID
	)

	ui.Watch(tableMemo.Get, func(table, previous *barStatusTable) {
		if previous == nil && group != nil && insp.pinOwner == 0 && insp.pinnedPeek() != "" {
			// A retained pin may belong to a sibling mounted later in this pass.
			c.Post(func() {
				if root.Valid() && group[root] != nil {
					insp.reconcile(ownerID, tableMemo.Peek().index, group)
				}
			})
			return
		}
		insp.reconcile(ownerID, table.index, group)
	})

	ui.Watch(func() bool { return barAvailable(availability.Get()) }, func(avail, _ bool) {
		if !avail {
			insp.setLegendHover(ownerID, "")
			insp.setLegendFocus(ownerID, "")
		} else {
			insp.setLegendHover(ownerID, hoveredID)
			insp.setLegendFocus(ownerID, focusedID)
		}
	})

	ui.OnCleanup(func() {

		insp.releaseOwner(ownerID)
	})

	// Scope Escape strictly to this legend root and only while a legend
	// spotlight or pin can actually be dismissed, leaving host overlays intact.
	root.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key != ui.KeyEscape || ev.Mods != 0 {
			return false
		}
		if !barAvailable(availability.Peek()) {
			return false
		}
		if !insp.dismissiblePeek() {
			return false
		}
		return insp.dismiss()
	})

	visibleIDsMemo := ui.NewMemoFunc(func() []string {
		tbl := tableMemo.Get()
		var counts map[StatusID]int
		if o.HideZero {
			counts = readCounts()
		}
		out := make([]string, 0, len(tbl.list))
		for _, entry := range tbl.list {
			if o.HideZero && counts != nil && counts[entry.status.ID] == 0 {
				continue
			}
			out = append(out, string(entry.status.ID))
		}
		return out
	}, slices.Equal)

	swatchW, swatchH := float32(3), float32(10)
	if o.Style == StyleBlock {
		swatchW, swatchH = 7, 7
	}

	root.Children(func() {
		ui.For(visibleIDsMemo.Get, func(k string) string { return k }, func(k string) {
			id := StatusID(k)
			entryForID := func() resolvedBarStatus { return tableMemo.Get().lookup(id) }

			accessibleMemo := ui.NewMemo(func() string {
				entry := entryForID()
				if !o.ShowCounts {
					return entry.status.Label
				}
				if counts := readCounts(); counts != nil {
					return fmt.Sprintf("%s %d", entry.status.Label, counts[id])
				}
				return entry.status.Label
			})

			pinnedSig := ui.NewSignal(insp.pinnedPeek() == id).OwnedWrite()
			ui.Watch(func() bool {
				return insp.Pinned() == id
			}, func(on, _ bool) {
				if pinnedSig.Peek() != on {
					pinnedSig.Set(on)
				}
			})

			pill := button.ToggleButton(pinnedSig, accessibleMemo, button.Options{
				Style: button.Style{
					Variant: button.Quiet,
					Size:    button.Compact,
				},
				Content: func() {
					// Swatch
					ui.Box().Style(
						s.Width(swatchW),
						s.Height(swatchH),
						s.NoShrink(true),
						paintutil.MicroRadius(tokens),
						s.Background(func() s.Color {
							tok := *tokens.Get()
							if effDisabled.Get() {
								return tok.Disabled.Icon
							}
							return entryForID().tone.Mark
						}),
					).AccessHidden(true)

					// Status label
					ui.Text(func() string { return entryForID().status.Label }).Style(
						s.FontWeight(s.Medium),
						s.NoWrap(true),
						paintutil.CaptionSize(tokens),
						s.TextColor(func() s.Color {
							tok := *tokens.Get()
							if effDisabled.Get() {
								return tok.Disabled.Text
							}
							pinned := insp.Pinned() == id
							activeID, _ := insp.highlight()
							if pinned || activeID == id {
								return tok.Text.Primary
							}
							return tok.Text.Secondary
						}),
					).AccessHidden(true)

					// Optional count badge
					if o.ShowCounts {
						hasCountMemo := ui.NewMemo(func() bool {
							return readCounts() != nil
						})
						ui.Show(hasCountMemo, func() {
							ui.Text(func() string {
								counts := readCounts()
								if counts == nil {
									return "0"
								}
								return fmt.Sprintf("%d", counts[id])
							}).Style(
								s.FontFeatures("tnum"),
								s.NoWrap(true),
								paintutil.CaptionSize(tokens),
								s.TextColor(func() s.Color {
									tok := *tokens.Get()
									if effDisabled.Get() {
										return tok.Disabled.Text
									}
									pinned := insp.Pinned() == id
									activeID, _ := insp.highlight()
									if pinned || activeID == id {
										return tok.Text.Secondary
									}
									return tok.Text.Tertiary
								}),
							).AccessHidden(true)
						})
					}
				},
			})

			// Fade dimmed unfocused choices cleanly via pure-paint LiveOpacity.
			targetOpacity := func() float32 {
				activeID, filterActive := insp.highlight()
				if filterActive && activeID != "" && activeID != id {
					return 1 - .32
				}
				return 1
			}
			initOp := ui.Untrack(targetOpacity)
			opAnim := ui.NewAnimated(initOp, ui.Animation{
				Duration:  theme.DurationFast,
				Ease:      ui.EaseOut,
				NonMotion: true,
			})
			type legendOpEnv struct {
				target  float32
				reduced bool
			}
			readers.WatchAny(func() any {
				return legendOpEnv{
					target:  targetOpacity(),
					reduced: reducedMemo.Get(),
				}
			}, func(nextRaw, prevRaw any) {
				if prevRaw == nil {
					return
				}
				next := nextRaw.(legendOpEnv)
				if next.reduced {
					paintutil.Snap(opAnim, next.target)
				} else {
					opAnim.Set(next.target)
				}
			})

			pill.Style(
				s.Padding(theme.SpaceMicro, theme.SpaceTight),
				s.Gap(theme.SpaceInline),
				ui.LiveOpacity(opAnim),
				s.Dynamic(func() s.Attr {
					tok := *tokens.Get()
					pinned := insp.Pinned() == id
					activeID, _ := insp.highlight()
					highlighted := activeID == id
					if pinned {
						return s.Of(
							s.Radius(tok.Radius.Control),
							s.Background(tok.Selection.Surface),
							s.BorderWidth(theme.BorderWidthBase),
							s.BorderColor(tok.Selection.Border),
						)
					}
					if highlighted {
						border := s.Transparent
						if tok.Selection.Outline.A != 0 {
							border = tok.Border.Subtle
						}
						return s.Of(
							s.Radius(tok.Radius.Control),
							s.Background(tok.Surface.Hover),
							s.BorderWidth(theme.BorderWidthBase),
							s.BorderColor(border),
						)
					}
					return s.Of(
						s.Radius(tok.Radius.Control),
						s.BorderWidth(theme.BorderWidthBase),
						s.BorderColor(s.Transparent),
					)
				}),
			)

			pill.OnChange(func() {
				if !availability.Peek().Disabled {
					insp.togglePin(ownerID, id)
				}
				if want := insp.pinnedPeek() == id; pinnedSig.Peek() != want {
					pinnedSig.Set(want)
				}
			})

			pill.OnHover(func(in bool) {
				if in {
					hoveredID = id
					if barAvailable(availability.Peek()) {
						insp.setLegendHover(ownerID, id)
					}
				} else if hoveredID == id {
					hoveredID = ""
					insp.setLegendHover(ownerID, "")
				}
			})

			ui.Watch(pill.Focused, func(foc, _ bool) {
				if foc {
					focusedID = id
					if barAvailable(availability.Peek()) {
						insp.setLegendFocus(ownerID, id)
					}
				} else if focusedID == id {
					focusedID = ""
					insp.setLegendFocus(ownerID, "")
				}
			})

			ui.OnCleanup(func() {
				if hoveredID == id {
					hoveredID = ""
					insp.setLegendHover(ownerID, "")
				}
				if focusedID == id {
					focusedID = ""
					insp.setLegendFocus(ownerID, "")
				}
			})
		})
	})

	return root
}
