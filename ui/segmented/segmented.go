package segmented

import (
	"math"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	segmentedTrackGap       float32 = 2
	segmentedFontWeight     int     = 500
	segmentedMenuContentGap float32 = 2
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
	ID, Label, Description string
	Icon                   *ui.SVG
	Disabled               bool
	Width                  float32
	MenuOpen               *bool
	MenuLabel              string
	RenderMenu             func(parts ui.MenuParts)
}

func (opt SegmentOption) hasMenu() bool {
	return opt.MenuOpen != nil && opt.RenderMenu != nil
}

type segmentedMenuSlotState struct {
	prevMenuOpen          bool
	suppressNextRadioOpen bool
}

// Options configures a short, finite single-choice control.
// Block distributes horizontal items equally across the actual parent width.
// Vertical stacks them; IconOnly hides labels only where an Icon is available.
// OnChange observes the updated caller-owned ID after native input.
type Options struct {
	Label        string
	Size         theme.ControlSize
	Block        bool
	Vertical     bool
	Round        bool
	IconOnly     bool
	Disabled     bool
	ReduceMotion bool
	OnChange     func(id string)
}

// Segmented selects an original ID using the same native radio primitives as
// MyGo SegmentedBase. Keep selected non-nil on the window model, and key the
// group before calling. Unknown, removed and disabled values are preserved;
// neither rendering nor reordering invents a replacement selection.
// Long labels wrap within items; natural-width horizontal tracks can wrap.
func Segmented[T ~string](c *ui.Context, selected *T, options []SegmentOption, o Options) ui.Element {
	t := c.Theme()
	tok := theme.TokensOf(c)
	innerRadius := tok.Radius.Control
	if o.Size == button.Compact || o.Size == button.Mini {
		innerRadius = tok.Radius.Small
	}
	if o.Round {
		innerRadius = o.Size.Height() / 2
	}
	outerRadius := theme.OuterRadius(innerRadius, theme.SpaceMicro)
	group := ui.RadioGroup(c, func() {}).Label(o.Label).Column().MinWidth(0).MaxWidthPercent(100).
		Gap(0).Padding(theme.SpaceMicro).Radius(outerRadius).
		Background(tok.Surface.Base).Disabled(o.Disabled).DimDisabled(false)
	groupDisabled := o.Disabled || group.IsDisabled()
	if tok.Traits.StrongBorders {
		border := tok.Border.Control
		group.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(r, border, outerRadius, 1)
		})
	}
	orientation := ui.Horizontal
	if o.Vertical {
		orientation = ui.Vertical
	}
	group.FocusGroup(orientation).Orientation(orientation)
	if o.Block {
		group.FillWidth()
	} else if !o.Vertical {
		group.AlignSelf(ui.Start)
	}
	owner := ui.Local(group, "mila-segmented-motion", func() segmentedMotionOwner { return segmentedMotionOwner{} })
	groupWatch := paintutil.BindDisabledWatch(c, group)
	group.Draw(func(_ *ui.Painter, _ ui.Rect) {
		groupWatch.Sample(c, &owner.lateDisabled)
	})
	padding, fontSize := segmentedItemMetrics(tok, o.Size)
	style := segmentedMeasureStyle{
		font:     ui.Font{Family: t.Font, Size: fontSize, Weight: segmentedFontWeight, Lang: c.Locale()},
		size:     o.Size,
		padding:  padding,
		iconSize: o.Size.IconSize(),
		iconOnly: o.IconOnly,
		vertical: o.Vertical,
		block:    o.Block,
	}
	availW := float32(0)
	if gw := group.LayoutBounds().W; gw > 0 {
		availW = max(0, gw-2*theme.SpaceMicro)
	}
	wordWidths := owner.itemWordWidths(style, options)
	planOpts := segmentedPlanOptions{
		size:     o.Size,
		block:    o.Block,
		vertical: o.Vertical,
		round:    o.Round,
		iconOnly: o.IconOnly,
	}
	minWidths := owner.planMinWidths(wordWidths, availW, planOpts)
	wrap := owner.shouldWrap(availW, planOpts)
	services := c.Services()
	reduced := motion.Reduced(c, o.ReduceMotion)
	still := reduced || groupDisabled || owner.lateDisabled || c.WindowHidden() || !c.WindowActive()
	group.Children(func() {
		c.Key("choices")
		choices := segmentedTrack(c, o, wrap)
		choices.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
			if !group.Valid() {
				return
			}
			if gw := group.LayoutBounds().W; gw > 0 {
				observed := max(0, gw-2*theme.SpaceMicro)
				if owner.planNeedsUpdate(observed, planOpts) || owner.shouldWrap(observed, planOpts) != wrap {
					services.Invalidate()
				}
			}
		})
		choices.Children(func() {
			for i, option := range options {
				c.Key(option.ID)
				if option.hasMenu() {
					renderSegmentedMenuOption(c, selected, option, o, style, tok, innerRadius, minWidths[i], groupDisabled)
					continue
				}
				pinnedW := segmentedPinnedWidth(option, o)
				item := segmentedItemGeometry(choiceinput.Radio(c, selected, T(option.ID), groupDisabled || option.Disabled), o, style, innerRadius, minWidths[i], pinnedW).
					Label(option.Label).Description(option.Description).Disabled(groupDisabled || option.Disabled)
				if o.IconOnly || pinnedW > 0 {
					item.Tooltip(option.Label)
				}
				tok.ConfigureFocusRing(item, false).FocusRingOffset(-3)
				item.TextColor(tok.Text.Muted)
				if string(*selected) == option.ID {
					item.TextColor(tok.Text.Primary)
				} else if !tok.Traits.StrokeElevation && !item.IsDisabled() && item.Hovered() {
					item.Background(tok.Surface.Hover)
				}
				if !item.IsDisabled() {
					item.Cursor(ui.CursorPointer)
					if tok.Traits.StrokeElevation && (item.Hovered() || item.Pressed()) {
						underline := tok.Border.Strong
						item.TextColor(tok.Text.Primary).DrawOver(func(p *ui.Painter, r ui.Rect) {
							p.Fill(ui.Rect{X: r.X + 8, Y: r.Y + r.H - 3, W: max(0, r.W-16), H: 1}, underline, 0)
						})
					} else if item.Pressed() {
						item.TextColor(tok.Text.Primary).Background(tok.Surface.Pressed)
					}
				}
				if o.OnChange != nil {
					item.OnChange(func() { o.OnChange(string(*selected)) })
				}
				item.Children(func() { segmentedContent(c, option, o, style, pinnedW > 0) })
			}
		})
		// A noninteractive underlay gives the native matched face its target box.
		// The real radios paint above the entire underlay, so a moving opaque
		// face never covers a neighboring label. Both layers share geometry.
		c.Key("underlay")
		track := segmentedTrack(c, o, wrap).Absolute().Top(theme.SpaceMicro).Left(theme.SpaceMicro).Right(theme.SpaceMicro).Bottom(theme.SpaceMicro).ZIndex(-1).AccessHidden(true).HitTest(segmentedDecorationHitTest)
		track.Children(func() {
			for i, option := range options {
				c.Key(option.ID)
				pinnedW := segmentedPinnedWidth(option, o)
				if option.hasMenu() {
					padY := segmentedItemPadY(o.Size)
					leadPad := segmentedMenuLeadPad(o, style, padY)
					slot := segmentedSlotGeometry(ui.Row(c), o, style, innerRadius, minWidths[i], pinnedW).
						AlignItems(ui.Stretch).Gap(0).Disabled(groupDisabled || option.Disabled)
					slot.Children(func() {
						if string(*selected) == option.ID {
							segmentedThumb(c, owner, innerRadius, still, tok)
						}
						styleSegmentedMenuBody(ui.Row(c), o, padY, leadPad).Opacity(0).Children(func() {
							segmentedContent(c, option, o, style, pinnedW > 0)
						})
						styleSegmentedMenuTrigger(ui.Box(c), o, style).Opacity(0)
					})
					continue
				}
				slot := segmentedItemGeometry(ui.Box(c), o, style, innerRadius, minWidths[i], pinnedW).Disabled(groupDisabled || option.Disabled)
				slot.Children(func() {
					if string(*selected) == option.ID {
						segmentedThumb(c, owner, innerRadius, still, tok)
					}
					segmentedContent(c, option, o, style, pinnedW > 0).Opacity(0)
				})
			}
		})
	})
	return group
}

