package mila

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/icons"
)

// ActivityTerrainOptions configures the native seven-by-24-hour terrain.
// Label and Unit belong to the host. Heights and camera are presentation only;
// OnSelect receives the exact adopted hour. Loading/error retain the last data.
type ActivityTerrainOptions struct {
	Label, Unit                                  string
	Color                                        ui.Color
	Height                                       float32 // Zero selects a responsive 280/420-DIP stage.
	ShowSummary, ReduceMotion, Disabled, Loading bool
	Error                                        string
	FormatValue                                  func(float64) string
	OnSelect                                     func(TerrainHour)
	// LeadingControls composes host metric choices before the view switch.
	LeadingControls func(*ui.Context)
}

type terrainMotion struct {
	stage                  ui.Handle
	revision               uint64
	started                time.Time
	from, to               [168]float32
	render                 terrainSceneCache
	target, camera         terrainCamera
	highlight, fly         int
	view                   int
	lastTop, initialized   bool
	sized                  bool
	pressing, keyboard     bool
	dragging, flingHandled bool
	dragX, dragY           float32
	dragTravel             float32
	pointerX, pointerY     float32
	pointerKnown           bool
}

func terrainDefaultCamera(narrow bool) terrainCamera {
	pitch := float32(.78)
	if narrow {
		pitch = 1
	}
	return terrainCamera{yaw: -.48, pitch: pitch, zoom: 1}
}

func (m *terrainMotion) setView(top, narrow bool) {
	m.target = terrainDefaultCamera(narrow)
	if top {
		m.target.yaw, m.target.pitch = 0, math.Pi/2
	}
	m.fly, m.lastTop = -1, top
	if top {
		m.view = 1
	} else {
		m.view = 0
	}
}

func (m *terrainMotion) orbit(s *ActivityTerrainState, yaw, pitch float32) {
	m.target.yaw += yaw
	m.target.pitch = max(.3, min(math.Pi/2, m.target.pitch+pitch))
	// The mode buttons identify presets. Manual orbit leaves the top preset
	// without resetting the camera position the user just chose.
	s.TopView, m.lastTop, m.view = false, false, 0
}

func (m *terrainMotion) heights(now time.Time, reduced bool) [168]float32 {
	var result [168]float32
	for i := range result {
		progress := terrainWave(now, m.started, i, reduced)
		result[i] = m.from[i] + (m.to[i]-m.from[i])*progress
	}
	return result
}

func terrainValue(o ActivityTerrainOptions, value float64) string {
	if o.FormatValue != nil {
		return o.FormatValue(value)
	}
	return fmt.Sprintf("%g", value)
}

func terrainHourLabel(s *ActivityTerrainState, cell int, o ActivityTerrainOptions) string {
	if cell < 0 || cell >= 168 {
		return ""
	}
	day, hour := cell/24, cell%24
	value := "—"
	if s.known[cell] {
		if s.hours[cell].Label != "" {
			return s.hours[cell].Label
		}
		value = terrainValue(o, s.hours[cell].Value)
	}
	return fmt.Sprintf("%s %02d:00 · %s %s", s.days[day], hour, value, o.Unit)
}

func (m *terrainMotion) activate(s *ActivityTerrainState, cell int, o ActivityTerrainOptions) {
	if cell < 0 || cell >= 168 || !s.known[cell] {
		return
	}
	m.highlight = cell
	if m.fly == cell {
		m.target.x, m.target.y, m.target.z, m.target.zoom, m.fly = 0, 0, 0, 1, -1
		return
	}
	m.fly, s.Selected = cell, s.hours[cell].ID
	m.target.x, m.target.z = float32(cell%24)-11.5, float32(cell/24)-3
	m.target.y = m.to[cell] * .5
	m.target.zoom = 1.85
	if o.OnSelect != nil {
		o.OnSelect(s.hours[cell])
	}
}

