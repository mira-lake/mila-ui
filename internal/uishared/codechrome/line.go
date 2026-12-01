package codechrome

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// GoToLine builds the shared line field and close button.
func GoToLine(c *ui.Context, bar ui.Element, g *editor.GoToLineBar) {
	t := c.Theme()
	bindVisiblePanelFocus(c, bar, g.Close)
	bar.Column().Left(6).Right(6).MaxWidth(360).MinWidth(0).Padding(6).Gap(4).Background(t.Surface).Border(1, t.Border).Radius(t.Radius)
	bar.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Gap(4).Children(func() {
			field := panelField(c.Key("line"), g.Text(), "codeEditorGoToLine").Grow(1)
			bindPanelInput(c, field, g.Input, g.Close)
			QuietTool(c, i18n.Text(c, "codeBlockCloseFind", nil), icons.X()).OnClick(g.Close)
		})
		ui.Text(c, i18n.Text(c, "codeEditorLineCount", map[string]any{"count": g.LineCount()})).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted)
	})
}

// ReaderGoToLine places the line field and current cursor position side by side.
func ReaderGoToLine(c *ui.Context, bar ui.Element, g *editor.GoToLineBar) {
	t := c.Theme()
	bindVisiblePanelFocus(c, bar, g.Close)
	bar.Row().Gap(t.Space(2)).AlignItems(ui.Center).Padding(t.Space(1.5), t.Space(2)).
		Background(t.Surface).Border(1, t.Border).Radius(t.Radius)
	theme.TokensOf(c).Shadow.Card.Apply(bar)
	bar.Children(func() {
		lines := g.LineCount()
		field := ui.TextInputBase(c.Key("line"), g.Text()).Width(t.Space(60)).Padding(t.Space(1), t.Space(2)).
			Background(t.Background).Border(1, t.Border).Radius(max(0, t.Radius-2)).
			Label(i18n.Text(c, "codeEditorGoToLine", nil)).
			Placeholder(i18n.Text(c, "codeBlockLineRange", map[string]any{"lines": lines}))
		bindPanelInput(c, field, g.Input, g.Close)
		cursor := g.Cursor()
		ui.Text(c, i18n.Text(c, "codeBlockCurrentLine", map[string]any{
			"line": cursor.Line + 1, "lines": lines, "column": cursor.Col + 1,
		})).FontSize(t.FontSize - 2).TextColor(t.TextMuted)
	})
}
