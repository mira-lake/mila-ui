package helptip

import (
	"net/url"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/helptipcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type contentKeyKind uint8

const (
	keySectionDivider contentKeyKind = iota
	keySection
	keySectionMarkdown
	keyHeaderMarkdown
	keyFooterDivider
	keyMarkdownRule
	keyMarkdownBullet
	keyMarkdownParagraph
	keyShortcutCap
)

type indexedContentKey struct {
	kind  contentKeyKind
	index int
}

type shortcutRowKey struct {
	index int
	label string
}

const (
	// Pinned footer budget: 1 DIP divider + 10 DIP gap + 26 DIP action row + 12 DIP bottom padding.
	pinnedFooterBarHeight      float32 = 49
	minPinnedFooterUpperHeight float32 = 48
	minPinnedFooterContentH    float32 = pinnedFooterBarHeight + minPinnedFooterUpperHeight
)

type spanThemeKey struct {
	monoFont      string
	micro, radius float32
	mode          theme.AppearanceMode
	primary       ui.Color
	secondary     ui.Color
	hover         ui.Color
}

type mdBlockCache struct {
	raw        string
	blocks     []helptipcore.Block
	theme      spanThemeKey
	blockSpans [][]ui.Span
	spansReady bool
}

type mdInlineCache struct {
	raw        string
	runs       []helptipcore.InlineRun
	theme      spanThemeKey
	spans      []ui.Span
	spansReady bool
}

func makeSpanThemeKey(tok theme.Tokens) spanThemeKey {
	return spanThemeKey{monoFont: tok.Typography.MonoFont, micro: tok.Typography.Micro, radius: tok.Radius.Small,
		mode:      tok.Mode,
		primary:   tok.Text.Primary,
		secondary: tok.Text.Secondary,
		hover:     tok.Surface.Hover,
	}
}

// RenderContent builds the structured Markdown, divider-separated section
// groups, shortcut rows, and optional footer inside the current container.
// Use [HelpTip] for the complete anchored trigger-and-bubble control.
func RenderContent(c *ui.Context, o Options) ui.Element {
	return renderCardBody(c, o, nil, nil, 0)
}

func renderCardBody(
	c *ui.Context,
	o Options,
	closePopover func(),
	available func() bool,
	maxContentHeight float32,
) ui.Element {
	tok := resolveTokens(c, o.Appearance)
	highContrast := tok.HighContrast || c.Preferences().HighContrast
	readOnlyHover := o.Trigger == TriggerHover
	hasFooter := o.hasFooter()

	hasHeader := strings.TrimSpace(o.Title) != "" || strings.TrimSpace(o.Markdown) != ""
	hasSections := false
	for _, sec := range o.Sections {
		if !sec.empty() {
			hasSections = true
			break
		}
	}
	hasUpper := hasHeader || hasSections

	renderUpper := func() {
		hasContentAbove := false

		// 1. Optional top summary block (title + concise Markdown overview).
		if hasHeader {
			hasContentAbove = true
			c.Key("helptip-header")
			ui.Column(c).FillWidth().MinWidth(0).Gap(5).Children(func() {
				if strings.TrimSpace(o.Title) != "" {
					ui.Text(c, o.Title).FontSize(tok.Typography.Label).FontWeight(600).
						TextColor(tok.Text.Primary).LineHeight(theme.LineHeightCompact)
				}
				if strings.TrimSpace(o.Markdown) != "" {
					renderMarkdownBlocks(c, tok, highContrast, o.Markdown, indexedContentKey{kind: keyHeaderMarkdown})
				}
			})
		}

		// 2. Grouped sections separated automatically by crisp hairline dividers.
		for i, sec := range o.Sections {
			if sec.empty() {
				continue
			}
			if hasContentAbove {
				renderHairlineDivider(c, tok, highContrast, indexedContentKey{kind: keySectionDivider, index: i})
			}
			hasContentAbove = true
			c.Key(indexedContentKey{kind: keySection, index: i})
			ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
				if strings.TrimSpace(sec.Heading) != "" {
					ui.Text(c, sec.Heading).FontSize(tok.Typography.Micro).FontWeight(600).
						TextColor(tok.Text.Muted).SingleLine()
				}
				if strings.TrimSpace(sec.Markdown) != "" {
					renderMarkdownBlocks(c, tok, highContrast, sec.Markdown, indexedContentKey{kind: keySectionMarkdown, index: i})
				}
				if len(sec.Shortcuts) > 0 {
					renderShortcutRows(c, tok, highContrast, sec.Shortcuts)
				}
				if sec.Body != nil {
					if readOnlyHover {
						// Enforce read-only semantics for custom slots inside
						// TriggerHover while keeping static legend colors intact.
						c.Key("sec-body-ro")
						ui.Box(c).FillWidth().MinWidth(0).Disabled(true).DimDisabled(false).Children(sec.Body)
					} else {
						sec.Body()
					}
				}
			})
		}
	}

	// When bounded vertically with enough room for both the pinned footer bar
	// and a scrollable upper viewport, scroll only the upper sections so the
	// footer divider, action row, and bottom padding remain unclipped. For
	// tiny height budgets, fall back to the single outer scroll container so
	// the footer remains scrollable and reachable rather than clipped.
	if hasFooter && hasUpper && maxContentHeight >= minPinnedFooterContentH {
		body := ui.Column(c).FillWidth().MinWidth(0).MaxHeight(maxContentHeight).Gap(0).
			Disabled(o.Disabled).DimDisabled(false)
		disabled := o.Disabled || body.IsDisabled()
		return body.Children(func() {
			c.Key("helptip-scroll")
			ui.Scroll(c).FillWidth().MinWidth(0).MinHeight(0).Shrink(1).Children(func() {
				ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Padding(12, 14, 10, 14).Gap(10).Children(renderUpper)
			})
			c.Key("helptip-footer-bar")
			ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Padding(0, 14, 12, 14).Gap(10).Children(func() {
				renderHairlineDivider(c, tok, highContrast, indexedContentKey{kind: keyFooterDivider})
				renderFooterAction(c, tok, o.Footer, readOnlyHover, disabled, closePopover, available)
			})
		})
	}

	body := ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Padding(12, 14).Gap(10).
		Disabled(o.Disabled).DimDisabled(false)
	disabled := o.Disabled || body.IsDisabled()

	return body.Children(func() {
		renderUpper()

		// 3. Optional footer action or external link below a divider.
		if hasFooter {
			if hasUpper {
				renderHairlineDivider(c, tok, highContrast, indexedContentKey{kind: keyFooterDivider})
			}
			renderFooterAction(c, tok, o.Footer, readOnlyHover, disabled, closePopover, available)
		}
	})
}