func renderSegmentedMenuOption[T ~string](
	c *ui.Context,
	selected *T,
	option SegmentOption,
	o Options,
	style segmentedMeasureStyle,
	tok theme.Tokens,
	innerRadius, minWidth float32,
	groupDisabled bool,
) {
	optDisabled := groupDisabled || option.Disabled
	pinnedW := segmentedPinnedWidth(option, o)
	padY := segmentedItemPadY(o.Size)
	leadPad := segmentedMenuLeadPad(o, style, padY)
	slot := segmentedSlotGeometry(ui.Row(c), o, style, innerRadius, minWidth, pinnedW).
		AlignItems(ui.Stretch).Gap(0).Disabled(optDisabled).DimDisabled(false)
	slotState := ui.Local(slot, "mila-seg-menu", func() segmentedMenuSlotState { return segmentedMenuSlotState{} })
	wasSelected := string(*selected) == option.ID
	wasMenuOpen := slotState.prevMenuOpen
	if (optDisabled || c.WindowHidden()) && *option.MenuOpen {
		*option.MenuOpen = false
	}

	var radio ui.Element
	var parts ui.MenuParts
	slot.Children(func() {
		c.Key("choice")
		radio = styleSegmentedMenuBody(choiceinput.Radio(c, selected, T(option.ID), optDisabled), o, padY, leadPad).
			Radius(innerRadius).
			Font(style.font.Family).FontSize(style.font.Size).FontWeight(style.font.Weight).
			Label(option.Label).Description(option.Description).
			Disabled(optDisabled).DimDisabled(false)
		if o.IconOnly || pinnedW > 0 {
			radio.Tooltip(option.Label)
		}
		tok.ConfigureFocusRing(radio, false).FocusRingOffset(-3)
		if !optDisabled {
			radio.Cursor(ui.CursorPointer)
		}
		if o.OnChange != nil {
			radio.OnChange(func() { o.OnChange(string(*selected)) })
		}
		if !optDisabled && !c.WindowHidden() {
			if wasMenuOpen && radio.Pressed() {
				slotState.suppressNextRadioOpen = true
			}
			radio.OnClick(func() {
				if slotState.suppressNextRadioOpen {
					slotState.suppressNextRadioOpen = false
					return
				}
				if wasSelected && !wasMenuOpen && !radio.Changed() {
					*option.MenuOpen = true
				}
			})
			if !radio.Pressed() && !radio.Clicked() {
				slotState.suppressNextRadioOpen = false
			}
		} else {
			slotState.suppressNextRadioOpen = false
		}
		radio.Children(func() { segmentedContent(c, option, o, style, pinnedW > 0) })

		c.Key("menu")
		menuLabel := option.MenuLabel
		if menuLabel == "" {
			menuLabel = option.Label
		}
		parts = button.MenuButton(c, option.MenuOpen, menuLabel, button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         o.Size,
				IconOnly:     true,
				Disabled:     optDisabled,
				ReduceMotion: true,
			},
			Icon: icons.ChevronDown(),
		})
		if *option.MenuOpen && (optDisabled || c.WindowHidden()) {
			*option.MenuOpen = false
			parts.Trigger.Expanded(false)
		}
		styleSegmentedMenuTrigger(parts.Trigger, o, style).
			Background(ui.Transparent).Gradient(ui.Transparent, ui.Transparent, 0).
			Border(0, ui.Transparent).Radius(innerRadius).DimDisabled(false)
		tok.ConfigureFocusRing(parts.Trigger, false).FocusRingOffset(-3)
		if !optDisabled {
			parts.Trigger.Cursor(ui.CursorPointer)
		}
		option.RenderMenu(parts)
	})

	selectedNow := string(*selected) == option.ID
	menuOpenNow := *option.MenuOpen
	slotHovered := !optDisabled && (slot.Hovered() || radio.Hovered() || parts.Trigger.Hovered())
	slotPressed := !optDisabled && (slot.Pressed() || radio.Pressed() || parts.Trigger.Pressed())

	ink := tok.Text.Muted
	if selectedNow || (!optDisabled && (menuOpenNow || slotPressed)) {
		ink = tok.Text.Primary
	}
	if !selectedNow && !tok.Traits.StrokeElevation && slotHovered && !slotPressed {
		slot.Background(tok.Surface.Hover)
	}
	if !optDisabled {
		if tok.Traits.StrokeElevation && (slotHovered || slotPressed) {
			underline := tok.Border.Strong
			ink = tok.Text.Primary
			slot.DrawOver(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X + 8, Y: r.Y + r.H - 3, W: max(0, r.W-16), H: 1}, underline, 0)
			})
		} else if slotPressed {
			slot.Background(tok.Surface.Pressed)
		}
	}
	radio.TextColor(ink)
	parts.Trigger.TextColor(ink)
	slotState.prevMenuOpen = menuOpenNow
}

