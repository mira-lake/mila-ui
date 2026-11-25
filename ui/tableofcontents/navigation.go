package tableofcontents

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// State retains directory focus, measured rows and a finite reading animation.
// Use one state per mounted navigation surface; do not copy it after first use.
type State struct {
	rows          map[string]*ui.Handle
	scroll        ui.ScrollState
	lastActive    activeRow
	value         float32
	stamp         time.Time
	manualUntil   time.Time
	origin        *ui.Handle
	geometry      map[string]ui.Rect
	lane          laneGeometry
	viewportSize  ui.Rect
	revealPending bool
}

type activeRow struct {
	handle      *ui.Handle
	index       int
	top, height float32
}

// Options configures navigation. OnNavigate receives a heading identity; the
// host performs the real scroll using the same Offset as Reading. ReduceMotion
// makes the reading marker immediate. Height bounds the directory independently.
type Options struct {
	Label        string
	Height       float32
	ReduceMotion bool
	OnNavigate   func(string)
}

// Navigation draws a compact directory whose labels and continuous lane share
// actual native row bounds. Items and reading must describe one document revision.
// Tab visits native buttons; arrows and Home/End move focus within this landmark.
func Navigation(c *ui.Context, s *State, items []Item, r Reading, o Options) ui.Element {
	if s.rows == nil {
		s.rows = make(map[string]*ui.Handle)
	}
	active, fraction := Progress(items, r)
	target := float32(active) + fraction
	if r.ActiveID != "" {
		for i, h := range items {
			if h.ID == r.ActiveID {
				active = i
				break
			}
		}
	}
	if active < 0 {
		target = -1
	}
	now := c.Now()
	if s.stamp.IsZero() || o.ReduceMotion || c.Preferences().ReduceMotion || c.Instant() || c.WindowHidden() {
		s.value = target
	} else {
		dt := now.Sub(s.stamp).Seconds()
		alpha := float32(1 - math.Exp(-22*dt))
		s.value += (target - s.value) * alpha
		if math.Abs(float64(target-s.value)) < .002 {
			s.value = target
		}
	}
	s.stamp = now
	if s.value != target && !c.WindowHidden() {
		c.AnimationFrame()
	}
	label := o.Label
	if label == "" {
		label = "Contents"
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Role(ui.RoleNavigation).Label(label)
	pool := handlepool.For(c)
	mount.Bind(c, root, "table-of-contents", s, func(s *State) {
		for _, handle := range s.rows {
			pool.Put(*handle)
		}
		pool.Put(s.scroll.Handle)
		*s = State{}
	})
	rtl := c.Direction() == ui.RightToLeft
	live := make(map[string]bool, len(items))
	for _, item := range items {
		live[item.ID] = true
	}
	for id, handle := range s.rows {
		if !live[id] {
			pool.Put(*handle)
			delete(s.rows, id)
		}
	}
	pool = handlepool.For(c)
	tok := theme.TokensFor(c.Theme())
	root.Children(func() {
		ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(600).TextColor(tok.Text.Muted).Margin(0, 0, 10)
		if s.scroll.Handle == (ui.Handle{}) {
			s.scroll.Handle = pool.Take()
		}
		viewport := ui.Scroll(c.Key("headings")).TrackScroll(&s.scroll).FillWidth().MinWidth(0)
		if o.Height > 0 {
			viewport.Height(o.Height)
		} else {
			viewport.MaxHeight(360)
		}
		services := c.Services()
		// The viewport's laid-out size is available at paint time on both SDKs.
		viewport.DrawOver(func(_ *ui.Painter, box ui.Rect) {
			if box.W != s.viewportSize.W || box.H != s.viewportSize.H {
				s.viewportSize = ui.Rect{W: box.W, H: box.H}
				s.revealPending = true
				services.Invalidate()
			}
		})
		viewport.HandleInput(func(ev ui.InputEvent) bool {
			if ev.Kind == ui.InputScroll {
				s.manualUntil = ev.Time.Add(2 * time.Second)
			}
			return false
		})
		viewport.Children(func() {
			column := ui.Column(c).FillWidth().MinWidth(0).Padding(6, 0)
			s.origin = handlepool.Local(c, column, "lane-origin")
			column.Bind(s.origin)
			origin := s.origin.Bounds(c)
			points := make([]ui.Rect, len(items))
			for i, h := range items {
				if handle := s.rows[h.ID]; handle != nil {
					points[i] = handle.Bounds(c)
					points[i].Y -= origin.Y
					if cached, ok := s.geometry[h.ID]; ok && points[i].H > 0 {
						points[i] = cached
					}
				}
			}
			needsLayout := len(items) > 0 && origin.H == 0
			if active < 0 || origin.H <= 0 {
				s.lastActive = activeRow{}
			} else if row := points[active]; row.H > 0 {
				current := activeRow{s.rows[items[active].ID], active, row.Y, row.H}
				previous := s.lastActive
				// A retained handle still reports its old box during a reorder.
				// Sample again after the new order has been committed.
				needsLayout = current.handle == previous.handle && current.index != previous.index
				// Ignore subpixel drift from subtracting scrolled window coordinates.
				moved := math.Abs(float64(current.top-previous.top)) > .25 || math.Abs(float64(current.height-previous.height)) > .25
				if current.handle != previous.handle || moved || s.revealPending {
					if now.Before(s.manualUntil) {
						s.lastActive = current
					} else if s.revealRow(c, current.handle) {
						s.lastActive = current
						s.revealPending = false
					}
				}
				s.lastActive.index = active
			}
			base, accent := tok.Border.Hairline, tok.Selection.Mark
			s.lane.prepare(items, points)
			lane := &s.lane
			column.DrawOver(func(p *ui.Painter, box ui.Rect) {
				// Row bounds read during construction describe the previous
				// layout. Sample them again once this projection is painted.
				if needsLayout {
					services.Invalidate()
				}
				transform := ui.Translation(box.X, box.Y)
				if rtl {
					transform = ui.Scaling(-1, 1).Then(ui.Translation(box.X+box.W, box.Y))
				}
				p.Transform(transform, 0, 0, func() { drawLane(p, lane, s.value, base, accent) })
			})
			column.Children(func() {
				for i, item := range items {
					handle := s.rows[item.ID]
					if handle == nil {
						next := pool.Take()
						handle = &next
						s.rows[item.ID] = handle
						needsLayout = true
					}
					index := i
					h := item
					color := tok.Text.Muted
					if i < active {
						color = tok.Text.Secondary
					}
					if i == active {
						color = tok.Text.Primary
					}
					b := ui.ButtonBase(c.Key(h.ID)).Bind(handle).FillWidth().MinWidth(0).MinHeight(28).Padding(5, 0).PaddingEnd(8).PaddingStart(24 + float32(min(2, max(0, h.Level-1)))*12).TextColor(color).Label(h.Label)
					tok.ApplyInteractive(b, false, b.Hovered(), b.Pressed()).Border(0, ui.Transparent)
					tok.ConfigureFocusRing(b, false)
					if i == active {
						b.Current(ui.CurrentLocation)
					}
					b.Children(func() {
						t := ui.Text(c, h.Label).FontSize(theme.FontCaption).FillWidth().MinWidth(0)
						if index == active {
							t.FontWeight(600)
						}
					})
					b.OnClick(func() {
						if o.OnNavigate != nil {
							o.OnNavigate(h.ID)
						}
					})
					move := func(n int) {
						if n >= 0 && n < len(items) {
							handle := s.rows[items[n].ID]
							handle.Focus(c)
							s.revealRow(c, handle)
						}
					}
					handle.OnShortcut(c, 0, ui.KeyDown, func() { move(index + 1) })
					handle.OnShortcut(c, 0, ui.KeyUp, func() { move(index - 1) })
					handle.OnShortcut(c, 0, ui.KeyHome, func() { move(0) })
					handle.OnShortcut(c, 0, ui.KeyEnd, func() { move(len(items) - 1) })
				}
			})
		})
	})
	observeRows(c, s, items)
	return root
}

type lanePoint struct{ x, y float32 }

type laneGeometry struct {
	rows   []ui.Rect
	levels []int
	points []lanePoint
	path   ui.Path
}

func (g *laneGeometry) prepare(items []Item, rows []ui.Rect) {
	levels := make([]int, len(items))
	for i, h := range items {
		levels[i] = h.Level
	}
	if slices.Equal(g.rows, rows) && slices.Equal(g.levels, levels) {
		return
	}
	g.rows = append(g.rows[:0], rows...)
	g.levels = levels
	g.points = nil
	g.path.Reset()
	points := make([]lanePoint, 0, len(rows)*8)
	// Sample a smooth lane around each measured boundary. This same sampled path
	// drives the unfilled stroke, read stroke and marker, including every bend.
	for i, row := range rows {
		x := 4 + float32(min(2, max(0, items[i].Level-1)))*12
		top := row.Y
		bottom := top + row.H
		if row.H <= 0 {
			return
		}
		if i == 0 {
			points = append(points, lanePoint{x, top + 4})
		} else {
			prev := points[len(points)-1]
			middle := top
			for j := 1; j <= 8; j++ {
				t := float32(j) / 8
				smooth := t * t * (3 - 2*t)
				points = append(points, lanePoint{prev.x + (x-prev.x)*smooth, prev.y + (middle+5-prev.y)*t})
			}
		}
		points = append(points, lanePoint{x, bottom - 5})
	}
	g.points = points
	if len(points) > 0 {
		g.path.MoveTo(points[0].x, points[0].y)
		for _, pt := range points[1:] {
			g.path.LineTo(pt.x, pt.y)
		}
	}
}
func drawLane(p *ui.Painter, g *laneGeometry, value float32, base, accent ui.Color) {
	points := g.points
	rows := g.rows
	if len(points) == 0 {
		return
	}

	var read ui.Path
	endY := points[0].y
	if value >= 0 {
		index := min(len(rows)-1, int(value))
		fraction := value - float32(index)
		start := rows[index].Y
		end := start + rows[index].H
		if index+1 < len(rows) {
			end = rows[index+1].Y
		}
		endY = start + (end-start)*fraction
	}
	read.MoveTo(points[0].x, points[0].y)
	tip := points[0]
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		if b.y <= endY {
			read.LineTo(b.x, b.y)
			tip = b
		} else if a.y < endY {
			t := (endY - a.y) / (b.y - a.y)
			tip = lanePoint{a.x + (b.x-a.x)*t, endY}
			read.LineTo(tip.x, tip.y)
		}
	}
	p.StrokePath(&g.path, 1, base)
	if value >= 0 {
		p.StrokePath(&read, 1.5, accent)
		var dot ui.Path
		dot.Circle(tip.x, tip.y, 2.5)
		p.FillPath(&dot, accent)
	}
}

// revealRow reports whether committed directory geometry is available.
func (s *State) revealRow(c *ui.Context, handle *ui.Handle) bool {
	row, viewport := handle.Bounds(c), s.scroll.Bounds(c)
	const inset = float32(6)
	if row.H <= 0 || viewport.H <= 0 {
		return false
	}
	if row.Y < viewport.Y+inset || row.H > viewport.H-2*inset {
		s.scroll.ScrollTo(0, s.scroll.Y+row.Y-viewport.Y-inset, ui.Smooth)
	} else if row.Y+row.H > viewport.Y+viewport.H-inset {
		s.scroll.ScrollTo(0, s.scroll.Y+row.Y+row.H-viewport.Y-viewport.H+inset, ui.Smooth)
	}
	return true
}