func renderHairlineDivider(c *ui.Context, tok theme.Tokens, highContrast bool, key any) {
	c.Key(key)
	ui.Box(c).FillWidth().Height(1).Shrink(0).
		Background(dividerColor(tok, highContrast)).AccessHidden(true)
}

func renderMarkdownBlocks(c *ui.Context, tok theme.Tokens, highContrast bool, raw string, key any) {
	c.Key(key)
	col := ui.Column(c).FillWidth().MinWidth(0).Gap(5)
	cache := ui.Local(col, "helptip-md-cache", func() mdBlockCache { return mdBlockCache{} })
	if cache.raw != raw {
		cache.raw = raw
		cache.blocks = helptipcore.ParseBlocks(raw)
		cache.spansReady = false
	}
	if len(cache.blocks) == 0 {
		return
	}
	tk := makeSpanThemeKey(tok)
	if !cache.spansReady || cache.theme != tk {
		cache.theme = tk
		if cap(cache.blockSpans) < len(cache.blocks) {
			cache.blockSpans = make([][]ui.Span, len(cache.blocks))
		} else {
			cache.blockSpans = cache.blockSpans[:len(cache.blocks)]
		}
		for i, b := range cache.blocks {
			if b.Kind == helptipcore.BlockRule {
				cache.blockSpans[i] = nil
				continue
			}
			cache.blockSpans[i] = buildInlineSpans(tok, b.Runs)
		}
		cache.spansReady = true
	}

	col.Children(func() {
		for i, b := range cache.blocks {
			switch b.Kind {
			case helptipcore.BlockRule:
				renderHairlineDivider(c, tok, highContrast, indexedContentKey{kind: keyMarkdownRule, index: i})
			case helptipcore.BlockBullet:
				c.Key(indexedContentKey{kind: keyMarkdownBullet, index: i})
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(7).Children(func() {
					ui.Box(c).Size(4, 4).Radius(theme.RadiusPill).Margin(6, 0, 0, 0).Shrink(0).
						Background(tok.Text.Tertiary).AccessHidden(true)
					ui.RichText(c, cache.blockSpans[i]...).FontSize(tok.Typography.Caption).
						LineHeight(theme.LineHeightCaption).Grow(1).MinWidth(0)
				})
			default:
				c.Key(indexedContentKey{kind: keyMarkdownParagraph, index: i})
				ui.RichText(c, cache.blockSpans[i]...).FontSize(tok.Typography.Caption).
					LineHeight(theme.LineHeightCaption).FillWidth().MinWidth(0)
			}
		}
	})
}

