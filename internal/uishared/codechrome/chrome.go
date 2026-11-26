package codechrome

import (
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// codePanelParts exists only within one build and its native action callbacks.
// Derive visibility from native parts, so shortcuts, Escape and host renderers
// cannot leave a second open/closed model out of sync.
type PanelParts struct {
	find *editor.FindBar
	line *editor.GoToLineBar
}

// FindOpen reports whether the native view has mounted its find panel.
func (p PanelParts) FindOpen() bool { return p.find != nil }

func ViewWithPanels(c *ui.Context, s *editor.State) (ui.Element, PanelParts) {
	find, line := s.RenderFindBar, s.RenderGoToLine
	var observed PanelParts
	defer func() {
		s.RenderFindBar, s.RenderGoToLine = find, line
		// Native options retain these wrappers until the next build. They
		// must not retain the parts observed during this completed build.
		observed = PanelParts{}
	}()
	s.RenderFindBar = func(c *ui.Context, bar ui.Element, f *editor.FindBar) {
		observed.find = f
		if find != nil {
			find(c, bar, f)
		} else {
			editor.DefaultFindBar(c, bar, f)
		}
	}
	s.RenderGoToLine = func(c *ui.Context, bar ui.Element, g *editor.GoToLineBar) {
		observed.line = g
		if line != nil {
			line(c, bar, g)
		} else {
			editor.DefaultGoToLine(c, bar, g)
		}
	}
	e := editor.View(c, s)
	return e, observed
}

func (p PanelParts) Bind(c *ui.Context, s *editor.State, find, replace, line ui.Element) {
	active := func(button ui.Element, on bool) {
		button.Checked(on).Expanded(on)
		if on {
			StyleActiveTool(c, button, .1)
		}
	}
	active(find, p.find != nil)
	active(replace, p.find != nil && p.find.Replacing())
	active(line, p.line != nil)
	find.OnClick(func() {
		if p.find != nil {
			p.find.Close()
			return
		}
		if p.line != nil {
			p.line.Close()
		}
		s.Run(editor.Find)
	})
	replace.OnClick(func() {
		if p.find != nil && p.find.Replacing() {
			p.find.Close()
			return
		}
		if p.line != nil {
			p.line.Close()
		}
		s.Run(editor.FindReplace)
	})
	line.OnClick(func() {
		if p.line != nil {
			p.line.Close()
			return
		}
		if p.find != nil {
			p.find.Close()
		}
		s.Run(editor.GoToLine)
	})
}

// StyleActiveTool marks a checked code tool in its local appearance.
func StyleActiveTool(c *ui.Context, b ui.Element, alpha float32) {
	t := c.Theme()
	if theme.ModeOf(t) == theme.AppearanceBlack {
		b.Background(t.Background).Border(1, t.Focus.Alpha(.7)).TextColor(t.Focus)
		return
	}
	b.Background(t.Accent.Alpha(alpha)).TextColor(t.Accent)
}

// BindPanelFocus gives a press on panel whitespace a focus target before the
// enclosing editor. Tab skips the surface and Escape returns through the
// native panel's close action.
func BindPanelFocus(bar ui.Element, close func()) {
	bar.TabStop(false).OnShortcut(0, ui.KeyEscape, close)
}

type findBarLocal struct {
	wasOpen      bool
	wasReplacing bool
	focusReplace bool
	query        ui.Handle
	replace      ui.Handle
}

// FindBar builds the shared find controls with the editor's native bindings.
func FindBar(c *ui.Context, bar ui.Element, f *editor.FindBar) {
	t := c.Theme()
	local := ui.Local(bar, "find-bar-focus", func() findBarLocal { return findBarLocal{} })
	if local.wasOpen && !local.wasReplacing && f.Replacing() {
		local.focusReplace = true
	}
	BindPanelFocus(bar, f.Close)
	FindSurface(c, bar).Left(6).Right(6)
	bar.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Gap(4).AlignItems(ui.Center).Children(func() {
			queryEl := f.QueryInput(input.StyleInput(c, ui.TextInputBase(c.Key("query"), f.Query())).Height(28).FontSize(theme.FontLabel).Padding(0, 6).Grow(1).MinWidth(0).Background(t.Background)).Label(i18n.Text(c, "codeBlockQuery", nil)).Bind(&local.query)
			if local.wasOpen && local.wasReplacing && !f.Replacing() {
				queryEl.Focus()
			}
			if f.Replacing() {
				queryEl.OnShortcut(0, ui.KeyTab, func() { local.replace.Focus(c) })
			}
			if f.CanReplace() {
				replaceMode := QuietTool(c.Key("replace-mode"), i18n.Text(c, "codeEditorReplace", nil), icons.Replace()).Checked(f.Replacing()).Expanded(f.Replacing())
				if f.Replacing() {
					StyleActiveTool(c, replaceMode, .12)
				}
				replaceMode.OnClick(func() {
					next := !f.Replacing()
					if next {
						local.focusReplace = true
					}
					f.SetReplacing(next)
				})
			}
			QuietTool(c.Key("close"), i18n.Text(c, "codeBlockCloseFind", nil), icons.X()).OnClick(f.Close)
		})
		ui.Row(c).FillWidth().MinWidth(0).Gap(2).AlignItems(ui.Center).Children(func() {
			toggle := func(key, label, mark string, on *bool) {
				b := buttonpkg.StyleButton(c, ui.ToggleBase(c.Key(key), on), buttonpkg.Style{Variant: buttonpkg.Quiet, Size: buttonpkg.Small, IconOnly: true}).Size(quietToolSize, quietToolSize).KeepFocus().Label(label).Tooltip(label)
				if *on {
					StyleActiveTool(c, b, .12)
				}
				b.Children(func() { ui.Text(c, mark).FontSize(11).FontWeight(500) }).Center()
			}
			toggle("case", i18n.Text(c, "codeBlockMatchCase", nil), "Aa", f.CaseSensitive())
			toggle("word", i18n.Text(c, "codeBlockWholeWord", nil), "ab", f.WholeWord())
			toggle("regex", i18n.Text(c, "codeBlockRegex", nil), ".*", f.Regexp())
			toggle("selection", i18n.Text(c, "codeBlockInSelection", nil), "[ ]", f.InSelection())
			ui.Text(c, f.Status()).FontSize(theme.FontCaption).TextColor(t.TextMuted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(f.Status()).Role(ui.RoleStatus)
			QuietTool(c.Key("previous"), i18n.Text(c, "codeBlockPrevious", nil), icons.ArrowUp()).OnClick(f.Previous)
			QuietTool(c.Key("next"), i18n.Text(c, "codeBlockNext", nil), icons.ArrowDown()).OnClick(f.Next)
		})
		if f.Replacing() {
			replaceEl := f.ReplacementInput(input.StyleInput(c, ui.TextInputBase(c.Key("replacement"), f.Replacement())).Height(28).FontSize(theme.FontLabel).Padding(0, 6).FillWidth().MinWidth(0).Background(t.Background)).Label(i18n.Text(c, "codeEditorReplacement", nil)).Bind(&local.replace)
			replaceEl.OnShortcut(ui.Shift, ui.KeyTab, func() { local.query.Focus(c) })
			if local.focusReplace {
				local.focusReplace = false
				replaceEl.Focus().SetTextSelection(0, utf8.RuneCountInString(*f.Replacement()))
			}
			ui.Row(c).Gap(6).Children(func() {
				buttonpkg.Button(c.Key("replace-one"), i18n.Text(c, "codeEditorReplaceOne", nil), buttonpkg.Options{Style: buttonpkg.Style{Variant: buttonpkg.Quiet, Size: buttonpkg.Small}}).Height(quietToolSize).KeepFocus().OnClick(f.Replace)
				buttonpkg.Button(c.Key("replace-all"), i18n.Text(c, "codeEditorReplaceAll", nil), buttonpkg.Options{Style: buttonpkg.Style{Variant: buttonpkg.Quiet, Size: buttonpkg.Small}}).Height(quietToolSize).KeepFocus().OnClick(f.ReplaceAll)
			})
		}
	})
	local.wasOpen, local.wasReplacing = true, f.Replacing()
}

