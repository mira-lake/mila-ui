package gallery

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/meter"
)

func conversationColumnWidths(widthKey string) (readingMax, composerMax, userBubbleMax, padX float32) {
	switch widthKey {
	case "expanded", "wide":
		return theme.ReadingWidthWide, theme.ReadingWidthWide, theme.UserBubbleWideMaxWidth, theme.SpaceControl
	case "full":
		return 0, theme.ReadingWidthWide, theme.UserBubbleWideMaxWidth, theme.ReadingSafePaddingX
	default:
		return theme.ReadingWidthRegular, theme.ReadingWidthRegular, theme.UserBubbleRegularMaxWidth, theme.SpaceControl
	}
}

func conversationWidthOptions(locale string) []segmented.SegmentOption {
	return []segmented.SegmentOption{
		{ID: "regular", Label: composerSettingsCopy(locale, "PreviewWidthRegular")},
		{ID: "expanded", Label: composerSettingsCopy(locale, "PreviewWidthExpanded")},
		{ID: "full", Label: galleryText(locale, "appearanceReadingWidthFull")},
	}
}

func (s *State) liveConversationWidth() string {
	key := string(s.liveSettings().ReadingWidth)
	if key == "wide" {
		return "expanded"
	}
	return key
}

func conversationReadingStyle(widthKey func() string) style.Attr {
	return style.Dynamic(func() style.Attr {
		maxWidth, _, _, _ := conversationColumnWidths(widthKey())
		if maxWidth > 0 {
			return style.MaxWidth(maxWidth)
		}
		return style.MaxWidth(style.Percent(100))
	})
}

