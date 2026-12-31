package helptip

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/helptipcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/overlaychrome"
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
	}, &bodyHooks{}, nil, nil)
}

func renderCardBody(
	cfg bodyConfig,
	hooks *bodyHooks,
	maxContentHeight ui.Reader[float32],
	tokens ui.Reader[*theme.Tokens],
) ui.Element {
	c := ui.Current()

	host := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true)).DimDisabled(false)
	if tokens == nil {
		tokens = paintutil.ObserveTheme(host)
	}

	hasFooter := actionHasLabel(cfg.footer)
	interactiveFooter := hasFooter && !cfg.readOnlyHover
	hooks.link = interactiveFooter && cfg.footer.URL != "" && cfg.footer.OnClick == nil
	hooks.spaceHeld = false

	var rtl ui.Reader[bool]
	if interactiveFooter && !hooks.link {
		rtl = mount.WatchRTL(c, host)
	}

	var (
		captureFooterPress    func() func() bool
		isBodyAvailableCommit func() bool
	)
	if interactiveFooter {
		hostSentinel := paintutil.DisabledProbe(host)
		ui.OnCleanup(func() { hostSentinel = ui.Element{} })

		checkBody := func(commit bool) bool {
			if commit {
				ui.Flush()
			}
			if !host.Valid() || paintutil.DisabledNow(host, hostSentinel) {
				return false
			}
			return hooks.available == nil || hooks.available(commit)
		}

		captureFooterPress = func() func() bool {
			if !checkBody(false) {
				return readers.False
			}
			var pressedGen uint64
			if hooks.sessionGen != nil {
				pressedGen = hooks.sessionGen()
			}
			return func() bool {
				return hooks.sessionGen == nil || hooks.sessionGen() == pressedGen
			}
		}

		isBodyAvailableCommit = func() bool { return checkBody(true) }
	}

	renderFooter := func() {
		hooks.footer = renderFooterAction(c, tokens, rtl, cfg.footer, cfg.readOnlyHover, hooks.beginClose, captureFooterPress, isBodyAvailableCommit)
	}

	nonEmptySections := make([]Section, 0, len(cfg.sections))
	for _, sec := range cfg.sections {
		if !sec.empty() {
			nonEmptySections = append(nonEmptySections, sec)
		}
	}
	hasSections := len(nonEmptySections) > 0

	titleText := ui.NewMemo(func() string { return prop.ReadText(cfg.title) })
	hasTitle := ui.NewMemo(func() bool { return strings.TrimSpace(titleText.Get()) != "" })

	mdText := ui.NewMemo(func() string { return prop.ReadText(cfg.markdown) })
	mdBlocks := ui.NewMemoFunc(func() []helptipcore.Block {
		return helptipcore.ParseBlocks(mdText.Get())
	}, blocksEqual)
	hasMD := ui.NewMemo(func() bool { return len(mdBlocks.Get()) > 0 })
	singleParaMD := ui.NewMemo(func() bool {
		b := mdBlocks.Get()
		return len(b) == 1 && b[0].Kind == helptipcore.BlockParagraph
	})

	hasHeader := ui.NewMemo(func() bool { return hasTitle.Get() || hasMD.Get() })
	hasUpper := ui.NewMemo(func() bool { return hasSections || hasHeader.Get() })

	renderDynamicMarkdown := func() {
		ui.Show(singleParaMD, func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(5)).Children(func() {
				ui.Spans(func() []ui.Span {
					b := mdBlocks.Get()
					if len(b) == 0 {
						return nil
					}
					return overlaychrome.HelpInlineSpans(*tokens.Get(), b[0].Runs)
				}).Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.LineHeight(theme.LineHeightCaption),
					paintutil.CaptionSize(tokens),
				)
			})
		}, func() {
			ui.Show(hasMD, func() {
				var prevKinds []helptipcore.BlockKind
				var shapeRev uint64
				mount.KeyedUint64(func() uint64 {
					blocks := mdBlocks.Get()
					if !blockKindsEqual(prevKinds, blocks) {
						kinds := make([]helptipcore.BlockKind, len(blocks))
						for i, b := range blocks {
							kinds[i] = b.Kind
						}
						prevKinds = kinds
						shapeRev++
					}
					return shapeRev
				}, func(uint64) {
					renderReactiveMarkdownBlocks(tokens, mdBlocks, prevKinds)
				})
			})
		})
	}

	buildUpperContent := func() {
		// 1. Optional top summary block (title + concise Markdown overview).
		ui.Show(hasHeader, func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(5)).Children(func() {
				ui.Show(hasTitle, func() {
					ui.Text(titleText).Style(
						paintutil.PrimaryLabel(tokens),
						s.FontWeight(s.Semibold),
						s.LineHeight(theme.LineHeightCompact),
					)
				})
				renderDynamicMarkdown()
			})
		})

		// 2. Grouped sections separated automatically by crisp hairline dividers.
		for i, sec := range nonEmptySections {
			if i == 0 {
				ui.Show(hasHeader, func() {
					renderHairlineDivider(tokens)
				})
			} else {
				renderHairlineDivider(tokens)
			}
			secCopy := sec
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).Children(func() {
				if strings.TrimSpace(secCopy.Heading) != "" {
					overlaychrome.HelpSectionHeading(tokens, prop.Str(secCopy.Heading))
				}
				if strings.TrimSpace(secCopy.Markdown) != "" {
					renderMarkdownBlocks(tokens, secCopy.Markdown)
				}
				if len(secCopy.Shortcuts) > 0 {
					renderShortcutRows(tokens, secCopy.Shortcuts)
				}
				if secCopy.Body != nil {
					if cfg.readOnlyHover {
						// Enforce read-only semantics for custom slots inside
						// TriggerHover while keeping static legend colors intact.
						ui.Box().Style(s.Width(s.Fill), s.MinWidth(0)).
							Disabled(true).DimDisabled(false).Children(secCopy.Body)
					} else {
						secCopy.Body()
					}
				}
			})
		}
	}

	host.Children(func() {
		if !hasFooter || maxContentHeight == nil {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Padding(12, 14), s.Gap(10)).DimDisabled(false).Children(func() {
				buildUpperContent()
				if hasFooter {
					ui.Show(hasUpper, func() {
						renderHairlineDivider(tokens)
					})
					renderFooter()
				}
			})
			return
		}

		pinned := ui.NewMemo(func() bool {
			return hasUpper.Get() && maxContentHeight.Get() >= minPinnedFooterContentH
		})
		col := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(0),
			s.Dynamic(func() s.Attr {
				if pinned.Get() {
					return s.MaxHeight(maxContentHeight.Get())
				}
				return s.NoShrink(true)
			}),
		).DimDisabled(false)
		col.Children(func() {
			scroll := ui.NewScrollState()
			body := ui.ScrollView().TrackScroll(scroll)
			whole := hooks.scrollKey
			hooks.scrollKey = func(k ui.KeyEvent) bool {
				if pinned.Peek() {
					return overlay.ScrollBodyKey(k, body, scroll)
				}
				return whole(k)
			}
			body.Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr {
					if pinned.Get() {
						return s.Of(s.Overflow(s.Scroll), s.MinHeight(0), s.Shrink(1))
					}
					return s.Of(s.Overflow(s.Visible), s.NoShrink(true))
				}),
			).Children(func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.NoShrink(true),
					s.Gap(10),
					s.Dynamic(func() s.Attr {
						if hasUpper.Get() {
							return s.Padding(12, 14, 10, 14)
						}
						return s.Padding(0)
					}),
				).Children(buildUpperContent)
			})
			ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.NoShrink(true),
				s.Gap(10),
				s.Dynamic(func() s.Attr {
					if hasUpper.Get() {
						return s.Padding(0, 14, 12, 14)
					}
					return s.Padding(12, 14)
				}),
			).Children(func() {
				ui.Show(hasUpper, func() {
					renderHairlineDivider(tokens)
				})
				renderFooter()
				hooks.footer.OnKey(func(k ui.KeyEvent) bool {
					if hooks.link && k.Key == ui.KeySpace && k.Mods&^ui.Shift == 0 {
						k.Key = ui.KeyPageDown
						if k.Mods == ui.Shift {
							k.Key, k.Mods = ui.KeyPageUp, 0
						}
					}
					return hooks.scrollKey(k)
				})
			})
		})
	})

	return host
}

