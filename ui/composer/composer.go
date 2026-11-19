package composer

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/textarea"
)

type composerLayoutState struct {
	narrow    bool
	narrowSet bool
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
	if o.MaxWidth > 0 {
		root.MaxWidth(o.MaxWidth)
	}
	if state == nil {
		state = ui.Local(root, "composer-fallback-state", func() State { return State{} })
	}

	status := normalizeStatus(o.Status)
	mode := normalizeSendMode(state.SendMode)
	state.SendMode = mode
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	svc := c.Services()

	files, viewer := syncAttachments(c, state, o)
	hasAttachments := o.HasAttachments || len(state.pastedSnippets) > 0 || (files != nil && files.Len() > 0)

	// Reconcile tracked references against any external or interactive text edits.
	state.refs = composercore.ReconcileRefs(state.Text, state.refs)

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
	palette := resolveComposerPalette(c.Theme(), focused, state.PlanMode, o.Disabled)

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
	if expandedHeight <= 0 {
		expandedHeight = composerDefaultExpanded
	}

	label := o.Label
	if label == "" {
		label = i18n.Text(c, "composerLabel", nil)
	}
	placeholder := o.Placeholder
	if placeholder == "" {
		placeholder = i18n.Text(c, "composerPlaceholder", nil)
	}

	submitText := func(text string) bool {
		if o.Disabled || o.ReadOnly || status == StatusSubmitting || o.OnSubmit == nil {
			return false
		}
		liveHasAttachments := o.HasAttachments || len(state.pastedSnippets) > 0 || (files != nil && files.Len() > 0)
		if !liveHasAttachments && strings.TrimSpace(text) == "" {
			return false
		}
		state.Text = text
		state.refs = composercore.ReconcileRefs(text, state.refs)
		var fileSummaries []dropzone.ItemSummary
		if o.Attachments.Enabled && files != nil && files.Len() > 0 {
			fileSummaries = files.Summaries()
		}
		o.OnSubmit(SubmitEvent{
			Text:           text,
			Mode:           normalizeSendMode(state.SendMode),
			PlanMode:       state.PlanMode,
			References:     toPublicReferences(state.refs),
			Attachments:    fileSummaries,
			PastedSnippets: state.PastedSnippets(),
		})
		return true
	}

	root.Children(func() {
		if o.TopTray != nil {
			c.Key("top-tray")
			ui.Column(c).FillWidth().MinWidth(0).Children(func() {
				o.TopTray(c)
			})
		}

		padTop, padX, padBottom := float32(12), float32(14), float32(10)
		if narrow {
			padTop, padX, padBottom = 10, 10, 8
		}
		c.Key("card")
		card := ui.Column(c).FillWidth().MinWidth(0).
			Padding(padTop, padX, padBottom, padX).Gap(8).
			Radius(composerCardRadius).
			Background(palette.surface).
			Border(1, palette.border).
			Shadow(0, palette.shadowOffsetY, palette.shadowBlur, 0, palette.shadow)
		if o.Disabled {
			card.Opacity(.6)
		}

		if o.Attachments.Enabled && !o.Disabled && !o.ReadOnly && files != nil {
			dragging := card.FileDragOver()
			state.dragActive = dragging
			if dragging {
				card.Border(1, palette.dropVeilBorder)
			}
			if dropped := card.DroppedFiles(); len(dropped) > 0 {
				files.EnqueuePaths(svc, dropped)
			}
			if !c.FocusTakesText() && (card.Hovered() || card.FocusWithin()) &&
				c.Shortcut(ui.Cmd, ui.KeyV) && !c.ShortcutRepeated() &&
				files.HasClipboardAttachment(svc, false) {
				files.PasteClipboard(svc, false)
			}
		} else {
			state.dragActive = false
		}

		var session completionSession
		card.Children(func() {
			if o.Header != nil {
				c.Key("header")
				ui.Column(c).FillWidth().MinWidth(0).Children(func() {
					o.Header(c)
				})
			}

			renderAttachmentErrorRow(c, state, files, o)
			renderAttachmentsStrip(c, state, files, viewer, o, palette, reduced)

			c.Key("editor-region")
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(4).Children(func() {
				c.Key("editor-wrap")
				editorWrap := ui.Column(c).Grow(1).MinWidth(0)
				if state.Expanded && !o.DisableExpand {
					editorWrap.Height(expandedHeight)
				}
				editorWrap.Children(func() {
					c.Key("editor")
					editor := textarea.TextArea(c, &state.Text, textarea.TextAreaOptions{
						Label:       label,
						Placeholder: placeholder,
						MinLines:    minLines,
						MaxLines:    maxLines,
						Disabled:    o.Disabled,
						ReadOnly:    o.ReadOnly,
						Borderless:  true,
						FillHeight:  state.Expanded && !o.DisableExpand,
					}).Bind(&state.editorHandle)

					selStart, selEnd := editor.TextSelection()
					if state.hasPendingCaret {
						caret := min(max(0, state.pendingCaret), utf8.RuneCountInString(state.Text))
						editor.SetTextSelection(caret, caret)
						selStart, selEnd = caret, caret
						state.hasPendingCaret = false
					}

					if ranges := buildHighlightRanges(state.Text, state.refs, o.Completion.Items, palette); len(ranges) > 0 {
						editor.TextRanges(ranges...)
					}

					composing := editor.Composing()
					session = resolveCompletionSession(state, o, selStart, selEnd, composing)

					editor.OnChange(func() {
						state.refs = composercore.ReconcileRefs(state.Text, state.refs)
						if state.historyActive && state.Text != state.historyRecalled {
							state.ResetHistoryNavigation()
						}
					})
					editor.OnTextKey(func(k ui.TextKey) bool {
						if textKeyComposing(k, composing) {
							return false
						}
						if handleAttachmentPasteKey(k, svc, files, o) {
							return true
						}
						if handleCompletionKey(k, state, o, session) {
							return true
						}
						return handleTextKey(k, state, o, status, selStart, selEnd, submitText)
					})
					if o.Attachments.Enabled {
						editor.OnPaste(func(pasted string) bool {
							return handleEditorPaste(pasted, svc, state, files, o)
						})
					}
					if o.OnEditor != nil {
						o.OnEditor(editor)
					}
				})

				if !o.DisableExpand {
					renderExpandButton(c, state, o, reduced)
				}
			})

			renderLeadingCommandHint(c, state, o, session, palette)
			renderActiveReferencesStrip(c, state, o, palette)

			buildToolbar(c, state, o, status, mode, hasAttachments, palette, narrow, reduced, func() {
				submitText(state.Text)
			})

			renderCardDropVeil(c, state, o, palette, reduced)
		})

		renderCompletionPopup(c, card, state, o, session, palette)

		if o.Attachments.Enabled && viewer != nil {
			c.Key("attachment-image-viewer")
			imageviewer.Viewer(c, viewer, imageviewer.Options{
				Appearance:   o.Appearance,
				ReduceMotion: reduced,
			})
		}

		if o.Footer != nil {
			footerPadX := float32(12)
			if narrow {
				footerPadX = 8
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

func renderExpandButton(c *ui.Context, state *State, o Options, reduced bool) {
	icon := icons.Maximize2()
	tip := i18n.Text(c, "composerExpand", nil)
	if state.Expanded {
		icon = icons.Minimize2()
		tip = i18n.Text(c, "composerCollapse", nil)
	}
	c.Key("expand-toggle")
	b := button.IconButton(c, tip, icon, button.ButtonStyle{
		Variant:      button.Quiet,
		Size:         button.Small,
		IconOnly:     true,
		Disabled:     o.Disabled,
		ReduceMotion: reduced,
	}).Tooltip(tip)
	if !b.IsDisabled() && !b.Hovered() && !b.Pressed() && !b.Focused() {
		b.TextColor(c.Theme().TextMuted.Alpha(.75))
	}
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
	selStart, selEnd int,
	submitText func(string) bool,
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
		if o.Voice.Enabled && (o.Voice.Phase == recorder.Recording || o.Voice.Phase == recorder.Processing) && o.Voice.OnCancel != nil && !o.Disabled {
			o.Voice.OnCancel()
			return true
		}
		return false
	}

	if isSubmitKey(k, o.SubmitShortcut) {
		current := k.Text()
		if state.historyActive && current != state.historyRecalled {
			state.ResetHistoryNavigation()
		}
		if submitText(current) && state.Text != current {
			k.SetText(state.Text)
		}
		return true
	}

	if k.Mods == 0 && (k.Key == ui.KeyUp || k.Key == ui.KeyDown) {
		return handleHistoryKey(k, state, o, selStart, selEnd)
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

func handleHistoryKey(k ui.TextKey, state *State, o Options, selStart, selEnd int) bool {
	if o.Disabled || o.ReadOnly || len(state.History) == 0 {
		return false
	}
	current := k.Text()
	if state.historyActive && current != state.historyRecalled {
		state.ResetHistoryNavigation()
	}

	caretStart, caretEnd := selStart, selEnd
	if state.hasPendingCaret {
		caretStart, caretEnd = state.pendingCaret, state.pendingCaret
	}
	if caretStart != caretEnd {
		return false
	}

	if k.Key == ui.KeyUp {
		if !state.historyActive {
			if current != "" && !isOnFirstLine(current, caretStart) {
				return false
			}
			state.historyScratch = current
			state.historyActive = true
			state.historyIndex = len(state.History) - 1
		} else {
			if !isOnFirstLine(current, caretStart) && caretStart != utf8.RuneCountInString(current) {
				return false
			}
			if state.historyIndex > 0 {
				state.historyIndex--
			}
		}
		recalled := state.History[state.historyIndex]
		state.historyRecalled = recalled
		state.Text = recalled
		k.SetText(recalled)
		state.pendingCaret = utf8.RuneCountInString(recalled)
		state.hasPendingCaret = true
		return true
	}

	// ArrowDown only applies while actively navigating history.
	if !state.historyActive {
		return false
	}
	if !isOnLastLine(current, caretStart) {
		return false
	}
	if state.historyIndex+1 < len(state.History) {
		state.historyIndex++
		recalled := state.History[state.historyIndex]
		state.historyRecalled = recalled
		state.Text = recalled
		k.SetText(recalled)
		state.pendingCaret = utf8.RuneCountInString(recalled)
		state.hasPendingCaret = true
		return true
	}
	scratch := state.historyScratch
	state.ResetHistoryNavigation()
	state.Text = scratch
	k.SetText(scratch)
	state.pendingCaret = utf8.RuneCountInString(scratch)
	state.hasPendingCaret = true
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

func isOnFirstLine(s string, runeIdx int) bool {
	return !strings.Contains(s[:runeByteOffset(s, runeIdx)], "\n")
}

func isOnLastLine(s string, runeIdx int) bool {
	return !strings.Contains(s[runeByteOffset(s, runeIdx):], "\n")
}