func (d *composerConversationDemo) renderDraft(height func() float32, compact bool, widthKey func() string, pickFiles func()) ui.Element {
	c := ui.Current()
	window := c.Size()
	width := ui.NewMemo(func() float32 {
		_, w, _, padding := conversationColumnWidths(widthKey())
		return min(w, max(1, window.Get().Width-2*padding))
	}).Get
	type queueDisplay struct {
		locale  string
		enabled bool
	}
	ui.Watch(func() queueDisplay {
		return queueDisplay{c.Locale(), d.preferences.QueueEnabled.Get()}
	}, func(display, _ queueDisplay) {
		before := d.tray.LastDetail
		d.setQueueReceipt(d.tray.LastAction, display.locale)
		if d.tray.LastDetail != before {
			d.tray.changed.Notify()
		}
	})
	detail := ui.NewMemo(func() string { d.tray.changed.Get(); return d.tray.LastDetail })
	hasDetail := ui.NewMemo(textDiffers(detail, ""))
	tokens := theme.TokensOf()
	statusHeight := ui.NewMemo(func() float32 {
		return float32(math.Ceil(float64(tokens.Get().Typography.Caption * theme.LineHeightCompact)))
	})
	budget := func() float32 { return max(1, height()-conversationReadingRoom) }
	const (
		dockTopPad          float32 = theme.SpaceInline
		dockGap             float32 = theme.SpaceInline
		shortStageMaxHeight float32 = 200
	)
	// Reserve the single-line feedback slot whenever the stage has room above
	// the short-window compaction threshold so enqueueing never lifts the card.
	reserveStatus := ui.NewMemo(func() bool {
		return hasDetail.Get() || budget()-(dockTopPad+theme.SpaceControl) >= shortStageMaxHeight
	})
	editor := func() {
		// Retain the measured tray and toolbar space when the same draft
		// moves between the document and the original-size stage.
		maxHeight := ui.NewMemo(func() float32 {
			chrome := dockTopPad + theme.SpaceControl
			if reserveStatus.Get() {
				chrome += dockGap + statusHeight.Get()
			}
			return max(1, budget()-chrome)
		})
		expandedHeight := ui.NewMemo(func() float32 {
			return min(conversationExpandedEdit, max(1, maxHeight.Get()-d.draftChrome.Get()))
		})
		galleryReduced(compact, func() {
			ui.Watch(d.preferences.DockCollapsed.Get, func(collapsed, _ bool) {
				d.toolbar.Composer.SetDockCollapsed(collapsed)
			})
			ui.DynamicOn(d.readCfg, func(cfg composerConvCfg) {
				var resize func(bool)
				o := d.options(c.Locale, compact, cfg, pickFiles)
				if !compact {
					o.MaxHeight = maxHeight.Get
					o.ExpandedHeight = expandedHeight.Get
					shortLines := func() (int, int) {
						if ui.Untrack(maxHeight.Get) < shortStageMaxHeight {
							return 1, 2
						}
						return 2, 5
					}
					o.MinLines, o.MaxLines = shortLines()
					mount := o.OnEditor
					o.OnEditor = func(el *ui.TextAreaElement) {
						mount(el)
						resize = conversationDraftResize(el, shortLines)
						ui.Watch(func() bool { return maxHeight.Get() < shortStageMaxHeight }, func(short, _ bool) {
							if !el.Valid() {
								return
							}
							if short {
								d.toolbar.Composer.SetLineBounds(1, 2)
							} else {
								d.toolbar.Composer.SetLineBounds(2, 5)
							}
						})
					}
					o.OnExpandedChange = func(open bool) {
						if resize != nil {
							resize(open)
						}
					}
				}
				root := composer.Composer(&d.toolbar.Composer, o).Key("composer-conversation-editor").Style(style.MaxWidth(width))
				watchComposerSubmitShortcut(&d.toolbar.Composer, d.preferences.submitShortcut)
				if !compact {
					rootSize := root.Size()
					readers.WatchFloat32(func() float32 { return rootSize.Get().Height }, func(height, _ float32) {
						if height > 0 && !d.toolbar.Composer.Expanded && d.editor != nil && d.editor.Valid() {
							d.draftChrome.Set(max(0, height-d.editor.LayoutBounds().H))
						}
					})
					// The native editor handles its own wheel first. Consume any remaining
					// scroll at the draft boundary so it cannot move the transcript.
					root.OnScroll(func(ev ui.ScrollEvent) bool {
						if ev.Mods != 0 || d.editor == nil || !d.editor.Valid() {
							return false
						}
						wx, wy := root.LocalToWindow(ev.X, ev.Y)
						x, y, ok := d.editor.WindowToLocal(wx, wy)
						bounds := d.editor.LayoutBounds()
						return ok && x >= 0 && x < bounds.W && y >= 0 && y < bounds.H
					})
				}
			})
		}, style.Width(style.Fill), style.MinWidth(0))
	}
	draft := ui.Column().Key("conversation-draft").Style(style.Width(style.Fill), style.NoShrink(true), style.MinWidth(0))
	if compact {
		draft.Style(style.Align(style.Center), style.Padding(0, theme.SpaceControl, theme.SpaceControl)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.MaxWidth(width), style.MinWidth(0), style.MinHeight(0), style.Gap(6)).Children(editor)
		})
		return draft
	}
	// Retain the largest occupied space while reading history, so collapse
	// cannot clamp the reader back to a shorter tail.
	draft.Style(style.Position(style.Sticky), style.Bottom(0), style.ZIndex(1), style.Justify(style.End), style.MaxHeight(budget), style.MinHeight(func() float32 {
		if d.readingHistory.Get() {
			return min(budget(), draft.Size().Get().Height)
		}
		return 0
	})).PassThrough(true)
	var dock ui.Element
	draft.Children(func() {
		dock = ui.Column().Key("conversation-dock").Style(style.Width(style.Fill), style.NoShrink(true), style.Background(style.Palette.Background), style.Align(style.Center), style.Dynamic(func() style.Attr {
			_, _, _, x := conversationColumnWidths(widthKey())
			return style.Padding(dockTopPad, x, theme.SpaceControl)
		})).Children(func() {
			ui.Column().Key("conversation-dock-inner").Style(style.Width(style.Fill), style.MaxWidth(width), style.MinWidth(0), style.MinHeight(0), style.Gap(dockGap)).Children(func() {
				editor()
				ui.Show(reserveStatus, func() {
					ui.Row().Key("conversation-status-slot").Style(style.Width(style.Fill), style.MinHeight(statusHeight.Get), style.Align(style.Center)).Children(func() {
						ui.Show(hasDetail, func() {
							ui.Text(detail).Key("conversation-status").Role(ui.RoleStatus).Style(style.Width(style.Fill), style.MinWidth(0), composerCaptionSize(), style.LineHeight(theme.LineHeightCompact), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Ellipsis("…"))
						})
					})
				})
			})
		})
	})
	return dock
}

