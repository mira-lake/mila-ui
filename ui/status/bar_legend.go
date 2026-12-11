package status

import (
	"fmt"
	"maps"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// BarLegendOptions configures a standalone or shared status legend.
// Pass the same *BarInspection to [BarLegend] and one or more [Bar] controls
// to coordinate hover, keyboard focus, and click-to-pin status spotlighting.
// Reactive *Func overrides take precedence over their static counterparts.
type BarLegendOptions struct {
	// Statuses optionally supplies the status vocabulary in display order. When
	// empty, [DefaultBarStatuses] is used.
	Statuses     []BarStatus
	StatusesFunc func() []BarStatus
	// Counts optionally supplies per-status segment totals (for example from
	// [CountBarSegments]). When Counts is nil, both ShowCounts and HideZero have
	// no effect.
	Counts     map[BarStatusID]int
	CountsFunc func() map[BarStatusID]int
	// Style selects slim strip swatches ([BarStyleStrip], default) or square
	// block swatches ([BarStyleBlock]).
	Style     BarStyle
	StyleFunc func() BarStyle
	// ShowCounts displays numeric count badges beside each legend item when
	// Counts is non-nil.
	ShowCounts     bool
	ShowCountsFunc func() bool
	// HideZero omits legend items whose count is zero when Counts is non-nil.
	HideZero     bool
	HideZeroFunc func() bool
	// Inspection coordinates spotlighting with connected [Bar] controls. When
	// nil, BarLegend falls back to component-local inspection state so hover,
	// focus, and pin highlights still work locally without linking to external
	// bars.
	Inspection     *BarInspection
	InspectionFunc func() *BarInspection
	// Disabled makes legend items non-interactive.
	Disabled     bool
	DisabledFunc func() bool
	// ReduceMotion snaps item opacity transitions immediately.
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

func optBarStatuses(static []BarStatus, fn func() []BarStatus) (read func() []BarStatus, dynamic bool, initial []BarStatus) {
	if fn != nil {
		m := ui.NewMemoFunc(func() []BarStatus { return slices.Clone(fn()) }, nil)
		return m.Get, true, m.Peek()
	}
	cp := slices.Clone(static)
	return func() []BarStatus { return cp }, false, cp
}

func optBarCounts(static map[BarStatusID]int, fn func() map[BarStatusID]int) (read func() map[BarStatusID]int, dynamic bool, initial map[BarStatusID]int) {
	if fn != nil {
		m := ui.NewMemoFunc(func() map[BarStatusID]int {
			v := fn()
			if v == nil {
				return nil
			}
			return maps.Clone(v)
		}, nil)
		return m.Get, true, m.Peek()
	}
	var cp map[BarStatusID]int
	if static != nil {
		cp = maps.Clone(static)
	}
	return func() map[BarStatusID]int { return cp }, false, cp
}

func optBarStyle(static BarStyle, fn func() BarStyle) (read func() BarStyle, dynamic bool, initial BarStyle) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() BarStyle { return static }, false, static
}

func optBarInspection(static *BarInspection, fn func() *BarInspection) (read func() *BarInspection, dynamic bool, initial *BarInspection) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() *BarInspection { return static }, false, static
}

