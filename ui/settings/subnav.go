package settings

import (
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SubNavOrientation chooses whether in-page secondary navigation renders as a
// horizontal tab strip above content, a vertical rail beside content, or
// adapts automatically to the container's allocated width.
type SubNavOrientation uint8

const (
	// SubNavAuto uses a vertical side rail when the container is at least
	// VerticalBreakpoint DIPs wide and switches to a horizontal strip below it.
	SubNavAuto SubNavOrientation = iota
	// SubNavHorizontal always renders a horizontal pill-tab strip above content.
	SubNavHorizontal
	// SubNavVertical always renders a vertical rail beside content.
	SubNavVertical
)

// SubNavItem describes one local section inside a settings page.
// ID must be non-empty, stable, and unique within the SubNavLayout call.
// Modified shows a subtle accent indicator dot beside the label.
type SubNavItem struct {
	ID       string
	Label    string
	Icon     *ui.SVG
	Badge    string
	Modified bool
	Disabled bool
}

// SubNavOptions configures an in-page secondary navigation layout.
// When ViewportHeight > 0 or FillHeight is true, the navigation rail or strip
// stays pinned while the active content panel scrolls independently. Optional
// *Func fields override their static counterparts reactively when non-nil.
type SubNavOptions struct {
	// ActiveIDFunc optionally supplies a reactive *ui.Signal[string] override.
	// When non-nil, returning nil falls back to component-local state rather
	// than the static activeID argument.
	ActiveIDFunc func() *ui.Signal[string]
	// Label is the accessible name of the tablist.
	Label     string
	LabelFunc func() string
	// Orientation controls horizontal, vertical, or width-adaptive placement.
	Orientation     SubNavOrientation
	OrientationFunc func() SubNavOrientation
	// Style selects the tab presentation: SubNavStyleDefault renders a segmented
	// pill tray (horizontal) or side rail (vertical/SubNavAuto wide);
	// SubNavStyleCard wraps a horizontal tabs.Plucked strip and content panel in
	// a single theme card (including under SubNavAuto so resizing never unmounts
	// card state). Explicit SubNavVertical always renders the side rail.
	Style     SubNavStyle
	StyleFunc func() SubNavStyle
	// VerticalBreakpoint is the container width threshold in DIPs for SubNavAuto.
	// Zero defaults to 720 DIPs.
	VerticalBreakpoint     float32
	VerticalBreakpointFunc func() float32
	// RailWidth is the vertical rail width in DIPs. Zero defaults to 176 DIPs.
	RailWidth     float32
	RailWidthFunc func() float32
	// ViewportHeight bounds SubNavLayout's height in DIPs so navigation stays
	// pinned while the active panel scrolls independently. Under SubNavStyleCard
	// it acts as a maximum height so short panels still hug their content.
	ViewportHeight     float32
	ViewportHeightFunc func() float32
	// FillHeight bounds SubNavLayout to its parent's remaining height so
	// navigation stays pinned while the active panel scrolls independently.
	// SubNavStyleDefault/vertical fills the parent height; SubNavStyleCard hugs
	// short content tightly and caps to the parent's remaining height on overflow.
	FillHeight     bool
	FillHeightFunc func() bool
	// Disabled prevents tab switching and mutes selection styling.
	Disabled     bool
	DisabledFunc func() bool
	// ReduceMotion disables tab transition animations in addition to system settings.
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	// PanelOwnsScroll lets the active panel manage its own scroll region when
	// bounded by ViewportHeight or FillHeight instead of wrapping content in an
	// outer scroll container. Use this when the panel mounts a self-scrolling
	// layout such as PinnedStage with FillHeight so nested scroll containers do
	// not conflict. Under SubNavStyleCard, horizontal card edges are left
	// unpadded so self-scrolling panels keep scrollbars flush against the card
	// border (PinnedStage inherits the 20-DIP card inset automatically; custom
	// scroll panels supply their own horizontal content padding). When
	// PanelOwnsScroll is true, Scroll is unused.
	PanelOwnsScroll     bool
	PanelOwnsScrollFunc func() bool
	// Scroll optionally tracks the active panel scroll offset when bounded by
	// ViewportHeight or FillHeight. Leaving Scroll nil allocates per-mount state
	// that resets to top when switching tabs.
	Scroll *ui.ScrollState
	// OnChange fires when the user selects a different item.
	OnChange func(id string)
}

var subNavPillSpring = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSlow, Bounce: .06}}

// SubNavSpacer keeps vertical rhythm consistent when composing custom blocks
// inside a settings panel.
const SubNavSpacer float32 = theme.SpaceSection

type subNavItemSnap struct {
	items []SubNavItem
	keys  []string
	byID  map[string]SubNavItem
}

func buildSubNavSnap(items []SubNavItem) subNavItemSnap {
	if len(items) == 0 {
		return subNavItemSnap{}
	}
	keys := make([]string, len(items))
	byID := make(map[string]SubNavItem, len(items))
	for i, it := range items {
		keys[i] = it.ID
		byID[it.ID] = it
	}
	return subNavItemSnap{items: items, keys: keys, byID: byID}
}

