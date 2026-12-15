package threadpanel

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/holdbutton"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type collabLeadingKind uint8

const (
	collabLeadingNone collabLeadingKind = iota
	collabLeadingSpacer
	collabLeadingDisclosure
)

type collabRowSpec struct {
	rows              *sessionRows
	index             int
	disclosureChanged func()
	entry             threadcore.CollabEntry
	member            CollabMember
	section           collabRowSection
	mixedLayer3       bool
	open              *bool
	status            threadcore.CollabStatusSummary
	hiddenDescendants int
	selected          bool
	emphasizeTitle    bool
	muted             bool
	leadingKind       collabLeadingKind
	now               time.Time
	locale            string
	cols              threadcore.CollabColumnMetrics
}

func renderCollabRow(state *CollaborationState, spec collabRowSpec, o CollaborationOptions) ui.Element {
	c := ui.Current()
	locale := spec.locale
	m := spec.member
	id := m.ID
	title := collabDisplayTitle(m)
	relationText := collabRelationTag(locale, spec.entry, spec.section, spec.mixedLayer3)
	originText := collabOriginLabel(locale, m.Origin)
	subSummary := collabSubscriptionSummary(locale, spec.entry)
	statusTone := status.SessionTone(spec.status.Tone)
	completedCheck := m.Completed && statusTone != status.SessionError
	statusText := ui.Untrack(func() string { return status.SessionStatusTextIn(c, statusTone) })
	if completedCheck {
		statusText = panelTextFor(locale, "threadPanelCollabStatusCompleted", nil)
	}
	runtimeKind := effectiveCollabRuntime(CollabRelation(spec.entry.Relation), m.Runtime)
	runtimeText := status.SessionRuntimeText(runtimeKind, "")
	elapsed := formatCollabElapsed(spec.entry, statusTone, spec.now)
	moreText := ""
	moreTip := ""
	if spec.hiddenDescendants > 0 {
		moreText = fmt.Sprintf("(+%d)", spec.hiddenDescendants)
		moreTip = panelTextFor(locale, "threadPanelCollabMoreDescendants", map[string]any{"count": spec.hiddenDescendants})
	}
	description := buildCollabDescription(statusText, relationText, originText, subSummary, runtimeText, m.Worktree, elapsed, moreText)

	depth := 0
	if spec.section == collabSecChildLayer3 {
		depth = 1
	}
	base := spec.rows.row(spec.index, spec.entry.Key.ElementKey(), depth, spec.open, spec.disclosureChanged)
	startPad := collabRowPadX
	if spec.section == collabSecChildLayer3 {
		startPad = collabLayer3StartPad
	}
	row := navrow.StyleNavigationRow(base, 0, spec.selected).Style(s.Height(collabRowHeight), s.Padding(0, collabRowPadX), s.PaddingStart(startPad), s.Gap(collabRowGap)).
		Label(title).
		Description(description)
	hasID := id != ""
	if hasID && o.OnOpen != nil {
		row.Style(s.Cursor(s.CursorPointer))
	}
	if hasID {
		bindPanelClick(row, func() {
			state.SelectedID = id
			if o.OnOpen != nil {
				o.OnOpen(id)
			}
		})
	}
	row.OnFocus(func(on bool) {
		if on && hasID {
			state.SelectedID = id
		}
	})
	titleWeight := 400
	switch {
	case spec.selected, spec.emphasizeTitle:
		titleWeight = 500
	}

	hovered := hoverOf(row)
	row.Children(func() {
		renderCollabRowLeading(state, m, spec, hovered)
		renderCollabRowTitleAndTags(m, spec, title, titleWeight, moreText, moreTip)
		renderCollabRowTrailing(row, state, spec, id, title, statusText, completedCheck, runtimeKind, elapsed, hasID, hovered, o)
	})

	hovercard.HoverCard(row, hovercard.Options{
		ID:        spec.entry.Key.ElementKey(),
		Scope:     &state.hoverScope,
		Placement: hovercard.StartStart,
		Width:     276,
		OpenDelay: hovercard.SlowOpenDelay,
		WarmDelay: hovercard.SlowWarmDelay,
	}, func() {
		renderCollabMemberHoverCard(spec, title, statusText, completedCheck, runtimeKind, subSummary, originText)
	})
	return row
}

