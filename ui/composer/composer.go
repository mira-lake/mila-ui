package composer

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Use a gentler midpoint so the compact floor and short-window cap leave
// more of the transition visible.
var composerExpansionEase = ui.CubicBezier(1.0/3, 0, 2.0/3, 1)

type composerLayoutState struct {
	owner        *State
	narrow       bool
	narrowSet    bool
	extent       float32
	usageEnabled bool
}

type localComposer struct {
	state State
	pool  *handlepool.Pool
}

// Close disposes locally owned composer state and returns pooled handles.
func (l *localComposer) Close() error {
	l.state.Close()
	if l.pool != nil {
		l.pool.Put(l.state.ed.editorHandle)
		l.pool.Put(l.state.comp.chooserFilterInput)
		l.pool.Put(l.state.tray.execState.trigger)
		l.pool.Put(l.state.tray.execState.panelRoot)
		l.pool.Put(l.state.tray.execState.searchInput)
	}
	l.state.ed.editorHandle = ui.Handle{}
	l.state.comp.chooserFilterInput = ui.Handle{}
	l.state.tray.execState.trigger = ui.Handle{}
	l.state.tray.execState.panelRoot = ui.Handle{}
	l.state.tray.execState.searchInput = ui.Handle{}
	return nil
}

// Composer renders the native AI message composer shell around caller-retained
// state. Set c.Key before calling and keep state per object and window. The
// returned container is valid only during this build.
//
// Composer owns no request execution, persistence, file upload or audio
// capture. Keyboard submission respects active IME composition; empty submit
// shortcuts never invoke OnStop. In an empty streaming editor, EscapeStopSingle
// stops on Escape and EscapeStopDouble requires two presses within 700 ms.
// The default is off. Slot callbacks build synchronously without retaining
// Elements. A nil state uses element-local fallback state scoped to the
// mounted composer lifetime.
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
				ed:   editorState{editorHandle: pool.Take()},
				comp: completionState{chooserFilterInput: pool.Take()},
				tray: trayState{execState: ExecutionState{trigger: pool.Take(), panelRoot: pool.Take(), searchInput: pool.Take()}},
			}}
		})
		state = &local.state
	}

	state.ed.keyGen = ownerGeneration(root, state)
	mount.Bind(c, root, "composer-mount", state, (*State).retireMount)
	// InView follows committed layout and requests a rebuild on visibility
	// changes, including routes whose Hidden children still build.
	inView := root.InView()
	o.Disabled = o.Disabled || c.WindowHidden() || root.IsDisabled() || !inView
	if o.Disabled {
		state.retireTransientUI()
	}
	status := normalizeStatus(o.Status)
	if status != StatusStreaming && !state.tray.lastEscapeStopAt.IsZero() {
		state.tray.lastEscapeStopAt = time.Time{}
	}
	mode := normalizeSendMode(state.SendMode)
	state.SendMode = mode
	reduced := motion.Reduced(c, o.ReduceMotion) || !c.WindowActive() || o.Disabled

	files, viewer := syncAttachments(c, state, o)
	state.orch.activeFiles = files
	state.orch.mountedFiles = o.Attachments.Files

	// Reconcile tracked references against any native editor or external text edits before building the editor.
	syncCanonicalFromEditor(state, files, o)

	// Keep active draft slot within the configured slot limit.
	state.syncDraftBox(o.DraftBox)
	if state.tray.draftBox.pendingAnnounce {
		state.tray.draftBox.pendingAnnounce = false
		if slots := resolveDraftBoxSlots(o.DraftBox); !o.DraftBox.Disabled && slots >= 2 {
			c.Announce(i18n.Text(c, "composerDraftIndicatorLabel", map[string]any{
				"current": state.DraftSlotIndex() + 1,
				"total":   slots,
			}))
		}
	}

	layout := ui.Local(root, "composer-layout", func() composerLayoutState { return composerLayoutState{} })
	if layout.owner != state {
		if layout.owner != nil && !o.Disabled && c.WindowActive() && root.FocusWithin() && layout.owner.ed.editorHandle.Focused(c) {
			state.ed.pendingFocusEditor = true
		}
		layout.owner = state
		layout.extent = 0
		layout.usageEnabled = false
	}
	narrow := resolveComposerNarrow(c, root, layout, o.MaxWidth)

	focused := state.ed.editorHandle.Focused(c)
	tok := theme.TokensOf(c)
	planTintAmount := resolvePlanTintAmount(state.PlanMode, o.PlanTint)
	palette := resolveComposerPalette(tok, state.PlanMode, o.PlanTint, o.TagTint)

	expandedHeight := o.ExpandedHeight
	if !(expandedHeight > 0) || math.IsInf(float64(expandedHeight), 0) {
		expandedHeight = composerDefaultExpanded
	}
	expanded := state.Expanded && !o.DisableExpand

	submitText := func(text string, explicitMode *SendMode) bool {
		return submitComposerText(state, o, status, files, text, explicitMode)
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
				renderOrchestrationRail(c, state, o, tok, false, 0, narrow, reduced)
			}
			if o.TopTray != nil {
				c.Key("top-tray")
				ui.Column(c).FillWidth().MinWidth(0).Children(func() {
					o.TopTray()
				})
			}

			padTop, padX, padBottom := float32(10), float32(14), float32(10)
			if narrow {
				padTop, padX, padBottom = 8, 10, 8
			}
			inCardRail := o.Orchestration.Placement == OrchestrationInsideCardTop
			c.Key("card")
			card := ui.Column(c).FillWidth().MinWidth(0)
			if inCardRail {
				card.Gap(0)
			} else {
				card.Padding(padTop, padX, padBottom, padX).Gap(composerCardGap)
			}
			if bounded {
				card.MinHeight(0)
			}
			styleComposerCard(card, state, layout, tok, palette, o.UsageBorder, planTintAmount, focused, o.Disabled, reduced)
			handleComposerCardDrop(c, card, state, files, o, tok, palette, focused)

			armedRefIdx := -1
			renderCardBody := func() {
				renderCheckoutBanner(c, state, o, tok, narrow)

				if o.Header != nil {
					c.Key("header")
					ui.Column(c).FillWidth().MinWidth(0).Children(func() {
						o.Header()
					})
				}

				renderAttachmentErrorRow(c, state, files, o, tok)

				armedRefIdx, session = renderComposerEditorRegion(c, root, state, layout, o, files, tok, palette, status, expanded, expandedHeight, bounded, reduced, submitText)

				// Refresh draft emptiness after the editor processes same-frame text/paste edits
				// so the primary Send/Stop control never lags a frame behind live input.
				preparing := composerAttachmentsPreparing(o, files)
				draftEmpty := state.draftEmpty(state.Text, o.HasAttachments, files)

				renderLeadingCommandHint(c, state, o, session, tok, palette)

				buildToolbar(c, state, files, viewer, armedRefIdx, o, status, mode, draftEmpty, preparing, tok, palette, narrow, reduced, func() {
					submitText(state.Text, nil)
				})
			}

			card.Children(func() {
				if inCardRail {
					renderOrchestrationRail(c, state, o, tok, true, padX, narrow, reduced)
					c.Key("card-body")
					body := ui.Column(c).FillWidth().MinWidth(0).Padding(padTop, padX, padBottom, padX).Gap(composerCardGap)
					if bounded {
						body.MinHeight(0)
					}
					body.Children(renderCardBody)
				} else {
					renderCardBody()
				}

				if state.ed.pendingFocusID != "" {
					state.ed.pendingFocusID = ""
					if !o.Disabled {
						state.ed.editorHandle.Focus(c)
					}
				}
				renderCardDropVeil(c, state, o, tok, palette, reduced)
			})
		})

		renderCompletionPopup(c, shell, state, o, session, tok, palette)
		renderDraftSlotPreview(c, shell, state, o, tok, palette, reduced)

		if !o.Disabled && state.ownsViewer(viewer) {
			c.Key("attachment-image-viewer")
			imageviewer.Viewer(c, viewer, imageviewer.Options{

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
				o.Footer()
			})
		}
	})

	return root
}