// SubNavLayout composes in-page secondary navigation (horizontal tabs or a
// vertical rail) with the active content panel using roving keyboard focus,
// arrow/Home/End navigation, and tab-to-panel ARIA linkage. The caller owns
// activeID; when activeID is nil (and ActiveIDFunc is nil), SubNavLayout
// retains its active tab in component-local state. If activeID is empty or
// points to a missing/disabled item, the first enabled item is presented.
func SubNavLayout[V ui.ListValue[SubNavItem]](activeID *ui.Signal[string], items V, o SubNavOptions, content func(activeID string)) ui.Element {
	c := ui.Current()
	itemsMemo := subNavItemsReader(items)
	snapMemo := ui.NewMemoFunc(func() subNavItemSnap {
		return buildSubNavSnap(itemsMemo.Get())
	}, nil)

	readLabel := optString(o.Label, o.LabelFunc)
	readOrient := optOrientation(o.Orientation, o.OrientationFunc)
	readStyle := optSubNavStyle(o.Style, o.StyleFunc)
	readBreakpoint := optFloat32(o.VerticalBreakpoint, o.VerticalBreakpointFunc)
	readRailW := optFloat32(o.RailWidth, o.RailWidthFunc)
	readVH := optFloat32(o.ViewportHeight, o.ViewportHeightFunc)
	readFillH := optBool(o.FillHeight, o.FillHeightFunc)
	readOwnDis := optBool(o.Disabled, o.DisabledFunc)
	readReduce := optBool(o.ReduceMotion, o.ReduceMotionFunc)
	readPanelOwnsScroll := optBool(o.PanelOwnsScroll, o.PanelOwnsScrollFunc)

	ownDisabled := ui.NewMemo(readOwnDis)
	reduced := combineReduce(readReduce)

	localActive := ui.NewSignal("")
	activeSigMemo := ui.NewMemo(func() *ui.Signal[string] {
		if o.ActiveIDFunc != nil {
			if sig := o.ActiveIDFunc(); sig != nil {
				return sig
			}
			return localActive
		}
		if activeID != nil {
			return activeID
		}
		return localActive
	})

	type activeOwnerIdentity struct {
		sig *ui.Signal[string]
		gen uint64
	}
	var lastOwnerSig *ui.Signal[string]
	var ownerGen uint64
	activeOwnerMemo := ui.NewMemo(func() activeOwnerIdentity {
		sig := activeSigMemo.Get()
		if ownerGen == 0 || sig != lastOwnerSig {
			lastOwnerSig = sig
			ownerGen++
		}
		return activeOwnerIdentity{sig: sig, gen: ownerGen}
	})
	ui.Watch(activeOwnerMemo.Get, func(_, _ activeOwnerIdentity) {})
	readActiveOwner := func() any { return ui.Untrack(activeOwnerMemo.Get) }

	resolvedIdxMemo := ui.NewMemo(func() int {
		return resolveSubNavIndex(activeSigMemo.Get().Get(), itemsMemo.Get())
	})
	resolvedIDMemo := ui.NewMemo(func() string {
		idx := resolvedIdxMemo.Get()
		its := itemsMemo.Get()
		if idx < 0 || idx >= len(its) {
			return ""
		}
		return its[idx].ID
	})
	resolvedLabelMemo := ui.NewMemo(func() string {
		idx := resolvedIdxMemo.Get()
		its := itemsMemo.Get()
		if idx < 0 || idx >= len(its) {
			return ""
		}
		return its[idx].Label
	})

	// Seed empty activeID signal with first enabled item without overwriting
	// an explicit missing/disabled caller ID (fallback display semantics).
	ui.Watch(func() [2]string {
		return [2]string{activeSigMemo.Get().Get(), resolvedIDMemo.Get()}
	}, func(cur, _ [2]string) {
		if cur[0] == "" && cur[1] != "" {
			activeSigMemo.Peek().Set(cur[1])
		}
	})

	boundedMemo := ui.NewMemo(func() bool {
		return readVH() > 0 || readFillH()
	})
	wrapPanelScrollMemo := ui.NewMemo(func() bool {
		return boundedMemo.Get() && !readPanelOwnsScroll()
	})

	panelScroll := o.Scroll
	if panelScroll == nil {
		panelScroll = ui.NewScrollState()
	}
	navScroll := ui.NewScrollState()

	root := ui.Column().DimDisabled(false).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(0))
	probe := attachHostProbe(root, ownDisabled.Get)
	tokens := probe.Tokens()
	dirMemo := probe.Direction()
	hostDisabled := ui.NewMemo(func() bool {
		return ownDisabled.Get() || probe.AncestorDisabled().Get()
	})
	root.AccessDisabled(hostDisabled)

	rootSize := root.Size()
	winSize := c.Size()
	effectiveWidthMemo := ui.NewMemo(func() float32 {
		if w := rootSize.Get().Width; w > 0 {
			return w
		}
		return winSize.Get().Width
	})

	verticalMemo := ui.NewMemo(func() bool {
		orient := readOrient()
		if orient == SubNavVertical {
			return true
		}
		if orient == SubNavAuto && readStyle() == SubNavStyleDefault {
			bp := readBreakpoint()
			if bp <= 0 {
				bp = 720
			}
			return effectiveWidthMemo.Get() >= bp
		}
		return false
	})

	cardStyleMemo := ui.NewMemo(func() bool {
		return !verticalMemo.Get() && readStyle() == SubNavStyleCard
	})

	root.Style(
		s.Dynamic(func() s.Attr {
			if cardStyleMemo.Get() {
				if readFillH() {
					return s.Of(s.Height(s.Auto), s.Shrink(1), s.MinHeight(0), s.MaxHeight(s.Percent(100)))
				}
				if vh := readVH(); vh > 0 {
					return s.Of(s.Height(s.Auto), s.Shrink(1), s.MinHeight(0), s.MaxHeight(vh))
				}
				return s.Of(s.Height(s.Auto), s.Shrink(0), s.MinHeight(s.Auto), s.MaxHeight(s.Auto))
			}
			if readFillH() {
				return s.Of(s.Height(s.Fill), s.MinHeight(0), s.MaxHeight(s.Auto))
			}
			if vh := readVH(); vh > 0 {
				return s.Of(s.Height(vh), s.MinHeight(0), s.MaxHeight(s.Auto))
			}
			return s.Of(s.Height(s.Auto), s.MinHeight(s.Auto), s.MaxHeight(s.Auto))
		}),
	)

	root.Children(func() {
		ui.DynamicOn(cardStyleMemo.Get, func(isCard bool) {
			if isCard {
				renderCardSubNav(
					c, probe, tokens, activeSigMemo, itemsMemo, resolvedIDMemo,
					o, readLabel, ownDisabled, hostDisabled, reduced,
					boundedMemo, wrapPanelScrollMemo, panelScroll, content,
				)
				return
			}
			renderDefaultSubNav(
				c, root, probe, tokens, dirMemo, activeSigMemo, readActiveOwner, itemsMemo, snapMemo,
				resolvedIDMemo, resolvedLabelMemo, o, readLabel, readRailW,
				effectiveWidthMemo, verticalMemo, ownDisabled, hostDisabled, reduced,
				boundedMemo, wrapPanelScrollMemo, panelScroll, navScroll, content,
			)
		})
	})

	return root
}

