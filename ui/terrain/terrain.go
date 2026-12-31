package terrain

import (
	"fmt"
	"math"
	"strings"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/terraincore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ActivityTerrainOptions configures the native seven-by-24-hour terrain.
// Unit and Error are reactive text props. Heights and camera affect presentation.
// OnSelect receives the exact adopted hour. Loading and errors retain the last data.
// Chain Element.Label and Element.Disabled on the returned element for root
// accessibility labeling and interactive disabling.
type ActivityTerrainOptions struct {
	// Unit appends a measurement unit to summary readouts, peaks, and hour annotations.
	Unit prop.Text
	// Error reports a host error message while keeping the last adopted snapshot visible.
	Error prop.Text
	// Loading indicates an in-flight refresh while retaining the last adopted snapshot.
	Loading prop.Bool
	// Color optionally returns an accent color that tints the terrain value scale and legend; nil or zero uses the neutral status mark.
	Color func() mygostyle.Color
	// Height sets the terrain stage height in DIPs; zero selects a responsive 280/420-DIP stage.
	Height float32
	// ShowSummary displays the known-hours summary and top-peaks panel alongside or below the stage when true.
	ShowSummary bool
	// FormatValue formats numeric values in summaries, peaks, and hour readouts; nil uses the default formatter.
	FormatValue func(float64) string
	// OnSelect is invoked with the exact adopted TerrainHour when a known hour column or peak button is activated.
	OnSelect func(TerrainHour)
	// LeadingControls composes host metric choices before the view switch.
	LeadingControls func()
}

type terrainMotion struct {
	annotations        terrainAnnotationCache
	currentAnn         terrainAnnotations
	refresh            func()
	fly                *ui.Signal[int]
	dataRevision       uint64
	selected           string
	Started            time.Time
	from, To           [168]float32
	render             terrainSceneCache
	Target, Camera     terrainCamera
	Highlight, Fly     int
	anchor             int // The hour under the camera can outlive the flight indicator.
	viewMode           string
	initialTop         bool
	lastTop            bool
	Sized              bool
	pressing, keyboard bool

	dragX, dragY           float32
	dragTravel             float32
	pointerX, pointerY     float32
	pointerKnown, hovering bool
	localX, localY         float32
	cursorID               string
	cursorDays             [7]string
	scratchPath            ui.Path
	tickCache              terrainTickCache
}

func (m *terrainMotion) cancelDrag() {
	m.pressing = false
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
	m.cancelDrag()
	m.Target = terrainDefaultCamera(narrow)
	if top {
		m.Target.Yaw, m.Target.Pitch = 0, math.Pi/2
	}
	m.Fly, m.anchor, m.lastTop = -1, -1, top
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
	m.Fly, m.anchor = -1, -1
	m.Target.X, m.Target.Y, m.Target.Z, m.Target.Zoom = 0, 0, 0, 1
}

func (m *terrainMotion) setSelected(s *ActivityTerrainState, id string) {
	s.Selected, m.selected = id, id
}

func (m *terrainMotion) syncSelection(s *ActivityTerrainState) {
	// A flight belongs to one snapshot. Keep the camera on a refreshed
	// measurement, but leave the old position if its hour moved or vanished.
	if s.Selected != m.selected || m.anchor >= 0 && s.adopted.hours[m.anchor].ID != m.selected {
		m.returnToWeek()
	} else {
		m.Fly = -1
		if m.anchor >= 0 {
			m.keepAnchorVisible()
		}
	}
	// A data refresh keeps keyboard inspection on the same original hour,
	// even if it has moved. Unknown slots only have a coordinate.
	id := s.Selected
	if m.selected != id {
		m.hovering = false
	} else if m.keyboard && m.Highlight >= 0 {
		id = m.cursorID
		if id == "" {
			if m.cursorDays != s.adopted.days {
				m.Highlight = -1
			}
			return
		}
		if s.adopted.hours[m.Highlight].ID == id {
			return
		}
	}
	m.selected, m.Highlight = s.Selected, -1
	if id != "" {
		for i, hour := range s.adopted.hours {
			if hour.ID == id {
				m.Highlight = i
				break
			}
		}
	}
}

// The new height range also changes the scale of the entire scene. Only
// correct a focus that would leave the stage, preserving orbit and zoom.
func (m *terrainMotion) keepAnchorVisible() {
	w, h := m.render.Width, m.render.Height
	if w <= 0 || h <= 0 {
		return
	}
	p := terraincore.NewProjection(m.Target, w, h)
	if p.CosP < 1e-4 || p.Fit <= 0 {
		return
	}
	p.FitHeights(&m.To)
	top := terrainVec{X: float64(m.Target.X), Y: float64(m.To[m.anchor]), Z: float64(m.Target.Z)}
	y := p.Point(top).Y
	if y < 0 || y > h {
		// At the target X/Z, one vertical unit projects to Fit*cos(pitch)
		// near the focal plane. Move the cap back toward the middle.
		m.Target.Y += (h/2 - y) / (p.Fit * float32(p.CosP))
	}
}

func (m *terrainMotion) heights(now time.Time, reduced bool) [168]float32 {
	// Use the adopted heights exactly once the rise ends. Reconstructing the
	// endpoint from the previous week can leave rounding errors in the faces.
	if reduced || now.Sub(m.Started) >= terrainRiseDuration {
		return m.To
	}
	var result [168]float32
	for i := range result {
		progress := terrainRise(now, m.Started, i)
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

func terrainQuantityText(value, unit string) string {
	if strings.TrimSpace(unit) == "" {
		return value
	}
	return value + " " + unit
}

func terrainHourLabel(s *ActivityTerrainState, cell int, o ActivityTerrainOptions, unit string) string {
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
	return fmt.Sprintf("%s %02d:00 · %s", s.adopted.days[day], hour, terrainQuantityText(value, unit))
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
		// The top margin clears the toolbar on either side.
		return left >= sideMargin && right <= stageW-sideMargin && top >= topMargin && bottom <= stageH-bottomMargin, top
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
	m.hovering = false
	m.Highlight, m.cursorID = cell, hour.ID
	if m.Fly == cell {
		m.returnToWeek()
		return
	}
	m.Fly, m.anchor = cell, cell
	m.setSelected(s, hour.ID)
	m.Target = terrainFocusCamera(m.Target, cell, &m.To, m.render.Width, m.render.Height)
	if o.OnSelect != nil {
		o.OnSelect(hour)
	}
}

// ActivityTerrain draws the adopted week and supports keyboard and pointer
// inspection, orbit, zoom and hour selection. A nil state yields no element.
func ActivityTerrain(s *ActivityTerrainState, o ActivityTerrainOptions) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	s.ensureSignals()
	c := ui.Current()
	tokens := theme.TokensOf()
	reduced := motion.Reduced()
	root := ui.Column().
		Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(theme.SpaceControl)).
		Role(ui.RoleGroup)
	if o.Loading != nil {
		root.Busy(o.Loading)
	}
	effDisabled := paintutil.EffectiveDisabled(root)
	width := root.Size()
	narrow := ui.NewMemo(func() bool { w := width.Get().Width; return w > 0 && w < 560 })
	narrowPeek := func() bool { w := width.Peek().Width; return w > 0 && w < 560 }
	wide := ui.NewMemo(func() bool { return o.ShowSummary && width.Get().Width >= 880 })
	hasData := s.hasSig
	coverage := ui.NewMemo(func() int { s.revSig.Get(); return s.summary.KnownHours })
	ownUnavailable := func() bool {
		return prop.ReadBool(o.Loading) || prop.ReadText(o.Error) != "" || !hasData.Get() || c.WindowHidden().Get()
	}
	unavailablePeek := func() bool {
		return effDisabled.Peek() || readers.PeekBool(o.Loading) || readers.PeekText(o.Error) != "" || !hasData.Peek() || c.WindowHidden().Peek()
	}
	m := &terrainMotion{
		initialTop: s.TopView,
		Highlight:  -1,
		fly:        ui.NewSignal(-1).OwnedWrite(),
		render:     terrainSceneCache{Faces: make([]terrainFace, 0, 504)},
	}
	m.setView(m.initialTop, false)
	m.Camera = m.Target
	mode := ui.NewSignal(m.viewMode).OwnedWrite()
	readers.WatchBool(s.topSig.Get, func(top, _ bool) {
		if top {
			mode.Set("top")
		} else {
			mode.Set("perspective")
		}
	})
	change := ui.NewSignal(0).OwnedWrite()
	m.refresh = func() {
		if !root.Valid() {
			return
		}
		s.publish()
		mode.Set(m.viewMode)
		m.fly.Set(m.Fly)
		change.Set(change.Peek() + 1)
	}
	var escape mount.EscapePress
	root.OnKey(func(key ui.KeyEvent) bool {
		if key.Key != ui.KeyEscape || key.Mods != 0 || unavailablePeek() {
			return false
		}
		switch {
		case m.Fly >= 0 || m.Target.Zoom != 1 || m.Target.X != 0 || m.Target.Z != 0:
			if m.hovering {
				m.Highlight = -1
			}
			m.keyboard = true
			m.returnToWeek()
		case m.Highlight >= 0 || s.Selected != "":
			m.keyboard = true
			m.Highlight = -1
			m.setSelected(s, "")
		case !m.pressing:
			return false
		}
		escape.Take()
		m.cancelDrag()
		m.hovering = false
		m.refresh()
		return true
	})
	escape.Bind(root)
	root.Children(func() {
		ui.Row().Style(mygostyle.Wrap(true), mygostyle.Gap(theme.SpaceInline), mygostyle.Align(mygostyle.Center)).Children(func() {
			if o.LeadingControls != nil {
				o.LeadingControls()
			}
			ui.Box().Style(mygostyle.Grow(1))
			segmented.Segmented(mode, func() []segmented.SegmentOption {
				loc := i18n.ResolveLocaleIn(c)
				return []segmented.SegmentOption{
					{ID: "perspective", Label: i18n.TextFor(loc, "terrainPerspective", nil)},
					{ID: "top", Label: i18n.TextFor(loc, "terrainTop", nil)},
				}
			}, segmented.Options{Label: i18n.Live(c, "terrainView"), Size: button.Small, OnChange: func(id string) {
				if unavailablePeek() {
					return
				}
				s.TopView = id == "top"
				m.setView(s.TopView, narrowPeek())
				m.refresh()
			}}).Disabled(ownUnavailable)
		})
		if o.Loading != nil {
			ui.Show(o.Loading, func() {
				ui.Text(i18n.Live(c, "terrainLoading")).Style(paintutil.Caption(tokens))
			})
		}
		mount.OptionalText(o.Error, paintutil.DangerCaption(tokens))
		ui.Show(func() bool { return !hasData.Get() }, func() {
			ui.Text(i18n.Live(c, "terrainEmpty")).Style(paintutil.BodySize(tokens), paintutil.TertiaryText(tokens), mygostyle.Padding(theme.SpaceSection, 0))
		})
		ui.Show(hasData, func() {
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(24), mygostyle.Align(mygostyle.Stretch), mygostyle.Dynamic(func() mygostyle.Attr {
				if wide.Get() {
					return mygostyle.Direction(mygostyle.Horizontal)
				}
				return mygostyle.Direction(mygostyle.Vertical)
			})).Children(func() {
				ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(theme.SpaceInline), mygostyle.Dynamic(func() mygostyle.Attr {
					if wide.Get() {
						return mygostyle.Width(mygostyle.Auto)
					}
					return mygostyle.Width(mygostyle.Fill)
				})).Children(func() {
					styleCache := &terrainStyleCache{}
					var swatches [6]ui.Element
					stageEl := m.stage(s, o, styleCache, narrow.Get, narrowPeek, reduced, effDisabled, ownUnavailable, unavailablePeek, change)
					mountTerrainLegend(c, tokens, styleCache, &swatches, coverage)
					var styleInit bool
					ui.Effect(func() {
						tok := tokens.Get()
						raw := readColor(o.Color)
						changed := styleCache.update(tok, raw)
						if !styleInit {
							styleInit = true
							return
						}
						if !changed {
							return
						}
						if stageEl.Valid() {
							stageEl.Repaint()
						}
						for i := range swatches {
							if swatches[i].Valid() {
								swatches[i].Repaint()
							}
						}
					})
					ui.OnCleanup(func() {
						stageEl = ui.Element{}
						swatches = [6]ui.Element{}
					})
				})
				if o.ShowSummary {
					summaryMode := ui.NewMemo(func() uint8 {
						var mode uint8
						if wide.Get() {
							mode |= 1
						}
						if narrow.Get() {
							mode |= 2
						}
						return mode
					})
					ui.DynamicOn(summaryMode.Get, func(mode uint8) {
						terrainSummary(s, o, m, mode&1 != 0, mode&2 != 0, ownUnavailable, unavailablePeek, s.revSig)
					})
				}
			})
		})
	})
	return root
}

