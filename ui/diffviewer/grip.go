package diffviewer

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// The native editor centers its one-DIP divider inside the connector band.
func (v *viewer) splitGap() float32 {
	if v.d.Connectors && v.d.Layout == editor.DiffSplit {
		return 56
	}
	return 1
}

func (v *viewer) splitMinBase(width float32) float32 {
	m := float32(40)
	if v.d.SideMin > m {
		if math.IsInf(float64(v.d.SideMin), 1) {
			return width
		}
		m = v.d.SideMin
	}
	return m
}

func (v *viewer) splitPaneLayout(rX, width, gutter, char, percent, trackWidth float32, unified bool) diffviewercore.PaneLayout {
	d := v.d
	track := diffviewercore.TrackWidth(d.NoScrollbars, d.FitContent, trackWidth)
	return diffviewercore.ComputePaneLayout(rX, width, gutter, char, percent, v.splitMinBase(width), track, v.splitGap(), unified, d.Indicators == editor.DiffClassic)
}

func (v *viewer) splitPanes(width, char, percent, trackWidth float32) diffviewercore.PaneLayout {
	gutter := v.gutterWidth(char, v.panelLineHeight())
	return v.splitPaneLayout(0, width, gutter, char, percent, trackWidth, false)
}

// Both the grip and file notes are siblings of the native placer. Its
// relayout alone does not refresh either sibling. Renderer-only preview
// revisions leave the pane geometry intact.
func (v *viewer) watchSplitLayout(refresh func()) {
	type geometry struct {
		config, appearance uint64
		digits             int
		inset              float32
	}
	readers.WatchChange(func() any {
		ob := v.observed.Get()
		return geometry{
			config:     v.config.Get().layoutGen,
			appearance: v.app.Get().gen,
			digits:     diffviewercore.GutterDigits(max(ob.old.LineCount(), ob.new.LineCount(), v.patchLine.Get())),
			inset:      v.panels.findInset.Get(),
		}
	}, refresh)
}

// The native divider owns the line and its keyboard tab stop. Its grip
// uses window distances and accepts every button. Intercept auxiliary
// presses, transformed drags, and drags while empty-side file notes need
// same-frame alignment.
func (v *viewer) guardGrip(input ui.Element, auxiliary *bool) ui.Element {
	d := v.d
	var limit, room float32
	var anchor ui.Point
	var start, last float32
	var active bool
	var revision uint64
	hidden := ui.NewSignal(true)
	leftWidth := func() float32 {
		if !(d.SplitPercent > 0) {
			return room / 2
		}
		return min(room-limit, max(limit, room*d.SplitPercent/100))
	}
	grip := ui.Box().Style(s.Position(s.Absolute), s.Insets(0), s.Cursor(s.CursorResizeEW)).
		Role(ui.RoleSplitter).Label(label("splitDivider")).
		AccessHidden(hidden.Get).
		TabStop(false).FocusRing(false).DimDisabled(false).KeepFocus()
	grip.OnFocus(func(in bool) {
		hidden.Set(!in)
		grip.Repaint()
	})
	v.watchSplitLayout(grip.Repaint)
	grip.Draw(func(p *ui.Painter, r ui.Rect) {
		if !input.Valid() {
			return
		}
		width := input.LayoutBounds().W
		room = max(0, width-v.splitGap())
		char := codechrome.MeasureCharWidth(p, codechrome.EditorFont(d.Font))
		limit = v.splitPanes(width, char, 100, p.Theme().ScrollbarStyle.TrackWidth).NewW
		if active || !hidden.Peek() {
			vp := v.codeViewport(ui.Rect{X: r.X, Y: r.Y, W: width, H: input.LayoutBounds().H})
			if vp.H > 0 {
				p.Fill(ui.Rect{X: vp.X + leftWidth() + (v.splitGap()-1)/2, Y: vp.Y, W: 1, H: vp.H}, p.Theme().Accent, 0)
			}
		}
	})
	grip.HitTest(func(x, y float32, r ui.Rect) bool {
		left := leftWidth() + (v.splitGap()-1)/2
		r.H = input.LayoutBounds().H
		r = v.codeViewport(r)
		if x-r.X < left-2.5 || x-r.X > left+3.5 || y < r.Y || y > r.Y+r.H {
			return false
		}
		x0, y0 := input.LocalToWindow(0, 0)
		x1, y1 := input.LocalToWindow(1, 0)
		return *auxiliary || v.notes.Valid() || x1-x0 != 1 || y1 != y0
	})
	cancel := func() {
		if active {
			active = false
			grip.Repaint()
		}
	}
	grip.OnPressOutside(cancel)
	ui.Watch(v.panels.blocked.Get, func(blocked, _ bool) {
		if blocked {
			cancel()
		}
	})
	move := func(next float32) {
		next = min(room-limit, max(limit, next))
		if next != leftWidth() {
			last = 100 * next / room
			d.SplitPercent = last
			grip.Repaint()
			input.Relayout()
			if v.notes.Valid() {
				v.notes.Relayout()
			}
		}
	}
	// Keep keyboard arrow resizing active even if empty-side notes disappear
	// while the grip still holds focus from a prior drag.
	grip.OnKey(func(ev ui.KeyEvent) bool {
		if !v.live() || room <= 2*limit || ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyLeft:
			move(leftWidth() - 10)
		case ui.KeyRight:
			move(leftWidth() + 10)
		default:
			return false
		}
		return true
	})
	grip.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 || !v.live() || room <= 2*limit {
			cancel()
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			if v.notes.Valid() {
				grip.Focus(ui.FocusOptions{PreventScroll: true})
			}
			anchor, start, last = ev.Window, leftWidth(), d.SplitPercent
			revision = v.config.Peek().revision
			active = true
			grip.Repaint()
		case ui.PointerMove, ui.PointerRelease:
			if !active || math.Float32bits(last) != math.Float32bits(d.SplitPercent) || revision != v.config.Peek().revision {
				cancel()
				return
			}
			x0, _, ok0 := input.WindowToLocal(anchor.X, anchor.Y)
			x, _, ok := input.WindowToLocal(ev.Window.X, ev.Window.Y)
			if !ok || !ok0 {
				cancel()
				return
			}
			move(start + (x - x0))
			if ev.Kind == ui.PointerRelease {
				cancel()
			}
		case ui.PointerCancel:
			cancel()
		}
	})
	return grip
}
