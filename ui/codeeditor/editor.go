package codeeditor

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures an editing surface around a retained native editor.State.
// A non-nil Func overrides its static counterpart in bindings. ReadOnlyFunc
// drives State.ReadOnly. ModifiedFunc or Modified supplies an authoritative
// baseline without querying Buffer.Modified. OnSave is an intent only.
// Frameless omits the border and radius for embedding in another panel.
type Options struct {
	Title, Label         string
	TitleFunc, LabelFunc func() string
	Height               float32
	HeightFunc           func() float32

	Style         codeblock.CodeStyle
	StyleFunc     func() codeblock.CodeStyle
	ColorMode     codeblock.CodeColorMode
	ColorModeFunc func() codeblock.CodeColorMode
	Theme         *editor.Theme
	ThemeFunc     func() *editor.Theme

	Controls, Copy                                bool
	ControlsFunc, CopyFunc                        func() bool
	HideHeader, HideStatus, Frameless             bool
	HideHeaderFunc, HideStatusFunc, FramelessFunc func() bool
	Disabled                                      bool
	DisabledFunc, ReadOnlyFunc                    func() bool

	Modified         *bool
	ModifiedFunc     func() bool
	OnSave           func()
	SaveDisabled     bool
	SaveDisabledFunc func() bool
	Actions          func()

	// RevisionFunc publishes host changes that do not edit text, such as
	// replacing State.Buffer, setting fields or language, and calling MarkSaved.
	// Advance it after the changes. Each new revision invalidates outstanding
	// tool presses. Ordinary typing and selection track natively.
	RevisionFunc func() uint64
}

type view struct {
	st              *editor.State
	o               Options
	c               *ui.Context
	input           ui.Element
	probe           *paintutil.HostProbe
	version         *ui.Memo[*source]
	modified        *ui.Memo[bool]
	changed         *ui.Signal[uint64]
	owner           owner
	generation      uint64
	find            *ui.Signal[*editor.FindBar]
	line            *ui.Signal[*editor.GoToLineBar]
	numbers         editor.LineNumbers
	installedFont   string
	release         func()
	restoreBindings func()
	hidden          ui.Reader[bool]
}

type owner struct {
	buffer   *editor.Buffer
	revision uint64
}

type source struct {
	owner
	version uint64
}

func (v *view) revision() uint64 { return readers.Resolve(0, v.o.RevisionFunc) }

func (v *view) readOnly() bool {
	v.revision()
	return readers.Resolve(v.st.ReadOnly, v.o.ReadOnlyFunc)
}

func (v *view) disabled() bool {
	return v.hidden.Get() || readers.Resolve(v.o.Disabled, v.o.DisabledFunc)
}
func (v *view) saveDisabled() bool     { return readers.Resolve(v.o.SaveDisabled, v.o.SaveDisabledFunc) }
func (v *view) text(key string) string { return i18n.TextFor(i18n.ResolveLocaleIn(v.c), key, nil) }

func (v *view) title() string {
	if title := readers.Resolve(v.o.Title, v.o.TitleFunc); title != "" {
		return title
	}
	return v.text("codeEditorContent")
}

func (v *view) label() string {
	if label := readers.Resolve(v.o.Label, v.o.LabelFunc); label != "" {
		return label
	}
	v.revision()
	if v.st.Label != "" {
		return v.st.Label
	}
	return v.title()
}

func (v *view) dirty() bool {
	if v.readOnly() || v.st.Buffer == nil {
		return false
	}
	if v.o.ModifiedFunc != nil {
		return v.o.ModifiedFunc()
	}
	if v.o.Modified != nil {
		return *v.o.Modified
	}
	return v.st.Buffer.Modified()
}

func (v *view) save() {
	if v.available() && !v.saveDisabled() && v.dirty() {
		v.o.OnSave()
	}
}

