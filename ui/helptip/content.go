package helptip

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/helptipcore"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/link"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RenderContent builds the structured Markdown, divider-separated section
// groups, shortcut rows, and optional footer inside the current container.
// Use [HelpTip] for the complete anchored trigger-and-bubble control.
func RenderContent(c *ui.Context, o Options) ui.Element {
	return renderCardBody(c, o, nil, nil)
}

func renderCardBody(
	c *ui.Context,
	o Options,
	closePopover func(),
	available func() bool,
) ui.Element {
	tok := resolveTokens(c, o.Appearance)
	highContrast := tok.HighContrast || c.Preferences().HighContrast
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	readOnlyHover := o.Trigger == TriggerHover

	return ui.Column(c).FillWidth().MinWidth(0).Padding(12, 14).Gap(10).Children(func() {
		hasContentAbove := false

		// 1. Optional top summary block (title + concise Markdown overview).
		if o.Title != "" || strings.TrimSpace(o.Markdown) != "" {
			hasContentAbove = true
			c.Key("helptip-header")
			ui.Column(c).FillWidth().MinWidth(0).Gap(5).Children(func() {
				if o.Title != "" {
					ui.Text(c, o.Title).FontSize(theme.FontLabel).FontWeight(600).
						TextColor(tok.Text.Primary).LineHeight(theme.LineHeightCompact)
				}
				if strings.TrimSpace(o.Markdown) != "" {
					renderMarkdownBlocks(c, tok, highContrast, o.Markdown)
				}
			})
		}

		// 2. Grouped sections separated automatically by crisp hairline dividers.
		for i, sec := range o.Sections {
			if sec.empty() {
				continue
			}
			if hasContentAbove {
				renderHairlineDivider(c, tok, highContrast, fmt.Sprintf("sec-div-%d", i))
			}
			hasContentAbove = true
			c.Key(fmt.Sprintf("helptip-sec-%d", i))
			ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
				if sec.Heading != "" {
					ui.Text(c, sec.Heading).FontSize(theme.FontMicro).FontWeight(600).
						TextColor(tok.Text.Muted).SingleLine()
				}
				if strings.TrimSpace(sec.Markdown) != "" {
					renderMarkdownBlocks(c, tok, highContrast, sec.Markdown)
				}
				if len(sec.Shortcuts) > 0 {
					renderShortcutRows(c, tok, highContrast, sec.Shortcuts)
				}
				if sec.Body != nil {
					sec.Body()
				}
			})
		}

		// 3. Optional footer action or external link below a divider.
		if o.Footer != nil && strings.TrimSpace(o.Footer.Label) != "" {
			if hasContentAbove {
				renderHairlineDivider(c, tok, highContrast, "footer-div")
			}
			renderFooterAction(c, tok, o.Footer, readOnlyHover, reduced, closePopover, available)
		}
	})
}

func renderHairlineDivider(c *ui.Context, tok theme.Tokens, highContrast bool, key string) {
	c.Key(key)
	ui.Box(c).FillWidth().Height(1).Shrink(0).
		Background(dividerColor(tok, highContrast)).AccessHidden(true)
}

func renderMarkdownBlocks(c *ui.Context, tok theme.Tokens, highContrast bool, raw string) {
	blocks := helptipcore.ParseBlocks(raw)
	if len(blocks) == 0 {
		return
	}
	ui.Column(c).FillWidth().MinWidth(0).Gap(5).Children(func() {
		for i, b := range blocks {
			switch b.Kind {
			case helptipcore.BlockRule:
				renderHairlineDivider(c, tok, highContrast, fmt.Sprintf("md-rule-%d", i))
			case helptipcore.BlockBullet:
				c.Key(fmt.Sprintf("md-bullet-%d", i))
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(7).Children(func() {
					ui.Box(c).Size(4, 4).Radius(theme.RadiusPill).Margin(6, 0, 0, 0).Shrink(0).
						Background(tok.Text.Tertiary).AccessHidden(true)
					renderInlineRuns(c, tok, b.Runs).Grow(1).MinWidth(0)
				})
			default:
				c.Key(fmt.Sprintf("md-para-%d", i))
				renderInlineRuns(c, tok, b.Runs).FillWidth().MinWidth(0)
			}
		}
	})
}

