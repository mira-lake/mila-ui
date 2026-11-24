package composer

import (
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Use a gentler midpoint so the compact floor and short-window cap leave
// more of the transition visible.
var composerExpansionEase = ui.CubicBezier(1.0/3, 0, 2.0/3, 1)

type composerLayoutState struct {
	narrow    bool
	narrowSet bool
	extent    float32
}

type localComposer struct {
	state State
	pool  *handlepool.Pool
}

// Close disposes locally owned composer state and returns pooled handles.
func (l *localComposer) Close() error {
	l.state.Close()
	if l.pool != nil {
		l.pool.Put(l.state.editorHandle)
		l.pool.Put(l.state.chooserFilterInput)
		l.pool.Put(l.state.execState.trigger)
		l.pool.Put(l.state.execState.panelRoot)
		l.pool.Put(l.state.execState.searchInput)
	}
	l.state.editorHandle = ui.Handle{}
	l.state.chooserFilterInput = ui.Handle{}
	l.state.execState.trigger = ui.Handle{}
	l.state.execState.panelRoot = ui.Handle{}
	l.state.execState.searchInput = ui.Handle{}
	return nil
}

// Composer renders the native AI message composer shell around caller-retained
// state. Set c.Key before calling and keep state per object and window. The
// returned container is valid only during this build.
//
// Composer owns no request execution, history storage, file upload or audio
// capture. Keyboard submission respects active IME composition; empty drafts
// never invoke OnStop. Slot callbacks build synchronously without retaining
// Elements.
func Composer(c *ui.Context, state *State, o Options) ui.Element {
	root := ui.Column(c).FillWidth().MinWidth(0)
	if o.MaxWidth > 0 && !math.IsInf(float64(o.MaxWidth), 0) {
		root.MaxWidth(o.MaxWidth)
	} else {
		o.MaxWidth = 0
	}
	bounded := o.MaxHeight > 0 && !math.IsInf(float64(o.MaxHeight), 0)
	if bounded {
		root.MinHeight(0).MaxHeight(o.MaxHeight)
	}
	if state == nil {
		local := ui.Local(root, "composer-fallback-state", func() localComposer {
			pool := handlepool.For(c)
			return localComposer{pool: pool, state: State{
				editorHandle: pool.Take(), chooserFilterInput: pool.Take(),
				execState: ExecutionState{trigger: pool.Take(), panelRoot: pool.Take(), searchInput: pool.Take()},
			}}
		})
		state = &local.state
	}

	mount.Bind(c, root, "composer-mount", state, (*State).retireTransientUI)
	// InView follows committed layout and requests a rebuild on visibility
	// changes, including routes whose Hidden children still build.
	inView := root.InView()
	o.Disabled = o.Disabled || c.WindowHidden() || root.IsDisabled() || !inView
	if o.Disabled {
		state.retireTransientUI()
	}
	status := normalizeStatus(o.Status)
	if status != StatusStreaming && !state.lastEscapeStopAt.IsZero() {
		state.lastEscapeStopAt = time.Time{}
	}
	mode := normalizeSendMode(state.SendMode)
	state.SendMode = mode
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion || o.Disabled
	svc := c.Services()

	files, viewer := syncAttachments(c, state, o)
	state.orchestrationFiles = nil
	if o.Orchestration.Enabled || state.HasActiveCheckout() {
		state.orchestrationFiles = files
	}

	// Reconcile tracked references against any external text edits before building the editor.
	if state.Text != state.lastText {
		reconcileTextAndPruneDroppedAnchors(state, files, o, -1)
	}

	// Exit prompt-history traversal if the draft diverged or history shrank.
	if state.historyActive && (state.Text != state.historyRecalled || state.historyIndex < 0 || state.historyIndex >= len(state.History)) {
		state.ResetHistoryNavigation()
	}

	layout := ui.Local(root, "composer-layout", func() composerLayoutState { return composerLayoutState{} })
	width := root.Bounds().W
	if width <= 0 {
		if o.MaxWidth > 0 {
			width = o.MaxWidth
		} else {
			width, _ = c.Size()
		}
	}
	narrow := width > 0 && width <= composerNarrowThreshold
	if !layout.narrowSet || layout.narrow != narrow {
		prevSet := layout.narrowSet
		layout.narrow = narrow
		layout.narrowSet = true
		if prevSet {
			c.Invalidate()
		}
	}

	focused := state.editorHandle.Focused(c)
	tok := composerTokens(c, o.Appearance)
	palette := resolveComposerPalette(tok, state.PlanMode)

	minLines := o.MinLines
	if minLines <= 0 {
		minLines = composerDefaultMinLines
	}
	maxLines := o.MaxLines
	if maxLines <= 0 {
		maxLines = composerDefaultMaxLines
	}
	maxLines = max(minLines, maxLines)

	expandedHeight := o.ExpandedHeight
	if !(expandedHeight > 0) || math.IsInf(float64(expandedHeight), 0) {
		expandedHeight = composerDefaultExpanded
	}
	expanded := state.Expanded && !o.DisableExpand

	label := o.Label
	if label == "" {
		label = i18n.Text(c, "composerLabel", nil)
	}
	placeholder := o.Placeholder
	if placeholder == "" {
		placeholder = i18n.Text(c, "composerPlaceholder", nil)
	}

	submitText := func(text string, explicitMode *SendMode) bool {
		if o.Disabled || o.ReadOnly {
			return false
		}
		if state.HasActiveCheckout() {
			state.Text = text
			state.reconcileRefsWithCaret(-1)
			if state.CommitCheckout() {
				if o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
				return true
			}
			return false
		}
		if status == StatusSubmitting || o.OnSubmit == nil {
			return false
		}
		if composerAttachmentsPreparing(o, files) {
			return false
		}
		if composerDraftEmpty(state, text, o, files) {
			return false
		}
		state.Text = text
		state.reconcileRefsWithCaret(-1)
		state.submittedHistory = historyEntry{}
		if len(state.refs) > 0 {
			state.submittedHistory = historyEntry{text: text, refs: composercore.CloneTrackedRefs(state.refs)}
		}
		var fileSummaries []dropzone.ItemSummary
		var readData func(string) ([]byte, bool)
		if o.Attachments.Enabled && files != nil {
			if files.Len() > 0 {
				fileSummaries = files.Summaries()
			}
			activeFiles := files
			readData = func(id string) ([]byte, bool) {
				return activeFiles.ItemData(id)
			}
		}
		sendMode := normalizeSendMode(state.SendMode)
		if explicitMode != nil {
			sendMode = normalizeSendMode(*explicitMode)
		}
		o.OnSubmit(SubmitEvent{
			Text:             text,
			Mode:             sendMode,
			PlanMode:         state.PlanMode,
			References:       toPublicReferences(state.refs),
			Attachments:      fileSummaries,
			PastedSnippets:   state.PastedSnippets(),
			DraftAttachments: state.IncludedDraftAttachments(),
			attachmentData:   readData,
		})
		if o.CollapseOnSubmit && state.Expanded && !o.DisableExpand {
			state.Expanded = false
			if o.OnExpandedChange != nil {
				o.OnExpandedChange(false)
			}
		}
		return true
	}

	root.Children(func() {
		var session completionSession
		c.Key("composer-shell")
		shell := ui.Column(c).FillWidth().MinWidth(0)
		if bounded {
			shell.MinHeight(0)
		}
		shell.Children(func() {
			if o.Orchestration.Placement == OrchestrationAboveTopTray {
				renderOrchestrationRail(c, state, o, tok, palette, false, reduced)
			}
			if o.TopTray != nil {
				c.Key("top-tray")
				ui.Column(c).FillWidth().MinWidth(0).Children(func() {
					o.TopTray(c)
				})
			}

			padTop, padX, padBottom := float32(10), float32(14), float32(10)
			if narrow {
				padTop, padX, padBottom = 8, 10, 8
			}
			c.Key("card")
			card := ui.Column(c).FillWidth().MinWidth(0).
				Padding(padTop, padX, padBottom, padX).Gap(composerCardGap)
			if bounded {
				card.MinHeight(0)
			}
			if tok.Mode == theme.AppearanceBlack && !state.PlanMode {
				brState := theme.CornerBracketRest
				if focused && !o.Disabled {
					brState = theme.CornerBracketFocus
				} else if card.Hovered() && !o.Disabled {
					brState = theme.CornerBracketHover
				}
				spec := tok.OLEDCornerSpec(true, brState)
				theme.ApplyCornerBrackets(card, composerCardRadius, spec)
				if focused && !o.Disabled && tok.HighContrast {
					if width := compactFocusWidth(tok) - theme.BorderWidthBase; width > 0 {
						card.InsetShadow(0, 0, 0, width, tok.Focus.Ring)
					}
				}
			} else {
				card.Radius(composerCardRadius).Background(palette.surface).Border(theme.BorderWidthBase, palette.border)
				tok.Shadow.Card.Apply(card)
				if focused && !o.Disabled {
					card.BorderColor(tok.Focus.Ring)
					if width := compactFocusWidth(tok) - theme.BorderWidthBase; width > 0 {
						card.InsetShadow(0, 0, 0, width, tok.Focus.Ring)
					}
				}
			}
			if o.Disabled {
				card.Opacity(.6)
			}

			if o.Attachments.Enabled && !o.Disabled && !o.ReadOnly && files != nil {
				dragging := card.FileDragOver()
				state.dragActive = dragging
				if dragging {
					card.Border(1, palette.dropVeilBorder)
					if tok.Mode == theme.AppearanceBlack && !state.PlanMode {
						card.DrawOver(nil)
					}
				}
				if dropped := card.DroppedFiles(); len(dropped) > 0 {
					files.EnqueuePaths(svc, dropped)
					if o.Attachments.InlineAnchors {
						queuePendingFileAnchor(state, state.lastSelStart, state.lastSelEnd)
					}
				}
				if !c.FocusTakesText() && (card.Hovered() || card.FocusWithin()) &&
					c.Shortcut(ui.Cmd, ui.KeyV) && !c.ShortcutRepeated() &&
					files.HasClipboardAttachment(svc, false) {
					if files.PasteClipboard(svc, false) && o.Attachments.InlineAnchors {
						queuePendingFileAnchor(state, state.lastSelStart, state.lastSelEnd)
					}
				}
			} else {
				state.dragActive = false
			}

			armedRefIdx := -1
			card.Children(func() {
				if o.Orchestration.Placement == OrchestrationInsideCardTop {
					renderOrchestrationRail(c, state, o, tok, palette, true, reduced)
				}
				renderCheckoutBanner(c, state, o, tok, narrow)

				if o.Header != nil {
					c.Key("header")
					ui.Column(c).FillWidth().MinWidth(0).Children(func() {
						o.Header(c)
					})
				}

				renderAttachmentErrorRow(c, state, files, o, tok)

				c.Key("editor-region")
				region := ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start)
				regionHovered := region.Hovered()
				target := float32(0)
				if expanded {
					target = 1
				}
				extent := target
				switch {
				case reduced || o.DisableExpand:
					region.Jump("composer-expansion", target)
				default:
					extent = region.AnimateTo("composer-expansion", target, ui.Animation{
						Duration: theme.DurationFast, Ease: composerExpansionEase,
					})
				}
				shrinking := extent < layout.extent
				layout.extent = extent
				if extent == 1 {
					region.Height(expandedHeight)
				}
				if bounded {
					region.MinHeight(button.Small.Height())
				}
				region.Children(func() {
					c.Key("editor-wrap")
					editorWrap := ui.Column(c).Grow(1).MinWidth(0).Padding(3, 0, 0, 0)
					if extent > 0 || bounded {
						editorWrap.AlignSelf(ui.Stretch)
					}
					editorWrap.Children(func() {
						syncInlineAttachmentAnchors(c, state, files, o, state.lastSelStart, state.lastSelEnd)
						c.Key("editor")
						editor := textarea.TextArea(c, &state.Text, textarea.Options{
							Label:       label,
							Placeholder: placeholder,
							MinLines:    minLines,
							MaxLines:    maxLines,
							Disabled:    o.Disabled,
							ReadOnly:    o.ReadOnly || o.Disabled,
							Borderless:  true,
							FillHeight:  extent > 0 || bounded,
						}).Bind(&state.editorHandle).TrackLines(&state.editorLines).
							TextColor(tok.Text.Primary).PlaceholderColor(tok.Text.Muted).SelectionColor(tok.Selection.TextSurface)

						if state.pendingFocusEditor {
							state.pendingFocusEditor = false
							if !o.Disabled {
								state.editorHandle.Focus(c)
							}
						}

						selStart, selEnd := editor.TextSelection()
						if state.Text != state.lastText {
							caret := -1
							if selStart == selEnd {
								caret = selEnd
							}
							reconcileTextAndPruneDroppedAnchors(state, files, o, caret)
							if state.historyActive && state.Text != state.historyRecalled {
								state.ResetHistoryNavigation()
							}
						}
						if state.hasPendingSel {
							total := utf8.RuneCountInString(state.Text)
							start := min(max(0, state.pendingSelStart), total)
							end := min(max(0, state.pendingSelEnd), total)
							editor.SetTextSelection(start, end)
							selStart, selEnd = min(start, end), max(start, end)
							state.hasPendingSel = false
						} else if shrinking && editor.Focused() {
							// Ask MyGo to reveal the caret in the shrinking viewport.
							// Preserve the selection direction as well as its endpoints.
							editor.SetTextSelection(editor.TextAnchorCaret())
						}
						state.lastSelStart, state.lastSelEnd = selStart, selEnd

						if ranges := buildHighlightRanges(state.Text, state.refs, o.Completion.Items, state.selectedCommand, palette); len(ranges) > 0 {
							editor.TextRanges(ranges...)
						}

						composing := editor.Composing()
						editorFocused := editor.Focused() && c.WindowActive()
						chooserFocused := state.chooserKind != "" && c.WindowActive() && (editorFocused || state.chooserFilterInput.Focused(c) || !state.chooserAutoFocused)
						buildText := state.Text
						if editorFocused && !composing && !o.Disabled && !o.ReadOnly {
							armedRefIdx = selectedTrackedRefIndex(state.refs, selStart, selEnd)
						}
						session = resolveCompletionSession(state, o, selStart, selEnd, composing, editorFocused || chooserFocused)

						editor.OnChange(func() {
							reconcileTextAndPruneDroppedAnchors(state, files, o, -1)
							if state.historyActive && state.Text != state.historyRecalled {
								state.ResetHistoryNavigation()
							}
						})
						editor.OnTextKey(func(k ui.TextKey) bool {
							if textKeyComposing(k, composing) {
								if k.Key == ui.KeyTab && (k.Mods == 0 || k.Mods == ui.Shift) {
									return true
								}
								return false
							}
							if handleAttachmentPasteKey(k, svc, state, files, o, selStart, selEnd) {
								return true
							}
							if handleCompletionKey(k, state, o, session) {
								return true
							}
							if handleAtomicRefDeleteKey(k, state, files, o, selStart, selEnd) {
								return true
							}
							return handleTextKey(k, state, o, status, buildText, selStart, selEnd, submitText)
						})
						if o.Attachments.Enabled {
							editor.OnPaste(func(pasted string) bool {
								return handleEditorPaste(pasted, svc, state, files, o, selStart, selEnd)
							})
						}
						if o.OnEditor != nil {
							o.OnEditor(editor)
						}
					})

					if extent > 0 && extent < 1 {
						// A zero-width child contributes a preferred height to
						// the row. The native compact editor keeps its natural
						// height and the host's budget can still shrink the row.
						height := expandedHeight
						if h := root.LayoutBounds().H; bounded && h > 0 {
							chrome := h - region.LayoutBounds().H
							height = min(height, max(0, o.MaxHeight-chrome))
						}
						c.Key("expansion-height")
						ui.Box(c).Width(0).Height(height * extent).PassThrough().AccessHidden(true)
					}
					if !o.DisableExpand {
						renderExpandButton(c, state, o, tok, palette, regionHovered)
					}
				})

				// Refresh draft emptiness after the editor processes same-frame text/paste edits
				// so the primary Send/Stop control never lags a frame behind live input.
				preparing := composerAttachmentsPreparing(o, files)
				draftEmpty := composerDraftEmpty(state, state.Text, o, files)

				renderLeadingCommandHint(c, state, o, session, tok, palette)

				buildToolbar(c, state, files, viewer, armedRefIdx, o, status, mode, draftEmpty, preparing, tok, palette, narrow, reduced, func() {
					submitText(state.Text, nil)
				})

				if state.pendingFocusID != "" {
					state.pendingFocusID = ""
					if !o.Disabled {
						state.editorHandle.Focus(c)
					}
				}
				renderCardDropVeil(c, state, o, tok, palette, reduced)
			})
		})

		renderCompletionPopup(c, shell, state, o, session, tok, palette)

		if !o.Disabled && state.ownsViewer(viewer) {
			c.Key("attachment-image-viewer")
			imageviewer.Viewer(c, viewer, imageviewer.Options{
				Appearance:   o.Appearance,
				ReduceMotion: reduced,
			})
		}

		if o.Footer != nil {
			footerPadX := float32(14)
			if narrow {
				footerPadX = 10
			}
			c.Key("footer")
			ui.Row(c).FillWidth().MinWidth(0).Padding(6, footerPadX, 0, footerPadX).
				AlignItems(ui.Center).Gap(8).Children(func() {
				o.Footer(c)
			})
		}
	})

	return root
}

