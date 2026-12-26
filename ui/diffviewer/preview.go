package diffviewer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/codeblock"
)

// PreviewOptions configures an isolated read-only diff preview mounted by
// ReadOnlyPreview. Zero values use a 220 DIP viewport height and follow the
// scoped appearance palette.
type PreviewOptions struct {
	// Height sets the diff preview viewport height in DIPs when positive (default 220).
	Height float32
	// Style selects the syntax color scheme for code panes.
	Style codeblock.CodeStyle
	// ColorMode pins light or dark mode for the preview surface.
	ColorMode codeblock.CodeColorMode
	// Theme optionally overrides the native syntax palette.
	Theme *editor.Theme
	// Frameless omits the card border and rounding inside enclosing containers.
	Frameless bool
	// ShowScopeContext shows the enclosing scope of a uniquely identified
	// collapsed gap. Partly expanded and ambiguous gaps omit the hint.
	ShowScopeContext bool
	// Revision signals changes to the source DiffState buffers, display
	// fields, annotations, or native part renderers.
	Revision func() uint64
}

// ReadOnlyPreview mounts an isolated read-only comparison over d without
// mutating d. It mirrors d's Old and New buffers, SplitPercent, Layout,
// Inline, Indicators, ContextLines, ExpansionLines, ExpandUnchanged,
// NoBackground, NoLineNumbers, Wrap, FitContent, ScrollPastEnd,
// KeepScrollbars, NoScrollbars, Font, LineHeight, TabSize, Annotations, and
// native part renderers (RenderAnnotation, RenderSeparator, RenderFindBar,
// RenderGoToLine); hooks installed by a simultaneously mounted DiffViewer on d
// are unwrapped before mirroring. Editing, hunk actions, custom bindings, line
// selection, and gutter callbacks are suppressed, and other editor.DiffState
// fields (such as SideMin, Connectors, IgnoreWhitespace, NoCaretFind, and
// BracketColors) are not mirrored. Advancing o.Revision rebinds visible native
// part renderers in place while preserving split divider position and open
// find or go-to-line bars unless mirrored buffers or fields changed. Panics if
// d is nil.
func ReadOnlyPreview(d *editor.DiffState, o PreviewOptions) ui.Element {
	if d == nil {
		panic("diffviewer: ReadOnlyPreview requires a non-nil *editor.DiffState")
	}
	var p readOnlyPreview
	rev := ui.NewSignal(uint64(0))
	if o.Revision != nil {
		p.hasRev = true
		ui.Watch(o.Revision, func(n, _ uint64) { p.sync(d); rev.Set(n) })
		p.diff.RenderSeparator = previewPart(&p, &p.renderers.separator, &p.sepGen, renderSeparator, true)
		p.diff.RenderFindBar = func(bar ui.Element, f *editor.FindBar) {
			p.mountPart(func() uint64 { return p.findGen }, false, func(v *viewer, slot ui.Element) {
				if render := p.renderers.find; render != nil {
					render(slot, f)
				} else {
					v.findBar(bar, slot, f)
				}
			})
		}
		p.diff.RenderGoToLine = previewPart(&p, &p.renderers.line, &p.lineGen, renderLineBar, false)
		p.diff.RenderAnnotation = func(a editor.DiffAnnotation) {
			p.mountPart(func() uint64 { return p.annGen }, true, func(_ *viewer, _ ui.Element) {
				if render := p.renderers.annotation; render != nil {
					render(a)
				}
			})
		}
	} else {
		p.sync(d)
		p.diff.RenderSeparator, p.diff.RenderFindBar, p.diff.RenderGoToLine = p.renderers.separator, p.renderers.find, p.renderers.line
		p.diff.RenderAnnotation = p.renderers.annotation
	}
	return mountViewer(&p.diff, Options{
		Height:           diffviewercore.ResolvePreviewHeight(o.Height),
		Style:            o.Style,
		ColorMode:        o.ColorMode,
		Theme:            o.Theme,
		HideHeader:       true,
		HideStatus:       true,
		Frameless:        o.Frameless,
		ShowScopeContext: o.ShowScopeContext,
		Revision:         rev.Get,
	}, &p)
}

type readOnlyPreview struct {
	diff           editor.DiffState
	srcOld, srcNew *editor.Buffer
	srcSplit       float32
	renderers      panelRenderers
	findGen        uint64
	lineGen        uint64
	sepGen         uint64
	annGen         uint64
	hasRev         bool
	dirty          bool
}

