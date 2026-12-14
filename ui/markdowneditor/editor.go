package markdowneditor

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/hovercard"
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
	c                 *ui.Context
	tokens            ui.Reader[*theme.Tokens]
	active, hidden    ui.Reader[bool]
	root, body, input ui.Element
	probe             *paintutil.HostProbe
	epoch             uint64

	pill, toggle ui.Element
	tools        toolbar.State
	preview      hovercard.Scope
	pillFocus    bool

	link, slash    *ui.Signal[bool]
	linkURL        *ui.Signal[string]
	slashToken     *ui.Signal[slashToken]
	slashLocale    string
	slashDismissed bool
	slashStart     int
	slashIndex     *ui.Signal[int]
}

func (v *view) readOnly() bool    { return readers.Resolve(v.o.ReadOnly, v.o.ReadOnlyFunc) }
func (v *view) frameless() bool   { return readers.Resolve(v.o.Frameless, v.o.FramelessFunc) }
func (v *view) hideToolbar() bool { return readers.Resolve(v.o.HideToolbar, v.o.HideToolbarFunc) }
func (v *view) hideStatus() bool  { return readers.Resolve(v.o.HideStatus, v.o.HideStatusFunc) }
func (v *view) autoSave() bool    { return readers.Resolve(v.o.AutoSave, v.o.AutoSaveFunc) }
func (v *view) reduced() bool     { return readers.Resolve(v.o.ReduceMotion, v.o.ReduceMotionFunc) }

func (v *view) height() float32 {
	h := readers.Resolve(v.o.Height, v.o.HeightFunc)
	if !(h > 0 && h <= math.MaxFloat32) {
		return defaultEditorHeight
	}
	return h
}

func (v *view) text(key string) string {
	return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "markdownEditor"+key, nil)
}

func (v *view) label(key string) func() string {
	return func() string { return v.text(key) }
}

func (v *view) editorLabel(key string) string {
	if name := readers.Resolve(v.o.Label, v.o.LabelFunc); name != "" {
		return name
	}
	return v.text(key)
}

func (v *view) disabled() bool {
	return !v.active.Get() || v.hidden.Get() || readers.Resolve(v.o.Disabled, v.o.DisabledFunc)
}

func (v *view) available() bool {
	return v.State.view == v && v.root.Valid() && !v.disabled() && !v.probe.IsDisabledSync()
}