func mountTerrainLegend(c *ui.Context, tokens ui.Reader[*theme.Tokens], styleCache *terrainStyleCache, swatches *[6]ui.Element, coverage ui.Reader[int]) {
	const levels = 5
	ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Wrap(true), mygostyle.Gap(theme.SpaceInline), mygostyle.Align(mygostyle.Center)).Children(func() {
		ui.Text(i18n.Live(c, "terrainLess")).Style(paintutil.Caption(tokens))
		for level := range levels {
			sw := ui.Box().Style(mygostyle.Width(9), mygostyle.Height(9))
			swatches[level] = sw
			lvl := level
			sw.Draw(func(p *ui.Painter, r ui.Rect) {
				style := styleCache.forPainter(p, tokens.Peek())
				p.Fill(r, style.scale.Level(lvl), style.microRadius)
				if lvl == 0 && style.scale.LegendZeroBorder.A > 0 {
					p.Border(r, style.scale.LegendZeroBorder, theme.BorderWidthBase, style.microRadius)
				}
			})
		}
		ui.Text(i18n.Live(c, "terrainMore")).Style(paintutil.Caption(tokens))
		ui.Box().Style(mygostyle.Grow(1))
		ui.Show(func() bool { return coverage.Get() < 168 }, func() {
			ui.Row().Style(mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Gap(theme.SpaceMicro)).Children(func() {
				sample := ui.Box().Style(mygostyle.Width(9), mygostyle.Height(9), mygostyle.NoShrink(true)).AccessHidden(true)
				swatches[levels] = sample
				var path ui.Path
				sample.Draw(func(p *ui.Painter, r ui.Rect) {
					style := styleCache.forPainter(p, tokens.Peek())
					p.Fill(r, style.scale.EmptyFacet, style.microRadius)
					style.drawMissingStroke(p, &path, r.X+1, r.Y+1, r.X+r.W-1, r.Y+r.H-1)
				})
				ui.Text(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "terrainCoverage", map[string]any{"count": coverage.Get()})
				}).Style(paintutil.Caption(tokens), mygostyle.MinWidth(0))
			})
		})
	})
	ui.Text(i18n.Live(c, "terrainHint")).Style(paintutil.Caption(tokens), mygostyle.LineHeight(1.5))
}
