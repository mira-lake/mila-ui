package composer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"

	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type draftIndicatorSnap struct {
	visible     bool
	slots       int
	active      int
	contentMask uint8
	plan        bool
	planTint    theme.Tint
	tagTint     theme.Tint
	tokStamp    uint64
	reduced     bool
	locale      string
}

func (b *composerBinding) editorRegion(shell ui.Element) {
	view := func() *composerFrame { return b.frame.Get() }
	target := func() float32 {
		if view().expanded {
			return 1
		}
		return 0
	}
	extent := ui.NewAnimated(readers.UntrackValue(target), ui.Animation{Duration: theme.DurationFast, Ease: composerExpansionEase})
	readers.WatchSnapshot(view, func(f, _ *composerFrame) {
		if f.reduced || f.o.DisableExpand {
			extent.Jump(target())
		} else {
			extent.Set(target())
		}
	})
	// The editor and its badges share the full width. A row would measure
	// the wrapped paragraph at an intermediate width before allocating it.
	region := ui.Column().Key("editor-region")
	region.Style(s.Width(s.Fill), s.MinWidth(0), s.Dynamic(func() s.Attr {
		f := view()
		v := extent.Get()
		if v == 1 {
			// Let the toolbar keep its space when the card is height-limited.
			return s.Of(s.Basis(f.o.expandedHeight), s.MinHeight(0))
		}
		height := f.o.expandedHeight
		if f.o.maxHeight > 0 {
			if h := shell.LayoutBounds().H; v > 0 && h > 0 {
				height = min(height, max(0, f.o.maxHeight-h+region.LayoutBounds().H))
			}
			return s.MinHeight(max(button.Small.Height(), height*v))
		}
		return s.MinHeight(height * v)
	}))
	region.OnHover(b.hovered.Set)
	fill := func() bool { return extent.Get() > 0 || view().o.maxHeight > 0 }
	region.Children(func() {
		wrap := ui.Column().Key("editor-wrap").Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Padding(3, 0, 0, 0), s.Grow(1))
		wrap.Children(func() {
			mount.KeyedString(func() string { return view().slot }, func(slot string) { b.mountEditor(wrap, slot, fill) })
		})
		if !b.o.DisableExpand {
			b.expandButton()
		}
		draftIndicatorMemo := readers.MemoFunc(func() draftIndicatorSnap {
			f := view()
			if !draftSlotIndicatorVisible(b.state, f.o) {
				return draftIndicatorSnap{}
			}
			slots := resolveDraftBoxSlots(f.o.DraftBox)
			var mask uint8
			if slots <= maxDraftBoxBarSlots {
				for i := range slots {
					if b.state.draftSlotHasContent(i) {
						mask |= 1 << uint(i)
					}
				}
			}
			return draftIndicatorSnap{
				visible:     true,
				slots:       slots,
				active:      b.state.DraftSlotIndex(),
				contentMask: mask,
				plan:        f.plan,
				planTint:    f.o.planTint,
				tagTint:     f.o.TagTint,
				tokStamp:    visualTokenStamp(f.tok),
				reduced:     f.reduced,
				locale:      b.ctx.Locale(),
			}
		}, func(a, b draftIndicatorSnap) bool { return a == b })
		ui.Dynamic(func() {
			if !draftIndicatorMemo.Get().visible {
				return
			}
			f := b.frame.Peek()
			renderDraftSlotIndicator(b.state, f.o, *f.tok, f.palette, b.hovered, b.scrollInset, f.reduced)
		})
	})
	ui.Watch(extent.Get, func(v, prev float32) {
		if v < prev && b.editor != nil && b.editor.Focused() && !b.editor.Composing() {
			lo, hi := b.editor.TextSelection()
			if lo == hi {
				// Reveal the caret inside the shrinking editor without letting a
				// bounded Lines() text area scroll ancestor scroll views using
				// its pre-paint scroll offset.
				minL, maxL := b.liveLineBounds()
				b.editor.Lines(0, 0)
				b.editor.SetTextSelection(lo, hi)
				b.editor.Lines(minL, maxL)
			}
		}
	})
}

func (b *composerBinding) trackScrollbar(editor *ui.TextAreaElement, lines ui.Reader[ui.TextLines]) {
	// The native vertical thumb is 6 DIP wide and inset 2 DIP from
	// the physical right edge. Leave another 4 DIP before the badges.
	readers.WatchFloat32(func() float32 {
		height := editor.Size().Get().Height
		if !b.gate.RTL.Get() && height > 0 && lines.Get().Height() > height+0.5 {
			return 12
		}
		return 0
	}, func(inset, _ float32) {
		if b.editor == editor {
			b.scrollInset.Set(inset)
		}
	})
}

func (b *composerBinding) expandButton() {
	view := func() *composerFrame { return b.frame.Get() }
	tip := func() string {
		if view().expanded {
			return i18n.TextFor(i18n.ResolveLocaleIn(b.ctx), "composerCollapse", nil)
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(b.ctx), "composerExpand", nil)
	}
	icon := func() *ui.SVG {
		if view().expanded {
			return icons.Minimize2()
		}
		return icons.Maximize2()
	}
	btn := button.Button(tip, button.Options{
		Icon:     icon,
		Style:    button.Style{Variant: button.Quiet, Size: button.Mini, IconOnly: true},
		Progress: true,
	}).Disabled(func() bool { return view().o.disabled })
	btn.Style(s.Position(s.Absolute), s.Top(0), s.InsetEnd(b.scrollInset.Get), s.ZIndex(2), s.Width(composerExpandBadgeSize), s.Height(composerExpandBadgeSize), s.Dynamic(func() s.Attr {
		f := view()
		face := func(h, p, k bool) s.Attr {
			bg, edge, ink := expandBadgeColors(*f.tok, f.palette, h, p, k)
			return s.Of(s.Background(bg), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(edge), s.TextColor(ink))
		}
		opacity := float32(0)
		if b.hovered.Get() {
			opacity = composerExpandBadgeRestOpacity
		}
		return s.Of(s.Radius(f.tok.Radius.Control), s.Opacity(opacity), face(false, false, false), s.Focused(s.Opacity(1), face(false, false, true)), s.Hover(s.Opacity(1), face(true, false, false)), s.Pressed(s.Opacity(1), face(true, true, false)), s.Disabled(s.Opacity(0)))
	})).KeepFocus()
	mount.BindGuardedClick(btn, func() bool { return b.inputEnabled() }, func() {
		b.state.Expanded = !b.state.Expanded
		b.state.Refresh()
		if fn := b.o.OnExpandedChange; fn != nil {
			fn(b.state.Expanded)
		}
	})
}
