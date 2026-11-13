package mila

import (
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/icons"
)

// CodeEditorOptions configures an editing surface around a retained native
// editor.State. The host owns the buffer, language, editing options and service
// callbacks. Save is an intent, not a persistence receipt. Modified overrides
// Buffer.Modified when a versioned host owns a different saved baseline.
type CodeEditorOptions struct {
	Title, Label                           string
	Height                                 float32
	Style                                  CodeStyle
	ColorMode                              CodeColorMode
	Theme                                  *editor.Theme
	Controls, Copy, HideHeader, HideStatus bool
	Modified                               *bool
	Save                                   func()
	SaveDisabled                           bool
	Actions                                func(*ui.Context)
}

type codeEditorLocal struct {
	positionBuffer                *editor.Buffer
	positionVersion               uint64
	positionOffset                int
	positionLocale, positionLabel string
	appearance                    codeAppearanceState
	copiedAt                      time.Time
	copiedVersion                 uint64
	copied                        bool
	numbersMode                   editor.LineNumbers
}

// CodeEditor builds one native editing view. Keep s and its Buffer outside
// rendering, with a stable UI key per document and view. It never replaces the
// buffer from a source string, clears undo, writes a file or marks a save done.
// The return value is the actual native editor element for focus, handles and
// current-build configuration. The frame fills its parent; Height sizes the body.
// Native options and callbacks remain available directly on s. Library find and
// go-to-line faces are installed only when the caller has supplied none.
func CodeEditor(c *ui.Context, s *editor.State, o CodeEditorOptions) ui.Element {
	if s.Buffer == nil {
		s.Buffer = editor.NewBuffer("")
	}
	if s.RenderFindBar == nil {
		s.RenderFindBar = codeFindBar
	}
	if s.RenderGoToLine == nil {
		s.RenderGoToLine = codeGoToLine
	}
	if o.Label != "" {
		s.Label = o.Label
	} else if s.Label == "" {
		s.Label = o.Title
		if s.Label == "" {
			s.Label = componentText(c, "codeEditorContent", nil)
		}
	}
	root := ui.Column(c).FillWidth().MinWidth(0)
	var input ui.Element
	local := ui.Local(root, "code-editor", func() codeEditorLocal { return codeEditorLocal{} })
	face, syntax := local.appearance.resolve(c.Theme(), o.Style, o.ColorMode, o.Theme)
	s.Theme = syntax
	modified := s.Buffer.Modified()
	if o.Modified != nil {
		modified = *o.Modified
	}
	height := o.Height
	if height <= 0 {
		height = 320
	}
	canSave := o.Save != nil && !o.SaveDisabled && !s.ReadOnly && modified
	root.Children(func() {
		frame := ui.Themed(c.Key("frame"), face).FillWidth().MinWidth(0).Border(1, face.Border).Radius(8).Clip()
		if o.Save != nil {
			save := func() {
				if canSave {
					o.Save()
				}
			}
			frame.OnShortcut(ui.Ctrl, ui.KeyS, save).OnShortcut(ui.Cmd, ui.KeyS, save)
		}
		frame.Children(func() {
			var find, replace, line ui.Element
			if !o.HideHeader {
				codeEditorHeader(c, s, o, canSave)
			}
			if o.Controls {
				find, replace, line = codeEditorToolbar(c, s, local, o.Copy)
			}
			if o.Controls {
				var panels codePanelParts
				input, panels = codeViewWithPanels(c.Key("editor"), s)
				panels.bind(c, s, find, replace, line)
			} else {
				input = editor.View(c.Key("editor"), s)
			}
			input.FillWidth().MinWidth(0).Height(height)
			if !o.HideStatus {
				codeEditorStatus(c, s, local, modified)
			}
		})
	})
	return input
}

func codeEditorHeader(c *ui.Context, s *editor.State, o CodeEditorOptions, canSave bool) {
	t := c.Theme()
	ui.Row(c.Key("header")).FillWidth().MinWidth(0).MinHeight(36).Padding(4, 8).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, icons.FileCode()).Size(14, 14).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
		title := o.Title
		if title == "" {
			title = componentText(c, "codeEditorContent", nil)
		}
		ui.Text(c, title).FontSize(FontBody).FontWeight(500).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Clip().Tooltip(title)
		language := componentText(c, "codeBlockPlain", nil)
		if l := s.Buffer.Language(); l != nil {
			language = l.Name
		}
		ui.Text(c, language).FontSize(FontCaption).TextColor(t.TextMuted).MinWidth(0).MaxWidth(90).SingleLine().Ellipsis("…").Clip().Tooltip(language)
		if o.Actions != nil {
			ui.Row(c.Key("host")).Gap(2).Shrink(0).Children(func() { o.Actions(c) })
		}
		if o.Save != nil {
			IconButton(c.Key("save"), componentText(c, "codeEditorSave", nil), icons.Save(), ButtonStyle{Variant: Quiet, Size: Small}).Size(24, 24).KeepFocus().Disabled(!canSave).OnClick(o.Save)
		}
	})
}

