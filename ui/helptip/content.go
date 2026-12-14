package helptip

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/helptipcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// Pinned footer budget: 1 DIP divider + 10 DIP gap + 26 DIP action row + 12 DIP bottom padding.
	pinnedFooterBarHeight      float32 = 49
	minPinnedFooterUpperHeight float32 = 48
	minPinnedFooterContentH    float32 = pinnedFooterBarHeight + minPinnedFooterUpperHeight
)

// RenderContent builds the structured Markdown, divider-separated section
// groups, shortcut rows, and optional footer inside the current container.
// Use [HelpTip] for the complete anchored trigger-and-bubble control.
func RenderContent(o Options) ui.Element {
	return renderCardBody(bodyConfig{
		readOnlyHover: o.Trigger == TriggerHover,
		title:         o.Title,
		markdown:      o.Markdown,
		sections:      slices.Clone(o.Sections),
		footer:        o.Footer,
	}, nil, nil, nil, nil)
}

func renderCardBody(
	cfg bodyConfig,
	beginClose func() func(),
	available func() bool,
	maxContentHeight ui.Reader[float32],
	tokens ui.Reader[*theme.Tokens],
) ui.Element {
	c := ui.Current()

	host := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true)).DimDisabled(false)
	if tokens == nil {
		tokens = paintutil.ObserveTheme(host)
	}
	hostSentinel := paintutil.DisabledProbe(host)
	ui.OnCleanup(func() { hostSentinel = ui.Element{} })

	isBodyAvailable := func() bool {
		ui.Flush()
		if !host.Valid() || paintutil.DisabledNow(host, hostSentinel) {
			return false
		}
		if available != nil && !available() {
			return false
		}
		return true
	}

	readHighContrast := func() bool {
		return tokens.Get().HighContrast || c.Preferences().HighContrast
	}

	buildUpperContent := func(title, md string) {
		hasHeader := strings.TrimSpace(title) != "" || strings.TrimSpace(md) != ""
		hasContentAbove := false

		// 1. Optional top summary block (title + concise Markdown overview).
		if hasHeader {
			hasContentAbove = true
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(5)).Children(func() {
				if strings.TrimSpace(title) != "" {
					ui.Text(title).Style(
						paintutil.PrimaryLabel(tokens),
						s.FontWeight(s.Semibold),
						s.LineHeight(theme.LineHeightCompact),
					)
				}
				if strings.TrimSpace(md) != "" {
					renderMarkdownBlocks(tokens, readHighContrast, md)
				}
			})
		}

		// 2. Grouped sections separated automatically by crisp hairline dividers.
		for _, sec := range cfg.sections {
			if sec.empty() {
				continue
			}
			if hasContentAbove {
				renderHairlineDivider(tokens, readHighContrast)
			}
			hasContentAbove = true
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).Children(func() {
				if strings.TrimSpace(sec.Heading) != "" {
					ui.Text(sec.Heading).Style(
						paintutil.MicroSize(tokens),
						paintutil.MutedText(tokens),
						s.FontWeight(s.Semibold),
						s.SingleLine(true),
					)
				}
				if strings.TrimSpace(sec.Markdown) != "" {
					renderMarkdownBlocks(tokens, readHighContrast, sec.Markdown)
				}
				if len(sec.Shortcuts) > 0 {
					renderShortcutRows(tokens, readHighContrast, sec.Shortcuts)
				}
				if sec.Body != nil {
					if cfg.readOnlyHover {
						// Enforce read-only semantics for custom slots inside
						// TriggerHover while keeping static legend colors intact.
						ui.Box().Style(s.Width(s.Fill), s.MinWidth(0)).
							Disabled(true).DimDisabled(false).Children(sec.Body)
					} else {
						sec.Body()
					}
				}
			})
		}
	}

	hasFooter := actionHasLabel(cfg.footer)
	hasSections := false
	for _, sec := range cfg.sections {
		if !sec.empty() {
			hasSections = true
			break
		}
	}

	renderBodyInner := func(title, md string, canPin bool) {
		hasHeader := strings.TrimSpace(title) != "" || strings.TrimSpace(md) != ""
		hasUpper := hasHeader || hasSections
		pinned := hasFooter && hasUpper && canPin

		if pinned {
			col := ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Gap(0),
				s.Dynamic(func() s.Attr {
					return s.MaxHeight(maxContentHeight.Get())
				}),
			).DimDisabled(false)
			col.Children(func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Shrink(1)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Padding(12, 14, 10, 14), s.Gap(10)).Children(func() {
						buildUpperContent(title, md)
					})
				})
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Padding(0, 14, 12, 14), s.Gap(10)).Children(func() {
					renderHairlineDivider(tokens, readHighContrast)
					renderFooterAction(c, tokens, cfg.footer, cfg.readOnlyHover, beginClose, isBodyAvailable)
				})
			})
			return
		}

		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Padding(12, 14), s.Gap(10)).DimDisabled(false).Children(func() {
			buildUpperContent(title, md)
			if hasFooter {
				if hasUpper {
					renderHairlineDivider(tokens, readHighContrast)
				}
				renderFooterAction(c, tokens, cfg.footer, cfg.readOnlyHover, beginClose, isBodyAvailable)
			}
		})
	}

	isDynamicBody := cfg.title != nil || cfg.markdown != nil || (hasFooter && maxContentHeight != nil)
	host.Children(func() {
		if !isDynamicBody {
			renderBodyInner("", "", false)
			return
		}
		var (
			curTitle string
			curMD    string
			curPin   bool
		)
		mount.KeyedString(func() string {
			curTitle = prop.ReadText(cfg.title)
			curMD = prop.ReadText(cfg.markdown)
			curPin = hasFooter && maxContentHeight != nil && maxContentHeight.Get() >= minPinnedFooterContentH
			prefix := "0\x00"
			if curPin {
				prefix = "1\x00"
			}
			return prefix + curTitle + "\x00" + curMD
		}, func(_ string) {
			renderBodyInner(curTitle, curMD, curPin)
		})
	})

	return host
}

