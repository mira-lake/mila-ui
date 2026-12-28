package tabscore

import "github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"

const (
	// CompressMinTabWidth is the minimum per-tab width floor in DIP.
	CompressMinTabWidth       float32 = 32
	compressMinTabWidth       float32 = CompressMinTabWidth
	compressDefaultMaxWidth   float32 = 220
	compressCompactMaxWidth   float32 = 200
	compressCloseAllWidth     float32 = 110
	scrollShedMaxWidth        float32 = 84
	compressLabelMinWidth     float32 = 56
	compressActiveCloseMinW   float32 = 48
	compressMiniCloseMaxWidth float32 = 72
	scrollDefaultMaxTabWidth  float32 = 260
)

// OverflowState tracks committed strip and accessory widths used to compute
// scroll-arrow overflow visibility and compression width budgets without
// feedback oscillation. Measure against the whole rail so scroll arrows cannot
// keep themselves visible by making an otherwise fitting list overflow. In
// compression mode, budget derives solely from stripRow and fixed accessory
// bounds (never ListWidth).
type OverflowState struct {
	Width         float32
	ViewportWidth float32
	ListWidth     float32
	LeadingWidth  float32
	AddWidth      float32
	TrailingWidth float32
}

// UpdateMeasurements applies a newly measured geometry snapshot using a 0.5 DIP
// hysteresis threshold to prevent relayout loops. Non-finite or negative widths
// normalize to 0 so invalid geometry cannot trigger endless invalidations.
func (s *OverflowState) UpdateMeasurements(m OverflowState) (changed, viewportChanged bool) {
	if s == nil {
		return false, false
	}
	w := kernelbase.NonNegFinite32(m.Width)
	vpW := kernelbase.NonNegFinite32(m.ViewportWidth)
	listW := kernelbase.NonNegFinite32(m.ListWidth)
	leadW := kernelbase.NonNegFinite32(m.LeadingWidth)
	addW := kernelbase.NonNegFinite32(m.AddWidth)
	trailW := kernelbase.NonNegFinite32(m.TrailingWidth)

	if kernelbase.Abs32(s.Width-w) <= 0.5 &&
		kernelbase.Abs32(s.ViewportWidth-vpW) <= 0.5 &&
		kernelbase.Abs32(s.ListWidth-listW) <= 0.5 &&
		kernelbase.Abs32(s.LeadingWidth-leadW) <= 0.5 &&
		kernelbase.Abs32(s.AddWidth-addW) <= 0.5 &&
		kernelbase.Abs32(s.TrailingWidth-trailW) <= 0.5 {
		return false, false
	}
	if s.ViewportWidth > 0 && vpW > 0 && kernelbase.Abs32(s.ViewportWidth-vpW) > 0.5 {
		viewportChanged = true
	}
	s.Width, s.ViewportWidth, s.ListWidth = w, vpW, listW
	s.LeadingWidth, s.AddWidth, s.TrailingWidth = leadW, addW, trailW
	return true, viewportChanged
}

func (s *OverflowState) scrollBaseWidth(o StripOptions, m StripMetrics, hasTrailing bool) float32 {
	return kernelbase.NonNegFinite32(s.Width) - stripInsetH(o, m) -
		reserveWithGap(kernelbase.NonNegFinite32(s.LeadingWidth), m.SpaceMicro) -
		slotReserve(s.TrailingWidth, m.SpaceMicro, hasTrailing)
}

// NeedsNavigation reports whether a non-deck, scrollable tab strip exceeds its
// available rail width and still has room for at least one minimum-width tab
// between backward and forward paging buttons.
func (s *OverflowState) NeedsNavigation(o StripOptions, m StripMetrics, hasAdd, hasTrailing bool) bool {
	if s == nil {
		return false
	}
	m = normalizeMetrics(m)
	listW := kernelbase.NonNegFinite32(s.ListWidth)
	width := s.scrollBaseWidth(o, m, hasTrailing)
	if hasAdd {
		width -= addReserve(o.Compact)
	}
	if !kernelbase.IsFinite32(width) || width <= 0 || listW <= width+0.5 {
		return false
	}
	return width-navReserve(o.Compact, m) >= compressMinTabWidth
}

// CompressBudget computes the available viewport width and inner tab width for
// OverflowCompress mode solely from strip width and fixed accessory widths.
func (s *OverflowState) CompressBudget(o StripOptions, m StripMetrics, hasLeading, hasAdd, hasTrailing bool) (availViewportW, availTabW float32, measured bool) {
	if s == nil || !kernelbase.IsFinite32(s.Width) || s.Width <= 0 {
		return 0, 0, false
	}
	m = normalizeMetrics(m)
	childCount := 2 // scroll viewport and trailing flexible spacer
	used := stripInsetH(o, m)
	if hasLeading {
		childCount++
		used += kernelbase.NonNegFinite32(s.LeadingWidth)
	}
	if hasAdd {
		childCount++
		used += kernelbase.NonNegFinite32(s.AddWidth)
	}
	if hasTrailing {
		childCount++
		used += kernelbase.NonNegFinite32(s.TrailingWidth)
	}
	used += float32(childCount-1) * m.SpaceMicro
	availViewportW = max(float32(0), s.Width-used)
	if !kernelbase.IsFinite32(availViewportW) {
		availViewportW = 0
	}
	availTabW = max(float32(0), availViewportW-listInsetH(o))
	return availViewportW, availTabW, true
}