func renderExpandButton(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	palette composerPalette,
	regionHovered bool,
) {
	icon := icons.Maximize2()
	tip := i18n.Text(c, "composerExpand", nil)
	if state.Expanded {
		icon = icons.Minimize2()
		tip = i18n.Text(c, "composerCollapse", nil)
	}

	c.Key("expand-toggle")
	b := ui.ButtonBase(c).
		Absolute().Top(0).End(0).ZIndex(2).
		Size(composerExpandBadgeSize, composerExpandBadgeSize).
		Radius(composerExpandBadgeRadius).
		AlignItems(ui.Center).Justify(ui.Center).
		Label(tip).Tooltip(tip).
		Disabled(o.Disabled).KeepFocus()
	tok.ConfigureFocusRing(b, false)

	enabled := !b.IsDisabled()
	if enabled {
		b.Cursor(ui.CursorPointer)
	}
	hovered := enabled && b.Hovered()
	pressed := enabled && b.Pressed()
	focused := enabled && b.Focused()
	directActive := hovered || pressed || focused
	revealed := enabled && (regionHovered || directActive)

	targetOpacity := float32(0)
	if directActive {
		targetOpacity = 1
	} else if revealed {
		targetOpacity = composerExpandBadgeRestOpacity
	}
	b.Opacity(targetOpacity)

	bg, border, ink := expandBadgeColors(tok, palette, hovered, pressed, focused)
	b.Background(bg)
	if border.A != 0 {
		b.Border(theme.BorderWidthBase, border)
	} else {
		b.Border(0, ui.Transparent)
	}
	if tok.Mode == theme.AppearanceBlack {
		b.FocusRing(false)
		if enabled && b.FocusVisible() {
			b.Border(0, ui.Transparent).InsetShadow(0, 0, 0, compactFocusWidth(tok), tok.Focus.Ring)
		}
	}

	b.Children(func() {
		ui.Icon(c, icon).Size(composerExpandBadgeIconSize, composerExpandBadgeIconSize).
			TextColor(ink).Shrink(0).AccessHidden(true)
	})
	if !o.Disabled {
		b.OnClick(func() {
			state.Expanded = !state.Expanded
			if o.OnExpandedChange != nil {
				o.OnExpandedChange(state.Expanded)
			}
		})
	}
}