func renderHairlineDivider(tokens ui.Reader[*theme.Tokens], readHighContrast func() bool) {
	rule := divider.Divider(divider.Options{Hairline: true, Decorative: true})
	rule.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		if tok.Traits.StrongBorders || readHighContrast() {
			return s.Background(tok.Border.Base)
		}
		return s.Attr{}
	}))
}

func renderMarkdownBlocks(tokens ui.Reader[*theme.Tokens], readHighContrast func() bool, raw string) {
	blocks := helptipcore.ParseBlocks(raw)
	if len(blocks) == 0 {
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(5)).Children(func() {
		for _, b := range blocks {
			block := b
			switch block.Kind {
			case helptipcore.BlockRule:
				renderHairlineDivider(tokens, readHighContrast)
			case helptipcore.BlockBullet:
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Start), s.Gap(7)).Children(func() {
					ui.Box().Style(
						s.Width(4),
						s.Height(4),
						s.Radius(theme.RadiusPill),
						s.Margin(6, 0, 0, 0),
						s.NoShrink(true),
						s.Background(func() s.Color { return tokens.Get().Text.Tertiary }),
					).AccessHidden(true)
					ui.Spans(func() []ui.Span {
						return buildInlineSpans(*tokens.Get(), block.Runs)
					}).Style(
						s.Grow(1),
						s.MinWidth(0),
						s.LineHeight(theme.LineHeightCaption),
						paintutil.CaptionSize(tokens),
					)
				})
			default:
				ui.Spans(func() []ui.Span {
					return buildInlineSpans(*tokens.Get(), block.Runs)
				}).Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.LineHeight(theme.LineHeightCaption),
					paintutil.CaptionSize(tokens),
				)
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
				Text:  r.Text,
				Style: s.Of(s.TextColor(tok.Text.Primary), s.FontWeight(s.Semibold)),
			})
		case helptipcore.RunEmphasis:
			spans = append(spans, ui.Span{
				Text:  r.Text,
				Style: s.Of(s.TextColor(tok.Text.Secondary), s.Italic(true)),
			})
		case helptipcore.RunCode:
			codeStyle := s.Of(
				s.Font(tok.Typography.MonoFont),
				s.FontSize(tok.Typography.Micro),
				s.FontWeight(s.Medium),
				s.TextColor(tok.Text.Primary),
			)
			if !tok.Traits.FlatRestingSurfaces {
				codeStyle = s.Of(
					codeStyle,
					s.Background(tok.Surface.Hover),
					s.Radius(tok.Radius.Small),
					s.Padding(1, 4),
				)
			}
			spans = append(spans, ui.Span{
				Text:  r.Text,
				Style: codeStyle,
			})
		default:
			spans = append(spans, ui.Span{
				Text:  r.Text,
				Style: s.TextColor(tok.Text.Secondary),
			})
		}
	}
	return spans
}

func renderShortcutRows(tokens ui.Reader[*theme.Tokens], readHighContrast func() bool, items []ShortcutItem) {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(5)).Children(func() {
		for _, item := range items {
			it := item
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Wrap(true),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.GapX(10),
				s.GapY(4),
			).Children(func() {
				ui.Text(it.Label).Style(
					s.Grow(1),
					s.MinWidth(72),
					s.SingleLine(true),
					s.Ellipsis("…"),
					paintutil.SecondaryCaption(tokens),
				)
				ui.Row().Style(
					s.MaxWidth(s.Percent(100)),
					s.MinWidth(0),
					s.Shrink(1),
					s.Wrap(true),
					s.Align(s.Center),
					s.Gap(3),
				).Children(func() {
					for _, keyLabel := range it.Keys {
						shortcut.Kbd(keyLabel, shortcut.KbdOptions{
							Size:  shortcut.CapSmall,
							Muted: prop.True,
						})
					}
					if it.Note != "" {
						renderShortcutNote(tokens, readHighContrast, it.Note)
					}
				})
			})
		}
	})
}