// CappedScrollMaxTabWidth returns the effective MaxTabWidth for scroll mode,
// capping very long labels against the stable rail width independent of scroll
// arrow visibility to prevent fit/overflow oscillation.
func (s *OverflowState) CappedScrollMaxTabWidth(o StripOptions, m StripMetrics, count int, hasAdd, hasTrailing bool) float32 {
	maxW := kernelbase.FiniteOrZero32(o.MaxTabWidth)
	if o.Overflow == OverflowCompress || o.Variant == VariantDeck || s == nil || !kernelbase.IsFinite32(s.Width) || s.Width <= 0 {
		return maxW
	}
	m = normalizeMetrics(m)
	// Use a stable cap independent of arrow visibility to avoid
	// fit/overflow oscillation with a few very long labels.
	limit := s.scrollBaseWidth(o, m, hasTrailing)
	if count > 1 {
		limit -= navReserve(o.Compact, m)
	}
	limit = max(float32(40), limit)
	if hasAdd {
		limit = max(float32(40), limit-addReserve(o.Compact))
	}
	if maxW <= 0 {
		maxW = scrollDefaultMaxTabWidth
	}
	return min(maxW, limit)
}

// CompressTabWidth computes the uniform per-tab width in DIP for
// OverflowCompress mode, clamped between the 32 DIP floor and the configured
// or default maximum width. The floor takes precedence even before measurement.
func CompressTabWidth(availTabW float32, count int, o StripOptions, m StripMetrics, measured bool) float32 {
	maxW := compressMaxTabWidth(o)
	if !measured || count <= 0 {
		return maxW
	}
	m = normalizeMetrics(m)
	avail := kernelbase.NonNegFinite32(availTabW)
	slotW := min(maxW, (avail-float32(count-1)*m.SpaceMicro)/float32(count))
	if !kernelbase.IsFinite32(slotW) {
		return compressMinTabWidth
	}
	return max(compressMinTabWidth, slotW)
}

func compressMaxTabWidth(o StripOptions) float32 {
	if kernelbase.PosFinite32(o.MaxTabWidth) {
		return max(compressMinTabWidth, o.MaxTabWidth)
	}
	if o.Compact {
		return compressCompactMaxWidth
	}
	return compressDefaultMaxWidth
}

func reserveWithGap(w, spaceMicro float32) float32 {
	if w > 0 {
		return w + spaceMicro
	}
	return 0
}

func slotReserve(w, spaceMicro float32, mounted bool) float32 {
	w = kernelbase.NonNegFinite32(w)
	if !mounted && w <= 0 {
		return 0
	}
	return w + spaceMicro
}

func navReserve(compact bool, m StripMetrics) float32 {
	btnW := float32(28)
	if compact {
		btnW = 24
	}
	return 2 * (btnW + m.SpaceMicro)
}

func addReserve(compact bool) float32 {
	if compact {
		return 36 // 24 DIP add target, 8 DIP margins and 4 DIP rail gap.
	}
	return 40 // 28 DIP add target, 8 DIP margins and 4 DIP rail gap.
}

func stripInsetH(o StripOptions, m StripMetrics) float32 {
	if o.Compact {
		return 2 * m.SpaceTight
	}
	if o.Variant == VariantDeck {
		return 2 * m.BorderWidthBase
	}
	if kernelbase.PosFinite32(o.StripInset) {
		return 2 * o.StripInset
	}
	return 0
}

func listInsetH(o StripOptions) float32 {
	if o.Variant == VariantDeck && !o.Compact {
		return 6
	}
	return 0
}

// LeadingMarginH returns the horizontal margin reserved around the leading
// search trigger in DIP.
func LeadingMarginH(compact bool) float32 {
	if compact {
		return 0
	}
	return 4
}

// AddMarginH returns the horizontal margin reserved around the add button in DIP.
func AddMarginH(v Variant) float32 {
	if v == VariantDeck {
		return 4
	}
	return 8
}

// RowHeight returns the visible tab button height in DIP for o.
func RowHeight(o StripOptions) float32 {
	switch o.Variant {
	case VariantDeck:
		if o.Compact {
			return 28
		}
		return 34
	case VariantPlucked:
		return pluckedVisibleHeightFor(o.Compact)
	default:
		if o.Compact {
			return 35
		}
		return 38
	}
}

