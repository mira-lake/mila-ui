package shell

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Pane selects a single visible region on narrow containers without changing
// any pane's identity.
type Pane uint8

const (
	// PaneAll shows all open panes together.
	PaneAll Pane = iota
	// PaneNavigation shows only the navigation pane.
	PaneNavigation
	// PaneConversation shows only the conversation pane.
	PaneConversation
	// PaneTool shows only the tool pane.
	PaneTool
)

func toCorePane(p Pane) splitcore.WorkbenchPane {
	switch p {
	case PaneAll:
		return splitcore.WorkbenchAll
	case PaneNavigation:
		return splitcore.WorkbenchNavigation
	case PaneConversation:
		return splitcore.WorkbenchConversation
	case PaneTool:
		return splitcore.WorkbenchTool
	default:
		return splitcore.WorkbenchPane(p)
	}
}

func sameFloat32Bits(a, b float32) bool {
	return math.Float32bits(a) == math.Float32bits(b)
}

func minPaneWidth(t *ui.Theme) float32 {
	if t == nil {
		minPane, _ := splitcore.DividerMetrics(40, 6, 2, 2)
		return minPane
	}
	minPane, _ := splitcore.DividerMetrics(t.Space(10), t.Space(1.5), t.FocusRingOffset, t.FocusRingWidth)
	return minPane
}

func shellSeamColor(tok *theme.Tokens) s.Color {
	return seamdivider.SeamColor(*tok)
}

type workbenchRevealCoord struct {
	core     splitcore.RevealState
	hasStep  bool
	lastStep splitcore.RevealStep
}

type workbenchGapFrame struct {
	all     bool
	width   float32
	sliding bool
	frame   motion.PanelRevealFrame
}

func renderWorkbenchGap(
	key string,
	tokens ui.Reader[*theme.Tokens],
	readGap func() workbenchGapFrame,
) {
	var current workbenchGapFrame
	version := readers.VersionMemo(func() bool {
		next := readGap()
		changed := next != current
		current = next
		return changed
	})
	gap := ui.Box().
		Key(key).
		Style(
			s.Shrink(0),
			s.Dynamic(func() s.Attr {
				version.Get()
				return s.Width(current.width)
			}),
		).
		PassThrough(func() bool {
			version.Get()
			return !current.sliding
		}).
		Hidden(func() bool {
			version.Get()
			return !(current.all && current.width > 0)
		})

	gap.Draw(func(p *ui.Painter, r ui.Rect) {
		version.Peek()
		g := current
		if !g.sliding || !(g.all && g.width > 0) || r.W <= 0 || r.H <= 0 {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		col := paintutil.Color(p.Theme(), shellSeamColor(tok))
		if g.frame.Active && g.frame.Opacity < 1 {
			col = col.Alpha(g.frame.Opacity)
		}
		if col.A == 0 {
			return
		}
		p.Fill(ui.Rect{X: r.X + (r.W-1)/2, Y: r.Y, W: 1, H: r.H}, col, 0)
	})

	type gapPaintKey struct {
		sliding     bool
		opacityBits uint32
		tokenStamp  uint64
	}
	initDone := false
	var next, prev gapPaintKey
	readers.Watch(func() bool {
		version.Get()
		next = gapPaintKey{
			sliding:     current.sliding,
			opacityBits: math.Float32bits(current.frame.Opacity),
			tokenStamp:  paintutil.TokenStamp(tokens.Get()),
		}
		return next == prev
	}, func() {
		if initDone && (next.sliding || prev.sliding) && gap.Valid() {
			gap.Repaint()
		}
		prev = next
		initDone = true
	})
}

func watchPaneHideFocus(pane ui.Element, inactive func() bool, onFocusLost func()) {
	if onFocusLost == nil {
		return
	}
	var hadFocus bool
	readers.WatchBool(pane.FocusWithin, func(in, _ bool) {
		if in {
			hadFocus = true
			return
		}
		if !ui.Untrack(inactive) {
			hadFocus = false
		}
	})
	readers.WatchBool(inactive, func(off, wasOff bool) {
		if !off {
			hadFocus = ui.Untrack(pane.FocusWithin)
			return
		}
		if !wasOff && (hadFocus || ui.Untrack(pane.FocusWithin)) {
			hadFocus = false
			onFocusLost()
		}
	})
}

func focusVisibleShellPane(c *ui.Context, alive *bool, root ui.Element, candidates func() []ui.Element) {
	c.Post(func() {
		if !*alive || !root.Valid() || !c.WindowActive().Peek() || c.WindowHidden().Peek() || c.FocusInOverlay() || ui.Untrack(c.Root().FocusWithin) {
			return
		}
		for _, target := range candidates() {
			if !target.Valid() {
				continue
			}
			target.Focus(ui.FocusOptions{PreventScroll: true})
			if ui.Untrack(target.Focused) {
				return
			}
		}
	})
}

func renderWorkbenchSidePane(
	key string,
	tokens ui.Reader[*theme.Tokens],
	ctrl *motion.PanelRevealController,
	readPlan func() splitcore.SidePanePlan,
	contentFn func(),
	anchorRef *ui.Element,
	onFocusLost func(),
) {
	if tokens == nil {
		tokens = theme.TokensOf()
	}
	var plan splitcore.SidePanePlan
	version := readers.VersionMemo(func() bool {
		next := readPlan()
		changed := next != plan
		plan = next
		return changed
	})
	currentPlan := func() splitcore.SidePanePlan {
		version.Get()
		return plan
	}

	slot := ui.Box().
		Key(key).
		Style(
			s.MinWidth(0),
			s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				p := currentPlan()
				switch p.Mode {
				case splitcore.SidePaneSingle:
					return s.Grow(1)
				case splitcore.SidePaneRevealing, splitcore.SidePaneSettled:
					return s.Of(s.Width(p.SlotWidth), s.Shrink(0))
				default:
					return s.Of()
				}
			}),
		).
		Hidden(func() bool {
			return currentPlan().Mode == splitcore.SidePaneHidden
		})

	slot.Children(func() {
		layer := ui.Box().
			Key("layer").
			Style(
				s.MinWidth(0),
				s.MinHeight(0),
				s.Dynamic(func() s.Attr {
					p := currentPlan()
					if p.Mode == splitcore.SidePaneRevealing {
						anchor := s.InsetStart(0)
						if p.AnchorEnd {
							anchor = s.InsetEnd(0)
						}
						return s.Of(
							s.Position(s.Absolute),
							s.Top(0),
							s.Bottom(0),
							s.Width(p.BodyWidth),
							anchor,
						)
					}
					return s.Of(s.Width(s.Fill), s.Height(s.Fill))
				}),
			)
		ctrl.ApplyContent(layer)
		probe := paintutil.DisabledProbe(layer)
		readers.WatchBool(func() bool { return ctrl.Frame().Get().Open }, func(open, wasOpen bool) {
			if wasOpen && !open {
				mount.CancelPress(layer, probe)
			}
		})
		watchPaneHideFocus(slot, func() bool {
			p := currentPlan()
			return p.Mode == splitcore.SidePaneHidden || p.HideContent || !ctrl.Frame().Get().Open
		}, onFocusLost)

		layer.Children(func() {
			content := mount.FocusAnchor(ui.Column().
				Key("content").
				Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).
				Hidden(func() bool {
					return currentPlan().HideContent
				}))
			if anchorRef != nil {
				*anchorRef = content
			}
			if contentFn != nil {
				content.Children(contentFn)
			}

			ui.Box().
				Key("armed-tint").
				Style(
					s.Position(s.Absolute),
					s.Insets(0),
					s.ZIndex(2),
					s.Background(func() s.Color {
						return tokens.Get().Status.Warning.Surface
					}),
				).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				Hidden(func() bool {
					return !currentPlan().ShowArmedTint
				})
		})
	})
}

