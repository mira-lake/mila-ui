package mila

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/icons"
)

// Keep native find bindings and state; only its layout and shared faces adapt.
func codeFindBar(c *ui.Context, bar ui.Element, f *editor.FindBar) {
	t := c.Theme()
	bar.Column().Left(6).Right(6).MinWidth(0).MaxWidth(500).Padding(6).Gap(4).
		Background(t.Surface).Border(1, t.Border).Radius(t.Radius)
	bar.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Gap(4).AlignItems(ui.Center).Children(func() {
			f.QueryInput(StyleInput(c, ui.TextInputBase(c.Key("query"), f.Query())).Height(28).FontSize(13).Padding(0, 6).Grow(1).MinWidth(0).Background(t.Background)).Label(componentText(c, "codeBlockQuery", nil))
			if f.CanReplace() {
				IconButton(c.Key("replace-mode"), componentText(c, "codeEditorReplace", nil), icons.Replace(), ButtonStyle{Variant: Quiet, Size: Small}).Size(24, 24).KeepFocus().OnClick(func() { f.SetReplacing(!f.Replacing()) })
			}
			IconButton(c.Key("close"), componentText(c, "codeBlockCloseFind", nil), icons.X(), ButtonStyle{Variant: Quiet, Size: Small}).Size(24, 24).KeepFocus().OnClick(f.Close)
		})
		ui.Row(c).FillWidth().MinWidth(0).Gap(2).AlignItems(ui.Center).Children(func() {
			toggle := func(key, label, mark string, on *bool) {
				b := StyleButton(c, ui.ToggleBase(c.Key(key), on), ButtonStyle{Variant: Quiet, Size: Small, IconOnly: true}).Size(24, 24).KeepFocus().Label(label).Tooltip(label)
				if *on {
					b.Background(t.Accent.Alpha(.12)).TextColor(t.Accent)
				}
				b.Children(func() { ui.Text(c, mark).FontSize(11).FontWeight(500) }).Center()
			}
			toggle("case", componentText(c, "codeBlockMatchCase", nil), "Aa", f.CaseSensitive())
			toggle("word", componentText(c, "codeBlockWholeWord", nil), "ab", f.WholeWord())
			toggle("regex", componentText(c, "codeBlockRegex", nil), ".*", f.Regexp())
			toggle("selection", componentText(c, "codeBlockInSelection", nil), "[ ]", f.InSelection())
			ui.Text(c, f.Status()).FontSize(FontCaption).TextColor(t.TextMuted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(f.Status()).Role(ui.RoleStatus)
			IconButton(c.Key("previous"), componentText(c, "codeBlockPrevious", nil), icons.ArrowUp(), ButtonStyle{Variant: Quiet, Size: Small}).Size(24, 24).KeepFocus().OnClick(f.Previous)
			IconButton(c.Key("next"), componentText(c, "codeBlockNext", nil), icons.ArrowDown(), ButtonStyle{Variant: Quiet, Size: Small}).Size(24, 24).KeepFocus().OnClick(f.Next)
		})
		if f.Replacing() {
			f.ReplacementInput(StyleInput(c, ui.TextInputBase(c.Key("replacement"), f.Replacement())).Height(28).FontSize(13).Padding(0, 6).FillWidth().MinWidth(0).Background(t.Background)).Label(componentText(c, "codeEditorReplacement", nil))
			ui.Row(c).Gap(6).Children(func() {
				Button(c.Key("replace-one"), componentText(c, "codeEditorReplaceOne", nil), ButtonOptions{Style: ButtonStyle{Variant: Quiet, Size: Small}}).Height(24).KeepFocus().OnClick(f.Replace)
				Button(c.Key("replace-all"), componentText(c, "codeEditorReplaceAll", nil), ButtonOptions{Style: ButtonStyle{Variant: Quiet, Size: Small}}).Height(24).KeepFocus().OnClick(f.ReplaceAll)
			})
		}
	})
}

func codeGoToLine(c *ui.Context, bar ui.Element, g *editor.GoToLineBar) {
	t := c.Theme()
	bar.Column().Left(6).Right(6).MaxWidth(360).MinWidth(0).Padding(6).Gap(4).Background(t.Surface).Border(1, t.Border).Radius(t.Radius)
	bar.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Gap(4).Children(func() {
			g.Input(StyleInput(c, ui.TextInputBase(c.Key("line"), g.Text())).Height(28).FontSize(13).Padding(0, 6).Grow(1).MinWidth(0).Background(t.Background)).Label(componentText(c, "codeEditorGoToLine", nil))
			IconButton(c, componentText(c, "codeBlockCloseFind", nil), icons.X(), ButtonStyle{Variant: Quiet, Size: Small}).Size(24, 24).KeepFocus().OnClick(g.Close)
		})
		ui.Text(c, componentText(c, "codeEditorLineCount", map[string]any{"count": g.LineCount()})).FontSize(FontCaption).TextColor(t.TextMuted)
	})
}