// ActivityTerrain renders vertical columns through MyGo's native Painter. The
// focusable stage owns arrow browsing, Shift+arrows orbit, +/- zoom, Enter/Space
// fly to an hour, and Escape returns to the week then clears the highlight.
// Native input capture, shortcuts, buttons, segmented choices and springs remain
// with MyGo; no WebView, JS engine, timer or host I/O is introduced.
func ActivityTerrain(c *ui.Context, s *ActivityTerrainState, o ActivityTerrainOptions) ui.Element {
	t := c.Theme()
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceControl).Role(ui.RoleGroup).Label(o.Label).Busy(o.Loading).Disabled(o.Disabled)
	m := ui.Local(root, "activity-terrain", func() terrainMotion {
		return terrainMotion{highlight: -1, fly: -1, render: terrainSceneCache{faces: make([]terrainFace, 0, 504)}}
	})
	narrow := root.Bounds().W > 0 && root.Bounds().W < 560
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	unavailable := o.Disabled || o.Loading || o.Error != "" || s.revision == 0
	if !m.initialized {
		m.setView(s.TopView, narrow)
		m.camera, m.initialized = m.target, true
		// Commit container measurements before a person can act on a layout
		// whose plot/summary arrangement still uses zero initial bounds.
		c.AnimationFrame()
	}
	if s.TopView != m.lastTop {
		m.setView(s.TopView, narrow)
	}
	if m.revision != s.revision {
		m.from = m.heights(c.Now(), reduced)
		for i := range m.to {
			m.to[i] = .045
			if s.known[i] && s.summary.Peak.Value > 0 {
				m.to[i] += float32(s.hours[i].Value/s.summary.Peak.Value) * 8
			}
		}
		m.started, m.revision = c.Now(), s.revision
		m.fly = -1
		m.target.x, m.target.y, m.target.z, m.target.zoom = 0, 0, 0, 1
		if s.Selected == "" {
			m.highlight = -1
		} else {
			for i, hour := range s.hours {
				if s.known[i] && hour.ID == s.Selected {
					m.highlight = i
				}
			}
		}
	}
	if reduced {
		m.from, m.started = m.to, c.Now().Add(-time.Second)
	}
	if !unavailable {
		root.OnShortcut(0, ui.KeyEscape, func() {
			m.keyboard = true
			if m.fly >= 0 || m.target.zoom != 1 || m.target.x != 0 || m.target.z != 0 {
				m.fly, m.target.x, m.target.y, m.target.z, m.target.zoom = -1, 0, 0, 0, 1
			} else {
				m.highlight, s.Selected = -1, ""
			}
		})
	}
	root.Children(func() {
		ui.Row(c).Wrap().Gap(SpaceInline).AlignItems(ui.Center).Children(func() {
			if o.LeadingControls != nil {
				o.LeadingControls(c)
			}
			ui.Box(c).Grow(1)
			seg := ui.SegmentedBase(c, &m.view, 2)
			seg.Track.Gap(2).Padding(3).Radius(18).Background(t.Surface).Border(1, t.Border.Alpha(.4)).Disabled(unavailable).Label(componentText(c, "terrainView", nil)).OnChange(func() {
				s.TopView = m.view == 1
				m.setView(s.TopView, narrow)
			}).Children(func() {
				for i, key := range []string{"terrainPerspective", "terrainTop"} {
					label := componentText(c, key, nil)
					item := seg.Segment(i).Padding(6, 12).Radius(15).FontSize(FontBody).Label(label)
					if m.view == i {
						item.Background(t.Background).TextColor(t.Text).FontWeight(500)
					} else {
						item.TextColor(t.TextMuted)
					}
					item.Children(func() { ui.Text(c, label) })
				}
			})
		})
		if o.Loading {
			ui.Text(c, componentText(c, "terrainLoading", nil)).FontSize(FontCaption).TextColor(t.TextMuted)
		}
		if o.Error != "" {
			ui.Text(c, o.Error).FontSize(FontCaption).TextColor(t.Danger)
		}
		if s.revision == 0 {
			ui.Text(c, componentText(c, "terrainEmpty", nil)).FontSize(FontBody).TextColor(t.TextMuted).Padding(SpaceSection, 0)
			return
		}
		wide := o.ShowSummary && root.Bounds().W >= 880
		body := ui.Row(c).FillWidth().MinWidth(0).Gap(24).AlignItems(ui.Stretch)
		if !wide {
			body.Column()
		}
		body.Children(func() {
			plot := ui.Column(c).Grow(1).MinWidth(0).Gap(SpaceInline)
			if !wide {
				plot.FillWidth()
			}
			plot.Children(func() {
				terrainStage(c, s, o, m, narrow, reduced, unavailable)
				ui.Row(c).FillWidth().Wrap().Gap(SpaceInline).AlignItems(ui.Center).Children(func() {
					ui.Text(c, componentText(c, "terrainLess", nil)).FontSize(FontCaption).TextColor(t.TextMuted)
					accent := o.Color
					if accent.A == 0 {
						accent = t.Text.Mix(t.Background, .08)
					}
					for level := 0; level < 5; level++ {
						ui.Box(c).Size(9, 9).Radius(2).Background(t.Surface.Mix(accent, float32(level)/4))
					}
					ui.Text(c, componentText(c, "terrainMore", nil)).FontSize(FontCaption).TextColor(t.TextMuted)
					ui.Box(c).Grow(1)
					if s.summary.KnownHours < 168 {
						ui.Text(c, componentText(c, "terrainCoverage", map[string]any{"count": s.summary.KnownHours})).FontSize(FontCaption).TextColor(t.TextMuted)
					}
				})
				ui.Text(c, componentText(c, "terrainHint", nil)).FontSize(FontCaption).TextColor(t.TextMuted).LineHeight(1.5)
			})
			if o.ShowSummary {
				terrainSummary(c, s, o, m, wide, narrow, reduced, unavailable)
			}
		})
	})
	return root
}

