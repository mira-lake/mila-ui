package markdowneditor

import (
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

const (
	defaultEditorHeight float32 = 420
	defaultReadingWidth float32 = 720
	statusBarHeight     float32 = 26
)

type view struct {
	*State
	o                 Options
	c                 weak.Pointer[ui.Context]
	tokens            ui.Reader[*theme.Tokens]
	hostDisabled      ui.Reader[bool]
	syncDisabled      func() bool
	active, hidden    ui.Reader[bool]
	root, body, input ui.Element
	epoch             uint64
	metrics           *ui.Signal[uint64]
	displayDirty      func() bool
	flushMetrics      func()
	pendingChange     *string
	richBefore        *string
	runningHistory    bool
	sourcePending     bool
	finishRich        func(commit bool)

	formatRow, toggle ui.Element
	tools             toolbar.State
	preview           hovercard.Scope
	formatRowFocus    bool

	link, slash     *ui.Signal[bool]
	linkURL         *ui.Signal[string]
	linkPress       linkPressTarget
	slashQuery      *ui.Signal[string]
	slashTokenStart int
	slashLocale     string
	slashDismissed  bool
	slashStart      int
	slashIndex      *ui.Signal[int]
	commands        ui.Reader[*slashList]
}

func (v *view) ctx() *ui.Context { return v.c.Value() }

func (v *view) readOnly() bool     { return prop.ReadBool(v.o.ReadOnly) }
func (v *view) readOnlyPeek() bool { return readers.PeekBool(v.o.ReadOnly) }
func (v *view) autoSave() bool     { return prop.ReadBool(v.o.AutoSave) }
func (v *view) autoSavePeek() bool { return readers.PeekBool(v.o.AutoSave) }

func (v *view) height() float32 {
	return uimath.FinitePositiveOr(v.o.Height, defaultEditorHeight)
}

func (v *view) text(key string) string {
	return i18n.TextFor(i18n.ResolveLocaleIn(v.ctx()), "markdownEditor"+key, nil)
}

func (v *view) label(key string) prop.Text {
	return i18n.Live(v.ctx(), "markdownEditor"+key)
}

func (v *view) editorLabel(key string) string {
	if name := prop.ReadText(v.o.Label); name != "" {
		return name
	}
	return v.text(key)
}

func (v *view) paused() bool {
	return !v.active.Get() || v.hidden.Get()
}

func (v *view) pausedPeek() bool {
	return !v.active.Peek() || v.hidden.Peek()
}

func (v *view) available() bool {
	return v.State.view == v && v.root.Valid() && !v.pausedPeek() && !v.syncDisabled()
}

func observeHostDisabled(root ui.Element) (ui.Reader[bool], func() bool) {
	probe, ok := paintutil.PassiveLeaf(root, paintutil.WatchDisabledStyle)
	if !ok {
		return readers.FlagOf(prop.False), func() bool { return !root.Valid() }
	}
	sz := probe.Size()
	reactive := ui.NewMemo(func() bool {
		return sz.Get().Width > 0
	})
	syncCheck := func() bool {
		if !root.Valid() || !probe.Valid() {
			return true
		}
		ui.Flush()
		if !root.Valid() || !probe.Valid() {
			return true
		}
		if _, _, ok := root.WindowToLocal(0, 0); ok {
			return paintutil.DisabledNow(root, probe)
		}
		return reactive.Peek()
	}
	ui.OnCleanup(func() {
		root = ui.Element{}
		probe = ui.Element{}
	})
	return reactive, syncCheck
}

// MarkdownEditor mounts a hybrid rich-text and raw-source Markdown editor.
// Retain one non-nil State per editor. Call Dismiss before switching states
// with ui.DynamicOn to release the previous editor's focus. SetMarkdown
// replaces the document in a mounted state and releases its focus.
func MarkdownEditor(state *State, o Options) ui.Element {
	if state == nil {
		panic("markdowneditor: MarkdownEditor requires a non-nil *State")
	}
	c := ui.Current()
	v := &view{
		State: state, o: o, c: weak.Make(c), active: c.WindowActive(), hidden: c.WindowHidden(),
		link: ui.NewSignal(false), slash: ui.NewSignal(false), linkURL: ui.NewSignal(""),
		slashQuery: ui.NewSignal(""), slashIndex: ui.NewSignal(0),
	}
	readers.Untrack(func() {
		state.observe()
		if !state.formattingInited {
			state.SetFormattingOpen(!o.HideToolbar && o.FormattingDefaultOpen)
		}
		if state.resumeSlash && state.Mode() == ModeRich && !v.readOnlyPeek() && !v.pausedPeek() {
			if start, query, ok := v.currentToken(); ok {
				v.slashLocale = c.Locale()
				v.slashTokenStart = start
				v.slashQuery = ui.NewSignal(query)
				v.slash = ui.NewSignal(true)
			}
		}
		state.resumeSlash = false
	})
	state.view = v
	v.watchMetrics()
	ui.OnCleanup(func() {
		if state.view == v {
			// The native source editor reads the language in its body.
			// A language change can rebuild the entire window, including
			// the active rich editor. Restore only a live command then.
			if ctx := v.ctx(); ctx != nil {
				state.resumeSlash = v.slash.Peek() && v.slashLocale != ui.Untrack(ctx.Locale)
			}
			state.view = nil
			if codechrome.ReleaseDetachedMark(&state.sourceState) {
				state.publish()
			}
		}
		v.root = ui.Element{}
		v.body = ui.Element{}
		v.input = ui.Element{}
		v.formatRow = ui.Element{}
		v.toggle = ui.Element{}
	})
	v.root = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip), s.Height(v.height()))
	v.tokens = paintutil.ObserveTheme(v.root)
	v.hostDisabled, v.syncDisabled = observeHostDisabled(v.root)
	if !o.Frameless {
		v.root.Style(paintutil.Panel(v.tokens))
	}
	v.root.Children(func() {
		if !o.HideToolbar {
			v.header()
		}
		v.body = ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.MinWidth(0), s.Overflow(s.Clip)).
			Disabled(func() bool { return v.paused() }).DimDisabled(false).
			OnKey(func(k ui.KeyEvent) bool { return v.key(k) })
		v.observeLinkPress(v.body, linkEditor)
		v.body.Children(func() {
			mount.KeyedBool(func() bool { return v.Mode() == ModeSource }, func(source bool) {
				if source {
					v.sourceBody()
				} else {
					v.richBody()
				}
			})
		})
		if !o.HideStatus {
			v.status()
		}
	})
	readers.WatchInt(func() int {
		bits := 0
		if v.paused() || v.hostDisabled.Get() {
			bits |= 1
		}
		if v.readOnly() {
			bits |= 2
		}
		return bits
	}, func(next, prev int) {
		if next&1 != 0 {
			v.close()
		} else if next&2 != 0 && prev&2 == 0 {
			v.dismiss()
		}
	})
	return v.root
}