// StripMinHeight returns the minimum height of the strip container in DIP,
// including Plucked downward swing room and Deck vertical rail padding.
func StripMinHeight(o StripOptions) float32 {
	if o.Variant == VariantPlucked {
		return RowHeight(o) + PluckedSwingRoom(o.Compact)
	}
	if o.Compact {
		return 36
	}
	if o.Variant == VariantDeck {
		return RowHeight(o) + 6 // 3 DIP vertical list padding on each side.
	}
	return RowHeight(o)
}

// DeckOverflowRadii resolves the left and right corner radii for deck overflow
// edge gradients, squaring off corners adjacent to leading or trailing chrome
// while mirroring for RTL.
func DeckOverflowRadii(baseRadius float32, compact, hasLeading, hasAdd, hasTrailing, rtl bool) (leftRadius, rightRadius float32) {
	radius := kernelbase.NonNegFinite32(baseRadius)
	if compact {
		radius = 0
	}
	leftRadius, rightRadius = radius, radius
	if hasLeading {
		if rtl {
			rightRadius = 0
		} else {
			leftRadius = 0
		}
	}
	if hasAdd || hasTrailing {
		if rtl {
			leftRadius = 0
		} else {
			rightRadius = 0
		}
	}
	return leftRadius, rightRadius
}

// ScrollButtonAtEdge reports whether the backward or forward paging arrow has
// reached its horizontal scroll boundary.
func ScrollButtonAtEdge(scrollX, maxX float32, forward bool) bool {
	sx := kernelbase.NonNegFinite32(scrollX)
	mx := kernelbase.NonNegFinite32(maxX)
	if forward {
		return sx >= mx-0.5
	}
	return sx <= 0.5
}

// StepScrollX computes the next clamped horizontal scroll position for a paging
// button click, stepping by 70% of viewport width (minimum 40 DIP).
func StepScrollX(scrollX, maxX, viewportW float32, forward bool) float32 {
	sx := kernelbase.NonNegFinite32(scrollX)
	mx := kernelbase.NonNegFinite32(maxX)
	step := max(float32(40), kernelbase.NonNegFinite32(viewportW)*0.7)
	if !forward {
		step = -step
	}
	next := sx + step
	if !kernelbase.IsFinite32(next) {
		if forward {
			return mx
		}
		return 0
	}
	return max(float32(0), min(mx, next))
}

// OverflowFadeGeometry computes edge fade visibility, width, and vertical inset
// for scrolled tab strips (typically Deck).
func OverflowFadeGeometry(viewport, listBounds Rect, deck bool) (showLeft, showRight bool, fadeW, inset float32) {
	if !kernelbase.IsFiniteRect(viewport) || !kernelbase.IsFiniteRect(listBounds) || viewport.W <= 0 {
		return false, false, 0, 0
	}
	capW, tolerance := float32(24), float32(0.5)
	if deck {
		if viewport.W <= 24 || viewport.H <= 4 {
			return false, false, 0, 0
		}
		capW, tolerance, inset = 18, 1, 1
	}
	if listBounds.W <= viewport.W+tolerance {
		return false, false, 0, 0
	}
	fadeW = min(capW, viewport.W*0.18)
	showLeft = listBounds.X < viewport.X-tolerance
	showRight = listBounds.X+listBounds.W > viewport.X+viewport.W+tolerance
	return showLeft, showRight, fadeW, inset
}

// OverflowSeamGeometry computes crisp vertical hairline edge-cue geometry for
// scrolled non-deck strips. When maxH > 0, the seam stops within the visible
// tab band above any downward swing room (such as Plucked).
func OverflowSeamGeometry(viewport, listBounds Rect, maxH float32) (showLeft, showRight bool, y, h float32) {
	const tolerance = float32(0.5)
	if !kernelbase.IsFiniteRect(viewport) || !kernelbase.IsFiniteRect(listBounds) {
		return false, false, 0, 0
	}
	effH := viewport.H
	if kernelbase.PosFinite32(maxH) && maxH < effH {
		effH = maxH
	}
	if viewport.W <= 0 || effH <= 8 || listBounds.W <= viewport.W+tolerance {
		return false, false, 0, 0
	}
	y = viewport.Y + 4
	h = effH - 8
	showLeft = listBounds.X < viewport.X-tolerance
	showRight = listBounds.X+listBounds.W > viewport.X+viewport.W+tolerance
	return showLeft, showRight, y, h
}

// TabItemLayout holds the resolved progressive-shedding visibility, close
// button size, spacing, and max width for one tab item.
type TabItemLayout struct {
	ShowClose      bool
	ShowLabel      bool
	CloseSize      ControlSize
	Gap            float32
	SidePad        float32
	ClosePad       float32
	UnderlineInset float32
	MaxWidth       float32
}