// GoToLine builds the shared line field and close button.
func GoToLine(c *ui.Context, bar ui.Element, g *editor.GoToLineBar) {
	t := c.Theme()
	BindPanelFocus(bar, g.Close)
	bar.Column().Left(6).Right(6).MaxWidth(360).MinWidth(0).Padding(6).Gap(4).Background(t.Surface).Border(1, t.Border).Radius(t.Radius)
	bar.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Gap(4).Children(func() {
			g.Input(input.StyleInput(c, ui.TextInputBase(c.Key("line"), g.Text())).Height(28).FontSize(theme.FontLabel).Padding(0, 6).Grow(1).MinWidth(0).Background(t.Background)).Label(i18n.Text(c, "codeEditorGoToLine", nil))
			QuietTool(c, i18n.Text(c, "codeBlockCloseFind", nil), icons.X()).OnClick(g.Close)
		})
		ui.Text(c, i18n.Text(c, "codeEditorLineCount", map[string]any{"count": g.LineCount()})).FontSize(theme.FontCaption).TextColor(t.TextMuted)
	})
}

// FindSurface applies the shared compact native find panel appearance.
// Positioning, content, focus and search behavior remain with the caller.
func FindSurface(c *ui.Context, bar ui.Element) ui.Element {
	t := c.Theme()
	return bar.Column().MinWidth(0).MaxWidth(500).Padding(6).Gap(4).Background(t.Surface).Border(1, t.Border).Radius(t.Radius)
}