func textKeyComposing(k ui.TextKey, composing bool) bool {
	if live, ok := any(k).(interface{ Composing() bool }); ok {
		return live.Composing()
	}
	return composing
}

func handleTextKey(
	k ui.TextKey,
	state *State,
	o Options,
	status Status,
	buildText string,
	selStart, selEnd int,
	submitText func(string, *SendMode) bool,
) bool {
	if k.Key == ui.KeyTab && k.Mods == ui.Shift {
		if o.Disabled || o.ReadOnly {
			return false
		}
		state.PlanMode = !state.PlanMode
		if o.OnPlanModeChange != nil {
			o.OnPlanModeChange(state.PlanMode)
		}
		return true
	}

	if k.Key == ui.KeyEscape && k.Mods == 0 {
		if o.Voice.Enabled && (o.Voice.Phase == recorder.Recording || o.Voice.Phase == recorder.Processing) && o.Voice.OnCancel != nil && !o.Disabled && !o.ReadOnly {
			o.Voice.OnCancel()
			return true
		}
		if state.HasActiveCheckout() && !o.Disabled && !o.ReadOnly {
			if state.CancelCheckout() {
				k.SetText(state.Text)
				if o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
				return true
			}
		}
		if !o.Disabled && !o.ReadOnly && k.Text() == state.Text {
			effStart, effEnd := effectiveEditorSelection(state, selStart, selEnd)
			if armed := selectedTrackedRefIndex(state.refs, effStart, effEnd); armed >= 0 {
				state.setPendingCaret(refEscapeCaret(state.Text, state.refs[armed]))
				return true
			}
		}
		if state.Expanded && !o.DisableExpand && !o.Disabled {
			state.Expanded = false
			if o.OnExpandedChange != nil {
				o.OnExpandedChange(false)
			}
			return true
		}
		if status == StatusStreaming && !o.Disabled && o.OnStop != nil &&
			o.EscapeStop != EscapeStopOff && strings.TrimSpace(k.Text()) == "" {
			switch o.EscapeStop {
			case EscapeStopSingle:
				state.lastEscapeStopAt = time.Time{}
				o.OnStop()
				return true
			case EscapeStopDouble:
				now := time.Now()
				if state.EscapeStopArmed(now) {
					state.lastEscapeStopAt = time.Time{}
					o.OnStop()
				} else {
					state.lastEscapeStopAt = now
				}
				return true
			}
		}
		return false
	}

	if overrideMode, ok := oppositeSendModeShortcut(k, state, o); ok && !state.HasActiveCheckout() {
		current := k.Text()
		if state.historyActive && current != state.historyRecalled {
			state.ResetHistoryNavigation()
		}
		if submitText(current, &overrideMode) && state.Text != current {
			k.SetText(state.Text)
		}
		return true
	}

	if isSubmitKey(k, o.SubmitShortcut) {
		current := k.Text()
		if state.historyActive && current != state.historyRecalled {
			state.ResetHistoryNavigation()
		}
		if submitText(current, nil) && state.Text != current {
			k.SetText(state.Text)
		}
		return true
	}

	if k.Mods == 0 && (k.Key == ui.KeyUp || k.Key == ui.KeyDown) {
		return handleHistoryKey(k, state, o, buildText, selStart, selEnd)
	}

	_ = status
	return false
}

