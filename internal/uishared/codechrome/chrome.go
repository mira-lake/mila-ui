package codechrome

import (
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PanelParts exists only within one build and its native action callbacks.
// Derive visibility from native parts, so shortcuts, Escape and host renderers
// cannot leave a second open/closed model out of sync.
type PanelParts struct {
	find        *editor.FindBar
	line        *editor.GoToLineBar
	panelBounds *ui.Rect
}

// FindOpen reports whether the native view has mounted its find panel.
func (p PanelParts) FindOpen() bool { return p.find != nil }

// PanelBounds returns the laid-out bounds of the active native find or
// go-to-line panel when observed during the current frame.
func (p PanelParts) PanelBounds() ui.Rect {
	if p.panelBounds != nil && p.panelBounds.H > 0 {
		return *p.panelBounds
	}
	return ui.Rect{}
}

// ViewWithPanels builds editor.View while capturing the current frame's native
// find and go-to-line panel parts.
func ViewWithPanels(c *ui.Context, s *editor.State) (ui.Element, PanelParts) {
	find, line := s.RenderFindBar, s.RenderGoToLine
	var observed PanelParts
	defer func() {
		s.RenderFindBar, s.RenderGoToLine = find, line
		// Native options retain these wrappers until the next build. They
		// must not retain the parts observed during this completed build.
		observed = PanelParts{}
	}()
	trackPanelBounds := func(bar ui.Element) {
		rect := new(ui.Rect)
		*rect = bar.Bounds()
		observed.panelBounds = rect
		// Record fresh layout bounds right before the parent view's DrawOver
		// runs; invoked before the renderer so custom DrawOver hooks remain intact.
		bar.DrawOver(func(_ *ui.Painter, pr ui.Rect) { *rect = pr })
	}
	s.RenderFindBar = func(c *ui.Context, bar ui.Element, f *editor.FindBar) {
		observed.find = f
		trackPanelBounds(bar)
		if find != nil {
			find(c, bar, f)
		} else {
			editor.DefaultFindBar(c, bar, f)
		}
	}
	s.RenderGoToLine = func(c *ui.Context, bar ui.Element, g *editor.GoToLineBar) {
		observed.line = g
		trackPanelBounds(bar)
		if line != nil {
			line(c, bar, g)
		} else {
			editor.DefaultGoToLine(c, bar, g)
		}
	}
	e := editor.View(c, s)
	return e, observed
}

// Bind synchronizes toolbar buttons with the active native find, replace, and
// go-to-line panels.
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
		b.Background(t.Background).Border(1, theme.TokensOf(c).Focus.Ring).TextColor(t.Focus)
		return
	}
	b.Background(t.Accent.Alpha(alpha)).TextColor(t.Accent)
}

type findBarLocal struct {
	wasOpen      bool
	wasReplacing bool
	focusReplace bool
}

// FindBar builds the shared find controls with the editor's native bindings.
func FindBar(c *ui.Context, bar ui.Element, f *editor.FindBar) {
	FindSurface(c, bar).Left(6).Right(6)
	buildFindBar(c, bar, f)
}

// OverlayFindBar builds the shared find controls anchored to the host's
// top-end corner, clear of the vertical scrollbar gutter and capped to hostW.
func OverlayFindBar(c *ui.Context, bar ui.Element, f *editor.FindBar, hostW float32) {
	FindSurface(c, bar)
	buildFindBar(c, bar, f)
	if hostW <= 0 {
		hostW, _ = c.Size()
	}
	t := c.Theme()
	topInset := float32(4)
	rightInset := float32(14)
	if t != nil {
		topInset = t.Space(1)
		if t.ScrollbarStyle.TrackWidth > 0 {
			rightInset = max(rightInset, t.ScrollbarStyle.TrackWidth+4)
		}
	}
	const leftSafe = float32(6)
	const maxPanelW = float32(360)
	panelW := min(maxPanelW, max(float32(0), hostW-2-rightInset-leftSafe))
	bar.Attach(ui.AnchorTopEnd, ui.AnchorTopEnd).
		Margin(0).
		Top(topInset).
		End(rightInset).
		Width(panelW).
		MaxWidth(panelW)
	theme.TokensOf(c).Shadow.Card.Apply(bar)
}

func buildFindBar(c *ui.Context, bar ui.Element, f *editor.FindBar) {
	tok := theme.TokensOf(c)
	local := ui.Local(bar, "find-bar-focus", func() findBarLocal { return findBarLocal{} })
	if local.wasOpen && !local.wasReplacing && f.Replacing() {
		local.focusReplace = true
	}
	bindVisiblePanelFocus(c, bar, f.Close)
	bar.Children(func() {
		var queryEl ui.Element
		var queryKeys *overlay.PreeditTracker
		ui.Row(c).FillWidth().MinWidth(0).Gap(4).AlignItems(ui.Center).Children(func() {
			queryEl = panelField(c.Key("query"), f.Query(), "codeBlockQuery").Grow(1)
			queryKeys = bindPanelInput(c, queryEl, f.QueryInput, f.Close)
			if local.wasOpen && local.wasReplacing && !f.Replacing() {
				queryEl.Focus()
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
				b.Children(func() { ui.Text(c, mark).FontSize(tok.Typography.Micro).FontWeight(500) }).Center()
			}
			toggle("case", i18n.Text(c, "codeBlockMatchCase", nil), "Aa", f.CaseSensitive())
			toggle("word", i18n.Text(c, "codeBlockWholeWord", nil), "ab", f.WholeWord())
			toggle("regex", i18n.Text(c, "codeBlockRegex", nil), ".*", f.Regexp())
			toggle("selection", i18n.Text(c, "codeBlockInSelection", nil), "[ ]", f.InSelection())
			status := f.Status()
			muted := tok.Text.Muted
			if t := c.Theme(); t != nil {
				muted = t.TextMuted
			}
			ui.Text(c, status).FontSize(tok.Typography.Caption).TextColor(muted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(status).Role(ui.RoleStatus)
			QuietTool(c.Key("previous"), i18n.Text(c, "codeBlockPrevious", nil), icons.ArrowUp()).OnClick(f.Previous)
			QuietTool(c.Key("next"), i18n.Text(c, "codeBlockNext", nil), icons.ArrowDown()).OnClick(f.Next)
		})
		if f.Replacing() {
			replaceEl := panelField(c.Key("replacement"), f.Replacement(), "codeEditorReplacement").FillWidth()
			replaceKeys := bindPanelInput(c, replaceEl, f.ReplacementInput, f.Close)
			if queryKeys.Shortcut(queryEl, 0, ui.KeyTab) && !c.WindowHidden() {
				replaceEl.Focus()
			}
			if replaceKeys.Shortcut(replaceEl, ui.Shift, ui.KeyTab) && !c.WindowHidden() {
				queryEl.Focus()
			}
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

// FindSurface applies the shared compact native find panel appearance.
// Positioning, content, focus and search behavior remain with the caller.
func FindSurface(c *ui.Context, bar ui.Element) ui.Element {
	t := c.Theme()
	if t == nil {
		return bar.Column().MinWidth(0).MaxWidth(500).Padding(6).Gap(4)
	}
	return bar.Column().MinWidth(0).MaxWidth(500).Padding(6).Gap(4).Background(t.Surface).Border(1, t.Border).Radius(t.Radius)
}
