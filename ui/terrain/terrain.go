package terrain

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/terraincore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/terrainnative"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ActivityTerrainOptions configures the native seven-by-24-hour terrain.
// Label and Unit belong to the host. heights and camera are presentation only;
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
	owner                  *ActivityTerrainState
	dataRevision           uint64
	selected               string
	Started                time.Time
	from, To               [168]float32
	render                 terrainSceneCache
	Target, Camera         terrainCamera
	Highlight, Fly         int
	viewMode               string
	lastTop                bool
	Sized                  bool
	pressing, keyboard     bool
	Dragging, flingHandled bool
	ignoreClick            bool
	dragX, dragY           float32
	dragTravel             float32
	pointerX, pointerY     float32
	pointerKnown           bool
	scratchPath            ui.Path
}

func (m *terrainMotion) cancelDrag() {
	m.Dragging, m.pressing, m.flingHandled, m.ignoreClick = false, false, true, true
	m.dragX, m.dragY, m.dragTravel = 0, 0, 0
}

func terrainDefaultCamera(narrow bool) terrainCamera {
	pitch := float32(.78)
	if narrow {
		pitch = 1
	}
	return terrainCamera{Yaw: -.48, Pitch: pitch, Zoom: 1}
}

func (m *terrainMotion) setView(top, narrow bool) {
	m.Target = terrainDefaultCamera(narrow)
	if top {
		m.Target.Yaw, m.Target.Pitch = 0, math.Pi/2
	}
	m.Fly, m.lastTop = -1, top
	if top {
		m.viewMode = "top"
	} else {
		m.viewMode = "perspective"
	}
}

func (m *terrainMotion) orbit(s *ActivityTerrainState, yaw, pitch float32) {
	m.Target.Yaw += yaw
	m.Target.Pitch = max(.3, min(math.Pi/2, m.Target.Pitch+pitch))
	// The mode buttons identify presets. Manual orbit leaves the top preset
	// without resetting the camera position the user just chose.
	s.TopView, m.lastTop, m.viewMode = false, false, "perspective"
}

func (m *terrainMotion) returnToWeek() {
	m.Fly = -1
	m.Target.X, m.Target.Y, m.Target.Z, m.Target.Zoom = 0, 0, 0, 1
}

func (m *terrainMotion) setSelected(s *ActivityTerrainState, id string) {
	s.Selected, m.selected = id, id
}

func (m *terrainMotion) syncSelection(s *ActivityTerrainState) {
	m.returnToWeek()
	m.selected, m.Highlight = s.Selected, -1
	if m.selected != "" {
		for i, hour := range s.adopted.hours {
			if hour.ID == m.selected {
				m.Highlight = i
				break
			}
		}
	}
}