func trackConversationSelection(el *ui.TextAreaElement, lineBounds func() (int, int)) {
	lines := el.TrackLines()
	// TextSelection gives ordered bounds. Only reveal a range when we
	// observed the anchor and every step was a contiguous arrow extension.
	// Leave pointer and discontiguous visual selections to the native editor.
	anchor, caret := -1, -1
	matches := func(lo, hi int) bool { return lo == min(anchor, caret) && hi == max(anchor, caret) }
	el.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputKeyDown:
			if ev.Mods != ui.Shift || ev.Key != ui.KeyLeft && ev.Key != ui.KeyRight {
				anchor, caret = -1, -1
				return
			}
			lo, hi := el.TextSelection()
			if lo == hi {
				anchor, caret = lo, lo
			} else if !matches(lo, hi) {
				anchor, caret = -1, -1
				return
			}
			if ev.Key == ui.KeyLeft {
				caret--
			} else {
				caret++
			}
		case ui.InputPointerDown, ui.InputText, ui.InputCompose, ui.InputCommand:
			anchor, caret = -1, -1
		}
	})
	elSize := el.Size()
	readers.WatchFloat32(func() float32 { return elSize.Get().Height }, func(height, prev float32) {
		if height <= 0 || height >= prev || !el.Valid() || !el.Focused() || el.Composing() {
			return
		}
		if lo, hi := el.TextSelection(); lo != hi && matches(lo, hi) && lines.Peek().Height() > height {
			minL, maxL := lineBounds()
			el.Lines(0, 0)
			el.SetTextSelection(anchor, caret)
			el.Lines(minL, maxL)
		}
	})
}

// Keep the draft above its measured compact height during collapse. Only
// the space between the two layouts can move on a short stage.
func conversationDraftResize(el *ui.TextAreaElement, lineBounds func() (int, int)) func(bool) {
	c := ui.Current()
	reduced := motion.Reduced()
	visible := el.InView(ui.InViewOptions{})
	trackConversationSelection(el, lineBounds)
	floor := ui.NewAnimated(0, ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseInOut})
	el.Style(style.MinHeight(func() float32 {
		if floor.Settled() {
			return 0
		}
		return floor.Get()
	}))
	var compact float32
	animate := ui.NewMemo(func() bool {
		return !reduced.Get() && visible.Get() && c.WindowActive().Get() && !c.WindowHidden().Get()
	})
	var pending func()
	stopStart := func() {
		if pending != nil {
			pending()
			pending = nil
		}
	}
	ui.OnCleanup(stopStart)
	ui.Watch(animate.Get, func(on, _ bool) {
		if !on {
			stopStart()
			floor.Stop()
		}
	})
	return func(open bool) {
		if !el.Valid() {
			return
		}
		stopStart()
		if open {
			if floor.Settled() {
				compact = el.LayoutBounds().H
			} else {
				floor.Stop()
			}
		} else if compact > 0 && animate.Peek() {
			// Capture the last presented height, then start on the next turn.
			// Reversing an expansion must show that same height on release.
			height := el.LayoutBounds().H
			pending = c.After(0, func() {
				pending = nil
				if el.Valid() && animate.Peek() {
					floor.Jump(height)
					floor.Set(compact)
				}
			})
		}
	}
}