// CodeEditor mounts a native editor and returns its actual input element for
// Focus, Ref and command routing. Keep one non-nil State per mounted view.
// Different states can share a Buffer. Use ui.DynamicOn for a change of State.
// A nil Buffer is initialized once. The editor never writes a file or marks it
// saved. Height sizes only the input. Host renderers take precedence over the
// default find and line panels. Set renderers before mounting. The panel
// bindings and default font family live until unmount. Explicit host changes
// survive cleanup. Call State.Refresh after programmatic caret moves.
func CodeEditor(st *editor.State, o Options) ui.Element {
	if st == nil {
		panic("codeeditor: CodeEditor requires a non-nil *editor.State")
	}
	if st.Buffer == nil {
		st.Buffer = editor.NewBuffer("")
	}
	c := ui.Current()
	v := &view{
		st: st, o: o, c: c, hidden: c.WindowHidden(),
		changed: ui.NewSignal(uint64(0)),
		probe:   paintutil.NewHostProbe(false, nil, nil),
		find:    ui.NewSignal[*editor.FindBar](nil).OwnedWrite(),
		line:    ui.NewSignal[*editor.GoToLineBar](nil).OwnedWrite(),
	}
	v.version = ui.NewMemoFunc(func() *source {
		revision := v.revision()
		version := st.Version()
		return &source{owner{st.Buffer, revision}, version}
	}, func(a, b *source) bool { return *a == *b })
	v.modified = ui.NewMemo(func() bool {
		v.version.Get()
		return v.dirty()
	})
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Disabled(v.disabled)
	app := v.appearance(root)
	root.Children(func() {
		theme.WithAppearance(func() *theme.Appearance { return &app.Get().face }, func() {
			tok := theme.TokensOf()
			frame := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip), s.Background(s.Palette.Background),
				s.Dynamic(func() s.Attr {
					if readers.Resolve(o.Frameless, o.FramelessFunc) {
						return s.Attr{}
					}
					return s.Of(s.BorderWidth(theme.BorderWidthBase), s.BorderColor(s.Palette.Border), s.Radius(tok.Get().Radius.Card))
				}))
			if o.OnSave != nil {
				frame.OnShortcut(ui.Ctrl, ui.KeyS, v.save).OnShortcut(ui.Cmd, ui.KeyS, v.save)
			}
			frame.Children(func() {
				ui.Show(func() bool { return !readers.Resolve(o.HideHeader, o.HideHeaderFunc) }, v.header)
				ui.Show(func() bool { return readers.Resolve(o.Controls, o.ControlsFunc) }, v.toolbar)
				v.mount(frame, app)
				ui.Show(func() bool { return !readers.Resolve(o.HideStatus, o.HideStatusFunc) }, v.status)
			})
		}).Style(s.Width(s.Fill), s.MinWidth(0))
	})
	v.bindInput(root)
	return v.input
}

func (v *view) mount(frame ui.Element, app ui.Reader[*appearance]) {
	st := v.st
	v.installRenderers(frame)
	a := app.Peek()
	st.Theme = a.syntax
	st.ReadOnly = ui.Untrack(v.readOnly)
	font := st.Font.Family
	if font == "" {
		st.Font.Family = a.font
		v.installedFont = a.font
	}
	v.input = editor.View(st).Direction(ui.LeftToRight).Label(v.label).Style(
		s.Width(s.Fill), s.MinWidth(0), s.Dynamic(func() s.Attr {
			height := readers.Resolve(v.o.Height, v.o.HeightFunc)
			if !(height > 0 && height <= math.MaxFloat32) {
				height = 320
			}
			return s.Height(height)
		}))
	v.bindAvailability()
	type config struct {
		app      *appearance
		revision uint64
		readOnly bool
	}
	readers.WatchSnapshot(func() config { return config{app.Get(), v.revision(), v.readOnly()} }, func(next, prev config) {
		if prev.app == nil {
			return
		}
		if font == "" && st.Font.Family == prev.app.font {
			st.Font.Family = next.app.font
			v.installedFont = next.app.font
		}
		st.Theme = next.app.syntax
		st.ReadOnly = next.readOnly
		st.Refresh()
	})
}