func (v *view) dismiss() {
	v.epoch++
	v.slashDismissed = false
	v.link.Set(false)
	v.slash.Set(false)
	v.tools.Dismiss()
	v.preview.Dismiss()
}

func (v *view) close() {
	v.flushChange()
	v.commitRich()
	v.dismiss()
	if v.body.Valid() && ui.Untrack(v.body.FocusWithin) {
		v.body.IgnoreInput(true)
		v.body.IgnoreInput(false)
	}
	v.flushMetrics()
}

func (v *view) changeMode(mode Mode) {
	if !v.available() || mode == v.Mode() {
		return
	}
	v.SetMode(mode)
	if fn := v.o.OnModeChange; fn != nil {
		fn(mode)
	}
}

func (v *view) changed() {
	if fn := v.o.OnChange; fn != nil && v.State.view == v {
		before := sourceIdentity(v.sourceState.Buffer)
		md := v.Markdown()
		if !v.takeChange(md) {
			return
		}
		fn(md)
		// A synchronous host normalization is part of this edit. Reset can
		// advance the version even when it writes the same bytes.
		if v.State.view == v && v.Mode() == ModeSource && before.buf != nil && before.buf == v.sourceState.Buffer && before != sourceIdentity(before.buf) {
			v.lastSourceVersion = before.buf.Version()
			v.publish()
		}
	}
}