// A native part may stay open across revisions. Replace just its contents
// when the host changes the renderer, preserving the native editor, its
// query and its scroll position. Isolate styles and handlers in a fresh box.
func previewPart[T any](p *readOnlyPreview, read *func(ui.Element, *T), gen *uint64, fallback func(*viewer, ui.Element, *T), fill bool) func(ui.Element, *T) {
	return func(_ ui.Element, part *T) {
		p.mountPart(func() uint64 { return *gen }, fill, func(v *viewer, slot ui.Element) {
			if render := *read; render != nil {
				render(slot, part)
			} else {
				fallback(v, slot, part)
			}
		})
	}
}

func (p *readOnlyPreview) mountPart(key func() uint64, fill bool, render func(*viewer, ui.Element)) {
	v := mounted[&p.diff]
	if v == nil {
		return
	}
	mount.KeyedUint64(func() uint64 {
		v.config.Get()
		return key()
	}, func(uint64) {
		slot := ui.Box()
		if fill {
			slot.Style(s.Size(s.Fill))
		}
		slot.Children(func() { render(v, slot) })
	})
}

func previewField[T comparable](p *readOnlyPreview, dst *T, value T) {
	if *dst != value {
		*dst = value
		p.dirty = true
	}
}

func (p *readOnlyPreview) sync(src *editor.DiffState) {
	dst := &p.diff
	next := hostRenderers(src)
	if !codechrome.SameFunc(next.find, p.renderers.find) {
		p.findGen++
	}
	if !codechrome.SameFunc(next.line, p.renderers.line) {
		p.lineGen++
	}
	if !codechrome.SameFunc(next.separator, p.renderers.separator) {
		p.sepGen++
	}
	if !codechrome.SameFunc(next.annotation, p.renderers.annotation) {
		p.annGen++
	}
	p.renderers = next
	if p.srcSplit != src.SplitPercent || p.srcOld != src.Old || p.srcNew != src.New {
		p.dirty = true
		p.srcSplit, dst.SplitPercent = src.SplitPercent, src.SplitPercent
	}
	// DiffViewer owns the empty buffer for a missing side until the caller
	// replaces that side. Reassigning nil would reset the reading position.
	if p.srcOld != src.Old {
		p.srcOld, dst.Old = src.Old, src.Old
	}
	if p.srcNew != src.New {
		p.srcNew, dst.New = src.New, src.New
	}
	previewField(p, &dst.Layout, src.Layout)
	previewField(p, &dst.Inline, src.Inline)
	previewField(p, &dst.Indicators, src.Indicators)
	previewField(p, &dst.ContextLines, src.ContextLines)
	previewField(p, &dst.ExpansionLines, src.ExpansionLines)
	previewField(p, &dst.ExpandUnchanged, src.ExpandUnchanged)
	previewField(p, &dst.NoBackground, src.NoBackground)
	previewField(p, &dst.NoLineNumbers, src.NoLineNumbers)
	previewField(p, &dst.Wrap, src.Wrap)
	previewField(p, &dst.FitContent, src.FitContent)
	previewField(p, &dst.ScrollPastEnd, src.ScrollPastEnd)
	previewField(p, &dst.KeepScrollbars, src.KeepScrollbars)
	previewField(p, &dst.NoScrollbars, src.NoScrollbars)
	// Leave the resolved font family in place on unrelated revisions.
	font := src.Font
	if font.Family == "" {
		if v := mounted[dst]; v != nil {
			font.Family = v.app.Peek().font
		}
	}
	previewField(p, &dst.Font, font)
	previewField(p, &dst.LineHeight, src.LineHeight)
	previewField(p, &dst.TabSize, src.TabSize)
	// The host can edit the same annotation slice between revisions.
	p.dirty = p.dirty || len(dst.Annotations) != 0 || len(src.Annotations) != 0
	dst.Annotations = src.Annotations
	if !p.hasRev {
		dst.RenderAnnotation = next.annotation
	}

	dst.Editable = false
	dst.HunkActions = false
	dst.Bindings = nil
	dst.LineSelection = false
	dst.OnLineSelection = nil
	dst.OnGutterButton = nil
	dst.RenderHunkActions = nil
	dst.RenderGutterButton = nil
}