// MarkdownEditor mounts a hybrid rich-text and raw-source Markdown editor.
// Retain one non-nil State per editor. Call Close before switching states
// with ui.DynamicOn to release the previous editor’s focus. SetMarkdown
// replaces the document in a mounted state and releases its focus.
func MarkdownEditor(state *State, o Options) ui.Element {
	if state == nil {
		panic("markdowneditor: MarkdownEditor requires a non-nil *State")
	}
	c := ui.Current()
	v := &view{
		State: state, o: o, c: c, active: c.WindowActive(), hidden: c.WindowHidden(),
		link: ui.NewSignal(false), slash: ui.NewSignal(false), linkURL: ui.NewSignal(""),
		slashToken: ui.NewSignal(slashToken{}), slashIndex: ui.NewSignal(0),
	}
	readers.Untrack(func() {
		state.observe()
		if !state.formattingInited {
			state.SetFormattingOpen(!v.hideToolbar() && o.FormattingDefaultOpen)
		}
		if state.resumeSlash && state.Mode() == ModeRich && !v.readOnly() && !v.disabled() {
			if token, ok := v.currentToken(); ok {
				v.slashLocale = c.Locale()
				v.slashToken = ui.NewSignal(token)
				v.slash = ui.NewSignal(true)
			}
		}
		state.resumeSlash = false
	})
	state.view = v
	ui.OnCleanup(func() {
		if state.view == v {
			// The native source editor reads the language in its body.
			// A language change can rebuild the entire window, including
			// the active rich editor. Restore only a live command then.
			state.resumeSlash = v.slash.Peek() && v.slashLocale != ui.Untrack(c.Locale)
			state.view = nil
		}
	})
	v.root = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip), s.Dynamic(func() s.Attr {
		return s.Height(v.height())
	}))
	v.probe = paintutil.ObserveHost(v.root)
	v.tokens = v.probe.Tokens()
	v.root.Style(s.Dynamic(func() s.Attr {
		if v.frameless() {
			return s.Attr{}
		}
		return v.tokens.Get().PanelStyle()
	}))
	v.root.Children(func() {
		// Keep the host's chained Disabled independent of our own gate.
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.MinWidth(0)).
			Disabled(v.disabled).DimDisabled(false).OnKey(v.key).Children(func() {
			ui.Show(func() bool { return !v.hideToolbar() }, v.header)
			v.body = ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.MinWidth(0), s.Overflow(s.Clip))
			v.body.Children(func() {
				mount.Keyed(v.Mode, func(mode Mode) {
					if mode == ModeSource {
						v.sourceBody()
					} else {
						v.richBody()
					}
				})
			})
			ui.Show(func() bool { return !v.hideStatus() }, v.status)
		})
	})
	type access struct{ disabled, readOnly bool }
	readers.WatchSnapshot(func() access {
		return access{v.disabled() || v.probe.Get(), v.readOnly()}
	}, func(next, prev access) {
		if next.disabled {
			v.close()
		} else if next.readOnly && !prev.readOnly {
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
	v.tools.Close()
	v.preview.Close()
}

func (v *view) close() {
	v.dismiss()
	if v.body.Valid() && ui.Untrack(v.body.FocusWithin) {
		v.body.IgnoreInput(true)
		v.body.IgnoreInput(false)
	}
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
		fn(v.Markdown())
	}
}

func (v *view) save() {
	if v.o.OnSave != nil && v.available() && !v.readOnly() && v.Dirty() {
		v.o.OnSave(v.Markdown())
	}
}

func (v *view) history(redo bool) {
	if !v.available() || v.readOnly() || v.link.Peek() {
		return
	}
	switch {
	case redo && v.CanRedo():
		v.Redo()
	case !redo && v.CanUndo():
		v.Undo()
	default:
		return
	}
	v.changed()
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
	case k.Key == ui.KeyZ && !v.readOnly():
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
	buffer := st.Buffer
	readers.WatchSnapshot(func() [2]uint64 {
		return [2]uint64{v.revisionSignal().Get(), v.doc.Version()}
	}, func(next, prev [2]uint64) {
		if v.Mode() != ModeSource || v.State.view != v {
			return
		}
		v.flushPendingDocInSource()
		if buffer != st.Buffer {
			// A programmatic rich edit also retires source composition.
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
		if !v.hideToolbar() {
			h -= toolbarHeight
		}
		if !v.hideStatus() {
			h -= statusBarHeight
		}
		if !v.frameless() {
			h -= 2 * theme.BorderWidthBase
		}
		return s.Px(max(1, h))
	}
	readStyle := readers.Live(v.o.CodeStyle, v.o.CodeStyleFunc)
	readColor := readers.Live(v.o.ColorMode, v.o.ColorModeFunc)
	mountSource := func() {
		v.input = codeeditor.CodeEditor(st, codeeditor.Options{
			Label:      func() string { return v.editorLabel("SourceLabel") },
			Frameless:  true,
			HideHeader: true,
			HideStatus: true,
			Style:      ui.Untrack(readStyle),
			ColorMode:  ui.Untrack(readColor),
			Revision:   rev.Get,
			ReadOnly:   func() bool { return v.readOnly() },
		}).Style(s.Height(heightFn))
	}
	if v.o.CodeStyleFunc != nil || v.o.ColorModeFunc != nil {
		mount.KeyedString(func() string {
			return string(readStyle()) + "\x00" + string(readColor())
		}, func(_ string) {
			mountSource()
		})
	} else {
		mountSource()
	}
	type snapshot struct {
		buffer  *editor.Buffer
		version uint64
	}
	readers.WatchSnapshot(func() snapshot {
		rev.Get()
		return snapshot{st.Buffer, st.Version()}
	}, func(cur, prev snapshot) {
		if v.State.view != v || v.Mode() != ModeSource || cur.buffer != st.Buffer || cur.version == v.lastSourceVersion {
			return
		}
		v.lastSourceVersion = cur.version
		v.publish()
		if cur.buffer == prev.buffer && v.available() && !v.readOnly() {
			v.changed()
		}
	})
}

func (v *view) status() {
	bar := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(statusBarHeight), s.NoShrink(true),
		s.Padding(0, theme.SpaceControl), s.Gap(theme.SpaceTight), s.Align(s.Center),
		s.BorderWidth(theme.BorderWidthBase, 0, 0, 0), s.Dynamic(func() s.Attr {
			tok := v.tokens.Get()
			return s.Of(v.barStyle(tok), s.BorderColor(tok.Border.Hairline), s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Muted))
		}))
	bar.Children(func() {
		ui.Text(func() string {
			if v.Mode() == ModeSource {
				return v.text("ModeSource")
			}
			return v.text("ModeRich")
		}).Style(s.SingleLine(true))
		ui.DynamicOn(func() string {
			switch {
			case v.readOnly():
				return "ReadOnly"
			case v.autoSave():
				return "AutoSave"
			case v.Dirty():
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
					ui.Box().Style(s.Size(6), s.Radius(theme.RadiusPill), s.Dynamic(func() s.Attr { return s.Background(v.tokens.Get().Status.Warning.Mark) })).AccessHidden(true)
					ui.Text(v.label(key)).Style(s.SingleLine(true), paintutil.SecondaryText(v.tokens))
				})
			default:
				ui.Text("·").AccessHidden(true)
				ui.Text(v.label(key)).Style(s.SingleLine(true))
			}
		})
		ui.Box().Style(s.Grow(1))
		ui.Text(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "markdownEditorCounts", map[string]any{"words": v.WordCount(), "chars": v.CharCount()})
		}).Style(s.SingleLine(true), s.FontFeatures("tnum"))
	})
}

func (v *view) barStyle(tok *theme.Tokens) s.Attr {
	if v.frameless() || tok.Traits.FlatRestingSurfaces {
		return s.Attr{}
	}
	return s.Background(tok.Surface.Subtle)
}
