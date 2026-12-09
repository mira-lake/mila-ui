package codeeditor

import (
	"math"
	"reflect"
	"strconv"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures an editing surface around a retained native
// editor.State. The host owns the buffer, language, editing options and service
// callbacks. OnSave is an intent, not a persistence receipt. Modified overrides
// Buffer.Modified when a versioned host owns a different saved baseline. A
// non-nil Modified is used without querying Buffer.Modified. Frameless omits
// the outer border and corner radius for edge-to-edge embedding inside a host
// panel.
type Options struct {
	Title, Label                                      string
	Height                                            float32
	Style                                             codeblock.CodeStyle
	ColorMode                                         codeblock.CodeColorMode
	Theme                                             *editor.Theme
	Controls, Copy, HideHeader, HideStatus, Frameless bool
	Modified                                          *bool
	OnSave                                            func()
	SaveDisabled                                      bool
	Actions                                           func()
}

type codeEditorLocal struct {
	positionBuffer                *editor.Buffer
	positionVersion               uint64
	positionOffset                int
	positionLocale, positionLabel string
	appearance                    codeblock.AppearanceState
	numbersOwner                  *editor.State
	numbersMode                   editor.LineNumbers
	copyBuffer                    *editor.Buffer
	copyBufferGen                 uint64
	hostWidth                     float32
	renderFindBar                 func(*ui.Context, ui.Element, *editor.FindBar)
}

func (l *codeEditorLocal) overlayFindBar(c *ui.Context, bar ui.Element, f *editor.FindBar) {
	codechrome.OverlayFindBar(c, bar, f, l.hostWidth)
}

// CodeEditor builds one native editing view. Keep s and its Buffer outside
// rendering, with a stable UI key per document and view. It never replaces the
// buffer from a source string, clears undo, writes a file or marks a save done.
// The return value is the actual native editor element for focus, handles and
// current-build configuration. The frame fills its parent; Height sizes the body.
// Native options and callbacks remain available directly on s. Library find and
// go-to-line faces are installed only when the caller has supplied none.
// A buffer replacement followed by LineTop or SetScrollY outside a build can
// use the native default family until the next build applies the window font.
func CodeEditor(c *ui.Context, s *editor.State, o Options) ui.Element {
	if s == nil {
		panic("codeeditor: CodeEditor requires a non-nil *editor.State")
	}
	if s.Buffer == nil {
		s.Buffer = editor.NewBuffer("")
	}
	if s.RenderFindBar == nil {
		s.RenderFindBar = codeEditorFindBar
	}
	if s.RenderGoToLine == nil {
		s.RenderGoToLine = codechrome.GoToLine
	}
	label := o.Label
	if label == "" {
		label = s.Label
	}
	if label == "" {
		label = o.Title
	}
	if label == "" {
		label = i18n.Text(c, "codeEditorContent", nil)
	}
	root := ui.Column(c).FillWidth().MinWidth(0)
	var input ui.Element
	local := ui.Local(root, "code-editor", func() codeEditorLocal { return codeEditorLocal{} })
	if local.numbersOwner != s {
		local.numbersOwner, local.numbersMode = s, editor.LineNumbersOn
	}
	app, syntax := local.appearance.Resolve(c, o.Style, o.ColorMode, o.Theme)
	face := app.Theme
	previousFont := s.Font
	if s.Font.Family == "" {
		s.Font.Family = theme.TokensOf(c).Typography.MonoFont
	}
	defer func() { s.Font = previousFont }()
	s.Theme = syntax
	modified := false
	if !s.ReadOnly && (!o.HideStatus || (o.OnSave != nil && !o.SaveDisabled)) {
		if o.Modified != nil {
			modified = *o.Modified
		} else {
			modified = s.Buffer.Modified()
		}
	}
	if o.HideStatus {
		local.positionBuffer = nil
	}
	height := o.Height
	if !(height > 0) || math.IsInf(float64(height), 1) {
		height = 320
	}
	canSave := o.OnSave != nil && !o.SaveDisabled && !s.ReadOnly && modified
	root.Children(func() {
		frame := theme.WithAppearance(c.Key("frame"), &app, nil).FillWidth().MinWidth(0).Clip()
		if !o.Frameless {
			frame.Border(1, face.Border).Radius(theme.TokensOf(c).Radius.Card)
		}
		if o.OnSave != nil {
			save := func() {
				if canSave {
					o.OnSave()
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
			local.hostWidth = frame.Bounds().W
			restoreFind := false
			origFind := s.RenderFindBar
			if origFind != nil && reflect.ValueOf(origFind).Pointer() == defaultCodeEditorFindBarPtr {
				if local.renderFindBar == nil {
					local.renderFindBar = local.overlayFindBar
				}
				restoreFind = true
				s.RenderFindBar = local.renderFindBar
			}
			if o.Controls {
				var panels codechrome.PanelParts
				input, panels = codechrome.ViewWithPanels(c.Key("code-editor-view"), s)
				panels.Bind(c, s, find, replace, line)
			} else {
				input = editor.View(c.Key("code-editor-view"), s)
			}
			if restoreFind {
				s.RenderFindBar = origFind
			}
			input.Label(label).FillWidth().MinWidth(0).Height(height)
			if !o.HideStatus {
				codeEditorStatus(c, s, local, modified)
			}
		})
	})
	return input
}

func codeEditorHeader(c *ui.Context, s *editor.State, o Options, canSave bool) {
	t := c.Theme()
	ui.Row(c.Key("header")).FillWidth().MinWidth(0).MinHeight(36).Padding(4, 8).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, icons.FileCode()).Size(14, 14).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
		title := o.Title
		if title == "" {
			title = i18n.Text(c, "codeEditorContent", nil)
		}
		ui.Text(c, title).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(500).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Clip().Tooltip(title)
		language := i18n.Text(c, "codeBlockPlain", nil)
		if l := s.Buffer.Language(); l != nil {
			language = l.Name
		}
		ui.Text(c, language).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted).MinWidth(0).MaxWidth(90).SingleLine().Ellipsis("…").Clip().Tooltip(language)
		if o.Actions != nil {
			ui.Row(c.Key("host")).Gap(2).Shrink(0).Children(func() { o.Actions() })
		}
		if o.OnSave != nil {
			codechrome.QuietTool(c.Key("save"), i18n.Text(c, "codeEditorSave", nil), icons.Save()).Disabled(!canSave).OnClick(o.OnSave)
		}
	})
}

