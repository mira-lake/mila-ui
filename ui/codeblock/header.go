package codeblock

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/codeblockcore"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func installToolPressGuard(b ui.Element, isDisabled func() bool) func() bool {
	blocked := mount.GuardSelfRelease(b)
	b.OnKey(mount.RepeatActivation)
	return func() bool {
		return !blocked() && b.Valid() && (isDisabled == nil || !isDisabled())
	}
}

func bindToolClick(b ui.Element, isDisabled func() bool, action func()) {
	allow := installToolPressGuard(b, isDisabled)
	b.OnClick(func() {
		if allow() {
			action()
		}
	})
}

func buildCodeBlockCopyTool(
	c *ui.Context,
	sourceRev *ui.Signal[uint64],
	text func() string,
	isDisabled func() bool,
	readSuffix func() string,
) (ui.Element, ui.Reader[clipboard.Status]) {
	const feedbackDuration = 2 * time.Second
	status := ui.NewSignal(clipboard.Idle).OwnedWrite()
	label := ui.NewMemo(func() string {
		key := "codeBlockCopy"
		switch status.Get() {
		case clipboard.Succeeded:
			key = "codeBlockCopied"
		case clipboard.Failed:
			key = "copyFailed"
		}
		suffix := ""
		if readSuffix != nil {
			suffix = readSuffix()
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil) + suffix
	})
	glyph := ui.NewMemo(func() *ui.SVG {
		switch status.Get() {
		case clipboard.Succeeded:
			return icons.Check()
		case clipboard.Failed:
			return icons.TriangleAlert()
		default:
			return icons.Copy()
		}
	})
	bStyle := button.Style{
		Variant:  button.Quiet,
		Size:     button.Compact,
		IconOnly: true,
	}
	b := button.Button(label.Get, button.Options{Style: bStyle, Icon: glyph.Get}).KeepFocus()
	blocked := mount.GuardTargetRelease(b, func() func() bool {
		rev := sourceRev.Peek()
		return func() bool { return sourceRev.Peek() == rev }
	})
	allow := func() bool {
		return !blocked() && (isDisabled == nil || !isDisabled())
	}
	receipt := clipboard.Bind(b, text, clipboard.Options[uint64]{
		Source:   sourceRev,
		Duration: feedbackDuration,
		Allow:    allow,
	})
	readers.WatchInt(func() int { return int(receipt.Get()) }, func(next, _ int) {
		status.Set(clipboard.Status(next))
	})

	return b, status
}

type headerDeps struct {
	c              *ui.Context
	st             *State
	opts           Options
	wrapSig        *ui.Signal[bool]
	lineNumbersSig *ui.Signal[bool]
	collapsedSig   *ui.Signal[bool]
	sourceSig      *ui.Signal[uint64]
	localTokens    ui.Reader[*theme.Tokens]
	collapsed      *ui.Memo[bool]
	quietToolbar   *ui.Memo[bool]
	showLatest     *ui.Memo[bool]
	effectiveDis   *ui.Memo[bool]
	isDisNow       func() bool
	onJumpLatest   func(bool)
	latestFallback func() ui.Element
	bodyFocused    func() bool
}