func renderDefaultSubNav(
	c *ui.Context,
	root ui.Element,
	probe *hostProbe,
	tokens ui.Reader[*theme.Tokens],
	dirMemo *ui.Memo[ui.Direction],
	activeSigMemo *ui.Memo[*ui.Signal[string]],
	readActiveOwner func() any,
	itemsMemo *ui.Memo[[]SubNavItem],
	snapMemo *ui.Memo[subNavItemSnap],
	resolvedIDMemo *ui.Memo[string],
	resolvedLabelMemo *ui.Memo[string],
	o SubNavOptions,
	readLabel func() string,
	readRailW func() float32,
	effectiveWidthMemo *ui.Memo[float32],
	verticalMemo *ui.Memo[bool],
	ownDisabled *ui.Memo[bool],
	hostDisabled *ui.Memo[bool],
	reduced *ui.Memo[bool],
	boundedMemo *ui.Memo[bool],
	wrapPanelScrollMemo *ui.Memo[bool],
	panelScroll *ui.ScrollState,
	navScroll *ui.ScrollState,
	content func(activeID string),
) {
	railMetricsMemo := ui.NewMemo(func() [2]float32 {
		rw, rg := subNavRailSize(readRailW(), effectiveWidthMemo.Get(), verticalMemo.Get())
		return [2]float32{rw, rg}
	})

	keysMemo := ui.NewMemoFunc(func() []string {
		return snapMemo.Get().keys
	}, slices.Equal)

	rootInView := root.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	tabEls := make(map[string]ui.Element)
	var listEl ui.Element
	var deckEl ui.Element
	var panelEl ui.Element
	var pillCanvas ui.Element

	// Pure-paint active pill state (Made == 0, Measured == 0 during spring glides).
	pillX := ui.NewAnimated(0, subNavPillSpring)
	pillY := ui.NewAnimated(0, subNavPillSpring)
	pillW := ui.NewAnimated(0, subNavPillSpring)
	pillH := ui.NewAnimated(0, subNavPillSpring)
	pillHasRect := false
	var pillLastTarget ui.Rect
	var pillLastDeckSize [2]float32
	pillPostPending := false
	pillAlive := true
	ui.OnCleanup(func() { pillAlive = false })

	var deckInView ui.Reader[bool]

	pillAnimating := func() bool {
		return !ui.Untrack(pillX.Settled) || !ui.Untrack(pillY.Settled) || !ui.Untrack(pillW.Settled) || !ui.Untrack(pillH.Settled)
	}

	snapPill := func(r ui.Rect) {
		pillX.Jump(r.X)
		pillX.Stop()
		pillY.Jump(r.Y)
		pillY.Stop()
		pillW.Jump(r.W)
		pillW.Stop()
		pillH.Jump(r.H)
		pillH.Stop()
		pillHasRect = true
		pillLastTarget = r
		if deckEl.Valid() {
			db := deckEl.LayoutBounds()
			pillLastDeckSize = [2]float32{db.W, db.H}
		}
		if pillCanvas.Valid() {
			pillCanvas.Repaint()
		}
	}

	clearPill := func() {
		pillHasRect = false
		pillLastTarget = ui.Rect{}
		pillX.Stop()
		pillY.Stop()
		pillW.Stop()
		pillH.Stop()
		if pillCanvas.Valid() {
			pillCanvas.Repaint()
		}
	}

	animatePill := func(r ui.Rect) {
		pillX.Animate(r.X, subNavPillSpring)
		pillY.Animate(r.Y, subNavPillSpring)
		pillW.Animate(r.W, subNavPillSpring)
		pillH.Animate(r.H, subNavPillSpring)
		pillHasRect = true
		pillLastTarget = r
		if deckEl.Valid() {
			db := deckEl.LayoutBounds()
			pillLastDeckSize = [2]float32{db.W, db.H}
		}
	}

	canAnimatePillNow := func() bool {
		if ownDisabled.Peek() || probe.SyncDisabled() || reduced.Peek() || winHidden.Peek() || !winActive.Peek() || !rootInView.Peek() {
			return false
		}
		if deckInView != nil && !deckInView.Peek() {
			return false
		}
		return true
	}

	retargetPill := func(animate bool) {
		id := resolvedIDMemo.Peek()
		if id == "" || !deckEl.Valid() {
			clearPill()
			return
		}
		tabEl, ok := tabEls[id]
		if !ok || !tabEl.Valid() {
			clearPill()
			return
		}
		target := subNavRelativeBounds(tabEl.LayoutBounds(), deckEl.LayoutBounds())
		if target.W <= 0 || target.H <= 0 {
			return
		}
		if animate && pillHasRect && canAnimatePillNow() {
			animatePill(target)
		} else {
			snapPill(target)
		}
	}

	selectByID := func(nextID string, moveFocus bool) {
		if nextID == "" || probe.SyncDisabled() || hostDisabled.Peek() {
			return
		}
		its := itemsMemo.Peek()
		found := false
		for _, it := range its {
			if it.ID == nextID && !it.Disabled {
				found = true
				break
			}
		}
		if !found {
			return
		}
		activeSig := ui.Untrack(activeSigMemo.Get)
		if activeSig.Peek() != nextID {
			activeSig.Set(nextID)
			if o.OnChange != nil {
				o.OnChange(nextID)
			}
		}
		// Resolve again in case OnChange disabled or reordered items synchronously.
		targetID := nextID
		if idx := resolveSubNavIndex(activeSig.Peek(), itemsMemo.Peek()); idx >= 0 {
			targetID = itemsMemo.Peek()[idx].ID
		}
		if tab, ok := tabEls[targetID]; ok && tab.Valid() {
			if moveFocus {
				tab.Focus()
			}
			if boundedMemo.Peek() {
				tab.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		}
	}

	layout := ui.Box().
		Disabled(ownDisabled).
		DimDisabled(false).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Dynamic(func() s.Attr {
				vert := verticalMemo.Get()
				bounded := boundedMemo.Get()
				var attrs []s.Attr
				if bounded {
					attrs = append(attrs, s.Grow(1), s.MinHeight(0))
				} else {
					attrs = append(attrs, s.Grow(0), s.MinHeight(s.Auto))
				}
				if vert {
					attrs = append(attrs,
						s.Direction(s.Horizontal),
						s.Gap(railMetricsMemo.Get()[1]),
						s.Align(s.Stretch),
					)
				} else {
					gap := float32(20)
					if bounded {
						gap = 12
					}
					attrs = append(attrs,
						s.Direction(s.Vertical),
						s.Gap(gap),
						s.Align(s.Stretch),
					)
				}
				return s.Of(attrs...)
			}),
		)

	renderNavContent := func() {
		// Single stable nav-tray + nav-deck across vertical/horizontal transitions
		// so crossing the SubNavAuto breakpoint preserves keyboard focus.
		tray := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				if verticalMemo.Get() {
					return s.Of(
						s.Padding(0),
						s.Radius(0),
						s.Background(s.Color{}),
						s.BorderWidth(0),
					)
				}
				tok := tokens.Get()
				outerR := theme.OuterRadius(tok.Radius.Control, 4)
				bg, edge := tok.Surface.Base, tok.Border.Subtle
				if tok.Traits.StrokeElevation {
					bg, edge = tok.Surface.Canvas, tok.Border.Control
				}
				return s.Of(
					s.Padding(4),
					s.Radius(outerR),
					s.Background(bg),
					s.BorderWidth(theme.BorderWidthBase),
					s.BorderColor(edge),
				)
			}),
		)

		tray.Children(func() {
			deck := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true))
			deckEl = deck
			deckInView = deck.InView(ui.InViewOptions{})

			deck.Children(func() {
				// Pure-paint active pill underlay canvas (ZIndex -1).
				pillCanvas = ui.Box().
					PassThrough(true).
					IgnoreInput(true).
					AccessHidden(true).
					DimDisabled(false).
					Style(
						s.Position(s.Absolute),
						s.Insets(0),
						s.ZIndex(-1),
					)

				ui.Watch(func() [4]float32 {
					return [4]float32{pillX.Get(), pillY.Get(), pillW.Get(), pillH.Get()}
				}, func(_, _ [4]float32) {
					if pillCanvas.Valid() {
						pillCanvas.Repaint()
					}
				})

				pillCanvas.Draw(func(p *ui.Painter, deckRect ui.Rect) {
					id := resolvedIDMemo.Peek()
					if id == "" {
						return
					}
					tabEl, ok := tabEls[id]
					if !ok || !tabEl.Valid() || !deckEl.Valid() {
						return
					}
					curDeck := deckEl.LayoutBounds()
					curTarget := subNavRelativeBounds(tabEl.LayoutBounds(), curDeck)
					if curTarget.W <= 0 || curTarget.H <= 0 {
						return
					}

					deckResized := math.Abs(float64(curDeck.W-pillLastDeckSize[0])) > 0.5 ||
						math.Abs(float64(curDeck.H-pillLastDeckSize[1])) > 0.5
					animating := pillAnimating()

					var drawRel ui.Rect
					switch {
					case !pillHasRect:
						// First paint: draw immediately at live rect and post one snap to seed springs.
						drawRel = curTarget
						if !pillPostPending && pillAlive {
							pillPostPending = true
							c.Post(func() {
								pillPostPending = false
								if pillAlive {
									retargetPill(false)
								}
							})
						}
					case animating && !deckResized:
						// Keep gliding smoothly even if bold font weight slightly shifted target width.
						drawRel = ui.Rect{
							X: pillX.Peek(),
							Y: pillY.Peek(),
							W: pillW.Peek(),
							H: pillH.Peek(),
						}
						if !rectNear(curTarget, pillLastTarget) && !pillPostPending && pillAlive {
							pillPostPending = true
							c.Post(func() {
								pillPostPending = false
								if pillAlive {
									retargetPill(true)
								}
							})
						}
					case !rectNear(curTarget, pillLastTarget) || deckResized:
						// Resting pill whose geometry shifted (resize, wrap, bold width, or reduced motion):
						// draw immediately at live layout rect; only post a snap when springs can later glide.
						drawRel = curTarget
						pillLastTarget = curTarget
						pillLastDeckSize = [2]float32{curDeck.W, curDeck.H}
						if canAnimatePillNow() && !pillPostPending && pillAlive {
							pillPostPending = true
							c.Post(func() {
								pillPostPending = false
								if pillAlive {
									retargetPill(false)
								}
							})
						}
					default:
						drawRel = ui.Rect{
							X: pillX.Peek(),
							Y: pillY.Peek(),
							W: pillW.Peek(),
							H: pillH.Peek(),
						}
					}
					if drawRel.W <= 0 || drawRel.H <= 0 {
						return
					}

					tok := paintTokens(p, tokens)
					vert := verticalMemo.Peek()
					rtl := dirMemo.Peek() == ui.RightToLeft
					dis := p.Disabled() || ownDisabled.Peek()

					pillRadius := tok.Radius.Card
					face, edge, mark := tok.Selection.Surface, tok.Selection.Border, tok.Selection.Mark
					if !vert {
						pillRadius = tok.Radius.Control
						if !tok.Traits.FlatRestingSurfaces {
							if tok.Mode == theme.AppearanceLight {
								face = tok.Surface.Raised
							} else {
								face = theme.Composite(tok.Selection.Surface, tok.Surface.Raised)
							}
						}
					}
					if dis {
						face, edge, mark = tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Icon
					}

					r := ui.Rect{
						X: deckRect.X + drawRel.X,
						Y: deckRect.Y + drawRel.Y,
						W: drawRel.W,
						H: drawRel.H,
					}
					if (!vert && !tok.Traits.SuppressShadows) || (vert && tok.Mode == theme.AppearanceLight) {
						tok.Shadow.Subtle.Paint(p, r, pillRadius)
					}
					p.Fill(r, resolveColor(p, face), pillRadius)
					if !tok.Traits.StrokeElevation || !vert {
						p.Border(r, resolveColor(p, edge), theme.BorderWidthBase, pillRadius)
					}

					if vert {
						pillInset := float32(3)
						if tok.Traits.StrokeElevation {
							pillInset = 2
						}
						barH := min(float32(16), max(float32(10), r.H-16))
						y := r.Y + (r.H-barH)/2
						x := r.X + pillInset
						if rtl {
							x = r.X + r.W - pillInset - 2.5
						}
						p.Fill(ui.Rect{X: x, Y: y, W: 2.5, H: barH}, resolveColor(p, mark), 1.25)
					} else {
						barW := min(float32(28), max(float32(14), r.W-20))
						if barW > 0 && r.H >= 10 {
							x := r.X + (r.W-barW)/2
							y := r.Y + r.H - 4.5
							p.Fill(ui.Rect{X: x, Y: y, W: barW, H: 2.5}, resolveColor(p, mark), 1.25)
						}
					}
				})

				list := ui.Box().
					Role(ui.RoleTabList).
					Style(
						s.MinWidth(0),
						s.Width(s.Fill),
						s.Dynamic(func() s.Attr {
							if verticalMemo.Get() {
								return s.Of(
									s.Direction(s.Vertical),
									s.Wrap(false),
									s.Gap(3),
									s.Align(s.Stretch),
								)
							}
							return s.Of(
								s.Direction(s.Horizontal),
								s.Wrap(true),
								s.Gap(4),
								s.Align(s.Stretch),
							)
						}),
					)
				if o.Label != "" || o.LabelFunc != nil {
					list.Label(readLabel)
				}
				listEl = list

				ui.Watch(verticalMemo.Get, func(vert, _ bool) {
					if !list.Valid() {
						return
					}
					if vert {
						list.Orientation(ui.Vertical)
					} else {
						list.Orientation(ui.Horizontal)
					}
				})

				// Keyboard navigation (roving single Tab stop; arrows/Home/End skip disabled items).
				list.OnKey(func(k ui.KeyEvent) bool {
					if k.Mods != 0 || probe.SyncDisabled() || hostDisabled.Peek() {
						return false
					}
					its := itemsMemo.Peek()
					if len(its) == 0 {
						return false
					}
					curIdx := -1
					for i, it := range its {
						if el, ok := tabEls[it.ID]; ok && el.Valid() && ui.Untrack(el.Focused) {
							curIdx = i
							break
						}
					}
					if curIdx < 0 {
						curIdx = resolveSubNavIndex(activeSigMemo.Peek().Peek(), its)
					}
					if curIdx < 0 {
						return false
					}

					vert := verticalMemo.Peek()
					rtl := dirMemo.Peek() == ui.RightToLeft
					targetIdx := -1
					switch k.Key {
					case ui.KeyHome:
						targetIdx = firstEnabledSubNav(its)
					case ui.KeyEnd:
						targetIdx = lastEnabledSubNav(its)
					case ui.KeyLeft:
						if !vert {
							delta := -1
							if rtl {
								delta = 1
							}
							targetIdx = stepEnabledSubNav(its, curIdx, delta)
						}
					case ui.KeyRight:
						if !vert {
							delta := 1
							if rtl {
								delta = -1
							}
							targetIdx = stepEnabledSubNav(its, curIdx, delta)
						}
					case ui.KeyUp:
						if vert {
							targetIdx = stepEnabledSubNav(its, curIdx, -1)
						}
					case ui.KeyDown:
						if vert {
							targetIdx = stepEnabledSubNav(its, curIdx, 1)
						}
					default:
						return false
					}
					if targetIdx < 0 || targetIdx >= len(its) {
						return false
					}
					selectByID(its[targetIdx].ID, true)
					return true
				})

				list.Children(func() {
					ui.For(keysMemo, func(id string) string { return id }, func(itemID string) {
						renderSubNavTab(
							probe, tokens, dirMemo, snapMemo, resolvedIDMemo,
							verticalMemo, ownDisabled, hostDisabled, readActiveOwner, itemID,
							tabEls, func() { selectByID(itemID, true) },
						)
					})
				})
			})
		})
	}

	layout.Children(func() {
		ui.DynamicOn(boundedMemo.Get, func(bounded bool) {
			var navFrame ui.Element
			if bounded {
				navFrame = ui.ScrollView().TrackScroll(navScroll)
			} else {
				navFrame = ui.Column()
			}
			navFrame.Style(
				s.MinWidth(0),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					vert := verticalMemo.Get()
					rtl := dirMemo.Get() == ui.RightToLeft
					if vert {
						rw := railMetricsMemo.Get()[0]
						attrs := []s.Attr{
							s.Width(rw),
							s.Padding(0),
							s.PaddingEnd(min(float32(16), rw/4)),
							s.BorderColor(tok.Border.Hairline),
							s.MaxHeight(s.Auto),
						}
						if bounded {
							attrs = append(attrs, s.Height(s.Fill), s.MinHeight(0))
						} else {
							attrs = append(attrs, s.Height(s.Auto), s.MinHeight(s.Auto))
						}
						if rtl {
							attrs = append(attrs, s.BorderWidth(0, 0, 0, 1))
						} else {
							attrs = append(attrs, s.BorderWidth(0, 1, 0, 0))
						}
						return s.Of(attrs...)
					}
					attrs := []s.Attr{
						s.Width(s.Fill),
						s.Height(s.Auto),
						s.MinHeight(s.Auto),
						s.Padding(0, 0, 4, 0),
						s.BorderWidth(0),
					}
					if bounded {
						// Long wrapped tab lists scroll within their half of a short window.
						attrs = append(attrs, s.MaxHeight(s.Percent(50)))
					} else {
						attrs = append(attrs, s.MaxHeight(s.Auto))
					}
					return s.Of(attrs...)
				}),
			)
			navFrame.Children(renderNavContent)
		})

		// Panel mounts per active ID so inactive tabs automatically drop dead
		// ARIA Controls links, while resizing across SubNavAuto keeps the panel alive.
		panelKeyMemo := ui.NewMemo(func() panelMountKey {
			return panelMountKey{
				id:         resolvedIDMemo.Get(),
				bounded:    boundedMemo.Get(),
				wrapScroll: wrapPanelScrollMemo.Get(),
			}
		})

		ui.DynamicOn(panelKeyMemo.Get, func(pk panelMountKey) {
			var panel ui.Element
			if pk.wrapScroll {
				sc := ui.ScrollView().
					Role(ui.RoleRegion).
					TrackScroll(panelScroll).
					Style(
						s.MinWidth(0),
						s.Grow(1),
						s.MinHeight(0),
						s.Gap(22),
						s.Dynamic(func() s.Attr {
							if verticalMemo.Get() {
								return s.Of(s.Height(s.Fill), s.Width(s.Auto), s.Padding(0, 2, 16, 2))
							}
							return s.Of(s.Width(s.Fill), s.Height(s.Auto), s.Padding(4, 2, 16, 2))
						}),
					)
				showFadeMemo := ui.NewMemo(func() bool { return panelScroll.Y() > 2 })
				ui.Watch(showFadeMemo.Get, func(_, _ bool) {
					if sc.Valid() {
						sc.Repaint()
					}
				})
				sc.DrawOver(func(pt *ui.Painter, r ui.Rect) {
					if !showFadeMemo.Peek() {
						return
					}
					fadeH := min(float32(18), r.H*0.24)
					if fadeH > 0 && r.W > 0 {
						fadeBg := resolveColor(pt, paintTokens(pt, tokens).Surface.Canvas)
						pt.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: fadeH}, ui.LinearGradient{
							From:  fadeBg,
							To:    paintutil.TransparentOf(fadeBg),
							Angle: 180,
							Start: 0.18,
						}, 0)
					}
				})
				panel = sc
			} else if pk.bounded {
				panel = ui.Column().
					Role(ui.RoleRegion).
					Style(
						s.MinWidth(0),
						s.Grow(1),
						s.MinHeight(0),
						s.Gap(22),
						s.Dynamic(func() s.Attr {
							if verticalMemo.Get() {
								return s.Of(s.Height(s.Fill), s.Width(s.Auto))
							}
							return s.Of(s.Width(s.Fill), s.Height(s.Auto))
						}),
					)
			} else {
				panel = ui.Column().
					Role(ui.RoleRegion).
					Style(
						s.MinWidth(0),
						s.Gap(22),
						s.Dynamic(func() s.Attr {
							if verticalMemo.Get() {
								return s.Of(s.Grow(1), s.Width(s.Auto))
							}
							return s.Of(s.Grow(0), s.Width(s.Fill))
						}),
					)
			}

			panel.Label(resolvedLabelMemo)
			panelEl = panel
			if pk.id != "" {
				if tab, ok := tabEls[pk.id]; ok && tab.Valid() {
					tab.Controls(panel)
				}
			}
			panel.Children(func() {
				if content != nil && pk.id != "" {
					content(pk.id)
				}
			})
		})
	})

	// Track whether the tablist lost focus within the current flush because the
	// focused tab was disabled or removed, without stealing focus from external controls.
	justLostListFocus := false
	ui.Watch(func() bool {
		if !listEl.Valid() {
			return false
		}
		return listEl.FocusWithin()
	}, func(in, prev bool) {
		if prev && !in {
			justLostListFocus = true
			c.Post(func() { justLostListFocus = false })
		} else if in {
			justLostListFocus = false
		}
	})

	// Selection changes: scroll active tab into view, preserve list focus on
	// disable/removal, reset unmanaged panel scroll, link ARIA Controls, animate pill.
	lastTabID := ui.Untrack(resolvedIDMemo.Get)
	selInit := false
	ui.Watch(resolvedIDMemo.Get, func(nextID, _ string) {
		if !selInit {
			selInit = true
			if nextID != "" {
				if tab, ok := tabEls[nextID]; ok && tab.Valid() && panelEl.Valid() {
					tab.Controls(panelEl)
				}
			}
			return
		}
		hadFocus := (listEl.Valid() && ui.Untrack(listEl.FocusWithin)) || justLostListFocus
		if nextID != "" && lastTabID != "" && lastTabID != nextID && o.Scroll == nil {
			panelScroll.ScrollTo(0, 0)
		}
		if nextID != "" {
			lastTabID = nextID
		}
		if nextID == "" {
			if hadFocus && listEl.Valid() {
				// Keep focus off disabled tabs and let Tab leave the empty group.
				listEl.TabStop(false).Focus()
			}
			clearPill()
			return
		}
		if tab, ok := tabEls[nextID]; ok && tab.Valid() {
			if panelEl.Valid() {
				tab.Controls(panelEl)
			}
			if hadFocus && !ui.Untrack(tab.Focused) {
				tab.Focus()
			}
			if boundedMemo.Peek() {
				tab.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		}
		retargetPill(true)
	})

	// Layout/order/resize changes (excluding pure selection changes): snap pill
	// and reveal active tab after the new layout settles.
	layoutInit := false
	ui.WatchFunc(func() layoutChangeKey {
		sz := root.Size().Get()
		return layoutChangeKey{
			vert: verticalMemo.Get(),
			dir:  dirMemo.Get(),
			keys: slices.Clone(snapMemo.Get().keys),
			w:    math.Round(float64(sz.Width)),
			h:    math.Round(float64(sz.Height)),
		}
	}, func(_, _ layoutChangeKey) {
		if !layoutInit {
			layoutInit = true
			return
		}
		if boundedMemo.Peek() {
			c.Post(func() {
				if !pillAlive {
					return
				}
				if id := resolvedIDMemo.Peek(); id != "" {
					if tab, ok := tabEls[id]; ok && tab.Valid() {
						tab.ScrollIntoView(ui.ScrollIntoViewOptions{})
					}
				}
			})
		}
		retargetPill(false)
	}, func(a, b layoutChangeKey) bool {
		return a.vert == b.vert && a.dir == b.dir && a.w == b.w && a.h == b.h && slices.Equal(a.keys, b.keys)
	})

	// Stop in-flight pill spring immediately when any guard engages.
	canAnimMemo := ui.NewMemo(func() bool {
		if hostDisabled.Get() || reduced.Get() || winHidden.Get() || !winActive.Get() || !rootInView.Get() {
			return false
		}
		if deckInView != nil && !deckInView.Get() {
			return false
		}
		return true
	})
	ui.Watch(canAnimMemo.Get, func(ok, _ bool) {
		if !ok && (!ui.Untrack(pillX.Settled) || !ui.Untrack(pillY.Settled) || !ui.Untrack(pillW.Settled) || !ui.Untrack(pillH.Settled)) {
			if pillHasRect {
				snapPill(pillLastTarget)
			} else {
				clearPill()
			}
		}
	})
}