func terrainStage(c *ui.Context, s *ActivityTerrainState, o ActivityTerrainOptions, m *terrainMotion, narrow, reduced, unavailable bool) {
	t := c.Theme()
	height := o.Height
	if height <= 0 || math.IsNaN(float64(height)) || math.IsInf(float64(height), 0) {
		height = 420
		if narrow {
			height = 280
		}
	}
	stage := ui.ButtonBase(c).FillWidth().MinWidth(0).Height(height).Padding(0).Radius(t.Radius).Role(ui.RoleGroup).Label(componentText(c, "terrainStage", nil)).Description(componentText(c, "terrainKeys", nil)).Disabled(unavailable).Bind(&m.stage).Clip()
	if stage.Bounds().W > 0 && !m.sized {
		m.setView(s.TopView, narrow)
		m.sized = true
	}
	_, _, pressing := stage.Dragged()
	if vx, vy, ended := stage.DragEnded(); ended && !m.flingHandled {
		m.flingHandled = true
		if !reduced && !unavailable {
			m.target.yaw -= max(-.3, min(.3, vx*.0003))
			m.target.pitch = max(.3, min(math.Pi/2, m.target.pitch+max(-.16, min(.16, vy*.0002))))
		}
	}
	m.pressing = pressing
	for _, channel := range []struct {
		key   string
		value float32
	}{{"yaw", m.target.yaw}, {"pitch", m.target.pitch}, {"zoom", m.target.zoom}, {"x", m.target.x}, {"y", m.target.y}, {"z", m.target.z}} {
		key, value := channel.key, channel.value
		var current float32
		if reduced || pressing || !stage.InView() || c.WindowHidden() {
			current = stage.Jump(key, value)
		} else {
			current = stage.Spring(key, value, ui.SpringOptions{Duration: 480 * time.Millisecond, Bounce: .08, Precision: .0005})
		}
		switch key {
		case "yaw":
			m.camera.yaw = current
		case "pitch":
			m.camera.pitch = max(.3, min(math.Pi/2, current))
		case "zoom":
			m.camera.zoom = current
		case "x":
			m.camera.x = current
		case "z":
			m.camera.z = current
		case "y":
			m.camera.y = current
		}
	}
	stage.HandleInput(func(ev ui.InputEvent) bool {
		switch {
		case ev.Kind == ui.InputPointerDown && ev.Button == 0:
			m.dragging, m.flingHandled, m.dragTravel = true, false, 0
			m.dragX, m.dragY = ev.X, ev.Y
		case ev.Kind == ui.InputPointerMove && ev.Button == 0 && m.dragging:
			// Apply each input delta once, independent of repeated build passes.
			dx, dy := ev.X-m.dragX, ev.Y-m.dragY
			m.dragX, m.dragY = ev.X, ev.Y
			m.dragTravel += float32(math.Hypot(float64(dx), float64(dy)))
			m.orbit(s, -dx*.0045, dy*.0045)
			m.highlight, m.keyboard = -1, false
			return true
		case ev.Kind == ui.InputPointerUp && ev.Button == 0:
			m.dragging = false
			if ev.Canceled {
				m.flingHandled = true
			}
		case ev.Kind == ui.InputZoom && ev.Scale > 0 && !math.IsInf(float64(ev.Scale), 0):
			m.target.zoom = max(.7, min(3, m.target.zoom*ev.Scale))
			return true
		case ev.Kind == ui.InputScroll && (!ev.Precise || ev.Mods&ui.Ctrl != 0):
			m.target.zoom = max(.7, min(3, m.target.zoom*float32(math.Exp(float64(-ev.DY)*.003))))
			return true
		}
		return false // Vertical touchpad scrolling belongs to the containing page.
	})
	stage.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown || ev.Kind == ui.InputKeyUp {
			m.keyboard = true
		}
	})
	width := stage.Bounds().W
	if width <= 0 {
		width = 640
	}
	scene := m.scene(width, height, c.Now(), reduced)
	projection, heights := scene.projection, &scene.heights
	x, y, over := stage.PointerPosition()
	bounds := stage.Bounds()
	wx, wy := x+bounds.X, y+bounds.Y
	if m.pointerKnown && (wx != m.pointerX || wy != m.pointerY) {
		m.keyboard = false
	}
	m.pointerX, m.pointerY, m.pointerKnown = wx, wy, true
	if !m.keyboard && !pressing && !unavailable {
		m.highlight = -1
		if over {
			m.highlight = terrainPick(scene.faces, x, y)
		}
	}
	stage.OnClick(func() {
		if m.dragTravel <= 4 {
			m.keyboard = false
			m.activate(s, terrainPick(scene.faces, x, y), o)
		}
	})
	for _, key := range []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd} {
		stage.OnShortcut(0, key, func() {
			m.keyboard = true
			if m.highlight < 0 {
				m.highlight = 0
				if key == ui.KeyEnd {
					m.highlight = 23
				}
				return
			}
			day, hour := m.highlight/24, m.highlight%24
			switch key {
			case ui.KeyLeft:
				hour = max(0, hour-1)
			case ui.KeyRight:
				hour = min(23, hour+1)
			case ui.KeyUp:
				day = max(0, day-1)
			case ui.KeyDown:
				day = min(6, day+1)
			case ui.KeyHome:
				hour = 0
			case ui.KeyEnd:
				hour = 23
			}
			m.highlight = day*24 + hour
		})
	}
	for _, key := range []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown} {
		stage.OnShortcut(ui.Shift, key, func() {
			m.keyboard = true
			switch key {
			case ui.KeyLeft:
				m.orbit(s, .15, 0)
			case ui.KeyRight:
				m.orbit(s, -.15, 0)
			case ui.KeyUp:
				m.orbit(s, 0, .1)
			case ui.KeyDown:
				m.orbit(s, 0, -.1)
			}
		})
	}
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		stage.OnShortcut(0, key, func() { m.keyboard = true; m.activate(s, m.highlight, o) })
	}
	stage.OnShortcut(0, ui.KeyEqual, func() { m.target.zoom = min(3, m.target.zoom*1.2) })
	stage.OnShortcut(ui.Shift, ui.KeyEqual, func() { m.target.zoom = min(3, m.target.zoom*1.2) })
	stage.OnShortcut(0, ui.KeyMinus, func() { m.target.zoom = max(.7, m.target.zoom/1.2) })
	focused := stage.Focused()
	stage.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Clip(r, t.Radius, func() { paintTerrain(p, r, s, o, m, focused, reduced, unavailable) })
	})
	// A native readout needs fresh layout while its cap is rising. Without a
	// readout the wave remains paint-only; hidden/unfocused stages ask for none.
	if stage.InView() && (over || focused) && !reduced && !c.WindowHidden() && c.Now().Sub(m.started) < 800*time.Millisecond {
		c.AnimationFrame()
	}
	stage.Children(func() {
		c.Key("camera-controls")
		ui.Row(c).Absolute().Right(4).Top(4).Gap(2).Children(func() {
			style := ButtonStyle{Size: Small, Variant: Quiet, Disabled: unavailable, ReduceMotion: reduced}
			IconButton(c, componentText(c, "terrainZoomOut", nil), icons.Minus(), style).OnClick(func() { m.target.zoom = max(.7, m.target.zoom/1.2) })
			IconButton(c, componentText(c, "terrainZoomIn", nil), icons.Plus(), style).OnClick(func() { m.target.zoom = min(3, m.target.zoom*1.2) })
			IconButton(c, componentText(c, "terrainReset", nil), icons.RotateCcw(), style).OnClick(func() { s.TopView, s.Selected = false, ""; m.highlight = -1; m.setView(false, narrow) })
		})
	})
	if m.highlight >= 0 && !pressing && !unavailable {
		day := m.highlight / 24
		anchor := projection.point(terrainVec{-12.9, 0, float64(day) - 3})
		stage.Children(func() {
			c.Key("active-day")
			ui.Text(c, s.days[day]).Absolute().Left(max(4, anchor.x-32)).Top(anchor.y-10).MaxWidth(112).MaxLines(1).FontSize(FontCaption).FontWeight(600).Padding(2, 7).Radius(10).Background(t.Text).TextColor(t.Background).PassThrough()
		})
		hour := m.highlight % 24
		hourAnchor := projection.point(terrainVec{float64(hour) - 11.5, 0, 4.2})
		stage.Children(func() {
			c.Key("active-hour")
			ui.Text(c, fmt.Sprintf("%02d:00", hour)).Absolute().Left(max(4, min(width-60, hourAnchor.x-28))).Top(max(4, min(height-24, hourAnchor.y-2))).Width(56).MaxLines(1).TextAlign(ui.Center).FontSize(FontCaption).FontWeight(600).Padding(2, 7).Radius(10).Background(t.Text).TextColor(t.Background).PassThrough()
		})
	}
	if m.highlight >= 0 && !pressing && !unavailable {
		cell := m.highlight
		anchor := projection.point(terrainVec{float64(cell%24) - 11.5, float64(heights[cell]), float64(cell/24) - 3})
		label := terrainHourLabel(s, cell, o)
		stage.Children(func() {
			w := min(float32(240), max(80, width-16))
			readout := ui.Text(c, label).Role(ui.RoleStatus).Absolute().Left(max(8, min(width-w-8, anchor.x-w/2))).Top(max(8, min(height-48, anchor.y-44))).Width(w).MinWidth(0).MaxLines(2).FontSize(FontCaption).FontWeight(500).TextColor(t.Text).Background(overlaySurfaceColor(t)).Padding(7, 10).Radius(t.Radius).Border(1, t.Border.Alpha(.6)).PassThrough()
			if !reduced {
				readout.ContentTransition(ui.ContentTransition{Numeric: true, Animation: &ui.Animation{Duration: 180 * time.Millisecond}})
			}
		})
	}
}