func buildCodeBlockHeader(hd headerDeps) (find ui.Element, allowFind func() bool) {
	c := hd.c
	st := hd.st
	o := hd.opts
	readTitle := func() string { return prop.ReadText(o.Title) }
	readLanguage := func() string { return prop.ReadText(o.Language) }

	minH := float32(36)
	padV, padH, gap := float32(4), float32(8), float32(6)
	if o.Compact {
		minH, padV, padH, gap = 26, 1, 5, 4
	} else if o.Embedded {
		minH, padV, padH, gap = 28, 2, 8, 6
	}

	row := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Center),
		s.MinHeight(minH),
		s.Padding(padV, padH),
		s.Gap(gap),
	)
	if o.Embedded {
		row.Style(s.Dynamic(func() s.Attr {
			if hd.collapsed.Get() {
				return s.Attr{}
			}
			return s.Of(
				s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
				s.BorderColor(hd.localTokens.Get().Border.Hairline),
			)
		}))
	}

	var collapse ui.Element
	restoreFocus := func(pointer bool) {
		if hd.bodyFocused() || find.Focused() {
			collapse.Focus(ui.FocusOptions{NoRing: pointer, PreventScroll: true})
		}
	}
	if o.Collapsible {
		// Observe collapse before the body hides and Find becomes disabled.
		ui.Watch(hd.collapsed.Get, func(collapsed, _ bool) {
			if collapsed {
				restoreFocus(false)
			}
		})
	}
	var latestHolder ui.Element
	row.Children(func() {
		if o.Collapsible {
			latestHolder = mount.FocusAnchor(ui.Box().Style(s.Position(s.Absolute), s.Size(0))).AccessHidden(true)
		}
		if o.Compact {
			collapse = buildCompactBlockTitle(hd, readTitle)
		} else if o.Embedded {
			hasTitle := ui.NewMemo(func() bool { return readTitle() != "" })
			ui.Show(hasTitle, func() {
				codechrome.TruncatedText(
					readTitle,
					s.Of(s.Grow(1), s.Overflow(s.Clip)),
					s.Of(
						s.Overflow(s.Clip),
						s.FontWeight(500),
						paintutil.CaptionSize(hd.localTokens),
						paintutil.MutedText(hd.localTokens),
					),
				)
			}, func() {
				ui.Spacer()
			})
		} else {
			ui.Icon(icons.FileCode()).
				Style(
					s.Width(14),
					s.Height(14),
					s.Shrink(0),
					paintutil.MutedText(hd.localTokens),
				).
				AccessHidden(true)
			hasTitle := ui.NewMemo(func() bool { return readTitle() != "" })
			ui.Show(hasTitle, func() {
				codechrome.TruncatedText(
					readTitle,
					s.Of(s.Grow(1), s.Overflow(s.Clip)),
					s.Of(
						s.Overflow(s.Clip),
						s.FontWeight(500),
						paintutil.BodySize(hd.localTokens),
					),
				)
			}, func() {
				ui.Spacer()
			})
		}

		showLangMemo := ui.NewMemo(func() bool {
			_ = hd.sourceSig.Get()
			optLang := readLanguage()
			if !o.Compact {
				return true
			}
			return o.Controls && resolvedLanguageName(st, optLang) != ""
		})
		ui.Show(showLangMemo, func() {
			langLabel := func() string {
				_ = hd.sourceSig.Get()
				optLang := readLanguage()
				detected := resolvedLanguageName(st, optLang)
				var plainFallback string
				if detected == "" && optLang == "" {
					plainFallback = i18n.TextFor(i18n.ResolveLocaleIn(c), "codeBlockPlain", nil)
				}
				return codeblockcore.LanguageLabel(optLang, detected, plainFallback)
			}
			langSize := paintutil.CaptionSize(hd.localTokens)
			if o.Embedded {
				langSize = paintutil.MicroSize(hd.localTokens)
			}
			codechrome.TruncatedText(
				langLabel,
				s.Of(s.MaxWidth(90), s.Overflow(s.Clip)),
				s.Of(
					s.Overflow(s.Clip),
					langSize,
					paintutil.MutedText(hd.localTokens),
				),
			)
		})

		tools := ui.Row().Style(s.Wrap(true), s.MinWidth(24), s.Gap(2), s.Align(s.Center))
		tools.Children(func() {
			applyQuietTint := func(b ui.Element, active func() bool) {
				b.Style(s.Dynamic(func() s.Attr {
					if active != nil && active() {
						return s.Attr{}
					}
					if hd.quietToolbar.Get() && !hd.effectiveDis.Get() {
						return s.TextColor(hd.localTokens.Get().Text.Muted)
					}
					return s.Attr{}
				}))
			}

			actionTool := func(key string, labelFn func() string, glyph *ui.SVG, active func() bool, action func()) ui.Element {
				fullLabel := func() string {
					return codeblockcore.CompactToolLabel(labelFn(), o.Compact, readTitle())
				}
				b := codechrome.QuietTool(fullLabel, glyph).Key(key)
				if active != nil {
					codechrome.StyleActiveToolWhen(b, active, .1)
				}
				applyQuietTint(b, active)
				if action != nil {
					bindToolClick(b, hd.isDisNow, action)
				}
				return b
			}

			choiceTool := func(key string, labelKey string, glyph *ui.SVG, checked ui.Reader[bool], toggle func()) {
				labelFn := func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), labelKey, nil)
				}
				if !o.Compact {
					actionTool(key, labelFn, glyph, checked.Get, toggle)
					return
				}
				fullLabel := func() string {
					return codeblockcore.CompactToolLabel(labelFn(), true, readTitle())
				}
				b := choiceinput.Checkbox(checked, hd.effectiveDis).
					Key(key).
					Style(s.Align(s.Center), s.Justify(s.Center)).
					KeepFocus().
					Label(fullLabel).
					Tooltip(fullLabel)
				bStyle := button.Style{
					Variant:  button.Quiet,
					Size:     button.Compact,
					IconOnly: true,
				}
				button.StyleButton(b, bStyle)
				codechrome.StyleActiveToolWhen(b, checked.Get, .1)
				applyQuietTint(b, checked.Get)
				button.RenderContent(b, fullLabel, button.Options{Style: bStyle, Icon: func() *ui.SVG { return glyph }})
				bindToolClick(b, hd.isDisNow, toggle)
			}

			if o.Controls {
				findLabel := func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "codeBlockFind", nil)
				}
				// Disable the Find button while collapsed; PanelParts.Bind installs its
				// own click handler and mountBlockBody re-installs our guarded click.
				find = actionTool("find", findLabel, icons.Search(), nil, nil).Disabled(hd.collapsed.Get)
				allowFind = installToolPressGuard(find, hd.isDisNow)
			}

			ui.Show(hd.showLatest, func() {
				latestLabel := func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "codeBlockLatest", nil)
				}
				b := actionTool("latest", latestLabel, icons.ArrowDownToLine(), nil, nil)
				active, hidden := c.WindowActive(), c.WindowHidden()
				focused := ui.Untrack(b.Focused)
				b.OnFocus(func(on bool) { focused = on })
				ui.OnCleanup(func() {
					if !focused || !active.Peek() || hidden.Peek() || c.FocusInOverlay() || ui.Untrack(c.Root().FocusWithin) {
						return
					}
					if hd.isDisNow != nil && hd.isDisNow() {
						return
					}
					if hd.collapsed.Peek() {
						if collapse.Valid() {
							collapse.Focus(ui.FocusOptions{PreventScroll: true})
						}
						return
					}
					if hd.latestFallback != nil {
						if v := hd.latestFallback(); v.Valid() {
							v.Focus(ui.FocusOptions{PreventScroll: true})
							if ui.Untrack(v.Focused) || ui.Untrack(c.Root().FocusWithin) || c.FocusInOverlay() {
								return
							}
							if !latestHolder.Valid() {
								return
							}
							// Hold focus on a surviving header anchor while body.Hidden clears
							// so a subsequent host Blur or focus change cancels the transfer.
							latestHolder.Focus(ui.FocusOptions{PreventScroll: true, NoRing: true})
							c.Post(func() {
								if !latestHolder.Valid() || !ui.Untrack(latestHolder.Focused) {
									return
								}
								if active.Peek() && !hidden.Peek() && !c.FocusInOverlay() && (hd.isDisNow == nil || !hd.isDisNow()) {
									if hd.collapsed.Peek() {
										if collapse.Valid() {
											collapse.Focus(ui.FocusOptions{PreventScroll: true})
										}
									} else if target := hd.latestFallback(); target.Valid() {
										target.Focus(ui.FocusOptions{PreventScroll: true})
									}
								}
								if latestHolder.Valid() && ui.Untrack(latestHolder.Focused) {
									c.Blur()
								}
							})
						}
					}
				})
				bindToolClick(b, hd.isDisNow, func() {
					focused, collapsed := b.Focused(), hd.collapsed.Peek()
					if focused && collapsed {
						collapse.Focus(ui.FocusOptions{PreventScroll: true})
					}
					hd.onJumpLatest(focused && !collapsed)
				})
				b.Tooltip(latestLabel)
			})

			if o.Compact || o.Controls {
				choiceTool("wrap", "codeBlockWrap", icons.WrapText(), hd.wrapSig, func() {
					st.SetWrap(!st.wrap)
				})
			}

			if o.Controls {
				choiceTool("numbers", "codeBlockNumbers", icons.ListOrdered(), hd.lineNumbersSig, func() {
					st.SetLineNumbers(!st.lineNumbers)
				})
			}

			if o.Actions != nil {
				ui.Row().Key("host").Style(s.Gap(2), s.Shrink(0), s.Align(s.Center)).Children(func() {
					o.Actions()
				})
			}

			if o.Copy {
				readSuffix := func() string {
					return codeblockcore.CompactToolSuffix(o.Compact, readTitle())
				}
				b, copyStatus := buildCodeBlockCopyTool(c, hd.sourceSig, func() string { return st.sourceUntracked() }, hd.isDisNow, readSuffix)
				b.Key("copy")
				isSucceeded := func() bool { return copyStatus.Get() == clipboard.Succeeded }
				codechrome.StyleActiveToolWhen(b, isSucceeded, .1)
				b.Style(s.Dynamic(func() s.Attr {
					if copyStatus.Get() == clipboard.Idle && hd.quietToolbar.Get() && !hd.effectiveDis.Get() {
						return s.TextColor(hd.localTokens.Get().Text.Muted)
					}
					return s.Attr{}
				}))
			}

			if o.Collapsible && !o.Compact {
				collapseLabel := func() string {
					key := "codeBlockCollapse"
					if hd.collapsedSig.Get() {
						key = "codeBlockExpand"
					}
					return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
				}
				fullLabel := func() string {
					return codeblockcore.CompactToolLabel(collapseLabel(), o.Compact, readTitle())
				}
				bStyle := button.Style{
					Variant:  button.Quiet,
					Size:     button.Compact,
					IconOnly: true,
				}
				b := button.Button(fullLabel, button.Options{
					Style: bStyle,
					Content: func() {
						ui.Icon(func() *ui.SVG {
							if hd.collapsedSig.Get() {
								return icons.ChevronDown()
							}
							return icons.ChevronUp()
						}).Style(s.Width(14), s.Height(14)).AccessHidden(true)
					},
				}).Key("collapse").KeepFocus()
				collapse = b
				mount.IgnoreInheritedRepeat(b)
				applyQuietTint(b, nil)
				bindToolClick(b, hd.isDisNow, func() {
					if !st.collapsed {
						restoreFocus(true)
					}
					st.SetCollapsed(!st.collapsed)
				})
			}
		})
	})
	return find, allowFind
}

