package split

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// WorkbenchPane selects a single visible region on narrow containers without
// changing any pane's identity.
type WorkbenchPane uint8

const (
	// WorkbenchAll shows all open panes together.
	WorkbenchAll WorkbenchPane = iota
	// WorkbenchNavigation shows only the navigation pane.
	WorkbenchNavigation
	// WorkbenchConversation shows only the conversation pane.
	WorkbenchConversation
	// WorkbenchTool shows only the tool pane.
	WorkbenchTool
)

func toCoreWorkbenchPane(p WorkbenchPane) splitcore.WorkbenchPane {
	switch p {
	case WorkbenchAll:
		return splitcore.WorkbenchAll
	case WorkbenchNavigation:
		return splitcore.WorkbenchNavigation
	case WorkbenchConversation:
		return splitcore.WorkbenchConversation
	case WorkbenchTool:
		return splitcore.WorkbenchTool
	default:
		return splitcore.WorkbenchPane(p)
	}
}

func sameFloat32Bits(a, b float32) bool {
	return math.Float32bits(a) == math.Float32bits(b)
}

// splitWidthTracker resolves static Options.Width with a root.Size()/c.Size()
// fallback whenever explicit is finite and <= 0. Non-finite explicit widths
// (NaN, +/-Inf) pass through to splitcore so extreme-compression guards stay
// deterministic.
type splitWidthTracker struct {
	c             *ui.Context
	recheckSig    *ui.Signal[uint64]
	alive         bool
	lastViewportW float32
	lastRootW     float32
	assumedW      float32
	assumed       bool
	postPending   bool
}

func newSplitWidthTracker(c *ui.Context) *splitWidthTracker {
	t := &splitWidthTracker{
		c:          c,
		recheckSig: ui.NewSignal(uint64(0)).OwnedWrite(),
		alive:      true,
	}
	ui.OnCleanup(func() { t.alive = false })
	return t
}

func (t *splitWidthTracker) attach(root ui.Element) {
	if !root.Valid() {
		return
	}
	layer, ok := paintutil.PassiveCanvas(root, paintutil.ProbeStyle)
	if !ok {
		return
	}
	layer.Draw(func(*ui.Painter, ui.Rect) {
		t.calibrate(root)
	})
}

func (t *splitWidthTracker) calibrate(root ui.Element) {
	if !t.alive || !t.assumed || !root.Valid() {
		return
	}
	actualW := root.LayoutBounds().W
	if actualW <= 0 {
		return
	}
	t.assumed = false
	if math.Abs(float64(actualW-t.assumedW)) <= 1 {
		t.lastRootW = actualW
		return
	}
	t.lastRootW = actualW
	if t.postPending || t.c == nil {
		return
	}
	t.postPending = true
	t.c.Post(func() {
		t.postPending = false
		if t.alive {
			t.recheckSig.Set(t.recheckSig.Peek() + 1)
		}
	})
}

func (t *splitWidthTracker) resolve(explicit float32, root ui.Element, viewportW float32) (width float32, fillRoot bool) {
	if t.recheckSig != nil {
		_ = t.recheckSig.Get()
	}
	if math.IsNaN(float64(explicit)) || math.IsInf(float64(explicit), 0) {
		return explicit, false
	}
	if explicit > 0 {
		return explicit, false
	}
	if root.Valid() {
		sz := root.Size().Get()
		if sz.Width > 0 || sz.Height > 0 {
			if t.lastViewportW > 0 && viewportW > 0 && viewportW != t.lastViewportW &&
				sz.Width == t.lastRootW && math.Abs(float64(t.lastRootW-t.lastViewportW)) <= 1 {
				t.lastViewportW = viewportW
				t.assumedW = viewportW
				t.assumed = true
				return viewportW, true
			}
			t.assumed = false
			t.lastViewportW = viewportW
			t.lastRootW = sz.Width
			return sz.Width, true
		}
	}
	t.assumed = false
	t.lastViewportW = viewportW
	return viewportW, true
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
	gapMemo := ui.NewMemoFunc(func() *workbenchGapFrame {
		g := readGap()
		return &g
	}, func(a, b *workbenchGapFrame) bool { return *a == *b })
	gap := ui.Box().
		Key(key).
		Style(
			s.Shrink(0),
			s.Dynamic(func() s.Attr {
				return s.Width(gapMemo.Get().width)
			}),
		).
		PassThrough(func() bool {
			return !gapMemo.Get().sliding
		}).
		Hidden(func() bool {
			g := gapMemo.Get()
			return !(g.all && g.width > 0)
		})

	gap.Draw(func(p *ui.Painter, r ui.Rect) {
		g := gapMemo.Peek()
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
	readers.WatchAny(func() any {
		g := gapMemo.Get()
		return gapPaintKey{
			sliding:     g.sliding,
			opacityBits: math.Float32bits(g.frame.Opacity),
			tokenStamp:  paintutil.TokenStamp(tokens.Get()),
		}
	}, func(nextVal, prevVal any) {
		next, _ := nextVal.(gapPaintKey)
		prev, _ := prevVal.(gapPaintKey)
		if initDone && (next.sliding || prev.sliding) && gap.Valid() {
			gap.Repaint()
		}
		initDone = true
	})
}

func renderWorkbenchSidePane(
	key string,
	tokens ui.Reader[*theme.Tokens],
	ctrl *motion.PanelRevealController,
	readPlan func() splitcore.SidePanePlan,
	contentFn func(),
) {
	if tokens == nil {
		tokens = theme.TokensOf()
	}
	panePlanMemo := ui.NewMemoFunc(func() *splitcore.SidePanePlan {
		v := readPlan()
		return &v
	}, func(a, b *splitcore.SidePanePlan) bool { return *a == *b })

	slot := ui.Box().
		Key(key).
		Style(
			s.MinWidth(0),
			s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				p := panePlanMemo.Get()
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
			return panePlanMemo.Get().Mode == splitcore.SidePaneHidden
		})

	slot.Children(func() {
		layer := ui.Box().
			Key("layer").
			Style(
				s.MinWidth(0),
				s.MinHeight(0),
				s.Dynamic(func() s.Attr {
					p := panePlanMemo.Get()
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

		layer.Children(func() {
			content := ui.Column().
				Key("content").
				Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).
				Hidden(func() bool {
					return panePlanMemo.Get().HideContent
				})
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
					return !panePlanMemo.Get().ShowArmedTint
				})
		})
	})
}