func isSubmitKey(k ui.TextKey, shortcut SubmitShortcut) bool {
	if k.Key != ui.KeyEnter {
		return false
	}
	switch shortcut {
	case SubmitEnter:
		return k.Mods == 0
	default:
		hasMod := k.Mods&(ui.Ctrl|ui.Super) != 0
		noOther := k.Mods&(ui.Shift|ui.Alt) == 0
		return hasMod && noOther
	}
}

func handleHistoryKey(k ui.TextKey, state *State, o Options, buildText string, selStart, selEnd int) bool {
	if o.Disabled || o.ReadOnly || len(state.History) == 0 {
		return false
	}
	current := k.Text()
	if current != buildText {
		return false
	}
	if state.historyActive && current != state.historyRecalled {
		state.ResetHistoryNavigation()
	}

	caretStart, caretEnd := effectiveEditorSelection(state, selStart, selEnd)
	if caretStart != caretEnd {
		return false
	}

	if k.Key == ui.KeyUp {
		if !state.historyActive {
			if current != "" && !isOnFirstVisualLine(current, caretStart, &state.editorLines) {
				return false
			}
			state.Text = current
			state.reconcileRefsWithCaret(caretStart)
			state.historyScratch = current
			state.historyScratchRefs = composercore.CloneTrackedRefs(state.refs)
			state.historyActive = true
			state.historyIndex = len(state.History) - 1
		} else {
			if state.historyIndex == 0 {
				if !isOnFirstVisualLine(current, caretStart, &state.editorLines) {
					return false
				}
				return true
			}
			if !isOnFirstVisualLine(current, caretStart, &state.editorLines) && caretStart != utf8.RuneCountInString(current) {
				return false
			}
			state.historyIndex--
		}
		recalled := state.History[state.historyIndex]
		state.historyRecalled = recalled
		state.Text = recalled
		state.lastText = recalled
		state.refs = state.recalledHistoryRefs(state.historyIndex)
		k.SetText(recalled)
		state.setPendingCaret(utf8.RuneCountInString(recalled))
		return true
	}

	// ArrowDown only applies while actively navigating history.
	if !state.historyActive {
		return false
	}
	if !isOnLastVisualLine(current, caretStart, &state.editorLines) {
		return false
	}
	if state.historyIndex+1 < len(state.History) {
		state.historyIndex++
		recalled := state.History[state.historyIndex]
		state.historyRecalled = recalled
		state.Text = recalled
		state.lastText = recalled
		state.refs = state.recalledHistoryRefs(state.historyIndex)
		k.SetText(recalled)
		state.setPendingCaret(utf8.RuneCountInString(recalled))
		return true
	}
	scratch := state.historyScratch
	scratchRefs := composercore.CloneTrackedRefs(state.historyScratchRefs)
	state.ResetHistoryNavigation()
	state.Text = scratch
	state.lastText = scratch
	state.refs = composercore.ValidateRefs(scratch, scratchRefs)
	k.SetText(scratch)
	state.setPendingCaret(utf8.RuneCountInString(scratch))
	return true
}