func codeEditorToolbar(c *ui.Context, s *editor.State, local *codeEditorLocal, copyEnabled bool) (find, replace, line ui.Element) {
	t := c.Theme()
	services, now := c.Services(), c.Now()
	ui.Row(c.Key("tools")).FillWidth().MinWidth(0).MinHeight(32).Padding(3, 8).Gap(2).AlignItems(ui.Center).Children(func() {
		button := func(key, label string, glyph *ui.SVG, on, disabled bool, run func()) ui.Element {
			b := IconButton(c.Key(key), label, glyph, ButtonStyle{Variant: Quiet, Size: Small}).Size(24, 24).KeepFocus().Disabled(disabled)
			if on {
				b.Background(t.Accent.Alpha(.1)).TextColor(t.Accent)
			}
			b.OnClick(run)
			return b
		}
		command := func(key, label string, glyph *ui.SVG, disabled bool, cmd editor.Command) {
			button(key, componentText(c, label, nil), glyph, false, disabled, func() { s.Run(cmd) })
		}
		command("undo", "codeEditorUndo", icons.Undo2(), s.ReadOnly || !s.Buffer.CanUndo(), editor.Undo)
		command("redo", "codeEditorRedo", icons.Redo2(), s.ReadOnly || !s.Buffer.CanRedo(), editor.Redo)
		find = button("find", componentText(c, "codeBlockFind", nil), icons.Search(), false, false, nil)
		replace = button("replace", componentText(c, "codeEditorReplace", nil), icons.Replace(), false, s.ReadOnly, nil)
		line = button("line", componentText(c, "codeEditorGoToLine", nil), icons.ListStart(), false, false, nil)
		button("wrap", componentText(c, "codeBlockWrap", nil), icons.WrapText(), s.SoftWrap, false, func() { s.SoftWrap = !s.SoftWrap })
		button("numbers", componentText(c, "codeBlockNumbers", nil), icons.ListOrdered(), s.LineNumbers != editor.LineNumbersOff, false, func() {
			if s.LineNumbers == editor.LineNumbersOff {
				s.LineNumbers = local.numbersMode
			} else {
				local.numbersMode = s.LineNumbers
				s.LineNumbers = editor.LineNumbersOff
			}
		})
		command("fold", "codeEditorFoldAll", icons.FoldVertical(), s.NoFolding, editor.FoldAll)
		command("unfold", "codeEditorUnfoldAll", icons.UnfoldVertical(), s.NoFolding, editor.UnfoldAll)
		if copyEnabled {
			copied := local.copied && local.copiedVersion == s.Buffer.Version() && now.Sub(local.copiedAt) < 2*time.Second
			label, glyph := componentText(c, "codeEditorCopy", nil), icons.Copy()
			if copied {
				label, glyph = componentText(c, "codeEditorCopied", nil), icons.Check()
				c.After(2*time.Second - now.Sub(local.copiedAt))
			}
			button("copy", label, glyph, copied, false, func() {
				services.WriteClipboard(s.Buffer.String())
				local.copied, local.copiedVersion, local.copiedAt = true, s.Buffer.Version(), now
			})
		}
	})
	return find, replace, line
}

func codeEditorStatus(c *ui.Context, s *editor.State, local *codeEditorLocal, modified bool) {
	t := c.Theme()
	offset, version := s.Cursor(), s.Buffer.Version()
	if local.positionBuffer != s.Buffer || local.positionVersion != version || local.positionOffset != offset || local.positionLocale != c.Locale() {
		pos := s.CursorPos()
		line := s.Buffer.Line(pos.Line)
		column := utf8.RuneCountInString(line[:min(max(0, pos.Col), len(line))])
		local.positionLabel = componentText(c, "codeEditorPosition", map[string]any{"line": pos.Line + 1, "column": column + 1})
		local.positionBuffer, local.positionVersion, local.positionOffset, local.positionLocale = s.Buffer, version, offset, c.Locale()
	}
	ui.Row(c.Key("status")).FillWidth().MinWidth(0).MinHeight(26).Padding(3, 8).Gap(8).AlignItems(ui.Center).Children(func() {
		label := componentText(c, "codeEditorUnmodified", nil)
		if modified {
			label = componentText(c, "codeEditorModified", nil)
		}
		if s.ReadOnly {
			label = componentText(c, "codeEditorReadOnly", nil)
		}
		ui.Text(c, label).FontSize(FontCaption).TextColor(t.TextMuted).Role(ui.RoleStatus)
		ui.Spacer(c)
		ui.Text(c, local.positionLabel).FontSize(FontCaption).TextColor(t.TextMuted).SingleLine()
	})
}
