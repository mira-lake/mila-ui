package diffviewer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Only the native bar is positioned against the new side. A preview
// supplies a separate slot to isolate the current renderer's contents.
func (v *viewer) findBar(bar, slot ui.Element, f *editor.FindBar) {
	refocus := bar != slot && ui.Untrack(bar.FocusWithin)
	v.panel(slot, "codeBlockFind", func() {
		if bar != slot {
			slot.Style(s.Width(s.Fill), s.MinWidth(0))
		}
		// The native editor applies read-only changes during placement, after
		// config observers run. Rebuild only once its permission has changed.
		canReplace := f.CanReplace()
		strip := codechrome.DiffFindBar(f, func() bool { return !v.config.Get().fit }, refocus)
		refocus = false
		p := &v.panels
		p.stripID = strip.ID()
		permissionChanged := func() bool {
			return strip.Valid() && p.stripID == strip.ID() && mounted[v.d] == v && canReplace != f.CanReplace()
		}
		ui.AfterFrame(func() {
			if !permissionChanged() {
				return
			}
			// Let the native replacement row return focus to the query first.
			v.c.Post(func() {
				if !permissionChanged() {
					return
				}
				refocus = bar.FocusWithin()
				p.epoch.Set(p.epoch.Peek() + 1)
				bar.Relayout()
				v.d.Refresh()
			})
		})
		v.keepFindLine(strip, f)
		stage, size := v.stage.Size(), strip.Size()
		// The native bar outlives its contents. Release the attachment
		// when the editor or a host renderer takes placement back.
		reset := func() {
			bar.BaseStyle().Style(s.Width(s.Auto), s.Margin(0), s.MaxWidth(s.Auto))
			p.findInset.Set(0)
		}
		type layout struct {
			fit           bool
			width, height float32
		}
		readers.WatchFunc(func() layout {
			if v.config.Get().fit {
				return layout{fit: true}
			}
			w := stage.Get().Width
			if w <= 0 {
				w = v.stage.LayoutBounds().W
			}
			return layout{width: w, height: size.Get().Height}
		}, func(next, prev layout) {
			if p.stripID != strip.ID() || mounted[v.d] != v {
				return
			}
			if next.fit {
				reset()
				bar.Style(s.MaxWidth(500), s.Margin(0, 6))
				return
			}
			if w := next.width; w > 0 && (w != prev.width || prev.fit) {
				bar.BaseStyle(s.Attach(s.AnchorTopRight, s.AnchorBottomRight)).
					Style(s.Width(w), s.Margin(0), s.MaxWidth(s.Auto))
				if prev.width > 0 {
					v.d.Refresh()
				}
			}
			h := next.height
			if h == 0 {
				h = theme.ControlHeightSmall + 2*theme.SpaceMicro + theme.BorderWidthBase
			}
			p.findInset.Set(h)
		}, func(a, b layout) bool { return a == b })
		ui.OnCleanup(func() {
			if p.stripID == strip.ID() {
				p.stripID = 0
				reset()
			}
		})
	})
}

// codeViewport gives controls and paint overlays the same bounds as the
// native panes, below any docked find controls.
func (v *viewer) codeViewport(r ui.Rect) ui.Rect {
	inset := v.panels.findInset.Peek()
	r.Y += inset
	r.H = max(0, r.H-inset)
	return r
}
