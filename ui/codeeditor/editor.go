package codeeditor

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures an editing surface around a retained native editor.State.
// ReadOnly drives State.ReadOnly when non-nil; nil preserves State.ReadOnly.
// Modified supplies an authoritative dirty baseline without querying
// Buffer.Modified when non-nil; nil derives modified status from
// Buffer.Modified. OnSave is an intent only. Frameless omits the border and
// radius for embedding in another panel.
//
// Disable the editor by chaining native Element.Disabled on the returned
// editor element or an ancestor container.
type Options struct {
	// Title sets the header title text. Nil uses the localized default.
	Title prop.Text
	// Label sets the accessible name for the editor input.
	Label prop.Text
	// Height sets the input viewport height in DIPs when positive (320 by default).
	Height float32

	// Style selects the syntax color scheme for the editor surface.
	Style codeblock.CodeStyle
	// ColorMode pins light or dark mode for the editor surface.
	ColorMode codeblock.CodeColorMode
	// Theme optionally overrides the native syntax palette.
	Theme *editor.Theme

	// Controls shows the editing toolbar with undo/redo, find, replace,
	// go-to-line, wrap, line numbers, and folding tools.
	Controls bool
	// Copy adds a toolbar button that exports the normalized buffer text.
	Copy bool
	// HideHeader hides the header bar.
	HideHeader bool
	// HideStatus hides the bottom status bar.
	HideStatus bool
	// Frameless omits the outer frame border and corner radius.
	Frameless bool

	// ReadOnly optionally drives State.ReadOnly reactively; nil preserves State.ReadOnly.
	ReadOnly prop.Bool
	// Modified optionally supplies an authoritative modified baseline without
	// querying Buffer.Modified; nil derives status from Buffer.Modified.
	Modified prop.Bool
	// OnSave runs when the user invokes Save while editable, modified, and not SaveDisabled.
	OnSave func()
	// SaveDisabled disables save triggers while true.
	SaveDisabled prop.Bool
	// Actions builds optional host controls in the header.
	Actions func()

	// Revision publishes host changes that do not edit text, such as
	// replacing State.Buffer, setting fields or language, and calling MarkSaved.
	// Advance it after the changes. Each new revision invalidates outstanding
	// tool presses. Ordinary typing and selection track natively.
	Revision func() uint64
}

type view struct {
	st              *editor.State
	o               Options
	c               *ui.Context
	input           ui.Element
	disabledNow     func() bool
	inputDisabled   *ui.Signal[bool]
	version         *ui.Memo[uint64]
	current         source
	modified        *ui.Memo[bool]
	changed         *ui.Signal[uint64]
	owner           owner
	generation      uint64
	find            *editor.FindBar
	findRequested   bool
	line            *editor.GoToLineBar
	numbers         editor.LineNumbers
	installedFont   string
	release         func()
	restoreBindings func()
	root            ui.Element
	gate            *overlay.AvailabilityGate
	completion      *editor.CompletionMenu
	requested       source
	syncedVer       uint64
	panelMark       *ui.TextInputElement
	beforeBuffer    *editor.Buffer
	beforeMark      editor.Snapshot
}

type owner struct {
	buffer   *editor.Buffer
	revision uint64
}

type source struct {
	owner
	version uint64
}

func (v *view) refreshTools() {
	v.changed.Set(v.changed.Peek() + 1)
}

func (v *view) source() source {
	v.version.Get()
	return v.current
}

func (v *view) revision() uint64 {
	if v.o.Revision != nil {
		return v.o.Revision()
	}
	return 0
}

func (v *view) revisionPeek() uint64 {
	if v.o.Revision != nil {
		return ui.Untrack(v.o.Revision)
	}
	return 0
}

func (v *view) readOnly() bool {
	v.revision()
	return prop.BoolOr(v.o.ReadOnly, v.st.ReadOnly)
}

func bufferComposing(st *editor.State) bool {
	peerMarks.Get()
	if st.Composing() {
		return true
	}
	for other := range mounted {
		if other != st && other.Buffer == st.Buffer && other.Composing() {
			return true
		}
	}
	return false
}

func (v *view) saveDisabled() bool {
	v.version.Get()
	return bufferComposing(v.st) || prop.ReadBool(v.o.SaveDisabled)
}

func (v *view) text(key string) string { return i18n.TextFor(i18n.ResolveLocaleIn(v.c), key, nil) }

func (v *view) title() string {
	return prop.TextOr(v.o.Title, v.text("codeEditorContent"))
}