func segmentedTrack(c *ui.Context, o Options, wrap bool) ui.Element {
	track := ui.Row(c).MinWidth(0).MaxWidthPercent(100).Gap(segmentedTrackGap).AlignItems(ui.Stretch)
	if o.Vertical {
		track.Column().NoWrap()
	} else if wrap {
		track.Wrap()
	} else {
		track.NoWrap()
	}
	return track
}

func segmentedItemMetrics(tok theme.Tokens, size theme.ControlSize) (padding, fontSize float32) {
	switch size {
	case theme.ControlMini:
		return 4, tok.Typography.Caption
	case theme.ControlCompact:
		return 5, tok.Typography.Caption
	case theme.ControlSmall:
		return 6, tok.Typography.Caption
	case theme.ControlLarge:
		return 16, tok.Typography.Body
	default:
		return theme.SpaceControl, tok.Typography.Body
	}
}

func segmentedItemPadY(size theme.ControlSize) float32 {
	switch size {
	case theme.ControlCompact:
		return 2
	case theme.ControlMini:
		return 1
	default:
		return theme.SpaceMicro
	}
}

func segmentedMenuTriggerWidth(size theme.ControlSize) float32 {
	switch size {
	case theme.ControlMini:
		return 16
	case theme.ControlCompact:
		return 18
	case theme.ControlSmall:
		return 20
	case theme.ControlLarge:
		return 28
	default:
		return 24
	}
}