func (d *composerConversationDemo) renderTurnAction() {
	c := ui.Current()
	ui.DynamicOn(func() string {
		d.tray.changed.Get()
		d.toolbar.compactChanged.Get()
		if d.toolbar.Compaction.Phase == meter.ContextCompactionRunning {
			return ""
		}
		if _, running := d.tray.workingExecution(); running {
			return "complete"
		}
		if d.hasQueuedWork() {
			return "next"
		}
		return ""
	}, func(action string) {
		if action == "complete" {
			composerAction(button.Button(browserLabel("composerConversationComplete"), button.Options{
				Icon: icons.Check, Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).Key("complete-turn"), func() {
				defer d.tray.changed.Notify()
				locale := c.Locale()
				d.tray.WorkingExecKey = "completed"
				if !d.dispatchNext(true, locale) && !d.toolbar.Composer.HasActiveCheckout() {
					d.tray.LastAction, d.tray.LastDetail = "completed", galleryText(locale, "composerConversationCompleted")
				}
			})
		} else if action == "next" {
			composerAction(button.Button(browserLabel("composerConversationRunNext"), button.Options{
				Icon: icons.Play, Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).Key("run-next"), func() { d.dispatchNext(false, c.Locale()) })
		}
	})
}

func (s *State) renderConversationControls(d *composerConversationDemo) {
	c := ui.Current()
	widthKey := ui.NewSignal(d.stageWidthKey)
	if s.window != nil {
		ui.Watch(s.liveConversationWidth, func(v, _ string) { widthKey.Set(v) })
	}
	ui.Row().Key("conversation-controls").Style(style.Width(style.Fill), style.NoShrink(true), style.Dynamic(func() style.Attr {
		_, _, _, x := conversationColumnWidths(s.liveConversationWidth())
		return style.Padding(6, x)
	}), style.Justify(style.Center), style.Position(style.Sticky), style.Top(0), style.ZIndex(2), style.Background(style.Palette.Background)).Children(func() {
		controlsRow := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6), style.Wrap(true), style.Justify(style.End))
		controlsRow.Style(conversationReadingStyle(s.liveConversationWidth))
		controlsRow.Children(func() {
			segmented.Segmented(widthKey, func() []segmented.SegmentOption { return conversationWidthOptions(c.Locale()) }, segmented.Options{
				Label:    liveText(composerSettingsCopy, "PreviewWidthLabel"),
				Size:     button.Small,
				OnChange: func(id string) { s.setReadingWidth(id) },
			}).Key("conversation-stage-width")

			composerAction(button.Button(browserLabel("composerConversationSettingsButton"), button.Options{
				Icon: icons.Sliders, Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).Key("composer-settings-open"), setFlag(d.settingsOpen, true))
			d.renderTurnAction()
		})
	})
	surface.Dialog(d.settingsOpen, surface.DialogOptions{
		Title: browserLabel("composerConversationSettingsTitle"), Width: 680,
	}, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(22)).Children(func() {
			renderComposerInputSettingsSection(&d.preferences, true)
			renderComposerDraftBoxSettingsSection(&d.preferences)
			renderComposerCompletionSettingsSection(&d.preferences)
			renderComposerAttachmentsSettingsSection(&d.preferences)
			renderComposerWorkingSettingsSection(&d.tray)
			renderComposerQueueSettingsSection(&d.preferences.composerQueuePreferences, d.preferences.submitShortcut)
		})
	}, nil, d.settingsScroll)
}