func codeEditorToolbar(c *ui.Context, s *editor.State, local *codeEditorLocal, copyEnabled bool) (find, replace, line ui.Element) {
	ui.Row(c.Key("tools")).FillWidth().MinWidth(0).MinHeight(32).Padding(3, 8).Gap(2).Wrap().AlignItems(ui.Center).Children(func() {
		button := func(key, label string, glyph *ui.SVG, on, disabled bool, run func()) ui.Element {
			b := codechrome.QuietTool(c.Key(key), label, glyph).Disabled(disabled)
			if on {
				codechrome.StyleActiveTool(c, b, .1)
			}
			b.OnClick(run)
			return b
		}
		command := func(key, label string, glyph *ui.SVG, disabled bool, cmd editor.Command) {
			button(key, i18n.Text(c, label, nil), glyph, false, disabled, func() { s.Run(cmd) })
		}
		command("undo", "codeEditorUndo", icons.Undo2(), s.ReadOnly || !s.Buffer.CanUndo(), editor.Undo)
		command("redo", "codeEditorRedo", icons.Redo2(), s.ReadOnly || !s.Buffer.CanRedo(), editor.Redo)
		find = button("find", i18n.Text(c, "codeBlockFind", nil), icons.Search(), false, false, nil)
		replace = button("replace", i18n.Text(c, "codeEditorReplace", nil), icons.Replace(), false, s.ReadOnly, nil)
		line = button("line", i18n.Text(c, "codeEditorGoToLine", nil), icons.ListStart(), false, false, nil)
		button("wrap", i18n.Text(c, "codeBlockWrap", nil), icons.WrapText(), s.SoftWrap, false, func() { s.SoftWrap = !s.SoftWrap })
		button("numbers", i18n.Text(c, "codeBlockNumbers", nil), icons.ListOrdered(), s.LineNumbers != editor.LineNumbersOff, false, func() {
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
			if local.copyBuffer != s.Buffer {
				local.copyBuffer = s.Buffer
				local.copyBufferGen++
			}
			codechrome.CopyBufferTool(c.Key("ce-copy-"+strconv.FormatUint(local.copyBufferGen, 16)), s.Buffer, "codeEditorCopy", "codeEditorCopied")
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
		local.positionLabel = i18n.Text(c, "codeEditorPosition", map[string]any{"line": pos.Line + 1, "column": column + 1})
		local.positionBuffer, local.positionVersion, local.positionOffset, local.positionLocale = s.Buffer, version, offset, c.Locale()
	}
	ui.Row(c.Key("status")).FillWidth().MinWidth(0).MinHeight(26).Padding(3, 8).Gap(8).AlignItems(ui.Center).Children(func() {
		label := i18n.Text(c, "codeEditorUnmodified", nil)
		if modified {
			label = i18n.Text(c, "codeEditorModified", nil)
		}
		if s.ReadOnly {
			label = i18n.Text(c, "codeEditorReadOnly", nil)
		}
		ui.Text(c, label).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted).Role(ui.RoleStatus)
		ui.Spacer(c)
		ui.Text(c, local.positionLabel).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted).SingleLine()
	})
}

var defaultCodeEditorFindBarPtr = reflect.ValueOf(codeEditorFindBar).Pointer()

func codeEditorFindBar(c *ui.Context, bar ui.Element, f *editor.FindBar) {
	codechrome.OverlayFindBar(c, bar, f, 0)
}