func renderInlineRuns(c *ui.Context, tok theme.Tokens, runs []helptipcore.InlineRun) ui.Element {
	spans := make([]ui.Span, 0, len(runs))
	for _, r := range runs {
		switch r.Kind {
		case helptipcore.RunStrong:
			spans = append(spans, ui.Span{
				Text:   r.Text,
				Color:  tok.Text.Primary,
				Weight: 600,
			})
		case helptipcore.RunEmphasis:
			spans = append(spans, ui.Span{
				Text:   r.Text,
				Color:  tok.Text.Secondary,
				Italic: true,
			})
		case helptipcore.RunCode:
			sp := ui.Span{
				Text:   r.Text,
				Font:   "monospace",
				Size:   theme.FontMicro,
				Weight: 500,
				Color:  tok.Text.Primary,
			}
			if tok.Mode != theme.AppearanceBlack {
				sp.Background = tok.Surface.Hover
				sp.Radius = theme.RadiusSmall
				sp.PaddingX = 4
				sp.PaddingY = 1
			}
			spans = append(spans, sp)
		default:
			spans = append(spans, ui.Span{
				Text:  r.Text,
				Color: tok.Text.Secondary,
			})
		}
	}
	return ui.RichText(c, spans...).FontSize(theme.FontCaption).LineHeight(theme.LineHeightCaption)
}

func renderShortcutRows(c *ui.Context, tok theme.Tokens, highContrast bool, items []ShortcutItem) {
	ui.Column(c).FillWidth().MinWidth(0).Gap(5).Children(func() {
		for i, item := range items {
			c.Key(fmt.Sprintf("sc-%d-%s", i, item.Label))
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(10).Children(func() {
				ui.Text(c, item.Label).FontSize(theme.FontCaption).TextColor(tok.Text.Secondary).
					Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(3).Children(func() {
					for j, keyLabel := range item.Keys {
						c.Key(fmt.Sprintf("k-%d", j))
						shortcut.Kbd(c, keyLabel, shortcut.KbdOptions{
							Size:  shortcut.CapSmall,
							Muted: true,
						})
					}
					if item.Note != "" {
						renderShortcutNote(c, tok, highContrast, item.Note)
					}
				})
			})
		}
	})
}

func renderShortcutNote(c *ui.Context, tok theme.Tokens, highContrast bool, note string) {
	// Parse lightweight inline markdown inside Note so callers can write e.g. "输入 `.`"
	// and get crisp monospace emphasis automatically.
	runs := helptipcore.ParseInline(note)
	if len(runs) == 1 && runs[0].Kind == helptipcore.RunCode {
		ui.Row(c).Height(20).Padding(0, 6).Radius(theme.RadiusSmall).AlignItems(ui.Center).
			Background(neutralFace(tok, tok.Surface.Hover)).
			Border(theme.BorderWidthBase, quietBorderColor(tok, highContrast)).Children(func() {
			ui.Text(c, runs[0].Text).Font("monospace").FontSize(theme.FontMicro).FontWeight(600).
				TextColor(tok.Text.Primary).SingleLine()
		})
		return
	}
	renderInlineRuns(c, tok, runs).SingleLine()
}

func renderFooterAction(
	c *ui.Context,
	tok theme.Tokens,
	act *Action,
	readOnlyHover bool,
	reduced bool,
	closePopover func(),
	available func() bool,
) {
	c.Key("helptip-footer")
	if readOnlyHover {
		// HoverCard contract forbids interactive buttons/links inside hover cards;
		// present footer text calmly as a read-only note in TriggerHover mode.
		ui.Text(c, act.Label).FontSize(theme.FontCaption).TextColor(tok.Text.Muted).SingleLine()
		return
	}

	if act.URL != "" && act.OnClick == nil {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			c.Key("helptip-link")
			link.Link(c, act.Label, act.URL, link.Options{
				External: true,
			}).FontSize(theme.FontCaption)
		})
		return
	}

	c.Key("helptip-action")
	btn := ui.ButtonBase(c).FillWidth().Height(26).Padding(0, 6).Radius(theme.RadiusSmall).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(6).
		Label(act.Label).Cursor(ui.CursorPointer)
	ink := tok.Selection.Mark
	if btn.Pressed() {
		btn.Background(neutralFace(tok, tok.Surface.Pressed))
	} else if btn.Hovered() {
		btn.Background(neutralFace(tok, tok.Surface.Hover))
	}
	oledControl(tok, btn, false, false, theme.RadiusSmall)
	btn.Children(func() {
		ui.Text(c, act.Label).FontSize(theme.FontCaption).FontWeight(500).
			TextColor(ink).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…").AccessHidden(true)
		ui.Icon(c, icons.ChevronRight()).Size(13, 13).TextColor(ink).Shrink(0).AccessHidden(true)
	})
	btn.OnClick(func() {
		if available != nil && !available() {
			return
		}
		if act.OnClick != nil {
			act.OnClick()
		}
		if !act.KeepOpen && closePopover != nil {
			closePopover()
		}
	})
}