func paintTerrain(p *ui.Painter, r ui.Rect, s *ActivityTerrainState, o ActivityTerrainOptions, m *terrainMotion, focused, reduced, unavailable bool) {
	t := p.Theme()
	scene := m.scene(r.W, r.H, p.Now(), reduced)
	if p.Accelerated() {
		scene.prepareNative()
	}
	projection := scene.projection
	activeDay, activeHour := -1, -1
	if m.highlight >= 0 && !unavailable {
		activeDay, activeHour = m.highlight/24, m.highlight%24
	}
	accent := o.Color
	if accent.A == 0 {
		accent = t.Text.Mix(t.Background, .08)
	}
	base := t.Background.Mix(t.Surface, .4)
	p.Transform(ui.Translation(r.X, r.Y), 0, 0, func() {
		if p.Accelerated() {
			p.Transform(scene.floor.Then(ui.Translation(0, 4)), 0, 0, func() { p.Fill(terrainLocalRect, t.Text.Alpha(.035), 0) })
			p.Transform(scene.floor, 0, 0, func() { p.Fill(terrainLocalRect, base, 0) })
			if activeDay >= 0 {
				p.Transform(scene.rows[activeDay], 0, 0, func() { p.Fill(terrainLocalRect, t.Text.Alpha(.06), 0) })
				column := terrainPlane(projection.transform(), 4, float32(activeHour)-12, 0, -3.5, 1, 7)
				p.Transform(column, 0, 0, func() { p.Fill(terrainLocalRect, t.Text.Alpha(.06), 0) })
			}
		} else {
			// MyGo's software scan converter is faster for flat polygons than
			// inverse-mapping every rectangle pixel. Keep the same geometry.
			floor := terrainFloorPoints(projection, -3.5, 3.5)
			shadow := terrainPath(floor, 0, 4)
			p.FillPath(&shadow, t.Text.Alpha(.035))
			path := terrainPath(floor, 0, 0)
			p.FillPath(&path, base)
			if activeDay >= 0 {
				row := terrainFloorPoints(projection, float64(activeDay)-3.5, float64(activeDay)-2.5)
				path := terrainPath(row, 0, 0)
				p.FillPath(&path, t.Text.Alpha(.06))
				x := float64(activeHour) - 12
				column := [4]terrainPoint{projection.point(terrainVec{x, 0, -3.5}), projection.point(terrainVec{x + 1, 0, -3.5}), projection.point(terrainVec{x + 1, 0, 3.5}), projection.point(terrainVec{x, 0, 3.5})}
				path = terrainPath(column, 0, 0)
				p.FillPath(&path, t.Text.Alpha(.06))
			}
		}
		for _, face := range scene.faces {
			value := float32(0)
			if s.summary.Peak.Value > 0 && s.known[face.cell] {
				value = float32(s.hours[face.cell].Value / s.summary.Peak.Value)
			}
			fill := base.Mix(accent, .16+value*.84)
			if value == 0 || !s.known[face.cell] {
				fill = t.Surface.Mix(t.Border, .18)
			}
			fill = fill.Mix(base, (1-face.shade)*.2)
			selected := s.known[face.cell] && s.Selected == s.hours[face.cell].ID
			if face.cell/24 == activeDay || face.cell%24 == activeHour {
				fill = fill.Mix(t.Text, .11)
			}
			if selected {
				fill = fill.Mix(t.Focus, .25)
			}
			if unavailable {
				fill = base.Mix(fill, .4)
			}
			if p.Accelerated() {
				p.Transform(face.plane, 0, 0, func() {
					p.Fill(terrainLocalRect, fill, 0)
				})
			} else {
				path := terrainPath(face.points, 0, 0)
				p.FillPath(&path, fill)
			}
			if face.top {
				if (m.highlight == face.cell || selected) && !unavailable {
					path := terrainPath(face.points, 0, 0)
					outline := t.Text
					if selected || m.keyboard {
						outline = t.Focus
					}
					p.StrokePath(&path, 1.4, outline)
				}
				if !s.known[face.cell] {
					var line ui.Path
					line.MoveTo(face.points[0].x, face.points[0].y)
					line.LineTo(face.points[2].x, face.points[2].y)
					p.StrokePath(&line, .7, t.TextMuted.Alpha(.3))
				}
			}
		}
	})
	for day, label := range s.days {
		if day == activeDay {
			continue
		}
		if activeDay >= 0 && projection.fit < 18 && (day == activeDay-1 || day == activeDay+1) {
			continue
		}
		if day%2 != 0 && (m.camera.pitch < 1.5 || projection.fit < 16) {
			continue
		}
		point := projection.point(terrainVec{-12.9, 0, float64(day) - 3})
		runes := []rune(label)
		if len(runes) > 7 {
			label = string(runes[:6]) + "…"
		}
		p.Text(r.X+point.x-20, r.Y+point.y-6, label, FontCaption, t.TextMuted)
	}
	for _, hour := range []int{0, 3, 6, 9, 12, 15, 18, 21} {
		distance := math.Abs(float64(hour - activeHour))
		if activeHour >= 0 && (distance <= 1 || projection.fit < 18 && distance <= 3) {
			continue
		}
		point := projection.point(terrainVec{float64(hour) - 11.5, 0, 4.2})
		p.Text(r.X+point.x-12, r.Y+point.y, terrainHourTick(hour, r.W), FontCaption, t.TextMuted)
	}
	if focused && !unavailable {
		p.Stroke(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}, t.Focus.Alpha(.55), t.Radius, 1)
	}
	if !reduced && p.Now().Sub(m.started) < 800*time.Millisecond {
		p.AnimationFrameRate(60)
	}
}