func renderShortcutNote(tokens ui.Reader[*theme.Tokens], readHighContrast func() bool, note string) {
	runs := helptipcore.ParseInline(note)
	host := ui.Row().Style(s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.Shrink(1), s.Align(s.Center))
	if len(runs) == 1 && runs[0].Kind == helptipcore.RunCode {
		codeText := runs[0].Text
		host.Style(
			s.Height(20),
			s.Padding(0, 6),
			s.BorderWidth(theme.BorderWidthBase),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(
					s.Radius(tok.Radius.Small),
					s.Background(neutralFace(*tok, tok.Surface.Hover)),
					s.BorderColor(quietBorderColor(*tok, readHighContrast())),
				)
			}),
		).Children(func() {
			ui.Text(codeText).Style(
				s.MinWidth(0),
				s.Shrink(1),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.FontWeight(s.Semibold),
				s.Font(func() string { return tokens.Get().Typography.MonoFont }),
				paintutil.MicroSize(tokens),
				paintutil.PrimaryText(tokens),
			)
		})
		return
	}
	host.Children(func() {
		ui.Spans(func() []ui.Span {
			return buildInlineSpans(*tokens.Get(), runs)
		}).Style(
			s.MinWidth(0),
			s.Shrink(1),
			s.LineHeight(theme.LineHeightCaption),
			paintutil.CaptionSize(tokens),
		)
	})
}

func renderFooterAction(
	c *ui.Context,
	tokens ui.Reader[*theme.Tokens],
	act *Action,
	readOnlyHover bool,
	beginClose func() func(),
	available func() bool,
) {
	if readOnlyHover {
		// HoverCard contract forbids interactive buttons/links inside hover cards;
		// present footer text calmly as a read-only note in TriggerHover mode.
		ui.Text(act.Label).Style(
			s.LineHeight(theme.LineHeightCaption),
			s.NoShrink(true),
			s.SingleLine(true),
			paintutil.Caption(tokens),
		)
		return
	}

	if act.URL != "" && act.OnClick == nil {
		// Build a native link-role trigger so navigation is gated by the same
		// anchor-availability check as callback actions while preserving Enter
		// activation, Space scrolling, and external opening.
		linkEl := ui.Row().
			Role(ui.RoleLink).
			Label(act.Label).
			Description(i18n.Live(c, "linkExternal")).
			Focusable().
			DimDisabled(false)
		syncLinkFocusRing := func(tok *theme.Tokens) {
			if !linkEl.Valid() || tok == nil {
				return
			}
			if tok.Traits.StrokeElevation {
				linkEl.FocusRing(false)
			} else {
				tok.ConfigureFocusRing(linkEl, false)
			}
		}
		syncLinkFocusRing(tokens.Peek())
		readers.WatchUint64(func() uint64 {
			return paintutil.TokenStamp(tokens.Get())
		}, func(_, _ uint64) {
			syncLinkFocusRing(tokens.Peek())
		})

		linkEl.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			base := s.Of(
				s.AlignSelf(s.Start),
				s.MaxWidth(s.Percent(100)),
				s.MinWidth(0),
				s.MinHeight(20),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Gap(4),
				s.Radius(tok.Radius.Small),
				s.Cursor(s.CursorPointer),
				s.TextColor(tok.Action.InlineText),
				s.Hover(s.TextColor(tok.Action.InlineHover), s.Underline(true)),
				s.Pressed(s.TextColor(tok.Action.InlineHover), s.Underline(true)),
				s.Disabled(s.TextColor(tok.Disabled.Text), s.Cursor(s.CursorDefault), s.Underline(false)),
			)
			if tok.Traits.StrokeElevation {
				return s.Of(base, oledStrokeAttr(*tok, false, false))
			}
			return base
		}))

		linkEl.Children(func() {
			ui.Text(act.Label).Style(
				s.MinWidth(0),
				s.Shrink(1),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.LineHeight(theme.LineHeightCaption),
				paintutil.CaptionSize(tokens),
			).AccessHidden(true)
			ui.Icon(icons.ExternalLink()).Style(
				s.Width(theme.IconSmall),
				s.Height(theme.IconSmall),
				s.NoShrink(true),
			).AccessHidden(true)
		})

		targetURL := act.URL
		keepOpen := act.KeepOpen
		mount.BindGuardedClick(linkEl, available, func() {
			var closeIfSame func()
			if !keepOpen && beginClose != nil {
				closeIfSame = beginClose()
			}
			c.OpenURL(targetURL)
			if closeIfSame != nil {
				closeIfSame()
			}
		})
		return
	}

	btn := button.Button(act.Label, button.Options{
		Style: button.Style{
			Size:    button.Compact,
			Variant: button.Quiet,
		},
		EndIcon: icons.ChevronRight,
	}).Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Height(26),
		s.Justify(s.SpaceBetween),
		s.LineHeight(theme.LineHeightCaption),
		s.TextColor(func() s.Color { return tokens.Get().Selection.Mark }),
	)

	onClick := act.OnClick
	keepOpen := act.KeepOpen
	mount.BindGuardedClick(btn, available, func() {
		var closeIfSame func()
		if !keepOpen && beginClose != nil {
			closeIfSame = beginClose()
		}
		if onClick != nil {
			onClick()
		}
		if closeIfSame != nil {
			closeIfSame()
		}
	})
}
