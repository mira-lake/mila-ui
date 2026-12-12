package codeeditor

import (
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (v *view) header() {
	tok := theme.TokensOf()
	ui.Row().ObserveInput(v.observeTools).Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(36), s.Padding(4, 8), s.Gap(6), s.Align(s.Center)).Children(func() {
		ui.Icon(icons.FileCode()).Style(s.Size(14), s.TextColor(s.Palette.TextMuted), s.Shrink(0)).AccessHidden(true)
		truncate := s.Of(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.Overflow(s.Clip))
		ui.Text(v.title).Style(truncate, s.FontSize(func() float32 { return tok.Get().Typography.Body }), s.FontWeight(s.Medium), s.Grow(1)).Tooltip(v.title)
		language := func() string {
			v.revision()
			if b := v.st.Buffer; b != nil {
				if l := b.Language(); l != nil {
					return l.Name
				}
			}
			return v.text("codeBlockPlain")
		}
		ui.Text(language).Style(truncate, s.FontSize(func() float32 { return tok.Get().Typography.Caption }), s.TextColor(s.Palette.TextMuted), s.MaxWidth(90)).Tooltip(language)
		if v.o.Actions != nil {
			ui.Row().Style(s.Gap(2), s.Shrink(0)).Children(v.o.Actions)
		}
		if v.o.OnSave != nil {
			v.tool("codeEditorSave", icons.Save(), func() bool { return v.saveDisabled() || !v.modified.Get() }, v.save)
		}
	})
}

// The window holds a pointer and a Space activation independently. Only
// the original primary press can click, even if another button took capture.
type toolPress struct {
	pointer, space uint64
	over, reject   bool
}

// Observe releases on the row, leaving each button's input hooks free.
// A captured pointer may release after the row stopped taking input.
func (v *view) observeTools(ev ui.InputEvent) {
	p := &v.tools
	switch ev.Kind {
	case ui.InputPointerUp:
		p.over = ev.Button == 0 && !ev.Canceled
	case ui.InputKeyDown:
		if ev.Key == ui.KeySpace && ev.Mods == 0 && !ev.Repeat {
			p.space = v.generation
		}
		if ev.Key == ui.KeyEnter {
			p.reject = false
		}
	case ui.InputKeyUp:
		if ev.Key == ui.KeySpace {
			p.reject = p.space != 0 && p.space != v.generation
			p.space = 0
		}
	}
}

func (v *view) guard(b ui.Element) func() bool {
	p := &v.tools
	b.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			p.over, p.pointer = false, 0
			if ev.Button == 0 {
				p.pointer = v.generation
			}
		case ui.PointerRelease:
			p.reject = ev.Button == 0 && (!p.over || p.pointer != v.generation)
			p.pointer = 0
		case ui.PointerCancel:
			p.pointer = 0
		}
	})
	return func() bool {
		if p.reject {
			p.reject = false
			return false
		}
		return v.available()
	}
}

func (v *view) tool(label string, glyph *ui.SVG, disabled func() bool, run func()) ui.Element {
	b := codechrome.QuietTool(func() string { return v.text(label) }, glyph)
	if disabled != nil {
		b.Disabled(disabled)
	}
	allow := v.guard(b)
	return b.OnClick(func() {
		if allow() && (disabled == nil || !disabled()) {
			run()
		}
	})
}

func (v *view) panelButton(label string, cmd editor.Command, on func() bool, toggle func(editor.Command)) {
	var disabled func() bool
	glyph := icons.Search()
	switch cmd {
	case editor.FindReplace:
		glyph = icons.Replace()
		disabled = v.readOnly
	case editor.GoToLine:
		glyph = icons.ListStart()
	}
	b := v.tool(label, glyph, disabled, func() { toggle(cmd) }).Checked(on).Expanded(on)
	codechrome.StyleActiveToolWhen(b, on, .1)
}