func (m *terrainMotion) heights(now time.Time, reduced bool) [168]float32 {
	var result [168]float32
	for i := range result {
		progress := terrainWave(now, m.Started, i, reduced)
		result[i] = m.from[i] + (m.To[i]-m.from[i])*progress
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
	if h := s.adopted.hours[cell]; h.ID != "" {
		if h.Label != "" {
			return h.Label
		}
		value = terrainValue(o, h.Value)
	}
	return fmt.Sprintf("%s %02d:00 · %s %s", s.adopted.days[day], hour, value, o.Unit)
}

func terrainFocusCamera(base terrainCamera, cell int, heights *[168]float32, stageW, stageH float32) terrainCamera {
	cam := base
	cam.X, cam.Z = float32(cell%24)-11.5, float32(cell/24)-3
	cam.Y = heights[cell] * .6
	cam.Zoom = 1.55
	if stageW <= 0 || stageH <= 0 {
		return cam
	}
	const (
		topMargin    = float32(42)
		bottomMargin = float32(28)
		sideMargin   = float32(16)
	)
	controls := ui.Rect{X: stageW - 96, Y: 0, W: 96, H: 36}
	capFits := func(c terrainCamera) (ok bool, minY float32) {
		p := terraincore.NewProjection(c, stageW, stageH)
		p.FitHeights(heights)
		x, z := float64(cell%24)-11.5, float64(cell/24)-3
		h := float64(heights[cell])
		left, top := float32(math.Inf(1)), float32(math.Inf(1))
		right, bottom := float32(math.Inf(-1)), float32(math.Inf(-1))
		for _, dx := range []float64{-terraincore.Half, terraincore.Half} {
			for _, dz := range []float64{-terraincore.Half, terraincore.Half} {
				v := p.Point(terrainVec{X: x + dx, Y: h, Z: z + dz})
				left, right = min(left, v.X), max(right, v.X)
				top, bottom = min(top, v.Y), max(bottom, v.Y)
			}
		}
		hitsControls := left < controls.X+controls.W && controls.X < right && top < controls.Y+controls.H && controls.Y < bottom
		return left >= sideMargin && right <= stageW-sideMargin && top >= topMargin && bottom <= stageH-bottomMargin && !hitsControls, top
	}
	for range 8 {
		ok, minY := capFits(cam)
		if ok {
			return cam
		}
		if minY < topMargin && cam.Y < heights[cell] {
			cam.Y = min(heights[cell], cam.Y+0.6)
		}
		cam.Zoom = max(1.05, cam.Zoom-0.1)
	}
	return cam
}

func (m *terrainMotion) activate(s *ActivityTerrainState, cell int, o ActivityTerrainOptions) {
	if cell < 0 || cell >= 168 {
		return
	}
	hour := s.adopted.hours[cell]
	if hour.ID == "" {
		return
	}
	m.Highlight = cell
	if m.Fly == cell {
		m.returnToWeek()
		return
	}
	m.Fly = cell
	m.setSelected(s, hour.ID)
	m.Target = terrainFocusCamera(m.Target, cell, &m.To, m.render.Width, m.render.Height)
	if o.OnSelect != nil {
		o.OnSelect(hour)
	}
}

// ActivityTerrain renders vertical columns through MyGo's native Painter. The
// focusable stage owns arrow browsing, Shift+arrows orbit, +/- zoom, Enter/Space
// fly to an hour, and Escape returns to the week then clears the highlight.
// Native input capture, shortcuts, buttons, segmented choices and springs remain
// with MyGo; no WebView, JS engine, timer or host I/O is introduced.
func ActivityTerrain(c *ui.Context, s *ActivityTerrainState, o ActivityTerrainOptions) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	tok := theme.TokensOf(c)
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Role(ui.RoleGroup).Label(o.Label).Busy(o.Loading).Disabled(o.Disabled)
	m := ui.Local(root, "activity-terrain", func() terrainMotion {
		return terrainMotion{Highlight: -1, Fly: -1, render: terrainSceneCache{Faces: make([]terrainFace, 0, 504)}}
	})
	width := root.LayoutBounds().W
	narrow := width > 0 && width < 560
	reduced := motion.Reduced(c, o.ReduceMotion)
	windowHidden := c.WindowHidden()
	unavailable := windowHidden || root.IsDisabled() || o.Loading || o.Error != "" || s.dataRevision == 0
	ownerChanged := m.owner != s
	if ownerChanged {
		m.owner = s
		m.cancelDrag()
		m.keyboard, m.pointerKnown = false, false
		m.setView(s.TopView, narrow)
		m.Camera = m.Target
		// Commit container measurements before a person can act on a layout
		// whose plot/summary arrangement still uses zero initial bounds.
		if !windowHidden && !unavailable {
			c.AnimationFrame()
		}
	}
	if s.TopView != m.lastTop {
		m.setView(s.TopView, narrow)
	}
	dataChanged := ownerChanged || m.dataRevision != s.dataRevision
	if dataChanged {
		m.render.valid = false
		m.from = m.heights(c.Now(), reduced)
		if ownerChanged {
			m.from = [168]float32{}
		}
		for i := range m.To {
			m.To[i] = .045
			if s.summary.Peak.Value > 0 {
				m.To[i] += float32(s.adopted.hours[i].Value/s.summary.Peak.Value) * 8
			}
		}
		m.Started, m.dataRevision = c.Now(), s.dataRevision
	}
	if dataChanged || m.selected != s.Selected {
		if m.Dragging || m.pressing {
			m.cancelDrag()
		}
		m.syncSelection(s)
	}
	if reduced || unavailable {
		m.from, m.Started = m.To, c.Now().Add(-time.Second)
	}
	if !unavailable {
		root.OnShortcut(0, ui.KeyEscape, func() {
			m.keyboard = true
			if m.Fly >= 0 || m.Target.Zoom != 1 || m.Target.X != 0 || m.Target.Z != 0 {
				m.returnToWeek()
			} else {
				m.Highlight = -1
				m.setSelected(s, "")
			}
		})
	}
	root.Children(func() {
		ui.Row(c).Wrap().Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
			if o.LeadingControls != nil {
				o.LeadingControls(c)
			}
			ui.Box(c).Grow(1)
			c.Key("terrain-view")
			segmented.Segmented(c, &m.viewMode, []segmented.SegmentOption{
				{ID: "perspective", Label: i18n.Text(c, "terrainPerspective", nil)},
				{ID: "top", Label: i18n.Text(c, "terrainTop", nil)},
			}, segmented.Options{
				Label:        i18n.Text(c, "terrainView", nil),
				Size:         button.Small,
				Disabled:     unavailable,
				ReduceMotion: reduced,
				OnChange: func(id string) {
					s.TopView = id == "top"
					m.setView(s.TopView, narrow)
				},
			})
		})
		if o.Loading {
			ui.Text(c, i18n.Text(c, "terrainLoading", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
		}
		if o.Error != "" {
			ui.Text(c, o.Error).FontSize(tok.Typography.Caption).TextColor(tok.Status.Danger.Text)
		}
		if s.dataRevision == 0 {
			ui.Text(c, i18n.Text(c, "terrainEmpty", nil)).FontSize(tok.Typography.Body).TextColor(tok.Text.Tertiary).Padding(theme.SpaceSection, 0)
			return
		}
		wide := o.ShowSummary && width >= 880
		body := ui.Row(c).FillWidth().MinWidth(0).Gap(24).AlignItems(ui.Stretch)
		if !wide {
			body.Column()
		}
		body.Children(func() {
			plot := ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceInline)
			if !wide {
				plot.FillWidth()
			}
			plot.Children(func() {
				terrainStage(c, s, o, m, narrow, reduced, unavailable, ownerChanged)
				ui.Row(c).FillWidth().Wrap().Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
					ui.Text(c, i18n.Text(c, "terrainLess", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
					accent := o.Color
					if accent.A == 0 {
						accent = tok.Status.Neutral.Mark
					}
					for level := 0; level < 5; level++ {
						swatch := ui.Box(c).Size(9, 9).Radius(tok.Radius.Micro).Background(tok.Surface.Subtle.Mix(accent, float32(level)/4))
						if level == 0 && tok.Mode != theme.AppearanceLight {
							swatch.Border(theme.BorderWidthBase, tok.Border.Subtle)
						}
					}
					ui.Text(c, i18n.Text(c, "terrainMore", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
					ui.Box(c).Grow(1)
					if s.summary.KnownHours < 168 {
						ui.Text(c, i18n.Text(c, "terrainCoverage", map[string]any{"count": s.summary.KnownHours})).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
					}
				})
				ui.Text(c, i18n.Text(c, "terrainHint", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary).LineHeight(1.5)
			})
			if o.ShowSummary {
				terrainSummary(c, s, o, m, wide, narrow, reduced, unavailable)
			}
		})
	})
	return root
}

func terrainStage(c *ui.Context, s *ActivityTerrainState, o ActivityTerrainOptions, m *terrainMotion, narrow, reduced, unavailable, ownerChanged bool) {
	interactivePace := motion.PaceOf(c, motion.CadenceInteractive)
	tok := theme.TokensOf(c)
	height := o.Height
	if height <= 0 || math.IsNaN(float64(height)) || math.IsInf(float64(height), 0) {
		height = 420
		if narrow {
			height = 280
		}
	}
	stage := ui.ButtonBase(c).FillWidth().MinWidth(0).Height(height).Padding(0).Radius(tok.Radius.Control).Role(ui.RoleGroup).Label(i18n.Text(c, "terrainStage", nil)).Description(i18n.Text(c, "terrainKeys", nil)).Disabled(unavailable).Clip()
	bounds := stage.LayoutBounds()
	if bounds.W > 0 && !m.Sized {
		m.setView(s.TopView, narrow)
		m.Sized = true
	}
	inView := stage.InView()
	acceptInput := !unavailable && inView
	if !acceptInput || stage.PressCanceled() {
		m.cancelDrag()
	}
	_, _, pressing := stage.Dragged()
	pressing = pressing && !m.ignoreClick
	if vx, vy, ended := stage.DragEnded(); ended && !m.flingHandled {
		m.flingHandled = true
		if !reduced && acceptInput {
			m.Target.Yaw -= max(-.3, min(.3, vx*.0003))
			m.Target.Pitch = max(.3, min(math.Pi/2, m.Target.Pitch+max(-.16, min(.16, vy*.0002))))
		}
	}
	m.pressing = pressing
	for _, channel := range []struct {
		key   string
		value float32
	}{{"yaw", m.Target.Yaw}, {"pitch", m.Target.Pitch}, {"zoom", m.Target.Zoom}, {"x", m.Target.X}, {"y", m.Target.Y}, {"z", m.Target.Z}} {
		key, value := channel.key, channel.value
		var current float32
		// A plain press must keep the moving camera on its spring so picking
		// still sees the displayed terrain. Apply drag deltas directly.
		if reduced || ownerChanged || (pressing && m.dragTravel > 0) || !acceptInput {
			current = stage.Jump(key, value)
		} else {
			current = stage.Spring(key, value, ui.SpringOptions{Duration: 480 * time.Millisecond, Bounce: .08, Precision: .0005})
		}
		switch key {
		case "yaw":
			m.Camera.Yaw = current
		case "pitch":
			m.Camera.Pitch = max(.3, min(math.Pi/2, current))
		case "zoom":
			m.Camera.Zoom = current
		case "x":
			m.Camera.X = current
		case "z":
			m.Camera.Z = current
		case "y":
			m.Camera.Y = current
		}
	}
	stage.HandleInput(func(ev ui.InputEvent) bool {
		if !acceptInput {
			return false
		}
		switch {
		case ev.Kind == ui.InputPointerDown && ev.Button == 0:
			m.Dragging, m.flingHandled, m.dragTravel = true, false, 0
			m.ignoreClick = false
			m.dragX, m.dragY = ev.X, ev.Y
		case ev.Kind == ui.InputPointerMove && ev.Button == 0 && m.Dragging:
			// Apply each input delta once, independent of repeated build passes.
			dx, dy := ev.X-m.dragX, ev.Y-m.dragY
			m.dragX, m.dragY = ev.X, ev.Y
			m.dragTravel += float32(math.Hypot(float64(dx), float64(dy)))
			m.orbit(s, -dx*.0045, dy*.0045)
			m.Highlight, m.keyboard = -1, false
			return true
		case ev.Kind == ui.InputPointerUp && ev.Button == 0:
			m.Dragging = false
			if ev.Canceled {
				m.cancelDrag()
			}
		case ev.Kind == ui.InputZoom && ev.Scale > 0 && !math.IsInf(float64(ev.Scale), 0):
			m.Target.Zoom = max(.7, min(3, m.Target.Zoom*ev.Scale))
			return true
		case ev.Kind == ui.InputScroll && (!ev.Precise || ev.Mods&ui.Ctrl != 0) && !math.IsNaN(float64(ev.DY)) && !math.IsInf(float64(ev.DY), 0):
			m.Target.Zoom = max(.7, min(3, m.Target.Zoom*float32(math.Exp(float64(-ev.DY)*.003))))
			return true
		}
		return false // Vertical touchpad scrolling belongs to the containing page.
	})
	stage.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown || ev.Kind == ui.InputKeyUp {
			m.keyboard = true
		}
	})
	width := bounds.W
	if width <= 0 {
		width = 640
	}
	scene := m.scene(width, height, c.Now(), reduced || unavailable)

	x, y, over := stage.PointerPosition()
	wx, wy := stage.LocalToWindow(x, y)
	if m.pointerKnown && (wx != m.pointerX || wy != m.pointerY) {
		m.keyboard = false
	}
	m.pointerX, m.pointerY, m.pointerKnown = wx, wy, true
	if !m.keyboard && !pressing && acceptInput {
		m.Highlight = -1
		if over {
			m.Highlight = terraincore.Pick(scene.Faces, x, y)
		}
	}
	stage.OnClick(func() {
		if acceptInput && !m.ignoreClick && m.dragTravel <= 4 {
			m.keyboard = false
			m.activate(s, terraincore.Pick(scene.Faces, x, y), o)
		}
	})
	for _, key := range []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd} {
		stage.OnShortcut(0, key, func() {
			m.keyboard = true
			if m.Highlight < 0 && m.Fly >= 0 {
				m.Highlight = m.Fly
			}
			if m.Highlight < 0 {
				m.Highlight = 0
				if key == ui.KeyEnd {
					m.Highlight = 23
				}
				return
			}
			day, hour := m.Highlight/24, m.Highlight%24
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
			m.Highlight = day*24 + hour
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
		stage.OnShortcut(0, key, func() {
			m.keyboard = true
			m.activate(s, m.annotationCell(unavailable), o)
		})
	}
	stage.OnShortcut(0, ui.KeyEqual, func() { m.Target.Zoom = min(3, m.Target.Zoom*1.2) })
	stage.OnShortcut(ui.Shift, ui.KeyEqual, func() { m.Target.Zoom = min(3, m.Target.Zoom*1.2) })
	stage.OnShortcut(0, ui.KeyMinus, func() { m.Target.Zoom = max(.7, m.Target.Zoom/1.2) })
	focused := stage.Focused()
	annotations := layoutTerrainAnnotations(c, s, o, scene, m.annotationCell(!acceptInput))
	accent := o.Color
	if accent.A == 0 {
		accent = tok.Status.Neutral.Mark
	}
	radius, light, caption := tok.Radius.Control, tok.Mode == theme.AppearanceLight, tok.Typography.Caption
	floor, shadow, hover := tok.Surface.Subtle, tok.Shadow.Subtle.Color, tok.Selection.SurfaceHover
	baseEdge, subtle, strong, control := tok.Border.Base, tok.Border.Subtle, tok.Border.Strong, tok.Border.Control
	mark, outline, focus, tick := tok.Selection.Mark, tok.Text.Primary, tok.Focus.Ring, tok.Text.Tertiary
	stage.Draw(func(p *ui.Painter, r ui.Rect) {
		style := terrainPaintStyle{
			light: light, accent: accent, floor: floor, shadow: shadow, hover: hover,
			baseEdge: baseEdge, subtle: subtle, strong: strong, control: control,
			mark: mark, outline: outline, focus: focus, tick: tick, caption: caption,
		}
		p.Clip(r, radius, func() { paintTerrain(p, interactivePace, r, s, m, annotations, reduced, unavailable, style) })
	})
	// A native readout needs fresh layout while its cap is rising. Without a
	// readout the wave remains paint-only; hidden/unfocused stages ask for none.
	if acceptInput && (over || focused) && !reduced && c.Now().Sub(m.Started) < terrainWaveDuration {
		c.AnimationFrame()
	}
	stage.Children(func() {
		c.Key("camera-controls")
		ui.Row(c).Absolute().Right(4).Top(4).Gap(2).Children(func() {
			style := button.Style{Size: button.Small, Variant: button.Quiet, Disabled: unavailable, ReduceMotion: reduced}
			button.IconButton(c, i18n.Text(c, "terrainZoomOut", nil), icons.Minus(), style).OnClick(func() { m.Target.Zoom = max(.7, m.Target.Zoom/1.2) })
			button.IconButton(c, i18n.Text(c, "terrainZoomIn", nil), icons.Plus(), style).OnClick(func() { m.Target.Zoom = min(3, m.Target.Zoom*1.2) })
			button.IconButton(c, i18n.Text(c, "terrainReset", nil), icons.RotateCcw(), style).OnClick(func() {
				s.TopView, m.Highlight = false, -1
				m.setSelected(s, "")
				m.setView(false, narrow)
			})
		})
	})
	if annotations.Cell >= 0 {
		stage.Children(func() {
			c.Key("active-day")
			box := annotations.Day
			day := ui.Text(c, s.adopted.days[annotations.Cell/24]).Absolute().Left(box.X).Top(box.Y).Width(box.W).Height(box.H).MaxLines(1).TextAlign(ui.Center).FontSize(tok.Typography.Caption).FontWeight(600).Padding(2, 7).Radius(tok.Radius.Small).PassThrough()
			paintutil.ApplyInverseFloating(tok, day)
			c.Key("active-hour")
			box = annotations.Hour
			hour := ui.Text(c, fmt.Sprintf("%02d:00", annotations.Cell%24)).Absolute().Left(box.X).Top(box.Y).Width(box.W).Height(box.H).MaxLines(1).TextAlign(ui.Center).FontSize(tok.Typography.Caption).FontWeight(600).Padding(2, 7).Radius(tok.Radius.Small).PassThrough()
			paintutil.ApplyInverseFloating(tok, hour)
			c.Key("hour-readout")
			box = annotations.Readout
			readout := ui.Text(c, annotations.label).Role(ui.RoleStatus).Absolute().Left(box.X).Top(box.Y).Width(box.W).Height(box.H).MinWidth(0).MaxLines(2).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Text.Primary).Background(tok.Surface.Overlay).Padding(7, 10).Radius(tok.Radius.Control).Border(1, tok.Border.Floating).PassThrough()
			if !reduced {
				readout.ContentTransition(ui.ContentTransition{Numeric: true, Animation: &ui.Animation{Duration: theme.DurationNormal}})
			}
		})
	}
}

