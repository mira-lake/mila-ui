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
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderHeader(v *view) {
	language := func() string {
		v.revision()
		if b := v.st.Buffer; b != nil {
			if l := b.Language(); l != nil {
				return l.Name
			}
		}
		return v.text("codeBlockPlain")
	}
	var saveSlot func()
	if v.o.OnSave != nil {
		saveSlot = func() {
			v.tool("codeEditorSave", icons.Save(), func() bool { return v.saveDisabled() || !v.modified.Get() }, func() { v.save() })
		}
	}
	codechrome.Header(codechrome.HeaderOptions{
		Title:     func() string { return v.title() },
		Subtitle:  language,
		NoDivider: true,
		Leading: func() {
			ui.Icon(icons.FileCode()).Style(s.Size(14), s.TextColor(s.Palette.TextMuted), s.Shrink(0)).AccessHidden(true)
		},
		Tools:   v.o.Actions,
		Actions: saveSlot,
	}).Disabled(v.inputDisabled.Get)
}

func (v *view) allowTool(b ui.Element) func() bool {
	rejected := mount.GuardTargetRelease(b, func() func() bool {
		ui.Flush()
		atGen := v.generation
		atOwner := owner{v.st.Buffer, v.revisionPeek()}
		atAvail := v.available()
		return func() bool {
			ui.Flush()
			return atAvail &&
				v.available() &&
				v.generation == atGen &&
				v.owner == atOwner
		}
	})
	return func() bool {
		if rejected() {
			return false
		}
		return b.Valid() && v.available()
	}
}

func (v *view) tool(labelKey string, glyph *ui.SVG, disabled func() bool, run func()) ui.Element {
	b := codechrome.QuietTool(i18n.Live(v.c, labelKey), glyph)
	if disabled != nil {
		blocked := ui.NewMemo(disabled)
		readers.WatchBool(blocked.Get, func(dis bool, _ bool) {
			if dis && ui.Untrack(b.Focused) {
				// Let the host's posted focus change run before disabling
				// the tool removes the evidence of who owned focus.
				v.c.Post(func() {
					if !b.Valid() || !blocked.Peek() {
						return
					}
					focused := b.Focused()
					b.Disabled(true)
					if focused {
						v.focusIfVacant(v.input)
					}
				})
				return
			}
			b.Disabled(dis)
		})
	}
	allow := v.allowTool(b)
	return b.OnClick(func() {
		if allow() && (disabled == nil || !ui.Untrack(disabled)) {
			run()
		}
	})
}

func (v *view) panelButton(labelKey string, cmd editor.Command, on func() bool, toggle func(editor.Command)) {
	var disabled func() bool
	glyph := icons.Search()
	switch cmd {
	case editor.FindReplace:
		glyph = icons.Replace()
		disabled = func() bool { return v.readOnly() }
	case editor.GoToLine:
		glyph = icons.ListStart()
	}
	b := v.tool(labelKey, glyph, disabled, func() { toggle(cmd) }).Checked(on).Expanded(on)
	codechrome.StyleActiveToolWhen(b, on, .1)
}

func (v *view) run(cmd editor.Command) {
	if v.st.Run(cmd) {
		v.st.Refresh()
		if buf := v.st.Buffer; buf != nil {
			v.syncSharedPeers(buf, buf.Version())
		}
	}
}

func renderToolbar(v *view) {
	st := v.st
	ui.Row().
		Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(32), s.Padding(3, 8), s.Gap(2), s.Wrap(true), s.Align(s.Center)).
		Disabled(v.inputDisabled.Get).
		Children(func() {
			v.tool("codeEditorUndo", icons.Undo2(), func() bool { return v.readOnly() || !v.source().buffer.CanUndo() }, func() { v.run(editor.Undo) })
			v.tool("codeEditorRedo", icons.Redo2(), func() bool { return v.readOnly() || !v.source().buffer.CanRedo() }, func() { v.run(editor.Redo) })
			v.panelTools()
			toggle := func(key string, glyph *ui.SVG, active func() bool, change func()) {
				on := func() bool { v.revision(); v.changed.Get(); return active() }
				b := v.tool(key, glyph, nil, func() {
					change()
					st.Refresh()
					v.refreshTools()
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
			v.tool("codeEditorFoldAll", icons.FoldVertical(), noFolding, func() { v.run(editor.FoldAll) })
			v.tool("codeEditorUnfoldAll", icons.UnfoldVertical(), noFolding, func() { v.run(editor.UnfoldAll) })
			if v.o.Copy {
				renderCopyTool(v)
			}
		})
}

func renderCopyTool(v *view) {
	style := button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true}
	status := ui.NewSignal(clipboard.Idle).OwnedWrite()
	idle := i18n.Live(v.c, "codeEditorCopy")
	copied := i18n.Live(v.c, "codeEditorCopied")
	failed := i18n.Live(v.c, "copyFailed")
	label := func() string {
		switch status.Get() {
		case clipboard.Succeeded:
			return copied()
		case clipboard.Failed:
			return failed()
		}
		return idle()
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
	b := button.Button(label, button.Options{Style: style, Icon: glyph}).KeepFocus()
	receipt := clipboard.Bind(b, func() string { return v.st.Buffer.String() }, clipboard.Options[uint64]{
		Source:   v.version,
		Duration: 2 * time.Second,
		Allow:    v.allowTool(b),
	})
	readers.WatchInt(func() int { return int(receipt.Get()) }, func(next, _ int) {
		status.Set(clipboard.Status(next))
	})
	codechrome.StyleActiveToolWhen(b, func() bool { return status.Get() == clipboard.Succeeded }, .1)
}

// Keep the last caret as a checkpoint so moving along a long line only
// visits the intervening chunks. Byte offsets belong to one snapshot.
type columnCounter struct {
	buffer              *editor.Buffer
	version             uint64
	line, offset, runes int
}

func (c *columnCounter) count(b *editor.Buffer, pos editor.Pos) int {
	text := b.Snapshot()
	start := text.LineStart(pos.Line)
	if c.buffer != b || c.version != text.Version() || c.line != pos.Line {
		*c = columnCounter{buffer: b, version: text.Version(), line: pos.Line, offset: start}
	}
	end := min(start+max(0, pos.Col), text.LineEnd(pos.Line))
	from := c.offset
	if end-start < from-end {
		from = start
		c.runes = 0
	}
	delta := 0
	text.Chunks(min(from, end), max(from, end), func(chunk string) bool {
		delta += utf8.RuneCountInString(chunk)
		return true
	})
	if end < from {
		delta = -delta
	}
	c.runes += delta
	c.offset = end
	return c.runes
}

func renderStatus(v *view) {
	var column columnCounter
	// Find can select a result during layout, after native change
	// notifications. Only the position label needs another read.
	var shown editor.Pos
	var moved ui.Signal[struct{}]
	ui.AfterFrame(func() {
		if v.find != nil && mounted[v.st] == v && ui.Untrack(v.st.CursorPos) != shown {
			moved.Notify()
		}
	})
	tok := theme.TokensOf()
	caption := s.Of(paintutil.CaptionSize(tok), s.TextColor(s.Palette.TextMuted))
	ui.Row().
		Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(26), s.Padding(3, 8), s.Gap(8), s.Align(s.Center)).
		Disabled(v.inputDisabled.Get).
		Children(func() {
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
				moved.Get()
				pos := v.st.CursorPos()
				shown = pos
				col := column.count(v.st.Buffer, pos)
				return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "codeEditorPosition", map[string]any{"line": pos.Line + 1, "column": col + 1})
			}).Style(caption, s.SingleLine(true))
		})
}