func (v *view) toolbar() {
	st := v.st
	ui.Row().ObserveInput(v.observeTools).Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(32), s.Padding(3, 8), s.Gap(2), s.Wrap(true), s.Align(s.Center)).Children(func() {
		v.tool("codeEditorUndo", icons.Undo2(), func() bool { return v.readOnly() || !v.version.Get().buffer.CanUndo() }, func() { st.Run(editor.Undo) })
		v.tool("codeEditorRedo", icons.Redo2(), func() bool { return v.readOnly() || !v.version.Get().buffer.CanRedo() }, func() { st.Run(editor.Redo) })
		v.panelTools()
		toggle := func(key string, glyph *ui.SVG, active func() bool, change func()) {
			on := func() bool { v.revision(); v.changed.Get(); return active() }
			b := v.tool(key, glyph, nil, func() {
				change()
				st.Refresh()
				v.changed.Set(v.changed.Peek() + 1)
			}).Checked(on)
			codechrome.StyleActiveToolWhen(b, on, .1)
		}
		toggle("codeBlockWrap", icons.WrapText(), func() bool { return st.SoftWrap }, func() { st.SoftWrap = !st.SoftWrap })
		toggle("codeBlockNumbers", icons.ListOrdered(), func() bool { return st.LineNumbers != editor.LineNumbersOff }, func() {
			if st.LineNumbers == editor.LineNumbersOff {
				st.LineNumbers = v.numbers
			} else {
				v.numbers = st.LineNumbers
				st.LineNumbers = editor.LineNumbersOff
			}
		})
		noFolding := func() bool { v.revision(); return st.NoFolding }
		v.tool("codeEditorFoldAll", icons.FoldVertical(), noFolding, func() { st.Run(editor.FoldAll) })
		v.tool("codeEditorUnfoldAll", icons.UnfoldVertical(), noFolding, func() { st.Run(editor.UnfoldAll) })
		ui.Show(func() bool { return readers.Resolve(v.o.Copy, v.o.CopyFunc) }, v.copyTool)
	})
}

func (v *view) copyTool() {
	style := button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true}
	// The button reads its label and glyph before Bind can attach the receipt.
	status := ui.NewSignal(clipboard.Idle).OwnedWrite()
	label := func() string {
		switch status.Get() {
		case clipboard.Succeeded:
			return v.text("codeEditorCopied")
		case clipboard.Failed:
			return v.text("copyFailed")
		}
		return v.text("codeEditorCopy")
	}
	glyph := func() *ui.SVG {
		switch status.Get() {
		case clipboard.Succeeded:
			return icons.Check()
		case clipboard.Failed:
			return icons.TriangleAlert()
		}
		return icons.Copy()
	}
	b := button.Button(label, button.Options{Style: style, IconFunc: glyph}).KeepFocus()
	receipt := clipboard.Bind(b, func() string { return v.st.Buffer.String() }, clipboard.Options[source]{
		Source: v.version, Duration: 2 * time.Second, Allow: v.guard(b),
	})
	readers.WatchSnapshot(receipt.Get, func(next, _ clipboard.Status) { status.Set(next) })
	codechrome.StyleActiveToolWhen(b, func() bool { return status.Get() == clipboard.Succeeded }, .1)
}

func (v *view) status() {
	tok := theme.TokensOf()
	caption := s.Of(s.FontSize(func() float32 { return tok.Get().Typography.Caption }), s.TextColor(s.Palette.TextMuted))
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(26), s.Padding(3, 8), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text(func() string {
			if v.readOnly() {
				return v.text("codeEditorReadOnly")
			}
			if v.modified.Get() {
				return v.text("codeEditorModified")
			}
			return v.text("codeEditorUnmodified")
		}).Role(ui.RoleStatus).Style(caption)
		ui.Spacer()
		ui.Text(func() string {
			v.revision()
			pos := v.st.CursorPos()
			line := v.st.Buffer.Line(pos.Line)
			column := utf8.RuneCountInString(line[:min(max(0, pos.Col), len(line))])
			return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "codeEditorPosition", map[string]any{"line": pos.Line + 1, "column": column + 1})
		}).Style(caption, s.SingleLine(true))
	})
}