func renderCollabRowLeading(state *CollaborationState, m CollabMember, spec collabRowSpec, hovered ui.Reader[bool]) {
	renderCollabLeadingSlot(state, spec.locale, spec.leadingKind, spec.open, spec.disclosureChanged)
	src := m.ProviderIcon
	if src == nil {
		rel := CollabRelation(spec.entry.Relation)
		src = collabFallbackIcon(rel, effectiveCollabRuntime(rel, m.Runtime))
	}
	renderCollabProviderIcon(src, hovered, spec.selected, spec.muted)
}

func renderCollabRowTitleAndTags(
	m CollabMember,
	spec collabRowSpec,
	title string,
	titleWeight int,
	moreText, moreTip string,
) {
	tokens := theme.TokensOf()
	titleColor := theme.Color(func(tok *theme.Tokens) s.Color {
		switch {
		case spec.selected:
			return tok.Selection.Text
		case spec.muted:
			return tok.Text.Secondary
		default:
			return tok.Text.Primary
		}
	})
	ui.Row().Key("title-wrap").Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
		ui.Text(title).Key("title").
			Style(paintutil.LabelSize(tokens), s.FontWeight(s.Weight(titleWeight)), s.TextColor(titleColor), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
		if CollabRelation(spec.entry.Relation) == CollabRelationParent {
			renderCollabMicroPill("parent-role", panelTextFor(spec.locale, "threadPanelCollabRelationParent", nil), "", false, nil)
		}
		if m.Worktree != "" {
			status.SessionWorktreeBadge(m.Worktree, status.SessionWorktreeOptions{}).Key("worktree")
		}
		if moreText != "" {
			renderCollabMicroPill("more", moreText, moreTip, true, nil)
		}
	})
}