func terrainSummary(c *ui.Context, s *ActivityTerrainState, o ActivityTerrainOptions, m *terrainMotion, wide, narrow, reduced, unavailable bool) {
	t := c.Theme()
	stats := ui.Column(c).Gap(16).MinWidth(0)
	if wide {
		stats.Width(210).Shrink(0).Padding(8, 0, 0, 20).BorderWidth(0, 0, 0, 1).BorderColor(t.Border.Alpha(.5))
	} else {
		stats.FillWidth().Padding(16, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(t.Border.Alpha(.5))
	}
	stats.Children(func() {
		totalBlock := func() {
			block := ui.Column(c).MinWidth(0).Gap(6)
			if !wide && !narrow {
				block.Grow(1)
			}
			block.Children(func() {
				key, value := "terrainTotal", terrainValue(o, s.summary.Total)
				if s.summary.KnownHours < 168 {
					key = "terrainKnownTotal"
				}
				if s.summary.KnownHours == 0 {
					value = "—"
				}
				ui.Text(c, componentText(c, key, nil)).FontSize(FontCaption).TextColor(t.TextMuted)
				total := ui.Text(c, value).FontSize(26).FontWeight(600).NoWrap().TextColor(t.Text)
				if !reduced {
					total.ContentTransition(ui.ContentTransition{Numeric: true, Animation: &ui.Animation{Duration: 350 * time.Millisecond}})
				}
				ui.Text(c, o.Unit).FontSize(FontCaption).TextColor(t.TextMuted)
			})
		}
		busiestBlock := func() {
			if s.summary.ActiveHours == 0 {
				return
			}
			busiest := 0
			for day, value := range s.summary.DayTotals {
				if value > s.summary.DayTotals[busiest] {
					busiest = day
				}
			}
			block := ui.Column(c).MinWidth(0).Gap(6)
			if !wide && !narrow {
				block.Grow(1)
			}
			block.Children(func() {
				ui.Text(c, componentText(c, "terrainBusiest", nil)).FontSize(FontCaption).TextColor(t.TextMuted)
				ui.Text(c, s.days[busiest]).FontSize(FontBody).FontWeight(500)
				ui.Text(c, terrainValue(o, s.summary.DayTotals[busiest])+" "+o.Unit).FontSize(FontCaption).TextColor(t.TextMuted)
			})
		}
		peaksBlock := func() {
			ui.Column(c).FillWidth().MaxWidth(260).MinWidth(0).Gap(4).Children(func() {
				ui.Text(c, componentText(c, "terrainPeaks", nil)).FontSize(FontCaption).TextColor(t.TextMuted).Margin(4, 0, 4, 0)
				if len(s.peaks) == 0 {
					ui.Text(c, componentText(c, "terrainNoPeak", nil)).FontSize(FontCaption).TextColor(t.TextMuted)
				}
				for _, hour := range s.peaks {
					on := m.fly == hour.Day*24+hour.Hour
					c.Key(hour.ID)
					b := ui.ToggleBase(c, &on).FillWidth().Padding(7, 0).Radius(t.Radius).Disabled(unavailable).Label(terrainHourLabel(s, hour.Day*24+hour.Hour, o)).OnClick(func() { m.keyboard = true; m.activate(s, hour.Day*24+hour.Hour, o) })
					if b.Hovered() || b.Pressed() {
						b.Background(t.SurfaceHover)
					}
					if on {
						b.TextColor(t.Focus)
					}
					b.Children(func() {
						ui.Row(c).FillWidth().Gap(SpaceInline).Children(func() {
							ui.Text(c, fmt.Sprintf("%s %02d:00", s.days[hour.Day], hour.Hour)).FontSize(FontCaption).Grow(1).MinWidth(0)
							ui.Text(c, terrainValue(o, hour.Value)).FontSize(FontCaption).FontWeight(500).NoWrap()
						})
					})
				}
			})
		}
		if wide {
			totalBlock()
			peaksBlock()
			busiestBlock()
		} else {
			line := ui.Row(c).FillWidth().Gap(24).AlignItems(ui.Start)
			if narrow {
				line.Column().AlignItems(ui.Stretch).Gap(16)
			}
			line.Children(func() { totalBlock(); busiestBlock() })
			peaksBlock()
		}
	})
}

func terrainHourTick(hour int, width float32) string {
	if width >= 560 {
		return fmt.Sprintf("%02d:00", hour)
	}
	return fmt.Sprintf("%02d", hour)
}