type panelMountKey struct {
	id         string
	bounded    bool
	wrapScroll bool
}

type layoutChangeKey struct {
	vert bool
	dir  ui.Direction
	keys []string
	w    float64
	h    float64
}

func renderSubNavTab(
	probe *hostProbe,
	tokens ui.Reader[*theme.Tokens],
	dirMemo *ui.Memo[ui.Direction],
	snapMemo *ui.Memo[subNavItemSnap],
	resolvedIDMemo *ui.Memo[string],
	verticalMemo *ui.Memo[bool],
	ownDisabled *ui.Memo[bool],
	hostDisabled *ui.Memo[bool],
	readActiveOwner func() any,
	itemID string,
	tabEls map[string]ui.Element,
	onActivate func(),
) {
	itemMemo := ui.NewMemo(func() SubNavItem {
		return snapMemo.Get().byID[itemID]
	})
	itemDisabledMemo := ui.NewMemo(func() bool {
		return itemMemo.Get().Disabled
	})
	effItemDisabledMemo := ui.NewMemo(func() bool {
		return hostDisabled.Get() || itemDisabledMemo.Get()
	})
	activeMemo := ui.NewMemo(func() bool {
		return !itemDisabledMemo.Get() && resolvedIDMemo.Get() == itemID
	})
	tabStopMemo := ui.NewMemo(func() bool {
		return activeMemo.Get()
	})
	labelMemo := ui.NewMemo(func() string {
		return itemMemo.Get().Label
	})

	tab := ui.ButtonBase().
		Role(ui.RoleTab).
		Label(labelMemo).
		Checked(activeMemo).
		TabStop(ui.Untrack(tabStopMemo.Get)).
		Disabled(itemDisabledMemo).
		DimDisabled(false).
		Style(
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.MinWidth(0),
			s.MinHeight(34),
			s.Background(s.Transparent),
			s.Cursor(s.CursorPointer),
			s.Disabled(s.Cursor(s.CursorDefault)),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				vert := verticalMemo.Get()
				active := activeMemo.Get()
				rad := tok.Radius.Control
				if vert {
					rad = tok.Radius.Card
				}
				attrs := []s.Attr{s.Radius(rad)}
				if vert {
					attrs = append(attrs,
						s.Width(s.Fill),
						s.MaxWidth(s.Auto),
						s.Shrink(0),
						s.Padding(7, 10),
						s.PaddingStart(12),
						s.Gap(8),
						s.Justify(s.Start),
					)
				} else {
					attrs = append(attrs,
						s.Width(s.Auto),
						s.Shrink(1),
						s.MaxWidth(s.Percent(100)),
						s.Padding(6, 13),
						s.Gap(7),
						s.Justify(s.Center),
					)
				}
				if !tok.Traits.StrokeElevation && !active {
					if vert {
						attrs = append(attrs,
							s.Hover(s.Background(tok.Action.GhostHover)),
							s.Pressed(s.Background(tok.Action.GhostPressed)),
						)
					} else {
						attrs = append(attrs,
							s.Hover(s.Background(tok.Surface.Hover)),
							s.Pressed(s.Background(tok.Surface.Pressed)),
						)
					}
				}
				attrs = append(attrs, s.Disabled(s.Background(s.Transparent), s.Cursor(s.CursorDefault)))
				return s.Of(attrs...)
			}),
		)

	tabEls[itemID] = tab
	ui.OnCleanup(func() {
		if cur, ok := tabEls[itemID]; ok && cur == tab {
			delete(tabEls, itemID)
		}
	})

	ui.Watch(tabStopMemo.Get, func(on, _ bool) {
		if tab.Valid() {
			tab.TabStop(on)
		}
	})

	ui.Watch(tokens.Get, func(tok, _ *theme.Tokens) {
		if tab.Valid() && tok != nil {
			tok.ConfigureFocusRing(tab, false).FocusRingOffset(-2)
		}
	})

	guard := attachPressReleaseGuard(tab, probe, effItemDisabledMemo.Peek, readActiveOwner)
	tabHovered := ui.NewSignal(false)
	tab.OnHover(func(in bool) { tabHovered.Set(in) })

	// Repaint DrawOver when hover, press, modified, active, or direction changes.
	ui.Watch(func() tabOverlayKey {
		it := itemMemo.Get()
		return tabOverlayKey{
			hovered:  tabHovered.Get(),
			pressed:  guard.Pressed(),
			active:   activeMemo.Get(),
			modified: it.Modified,
			disabled: it.Disabled,
			vert:     verticalMemo.Get(),
			dir:      dirMemo.Get(),
		}
	}, func(_, _ tabOverlayKey) {
		if tab.Valid() {
			tab.Repaint()
		}
	})

	tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
		tok := paintTokens(p, tokens)
		it := itemMemo.Peek()
		vert := verticalMemo.Peek()
		rtl := dirMemo.Peek() == ui.RightToLeft
		active := activeMemo.Peek()
		dis := p.Disabled() || ownDisabled.Peek() || it.Disabled

		tabRadius := tok.Radius.Control
		if vert {
			tabRadius = tok.Radius.Card
		}

		var perimeter s.Color
		if !dis && tok.Traits.StrokeElevation && (vert || !active) {
			if ui.Untrack(guard.Pressed) {
				perimeter = tok.Action.GhostBorderPressed
			} else if tabHovered.Peek() {
				perimeter = tok.Action.GhostBorderHover
			}
		}
		if perimeter.A != 0 {
			p.Border(r, resolveColor(p, perimeter), theme.BorderWidthBase, tabRadius)
		}

		if it.Modified && !vert {
			dotInk := tok.Selection.Mark
			if dis {
				dotInk = tok.Disabled.Icon
			}
			x := r.X + r.W - 8
			if rtl {
				x = r.X + 3
			}
			p.Fill(ui.Rect{X: x, Y: r.Y + 5, W: 5, H: 5}, resolveColor(p, dotInk), 2.5)
		}
	})

	tab.OnClick(func() {
		if !guard.AllowClick() {
			return
		}
		onActivate()
	})

	hasIconMemo := ui.NewMemo(func() bool { return itemMemo.Get().Icon != nil })
	iconMemo := ui.NewMemo(func() *ui.SVG { return itemMemo.Get().Icon })
	showVertModMemo := ui.NewMemo(func() bool { return itemMemo.Get().Modified && verticalMemo.Get() })
	hasBadgeMemo := ui.NewMemo(func() bool { return itemMemo.Get().Badge != "" })
	flatRestingMemo := ui.NewMemo(func() bool { return tokens.Get().Traits.FlatRestingSurfaces })

	tab.Children(func() {
		ui.Show(hasIconMemo, func() {
			ui.Icon(iconMemo).AccessHidden(true).Style(
				s.Width(14),
				s.Height(14),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					vert := verticalMemo.Get()
					active := activeMemo.Get()
					iconInk := tok.Text.Tertiary
					if vert {
						iconInk = tok.Text.Muted
					}
					if active {
						if vert {
							iconInk = tok.Selection.Text
						} else if tok.Traits.FlatRestingSurfaces {
							iconInk = tok.Selection.Text
						} else {
							iconInk = tok.Selection.Mark
						}
					}
					return s.Of(
						s.TextColor(iconInk),
						s.Disabled(s.TextColor(tok.Disabled.Icon)),
					)
				}),
			)
		})

		ui.Text(labelMemo).Style(
			s.MinWidth(0),
			s.SingleLine(true),
			s.Ellipsis("…"),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				vert := verticalMemo.Get()
				active := activeMemo.Get()
				ink := tok.Text.Secondary
				if vert {
					ink = tok.Text.Tertiary
				}
				weight := 500
				if active {
					weight = 600
					if vert {
						ink = tok.Selection.Text
					} else {
						ink = tok.Text.Primary
					}
				}
				grow := float32(0)
				if vert {
					grow = 1
				}
				return s.Of(
					s.FontSize(tok.Typography.Label),
					s.FontWeight(weight),
					s.TextColor(ink),
					s.Grow(grow),
					s.Disabled(s.TextColor(tok.Disabled.Text)),
				)
			}),
		)

		ui.Show(showVertModMemo, func() {
			ui.Box().AccessHidden(true).Style(
				s.Width(5),
				s.Height(5),
				s.Radius(theme.RadiusPill),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.Background(tok.Selection.Mark),
						s.Disabled(s.Background(tok.Disabled.Icon)),
					)
				}),
			)
		})

		ui.Show(hasBadgeMemo, func() {
			ui.Show(flatRestingMemo, func() {
				// Keep OLED tab counts as unboxed tabular numerals.
				ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Padding(0, 2)).Children(func() {
					ui.Text(func() string { return itemMemo.Get().Badge }).Style(
						s.SingleLine(true),
						s.FontWeight(500),
						s.FontFeatures("tnum"),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							ink := tok.Text.Tertiary
							if activeMemo.Get() {
								ink = tok.Text.Secondary
							}
							return s.Of(
								s.FontSize(max(float32(10), tok.Typography.Micro-0.5)),
								s.TextColor(ink),
								s.Disabled(s.TextColor(tok.Disabled.Text)),
							)
						}),
					)
				})
			}, func() {
				badge.Badge(func() badge.Options {
					return badge.Options{
						Text:     itemMemo.Get().Badge,
						Subtle:   true,
						Tone:     badge.BadgeNeutral,
						Size:     badge.BadgeSmall,
						Disabled: effItemDisabledMemo.Get(),
					}
				})
			})
		})
	})
}

