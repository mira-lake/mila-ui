package tableofcontents

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// State retains directory focus, scrolling and a finite reading animation.
// Use one state per mounted navigation surface; do not copy it after first use.
type State struct {
	rows          map[string]*ui.Handle
	scroll        ui.ScrollState
	lastActive    activeRow
	value         float32
	stamp         time.Time
	manualUntil   time.Time
	viewportSize  ui.Rect
	revealPending bool
}

type activeRow struct {
	handle      *ui.Handle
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
		viewport.HandleInput(func(ev ui.InputEvent) bool {
			if ev.Kind == ui.InputScroll {
				s.manualUntil = ev.Time.Add(2 * time.Second)
			}
			return false
		})
		viewport.Children(func() {
			column := ui.Column(c).FillWidth().MinWidth(0).Padding(6, 0)
			origin := handlepool.Local(c, column, "lane-origin")
			column.Bind(origin)
			lane := ui.Local(column, "reading-lane", func() laneGeometry { return laneGeometry{} })
			lane.resize(len(items))
			var handle *ui.Handle
			if active >= 0 {
				handle = s.rows[items[active].ID]
			}
			current := s.revealActive(c, handle, origin.Bounds(c))
			value := s.value
			base, accent := tok.Border.Hairline, tok.Selection.Mark
			measuredLane(c, column, func() {
				lane.measure(c, origin.Bounds(c).Y)
				box := s.scroll.Bounds(c)
				size := ui.Rect{W: box.W, H: box.H}
				if s.viewportSize != size {
					s.viewportSize = size
					s.revealPending = true
					services.Invalidate()
				}
				// Reveal runs during construction, using the preceding commit.
				// Revisit it if this layout placed the active row elsewhere.
				if active >= 0 {
					row := lane.rows[active].activeRow
					if row.height > 0 && row.moved(current) {
						services.Invalidate()
					}
				}
			}, func(p *ui.Painter, box ui.Rect) {
				transform := ui.Translation(box.X, box.Y)
				if rtl {
					transform = ui.Scaling(-1, 1).Then(ui.Translation(box.X+box.W, box.Y))
				}
				p.Transform(transform, 0, 0, func() { lane.draw(p, value, base, accent) })
			})
			column.Children(func() {
				move := func(n int) {
					if n >= 0 && n < len(items) {
						handle := s.rows[items[n].ID]
						handle.Focus(c)
						s.revealRow(c, handle.Bounds(c), origin.Bounds(c))
					}
				}
				for i, item := range items {
					handle := s.rows[item.ID]
					if handle == nil {
						next := pool.Take()
						handle = &next
						s.rows[item.ID] = handle
					}
					indent := float32(min(2, max(0, item.Level-1))) * 12
					lane.bind(i, handle, 4+indent)
					index := i
					h := item
					color := tok.Text.Muted
					if i < active {
						color = tok.Text.Secondary
					}
					if i == active {
						color = tok.Text.Primary
					}
					b := ui.ButtonBase(c.Key(h.ID)).Bind(handle).FillWidth().MinWidth(0).MinHeight(28).Padding(5, 0).PaddingEnd(8).PaddingStart(24 + indent).TextColor(color).Label(h.Label)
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
					handle.OnShortcut(c, 0, ui.KeyDown, func() { move(index + 1) })
					handle.OnShortcut(c, 0, ui.KeyUp, func() { move(index - 1) })
					handle.OnShortcut(c, 0, ui.KeyHome, func() { move(0) })
					handle.OnShortcut(c, 0, ui.KeyEnd, func() { move(len(items) - 1) })
				}
			})
		})
	})
	return root
}

func (r activeRow) moved(previous activeRow) bool {
	// Subtracting scrolled window coordinates may introduce subpixel drift.
	return r.handle != previous.handle || math.Abs(float64(r.top-previous.top)) > .25 || math.Abs(float64(r.height-previous.height)) > .25
}

func (s *State) revealActive(c *ui.Context, handle *ui.Handle, origin ui.Rect) activeRow {
	if handle == nil || origin.H <= 0 {
		s.lastActive = activeRow{}
		return activeRow{}
	}
	row := handle.Bounds(c)
	if row.H <= 0 {
		return activeRow{}
	}
	current := activeRow{handle: handle, top: row.Y - origin.Y, height: row.H}
	if current.moved(s.lastActive) || s.revealPending {
		if c.Now().Before(s.manualUntil) {
			s.lastActive = current
		} else if s.revealRow(c, row, origin) {
			s.lastActive = current
			s.revealPending = false
		}
	}
	return current
}

// revealRow reports whether committed directory geometry is available.
func (s *State) revealRow(c *ui.Context, row, origin ui.Rect) bool {
	viewport := s.scroll.Bounds(c)
	const inset = float32(6)
	if row.H <= 0 || origin.H <= 0 || viewport.H <= 0 {
		return false
	}
	// TrackScroll can already be advancing the next frame's offset.
	// Derive the target entirely from one committed layout.
	y := viewport.Y - origin.Y
	if row.Y < viewport.Y+inset || row.H > viewport.H-2*inset {
		y = row.Y - origin.Y - inset
	} else if row.Y+row.H > viewport.Y+viewport.H-inset {
		y = row.Y - origin.Y + row.H - viewport.H + inset
	} else if !s.scroll.Scrolling() {
		return true
	}
	// If the row is visible during an older glide, keep it visible as that glide ends.
	s.scroll.ScrollTo(0, y, ui.Smooth)
	return true
}