// BarLegend renders a compact horizontal status legend with optional per-status
// counts and bidirectional spotlight highlighting. Hovering or focusing an item
// highlights matching segments across connected [Bar] instances; clicking pins
// that status until clicked again, cleared with Escape within the legend's
// scope, or reconciled away if the pinned status is removed from Statuses.
// While legend hover, active legend focus, or pinning is active, reverse
// bar-segment highlighting yields to the legend spotlight. Passing a nil
// Inspection uses component-local state so the legend remains locally
// interactive without affecting external bars.
func BarLegend(o BarLegendOptions) ui.Element {
	c := ui.Current()
	readStatuses, statusesDyn, initStatuses := optBarStatuses(o.Statuses, o.StatusesFunc)
	readCounts, countsDyn, initCounts := optBarCounts(o.Counts, o.CountsFunc)
	readStyle, styleDyn, initStyle := optBarStyle(o.Style, o.StyleFunc)
	readShowCounts, showCountsDyn, initShowCounts := optBool(o.ShowCounts, o.ShowCountsFunc)
	readHideZero, hideZeroDyn, initHideZero := optBool(o.HideZero, o.HideZeroFunc)
	readInsp, inspDyn, initInsp := optBarInspection(o.Inspection, o.InspectionFunc)
	readDisabled, disabledDyn, initDisabled := optBool(o.Disabled, o.DisabledFunc)
	reducedReader := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)

	curStatuses := func() []BarStatus {
		if statusesDyn {
			return readStatuses()
		}
		return initStatuses
	}
	curCounts := func() map[BarStatusID]int {
		if countsDyn {
			return readCounts()
		}
		return initCounts
	}
	curStyle := func() BarStyle {
		if styleDyn {
			return readStyle()
		}
		return initStyle
	}
	curShowCounts := func() bool {
		if showCountsDyn {
			return readShowCounts()
		}
		return initShowCounts
	}
	curHideZero := func() bool {
		if hideZeroDyn {
			return readHideZero()
		}
		return initHideZero
	}
	curOwnDisabled := func() bool {
		if disabledDyn {
			return readDisabled()
		}
		return initDisabled
	}

	var localInsp BarInspection
	curInsp := func() *BarInspection {
		v := initInsp
		if inspDyn {
			v = readInsp()
		}
		if v == nil {
			return &localInsp
		}
		return v
	}

	root := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Wrap(true),
		s.Gap(theme.SpaceMicro),
		s.Align(s.Center),
	).Role(ui.RoleGroup).
		Label(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "statusBarLegendLabel", nil) }).
		FocusGroup(ui.Horizontal | ui.Vertical)

	if disabledDyn {
		root.Disabled(curOwnDisabled)
	} else if initDisabled {
		root.Disabled(true)
	}

	probe := attachHostProbe(root, true, curOwnDisabled, nil)
	tokens := probe.Tokens()
	inView := root.InView(ui.InViewOptions{})
	ownerID := root.ID()

	effDisabled := ui.NewMemo(func() bool {
		own := curOwnDisabled()
		anc := probe.Get()
		return own || anc
	})
	availableMemo := ui.NewMemo(func() bool {
		dis := effDisabled.Get()
		wh := c.WindowHidden().Get()
		wa := c.WindowActive().Get()
		iv := inView.Get()
		return !dis && !wh && wa && iv
	})
	reducedMemo := ui.NewMemo(func() bool {
		red := reducedReader.Get()
		avail := availableMemo.Get()
		return red || !avail
	})

	var cache barStatusCache
	tableMemo := ui.NewMemoFunc(func() barStatusTable {
		tok := *tokens.Get()
		return cache.get(c, tok, curStatuses())
	}, nil)

	// Track which item is currently hovered/focused inside this legend and the
	// monotonic inspection binding generation so in-flight presses started under
	// a previous Inspection never leak into a newly bound Inspection.
	var (
		hoveredID BarStatusID
		focusedID BarStatusID
		boundInsp *BarInspection
		inspGen   uint64
	)

	// Keep active inspection reconciled against this legend's vocabulary and
	// release old inspection owners cleanly on Inspection swap or unmount.
	ui.Watch(func() *BarInspection {
		insp := curInsp()
		tbl := tableMemo.Get()
		insp.reconcile(tbl.index)
		return insp
	}, func(next, _ *BarInspection) {
		if boundInsp != nil && boundInsp != next {
			boundInsp.releaseOwner(ownerID)
			inspGen++
		}
		boundInsp = next
		if availableMemo.Peek() {
			next.setLegendHover(ownerID, hoveredID)
			next.setLegendFocus(ownerID, focusedID)
		} else {
			next.setLegendHover(ownerID, "")
			next.setLegendFocus(ownerID, "")
		}
	})

	ui.Watch(availableMemo.Get, func(avail, _ bool) {
		insp := ui.Untrack(curInsp)
		if !avail {
			insp.setLegendHover(ownerID, "")
			insp.setLegendFocus(ownerID, "")
		} else {
			insp.setLegendHover(ownerID, hoveredID)
			insp.setLegendFocus(ownerID, focusedID)
		}
	})

	ui.OnCleanup(func() {
		if boundInsp != nil {
			boundInsp.releaseOwner(ownerID)
			boundInsp = nil
		}
	})

	// Scope Escape strictly to this legend root and only while a legend
	// spotlight or pin can actually be dismissed, leaving host overlays intact.
	root.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key != ui.KeyEscape || ev.Mods != 0 {
			return false
		}
		if !availableMemo.Peek() {
			return false
		}
		insp := ui.Untrack(curInsp)
		if !insp.dismissiblePeek() {
			return false
		}
		return insp.dismiss()
	})

	visibleIDsMemo := ui.NewMemoFunc(func() []BarStatusID {
		tbl := tableMemo.Get()
		counts := curCounts()
		hideZero := curHideZero()
		out := make([]BarStatusID, 0, len(tbl.list))
		for _, entry := range tbl.list {
			if hideZero && counts != nil && counts[entry.status.ID] == 0 {
				continue
			}
			out = append(out, entry.status.ID)
		}
		return out
	}, slices.Equal)

	root.Children(func() {
		ui.For(visibleIDsMemo.Get, func(id BarStatusID) BarStatusID { return id }, func(id BarStatusID) {
			entryMemo := ui.NewMemoFunc(func() resolvedBarStatus {
				return tableMemo.Get().lookup(id)
			}, nil)

			accessibleMemo := ui.NewMemo(func() string {
				entry := entryMemo.Get()
				counts := curCounts()
				if curShowCounts() && counts != nil {
					return fmt.Sprintf("%s %d", entry.status.Label, counts[id])
				}
				return entry.status.Label
			})

			pinnedSig := ui.NewSignal(ui.Untrack(curInsp).pinnedPeek() == id).OwnedWrite()
			ui.Watch(func() bool {
				return curInsp().Pinned() == id
			}, func(on, _ bool) {
				if pinnedSig.Peek() != on {
					pinnedSig.Set(on)
				}
			})

			pill := button.ToggleButton(pinnedSig, accessibleMemo, button.Options{
				Style: button.Style{
					Variant:          button.Quiet,
					Size:             button.Compact,
					DisabledFunc:     effDisabled.Get,
					ReduceMotion:     o.ReduceMotion,
					ReduceMotionFunc: o.ReduceMotionFunc,
				},
				Content: func() {
					// Swatch
					ui.Box().Style(
						s.NoShrink(true),
						s.Dynamic(func() s.Attr {
							tok := *tokens.Get()
							entry := entryMemo.Get()
							swatchColor := entry.tone.Mark
							if effDisabled.Get() {
								swatchColor = tok.Disabled.Icon
							}
							if curStyle() == BarStyleBlock {
								return s.Of(s.Size(7, 7), s.Radius(tok.Radius.Micro), s.Background(swatchColor))
							}
							return s.Of(s.Size(3, 10), s.Radius(tok.Radius.Micro), s.Background(swatchColor))
						}),
					).AccessHidden(true)

					// Status label
					ui.Text(func() string { return entryMemo.Get().status.Label }).Style(
						s.FontWeight(s.Medium),
						s.NoWrap(true),
						s.Dynamic(func() s.Attr {
							tok := *tokens.Get()
							insp := curInsp()
							pinned := insp.Pinned() == id
							activeID, _ := insp.highlight()
							highlighted := activeID == id
							ink := tok.Text.Secondary
							if pinned || highlighted {
								ink = tok.Text.Primary
							}
							if effDisabled.Get() {
								ink = tok.Disabled.Text
							}
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(ink))
						}),
					).AccessHidden(true)

					// Optional count badge
					hasCountMemo := ui.NewMemo(func() bool {
						return curShowCounts() && curCounts() != nil
					})
					ui.Show(hasCountMemo, func() {
						ui.Text(func() string {
							counts := curCounts()
							if counts == nil {
								return "0"
							}
							return fmt.Sprintf("%d", counts[id])
						}).Style(
							s.FontFeatures("tnum"),
							s.NoWrap(true),
							s.Dynamic(func() s.Attr {
								tok := *tokens.Get()
								insp := curInsp()
								pinned := insp.Pinned() == id
								activeID, _ := insp.highlight()
								highlighted := activeID == id
								ink := tok.Text.Tertiary
								if pinned || highlighted {
									ink = tok.Text.Secondary
								}
								if effDisabled.Get() {
									ink = tok.Disabled.Text
								}
								return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(ink))
							}),
						).AccessHidden(true)
					})
				},
			})

			// Fade dimmed unfocused choices cleanly via pure-paint LiveOpacity.
			targetOpacity := func() float32 {
				insp := curInsp()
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
			type opSnap struct {
				target  float32
				reduced bool
			}
			ui.Watch(func() opSnap {
				t := targetOpacity()
				r := reducedMemo.Get()
				return opSnap{target: t, reduced: r}
			}, func(next, _ opSnap) {
				if next.reduced {
					snapAnimated(opAnim, next.target)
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
					insp := curInsp()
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
						if tok.Traits.StrongBorders {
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

			var (
				pressGen uint64
				hasPress bool
			)
			pill.ObserveInput(func(ev ui.InputEvent) {
				switch ev.Kind {
				case ui.InputPointerDown:
					if ev.Button == 0 {
						pressGen = inspGen
						hasPress = true
					} else {
						hasPress = false
					}
				case ui.InputPointerUp:
					if ev.Canceled {
						hasPress = false
					}
				case ui.InputKeyDown:
					if !ev.Repeat && (ev.Key == ui.KeySpace || ev.Key == ui.KeyEnter) {
						pressGen = inspGen
						hasPress = true
					}
				}
			})

			pill.OnChange(func() {
				stale := hasPress && pressGen != inspGen
				hasPress = false
				insp := ui.Untrack(curInsp)
				if stale || effDisabled.Peek() || probe.SyncDisabled() {
					if want := insp.pinnedPeek() == id; pinnedSig.Peek() != want {
						pinnedSig.Set(want)
					}
					return
				}
				insp.togglePin(id)
				if want := insp.pinnedPeek() == id; pinnedSig.Peek() != want {
					pinnedSig.Set(want)
				}
			})

			pill.OnHover(func(in bool) {
				if in {
					hoveredID = id
					if availableMemo.Peek() {
						ui.Untrack(curInsp).setLegendHover(ownerID, id)
					}
				} else if hoveredID == id {
					hoveredID = ""
					ui.Untrack(curInsp).setLegendHover(ownerID, "")
				}
			})

			ui.Watch(pill.Focused, func(foc, _ bool) {
				if foc {
					focusedID = id
					if availableMemo.Peek() {
						ui.Untrack(curInsp).setLegendFocus(ownerID, id)
					}
				} else if focusedID == id {
					focusedID = ""
					ui.Untrack(curInsp).setLegendFocus(ownerID, "")
				}
			})

			ui.OnCleanup(func() {
				if hoveredID == id {
					hoveredID = ""
					ui.Untrack(curInsp).setLegendHover(ownerID, "")
				}
				if focusedID == id {
					focusedID = ""
					ui.Untrack(curInsp).setLegendFocus(ownerID, "")
				}
			})
		})
	})

	return root
}