func blockKindsEqual(kinds []helptipcore.BlockKind, blocks []helptipcore.Block) bool {
	if len(kinds) != len(blocks) {
		return false
	}
	for i, b := range blocks {
		if kinds[i] != b.Kind {
			return false
		}
	}
	return true
}

func blocksEqual(a, b []helptipcore.Block) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Kind != b[i].Kind || !slices.Equal(a[i].Runs, b[i].Runs) {
			return false
		}
	}
	return true
}

func renderHairlineDivider(tokens ui.Reader[*theme.Tokens]) {
	rule := divider.Divider(divider.Options{Hairline: true, Decorative: true})
	rule.Style(s.Background(func() s.Color {
		return tokens.Get().Border.Separator
	}))
}

func renderMarkdownBlocks(tokens ui.Reader[*theme.Tokens], raw string) {
	renderParsedMarkdownBlocks(tokens, helptipcore.ParseBlocks(raw))
}

func renderReactiveMarkdownBlocks(tokens ui.Reader[*theme.Tokens], mdBlocks ui.Reader[[]helptipcore.Block], kinds []helptipcore.BlockKind) {
	if len(kinds) == 0 {
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(5)).Children(func() {
		for i, kind := range kinds {
			idx, k := i, kind
			renderMarkdownBlock(tokens, k, func() []ui.Span {
				blocks := mdBlocks.Get()
				if idx >= len(blocks) || blocks[idx].Kind != k {
					return nil
				}
				return overlaychrome.HelpInlineSpans(*tokens.Get(), blocks[idx].Runs)
			})
		}
	})
}

