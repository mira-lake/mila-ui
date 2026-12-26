package split

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
)

// SplitMode selects a local presentation without changing pane identity.
type SplitMode uint8

const (
	// Both shows two panes and a native draggable divider.
	Both SplitMode = iota
	// Main shows only the main pane.
	Main
	// Side shows only the side pane.
	Side
)

func toCoreSplitMode(m SplitMode) splitcore.SplitMode {
	switch m {
	case Both:
		return splitcore.SplitBoth
	case Main:
		return splitcore.SplitMain
	case Side:
		return splitcore.SplitSide
	default:
		return splitcore.SplitMode(m)
	}
}

// Options describes a local horizontal split in DIPs. Width is the optional
// available content width, excluding surrounding padding; leave non-positive
// to size from the container (falling back to the window width before first
// layout). SideWidth belongs to the caller and is shared by all content shown
// in the side pane. Reset is the caller's double-click default. Mode optionally
// selects a reactive single-pane or two-pane presentation (nil defaults to
// Both). OnWidthCommit fires once when the user finishes resizing the
// divider (pointer drag release after width changes, double-click reset, or
// keyboard step), never continuously during drag frames. Keep the available
// width at least 81 DIPs in Both mode; use explicit single-pane
// navigation when the container cannot usefully show both.
type Options struct {
	// Width sets the explicit content width in DIPs; non-positive fills the parent container automatically.
	Width float32
	// SideWidth binds the caller-owned side pane width in DIPs.
	SideWidth *ui.Signal[float32]
	// Reset sets the target side pane width in DIPs restored when the divider is double-clicked.
	Reset float32
	// Mode reactively selects Both (nil default), Main, or Side pane presentation.
	Mode func() SplitMode
	// OnWidthCommit runs once with the committed side width after pointer drag release, double-click reset, or keyboard step.
	OnWidthCommit func(width float32)
}

func splitDividerLabel(c *ui.Context) string {
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "splitDivider", nil)
}

func dividerMetrics(t *ui.Theme) (minPane, gutter, grip float32) {
	if t == nil {
		minPane, gutter = splitcore.DividerMetrics(40, 6, 2, 2)
		return minPane, gutter, 6
	}
	grip = t.Space(1.5)
	minPane, gutter = splitcore.DividerMetrics(t.Space(10), grip, t.FocusRingOffset, t.FocusRingWidth)
	return minPane, gutter, grip
}

// Layout retains both keyed pane subtrees, even in single-pane modes.
// Key before calling when reordering siblings. Give the returned container a
// bounded height (or Grow). Leave Options.Width zero to fill the parent
// container automatically, or pass an explicit content width in DIPs. The
// returned container is left-to-right; the controlled side pane sits on the
// right while each content pane stays left-to-right. Switching to one pane ends
// any in-progress divider drag.
func Layout(o Options, main, side func()) ui.Element {
	c := ui.Current()
	sizeReader := c.Size()

	readMode := func() SplitMode {
		if o.Mode != nil {
			return o.Mode()
		}
		return Both
	}

	root := ui.Box().Direction(ui.LeftToRight).Style(s.MinWidth(0))

	type splitMetricsPlan struct {
		plan     splitcore.SplitLayoutPlan
		geom     splitcore.DividerGeometry
		minPane  float32
		fillRoot bool
	}

	widthTrack := seamdivider.NewWidthTracker(c)
	widthTrack.Attach(root)
	var metrics splitMetricsPlan
	var revision uint64
	planVersion := ui.NewMemo(func() uint64 {
		viewportW := sizeReader.Get().Width
		minPane, gutter, grip := dividerMetrics(c.Theme())
		var sideSaved float32
		hasSide := o.SideWidth != nil
		if hasSide {
			sideSaved = o.SideWidth.Get()
		}
		width, fillRoot := widthTrack.Resolve(o.Width, root, viewportW)
		plan := splitcore.ComputeSplitLayout(splitcore.SplitInput{
			Width:         width,
			ViewportWidth: viewportW,
			MinPane:       minPane,
			Gutter:        gutter,
			Mode:          toCoreSplitMode(readMode()),
			SideWidth:     sideSaved,
			HasSideWidth:  hasSide,
		})
		geom := splitcore.ComputeDividerGeometry(sideSaved, hasSide, o.Reset, minPane, plan.Width, grip, true)
		next := splitMetricsPlan{
			plan:     plan,
			geom:     geom,
			minPane:  minPane,
			fillRoot: fillRoot,
		}
		if next != metrics {
			metrics = next
			revision++
		}
		return revision
	})
	readPlan := func() splitMetricsPlan {
		planVersion.Get()
		return metrics
	}

	root.Style(s.Dynamic(func() s.Attr {
		mp := readPlan()
		if mp.fillRoot {
			return s.Width(s.Fill)
		}
		return s.Width(mp.plan.Width)
	}))

	return root.Children(func() {
		seamdivider.Render(seamdivider.Options{
			Key: "split-rail",
			Read: func() seamdivider.Spec {
				mp := readPlan()
				return seamdivider.Spec{
					Label:     splitDividerLabel(c),
					Visible:   mp.plan.ShowRail,
					Physical:  true,
					SeamX:     mp.geom.LineX,
					Sign:      -1,
					Width:     o.SideWidth,
					Shown:     mp.geom.Shown,
					Reset:     o.Reset,
					DragMin:   mp.minPane,
					DragMax:   mp.geom.MaxShown,
					MinBound:  mp.minPane,
					StaticMax: 0,
					OnCommit:  o.OnWidthCommit,
				}
			},
		})

		ui.Row().
			Key("panes").
			Style(s.Width(s.Fill), s.Height(s.Fill), s.ZIndex(1), s.Align(s.Stretch)).
			PassThrough(true).
			Children(func() {
				m := ui.Column().
					Key("main").
					Style(
						s.MinWidth(0),
						s.Overflow(s.Clip),
						s.Dynamic(func() s.Attr {
							p := readPlan().plan
							if p.FixedPanes {
								return s.Of(s.Width(p.MainWidth), s.Shrink(0))
							}
							return s.Grow(1)
						}),
					).
					Hidden(func() bool {
						return readPlan().plan.HideMain
					})
				if main != nil {
					m.Children(main)
				}

				ui.Box().
					Key("gap").
					Style(
						s.Shrink(0),
						s.Dynamic(func() s.Attr {
							return s.Width(readPlan().plan.Gutter)
						}),
					).
					PassThrough(true).
					Hidden(func() bool {
						return !readPlan().plan.ShowRail
					})

				sp := ui.Column().
					Key("side").
					Style(
						s.MinWidth(0),
						s.Overflow(s.Clip),
						s.Dynamic(func() s.Attr {
							p := readPlan().plan
							if p.FixedPanes {
								return s.Of(s.Width(p.SideWidth), s.Shrink(0))
							}
							return s.Grow(1)
						}),
					).
					Hidden(func() bool {
						return readPlan().plan.HideSide
					})
				if side != nil {
					sp.Children(side)
				}
			})
	})
}
