package segmented

import (
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SegmentOption is one exclusive choice. IDs must be nonempty and unique;
// Label is required, including for icon-only choices.
//
// Width pins this segment's horizontal width in DIPs when positive on a
// non-Block horizontal track. Overlong labels clip to a single line with an
// ellipsis and expose the full label as a tooltip so dynamic label updates
// never resize or shift neighboring segments. Menu segments enforce a minimum
// interactive fixed width covering their leading padding and dropdown chevron
// (clamped to the parent width in narrower containers).
//
// MenuOpen, paired with RenderMenu, embeds a borderless integrated dropdown
// chevron inside the segment without a divider line. Clicking an unselected
// segment body selects ID directly; clicking the chevron or an already-selected
// segment body toggles *MenuOpen and runs RenderMenu to populate the native
// popup menu.
type SegmentOption struct {
	// ID uniquely identifies this segment within the control and is stored in selected.
	ID string
	// Label is the required segment label (also used as accessible name and icon-only tooltip).
	Label string
	// Description provides optional accessible description text for the segment.
	Description string
	// Icon supplies an optional decorative SVG glyph for the segment.
	Icon *ui.SVG
	// Disabled makes this segment unavailable without altering the current selection.
	Disabled bool
	// Width pins the segment's horizontal width in DIPs when positive on a non-Block horizontal track.
	Width float32
	// MenuOpen binds the open state for an integrated dropdown menu when paired with RenderMenu.
	MenuOpen *ui.Signal[bool]
	// MenuLabel overrides the accessible label of the integrated dropdown menu trigger.
	MenuLabel string
	// RenderMenu populates the native popup menu when paired with MenuOpen.
	RenderMenu func(parts *ui.MenuParts)
}

func (opt SegmentOption) hasMenu() bool {
	return opt.MenuOpen != nil && opt.RenderMenu != nil
}

// Options configures a short, finite single-choice control.
// Block distributes horizontal items equally across the actual parent width.
// Vertical stacks them; IconOnly hides labels only where an Icon is available.
// OnChange observes the updated caller-owned ID after native input.
// Disable a segmented control by chaining Disabled on the returned element or
// an ancestor, and configure reduced motion via theme.WithReducedMotion or
// motion.Adopt.
type Options struct {
	// Label sets the accessible radio-group name for the segmented control.
	Label prop.Text
	// Size selects the control height and icon metrics (default theme.ControlMedium).
	Size theme.ControlSize
	// Block distributes horizontal segments equally across the parent width.
	Block bool
	// Vertical stacks segments in a vertical column instead of a horizontal track.
	Vertical bool
	// Round shapes the outer track and active thumb as full capsules.
	Round bool
	// Recessed darkens the track on cards that share its default Surface.Base
	// color. Leave it off on Surface.Canvas and flat settings rows. Pure black
	// keeps the default track and interaction colors.
	Recessed bool
	// IconOnly hides visible labels on segments that supply an Icon, keeping Label for accessibility and tooltip.
	IconOnly bool
	// OnChange runs after user input updates the caller-owned selected ID.
	OnChange func(id string)
}

type optionLookup struct {
	list  []SegmentOption
	byID  map[string]int
	order []string
	gen   uint64
}

func (tbl *optionLookup) lookup(id string) (SegmentOption, int, bool) {
	if tbl == nil {
		return SegmentOption{}, -1, false
	}
	idx, ok := tbl.byID[id]
	if !ok || idx < 0 || idx >= len(tbl.list) {
		return SegmentOption{}, -1, false
	}
	return tbl.list[idx], idx, true
}

// optionLookupEqual compares only comparable option metadata so equivalent
// publications with non-nil RenderMenu closures do not invalidate layout,
// styles, or in-flight selection motion.
func optionLookupEqual(a, b *optionLookup) bool {
	if a == nil || b == nil {
		return a == b
	}
	if len(a.list) != len(b.list) {
		return false
	}
	for i := range a.list {
		if a.list[i].ID != b.list[i].ID ||
			a.list[i].Label != b.list[i].Label ||
			a.list[i].Description != b.list[i].Description ||
			a.list[i].Icon != b.list[i].Icon ||
			a.list[i].Disabled != b.list[i].Disabled ||
			a.list[i].Width != b.list[i].Width ||
			a.list[i].MenuOpen != b.list[i].MenuOpen ||
			a.list[i].MenuLabel != b.list[i].MenuLabel ||
			a.list[i].hasMenu() != b.list[i].hasMenu() {
			return false
		}
	}
	return true
}

type segState struct {
	rawVer     *ui.Memo[uint64]
	optGen     uint64
	curTable   *optionLookup
	tableVer   *ui.Memo[uint64]
	curStyle   *segmentedMeasureStyle
	styleVer   *ui.Memo[uint64]
	curInput   *measureInput
	curMetrics *segmentedMetrics
	lastStyle  *segmentedMeasureStyle
	metricsVer *ui.Memo[uint64]
	curPlan    *segmentedLayoutPlan
	planVer    *ui.Memo[uint64]
}

func (st *segState) table() *optionLookup {
	st.tableVer.Get()
	return st.curTable
}

func (st *segState) peekTable() *optionLookup {
	st.tableVer.Peek()
	return st.curTable
}

func (st *segState) order() []string {
	return st.table().order
}

func (st *segState) style() *segmentedMeasureStyle {
	st.styleVer.Get()
	return st.curStyle
}

func (st *segState) plan() *segmentedLayoutPlan {
	st.planVer.Get()
	return st.curPlan
}

func (st *segState) renderMenuOf(id string) func(*ui.MenuParts) {
	if opt, _, ok := st.curTable.lookup(id); ok && opt.hasMenu() {
		return opt.RenderMenu
	}
	return nil
}

// Segmented selects an original ID using native radio primitives. Pass a
// writable *ui.Signal[T] for interactive selection; a nil signal renders
// safely disabled without allowing mutation. Unknown, removed, and disabled
// values are preserved; neither rendering nor reordering invents a replacement
// selection. Long labels wrap within items; natural-width horizontal tracks
// can wrap.
func Segmented[T ~string, V ui.ListValue[SegmentOption]](selected *ui.Signal[T], options V, o Options) ui.Element {
	return mountSegmented(segmentBinding(selected), readers.ListOf[SegmentOption](options), o)
}

// Native radios must share the caller's signal for keyboard navigation.
type segmentSelection struct {
	read, peek func() string
	set        func(string)
	radio      func(string, ui.Reader[bool]) ui.Element
}

func segmentBinding[T ~string](selected *ui.Signal[T]) segmentSelection {
	b := segmentSelection{read: readers.Empty, peek: readers.Empty}
	if selected != nil {
		b.read = func() string { return string(selected.Get()) }
		b.peek = func() string { return string(selected.Peek()) }
		b.set = func(id string) { selected.Set(T(id)) }
	}
	b.radio = func(id string, unavailable ui.Reader[bool]) ui.Element {
		var r ui.Reader[T]
		if selected != nil {
			r = selected
		}
		return choiceinput.Radio(r, T(id), unavailable)
	}
	return b
}

func buildOptionTable(raw []SegmentOption, gen uint64) *optionLookup {
	if len(raw) == 0 {
		return &optionLookup{gen: gen}
	}
	byID := make(map[string]int, len(raw))
	clean := make([]SegmentOption, 0, len(raw))
	order := make([]string, 0, len(raw))
	for _, opt := range raw {
		if _, exists := byID[opt.ID]; exists {
			continue
		}
		byID[opt.ID] = len(clean)
		clean = append(clean, opt)
		order = append(order, opt.ID)
	}
	return &optionLookup{list: clean, byID: byID, order: order, gen: gen}
}

func mountSegmented(selection segmentSelection, options readers.List[SegmentOption], o Options) ui.Element {
	c := ui.Current()
	writable := selection.set != nil
	reducedReader := motion.Reduced()

	st := &segState{}
	st.rawVer = readers.VersionMemo(func() bool {
		raw := options.Static
		if options.Live != nil {
			raw = options.Live()
		}
		next := buildOptionTable(raw, st.optGen)
		if st.curTable == nil || !optionLookupEqual(st.curTable, next) {
			st.optGen++
			next.gen = st.optGen
		}
		st.curTable = next
		return true
	})
	st.tableVer = ui.NewMemo(func() uint64 {
		st.rawVer.Get()
		return st.curTable.gen
	})

	group := ui.Column().
		Role(ui.RoleRadioGroup).
		DimDisabled(false)
	if o.Label != nil {
		group.Label(o.Label)
	}

	ori := ui.Horizontal
	if o.Vertical {
		ori = ui.Vertical
	}
	group.FocusGroup(ori).Orientation(ori)

	dirReader := mount.WatchDirection(c, group)
	avail := overlay.TrackAvailability(group, observeDisabled(group), nil)
	tokens := paintutil.ObserveTheme(group)
	tokStamp := ui.NewMemo(func() uint64 { return paintutil.TokenStamp(tokens.Get()) })

	borderOverlay := attachOverlayCanvas(group, tokens, func(p *ui.Painter, r ui.Rect, tok *theme.Tokens) {
		if tok.Selection.Outline.A == 0 {
			return
		}
		outerRadius := theme.OuterRadius(innerRadiusFor(tok, o.Size, o.Round), theme.SpaceMicro)
		border := p.Theme().Resolve(tok.Border.ControlInset)
		if p.Disabled() {
			border = p.Theme().Resolve(tok.Disabled.Border)
		}
		p.Border(r, border, 1, outerRadius)
	})

	var trackStyle s.Attr
	if !o.Recessed {
		trackStyle = paintutil.SurfaceBase(tokens)
	}
	groupAttrs := []s.Attr{
		s.MinWidth(0),
		s.MaxWidth(s.Percent(100)),
		s.Gap(0),
		s.Padding(theme.SpaceMicro),
		trackStyle,
		s.Radius(func() float32 {
			return theme.OuterRadius(innerRadiusFor(tokens.Get(), o.Size, o.Round), theme.SpaceMicro)
		}),
	}
	if o.Block {
		groupAttrs = append(groupAttrs, s.Width(s.Fill))
	} else if !o.Vertical {
		groupAttrs = append(groupAttrs, s.AlignSelf(s.Start))
	}
	group.Style(groupAttrs...)

	if borderOverlay.Valid() {
		readers.WatchUint64(tokStamp.Get, func(next, prev uint64) {
			if prev != 0 && next != prev && borderOverlay.Valid() {
				borderOverlay.Repaint()
			}
		})
	}

	var styleGen uint64
	st.styleVer = ui.NewMemo(func() uint64 {
		tok := tokens.Get()
		padding, fontSize := segmentedItemMetrics(*tok, o.Size)
		family := ""
		if nt := c.Theme(); nt != nil {
			family = nt.Font
		}
		if family == "" && tok.Native != nil {
			family = tok.Native.Font
		}
		next := &segmentedMeasureStyle{
			font: segmentedFontKey{
				family: family,
				size:   fontSize,
				lang:   c.Locale(),
			},
			size:     o.Size,
			padding:  padding,
			padY:     segmentedItemPadY(o.Size),
			iconSize: o.Size.IconSize(),
			iconOnly: o.IconOnly,
			vertical: o.Vertical,
			block:    o.Block,
		}
		if st.curStyle == nil || !segmentedMeasureStyleEqual(st.curStyle, next) {
			st.curStyle = next
			styleGen++
		}
		return styleGen
	})

	st.metricsVer = readers.VersionMemo(func() bool {
		ms := st.style()
		nextIn := buildMeasureInput(st.table().list, ms)
		if st.curMetrics != nil && ms == st.lastStyle && measureInputEqual(st.curInput, nextIn) {
			return false
		}
		st.curInput = nextIn
		st.lastStyle = ms
		st.curMetrics = computeSegmentedMetrics(c, ms, nextIn)
		return true
	})

	planOpts := segmentedPlanOptions{
		size:     o.Size,
		block:    o.Block,
		vertical: o.Vertical,
		round:    o.Round,
		iconOnly: o.IconOnly,
	}
	groupSize := group.Size()
	st.planVer = readers.VersionMemo(func() bool {
		gw := groupSize.Get().Width
		availW := float32(0)
		if gw > 0 {
			availW = max(0, gw-2*theme.SpaceMicro)
		}
		st.metricsVer.Get()
		next := st.curMetrics.plan(availW, planOpts)
		if st.curPlan != nil && segmentedLayoutPlanEqual(st.curPlan, next) {
			return false
		}
		st.curPlan = next
		return true
	})

	alive := mount.Alive()
	slots := make(map[string]ui.Element)
	radios := make(map[string]ui.Element)
	triggers := make(map[string]ui.Element)
	focusTracker := newSegFocusTracker(c, alive, group, writable, st, avail, radios, triggers)
	if writable && options.Live != nil {
		ui.Watch(st.tableVer.Get, func(_, _ uint64) {
			focusTracker.beforeUpdate()
		})
	}
	escGuard := newSegEscapeGuard(c, alive, group, st)
	motionState := newThumbMotion(group, slots)

	var pressCancelGen uint64
	stillReader := ui.NewMemo(func() bool {
		a := avail.Get()
		if a.Hidden {
			pressCancelGen++
		}
		return reducedReader.Get() || !writable || !a.CanAnimate()
	})

	group.OnKey(func(k ui.KeyEvent) bool {
		handled := handleSegmentedKey(k, o, selection, st, slots, radios, dirReader, avail)
		if handled {
			pressCancelGen++
		}
		return handled
	})

	thumbDimmed := ui.NewMemo(func() bool {
		if !writable {
			return true
		}
		id := selection.read()
		if opt, _, ok := st.table().lookup(id); ok && opt.Disabled {
			return true
		}
		return false
	})

	optCtx := &optionContext{
		c:              c,
		o:              o,
		selection:      selection,
		state:          st,
		tokens:         tokens,
		tokStamp:       tokStamp,
		avail:          avail,
		pressCancelGen: &pressCancelGen,
		focusTracker:   focusTracker,
		escGuard:       escGuard,
	}

	group.Children(func() {
		thumbCanvas := ui.Box().
			Style(paintutil.UnderlayStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
		motionState.canvas = thumbCanvas

		thumbCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
			tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
			radius := innerRadiusFor(tok, o.Size, o.Round)
			var trackBg s.Color
			if o.Recessed {
				// Resolve both layers in the same paint pass, including native theme changes.
				var wash s.Color
				wash, trackBg, _, _, _ = tok.SegmentedRecess()
				p.Fill(r, wash, theme.OuterRadius(radius, theme.SpaceMicro))
			} else {
				trackBg = p.Theme().Resolve(tok.Surface.Base)
			}
			stillNow := stillReader.Peek()
			motionState.paintThumb(p, r, tok, trackBg, selection.peek(), radius, stillNow, thumbDimmed.Peek())
		})

		choices := ui.Row()
		dirAttr := s.Direction(s.Horizontal)
		wrapAttr := s.Wrap(func() bool { return st.plan().wrap })
		if o.Vertical {
			dirAttr = s.Direction(s.Vertical)
			wrapAttr = s.Wrap(false)
		}
		choices.Style(
			dirAttr,
			wrapAttr,
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.Gap(segmentedTrackGap),
			s.Align(s.Stretch),
		)

		choices.Children(func() {
			mount.ForStrings(func() []string { return st.order() }, func(id string) {
				ui.OnCleanup(func() {
					delete(focusTracker.mountedKey, id)
					delete(focusTracker.mountedEnabled, id)
				})
				menuKey := ui.NewMemo(func() *ui.Signal[bool] {
					opt, _, ok := st.table().lookup(id)
					if !ok || !opt.hasMenu() {
						return nil
					}
					return opt.MenuOpen
				})
				if writable && options.Live != nil {
					ui.Watch(menuKey.Get, func(_, prevKey *ui.Signal[bool]) {
						focusTracker.confirmKeyedRetire(id, prevKey)
					})
				}
				mount.KeyedAny(func() any {
					return menuKey.Get()
				}, func(key any) {
					menuOpen, _ := key.(*ui.Signal[bool])
					readOpt := func() SegmentOption {
						opt, _, _ := st.table().lookup(id)
						return opt
					}
					readMinWidth := func() float32 {
						_, idx, ok := st.table().lookup(id)
						if !ok {
							return 0
						}
						plan := st.plan()
						if idx >= 0 && idx < len(plan.minWidths) {
							return plan.minWidths[idx]
						}
						return 0
					}

					var slotEl, radioEl, triggerEl ui.Element
					if menuOpen != nil {
						slotEl, radioEl, triggerEl = renderSegmentedMenuOption(optCtx, id, readOpt, menuOpen, readMinWidth)
					} else {
						slotEl = renderSegmentedPlainOption(optCtx, id, readOpt, readMinWidth)
						radioEl = slotEl
					}
					mount.IgnoreInheritedRepeat(radioEl)
					if triggerEl.Valid() {
						mount.IgnoreInheritedRepeat(triggerEl)
					}
					choiceface.RegisterSlotHandle(slots, id, slotEl)
					choiceface.RegisterSlotHandle(radios, id, radioEl)
					choiceface.RegisterSlotHandle(triggers, id, triggerEl)
					if menuOpen != nil {
						focusTracker.mountedKey[id] = weak.Make(menuOpen)
					} else {
						delete(focusTracker.mountedKey, id)
					}
					focusTracker.mountedEnabled[id] = writable && !readers.UntrackValue(readOpt).Disabled
				})
				if writable && options.Live != nil {
					menuKeyAfter := ui.NewMemo(func() *ui.Signal[bool] { return menuKey.Get() })
					ui.Watch(menuKeyAfter.Get, func(_, _ *ui.Signal[bool]) {
						focusTracker.afterKeyed(id)
					})
				}
			})
			if writable && options.Live != nil {
				ui.Watch(st.tableVer.Get, func(_, _ uint64) {
					focusTracker.afterFor()
				})
			}
		})
		escGuard.mountOverlay(group)
	})

	motionState.watch(selection, stillReader, groupSize, tokStamp, thumbDimmed, st, avail)
	return group
}

