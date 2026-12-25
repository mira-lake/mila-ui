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
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func installToolPressGuard(b ui.Element, isDisabled func() bool) func() bool {
	c := ui.Current()
	var (
		pressed       bool
		suppressClick bool
		suppressSeq   uint64
	)
	b.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 && (isDisabled == nil || !isDisabled()) {
				pressed = true
				suppressClick = false
			} else {
				pressed = false
				suppressClick = true
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				pressed = false
				suppressClick = true
				return
			}
			ok := pressed && !suppressClick && (isDisabled == nil || !isDisabled())
			pressed = false
			if !ok {
				suppressClick = true
				suppressSeq++
				seq := suppressSeq
				c.Post(func() {
					if suppressSeq == seq {
						suppressClick = false
					}
				})
			}
		case ui.PointerCancel:
			pressed = false
			suppressClick = false
		}
	})
	return func() bool {
		blocked := suppressClick
		suppressClick = false
		return !blocked && b.Valid() && (isDisabled == nil || !isDisabled())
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
	var b ui.Element
	pendingHost := ui.Box().Style(s.Shrink(0)).DimDisabled(false)
	bStyle := button.Style{
		Variant:  button.Quiet,
		Size:     button.Compact,
		IconOnly: true,
	}
	pendingHost.Children(func() {
		b = button.Button(label, button.Options{Style: bStyle, Icon: glyph.Get}).KeepFocus()
	})

	var (
		attempt             uint64
		unmounted           bool
		restoreFocusPending bool
		cancelTimer         func()
	)

	cancelPendingTimer := func() {
		if cancelTimer != nil {
			cancelTimer()
			cancelTimer = nil
		}
	}

	retire := func() {
		attempt++
		restoreFocusPending = false
		cancelPendingTimer()
		if status.Peek() != clipboard.Idle {
			status.Set(clipboard.Idle)
		}
	}

	if sourceRev != nil {
		initialized := false
		ui.Watch(sourceRev.Get, func(_, _ uint64) {
			if initialized {
				retire()
			}
			initialized = true
		})
	}

	ui.OnCleanup(func() {
		unmounted = true
		attempt++
		cancelPendingTimer()
	})

	start := func() {
		if unmounted || status.Peek() == clipboard.Pending {
			return
		}
		if isDisabled != nil && isDisabled() {
			return
		}
		cancelPendingTimer()
		restoreFocusPending = ui.Untrack(b.Focused)
		attempt++
		myAttempt := attempt
		val := ""
		if text != nil {
			val = text()
		}
		status.Set(clipboard.Pending)
		c.WriteClipboardThen(val, func(err error) {
			if unmounted || myAttempt != attempt {
				return
			}
			next := clipboard.Succeeded
			if err != nil {
				next = clipboard.Failed
			}
			status.Set(next)
			cancelTimer = c.After(feedbackDuration, func() {
				if !unmounted && myAttempt == attempt {
					cancelTimer = nil
					status.Set(clipboard.Idle)
				}
			})
		})
	}

	bindToolClick(b, isDisabled, start)
	b.Busy(func() bool { return status.Get() == clipboard.Pending })
	pendingHost.Disabled(func() bool { return status.Get() == clipboard.Pending })
	readers.WatchInt(func() int { return int(status.Get()) }, func(next, prev int) {
		if clipboard.Status(prev) == clipboard.Pending && clipboard.Status(next) != clipboard.Pending && restoreFocusPending {
			restoreFocusPending = false
			if !unmounted && !ui.Untrack(c.Root().FocusWithin) && (isDisabled == nil || !isDisabled()) {
				b.Focus()
			}
		}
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
	onJumpLatest   func()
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

	row.Children(func() {
		if o.Compact {
			buildCompactBlockTitle(hd, readTitle)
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
			_ = readLanguage()
			if !o.Compact {
				return true
			}
			return o.Controls && st.view.Buffer != nil && st.view.Buffer.Language() != nil
		})
		ui.Show(showLangMemo, func() {
			langLabel := func() string {
				_ = hd.sourceSig.Get()
				optLang := readLanguage()
				var detected string
				if st.view.Buffer != nil {
					if l := st.view.Buffer.Language(); l != nil {
						detected = l.Name
					}
				}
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
				// Isolate collapsed-disabled on find's own wrapper so external disabled
				// flags stay independent from PanelParts.Bind.
				find = actionTool("find", findLabel, icons.Search(), nil, nil).Disabled(hd.collapsed.Get)
				allowFind = installToolPressGuard(find, hd.isDisNow)
			}

			ui.Show(hd.showLatest, func() {
				latestLabel := func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "codeBlockLatest", nil)
				}
				b := actionTool("latest", latestLabel, icons.ArrowDownToLine(), nil, hd.onJumpLatest)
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
				applyQuietTint(b, nil)
				bindToolClick(b, hd.isDisNow, func() {
					st.SetCollapsed(!st.collapsed)
				})
			}
		})
	})
	return find, allowFind
}

func buildCompactBlockTitle(hd headerDeps, readTitle func() string) {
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
		return
	}
	var titleTxt ui.Element
	b := button.Button(readTitle, button.Options{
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
	bindToolClick(b, hd.isDisNow, func() {
		st.SetCollapsed(!st.collapsed)
	})
}