type terrainPaintStyle struct {
	light                             bool
	accent, floor, shadow, hover      ui.Color
	baseEdge, subtle, strong, control ui.Color
	mark, outline, focus, tick        ui.Color
	caption                           float32
}

func paintTerrain(p *ui.Painter, pace motion.FramePace, r ui.Rect, s *ActivityTerrainState, m *terrainMotion, annotations terrainAnnotations, reduced, unavailable bool, style terrainPaintStyle) {
	font := p.Theme().Font
	scene := m.scene(r.W, r.H, p.Now(), reduced || unavailable)
	if p.Accelerated() {
		scene.prepareNative()
	}
	projection := scene.Projection
	activeDay, activeHour := -1, -1
	if annotations.Cell >= 0 {
		activeDay, activeHour = annotations.Cell/24, annotations.Cell%24
	}
	base, accent := style.floor, style.accent
	p.Transform(ui.Translation(r.X, r.Y), 0, 0, func() {
		if p.Accelerated() {
			p.Transform(scene.floor.Then(ui.Translation(0, 4)), 0, 0, func() { p.Fill(terrainLocalRect, style.shadow, 0) })
			p.Transform(scene.floor, 0, 0, func() { p.Fill(terrainLocalRect, base, 0) })
			if activeDay >= 0 {
				p.Transform(scene.rows[activeDay], 0, 0, func() { p.Fill(terrainLocalRect, style.hover, 0) })
				column := terrainnative.Plane(terrainnative.View(projection), 4, float32(activeHour)-12, 0, -3.5, 1, 7)
				p.Transform(column, 0, 0, func() { p.Fill(terrainLocalRect, style.hover, 0) })
			}
		} else {
			// MyGo's software scan converter is faster for flat polygons than
			// inverse-mapping every rectangle pixel. Keep the same geometry.
			floor := terrainFloorPoints(projection, -3.5, 3.5)
			setTerrainPath(&m.scratchPath, floor, 0, 4)
			p.FillPath(&m.scratchPath, style.shadow)
			setTerrainPath(&m.scratchPath, floor, 0, 0)
			p.FillPath(&m.scratchPath, base)
			if activeDay >= 0 {
				row := terrainFloorPoints(projection, float64(activeDay)-3.5, float64(activeDay)-2.5)
				setTerrainPath(&m.scratchPath, row, 0, 0)
				p.FillPath(&m.scratchPath, style.hover)
				x := float64(activeHour) - 12
				column := [4]terrainPoint{projection.Point(terrainVec{X: x, Y: 0, Z: -3.5}), projection.Point(terrainVec{X: x + 1, Y: 0, Z: -3.5}), projection.Point(terrainVec{X: x + 1, Y: 0, Z: 3.5}), projection.Point(terrainVec{X: x, Y: 0, Z: 3.5})}
				setTerrainPath(&m.scratchPath, column, 0, 0)
				p.FillPath(&m.scratchPath, style.hover)
			}
		}
		light := style.light
		for faceIndex, face := range scene.Faces {
			hour := s.adopted.hours[face.Cell]
			value := float32(0)
			if s.summary.Peak.Value > 0 {
				value = float32(hour.Value / s.summary.Peak.Value)
			}
			var fill ui.Color
			if light {
				// Light mode keeps low-value facets separated from the pale floor
				// and shades side faces darker toward Border.Strong instead of
				// washing them lighter toward Surface.Subtle.
				fill = base.Mix(accent, .24+value*.76)
				if value == 0 {
					fill = style.baseEdge
				}
				fill = fill.Mix(style.strong, (1-face.Shade)*.22)
			} else {
				fill = base.Mix(accent, .16+value*.84)
				if value == 0 {
					fill = style.subtle
				}
				fill = fill.Mix(base, (1-face.Shade)*.2)
			}
			selected := hour.ID != "" && s.Selected == hour.ID
			if face.Cell/24 == activeDay || face.Cell%24 == activeHour {
				// Hue distinguishes interaction from the neutral value scale.
				fill = fill.Mix(style.mark, .28)
			}
			if selected {
				fill = fill.Mix(style.mark, .25)
			}
			if unavailable {
				fill = base.Mix(fill, .4)
			}
			if p.Accelerated() {
				p.Transform(scene.planes[faceIndex], 0, 0, func() {
					p.Fill(terrainLocalRect, fill, 0)
				})
			} else {
				setTerrainPath(&m.scratchPath, face.Points, 0, 0)
				p.FillPath(&m.scratchPath, fill)
			}
			if face.Top {
				if (annotations.Cell == face.Cell || selected) && !unavailable {
					setTerrainPath(&m.scratchPath, face.Points, 0, 0)
					outline := style.outline
					if selected || m.keyboard {
						outline = style.focus
					}
					p.StrokePath(&m.scratchPath, 1.4, outline)
				}
				if hour.ID == "" {
					m.scratchPath.Reset()
					m.scratchPath.MoveTo(face.Points[0].X, face.Points[0].Y)
					m.scratchPath.LineTo(face.Points[2].X, face.Points[2].Y)
					slashWidth, slashColor := float32(.7), style.control
					if light {
						slashWidth, slashColor = 1, style.strong
					}
					p.StrokePath(&m.scratchPath, slashWidth, slashColor)
				}
			}
		}
	})
	for _, ticks := range [][]terrainTick{annotations.Days[:], annotations.Hours[:]} {
		for _, tick := range ticks {
			if tick.Text != "" {
				p.RichText(r.X+tick.Box.X, r.Y+tick.Box.Y, 0, ui.Span{Text: tick.Text, Font: font, Size: style.caption, Color: style.tick})
			}
		}
	}
	if !reduced && !unavailable && p.Now().Sub(m.Started) < terrainWaveDuration {
		motion.RequestFrame(p, pace)
	}
}