func segmentedMenuLeadPad(o Options, style segmentedMeasureStyle, padY float32) float32 {
	if o.IconOnly {
		return padY
	}
	return max(style.padding, 6)
}

func styleSegmentedMenuBody(el ui.Element, o Options, padY, leadPad float32) ui.Element {
	return el.Grow(1).MinWidth(0).MinHeight(o.Size.Height()).
		Padding(padY, 0).PaddingStart(leadPad).PaddingEnd(segmentedMenuContentGap).Center()
}

func styleSegmentedMenuTrigger(el ui.Element, o Options, style segmentedMeasureStyle) ui.Element {
	trigW := segmentedMenuTriggerWidth(o.Size)
	trigPadEnd := max(float32(2), style.padding-2)
	return el.Width(trigW).Height(o.Size.Height()).Shrink(0).Padding(0, 0).PaddingEnd(trigPadEnd)
}

func segmentedPinnedWidth(option SegmentOption, o Options) float32 {
	if option.Width > 0 && !o.Vertical && !o.Block {
		return option.Width
	}
	return 0
}

func segmentedSlotGeometry(slot ui.Element, o Options, style segmentedMeasureStyle, radius, minWidth, pinnedWidth float32) ui.Element {
	slot.Shrink(0).MaxWidthPercent(100).MinHeight(o.Size.Height()).Radius(radius).
		Font(style.font.Family).FontSize(style.font.Size).FontWeight(style.font.Weight)
	if pinnedWidth > 0 {
		slot.Width(pinnedWidth).MinWidth(0)
	} else {
		slot.MinWidth(minWidth)
	}
	if o.Block && !o.Vertical {
		slot.Basis(0).Grow(1).Shrink(1)
	}
	return slot
}

func segmentedItemGeometry(item ui.Element, o Options, style segmentedMeasureStyle, radius, minWidth, pinnedWidth float32) ui.Element {
	padY := segmentedItemPadY(o.Size)
	segmentedSlotGeometry(item, o, style, radius, minWidth, pinnedWidth).Padding(padY, style.padding).Center()
	if o.IconOnly {
		item.Padding(padY)
	}
	return item
}