// ResolveTabLayout computes progressive element shedding, close button size,
// and horizontal spacing for a single tab item.
func ResolveTabLayout(o StripOptions, m StripMetrics, closable, on bool, tabW float32) TabItemLayout {
	m = normalizeMetrics(m)
	compress := o.Overflow == OverflowCompress
	tw := kernelbase.NonNegFinite32(tabW)

	maxW := kernelbase.FiniteOrZero32(o.MaxTabWidth)
	if maxW <= 0 {
		maxW = scrollDefaultMaxTabWidth
	}
	if compress {
		maxW = tw
	}

	shed := compress || maxW < scrollShedMaxWidth
	effW := maxW
	showClose := closable
	showLabel := true
	if shed {
		showClose = closable && (effW >= compressCloseAllWidth || (on && effW >= compressActiveCloseMinW))
		showLabel = effW >= compressLabelMinWidth
	}

	closeSize := resolveCloseButtonSize(o.Compact, shed, effW)

	gap := m.SpaceInline
	sidePad := m.SpaceControl
	closePad := float32(4)
	if o.Compact {
		gap = m.SpaceMicro
		sidePad = m.SpaceTight
		closePad = m.SpaceHairline
	}
	underlineInset := sidePad
	if shed {
		if !showLabel {
			if showClose {
				gap = m.SpaceHairline
				sidePad = m.SpaceMicro
			} else {
				gap = 0
				sidePad = m.SpaceHairline
			}
			closePad = m.SpaceHairline
			underlineInset = m.SpaceMicro
		} else if effW < compressCloseAllWidth {
			gap = m.SpaceMicro
			sidePad = m.SpaceInline
			closePad = m.SpaceHairline
			underlineInset = sidePad
		}
	}

	return TabItemLayout{
		ShowClose:      showClose,
		ShowLabel:      showLabel,
		CloseSize:      closeSize,
		Gap:            gap,
		SidePad:        sidePad,
		ClosePad:       closePad,
		UnderlineInset: underlineInset,
		MaxWidth:       maxW,
	}
}

func resolveCloseButtonSize(compact, compress bool, tabW float32) ControlSize {
	if compress {
		if tabW < compressMiniCloseMaxWidth {
			return ControlMini
		}
		if tabW < compressCloseAllWidth {
			return ControlCompact
		}
	}
	if compact {
		return ControlCompact
	}
	return ControlSmall
}

// AttentionDotRect returns the 4x4 DIP badge rectangle painted in the corner
// of an icon-only compressed tab when Attention is non-empty.
func AttentionDotRect(r Rect, rtl bool) (Rect, bool) {
	if !kernelbase.IsFiniteRect(r) || r.W < 12 || r.H < 12 {
		return Rect{}, false
	}
	const dot = float32(4)
	x := r.X + r.W - dot - 3
	if rtl {
		x = r.X + 3
	}
	return checkedDecoration(Rect{X: x, Y: r.Y + 4, W: dot, H: dot})
}

// DeckAddDividerRect returns the 1 DIP separator line rectangle flanking the
// Deck add button.
func DeckAddDividerRect(r Rect, spaceMicro, divH float32, rtl bool) (Rect, bool) {
	if !kernelbase.IsFiniteRect(r) || r.W <= 0 || r.H <= 0 || !kernelbase.PosFinite32(divH) {
		return Rect{}, false
	}
	if !kernelbase.IsFinite32(spaceMicro) || spaceMicro < 0 {
		spaceMicro = 4
	}
	x := r.X - spaceMicro/2 - 0.5
	if rtl {
		x = r.X + r.W + spaceMicro/2 - 0.5
	}
	return checkedDecoration(Rect{X: x, Y: r.Y + (r.H-divH)/2, W: 1, H: divH})
}

// DeckTabDividerRect returns the 1 DIP inactive tab separator line rectangle
// drawn beside the left visual neighbor in Deck mode.
func DeckTabDividerRect(r Rect, spaceMicro float32, rtl bool) (Rect, bool) {
	if !kernelbase.IsFiniteRect(r) || r.W <= 0 || r.H <= 0 {
		return Rect{}, false
	}
	if !kernelbase.IsFinite32(spaceMicro) || spaceMicro < 0 {
		spaceMicro = 4
	}
	x := r.X + r.W + spaceMicro/2 - 0.5
	if rtl {
		x = r.X - spaceMicro/2 - 0.5
	}
	h := min(float32(14), max(float32(8), r.H-18))
	return checkedDecoration(Rect{X: x, Y: r.Y + (r.H-h)/2, W: 1, H: h})
}

func checkedDecoration(r Rect) (Rect, bool) {
	if !kernelbase.IsFiniteRect(r) {
		return Rect{}, false
	}
	return r, true
}