func terrainSummary(c *ui.Context, s *ActivityTerrainState, o ActivityTerrainOptions, m *terrainMotion, wide, narrow, reduced, unavailable bool) {
	tok := theme.TokensOf(c)
	stats := ui.Column(c).Gap(16).MinWidth(0)
	if wide {
		stats.Width(210).Shrink(0).Padding(8, 0, 0, 20).BorderWidth(0, 0, 0, 1).BorderColor(tok.Border.Hairline)
	} else {
		stats.FillWidth().Padding(16, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline)
	}
	stats.Children(func() {
		totalBlock := func() {
			block := ui.Column(c).MinWidth(0).Gap(6)
			if !wide && !narrow {
				block.Grow(1)
			}
			block.Children(func() {
				amount := s.summary.Total
				key, value := "terrainTotal", terrainValue(o, amount)
				if s.summary.KnownHours < 168 {
					key = "terrainKnownTotal"
				}
				if s.summary.KnownHours == 0 {
					value, amount = "—", math.NaN()
				}
				ui.Text(c, i18n.Text(c, key, nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
				motion.NumericText(c, value, amount, motion.NumericOptions{
					Animation:            &ui.Animation{Duration: 350 * time.Millisecond},
					InheritFontFeatures:  true,
					AnimateFormatChanges: true,
					RollUpOnly:           true,
					ReduceMotion:         reduced || unavailable,
				}).FontSize(26).FontWeight(600).NoWrap().TextColor(tok.Text.Primary)
				ui.Text(c, o.Unit).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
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
				ui.Text(c, i18n.Text(c, "terrainBusiest", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
				ui.Text(c, s.adopted.days[busiest]).FontSize(tok.Typography.Body).FontWeight(500)
				ui.Text(c, terrainValue(o, s.summary.DayTotals[busiest])+" "+o.Unit).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
			})
		}
		peaksBlock := func() {
			ui.Column(c).FillWidth().MaxWidth(260).MinWidth(0).Gap(4).Children(func() {
				ui.Text(c, i18n.Text(c, "terrainPeaks", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary).Margin(4, 0, 4, 0)
				if s.summary.ActiveHours == 0 {
					ui.Text(c, i18n.Text(c, "terrainNoPeak", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
				}
				for _, hour := range s.peaks[:min(len(s.peaks), s.summary.ActiveHours)] {
					on := m.Fly == hour.Day*24+hour.Hour
					c.Key(hour.ID)
					b := ui.ToggleBase(c, &on).FillWidth().Padding(7, 0).Radius(tok.Radius.Control).Disabled(unavailable).Label(terrainHourLabel(s, hour.Day*24+hour.Hour, o)).OnClick(func() { m.keyboard = true; m.activate(s, hour.Day*24+hour.Hour, o) })
					if b.Hovered() || b.Pressed() {
						b.Background(tok.Surface.Hover)
					}
					if on {
						b.TextColor(tok.Selection.Text)
					}
					b.Children(func() {
						ui.Row(c).FillWidth().Gap(theme.SpaceInline).Children(func() {
							ui.Text(c, fmt.Sprintf("%s %02d:00", s.adopted.days[hour.Day], hour.Hour)).FontSize(tok.Typography.Caption).Grow(1).MinWidth(0)
							ui.Text(c, terrainValue(o, hour.Value)).FontSize(tok.Typography.Caption).FontWeight(500).NoWrap()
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