func renderParsedMarkdownBlocks(tokens ui.Reader[*theme.Tokens], blocks []helptipcore.Block) {
	if len(blocks) == 0 {
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(5)).Children(func() {
		for _, b := range blocks {
			block := b
			renderMarkdownBlock(tokens, block.Kind, func() []ui.Span {
				return overlaychrome.HelpInlineSpans(*tokens.Get(), block.Runs)
			})
		}
	})
}

func renderMarkdownBlock(tokens ui.Reader[*theme.Tokens], kind helptipcore.BlockKind, spans func() []ui.Span) {
	switch kind {
	case helptipcore.BlockRule:
		renderHairlineDivider(tokens)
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
			ui.Spans(spans).Style(
				s.Grow(1),
				s.MinWidth(0),
				s.LineHeight(theme.LineHeightCaption),
				paintutil.CaptionSize(tokens),
			)
		})
	default:
		ui.Spans(spans).Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.LineHeight(theme.LineHeightCaption),
			paintutil.CaptionSize(tokens),
		)
	}
}

func renderShortcutRows(tokens ui.Reader[*theme.Tokens], items []ShortcutItem) {
	rows := make([]overlaychrome.HelpShortcut, len(items))
	for i, item := range items {
		rows[i] = overlaychrome.HelpShortcut{
			Label: prop.Str(item.Label),
			Keys:  item.Keys,
		}
		if item.Note != "" {
			rows[i].Note = prop.Str(item.Note)
		}
	}
	overlaychrome.HelpShortcutRows(tokens, rows, func(keyLabel string) {
		shortcut.Kbd(keyLabel, shortcut.KbdOptions{
			Size: shortcut.CapSmall,
		}).Style(s.BorderColor(func() s.Color {
			return tokens.Get().Border.Subtle
		}))
	})
}

func renderFooterAction(
	c *ui.Context,
	tokens ui.Reader[*theme.Tokens],
	rtl ui.Reader[bool],
	act *Action,
	readOnlyHover bool,
	beginClose func() func(),
	capturePress func() func() bool,
	commitAvailable func() bool,
) ui.Element {
	if readOnlyHover {
		// HoverCard contract forbids interactive buttons/links inside hover cards;
		// present footer text calmly as a read-only note in TriggerHover mode.
		ui.Text(act.Label).Style(
			s.LineHeight(theme.LineHeightCaption),
			s.NoShrink(true),
			s.SingleLine(true),
			paintutil.Caption(tokens),
		)
		return ui.Element{}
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
		theme.BindCompactControl(linkEl, tokens, false, false)

		linkEl.Style(
			s.AlignSelf(s.Start),
			s.MaxWidth(s.Percent(100)),
			s.MinWidth(0),
			s.MinHeight(20),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Gap(4),
			s.Cursor(s.CursorPointer),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(
					s.Radius(tok.Radius.Small),
					s.TextColor(tok.Action.InlineText),
					s.Hover(s.TextColor(tok.Action.InlineHover), s.Underline(true)),
					s.Pressed(s.TextColor(tok.Action.InlineHover), s.Underline(true)),
					s.Disabled(
						s.Background(s.Transparent),
						s.BorderColor(s.Transparent),
						s.Shadow(s.BoxShadow{}),
						s.TextColor(tok.Disabled.Text),
						s.Cursor(s.CursorDefault),
						s.Underline(false),
					),
				)
			}),
		)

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
		bindFooterClick(linkEl.OnKey(mount.RepeatEnter), act.KeepOpen, beginClose, capturePress, commitAvailable, func() {
			c.OpenURL(targetURL)
		})
		return linkEl
	}

	btn := button.Button(act.Label, button.Options{
		Style: button.Style{
			Size:    button.Compact,
			Variant: button.Quiet,
		},
		EndIcon: func() *ui.SVG {
			if rtl != nil && rtl.Get() {
				return icons.ChevronLeft()
			}
			return icons.ChevronRight()
		},
	}).Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Height(26),
		s.Justify(s.SpaceBetween),
		s.LineHeight(theme.LineHeightCaption),
		s.TextColor(func() s.Color { return tokens.Get().Selection.Mark }),
	)

	bindFooterClick(btn.OnKey(mount.RepeatActivation), act.KeepOpen, beginClose, capturePress, commitAvailable, act.OnClick)
	return btn
}

func bindFooterClick(
	el ui.Element,
	keepOpen bool,
	beginClose func() func(),
	capturePress func() func() bool,
	commitAvailable func() bool,
	action func(),
) {
	blocked := mount.GuardTargetRelease(el, capturePress)
	el.OnClick(func() {
		if blocked() || (commitAvailable != nil && !commitAvailable()) {
			return
		}
		var closeIfSame func()
		if !keepOpen && beginClose != nil {
			closeIfSame = beginClose()
		}
		if action != nil {
			action()
		}
		if closeIfSame != nil {
			closeIfSame()
		}
	})
}
