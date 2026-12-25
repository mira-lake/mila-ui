package segmented

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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
// never resize or shift neighboring segments.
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
			(a.list[i].RenderMenu == nil) != (b.list[i].RenderMenu == nil) {
			return false
		}
		if a.list[i].RenderMenu != nil {
			return false
		}
	}
	return true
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

	var optGen uint64
	optTable := readers.MemoFunc(func() *optionLookup {
		list := options.Static
		if options.Live != nil {
			list = options.Live()
		}
		optGen++
		return buildOptionTable(list, optGen)
	}, optionLookupEqual)

	optionOrder := readers.MemoFunc(func() []string { return optTable.Get().order }, slices.Equal)
	measureInputMemo := readers.MemoFunc(func() *measureInput {
		return buildMeasureInput(optTable.Get().list, o.Vertical, o.Block)
	}, measureInputEqual)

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
	inView := group.InView(ui.InViewOptions{})
	groupDisabled := observeDisabled(group)
	tokens := paintutil.ObserveTheme(group)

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

	groupAttrs := []s.Attr{
		s.MinWidth(0),
		s.MaxWidth(s.Percent(100)),
		s.Gap(0),
		s.Padding(theme.SpaceMicro),
		paintutil.SurfaceBase(tokens),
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
		readers.WatchUint64(func() uint64 {
			return paintutil.TokenStamp(tokens.Get())
		}, func(next, prev uint64) {
			if prev != 0 && next != prev && borderOverlay.Valid() {
				borderOverlay.Repaint()
			}
		})
	}

	measureStyleMemo := readers.MemoFunc(func() *segmentedMeasureStyle {
		tok := tokens.Get()
		padding, fontSize := segmentedItemMetrics(*tok, o.Size)
		family := ""
		if nt := c.Theme(); nt != nil {
			family = nt.Font
		}
		if family == "" && tok.Native != nil {
			family = tok.Native.Font
		}
		return &segmentedMeasureStyle{
			font: segmentedFontKey{
				family: family,
				size:   fontSize,
				lang:   c.Locale(),
			},
			size:     o.Size,
			padding:  padding,
			iconSize: o.Size.IconSize(),
			iconOnly: o.IconOnly,
			vertical: o.Vertical,
			block:    o.Block,
		}
	}, segmentedMeasureStyleEqual)

	metricsMemo := readers.MemoFunc(func() *segmentedMetrics {
		return computeSegmentedMetrics(c, measureStyleMemo.Get(), measureInputMemo.Get())
	}, func(a, b *segmentedMetrics) bool { return a == b })

	planOpts := segmentedPlanOptions{
		size:     o.Size,
		block:    o.Block,
		vertical: o.Vertical,
		round:    o.Round,
		iconOnly: o.IconOnly,
	}
	groupSize := group.Size()
	layoutPlanMemo := readers.MemoFunc(func() *segmentedLayoutPlan {
		gw := groupSize.Get().Width
		availW := float32(0)
		if gw > 0 {
			availW = max(0, gw-2*theme.SpaceMicro)
		}
		return metricsMemo.Get().plan(availW, planOpts)
	}, segmentedLayoutPlanEqual)

	slots := make(map[string]ui.Element)
	radios := make(map[string]ui.Element)
	motionState := newThumbMotion(group, slots)

	stillReader := ui.NewMemo(func() bool {
		return reducedReader.Get() ||
			!writable ||
			groupDisabled.Get() ||
			c.WindowHidden().Get() ||
			!c.WindowActive().Get() ||
			!inView.Get()
	})

	group.OnKey(func(k ui.KeyEvent) bool {
		return handleSegmentedKey(k, o, selection, optTable, radios, dirReader, groupDisabled)
	})

	thumbDimmed := ui.NewMemo(func() bool {
		if !writable {
			return true
		}
		id := selection.read()
		if opt, _, ok := optTable.Get().lookup(id); ok && opt.Disabled {
			return true
		}
		return false
	})

	optCtx := &optionContext{
		c:             c,
		o:             o,
		selection:     selection,
		optTable:      optTable,
		measureStyle:  measureStyleMemo,
		layoutPlan:    layoutPlanMemo,
		tokens:        tokens,
		dir:           dirReader,
		groupDisabled: groupDisabled,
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
			stillNow := stillReader.Peek()
			motionState.paintThumb(p, r, tok, selection.peek(), radius, stillNow, thumbDimmed.Peek())
		})

		choices := ui.Row()
		dirAttr := s.Direction(s.Horizontal)
		wrapAttr := s.Wrap(func() bool { return layoutPlanMemo.Get().wrap })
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
			mount.ForStrings(optionOrder.Get, func(id string) {
				mount.KeyedAny(func() any {
					opt, _, ok := optTable.Get().lookup(id)
					if !ok || !opt.hasMenu() {
						return (*ui.Signal[bool])(nil)
					}
					return opt.MenuOpen
				}, func(key any) {
					menuOpen, _ := key.(*ui.Signal[bool])
					readOpt := func() SegmentOption {
						opt, _, _ := optTable.Get().lookup(id)
						return opt
					}
					readMinWidth := func() float32 {
						_, idx, ok := optTable.Get().lookup(id)
						if !ok {
							return 0
						}
						plan := layoutPlanMemo.Get()
						if idx >= 0 && idx < len(plan.minWidths) {
							return plan.minWidths[idx]
						}
						return 0
					}

					var slotEl, radioEl ui.Element
					if menuOpen != nil {
						slotEl, radioEl = renderSegmentedMenuOption(optCtx, id, readOpt, menuOpen, readMinWidth)
					} else {
						slotEl = renderSegmentedPlainOption(optCtx, id, readOpt, readMinWidth)
						radioEl = slotEl
					}
					slots[id] = slotEl
					radios[id] = radioEl
					ui.OnCleanup(func() {
						if slots[id] == slotEl {
							delete(slots, id)
						}
						if radios[id] == radioEl {
							delete(radios, id)
						}
					})
				})
			})
		})
	})

	motionState.watch(c, selection, stillReader, groupDisabled, groupSize, tokens, thumbDimmed, optTable, inView)
	return group
}

// handleSegmentedKey moves focus and selects the target radio in live option
// order, honoring RTL and skipping disabled options.
func handleSegmentedKey(
	k ui.KeyEvent,
	o Options,
	selection segmentSelection,
	optTable ui.Reader[*optionLookup],
	radios map[string]ui.Element,
	dirReader ui.Reader[ui.Direction],
	groupDisabled ui.Reader[bool],
) bool {
	if k.Mods != 0 || selection.set == nil || groupDisabled.Peek() {
		return false
	}
	tbl := optTable.Peek()
	n := len(tbl.list)
	if n == 0 {
		return false
	}
	at := -1
	for i, opt := range tbl.list {
		if r, ok := radios[opt.ID]; ok && r.Valid() && ui.Untrack(r.Focused) {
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
