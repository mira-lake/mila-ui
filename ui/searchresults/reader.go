package searchresults

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (v *panelView) reader(c *ui.Context, root, list ui.Element, previewHeight float32, enter, back func()) {
	s, o, tok, text, narrow, dividerColor := v.s, v.options, v.tokens, v.text, v.narrow, v.divider
	// Native input targets the previously displayed selection. The host
	// may refresh it before building this panel or before action dispatch.
	r, ok := s.Selected()
	target := s.selectionKey(r)
	shown := ui.Local(root, "action-selection", func() selectionKey { return target })
	wasShown := *shown == target
	*shown = target
	current := func() bool {
		selected, valid := s.Selected()
		return wasShown && valid && s.selectionKey(selected) == target
	}
	open := func() {
		if o.OnOpen != nil && current() {
			o.OnOpen(r)
		}
	}
	list.OnShortcut(ui.Alt, ui.KeyEnter, open).OnSubmit(func() {
		if current() {
			enter()
		}
	})
	right := ui.Column(c.Key("reader")).Bind(&s.reader).Grow(1).MinWidth(0).FillHeight().Background(tok.Surface.Overlay).Clip().Hidden(narrow && !s.preview)
	right.OnShortcut(0, ui.KeyEscape, back).OnShortcut(ui.Alt, ui.KeyEnter, open)
	right.Children(func() {
		var backButton ui.Element
		ui.Row(c.Key("reader-tools")).Hidden(!ok).FillWidth().Height(readerToolsHeight).Shrink(0).Padding(0, 12).Gap(6).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(dividerColor).Children(func() {
			if narrow || o.Preview == nil {
				backButton = button.StyleButton(c, ui.Button(c.Key("back"), text("Back")), button.Style{Variant: button.Quiet, Size: button.Small}).OnClick(back)
				ui.Box(c).Size(1, 14).Shrink(0).Background(dividerColor)
			}
			ui.Row(c.Key("source-identity")).Grow(1).MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
				if ok {
					path := r.document.path
					if path == "" {
						path = r.document.title
					}
					ui.Icon(c, documentIcon(r.document.title)).Size(14, 14).Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true)
					ui.Text(c.Key("source-path"), path).Grow(1).MinWidth(0).FontSize(theme.FontCaption).FontWeight(500).TextColor(tok.Text.Primary).SingleLine().Ellipsis("…").Tooltip(path)
				}
			})
			if ok {
				ui.Text(c.Key("match-position"), fmt.Sprintf("%d / %d", s.selected+1, len(s.results))).Shrink(0).Font("monospace").FontSize(theme.FontMicro).FontFeatures("tnum").TextColor(tok.Text.Muted).Padding(0, 4)
			}
			for _, step := range []int{-1, 1} {
				label, glyph := text("Next"), icons.ChevronDown()
				if step < 0 {
					label, glyph = text("Previous"), icons.ChevronUp()
				}
				b := button.IconButton(c.Key(step), label, glyph, button.Style{Variant: button.Quiet, Size: button.Small}).Size(24, 24).KeepFocus().Disabled(!ok || s.selected+step < 0 || s.selected+step >= len(s.results))
				onSelectionClick(b, target, func() {
					i := s.selected + step
					if current() && i >= 0 && i < len(s.results) {
						s.selectIndex(i)
						s.focusReader = true
					}
				})
			}
			if o.OnOpen != nil {
				ui.Box(c).Size(1, 14).Shrink(0).Background(dividerColor)
				b := button.StyleButton(c, ui.Button(c.Key("open"), text("Open")), button.Style{Variant: button.Neutral, Size: button.Small}).Disabled(!ok)
				onSelectionClick(b, target, open)
			}
		})
		ui.Column(c.Key("content")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Padding(readerPadding).Children(func() {
			var reader ui.Element
			if ok && o.Preview != nil {
				reader = o.Preview(c, Preview{r, s.serial, !narrow || s.preview, max(40, previewHeight)})
			}
			if s.focusReader && (!narrow || s.preview) {
				if !reader.Valid() {
					reader = backButton
				}
				if reader.Valid() {
					reader.Focus()
				}
				s.focusReader = false
			}
		})
	})
}