func (v *view) canSave(dirty func() bool) bool {
	return !v.readOnly() && !v.Composing() && dirty()
}

func (v *view) save() {
	if v.o.OnSave != nil && v.available() && v.canSave(func() bool { return v.Dirty() }) {
		v.o.OnSave(v.Markdown())
	}
}

func (v *view) history(redo bool) {
	if !v.available() || v.readOnlyPeek() || v.link.Peek() {
		return
	}
	if redo {
		v.Redo()
	} else {
		v.Undo()
	}
}

func (v *view) key(k ui.KeyEvent) bool {
	if !v.available() || v.link.Peek() {
		return false
	}
	if k.Key == ui.KeyEscape && k.Mods == 0 && !v.slash.Peek() && v.Mode() == ModeRich && v.FormattingOpen() && !v.tools.IsMoreOpen() {
		v.SetFormattingOpen(false)
		return true
	}
	if k.Mods&^ui.Shift != ui.Cmd && k.Mods&^ui.Shift != ui.Ctrl {
		return false
	}
	switch {
	case k.Key == ui.KeyS && k.Mods&ui.Shift == 0 && v.o.OnSave != nil:
		v.save()
	case k.Key == ui.KeyZ && !v.readOnlyPeek():
		v.history(k.Mods&ui.Shift != 0)
	default:
		return false
	}
	return true
}

func (v *view) sourceBody() {
	st := &v.sourceState
	size := v.body.Size()
	rev := ui.NewSignal(uint64(0))
	// Observe the document even before its first lazy parse. A host edit
	// through Document can replace the buffer at the same text version.
	var guard codechrome.CompositionGuard
	v.sourcePending = false
	buffer := st.Buffer
	readers.WatchUint64(func() uint64 {
		return (v.revisionSignal().Get() << 32) | (v.doc.Version() & 0xffffffff)
	}, func(_, _ uint64) {
		if v.Mode() != ModeSource || v.State.view != v {
			return
		}
		v.flushPendingDocInSource()
		if buffer != st.Buffer {
			// A programmatic rich edit also retires source composition.
			guard.ClearComposition()
			v.sourcePending = false
			v.close()
			buffer = st.Buffer
			rev.Set(rev.Peek() + 1)
		}
	})
	heightFn := func() s.Length {
		if h := size.Get().Height; h > 0 {
			return s.Px(h)
		}
		h := v.height()
		if !v.o.HideToolbar {
			h -= toolbarHeight
		}
		if !v.o.HideStatus {
			h -= statusBarHeight
		}
		if !v.o.Frameless {
			h -= 2 * theme.BorderWidthBase
		}
		return s.Px(max(1, h))
	}
	mountSource := func() {
		readOnly := v.o.ReadOnly
		if readOnly == nil {
			readOnly = prop.False
		}
		el := codeeditor.CodeEditor(st, codeeditor.Options{
			Label:      func() string { return v.editorLabel("SourceLabel") },
			Frameless:  true,
			HideHeader: true,
			HideStatus: true,
			Style:      readers.UntrackValue(func() codeblock.CodeStyle { return v.effectiveCodeStyle(v.o.CodeStyle) }),
			ColorMode:  readers.UntrackValue(func() codeblock.CodeColorMode { return v.effectiveColorMode(v.o.ColorMode) }),
			Revision:   rev.Get,
			ReadOnly:   readOnly,
		}).Style(s.Height(heightFn))
		v.input = el
		ui.OnCleanup(func() {
			if v.input == el {
				v.input = ui.Element{}
			}
			el = ui.Element{}
		})
	}
	mount.KeyedString(func() string {
		return string(v.effectiveCodeStyle(v.o.CodeStyle)) + "\x00" + string(v.effectiveColorMode(v.o.ColorMode))
	}, func(_ string) {
		mountSource()
	})
	// An unchanged confirmation retires the mark without publishing a
	// buffer version. Notify once, after the native event has settled.
	guard.WatchReadOnly(st, func() bool { return v.readOnly() })
	finish := func(edited bool) {
		notify := v.sourcePending && edited
		v.sourcePending = false
		if notify && v.State.view == v && v.available() {
			v.changed()
		}
	}
	guard.WatchComposition(st, v.body, func() { v.sourcePending = true }, finish)
	lastBuf := st.Buffer
	// Start with the current document, including edits made between mounts.
	v.lastSourceVersion = lastBuf.Version()
	ui.OnCleanup(func() {
		// Switching modes can unmount this observer before the posted
		// confirmation. A replacement document has its own buffer.
		if v.sourcePending && v.Mode() == ModeRich && st.Buffer == lastBuf && !st.Composing() {
			if before, ok := guard.BeforeComposition(); ok {
				finish(!codechrome.SnapshotsEqual(before, st.Buffer.Snapshot()))
			}
		}
		lastBuf = nil
	})
	readers.WatchUint64(func() uint64 {
		return (rev.Get() << 32) | (st.Version() & 0xffffffff)
	}, func(_, _ uint64) {
		curBuf := st.Buffer
		curVer := st.Version()
		prevBuf := lastBuf
		lastBuf = curBuf
		if v.State.view != v || v.Mode() != ModeSource || v.runningHistory || curVer == v.lastSourceVersion {
			return
		}
		v.sourcePending = false
		v.lastSourceVersion = curVer
		v.publish()
		if curBuf == prevBuf && curBuf == st.Buffer && v.available() && !v.readOnlyPeek() {
			v.sourcePending = st.Composing()
			v.changed()
		}
	})
	ui.OnCleanup(func() { buffer = nil })
}

