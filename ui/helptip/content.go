package helptip

import (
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
	readTrigger, triggerDyn, _ := readers.Initial(o.Trigger, o.TriggerFunc)
	readTitle, titleDyn, _ := readers.InitialString(o.Title, o.TitleFunc)
	readMarkdown, mdDyn, _ := readers.InitialString(o.Markdown, o.MarkdownFunc)
	readSections, sectionsDyn := readers.Slice(o.Sections, o.SectionsFunc)
	readFooter, footerDyn := readers.Replace(o.Footer, o.FooterFunc)
	readDisabled, disabledDyn, initDisabled := readers.InitialBool(o.Disabled, o.DisabledFunc)

	probe := paintutil.NewHostProbe(false, nil, nil)
	tokens := probe.Tokens()
	el := renderCardBody(resolvedBodyOpts{
		readTrigger:  readTrigger,
		triggerDyn:   triggerDyn,
		readTitle:    readTitle,
		titleDyn:     titleDyn,
		readMarkdown: readMarkdown,
		mdDyn:        mdDyn,
		readSections: readSections,
		sectionsDyn:  sectionsDyn,
		readFooter:   readFooter,
		footerDyn:    footerDyn,
		readDisabled: readDisabled,
		disabledDyn:  disabledDyn,
		initDisabled: initDisabled,
	}, nil, nil, nil, tokens)
	probe.Attach(el)
	return el
}

func renderCardBody(
	o resolvedBodyOpts,
	beginClose func() func(),
	available func() bool,
	maxContentHeight ui.Reader[float32],
	tokens ui.Reader[*theme.Tokens],
) ui.Element {
	c := ui.Current()
	readHighContrast := func() bool {
		return tokens.Get().HighContrast || c.Preferences().HighContrast
	}

	buildUpperContent := func(title, md string, sections []Section, readOnlyHover bool) {
		hasHeader := strings.TrimSpace(title) != "" || strings.TrimSpace(md) != ""
		hasContentAbove := false

		// 1. Optional top summary block (title + concise Markdown overview).
		if hasHeader {
			hasContentAbove = true
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(5)).Children(func() {
				if strings.TrimSpace(title) != "" {
					ui.Text(title).Style(s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(
							s.FontSize(tok.Typography.Label),
							s.FontWeight(s.Semibold),
							s.TextColor(tok.Text.Primary),
							s.LineHeight(theme.LineHeightCompact),
						)
					}))
				}
				if strings.TrimSpace(md) != "" {
					renderMarkdownBlocks(tokens, readHighContrast, md)
				}
			})
		}

		// 2. Grouped sections separated automatically by crisp hairline dividers.
		for _, sec := range sections {
			if sec.empty() {
				continue
			}
			if hasContentAbove {
				renderHairlineDivider(tokens, readHighContrast)
			}
			hasContentAbove = true
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).Children(func() {
				if strings.TrimSpace(sec.Heading) != "" {
					ui.Text(sec.Heading).Style(s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(
							s.FontSize(tok.Typography.Micro),
							s.FontWeight(s.Semibold),
							s.TextColor(tok.Text.Muted),
							s.SingleLine(true),
						)
					}))
				}
				if strings.TrimSpace(sec.Markdown) != "" {
					renderMarkdownBlocks(tokens, readHighContrast, sec.Markdown)
				}
				if len(sec.Shortcuts) > 0 {
					renderShortcutRows(tokens, readHighContrast, sec.Shortcuts)
				}
				if sec.Body != nil {
					if readOnlyHover {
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

	host := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true)).DimDisabled(false)
	if o.disabledDyn {
		host.Disabled(o.readDisabled)
	} else if o.initDisabled {
		host.Disabled(true)
	}
	hostProbe := paintutil.NewHostProbe(false, nil, nil)
	hostProbe.Attach(host)

	renderBodyInner := func() {
		readOnlyHover := ui.Untrack(o.readTrigger) == TriggerHover
		title := ui.Untrack(o.readTitle)
		md := ui.Untrack(o.readMarkdown)
		sections := ui.Untrack(o.readSections)
		footer := ui.Untrack(o.readFooter)
		hasFooter := actionHasLabel(footer)
		hasHeader := strings.TrimSpace(title) != "" || strings.TrimSpace(md) != ""
		hasSections := false
		for _, sec := range sections {
			if !sec.empty() {
				hasSections = true
				break
			}
		}
		hasUpper := hasHeader || hasSections
		pinned := hasFooter && hasUpper && maxContentHeight != nil && maxContentHeight.Peek() >= minPinnedFooterContentH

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
						buildUpperContent(title, md, sections, readOnlyHover)
					})
				})
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Padding(0, 14, 12, 14), s.Gap(10)).Children(func() {
					renderHairlineDivider(tokens, readHighContrast)
					renderFooterAction(c, tokens, footer, readOnlyHover, o.readDisabled, o.disabledDyn, o.initDisabled, hostProbe, beginClose, available)
				})
			})
			return
		}

		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Padding(12, 14), s.Gap(10)).DimDisabled(false).Children(func() {
			buildUpperContent(title, md, sections, readOnlyHover)
			if hasFooter {
				if hasUpper {
					renderHairlineDivider(tokens, readHighContrast)
				}
				renderFooterAction(c, tokens, footer, readOnlyHover, o.readDisabled, o.disabledDyn, o.initDisabled, hostProbe, beginClose, available)
			}
		})
	}

	isDynamicBody := o.triggerDyn || o.titleDyn || o.mdDyn || o.sectionsDyn || o.footerDyn || maxContentHeight != nil
	host.Children(func() {
		if !isDynamicBody {
			renderBodyInner()
			return
		}
		var contentGen uint64
		ui.DynamicOn(func() uint64 {
			if o.triggerDyn {
				_ = o.readTrigger()
			}
			if o.titleDyn {
				_ = o.readTitle()
			}
			if o.mdDyn {
				_ = o.readMarkdown()
			}
			if o.sectionsDyn {
				_ = o.readSections()
			}
			if o.footerDyn {
				_ = o.readFooter()
			}
			if maxContentHeight != nil {
				_ = maxContentHeight.Get() >= minPinnedFooterContentH
			}
			contentGen++
			return contentGen
		}, func(_ uint64) {
			renderBodyInner()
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
						s.Dynamic(func() s.Attr {
							return s.Background(tokens.Get().Text.Tertiary)
						}),
					).AccessHidden(true)
					ui.Spans(func() []ui.Span {
						return buildInlineSpans(*tokens.Get(), block.Runs)
					}).Style(
						s.Grow(1),
						s.MinWidth(0),
						s.LineHeight(theme.LineHeightCaption),
						s.Dynamic(func() s.Attr {
							return s.FontSize(tokens.Get().Typography.Caption)
						}),
					)
				})
			default:
				ui.Spans(func() []ui.Span {
					return buildInlineSpans(*tokens.Get(), block.Runs)
				}).Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.LineHeight(theme.LineHeightCaption),
					s.Dynamic(func() s.Attr {
						return s.FontSize(tokens.Get().Typography.Caption)
					}),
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
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(
							s.FontSize(tok.Typography.Caption),
							s.TextColor(tok.Text.Secondary),
						)
					}),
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
							Muted: true,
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
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.Font(tok.Typography.MonoFont),
						s.FontSize(tok.Typography.Micro),
						s.TextColor(tok.Text.Primary),
					)
				}),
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
			s.Dynamic(func() s.Attr {
				return s.FontSize(tokens.Get().Typography.Caption)
			}),
		)
	})
}