type shellCardsFrame struct {
	closed   bool
	maxWidth float32
	topInset float32
	bWidth   float32
}

func renderShellConversation(readCards func() shellCardsFrame, slots Slots, b1Ref *ui.Element, onCardsFocusLost func()) {
	ui.Box().
		Key("conversation-surface").
		Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip)).
		Children(func() {
			b1 := mount.FocusAnchor(ui.Column().
				Key("B1").
				Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)))
			if b1Ref != nil {
				*b1Ref = b1
			}
			if slots.Conversation != nil {
				b1.Children(slots.Conversation)
			}

			// The floating host caps the usable height after the inset.
			// Empty space around the cards still reaches B1.
			cardsLayer := ui.Box().
				Key("cards-layer").
				Style(
					s.Position(s.Absolute),
					s.Bottom(0),
					s.Left(0),
					s.Right(0),
					s.MaxHeight(s.Percent(80)),
					s.MinHeight(0),
					s.ZIndex(2),
					s.Dynamic(func() s.Attr {
						// Clip at the height cap, leaving room above the cards for shadows.
						inset := readCards().topInset
						return s.Of(s.Top(inset), s.ClipInset(s.Inset{Top: -inset}))
					}),
				).
				PassThrough(true).
				Hidden(func() bool {
					return readCards().closed
				})
			watchPaneHideFocus(cardsLayer, func() bool {
				return readCards().closed
			}, onCardsFocusLost)
			cardsLayer.Children(func() {
				b2 := ui.Column().
					Key("B2").Disabled(func() bool { return readCards().closed }).
					Style(
						s.Position(s.Absolute),
						s.InsetStart(0),
						s.InsetEnd(16),
						s.MarginStart(s.AutoMargin),
						s.MaxHeight(s.Percent(100)),
						s.MinWidth(0),
						s.MinHeight(0),
						s.Dynamic(func() s.Attr {
							cf := readCards()
							effMaxW := cf.maxWidth
							if pct := cf.bWidth * 0.9; pct >= 0 && pct < effMaxW {
								effMaxW = pct
							}
							return s.MaxWidth(effMaxW)
						}),
					)
				if slots.Cards != nil {
					b2.Children(slots.Cards)
				}
			})
		})
}