func buildCompactBlockTitle(hd headerDeps, readTitle func() string) ui.Element {
	st := hd.st
	if !hd.opts.Collapsible {
		codechrome.TruncatedText(
			readTitle,
			s.Of(s.Grow(1), s.Padding(0, 3)),
			s.Of(
				s.FontWeight(500),
				paintutil.CaptionSize(hd.localTokens),
				paintutil.MutedText(hd.localTokens),
			),
		)
		return ui.Element{}
	}
	disclosureLabel := func() string {
		if title := readTitle(); title != "" {
			return title
		}
		key := "codeBlockCollapse"
		if hd.collapsedSig.Get() {
			key = "codeBlockExpand"
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(hd.c), key, nil)
	}
	var titleTxt ui.Element
	b := button.Button(disclosureLabel, button.Options{
		Style: button.Style{
			Variant: button.Quiet,
			Size:    button.Compact,
		},
		Content: func() {
			ui.Show(hd.collapsedSig, func() {
				ui.Icon(icons.ChevronRight()).
					Style(
						s.Width(12),
						s.Height(12),
						s.Shrink(0),
						paintutil.MutedText(hd.localTokens),
					).
					AccessHidden(true)
			}, func() {
				ui.Icon(icons.ChevronDown()).
					Style(
						s.Width(12),
						s.Height(12),
						s.Shrink(0),
						paintutil.MutedText(hd.localTokens),
					).
					AccessHidden(true)
			})
			titleTxt = ui.Text(readTitle).
				Style(
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.FontWeight(500),
					paintutil.CaptionSize(hd.localTokens),
					paintutil.MutedText(hd.localTokens),
				)
		},
	}).
		Key("collapse").
		Role(ui.RoleDisclosure).
		Expanded(func() bool { return !hd.collapsedSig.Get() }).
		Style(s.Grow(1), s.MinWidth(0), s.Padding(0, 3), s.Gap(4), s.Justify(s.Start))
	cut := titleTxt.Truncated()
	// TooltipBase on the focusable disclosure button serves keyboard focus
	// tooltips (and stays inert when untruncated so Escape reaches dialogs);
	// BindTruncatedTooltip mounts an AccessHidden hover overlay on cut changes
	// so stationary pointer tooltips refresh when width or title changes.
	ui.TooltipBase(b, func() string {
		if cut.Get() {
			return readTitle()
		}
		return ""
	}, func(tip ui.Element) {
		// A hidden tooltip layer still handles Escape unless it is inert.
		hidden := func() bool { return !cut.Get() }
		tip.Hidden(hidden).IgnoreInput(hidden).AccessHidden(hidden)
	})
	codechrome.BindTruncatedTooltip(b, titleTxt, readTitle)
	mount.IgnoreInheritedRepeat(b)
	bindToolClick(b, hd.isDisNow, func() {
		st.SetCollapsed(!st.collapsed)
	})
	return b
}