func resolveComposerNarrow(c *ui.Context, root ui.Element, layout *composerLayoutState, maxWidth float32) bool {
	width := root.Bounds().W
	if width <= 0 {
		if maxWidth > 0 {
			width = maxWidth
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
	return narrow
}

func renderComposerEditorRegion(
	c *ui.Context,
	root ui.Element,
	state *State,
	layout *composerLayoutState,
	o Options,
	files *dropzone.State,
	tok theme.Tokens,
	palette composerPalette,
	status Status,
	expanded bool,
	expandedHeight float32,
	bounded, reduced bool,
	submitText func(string, *SendMode) bool,
) (int, completionSession) {
	var armedRefIdx int
	var session completionSession
	c.Key(state.key("editor-region"))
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
			armedRefIdx, session = renderComposerEditor(c, editorWrap, state, o, files, tok, palette, status, extent > 0 || bounded, shrinking, submitText)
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
		expandRevealed := false
		if !o.DisableExpand {
			expandRevealed = renderExpandButton(c, state, o, tok, palette, regionHovered)
		}
		renderDraftSlotIndicator(c, state, o, tok, palette, expandRevealed, reduced)
	})
	return armedRefIdx, session
}

func renderExpandButton(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	palette composerPalette,
	regionHovered bool,
) bool {
	icon := icons.Maximize2()
	tip := i18n.Text(c, "composerExpand", nil)
	if state.Expanded {
		icon = icons.Minimize2()
		tip = i18n.Text(c, "composerCollapse", nil)
	}

	c.Key("expand-toggle")
	// The corner trigger follows the hover and focus state of the entire shell.
	b := button.IconButton(c, tip, icon, button.Style{
		Variant:      button.Quiet,
		Size:         button.Mini,
		Disabled:     o.Disabled,
		ReduceMotion: o.ReduceMotion,
	}).Absolute().Top(0).End(0).ZIndex(2).
		Size(composerExpandBadgeSize, composerExpandBadgeSize).
		Radius(tok.Radius.Control).
		KeepFocus()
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
	b.Background(bg).TextColor(ink)
	if border.A != 0 {
		b.Border(theme.BorderWidthBase, border)
	} else {
		b.Border(0, ui.Transparent)
	}
	if tok.Mode == theme.AppearanceBlack {
		b.FocusRing(false)
		if enabled && b.FocusVisible() {
			insideStroke(b.Border(0, ui.Transparent), compactFocusWidth(tok), tok.Focus.Ring)
		}
	}

	if !o.Disabled {
		onExpandedChange := o.OnExpandedChange
		b.OnClick(func() {
			state.Expanded = !state.Expanded
			if onExpandedChange != nil {
				onExpandedChange(state.Expanded)
			}
		})
	}
	return revealed
}

