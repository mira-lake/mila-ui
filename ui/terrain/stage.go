package terrain

import (
	"fmt"
	"math"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/terraincore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (m *terrainMotion) stage(s *ActivityTerrainState, o ActivityTerrainOptions, styleCache *terrainStyleCache, narrow, narrowPeek func() bool, reduced, effDisabled ui.Reader[bool], ownUnavailable, unavailablePeek func() bool, change ui.Reader[int]) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()
	pace := motion.PaceOf(motion.CadenceInteractive)
	alive := mount.Alive()
	stage := ui.ButtonBase().Style(st.Width(st.Fill), st.MinWidth(0), st.Height(func() float32 {
		if o.Height > 0 && finite(o.Height) {
			return o.Height
		}
		if narrow() {
			return 280
		}
		return 420
	}), st.Padding(0), paintutil.ControlRadius(tokens), st.Overflow(st.Clip)).
		Role(ui.RoleGroup).
		Label(i18n.Live(c, "terrainStage")).
		Description(i18n.Live(c, "terrainKeys"))
	size := stage.Size()
	var controls ui.Element
	var toolbar ui.Rect
	shown := stage.InView(ui.InViewOptions{})
	ready := func() bool {
		return *alive && stage.Valid() && shown.Peek() && !unavailablePeek() && c.WindowActive().Peek()
	}
	m.bindInput(stage, s, o, ready, reduced)
	mount.DisableOnBlur(stage, ownUnavailable, func() bool {
		return prop.ReadBool(o.Loading) && prop.ReadText(o.Error) == "" && !c.WindowHidden().Get()
	})
	visible := false
	still := func() bool {
		if shown.Get() {
			visible = true
		}
		return effDisabled.Get() || ownUnavailable() || !c.WindowActive().Get() || reduced.Get() || visible && !shown.Get()
	}
	rtl := mount.WatchRTL(c, stage)
	wave := ui.NewSignal(uint64(0)).OwnedWrite()
	var (
		accelerated bool
		pacer       *mount.FramePacer
	)
	pacer = mount.NewFrameWake(c, func() {
		if !*alive || !ready() || reduced.Peek() {
			return
		}
		wave.Set(wave.Peek() + 1)
		if !m.Started.IsZero() {
			if rem := terrainRiseDuration - c.Now().Sub(m.Started); rem > 0 {
				pacer.Schedule(pace.Peek(), accelerated, rem)
			}
		}
	})
	var springs [6]*ui.Animated
	parts := func(cam terrainCamera) [6]float32 {
		return [6]float32{cam.Yaw, cam.Pitch, cam.Zoom, cam.X, cam.Y, cam.Z}
	}
	for i, v := range parts(m.Target) {
		springs[i] = ui.NewAnimated(v, ui.Animation{Spring: ui.SpringOptions{Duration: 480 * time.Millisecond, Bounce: .08, Precision: .0005}})
	}
	ui.Effect(func() {
		rev := s.revSig.Get()
		sel := s.selSig.Get()
		top := s.topSig.Get()
		change.Get()
		sz := size.Get()
		w := sz.Width
		if m.pressing && (w != m.render.Width || sz.Height != m.render.Height) {
			m.cancelDrag()
		}
		isNarrow := narrow()
		snap := still()
		p := pace.Get()
		if !ready() {
			m.pointerKnown, m.hovering = false, false
			m.cancelDrag()
			if !m.keyboard && m.selected == "" {
				m.Highlight = -1
			}
		}
		reset := !m.Sized && w > 0
		if reset || m.lastTop != top {
			m.setView(top, isNarrow)
			m.Sized = w > 0
		}
		now := c.Now()
		changed := m.dataRevision != rev
		if changed {
			m.render.valid = false
			m.from = m.heights(now, snap)
			for i := range m.To {
				m.To[i] = .045
				if s.summary.Peak.Value > 0 {
					m.To[i] += float32(s.adopted.hours[i].Value/s.summary.Peak.Value) * 8
				}
			}
			m.Started, m.dataRevision = now, rev
		}
		if changed || m.selected != sel {
			m.cancelDrag()
			m.syncSelection(s)
			// Project annotations after adopting heights, even if no camera spring moves.
			wave.Set(wave.Peek() + 1)
		}
		if m.keyboard && m.Highlight >= 0 {
			m.cursorID = s.adopted.hours[m.Highlight].ID
		}
		m.fly.Set(m.Fly)
		if snap {
			m.from, m.Started = m.To, time.Time{}
			pacer.Cancel()
		} else if shown.Peek() && !m.Started.IsZero() {
			if rem := terrainRiseDuration - c.Now().Sub(m.Started); rem > 0 {
				pacer.Schedule(p, accelerated, rem)
			} else {
				pacer.Cancel()
			}
		}
		for i, v := range parts(m.Target) {
			if reset || snap || m.pressing && m.dragTravel > dragThreshold {
				springs[i].Jump(v)
			} else {
				springs[i].Set(v)
			}
		}
		if stage.Valid() {
			stage.Repaint()
		}
	})
	m.currentAnn = terrainAnnotations{Cell: -1}
	hasAnn := ui.NewSignal(false).OwnedWrite()
	annRev := ui.NewSignal(uint64(0)).OwnedWrite()
	var sampledUnit string
	// The control row follows the inherited writing direction.
	ui.AfterFrame(func() {
		if !controls.Valid() || !stage.Valid() {
			return
		}
		b, origin := controls.LayoutBounds(), stage.LayoutBounds()
		b.X -= origin.X
		b.Y -= origin.Y
		if b != toolbar {
			toolbar = b
			wave.Set(wave.Peek() + 1)
		}
	})
	ui.Effect(func() {
		change.Get()
		wave.Get()
		unit := prop.ReadText(o.Unit)
		sampledUnit = unit
		_ = c.Locale()
		_ = rtl.Get()
		tok := tokens.Get()
		z := size.Get()
		snap := still()
		m.Camera = terrainCamera{Yaw: springs[0].Get(), Pitch: max(.3, min(math.Pi/2, springs[1].Get())), Zoom: springs[2].Get(), X: springs[3].Get(), Y: springs[4].Get(), Z: springs[5].Get()}
		if z.Width > 0 && z.Height > 0 {
			now := c.Now()
			scene := m.scene(z.Width, z.Height, now, snap)
			if m.hovering && m.pointerKnown && !m.keyboard && !m.pressing {
				x, y, w, h, ok := paintutil.LocalPoint(stage, m.pointerX, m.pointerY)
				if ok && paintutil.Inside(x, y, w, h) {
					m.Highlight = terraincore.Pick(scene.Faces, x, y)
				} else {
					m.Highlight = -1
				}
			}
			next := m.annotations.layout(c, tok, s, o, scene, m.annotationCell(effDisabled.Get() || ownUnavailable()), unit, toolbar)
			if next != m.currentAnn {
				m.currentAnn = next
				hasAnn.Set(next.Cell >= 0)
				annRev.Set(annRev.Peek() + 1)
			}
			if !snap && shown.Peek() && !m.Started.IsZero() {
				pacer.Cancel()
				if rem := terrainRiseDuration - now.Sub(m.Started); rem > 0 {
					pacer.Schedule(pace.Peek(), accelerated, rem)
				}
			}
		}
		if stage.Valid() {
			stage.Repaint()
		}
	})
	ui.OnCleanup(func() {
		controls = ui.Element{}
		m.tickCache = terrainTickCache{}
		m.annotations = terrainAnnotationCache{}
		m.currentAnn = terrainAnnotations{Cell: -1}
		m.render.valid = false
		m.Sized = false
		m.cancelDrag()
		m.pointerKnown, m.hovering = false, false
		m.returnToWeek()
		m.Highlight = -1
		m.selected, m.cursorID = "", ""
		m.from = [168]float32{}
		m.To = [168]float32{}
	})
	stage.Draw(func(p *ui.Painter, r ui.Rect) {
		accelerated = p.Accelerated()
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		style := styleCache.forPainter(p, tokens.Peek())
		if controls.Valid() && stage.Valid() {
			b, origin := controls.LayoutBounds(), stage.LayoutBounds()
			b.X -= origin.X
			b.Y -= origin.Y
			style.controls = b
		}
		off := p.Disabled() || unavailablePeek()
		snap := off || !c.WindowActive().Peek() || reduced.Peek()
		a := m.currentAnn
		if m.render.Width != r.W || m.render.Height != r.H {
			tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
			a = m.annotations.layout(c, tok, s, o, m.scene(r.W, r.H, p.Now(), snap), m.annotationCell(off), sampledUnit, style.controls)
		}
		p.Clip(r, style.controlRadius, func() { paintTerrain(c, p, r, s, m, a, snap, off, rtl.Peek(), style) })
	})
	stage.Children(func() {
		ui.Row().Ref(&controls).Style(st.Position(st.Absolute), st.InsetEnd(4), st.Top(4), st.Gap(2)).Children(func() {
			btnStyle := button.Style{Size: button.Small, Variant: button.Quiet}
			button.IconButton(i18n.Live(c, "terrainZoomOut"), icons.Minus(), btnStyle).Disabled(ownUnavailable).OnClick(func() {
				if ready() {
					m.Target.Zoom = max(.7, m.Target.Zoom/1.2)
					m.refresh()
				}
			})
			button.IconButton(i18n.Live(c, "terrainZoomIn"), icons.Plus(), btnStyle).Disabled(ownUnavailable).OnClick(func() {
				if ready() {
					m.Target.Zoom = min(3, m.Target.Zoom*1.2)
					m.refresh()
				}
			})
			button.IconButton(i18n.Live(c, "terrainReset"), icons.RotateCcw(), btnStyle).Disabled(ownUnavailable).OnClick(func() {
				if ready() {
					s.TopView, m.Highlight = m.initialTop, -1
					m.setSelected(s, "")
					m.setView(m.initialTop, narrowPeek())
					m.refresh()
				}
			})
		})
		ui.Show(hasAnn, func() {
			place := func(box func(terrainAnnotations) ui.Rect) st.Attr {
				return st.Of(
					st.Position(st.Absolute),
					st.Left(0),
					st.Top(0),
					st.Width(func() float32 { annRev.Get(); return box(m.currentAnn).W }),
					st.Height(func() float32 { annRev.Get(); return box(m.currentAnn).H }),
					ui.LivePose(func() st.Transform { annRev.Get(); b := box(m.currentAnn); return st.Transform{X: b.X, Y: b.Y} }),
				)
			}
			badge := st.Of(st.MaxLines(1), st.TextAlign(st.Center), st.FontWeight(600), st.Padding(2, 7), theme.Style(func(t *theme.Tokens) st.Attr {
				return st.Of(st.FontSize(t.Typography.Caption), st.Radius(t.Radius.Small), paintutil.InverseFloatingStyle(*t))
			}))
			ui.Text(func() string {
				s.revSig.Get()
				annRev.Get()
				if m.currentAnn.Cell < 0 {
					return ""
				}
				return s.adopted.days[m.currentAnn.Cell/24]
			}).Style(badge, place(func(a terrainAnnotations) ui.Rect { return a.Day })).PassThrough(true)
			ui.Text(func() string {
				annRev.Get()
				if m.currentAnn.Cell < 0 {
					return ""
				}
				return fmt.Sprintf("%02d:00", m.currentAnn.Cell%24)
			}).Style(badge, place(func(a terrainAnnotations) ui.Rect { return a.Hour })).PassThrough(true)
			mount.KeyedBool(reduced.Get, func(red bool) {
				readout := ui.Text(func() string { annRev.Get(); return m.currentAnn.label }).Role(ui.RoleStatus).Style(
					place(func(a terrainAnnotations) ui.Rect { return a.Readout }),
					st.MinWidth(0),
					st.MaxLines(2),
					st.FontWeight(500),
					st.Padding(7, 10),
					st.BorderWidth(1),
					theme.Style(func(t *theme.Tokens) st.Attr {
						return st.Of(st.FontSize(t.Typography.Caption), st.TextColor(t.Text.Primary), st.Background(t.Surface.Overlay), st.Radius(t.Radius.Control), st.BorderColor(t.Border.Floating))
					}),
				).PassThrough(true)
				if !red {
					readout.ContentTransition(ui.ContentTransition{Numeric: true, Animation: ui.Animation{Duration: theme.DurationNormal}})
				}
			})
		})
	})
	return stage
}

func readColor(read func() st.Color) st.Color {
	if read == nil {
		return st.Color{}
	}
	return read()
}