func (v *view) status() {
	bar := ui.Row().Style(
		s.Width(s.Fill), s.MinWidth(0), s.Height(statusBarHeight), s.NoShrink(true),
		s.Padding(0, theme.SpaceControl), s.Gap(theme.SpaceTight), s.Align(s.Center),
		s.BorderWidth(theme.BorderWidthBase, 0, 0, 0),
		barBackgroundStyle(v.o.Frameless, v.tokens),
		paintutil.BorderHairline(v.tokens),
		paintutil.MicroSize(v.tokens),
		paintutil.MutedText(v.tokens),
	)
	v.observeLinkPress(bar, linkEditor)
	bar.Children(func() {
		ui.Text(func() string {
			if v.Mode() == ModeSource {
				return v.text("ModeSource")
			}
			return v.text("ModeRich")
		}).Style(s.SingleLine(true))
		ui.Show(func() bool { return v.readOnly() }, func() {
			ui.Text("·").AccessHidden(true)
			ui.Text(v.label("ReadOnly")).Style(s.SingleLine(true))
		})
		ui.DynamicOn(func() string {
			switch {
			case !v.readOnly() && v.autoSave():
				return "AutoSave"
			case v.displayDirty():
				return "Unsaved"
			default:
				return ""
			}
		}, func(key string) {
			switch key {
			case "":
				return
			case "Unsaved":
				ui.Row().Style(s.Gap(theme.SpaceMicro), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Size(6), s.Radius(theme.RadiusPill), s.Background(func() s.Color {
						return v.tokens.Get().Status.Warning.Mark
					})).AccessHidden(true)
					ui.Text(v.label(key)).Style(s.SingleLine(true), paintutil.SecondaryText(v.tokens))
				})
			default:
				ui.Text("·").AccessHidden(true)
				ui.Text(v.label(key)).Style(s.SingleLine(true))
			}
		})
		ui.Box().Style(s.Grow(1))
		ui.Text(func() string {
			v.metrics.Get()
			var words, chars int
			var mode Mode
			readers.Untrack(func() { words, chars, mode = v.WordCount(), v.CharCount(), v.Mode() })
			counts := i18n.TextFor(i18n.ResolveLocaleIn(v.ctx()), "markdownEditorCounts", map[string]any{"words": words, "chars": chars})
			if mode == ModeSource {
				return v.text("ModeSource") + " · " + counts
			}
			return counts
		}).Style(s.SingleLine(true), s.FontFeatures("tnum"))
	})
}

func barBackgroundStyle(frameless bool, tokens ui.Reader[*theme.Tokens]) s.Attr {
	if frameless {
		return s.Attr{}
	}
	return s.Background(func() s.Color {
		return tokens.Get().Surface.Subtle
	})
}
