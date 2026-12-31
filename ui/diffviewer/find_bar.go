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
	// Background comparison can finish between press and release. A host edit
	// can also precede the frame that publishes its version to the viewer.
	bindReplace := func(b ui.Element, run func()) {
		type target struct {
			old, new                         *editor.Buffer
			oldVersion, newVersion, revision uint64
		}
		allow := allowAction(b, v.dis, func() any {
			d := v.d
			return target{d.Old, d.New, d.Old.Version(), d.New.Version(), v.revisionPeek()}
		})
		b.OnClick(func() {
			if allow() && v.live() {
				run()
			}
		})
	}

	// The native finder sees newly revealed lines only after layout.
	d := v.d
	old, next := d.Old, d.New
	var pending bool
	replaceAll := func() {
		if pending || !v.live() || !d.Editable || !f.CanReplace() {
			return
		}
		// Expanding a gap changes the set of matches. Never turn a failed
		// search into a write by exposing text that the user hasn't seen.
		if !v.newMatch(f, false) {
			return
		}
		last := d.New.LineCount() - 1
		if v.shownEnd(editor.DiffNew, 0, last, d.LineTop(editor.DiffNew, 0)) == last {
			f.ReplaceAll()
			return
		}
		pending = true
		v.toggleExpansion()
	}
	ui.AfterFrame(func() {
		if !pending {
			return
		}
		pending = false
		if v.live() && d.Old == old && d.New == next && d.ExpandUnchanged &&
			d.Editable && d.BarOpen() && f.Replacing().Peek() && f.CanReplace() {
			f.ReplaceAll()
		}
	})
	refocus := bar != slot && ui.Untrack(bar.FocusWithin)
	v.panel(slot, "codeBlockFind", func() {
		if bar != slot {
			slot.Style(s.Width(s.Fill), s.MinWidth(0))
		}
		strip := codechrome.DiffFindBar(f, d.Layout == editor.DiffSplit, func() bool { return !v.config.Get().fit }, refocus, bindReplace, replaceAll, func() { v.closeFind(f) }, func() {
			// The native placer owns the strip's bounds.
			bar.Relayout()
			v.d.Refresh()
		})
		refocus = false
		p := &v.panels
		p.stripID = strip.ID()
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
			if p.stripID != strip.ID() || !v.installed {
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