func (v *view) label() string {
	if label := prop.ReadText(v.o.Label); label != "" {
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
	if v.o.Modified != nil {
		return v.o.Modified()
	}
	return v.st.Buffer.Modified()
}

func (v *view) save() {
	ui.Flush()
	if v.available() && ui.Untrack(func() bool { return !v.saveDisabled() && v.dirty() }) {
		v.o.OnSave()
	}
}

// CodeEditor mounts a native editor and returns its actual input element for
// Focus, Ref, Disabled, and command routing. Keep one non-nil State per mounted
// view. Different states can share a Buffer. Use ui.DynamicOn for a change of
// State. A nil Buffer is initialized once. The editor never writes a file or
// marks it saved. Height sizes only the input. Host renderers take precedence
// over the default find and line panels. Set renderers before mounting. The
// panel bindings and default font family live until unmount. Explicit host
// changes survive cleanup. Call State.Refresh after programmatic caret moves.
func CodeEditor(st *editor.State, o Options) ui.Element {
	if st == nil {
		panic("codeeditor: CodeEditor requires a non-nil *editor.State")
	}
	if st.Buffer == nil {
		st.Buffer = editor.NewBuffer("")
	}
	c := ui.Current()
	v := &view{
		st: st, o: o, c: c,
		inputDisabled: ui.NewSignal(false).OwnedWrite(),
		changed:       ui.NewSignal(uint64(0)).OwnedWrite(),
	}
	v.version = readers.VersionMemo(func() bool {
		next := source{owner{st.Buffer, v.revision()}, st.Version()}
		if next == v.current {
			return false
		}
		v.current = next
		return true
	})
	v.modified = ui.NewMemo(func() bool {
		v.version.Get()
		return v.dirty()
	})
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	app := v.appearance(root)
	root.Children(func() {
		theme.WithAppearance(func() *theme.Appearance { return &app.Get().face }, func() {
			tok := theme.TokensOf()
			frame := ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Overflow(s.Clip),
				s.Background(s.Palette.Background),
				paintutil.CodeFrame(tok, o.Frameless, false),
			).Disabled(c.WindowHidden().Get)
			if o.OnSave != nil {
				saveAction := func() { v.save() }
				frame.OnShortcut(ui.Ctrl, ui.KeyS, saveAction).OnShortcut(ui.Cmd, ui.KeyS, saveAction)
			}
			frame.Children(func() {
				if !o.HideHeader {
					renderHeader(v)
				}
				if o.Controls {
					renderToolbar(v)
				}
				v.mount(frame, app)
				if !o.HideStatus {
					renderStatus(v)
				}
			})
		}).Style(s.Width(s.Fill), s.MinWidth(0))
	})
	v.bindInput(root)
	return v.input
}

func (v *view) mount(frame ui.Element, app ui.Reader[*appearance]) {
	st := v.st
	dock := findDock{inset: ui.NewSignal(float32(0)).OwnedWrite(), row: ui.NewSignal(float32(0)).OwnedWrite()}
	v.installRenderers(frame, dock)
	a := app.Peek()
	st.Theme = a.syntax
	st.ReadOnly = ui.Untrack(func() bool { return v.readOnly() })
	font := st.Font.Family
	if font == "" {
		st.Font.Family = a.font
		v.installedFont = a.font
	}
	height := v.o.Height
	if !(height > 0 && height <= math.MaxFloat32) {
		height = 320
	}
	readers.Untrack(func() {
		v.input = editor.View(st)
	})
	v.input.
		Direction(ui.LeftToRight).
		Label(func() string { return v.label() }).
		Style(s.Width(s.Fill), s.MinWidth(0), s.Height(height), s.Dynamic(func() s.Attr {
			if inset := dock.inset.Get(); inset > 0 {
				// Keep at least one row during a resize, before the panel
				// can return to the top and release the entire inset.
				return s.Of(s.PaddingBottom(inset), s.MinHeight(inset+dock.row.Get()))
			}
			return s.Of()
		}))
	v.bindAvailability(frame)

	lastBuffer := st.Buffer
	type cfgSnap struct {
		app *appearance
		rev uint64
		ro  bool
	}
	readers.WatchAny(func() any {
		return cfgSnap{
			app: app.Get(),
			rev: v.revision(),
			ro:  v.readOnly(),
		}
	}, func(nextRaw, prevRaw any) {
		next := nextRaw.(cfgSnap)
		prev, ok := prevRaw.(cfgSnap)
		if !ok || next.app == nil {
			return
		}
		if font == "" && prev.app != nil && st.Font.Family == prev.app.font {
			st.Font.Family = next.app.font
			v.installedFont = next.app.font
		}
		if v.line != nil && v.panelMark == nil && st.Buffer != lastBuffer && ui.Untrack(v.input.FocusWithin) {
			v.restoreLostFocus(v.input)
		}
		st.Theme = next.app.syntax
		st.ReadOnly = next.ro
		st.Refresh()
		// Refresh mirrors the native options back to the bar, including the old scope flag.
		if v.find != nil && st.Buffer != lastBuffer {
			v.find.InSelection().Set(false)
		}
		lastBuffer = st.Buffer
	})
}