func segmentedContent(c *ui.Context, option SegmentOption, o Options, style segmentedMeasureStyle, clip bool) ui.Element {
	return ui.Row(c).MinWidth(0).MaxWidthPercent(100).Gap(theme.SpaceInline).Center().AccessHidden(true).Children(func() {
		if option.Icon != nil {
			ui.Icon(c, option.Icon).Size(style.iconSize, style.iconSize).Shrink(0)
		}
		if !o.IconOnly || option.Icon == nil {
			txt := ui.Text(c, option.Label).
				Font(style.font.Family).FontSize(style.font.Size).FontWeight(style.font.Weight).Lang(style.font.Lang).
				MinWidth(0).Shrink(1).TextAlign(ui.Center)
			if clip {
				txt.SingleLine().Ellipsis("…")
			}
		}
	})
}

type segmentedMinWidthItem struct {
	label      string
	hasIcon    bool
	hasMenu    bool
	fixedWidth float32
}

type segmentedMeasureStyle struct {
	font     ui.Font
	size     theme.ControlSize
	padding  float32
	iconSize float32
	iconOnly bool
	vertical bool
	block    bool
}

type segmentedPlanOptions struct {
	size     theme.ControlSize
	block    bool
	vertical bool
	round    bool
	iconOnly bool
}

type segmentedMotionOwner struct {
	lateDisabled     bool
	hasStyle         bool
	style            segmentedMeasureStyle
	items            []segmentedMinWidthItem
	wordWidths       []float32
	naturalWidths    []float32
	maxWordWidth     float32
	cachedTrackValid bool
	cachedTrackOpts  segmentedPlanOptions
	cachedTrackW     float32
	planned          []float32
}

func (owner *segmentedMotionOwner) itemWordWidths(style segmentedMeasureStyle, options []SegmentOption) []float32 {
	n := len(options)
	if n == 0 {
		clear(owner.items)
		clear(owner.wordWidths)
		clear(owner.naturalWidths)
		clear(owner.planned)
		owner.items = owner.items[:0]
		owner.wordWidths = owner.wordWidths[:0]
		owner.naturalWidths = owner.naturalWidths[:0]
		owner.planned = owner.planned[:0]
		owner.maxWordWidth = 0
		owner.cachedTrackValid = false
		return nil
	}
	styleChanged := !owner.hasStyle || owner.style != style
	oldLen := len(owner.items)
	changed := styleChanged || n != oldLen
	if n < oldLen {
		clear(owner.items[n:])
		clear(owner.wordWidths[n:])
		clear(owner.naturalWidths[n:])
		owner.items = owner.items[:n]
		owner.wordWidths = owner.wordWidths[:n]
		owner.naturalWidths = owner.naturalWidths[:n]
	} else if n > oldLen {
		if cap(owner.items) < n {
			nextItems := make([]segmentedMinWidthItem, n)
			copy(nextItems, owner.items)
			owner.items = nextItems
		} else {
			owner.items = owner.items[:n]
		}
		if cap(owner.wordWidths) < n {
			nextWidths := make([]float32, n)
			copy(nextWidths, owner.wordWidths)
			owner.wordWidths = nextWidths
		} else {
			owner.wordWidths = owner.wordWidths[:n]
		}
		if cap(owner.naturalWidths) < n {
			nextNatural := make([]float32, n)
			copy(nextNatural, owner.naturalWidths)
			owner.naturalWidths = nextNatural
		} else {
			owner.naturalWidths = owner.naturalWidths[:n]
		}
	}
	pad := style.padding
	if style.iconOnly {
		pad = theme.SpaceMicro
	}
	for i, opt := range options {
		hasIcon := opt.Icon != nil
		hasMenu := opt.hasMenu()
		fixedW := float32(0)
		if opt.Width > 0 && !style.vertical && !style.block {
			fixedW = opt.Width
		}
		if !styleChanged && i < oldLen &&
			owner.items[i].label == opt.Label &&
			owner.items[i].hasIcon == hasIcon &&
			owner.items[i].hasMenu == hasMenu &&
			owner.items[i].fixedWidth == fixedW {
			continue
		}
		changed = true
		owner.items[i] = segmentedMinWidthItem{label: opt.Label, hasIcon: hasIcon, hasMenu: hasMenu, fixedWidth: fixedW}
		if style.vertical {
			owner.wordWidths[i] = 0
			owner.naturalWidths[i] = 0
			continue
		}
		if fixedW > 0 {
			owner.wordWidths[i] = fixedW
			owner.naturalWidths[i] = fixedW
			continue
		}
		horizChrome := 2 * pad
		if hasMenu {
			lead := pad
			if !style.iconOnly {
				lead = max(pad, 6)
			}
			horizChrome = lead + segmentedMenuContentGap + segmentedMenuTriggerWidth(style.size)
		}
		if style.iconOnly && hasIcon {
			owner.wordWidths[i] = 0
			owner.naturalWidths[i] = style.iconSize + horizChrome
			continue
		}
		if opt.Label == "" {
			owner.wordWidths[i] = 0
			natW := horizChrome
			if hasIcon {
				natW += style.iconSize + theme.SpaceInline
			}
			owner.naturalWidths[i] = natW
			continue
		}
		fullW, _ := ui.ShapeText(opt.Label, style.font, 0).Size()
		natW := fullW + horizChrome
		if hasIcon {
			natW += style.iconSize + theme.SpaceInline
		}
		owner.naturalWidths[i] = natW
		wordW := segmentedWidestUnit(style.font, opt.Label)
		if wordW <= 0 {
			owner.wordWidths[i] = 0
			continue
		}
		minW := float32(math.Ceil(float64(wordW))) + 1 + horizChrome
		if hasIcon {
			minW += style.iconSize + theme.SpaceInline
		}
		owner.wordWidths[i] = minW
	}
	if changed {
		var maxW float32
		for _, w := range owner.wordWidths {
			maxW = max(maxW, w)
		}
		owner.maxWordWidth = maxW
		owner.cachedTrackValid = false
	}
	owner.style = style
	owner.hasStyle = true
	return owner.wordWidths
}

