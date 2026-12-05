package segmented

import (
	"math"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	segmentedTrackGap   float32 = 2
	segmentedFontWeight int     = 500
)

// SegmentOption is one exclusive choice. IDs must be nonempty and unique;
// Label is required, including for icon-only choices.
type SegmentOption struct {
	ID, Label, Description string
	Icon                   *ui.SVG
	Disabled               bool
}

// Options configures a short, finite single-choice control.
// Block distributes horizontal items equally across the actual parent width.
// Vertical stacks them; IconOnly hides labels only where an Icon is available.
// OnChange observes the updated caller-owned ID after native input.
type Options struct {
	Label        string
	Size         button.Size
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
	black := tok.Mode == theme.AppearanceBlack
	if black || tok.HighContrast {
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
		padding:  padding,
		iconSize: o.Size.IconSize(),
		iconOnly: o.IconOnly,
		vertical: o.Vertical,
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
				item := segmentedItemGeometry(choiceinput.Radio(c, selected, T(option.ID), groupDisabled || option.Disabled), o, style, innerRadius, minWidths[i]).
					Label(option.Label).Description(option.Description).Disabled(groupDisabled || option.Disabled)
				if o.IconOnly {
					item.Tooltip(option.Label)
				}
				tok.ConfigureFocusRing(item, false).FocusRingOffset(-3)
				item.TextColor(tok.Text.Muted)
				if string(*selected) == option.ID {
					item.TextColor(tok.Text.Primary)
				} else if !black && !item.IsDisabled() && item.Hovered() {
					item.Background(tok.Surface.Hover)
				}
				if !item.IsDisabled() {
					item.Cursor(ui.CursorPointer)
					if black && (item.Hovered() || item.Pressed()) {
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
				item.Children(func() { segmentedContent(c, option, o, style) })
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
				slot := segmentedItemGeometry(ui.Box(c), o, style, innerRadius, minWidths[i]).Disabled(groupDisabled || option.Disabled)
				slot.Children(func() {
					if string(*selected) == option.ID {
						segmentedThumb(c, owner, innerRadius, still, tok)
					}
					segmentedContent(c, option, o, style).Opacity(0)
				})
			}
		})
	})
	return group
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

func segmentedItemMetrics(tok theme.Tokens, size button.Size) (padding, fontSize float32) {
	switch size {
	case button.Mini:
		return 4, tok.Typography.Caption
	case button.Compact:
		return 5, tok.Typography.Caption
	case button.Small:
		return 6, tok.Typography.Caption
	case button.Large:
		return 16, tok.Typography.Body
	default:
		return theme.SpaceControl, tok.Typography.Body
	}
}

func segmentedItemGeometry(item ui.Element, o Options, style segmentedMeasureStyle, radius, minWidth float32) ui.Element {
	padY := theme.SpaceMicro
	switch o.Size {
	case button.Compact:
		padY = 2
	case button.Mini:
		padY = 1
	}
	item.Shrink(0).MinWidth(minWidth).MaxWidthPercent(100).MinHeight(o.Size.Height()).
		Padding(padY, style.padding).Radius(radius).Center().
		Font(style.font.Family).FontSize(style.font.Size).FontWeight(style.font.Weight)
	if o.Block && !o.Vertical {
		item.Basis(0).Grow(1).Shrink(1)
	}
	if o.IconOnly {
		item.Padding(padY)
	}
	return item
}

func segmentedContent(c *ui.Context, option SegmentOption, o Options, style segmentedMeasureStyle) ui.Element {
	return ui.Row(c).MinWidth(0).MaxWidthPercent(100).Gap(theme.SpaceInline).Center().AccessHidden(true).Children(func() {
		if option.Icon != nil {
			ui.Icon(c, option.Icon).Size(style.iconSize, style.iconSize).Shrink(0)
		}
		if !o.IconOnly || option.Icon == nil {
			ui.Text(c, option.Label).
				Font(style.font.Family).FontSize(style.font.Size).FontWeight(style.font.Weight).Lang(style.font.Lang).
				MinWidth(0).Shrink(1).TextAlign(ui.Center)
		}
	})
}

type segmentedMinWidthItem struct {
	label   string
	hasIcon bool
}

type segmentedMeasureStyle struct {
	font     ui.Font
	padding  float32
	iconSize float32
	iconOnly bool
	vertical bool
}

type segmentedPlanOptions struct {
	size     button.Size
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
		if !styleChanged && i < oldLen && owner.items[i].label == opt.Label && owner.items[i].hasIcon == hasIcon {
			continue
		}
		changed = true
		owner.items[i] = segmentedMinWidthItem{label: opt.Label, hasIcon: hasIcon}
		if style.vertical {
			owner.wordWidths[i] = 0
			owner.naturalWidths[i] = 0
			continue
		}
		if style.iconOnly && hasIcon {
			owner.wordWidths[i] = 0
			owner.naturalWidths[i] = style.iconSize + 2*pad
			continue
		}
		if opt.Label == "" {
			owner.wordWidths[i] = 0
			natW := 2 * pad
			if hasIcon {
				natW += style.iconSize + theme.SpaceInline
			}
			owner.naturalWidths[i] = natW
			continue
		}
		fullW, _ := ui.ShapeText(opt.Label, style.font, 0).Size()
		natW := fullW + 2*pad
		if hasIcon {
			natW += style.iconSize + theme.SpaceInline
		}
		owner.naturalWidths[i] = natW
		wordW := segmentedWidestUnit(style.font, opt.Label)
		if wordW <= 0 {
			owner.wordWidths[i] = 0
			continue
		}
		minW := float32(math.Ceil(float64(wordW))) + 1 + 2*pad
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