func onUnmarkedTextKey(editor ui.Element, preedit *overlay.PreeditTracker, handle func(ui.TextKey) bool) {
	editor.OnTextKey(func(k ui.TextKey) bool {
		if preedit.Composing(k) {
			return k.Key == ui.KeyTab && (k.Mods == 0 || k.Mods == ui.Shift)
		}
		return handle(k)
	})
}

func handleTextKey(
	k ui.TextKey,
	repeatedEscape bool,
	now time.Time,
	state *State,
	o Options,
	status Status,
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
		state.dismissDraftPreview()
		if o.Voice.Enabled && (o.Voice.Phase == recorder.Recording || o.Voice.Phase == recorder.Processing) && o.Voice.OnCancel != nil && !o.Disabled && !o.ReadOnly {
			o.Voice.OnCancel()
			return true
		}
		if state.HasActiveCheckout() && !o.Disabled && !o.ReadOnly {
			if state.CancelCheckout() {
				commitCanonicalKeyText(k, state, o)
				if o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
				return true
			}
		}
		if !o.Disabled && !o.ReadOnly && liveCanonicalKeyText(k, state) == state.Text {
			effStart, effEnd := effectiveEditorSelection(state, selStart, selEnd)
			if armed := selectedTrackedRefIndex(state.ed.refs, effStart, effEnd); armed >= 0 {
				state.setPendingCaret(refEscapeCaret(state.Text, state.ed.refs[armed]))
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
			o.EscapeStop != EscapeStopOff && strings.TrimSpace(liveCanonicalKeyText(k, state)) == "" {
			if repeatedEscape {
				return true
			}
			switch o.EscapeStop {
			case EscapeStopSingle:
				state.tray.lastEscapeStopAt = time.Time{}
				o.OnStop()
				return true
			case EscapeStopDouble:
				if state.EscapeStopArmed(now) {
					state.tray.lastEscapeStopAt = time.Time{}
					o.OnStop()
				} else {
					state.tray.lastEscapeStopAt = now
				}
				return true
			}
		}
		return false
	}

	return handleSubmitKey(k, state, o, submitText) || handleDraftBoxKey(k, now, state, o)
}

func handleSubmitKey(k ui.TextKey, state *State, o Options, submitText func(string, *SendMode) bool) bool {
	override, opposite := oppositeSendModeShortcut(k, state, o)
	var sendMode *SendMode
	if opposite && !state.HasActiveCheckout() {
		sendMode = &override
	}
	if sendMode != nil || isSubmitKey(k, o.SubmitShortcut) {
		current := liveCanonicalKeyText(k, state)
		state.clearDraftPreviewImmediate()
		if submitText(current, sendMode) {
			commitCanonicalKeyText(k, state, o)
		}
		return true
	}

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

// submitComposerText reports whether the live native editor needs the resulting draft.
func submitComposerText(state *State, o Options, status Status, files *dropzone.State, text string, explicitMode *SendMode) bool {
	if o.Disabled || o.ReadOnly {
		return false
	}
	checkout := state.HasActiveCheckout()
	if !checkout && (status == StatusSubmitting || o.OnSubmit == nil || composerAttachmentsPreparing(o, files)) {
		return false
	}
	if !state.syncActionDraft(text, files) {
		return true
	}
	if checkout {
		if state.CommitCheckout() {
			if o.Orchestration.OnChange != nil {
				o.Orchestration.OnChange()
			}
			return true
		}
		return false
	}
	if state.draftEmpty(text, o.HasAttachments, files) && !(o.AllowEmptySubmit && status != StatusStreaming) {
		return false
	}
	revision := state.ed.draftRevision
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
		References:       toPublicReferences(state.ed.refs),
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
	return state.Text != text || state.ed.draftRevision != revision
}

func styleComposerCard(
	card ui.Element,
	state *State,
	layout *composerLayoutState,
	tok theme.Tokens,
	palette composerPalette,
	usage UsageBorderOptions,
	planTintAmount float32,
	focused, disabled, reduced bool,
) {
	if usage.Enabled {
		wasEnabled := layout.usageEnabled
		layout.usageEnabled = true
		applyComposerUsageBorder(card, state, wasEnabled, tok, palette, usage, planTintAmount, focused, disabled, reduced)
		if disabled {
			card.Opacity(.6)
		}
		return
	}
	layout.usageEnabled = false
	planTinted := planTintAmount > 0
	if tok.Mode == theme.AppearanceBlack && !planTinted {
		frameState := theme.OLEDFrameRest
		if focused && !disabled {
			frameState = theme.OLEDFrameFocus
		} else if card.Hovered() && !disabled {
			frameState = theme.OLEDFrameHover
		}
		tok.ApplyOLEDFrame(card, tok.Radius.Panel, frameState)
		if focused && !disabled && tok.HighContrast {
			if width := compactFocusWidth(tok) - theme.BorderWidthBase; width > 0 {
				insideStroke(card, width, tok.Focus.Ring)
			}
		}
	} else {
		card.Radius(tok.Radius.Panel).Background(palette.surface).Border(theme.BorderWidthBase, palette.border)
		tok.Shadow.Card.Apply(card)
		if focused && !disabled {
			card.BorderColor(tok.Focus.Ring)
			if width := compactFocusWidth(tok) - theme.BorderWidthBase; width > 0 {
				insideStroke(card, width, tok.Focus.Ring)
			}
		}
	}
	if disabled {
		card.Opacity(.6)
	}
}