func (owner *segmentedMotionOwner) naturalTrackWidth(o segmentedPlanOptions) float32 {
	n := len(owner.naturalWidths)
	if o.vertical || n == 0 {
		return 0
	}
	if owner.cachedTrackValid && owner.cachedTrackOpts == o {
		return owner.cachedTrackW
	}
	var sum float32
	for i, w := range owner.naturalWidths {
		effMin := segmentedPlannedWidthAt(owner.wordWidths, owner.maxWordWidth, owner.items, i, 0, o)
		sum += max(w, effMin)
	}
	if n > 1 {
		sum += segmentedTrackGap * float32(n-1)
	}
	owner.cachedTrackValid = true
	owner.cachedTrackOpts = o
	owner.cachedTrackW = sum
	return sum
}

func (owner *segmentedMotionOwner) shouldWrap(availW float32, o segmentedPlanOptions) bool {
	if o.vertical {
		return false
	}
	if o.block {
		return true
	}
	if availW <= 0 {
		return false
	}
	// Only enable flex wrapping when the observed track is genuinely narrower
	// than the natural single-line width of all items. Auto-sized tracks add
	// and subtract outer padding in float32, which can lose 1 ULP across
	// power-of-two boundaries (e.g. 64 DIP) and trigger a spurious wrap.
	return availW+0.5 < owner.naturalTrackWidth(o)
}

func (owner *segmentedMotionOwner) planMinWidths(wordWidths []float32, availW float32, opts segmentedPlanOptions) []float32 {
	n := len(wordWidths)
	if n == 0 {
		return nil
	}
	if len(owner.planned) > n {
		clear(owner.planned[n:])
		owner.planned = owner.planned[:n]
	} else if cap(owner.planned) < n {
		owner.planned = make([]float32, n)
	} else {
		owner.planned = owner.planned[:n]
	}
	for i := range n {
		owner.planned[i] = segmentedPlannedWidthAt(wordWidths, owner.maxWordWidth, owner.items, i, availW, opts)
	}
	return owner.planned
}