type tabOverlayKey struct {
	hovered  bool
	pressed  bool
	active   bool
	modified bool
	disabled bool
	vert     bool
	dir      ui.Direction
}

func subNavRelativeBounds(tab, deck ui.Rect) ui.Rect {
	return ui.Rect{X: tab.X - deck.X, Y: tab.Y - deck.Y, W: tab.W, H: tab.H}
}

func rectNear(a, b ui.Rect) bool {
	return math.Abs(float64(a.X-b.X)) <= 0.5 &&
		math.Abs(float64(a.Y-b.Y)) <= 0.5 &&
		math.Abs(float64(a.W-b.W)) <= 0.5 &&
		math.Abs(float64(a.H-b.H)) <= 0.5
}

func resolveSubNavIndex(activeID string, items []SubNavItem) int {
	for i, item := range items {
		if item.ID == activeID && !item.Disabled {
			return i
		}
	}
	for i, item := range items {
		if !item.Disabled {
			return i
		}
	}
	return -1
}

func firstEnabledSubNav(items []SubNavItem) int {
	for i, item := range items {
		if !item.Disabled {
			return i
		}
	}
	return -1
}

func lastEnabledSubNav(items []SubNavItem) int {
	for i := len(items) - 1; i >= 0; i-- {
		if !items[i].Disabled {
			return i
		}
	}
	return -1
}

func stepEnabledSubNav(items []SubNavItem, cur, delta int) int {
	n := len(items)
	if n == 0 {
		return -1
	}
	for step := 1; step <= n; step++ {
		idx := (cur + delta*step + n*step) % n
		if !items[idx].Disabled {
			return idx
		}
	}
	return -1
}

func subNavRailSize(configured, width float32, vertical bool) (float32, float32) {
	railWidth := configured
	if railWidth <= 0 {
		railWidth = 176
	}
	railGap := float32(24)
	if vertical && width > 0 {
		if width < railWidth+220 {
			railWidth = min(railWidth, max(float32(108), width*0.38), width/2)
		}
		railGap = min(railGap, width*0.15)
	}
	return railWidth, railGap
}