func renderCollabRowTrailing(
	row ui.Element,
	state *CollaborationState,
	spec collabRowSpec,
	id, title, statusText string,
	completedCheck bool,
	runtimeKind status.SessionRuntimeKind,
	elapsed string,
	hasID bool, hovered ui.Reader[bool],
	o CollaborationOptions,
) {
	tokens := theme.TokensOf()
	showOpenTab := hasID && o.OnOpenInTab != nil
	showToggleSub := canToggleCollabSubscription(spec.entry, o)
	showStop := canStopCollabMember(spec.entry, o)
	hasActions := showOpenTab || showToggleSub || showStop
	reveal := func() bool {
		return hasActions && (hovered.Get() || row.FocusVisible() || (row.FocusWithin() && !row.Focused()))
	}

	meta := ui.Row().Key("meta").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceMicro))
	meta.Style(ui.LiveOpacity(func() float32 {
		if reveal() {
			return 0
		}
		return 1
	})).IgnoreInput(reveal)
	meta.Children(func() {
		if spec.cols.ShowRuntimeTags && spec.cols.HasRuntime {
			if runtimeKind != "" {
				status.SessionRuntimeTag(func() status.SessionRuntimeKind { return runtimeKind }, status.SessionRuntimeOptions{}).Key("runtime").Style(s.MinWidth(collabRuntimeColWidth))
			} else {
				ui.Box().Key("runtime-spacer").Style(s.Width(collabRuntimeColWidth), s.NoShrink(true)).AccessHidden(true)
			}
		}
		if spec.cols.ElapsedWidth > 0 {
			ui.Row().Key("elapsed-slot").Style(s.Width(spec.cols.ElapsedWidth), s.NoShrink(true), s.Align(s.Center), s.Justify(s.End)).Children(func() {
				if elapsed != "" {
					ui.Text(elapsed).Key("elapsed").
						Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"), s.SingleLine(true), s.NoShrink(true))
				}
			})
		}
		ui.Box().Key("status-slot").Style(s.Width(collabTailSlotWidth), s.Height(collabRowHeight), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			if completedCheck {
				ui.Box().Key("status-completed").Style(s.Width(collabTailSlotWidth), s.Height(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
					Role(ui.RoleStatus).Label(statusText).Children(func() {
					ui.Icon(icons.CircleCheck()).Style(s.Width(13), s.Height(13), paintutil.MutedText(tokens)).AccessHidden(true)
				})
				return
			}
			status.SessionStatusDot(func() status.SessionTone { return status.SessionTone(spec.status.Tone) }, status.SessionStatusOptions{
				QueuePaused:      prop.Flag(spec.status.QueuePaused),
				ReservePauseSlot: true,
			}).Key("status")
		})
	})

	if !hasActions {
		return
	}

	actions := ui.Row().Key("actions").Style(
		s.Position(s.Absolute),
		s.Top(0),
		s.Bottom(0),
		s.InsetEnd(collabRowPadX),
		s.Align(s.Center),
		s.Gap(theme.SpaceHairline),
		s.Padding(0, theme.SpaceHairline),
		paintutil.ControlRadius(tokens),
		s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
			return collabRowOverlayBg(*tok, spec.selected, true, false)
		})),
		ui.LiveOpacity(func() float32 {
			if reveal() {
				return 1
			}
			return 0
		}),
	).IgnoreInput(func() bool { return !reveal() })
	var actionBtns []ui.Element
	actions.Children(func() {
		if showOpenTab {
			openLabel := panelTextFor(spec.locale, "threadPanelCollabOpenInTab", nil)
			btn := bindPanelClick(button.IconButton(openLabel+": "+title, icons.SquareArrowOutUpLeft(), button.Style{
				Variant: button.Quiet,
				Size:    button.Compact,
			}).Key("open-tab").Tooltip(openLabel), func() {
				state.hoverScope.Close()
				o.OnOpenInTab(id)
			})
			btn.IgnoreInput(func() bool { return !reveal() })
			actionBtns = append(actionBtns, btn)
		}
		if showToggleSub {
			currentlySub := CollabSubscription(spec.entry.Subscription) == CollabSubscriptionSubscribed
			nextSub := !currentlySub
			subLabel := panelTextFor(spec.locale, "threadPanelCollabSubscribe", nil)
			subIcon := icons.Bell()
			if currentlySub {
				subLabel = panelTextFor(spec.locale, "threadPanelCollabUnsubscribe", nil)
				subIcon = icons.BellOff()
			}
			btn := bindPanelClick(button.IconButton(subLabel+": "+title, subIcon, button.Style{
				Variant: button.Quiet,
				Size:    button.Compact,
			}).Key("toggle-sub").Tooltip(subLabel), func() {
				state.hoverScope.Close()
				o.OnToggleSubscription(id, nextSub)
			})
			btn.IgnoreInput(func() bool { return !reveal() })
			actionBtns = append(actionBtns, btn)
		}
		if showStop {
			stopLabel := panelTextFor(spec.locale, "threadPanelCollabStop", nil)
			flag := state.stopHoldFlag(spec.entry.Key)
			confirmed := fieldBool(flag)
			btn := holdbutton.Button(confirmed, stopLabel+": "+title, holdbutton.Options{
				Icon: icons.Square,
				Style: button.Style{
					Variant:  button.Danger,
					Size:     button.Compact,
					IconOnly: true,
				},
				OnConfirm: func() {
					confirmed.Set(false)
					*flag = false
					state.hoverScope.Close()
					if o.OnStop != nil {
						o.OnStop(id)
					}
				},
			}).Key("stop").Tooltip(stopLabel)
			btn.IgnoreInput(func() bool { return !reveal() })
			actionBtns = append(actionBtns, btn)
		}
	})

	wireCollabRowActionFocus(row, actions, actionBtns)
}