func (owner *segmentedMotionOwner) planNeedsUpdate(availW float32, opts segmentedPlanOptions) bool {
	if len(owner.planned) != len(owner.wordWidths) || len(owner.wordWidths) == 0 {
		return false
	}
	for i, cur := range owner.planned {
		next := segmentedPlannedWidthAt(owner.wordWidths, owner.maxWordWidth, owner.items, i, availW, opts)
		if math.Abs(float64(next-cur)) > 0.5 {
			return true
		}
	}
	return false
}

// segmentedPlannedWidthAt computes the MinWidth for item i given the track's
// observed available width. Both the interactive radio track and the underlay
// share this plan so selection motion and layout stay aligned while preventing
// narrow-container overflow and preserving equal-width Block tracks.
func segmentedPlannedWidthAt(wordWidths []float32, maxWord float32, items []segmentedMinWidthItem, i int, availW float32, o segmentedPlanOptions) float32 {
	if o.vertical {
		return 0
	}
	if o.iconOnly {
		want := o.size.Height()
		if i < len(items) && !items[i].hasIcon && wordWidths[i] > want {
			want = wordWidths[i]
		}
		if availW > 0 && want > availW {
			return availW
		}
		return want
	}
	floor := float32(0)
	if o.round {
		floor = o.size.Height() + 8
	}
	if o.block {
		if availW <= 0 {
			return 0
		}
		uniform := max(maxWord, floor)
		equalW := (availW - float32(len(wordWidths)-1)*segmentedTrackGap) / float32(len(wordWidths))
		if uniform <= equalW || uniform > availW {
			return 0
		}
		return uniform
	}
	// Natural-width horizontal items use Shrink(0) so words stay intact on wide
	// tracks without forcing an explicit MinWidth that would defeat
	// MaxWidthPercent(100) in narrow containers. Only Round enforces a floor,
	// capped to the observed track width.
	if floor > 0 && availW > 0 && floor > availW {
		return 0
	}
	return floor
}

// segmentedWidestUnit measures the widest indivisible text unit in label so
// Latin words stay intact on wide viewports while CJK phrases still wrap
// naturally across characters in narrow containers.
func segmentedWidestUnit(font ui.Font, label string) float32 {
	var widest float32
	measure := func(token string) {
		if token == "" {
			return
		}
		w, _ := ui.ShapeText(token, font, 0).Size()
		widest = max(widest, w)
	}
	start := -1
	for i, r := range label {
		if unicode.IsSpace(r) {
			if start >= 0 {
				measure(label[start:i])
				start = -1
			}
			continue
		}
		if isBreakableIdeograph(r) {
			if start >= 0 {
				measure(label[start:i])
				start = -1
			}
			measure(label[i : i+utf8.RuneLen(r)])
			continue
		}
		if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		measure(label[start:])
	}
	return widest
}

func isBreakableIdeograph(r rune) bool {
	return unicode.Is(unicode.Han, r) ||
		unicode.Is(unicode.Hiragana, r) ||
		unicode.Is(unicode.Katakana, r) ||
		unicode.Is(unicode.Hangul, r)
}

type segmentedThumbMatch struct{ owner *segmentedMotionOwner }

var segmentedSpring = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSlow, Bounce: .08}}

func segmentedThumb(c *ui.Context, owner *segmentedMotionOwner, radius float32, still bool, tok theme.Tokens) {
	// The moving thumb is opaque so its face stays legible over the track.
	face := theme.Composite(tok.Selection.Surface, tok.Surface.Base)
	c.Key("selected-face")
	thumb := ui.Box(c).Absolute().Top(0).Right(0).Bottom(0).Left(0).
		Radius(radius).Background(face).Border(1, tok.Selection.Border).
		AccessHidden(true).HitTest(segmentedDecorationHitTest)
	if tok.Mode == theme.AppearanceLight {
		tok.Shadow.Subtle.Apply(thumb)
	}
	transition := ui.ElementTransition{Match: segmentedThumbMatch{owner}, Animation: &segmentedSpring}
	if still {
		transition.Animation = nil
		transition.Duration = -1
	}
	thumb.Transition(transition)
}

func segmentedDecorationHitTest(float32, float32, ui.Rect) bool { return false }