// handleSegmentedKey moves focus and selects the target radio in live option
// order, honoring RTL and skipping disabled options.
func handleSegmentedKey(
	k ui.KeyEvent,
	o Options,
	selection segmentSelection,
	st *segState,
	slots, radios map[string]ui.Element,
	dirReader ui.Reader[ui.Direction],
	avail *overlay.AvailabilityGate,
) bool {
	if k.Mods != 0 || selection.set == nil || avail.Peek().Disabled {
		return false
	}
	tbl := st.peekTable()
	n := len(tbl.list)
	if n == 0 {
		return false
	}
	at := -1
	for i, opt := range tbl.list {
		if slot, ok := slots[opt.ID]; ok && slot.Valid() && ui.Untrack(slot.FocusWithin) {
			at = i
			break
		}
	}
	if at < 0 {
		return false
	}
	rtl := dirReader.Peek() == ui.RightToLeft

	var start, step int
	var wrapAround bool
	switch k.Key {
	case ui.KeyRight:
		if o.Vertical {
			return false
		}
		if rtl {
			start, step, wrapAround = at-1, -1, true
		} else {
			start, step, wrapAround = at+1, 1, true
		}
	case ui.KeyLeft:
		if o.Vertical {
			return false
		}
		if rtl {
			start, step, wrapAround = at+1, 1, true
		} else {
			start, step, wrapAround = at-1, -1, true
		}
	case ui.KeyDown:
		if !o.Vertical {
			return false
		}
		start, step, wrapAround = at+1, 1, true
	case ui.KeyUp:
		if !o.Vertical {
			return false
		}
		start, step, wrapAround = at-1, -1, true
	case ui.KeyHome:
		start, step, wrapAround = 0, 1, false
	case ui.KeyEnd:
		start, step, wrapAround = n-1, -1, false
	default:
		return false
	}

	for offset := 0; offset < n; offset++ {
		idx := start + offset*step
		if wrapAround {
			idx = (idx%n + n) % n
		} else if idx < 0 || idx >= n {
			break
		}
		opt := tbl.list[idx]
		if opt.Disabled {
			continue
		}
		radioEl, ok := radios[opt.ID]
		if !ok || !radioEl.Valid() {
			continue
		}
		radioEl.Focus(ui.FocusOptions{FocusVisible: true})
		if !ui.Untrack(radioEl.Focused) {
			continue
		}
		if selection.peek() != opt.ID {
			selection.set(opt.ID)
			if o.OnChange != nil {
				o.OnChange(opt.ID)
			}
		}
		return true
	}
	return true
}
