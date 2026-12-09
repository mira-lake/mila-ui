package tableofcontents

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// State retains directory focus, scrolling and a finite reading animation.
// Use one state per mounted navigation surface; do not copy it after first use.
type State struct {
	rows          directoryRows
	scroll        ui.ScrollState
	lastActive    activeRow
	value         float64
	stamp         time.Time
	manualUntil   time.Time
	viewportSize  ui.Rect
	revealPending bool
	scrollingTo   *ui.Handle
}

// Options configures navigation. OnNavigate receives a heading identity; the
// host performs the real scroll using the same Offset as Reading. ReduceMotion
// makes the reading marker and directory scroll immediate. Height bounds the
// directory independently.
type Options struct {
	Label        string
	Height       float32
	ReduceMotion bool
	OnNavigate   func(string)
}

// Navigation draws a compact directory whose labels and continuous lane share
// actual native row bounds. Items and reading must describe one document revision.
// Tab visits native buttons; arrows and Home/End move focus within this landmark.
// A nil state uses element-local fallback state scoped to the mounted navigation.
func Navigation(c *ui.Context, s *State, items []Item, r Reading, o Options) ui.Element {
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
	label := o.Label
	if label == "" {
		label = i18n.Text(c, "contentsTitle", nil)
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Role(ui.RoleNavigation).Label(label)
	if s == nil {
		s = ui.Local(root, "navigation-state", func() State { return State{} })
	}
	reduced := motion.Reduced(c, o.ReduceMotion) || c.Instant() || root.IsDisabled() ||
		c.WindowHidden() || !c.WindowActive() || !root.InView()
	s.advanceMarker(c, target, reduced)
	pool := handlepool.For(c)
	mount.Bind(c, root, "table-of-contents", s, func(s *State) {
		for _, row := range s.rows.order {
			pool.Put(row.handle)
		}
		pool.Put(s.scroll.Handle)
		*s = State{}
	})
	rtl := c.Direction() == ui.RightToLeft
	s.rows.sync(items, pool)
	tok := theme.TokensOf(c)
	root.Children(func() {
		ui.Text(c, label).FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Muted).Margin(0, 0, 10)
		if s.scroll.Handle == (ui.Handle{}) {
			s.scroll.Handle = pool.Take()
		}
		viewport := ui.Scroll(c.Key("headings")).FillWidth().MinWidth(0)
		if o.Height > 0 && o.Height <= math.MaxFloat32 {
			viewport.Height(o.Height)
		} else {
			viewport.MaxHeight(360)
		}
		services := c.Services()
		viewport.HandleInput(func(ev ui.InputEvent) bool {
			if ev.Kind == ui.InputScroll {
				if s.scroll.Scrolling() {
					s.jumpTo(s.scroll.Y)
				}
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
				handle = &s.rows.order[active].handle
			}
			originBox := origin.Bounds(c)
			current := s.revealActive(c, handle, originBox, reduced)
			s.settleReveal(c, originBox, reduced)
			value := float32(s.value)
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
				lane.paint(p, box, rtl, value, base, accent)
			})
			column.Children(func() {
				pool := handlepool.For(c)
				move := func(n int) {
					if n >= 0 && n < len(lane.rows) {
						handle := lane.rows[n].handle
						handle.Focus(c)
						s.revealRow(c, handle, origin.Bounds(c), reduced)
					}
				}
				for i, item := range items {
					row := s.rows.order[i]
					handle := &row.handle
					if *handle == (ui.Handle{}) {
						*handle = pool.Take()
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
					b := ui.ButtonBase(c.Key(row.key)).Bind(handle).FillWidth().MinWidth(0).MinHeight(28).Padding(5, 0).PaddingEnd(8).PaddingStart(24 + indent).TextColor(color).Label(h.Label)
					tok.ApplyInteractive(b, false, b.Hovered(), b.Pressed()).Border(0, ui.Transparent)
					tok.ConfigureFocusRing(b, false)
					if i == active {
						b.Current(ui.CurrentLocation)
					}
					b.Children(func() {
						t := ui.Text(c, h.Label).FontSize(tok.Typography.Caption).FillWidth().MinWidth(0)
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
		// Resolve the reveal against committed bounds before adopting a glide.
		viewport.TrackScroll(&s.scroll)
	})
	return root
}