func runeByteOffset(s string, runeIdx int) int {
	if runeIdx <= 0 {
		return 0
	}
	count := 0
	for i := range s {
		if count == runeIdx {
			return i
		}
		count++
	}
	return len(s)
}

func isOnFirstVisualLine(s string, runeIdx int, lines *ui.TextLines) bool {
	if strings.Contains(s[:runeByteOffset(s, runeIdx)], "\n") {
		return false
	}
	if runeIdx <= 0 {
		return true
	}
	if lines != nil && lines.Count() > 0 {
		if rows := lines.Rows(0); len(rows) > 1 {
			return runeIdx < rows[1]
		}
	}
	return true
}

func isOnLastVisualLine(s string, runeIdx int, lines *ui.TextLines) bool {
	if strings.Contains(s[runeByteOffset(s, runeIdx):], "\n") {
		return false
	}
	if lines != nil && lines.Count() > 0 {
		lastPara := lines.Count() - 1
		if rows := lines.Rows(lastPara); len(rows) > 1 {
			lastNL := strings.LastIndexByte(s, '\n')
			paraStartRune := 0
			if lastNL >= 0 {
				paraStartRune = utf8.RuneCountInString(s[:lastNL+1])
			}
			return runeIdx-paraStartRune >= rows[len(rows)-1]
		}
	}
	return true
}