func buildInlineSpans(tok theme.Tokens, runs []helptipcore.InlineRun) []ui.Span {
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
				Font:   tok.Typography.MonoFont,
				Size:   tok.Typography.Micro,
				Weight: 500,
				Color:  tok.Text.Primary,
			}
			if tok.Mode != theme.AppearanceBlack {
				sp.Background = tok.Surface.Hover
				sp.Radius = tok.Radius.Small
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
	return spans
}

func renderShortcutRows(c *ui.Context, tok theme.Tokens, highContrast bool, items []ShortcutItem) {
	ui.Column(c).FillWidth().MinWidth(0).Gap(5).Children(func() {
		for i, item := range items {
			c.Key(shortcutRowKey{index: i, label: item.Label})
			ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Justify(ui.SpaceBetween).GapX(10).GapY(4).Children(func() {
				ui.Text(c, item.Label).FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary).
					Grow(1).MinWidth(72).SingleLine().Ellipsis("…")
				ui.Row(c).MaxWidthPercent(100).MinWidth(0).Shrink(1).Wrap().AlignItems(ui.Center).Gap(3).Children(func() {
					for j, keyLabel := range item.Keys {
						c.Key(indexedContentKey{kind: keyShortcutCap, index: j})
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
	c.Key("shortcut-note")
	host := ui.Row(c).MaxWidthPercent(100).MinWidth(0).Shrink(1).AlignItems(ui.Center)
	cache := ui.Local(host, "helptip-note-cache", func() mdInlineCache { return mdInlineCache{} })
	if cache.raw != note {
		cache.raw = note
		cache.runs = helptipcore.ParseInline(note)
		cache.spansReady = false
	}
	runs := cache.runs
	if len(runs) == 1 && runs[0].Kind == helptipcore.RunCode {
		host.Height(20).Padding(0, 6).Radius(tok.Radius.Small).
			Background(neutralFace(tok, tok.Surface.Hover)).
			Border(theme.BorderWidthBase, quietBorderColor(tok, highContrast)).Children(func() {
			ui.Text(c, runs[0].Text).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).FontWeight(600).
				TextColor(tok.Text.Primary).MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")
		})
		return
	}
	tk := makeSpanThemeKey(tok)
	if !cache.spansReady || cache.theme != tk {
		cache.theme = tk
		cache.spans = buildInlineSpans(tok, runs)
		cache.spansReady = true
	}
	host.Children(func() {
		ui.RichText(c, cache.spans...).FontSize(tok.Typography.Caption).
			LineHeight(theme.LineHeightCaption).MinWidth(0).Shrink(1)
	})
}

func renderFooterAction(
	c *ui.Context,
	tok theme.Tokens,
	act *Action,
	readOnlyHover bool,
	disabled bool,
	closePopover func(),
	available func() bool,
) {
	if readOnlyHover {
		// HoverCard contract forbids interactive buttons/links inside hover cards;
		// present footer text calmly as a read-only note in TriggerHover mode.
		c.Key("helptip-footer")
		ui.Text(c, act.Label).FontSize(tok.Typography.Caption).LineHeight(theme.LineHeightCaption).TextColor(tok.Text.Muted).Shrink(0).SingleLine()
		return
	}

	if act.URL != "" && act.OnClick == nil {
		// Build a native link-role trigger so navigation is gated by the same
		// anchor-availability check as callback actions while preserving Enter
		// activation, Space scrolling, relative routing, and external opening.
		router, services := c.Router(), c.Services()
		c.Key("helptip-footer")
		linkEl := ui.Row(c).Role(ui.RoleLink).Label(act.Label).
			Description(i18n.Text(c, "linkExternal", nil)).
			Focusable().Disabled(disabled).DimDisabled(false).
			AlignSelf(ui.Start).MaxWidthPercent(100).MinWidth(0).MinHeight(20).Shrink(0).
			AlignItems(ui.Center).Gap(4).Radius(tok.Radius.Small)
		tok.ConfigureFocusRing(linkEl, false)
		color := tok.Action.InlineText
		underline := false
		switch {
		case linkEl.IsDisabled():
			color = tok.Disabled.Text
			linkEl.Cursor(ui.CursorDefault)
		case linkEl.Pressed() || linkEl.Hovered():
			color = tok.Action.InlineHover
			underline = true
			linkEl.Cursor(ui.CursorPointer)
		default:
			linkEl.Cursor(ui.CursorPointer)
		}
		oledControl(tok, linkEl, false, false, tok.Radius.Small)
		linkEl.Children(func() {
			lbl := ui.Text(c, act.Label).FontSize(tok.Typography.Caption).LineHeight(theme.LineHeightCaption).TextColor(color).
				MinWidth(0).Shrink(1).SingleLine().Ellipsis("…").AccessHidden(true)
			if underline {
				lbl.Underline()
			}
			ui.Icon(c, icons.ExternalLink()).Size(theme.IconSmall, theme.IconSmall).
				TextColor(color).Shrink(0).AccessHidden(true)
		})
		linkEl.OnClick(func() {
			if linkEl.IsDisabled() || (available != nil && !available()) {
				return
			}
			openHelpURL(router, services, act.URL)
			if !act.KeepOpen && closePopover != nil {
				closePopover()
			}
		})
		return
	}

	c.Key("helptip-footer")
	btn := ui.ButtonBase(c).FillWidth().Height(26).Shrink(0).Padding(0, 6).Radius(tok.Radius.Small).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(6).
		Label(act.Label).Disabled(disabled).DimDisabled(false)
	ink := tok.Selection.Mark
	switch {
	case btn.IsDisabled():
		ink = tok.Disabled.Text
		btn.Cursor(ui.CursorDefault)
	case btn.Pressed():
		btn.Background(neutralFace(tok, tok.Surface.Pressed)).Cursor(ui.CursorPointer)
	case btn.Hovered():
		btn.Background(neutralFace(tok, tok.Surface.Hover)).Cursor(ui.CursorPointer)
	default:
		btn.Cursor(ui.CursorPointer)
	}
	oledControl(tok, btn, false, false, tok.Radius.Small)
	btn.Children(func() {
		ui.Text(c, act.Label).FontSize(tok.Typography.Caption).LineHeight(theme.LineHeightCaption).FontWeight(500).
			TextColor(ink).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…").AccessHidden(true)
		ui.Icon(c, icons.ChevronRight()).Size(13, 13).TextColor(ink).Shrink(0).AccessHidden(true)
	})
	btn.OnClick(func() {
		if btn.IsDisabled() || (available != nil && !available()) {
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

func openHelpURL(router *ui.Router, services ui.Services, target string) {
	u, err := url.Parse(target)
	if router != nil && err == nil && u.Scheme == "" && u.Host == "" && u.Opaque == "" {
		router.Push(target)
	} else {
		services.OpenURL(target)
	}
}
