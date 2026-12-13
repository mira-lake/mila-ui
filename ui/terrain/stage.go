package terrain

import (
	"fmt"
	"math"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (m *terrainMotion) stage(s *ActivityTerrainState, o ActivityTerrainOptions, narrow func() bool, reduced ui.Reader[bool], unavailable func() bool, color func() st.Color, change ui.Reader[int]) {
	c := ui.Current()
	tokens := theme.TokensOf()
	pace := motion.PaceOf(motion.CadenceInteractive)
	height := readers.Live(o.Height, o.HeightFunc)
	stage := ui.ButtonBase().Style(st.Width(st.Fill), st.MinWidth(0), st.Height(func() float32 {
		if h := height(); h > 0 && finite(h) {
			return h
		}
		if narrow() {
			return 280
		}
		return 420
	}), st.Padding(0), st.Radius(func() float32 { return tokens.Get().Radius.Control }), st.Overflow(st.Clip)).Role(ui.RoleGroup).Label(i18n.Text("terrainStage", nil)).Description(i18n.Text("terrainKeys", nil)).Disabled(unavailable)
	size := stage.Size()
	shown := stage.InView(ui.InViewOptions{})
	inherited := ui.NewSignal(false)
	var sampled, queued bool
	ready := func() bool {
		return stage.Valid() && shown.Peek() && !unavailable() && c.WindowActive().Peek() && !sampled
	}
	m.bindInput(stage, s, o, ready, reduced.Peek)
	visible := false
	still := func() bool {
		if shown.Get() {
			visible = true
		}
		return unavailable() || !c.WindowActive().Get() || inherited.Get() || reduced.Get() || visible && !shown.Get()
	}
	wave := ui.NewSignal(struct{}{}).OwnedWrite()
	var next time.Time
	loop := ui.OnFrame(func(f ui.Frame) bool {
		if !ready() || reduced.Peek() {
			return false
		}
		done := f.Now.Sub(m.Started) >= terrainRiseDuration
		if !done && f.Now.Before(next) {
			return true
		}
		wave.Notify()
		return !done
	})
	loop.Stop()
	var springs [6]*ui.Animated
	parts := func(cam terrainCamera) [6]float32 {
		return [6]float32{cam.Yaw, cam.Pitch, cam.Zoom, cam.X, cam.Y, cam.Z}
	}
	for i, v := range parts(m.Target) {
		springs[i] = ui.NewAnimated(v, ui.Animation{Spring: ui.SpringOptions{Duration: 480 * time.Millisecond, Bounce: .08, Precision: .0005}})
	}
	ui.Effect(func() {
		version := s.updates.Get()
		change.Get()
		w := size.Get().Width
		isNarrow := narrow()
		snap := still()
		if !ready() {
			m.cancelDrag()
			if !m.keyboard && m.selected == "" {
				m.Highlight = -1
			}
		}
		reset := !m.Sized && w > 0
		if reset || m.lastTop != version.top {
			m.setView(version.top, isNarrow)
			m.Sized = w > 0
		}
		now := c.Now()
		changed := m.dataRevision != version.revision
		if changed {
			m.render.valid = false
			m.from = m.heights(now, snap)
			for i := range m.To {
				m.To[i] = .045
				if s.summary.Peak.Value > 0 {
					m.To[i] += float32(s.adopted.hours[i].Value/s.summary.Peak.Value) * 8
				}
			}
			next = time.Time{}
			m.Started, m.dataRevision = now, version.revision
		}
		if changed || m.selected != version.selected {
			m.cancelDrag()
			m.syncSelection(s)
			// Project annotations after adopting heights, even if no camera spring moves.
			wave.Notify()
		}
		m.fly.Set(m.Fly)
		if snap {
			m.from, m.Started = m.To, time.Time{}
			loop.Stop()
		} else if shown.Peek() && !m.Started.IsZero() && c.Now().Sub(m.Started) < terrainRiseDuration {
			loop.Start()
		}
		for i, v := range parts(m.Target) {
			if reset || snap || m.pressing && m.dragTravel > 0 {
				springs[i].Jump(v)
			} else {
				springs[i].Set(v)
			}
		}
		stage.Repaint()
	})
	annotations := ui.NewSignal(terrainAnnotations{Cell: -1}).OwnedWrite()
	ui.Effect(func() {
		change.Get()
		wave.Get()
		color()
		tok := tokens.Get()
		z := size.Get()
		snap := still()
		m.Camera = terrainCamera{Yaw: springs[0].Get(), Pitch: max(.3, min(math.Pi/2, springs[1].Get())), Zoom: springs[2].Get(), X: springs[3].Get(), Y: springs[4].Get(), Z: springs[5].Get()}
		if z.Width > 0 && z.Height > 0 {
			scene := m.scene(z.Width, z.Height, c.Now(), snap)
			annotations.Set(m.annotations.layout(tok, s, o, scene, m.annotationCell(unavailable() || inherited.Get())))
		}
		stage.Repaint()
	})
	var controls ui.Element
	stage.Draw(func(p *ui.Painter, r ui.Rect) {
		sampled = p.Disabled()
		if sampled != inherited.Peek() && !queued {
			queued = true
			c.Post(func() {
				queued = false
				if stage.Valid() {
					inherited.Set(sampled)
				}
			})
		}
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		tok := theme.TokensPtrFor(p.Theme())
		style := terrainStyle(tok, p.Theme().Resolve(sampleColor(color)))
		if controls.Valid() && stage.Valid() {
			b, origin := controls.LayoutBounds(), stage.LayoutBounds()
			b.X -= origin.X
			b.Y -= origin.Y
			style.controls = b
		}
		off := sampled || ui.Untrack(unavailable)
		snap := off || !c.WindowActive().Peek() || reduced.Peek()
		if fps := pace.Peek().EffectiveFPS(p.Accelerated()); fps > 0 {
			next = p.Now().Add(time.Duration(float32(time.Second) / max(1, fps)))
		}
		a := annotations.Peek()
		if m.render.Width != r.W || m.render.Height != r.H {
			a = m.annotations.layout(tok, s, o, m.scene(r.W, r.H, p.Now(), snap), m.annotationCell(off))
		}
		p.Clip(r, tok.Radius.Control, func() { paintTerrain(p, r, s, m, a, snap, off, style) })
	})
	stage.Children(func() {
		ui.Row().Ref(&controls).Style(st.Position(st.Absolute), st.InsetEnd(4), st.Top(4), st.Gap(2)).Children(func() {
			style := button.Style{Size: button.Small, Variant: button.Quiet}
			button.IconButton(i18n.Text("terrainZoomOut", nil), icons.Minus(), style).Disabled(unavailable).OnClick(func() {
				if ready() {
					m.Target.Zoom = max(.7, m.Target.Zoom/1.2)
					m.refresh()
				}
			})
			button.IconButton(i18n.Text("terrainZoomIn", nil), icons.Plus(), style).Disabled(unavailable).OnClick(func() {
				if ready() {
					m.Target.Zoom = min(3, m.Target.Zoom*1.2)
					m.refresh()
				}
			})
			button.IconButton(i18n.Text("terrainReset", nil), icons.RotateCcw(), style).Disabled(unavailable).OnClick(func() {
				if ready() {
					s.TopView, m.Highlight = false, -1
					m.setSelected(s, "")
					m.setView(false, narrow())
					m.refresh()
				}
			})
		})
		ui.Show(func() bool { return annotations.Get().Cell >= 0 }, func() {
			place := func(box func(terrainAnnotations) ui.Rect) st.Attr {
				return st.Of(st.Position(st.Absolute), st.Left(0), st.Top(0), st.Width(func() float32 { return box(annotations.Get()).W }), st.Height(func() float32 { return box(annotations.Get()).H }), ui.LivePose(func() st.Transform { b := box(annotations.Get()); return st.Transform{X: b.X, Y: b.Y} }))
			}
			badge := st.Of(st.MaxLines(1), st.TextAlign(st.Center), st.FontWeight(600), st.Padding(2, 7), st.Dynamic(func() st.Attr {
				t := tokens.Get()
				return st.Of(st.FontSize(t.Typography.Caption), st.Radius(t.Radius.Small), paintutil.InverseFloatingStyle(*t))
			}))
			ui.Text(func() string { s.updates.Get(); return s.adopted.days[annotations.Get().Cell/24] }).Style(badge, place(func(a terrainAnnotations) ui.Rect { return a.Day })).PassThrough(true)
			ui.Text(func() string { return fmt.Sprintf("%02d:00", annotations.Get().Cell%24) }).Style(badge, place(func(a terrainAnnotations) ui.Rect { return a.Hour })).PassThrough(true)
			readout := ui.Text(func() string { return annotations.Get().label }).Role(ui.RoleStatus).Style(place(func(a terrainAnnotations) ui.Rect { return a.Readout }), st.MinWidth(0), st.MaxLines(2), st.FontWeight(500), st.Padding(7, 10), st.BorderWidth(1), st.Dynamic(func() st.Attr {
				t := tokens.Get()
				return st.Of(st.FontSize(t.Typography.Caption), st.TextColor(t.Text.Primary), st.Background(t.Surface.Overlay), st.Radius(t.Radius.Control), st.BorderColor(t.Border.Floating))
			})).PassThrough(true)
			if !reduced.Peek() {
				readout.ContentTransition(ui.ContentTransition{Numeric: true, Animation: ui.Animation{Duration: theme.DurationNormal}})
			}
		})
	})
}

func sampleColor(read func() st.Color) (color st.Color) {
	readers.Untrack(func() { color = read() })
	return color
}