func wireCollabRowActionFocus(row, actions ui.Element, buttons []ui.Element) {
	if len(buttons) == 0 {
		return
	}
	first := buttons[0]
	if first.Valid() {
		row.OnShortcut(0, ui.KeyTab, func() {
			first.Focus(ui.FocusOptions{FocusVisible: true})
		})
	}
	for i, btn := range buttons {
		if !btn.Valid() {
			continue
		}
		if i == 0 {
			btn.OnShortcut(ui.Shift, ui.KeyTab, func() {
				row.Focus(ui.FocusOptions{FocusVisible: true})
			})
		} else {
			prev := buttons[i-1]
			btn.OnShortcut(ui.Shift, ui.KeyTab, func() {
				prev.Focus(ui.FocusOptions{FocusVisible: true})
			})
		}
		if i+1 < len(buttons) {
			next := buttons[i+1]
			btn.OnShortcut(0, ui.KeyTab, func() {
				next.Focus(ui.FocusOptions{FocusVisible: true})
			})
		}
	}
}

func renderCollabLeadingSlot(state *CollaborationState, locale string, kind collabLeadingKind, open *bool, changed func()) {
	c := ui.Current()
	tokens := theme.TokensOf()
	switch kind {
	case collabLeadingNone:
		return
	case collabLeadingSpacer:
		ui.Box().Key("leading-spacer").Style(s.Width(collabLeadingSlotWidth), s.Height(collabRowHeight), s.NoShrink(true)).AccessHidden(true)
	case collabLeadingDisclosure:
		arrow := ui.Box().Key("disclosure").Style(s.Width(collabLeadingSlotWidth), s.Height(collabRowHeight), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true)
		if open != nil {
			tipKey := "threadPanelCollabExpand"
			glyph := icons.ChevronRight()
			if panelRTL(c) {
				glyph = icons.ChevronLeft()
			}
			if *open {
				tipKey = "threadPanelCollabCollapse"
				glyph = icons.ChevronDown()
			}
			bindPanelClick(arrow.Style(s.Cursor(s.CursorPointer)).Tooltip(panelTextFor(locale, tipKey, nil)), func() {
				state.hoverScope.Close()
				*open = !*open
				changed()
			}).Children(func() {
				ui.Icon(glyph).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), paintutil.MutedText(tokens))
			})
		}
	}
}

func renderCollabProviderIcon(src *ui.SVG, hovered ui.Reader[bool], selected, muted bool) {
	ink := theme.Color(func(t *theme.Tokens) s.Color {
		switch {
		case selected || hovered.Get():
			return t.Text.Primary
		case muted:
			return t.Text.Muted
		default:
			return t.Text.Secondary
		}
	})
	ui.Icon(src).Key("provider-icon").
		Style(s.Width(collabProviderIconSize), s.Height(collabProviderIconSize), s.NoShrink(true), s.TextColor(ink)).AccessHidden(true)
}

func collabFallbackIcon(rel CollabRelation, runtime status.SessionRuntimeKind) *ui.SVG {
	if rel == CollabRelationSubagent {
		return icons.Bot()
	}
	switch runtime {
	case status.RuntimeCLI:
		return icons.Terminal()
	case status.RuntimeExec:
		return icons.Cpu()
	default:
		return icons.Sparkles()
	}
}

func renderCollabMicroPill(key, text, tooltip string, tabular bool, toneFn func(*theme.Tokens) theme.Tone) {
	tokens := theme.TokensOf()
	opts := tag.Options{
		Tone: func() tag.Tone { return tag.Neutral },
		Size: tag.Micro,
	}
	if toneFn != nil {
		opts.Color = func() s.Color {
			tok := tokens.Get()
			tone := toneFn(tok)
			if tone != tok.Status.Neutral && tone.Mark.A != 0 {
				return tone.Mark
			}
			return s.Color{}
		}
	}
	pill := tag.Tag(text, opts).Key(key).Style(s.MinHeight(collabMicroPillHeight), s.Padding(0, theme.SpaceMicro), paintutil.ControlRadius(tokens))
	if tabular {
		pill.Style(s.FontFeatures("tnum"))
	}
	if tooltip != "" {
		pill.Tooltip(tooltip)
	}
}