func renderFooterAction(
	c *ui.Context,
	tokens ui.Reader[*theme.Tokens],
	act *Action,
	readOnlyHover bool,
	readDisabled func() bool,
	disabledDyn bool,
	initDisabled bool,
	probe *paintutil.HostProbe,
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
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(
					s.FontSize(tok.Typography.Caption),
					s.TextColor(tok.Text.Muted),
				)
			}),
		)
		return
	}

	isDis := func() bool {
		return (readDisabled != nil && ui.Untrack(readDisabled)) || (probe != nil && probe.Peek())
	}

	if act.URL != "" && act.OnClick == nil {
		// Build a native link-role trigger so navigation is gated by the same
		// anchor-availability check as callback actions while preserving Enter
		// activation, Space scrolling, and external opening.
		linkEl := ui.Row().
			Role(ui.RoleLink).
			Label(act.Label).
			Description(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "linkExternal", nil)
			}).
			Focusable().
			DimDisabled(false)
		if disabledDyn {
			linkEl.Disabled(readDisabled)
		} else if initDisabled {
			linkEl.Disabled(true)
		}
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
		ui.Watch(tokens.Get, func(next, _ *theme.Tokens) {
			syncLinkFocusRing(next)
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
				s.Dynamic(func() s.Attr {
					return s.FontSize(tokens.Get().Typography.Caption)
				}),
			).AccessHidden(true)
			ui.Icon(icons.ExternalLink()).Style(
				s.Width(theme.IconSmall),
				s.Height(theme.IconSmall),
				s.NoShrink(true),
			).AccessHidden(true)
		})

		guard := mount.GuardPress(linkEl, probe, nil, func() bool { return probe.Peek() || isDis() })
		targetURL := act.URL
		keepOpen := act.KeepOpen
		linkEl.OnClick(func() {
			if !guard.AllowClick() {
				return
			}
			if available != nil && !available() {
				return
			}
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

	btnStyle := button.Style{
		Size:    button.Compact,
		Variant: button.Quiet,
	}
	if disabledDyn {
		btnStyle.DisabledFunc = readDisabled
	} else if initDisabled {
		btnStyle.Disabled = true
	}
	btn := button.Button(act.Label, button.Options{
		Style:   btnStyle,
		EndIcon: icons.ChevronRight(),
	}).Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Height(26),
		s.Justify(s.SpaceBetween),
		s.LineHeight(theme.LineHeightCaption),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			return s.Of(
				s.TextColor(tok.Selection.Mark),
				s.Cursor(s.CursorPointer),
				s.Disabled(s.TextColor(tok.Disabled.Text), s.Cursor(s.CursorDefault)),
			)
		}),
	)

	guard := mount.GuardPress(btn, probe, nil, func() bool { return probe.Peek() || isDis() })
	onClick := act.OnClick
	keepOpen := act.KeepOpen
	btn.OnClick(func() {
		if !guard.AllowClick() {
			return
		}
		if available != nil && !available() {
			return
		}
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
