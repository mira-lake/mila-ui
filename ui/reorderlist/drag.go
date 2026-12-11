package reorderlist

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/dragmotion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	autoScrollInitDT = 16 * time.Millisecond
	autoScrollMaxDT  = dragmotion.AutoScrollMaxDelta
	dropGlowHold     = dragmotion.DropGlowHold
)

var (
	neighborSpring   = dragmotion.NeighborSpring()
	settleSpring     = dragmotion.SettleSpring()
	declineSpring    = dragmotion.DeclineSpring()
	autoScrollConfig = reordercore.DefaultAutoScrollConfig(autoScrollInitDT, autoScrollMaxDT)
	ordinalSpring    = ui.Animation{
		Spring: ui.SpringOptions{Duration: 180 * time.Millisecond, Bounce: 0},
	}
)

func (cfg listConfig) gestureIDs(state *State) []string {
	if cfg.layout != nil {
		return cfg.layout.FullSnapshot
	}
	return state.identity.ItemIDs
}

func pollElementSource(el ui.Element, readClick bool) reordercore.SourceSample {
	if !el.Valid() {
		return reordercore.SourceSample{}
	}
	dx, dy, dragging := el.Dragged()
	_, endVelY, ended := el.DragEnded()
	pressed := el.Pressed()
	sysCanceled := el.PressCanceled()
	clicked := false
	if readClick {
		clicked = el.Clicked()
	}
	return reordercore.SourceSample{
		DX:          dx,
		DY:          dy,
		EndVelY:     endVelY,
		Dragging:    dragging,
		Pressed:     pressed,
		SysCanceled: sysCanceled,
		Ended:       ended,
		Clicked:     clicked,
	}
}

func detectHostPermutationFLIP(state *State, list ui.Element, rows []ui.Element, items []Item, idsValid, reduced bool, o Options, config listConfig) {
	topPad, gap := reordercore.SurfaceMetrics(surfaceKind(o.Surface))
	var isHeader func(int) bool
	if config.grouped {
		isHeader = config.layout.IsHeader
	}
	reordercore.DetectHostPermutationFLIP(
		&state.drag,
		&state.identity,
		itemSlice(items),
		uiRectToCore(list.Bounds()),
		func(i int) reordercore.Rect { return uiRectToCore(rows[i].Bounds()) },
		idsValid,
		reduced,
		list.IsDisabled(),
		topPad,
		gap,
		o.Compact,
		isHeader,
	)
}

func stepReorderDrag(
	c *ui.Context,
	state *State,
	root ui.Element,
	list ui.Element,
	rows []ui.Element,
	grips []ui.Element,
	surfaces []ui.Element,
	items []Item,
	canReorder bool,
	scrollTarget *ui.ScrollState,
	reduced bool,
	o Options,
	selection theme.SelectionTokens,
	config listConfig,
) {
	topPad, gap := reordercore.SurfaceMetrics(surfaceKind(o.Surface))
	scrollChanged := state.drag.PressID != "" && state.pressScroll != scrollTarget
	var onSelect func(string)
	if o.OnSelect != nil {
		onSelect = func(id string) {
			root.SetChanged().OnChange(func() {
				o.OnSelect(id)
			})
		}
	}
	res := reordercore.StepDrag(&state.drag, itemSlice(items), reordercore.DragEnv{
		CanReorder:    canReorder,
		RootDisabled:  root.IsDisabled(),
		Reduced:       reduced,
		AllowSurface:  o.DragHandle == HandleRow,
		ScrollChanged: scrollChanged,
		HasScroll:     scrollTarget != nil,
		TopPad:        topPad,
		Gap:           gap,
		ListBounds:    uiRectToCore(list.Bounds()),
		GestureIDs:    config.gestureIDs(state),
		MovableAt:     config.movableAt,
		PollRow: func(i int, readSurface, readSurfaceClick bool) reordercore.RowSample {
			rs := reordercore.RowSample{Grip: pollElementSource(grips[i], false)}
			if readSurface {
				rs.Surface = pollElementSource(surfaces[i], readSurfaceClick)
			}
			return rs
		},
		PollActiveOnly: func(i int, fromSurface bool) reordercore.SourceSample {
			source := grips[i]
			if fromSurface {
				source = surfaces[i]
			}
			return pollElementSource(source, false)
		},
		RowBounds: func(i int) reordercore.Rect { return uiRectToCore(rows[i].Bounds()) },
		EscapePressed: func() bool {
			return list.Shortcut(0, ui.KeyEscape) || c.Shortcut(0, ui.KeyEscape)
		},
		PointerY: func() float32 {
			_, ptrY, _ := list.PointerPosition()
			return ptrY
		},
		RootHasPointer: func() bool {
			_, _, ok := c.Root().PointerPosition()
			return ok
		},
		AutoScroll: func() {
			autoScrollViewportOnDrag(c, scrollTarget, list, &state.drag)
		},
		NormalizeTarget: config.normalizeTarget,
		AllowMove:       config.allowMove,
		OnSelect:        onSelect,
	})

	if res.PressStarted {
		state.pressScroll = scrollTarget
	} else if res.ClearTrackedScroll || state.drag.PressID == "" || state.drag.Canceled {
		state.pressScroll = nil
	}
	if res.NeedInvalidate {
		c.Invalidate()
	}
	if res.SkipRowPoses {
		return
	}

	applyRowPoses(c, state, list, rows, grips, surfaces, items, res.VisualActive, res.ActiveIdx, res.TargetIdx, res.ActiveSlots, gap, reduced, o, selection)
}

func autoScrollViewportOnDrag(c *ui.Context, scroll *ui.ScrollState, list ui.Element, d *reordercore.DragState) {
	ptrX, ptrY, _ := list.PointerPosition()
	res := reordercore.StepAutoScroll(&d.LastAutoScroll, reordercore.AutoScrollInput{
		Viewport:      uiRectToCore(scroll.Bounds(c)),
		ListBounds:    uiRectToCore(list.Bounds()),
		ScrollY:       scroll.Y,
		MaxScrollY:    scroll.MaxY,
		PointerLocalX: ptrX,
		PointerLocalY: ptrY,
		Now:           c.Now(),
	}, autoScrollConfig)
	if res.Scrolled {
		scroll.Y = res.NextScrollY
	}
	if res.Schedule {
		c.After(res.Wait)
	}
}