func collabRowOverlayBg(tok theme.Tokens, selected, hovered, pressed bool) s.Color {
	if tok.Traits.FlatRestingSurfaces {
		switch {
		case selected && pressed:
			return tok.Selection.SurfacePressed
		case selected && hovered:
			return tok.Selection.SurfaceHover
		case selected:
			return tok.Selection.Surface
		default:
			return tok.Surface.Canvas
		}
	}
	switch {
	case selected && pressed:
		return tok.Selection.SurfacePressed
	case selected && hovered:
		return tok.Selection.SurfaceHover
	case selected:
		return tok.Selection.Surface
	case pressed:
		return tok.Surface.Pressed
	case hovered:
		return tok.Surface.Hover
	default:
		return tok.Surface.Canvas
	}
}

func collabRelationLabel(locale string, rel CollabRelation) string {
	switch rel {
	case CollabRelationParent:
		return panelTextFor(locale, "threadPanelCollabRelationParent", nil)
	case CollabRelationCurrent:
		return panelTextFor(locale, "threadPanelCollabRelationCurrent", nil)
	case CollabRelationSibling:
		return panelTextFor(locale, "threadPanelCollabRelationSibling", nil)
	case CollabRelationChildSession:
		return panelTextFor(locale, "threadPanelCollabRelationChildSession", nil)
	case CollabRelationSubagent:
		return panelTextFor(locale, "threadPanelCollabRelationSubagent", nil)
	default:
		return ""
	}
}

// collabRelationTag returns a localized relation label for row accessibility
// descriptions where the section heading does not already imply the row's kind.
func collabRelationTag(locale string, entry threadcore.CollabEntry, section collabRowSection, mixedLayer3 bool) string {
	switch section {
	case collabSecContext:
		return collabRelationLabel(locale, CollabRelation(entry.Relation))
	case collabSecChildLayer3:
		if !mixedLayer3 {
			return ""
		}
		return collabRelationLabel(locale, CollabRelation(entry.Relation))
	case collabSecCompleted:
		return collabRelationLabel(locale, CollabRelation(entry.Relation))
	}
	return ""
}

func collabOriginLabel(locale string, origin CollabOrigin) string {
	switch origin {
	case CollabOriginFork:
		return panelTextFor(locale, "threadPanelCollabOriginFork", nil)
	case CollabOriginCrossModelFork:
		return panelTextFor(locale, "threadPanelCollabOriginCrossModelFork", nil)
	default:
		return ""
	}
}

func collabDeliveryModeLabel(locale string, mode CollabDeliveryMode) string {
	if mode == CollabDeliveryImmediate {
		return panelTextFor(locale, "threadPanelCollabDeliveryImmediate", nil)
	}
	return panelTextFor(locale, "threadPanelCollabDeliveryQueued", nil)
}

func formatCollabSubscriptionSummary(locale string, rel CollabRelation, sub CollabSubscription, delivery CollabDeliveryMode, allowUnclassified bool) string {
	var effectiveSub CollabSubscription
	switch rel {
	case CollabRelationSibling, CollabRelationChildSession, CollabRelationSubagent:
		effectiveSub = effectiveCollabSubscription(rel, sub)
	case "":
		if !allowUnclassified || (sub == "" && delivery == "") {
			return ""
		}
		if sub == CollabSubscriptionUnwatched {
			effectiveSub = CollabSubscriptionUnwatched
		} else {
			effectiveSub = CollabSubscriptionSubscribed
		}
	default:
		return ""
	}
	if effectiveSub == CollabSubscriptionSubscribed {
		mode := effectiveCollabDeliveryMode(rel, delivery)
		return panelTextFor(locale, "threadPanelCollabSubSubscribed", nil) + " · " + collabDeliveryModeLabel(locale, mode)
	}
	return panelTextFor(locale, "threadPanelCollabSubUnwatched", nil)
}

func collabSubscriptionSummary(locale string, entry threadcore.CollabEntry) string {
	return formatCollabSubscriptionSummary(locale, CollabRelation(entry.Relation), CollabSubscription(entry.Subscription), CollabDeliveryMode(entry.Meta.DeliveryMode), false)
}

func buildCollabDescription(statusText, relation, origin, sub, runtimeText, worktree, elapsed, moreText string) string {
	return threadcore.JoinMiddleDot(statusText, relation, origin, sub, runtimeText, worktree, elapsed, moreText)
}