func (d *composerConversationDemo) renderMessages(widthKey func() string) {
	userBubbleMax := func() float32 { _, _, w, _ := conversationColumnWidths(widthKey()); return w }
	// The transcript needs a stable selection target from the first layout
	// while the bubble measures whether the message needs disclosure.
	bubbleText := func(text prop.Text, o speechbubble.Options) ui.Element {
		if text != nil {
			o.Text = text
			o.Content = func() {
				ui.Text(text).PreserveSpaces().Style(style.MinWidth(0)).Selectable()
			}
		}
		return speechbubble.Bubble(o)
	}
	bubble := func(text string, o speechbubble.Options) ui.Element {
		if text != "" {
			return bubbleText(prop.Str(text), o)
		}
		return bubbleText(nil, o)
	}
	ui.Column().Key("conversation-messages").Style(style.Width(style.Fill), style.Grow(1), style.Dynamic(func() style.Attr {
		_, _, _, x := conversationColumnWidths(widthKey())
		return style.Padding(theme.SpaceSection, x, theme.SpaceControl, x)
	}), style.Align(style.Center)).Role(ui.RoleLog).Children(func() {
		col := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16))
		col.Style(conversationReadingStyle(widthKey))
		col.Children(func() {
			ui.Text(browserLabel("composerOriginalSizeTopic")).Role(ui.RoleHeading).
				Style(theme.Style(func(tok *theme.Tokens) style.Attr { return style.FontSize(tok.Typography.Section) }), style.FontWeight(600))
			for _, exchange := range conversationExchanges {
				exchange := exchange
				ui.DynamicOn(userBubbleMax, func(maxW float32) {
					bubbleText(browserLabel(exchange.request), speechbubble.Options{
						MaxWidth: maxW,
					}).Key(exchange.request)
				})

				bubbleText(browserLabel(exchange.response), speechbubble.Options{
					Alignment: speechbubble.Start,
					Unframed:  true,
					FullWidth: true,
				}).Key(exchange.response)
			}
			renderUserBubble := func(key string, msg composerConversationMessage, queued bool) {
				ui.DynamicOn(userBubbleMax, func(maxW float32) {
					opts := speechbubble.Options{
						AttachmentCount: len(msg.attachments),
						Queued:          prop.Flag(queued),
						MaxWidth:        maxW,
					}
					if len(msg.attachments) != 0 {
						opts.Attachments = func() {
							ui.Column().Style(style.Width(style.Fill), style.Gap(3)).Children(func() {
								for _, name := range msg.attachments {
									ui.Text(name).Style(style.TextColor(style.Palette.TextMuted), composerCaptionSize())
								}
							})
						}
					}
					bubble(msg.text, opts).Key(key)
				})
			}
			ui.For(func() []int { return rowIndices(d.latestMessageID.Get()) }, intKey, func(i int) {
				msg := d.messages[i]
				renderUserBubble(fmt.Sprintf("conv-msg-%d", msg.id), msg, false)
			})
			ui.Show(inverted(d.preferences.QueueEnabled), func() {
				type pending struct {
					keys     []string
					messages map[string]*composerConversationMessage
				}
				// Reordering keeps disclosure and selection. An edit under the
				// same ID must replace the bubble's captured text and attachments.
				var previous map[string]*composerConversationMessage
				queue := ui.NewMemo(func() *pending {
					d.tray.changed.Get()
					view := &pending{messages: make(map[string]*composerConversationMessage)}
					for _, blk := range d.toolbar.Composer.OrchestrationBlocks() {
						if blk.Kind != composer.TurnBlockMessage {
							continue
						}
						for _, queued := range blk.Messages {
							key := "queued-" + blk.ID + "-" + queued.ID
							msg := &composerConversationMessage{text: queued.Text}
							for _, att := range queued.Attachments {
								msg.attachments = append(msg.attachments, att.Name)
							}
							if old := previous[key]; old != nil && old.text == msg.text && stringsEqual(old.attachments, msg.attachments) {
								msg = old
							}
							view.keys = append(view.keys, key)
							view.messages[key] = msg
						}
					}
					previous = view.messages
					return view
				})
				ui.For(func() []string { return queue.Get().keys }, stringKey, func(key string) {
					mount.KeyedAny(func() any { return queue.Get().messages[key] }, func(raw any) {
						if msg, _ := raw.(*composerConversationMessage); msg != nil {
							renderUserBubble(key, *msg, true)
						}
					})
				})
			})
		})
	})
}
