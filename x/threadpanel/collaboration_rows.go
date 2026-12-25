package threadpanel

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/holdbutton"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
)

type collabLeadingKind uint8

const (
	collabLeadingNone collabLeadingKind = iota
	collabLeadingSpacer
	collabLeadingDisclosure
)

type collabRowLookupKey struct {
	section collabRowSection
	key     threadcore.CollabKey
}

type collabRowLive struct {
	entry             threadcore.CollabEntry
	member            CollabMember
	section           collabRowSection
	mixedLayer3       bool
	ownStatus         threadcore.CollabStatusSummary
	bubbledStatus     threadcore.CollabStatusSummary
	hiddenDescendants int
	selected          bool
	emphasizeTitle    bool
	muted             bool
	now               time.Time
	locale            string
	cols              threadcore.CollabColumnMetrics
}

func sameCollabRowLive(a, b *collabRowLive) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.entry == b.entry &&
		a.member == b.member &&
		a.section == b.section &&
		a.mixedLayer3 == b.mixedLayer3 &&
		a.ownStatus == b.ownStatus &&
		a.bubbledStatus == b.bubbledStatus &&
		a.hiddenDescendants == b.hiddenDescendants &&
		a.selected == b.selected &&
		a.emphasizeTitle == b.emphasizeTitle &&
		a.muted == b.muted &&
		a.now.Equal(b.now) &&
		a.locale == b.locale &&
		a.cols == b.cols
}

type collabRowStructKey struct {
	key         threadcore.CollabKey
	id          string
	leadingKind collabLeadingKind
	showOpenTab bool
	showToggle  bool
	showStop    bool
}

type collabRowMountSpec struct {
	rows              *sessionRows
	index             int
	section           collabRowSection
	structKey         collabRowStructKey
	open              *bool
	expanded          *ui.Signal[bool]
	disclosureChanged func()
	locale            string
	readLive          func() collabRowLive
	peekLive          func() collabRowLive
}

func renderCollabRow(state *CollaborationState, spec collabRowMountSpec, o CollaborationOptions) ui.Element {
	locale := spec.locale
	readLive := spec.readLive
	sk := spec.structKey
	id := sk.id
	hasID := id != ""

	readStatus := func() threadcore.CollabStatusSummary {
		lv := readLive()
		if spec.open != nil && spec.expanded != nil && !spec.expanded.Get() {
			return lv.bubbledStatus
		}
		return lv.ownStatus
	}
	readStatusTone := func() session.Tone {
		return session.Tone(readStatus().Tone)
	}
	readCompletedCheck := func() bool {
		lv := readLive()
		return lv.member.Completed && session.Tone(readStatus().Tone) != session.Error
	}
	readStatusText := func() string {
		tone := readStatusTone()
		if readCompletedCheck() {
			return panelTextFor(locale, "threadPanelCollabStatusCompleted", nil)
		}
		return ui.Untrack(func() string { return session.StatusText(tone) })
	}
	readTitle := func() string {
		return collabDisplayTitle(readLive().member)
	}
	readRuntimeKind := func() session.RuntimeKind {
		lv := readLive()
		return effectiveCollabRuntime(CollabRelation(lv.entry.Relation), lv.member.Runtime)
	}
	readElapsed := func() string {
		lv := readLive()
		return formatCollabElapsed(lv.entry, readStatusTone(), lv.now)
	}
	readMoreText := func() string {
		if n := readLive().hiddenDescendants; n > 0 {
			return fmt.Sprintf("(+%d)", n)
		}
		return ""
	}
	readMoreTip := func() string {
		if n := readLive().hiddenDescendants; n > 0 {
			return panelTextFor(locale, "threadPanelCollabMoreDescendants", map[string]any{"count": n})
		}
		return ""
	}
	readDesc := func() string {
		lv := readLive()
		m := lv.member
		relationText := collabRelationTag(locale, lv.entry, lv.section, lv.mixedLayer3)
		originText := collabOriginLabel(locale, m.Origin)
		subSummary := collabSubscriptionSummary(locale, lv.entry)
		runtimeText := session.RuntimeText(effectiveCollabRuntime(CollabRelation(lv.entry.Relation), m.Runtime), "")
		return buildCollabDescription(readStatusText(), relationText, originText, subSummary, runtimeText, m.Worktree, readElapsed(), readMoreText())
	}

	depth := 0
	if spec.section == collabSecChildLayer3 {
		depth = 1
	}
	base := spec.rows.row(spec.index, sk.key.ElementKey(), depth, spec.open, spec.disclosureChanged, spec.expanded)
	startPad := collabRowPadX
	if spec.section == collabSecChildLayer3 {
		startPad = collabLayer3StartPad
	}
	readSelected := func() bool { return readLive().selected }
	row := navrow.StyleNavigationRow(base, 0, readSelected).Style(s.Height(collabRowHeight), s.Padding(0, collabRowPadX), s.PaddingStart(startPad), s.Gap(collabRowGap)).
		Label(readTitle).
		Description(readDesc)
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

	hovered := hoverOf(row)
	row.Children(func() {
		renderCollabRowLeading(state, spec, hovered)
		renderCollabRowTitleAndTags(spec, readTitle, readMoreText, readMoreTip)
		renderCollabRowTrailing(row, state, spec, readTitle, readStatus, readStatusTone, readStatusText, readCompletedCheck, readRuntimeKind, readElapsed, hovered, o)
	})

	hovercard.HoverCard(row, hovercard.Options{
		ID:        sk.key.ElementKey(),
		Scope:     &state.hoverScope,
		Placement: hovercard.StartStart,
		Width:     276,
		OpenDelay: hovercard.SlowOpenDelay,
		WarmDelay: hovercard.SlowWarmDelay,
	}, func() {
		renderCollabMemberHoverCardLive(readLive, readStatus)
	})
	return row
}

func renderCollabRowLeading(state *CollaborationState, spec collabRowMountSpec, hovered ui.Reader[bool]) {
	renderCollabLeadingSlot(state, spec.locale, spec.structKey.leadingKind, spec.open, spec.expanded, spec.disclosureChanged)
	readIcon := func() *ui.SVG {
		lv := spec.readLive()
		if lv.member.ProviderIcon != nil {
			return lv.member.ProviderIcon
		}
		rel := CollabRelation(lv.entry.Relation)
		return collabFallbackIcon(rel, effectiveCollabRuntime(rel, lv.member.Runtime))
	}
	renderCollabProviderIconLive(
		readIcon,
		hovered,
		func() bool { return spec.readLive().selected },
		func() bool { return spec.readLive().muted },
	)
}

func renderCollabRowTitleAndTags(
	spec collabRowMountSpec,
	readTitle, readMoreText, readMoreTip func() string,
) {
	tokens := theme.TokensOf()
	readLive := spec.readLive
	titleColor := theme.Color(func(tok *theme.Tokens) s.Color {
		lv := readLive()
		switch {
		case lv.selected:
			return tok.Selection.Text
		case lv.muted:
			return tok.Text.Secondary
		default:
			return tok.Text.Primary
		}
	})
	isParent := ui.NewMemo(func() bool {
		return CollabRelation(readLive().entry.Relation) == CollabRelationParent
	})
	hasWorktree := ui.NewMemo(func() bool {
		return readLive().member.Worktree != ""
	})
	hasMore := ui.NewMemo(func() bool {
		return readLive().hiddenDescendants > 0
	})

	ui.Row().Key("title-wrap").Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
		ui.Text(readTitle).Key("title").
			Style(
				paintutil.LabelSize(tokens),
				s.Dynamic(func() s.Attr {
					lv := readLive()
					if lv.selected || lv.emphasizeTitle {
						return s.FontWeight(500)
					}
					return s.FontWeight(400)
				}),
				s.TextColor(titleColor),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.MinWidth(0),
				s.Shrink(1),
			)
		ui.Show(isParent.Get, func() {
			renderCollabMicroPill("parent-role", panelTextFor(spec.locale, "threadPanelCollabRelationParent", nil), "", false, nil)
		})
		ui.Show(hasWorktree.Get, func() {
			session.WorktreeBadge(func() string { return readLive().member.Worktree }, session.WorktreeOptions{}).Key("worktree")
		})
		ui.Show(hasMore.Get, func() {
			renderCollabMicroPillLive("more", readMoreText, readMoreTip, true, nil)
		})
	})
}

func renderCollabRowTrailing(
	row ui.Element,
	state *CollaborationState,
	spec collabRowMountSpec,
	readTitle func() string,
	readStatus func() threadcore.CollabStatusSummary,
	readStatusTone func() session.Tone,
	readStatusText func() string,
	readCompletedCheck func() bool,
	readRuntimeKind func() session.RuntimeKind,
	readElapsed func() string,
	hovered ui.Reader[bool],
	o CollaborationOptions,
) {
	tokens := theme.TokensOf()
	readLive := spec.readLive
	peekLive := spec.peekLive
	sk := spec.structKey
	id := sk.id
	hasActions := sk.showOpenTab || sk.showToggle || sk.showStop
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
		runtimeSlotMode := ui.NewMemo(func() int {
			lv := readLive()
			if !lv.cols.ShowRuntimeTags || !lv.cols.HasRuntime {
				return 0
			}
			if effectiveCollabRuntime(CollabRelation(lv.entry.Relation), lv.member.Runtime) != "" {
				return 1
			}
			return 2
		})
		mount.KeyedInt(runtimeSlotMode.Get, func(mode int) {
			switch mode {
			case 1:
				session.RuntimeTag(readRuntimeKind, session.RuntimeOptions{}).Key("runtime").Style(s.MinWidth(collabRuntimeColWidth))
			case 2:
				ui.Box().Key("runtime-spacer").Style(s.Width(collabRuntimeColWidth), s.NoShrink(true)).AccessHidden(true)
			}
		})

		hasElapsedCol := ui.NewMemo(func() bool {
			return readLive().cols.ElapsedWidth > 0
		})
		ui.Show(hasElapsedCol.Get, func() {
			hasElapsed := ui.NewMemo(func() bool { return readElapsed() != "" })
			ui.Row().Key("elapsed-slot").Style(
				s.Width(func() float32 { return readLive().cols.ElapsedWidth }),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Justify(s.End),
			).Children(func() {
				ui.Show(hasElapsed.Get, func() {
					ui.Text(readElapsed).Key("elapsed").
						Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"), s.SingleLine(true), s.NoShrink(true))
				})
			})
		})

		completedMemo := ui.NewMemo(readCompletedCheck)
		ui.Box().Key("status-slot").Style(s.Width(collabTailSlotWidth), s.Height(collabRowHeight), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Show(completedMemo.Get, func() {
				ui.Box().Key("status-completed").Style(s.Width(collabTailSlotWidth), s.Height(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
					Role(ui.RoleStatus).Label(readStatusText).Children(func() {
					ui.Icon(icons.CircleCheck()).Style(s.Width(13), s.Height(13), paintutil.MutedText(tokens)).AccessHidden(true)
				})
			}, func() {
				session.StatusDot(readStatusTone, session.StatusOptions{
					QueuePaused:      func() bool { return readStatus().QueuePaused },
					ReservePauseSlot: true,
				}).Key("status")
			})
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
			return collabRowOverlayBg(*tok, readLive().selected, true, false)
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
		if sk.showOpenTab {
			openLabel := panelTextFor(spec.locale, "threadPanelCollabOpenInTab", nil)
			btn := bindPanelClick(button.IconButton(func() string {
				return openLabel + ": " + readTitle()
			}, icons.SquareArrowOutUpLeft(), button.Style{
				Variant: button.Quiet,
				Size:    button.Compact,
			}).Key("open-tab").Tooltip(openLabel), func() {
				state.hoverScope.Dismiss()
				o.OnOpenInTab(id)
			})
			btn.IgnoreInput(func() bool { return !reveal() })
			actionBtns = append(actionBtns, btn)
		}
		if sk.showToggle {
			subShortLabel := func() string {
				if CollabSubscription(readLive().entry.Subscription) == CollabSubscriptionSubscribed {
					return panelTextFor(spec.locale, "threadPanelCollabUnsubscribe", nil)
				}
				return panelTextFor(spec.locale, "threadPanelCollabSubscribe", nil)
			}
			subIcon := func() *ui.SVG {
				if CollabSubscription(readLive().entry.Subscription) == CollabSubscriptionSubscribed {
					return icons.BellOff()
				}
				return icons.Bell()
			}
			btn := bindPanelClick(button.Button(func() string {
				return subShortLabel() + ": " + readTitle()
			}, button.Options{
				Icon: subIcon,
				Style: button.Style{
					Variant:  button.Quiet,
					Size:     button.Compact,
					IconOnly: true,
				},
			}).Key("toggle-sub").Tooltip(subShortLabel), func() {
				state.hoverScope.Dismiss()
				nextSub := CollabSubscription(peekLive().entry.Subscription) != CollabSubscriptionSubscribed
				o.OnToggleSubscription(id, nextSub)
			})
			btn.IgnoreInput(func() bool { return !reveal() })
			actionBtns = append(actionBtns, btn)
		}
		if sk.showStop {
			stopLabel := panelTextFor(spec.locale, "threadPanelCollabStop", nil)
			flag := state.stopHoldFlag(sk.key)
			confirmed := fieldBool(flag)
			btn := holdbutton.Button(confirmed, func() string {
				return stopLabel + ": " + readTitle()
			}, holdbutton.Options{
				Icon: icons.Square,
				Style: button.Style{
					Variant:  button.Danger,
					Size:     button.Compact,
					IconOnly: true,
				},
				OnConfirm: func() {
					confirmed.Set(false)
					*flag = false
					state.hoverScope.Dismiss()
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
		row.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods == 0 && k.Key == ui.KeyTab && row.Focused() {
				first.Focus(ui.FocusOptions{FocusVisible: true})
				return true
			}
			return false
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

func renderCollabLeadingSlot(state *CollaborationState, locale string, kind collabLeadingKind, open *bool, expanded *ui.Signal[bool], changed func()) {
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
			isOpen := func() bool {
				if expanded != nil {
					return expanded.Get()
				}
				return *open
			}
			bindPanelClick(arrow.Style(s.Cursor(s.CursorPointer)).Tooltip(func() string {
				if isOpen() {
					return panelTextFor(locale, "threadPanelCollabCollapse", nil)
				}
				return panelTextFor(locale, "threadPanelCollabExpand", nil)
			}), func() {
				state.hoverScope.Dismiss()
				*open = !*open
				changed()
			}).Children(func() {
				ui.Icon(func() *ui.SVG {
					if isOpen() {
						return icons.ChevronDown()
					}
					if panelRTL(c) {
						return icons.ChevronLeft()
					}
					return icons.ChevronRight()
				}).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), paintutil.MutedText(tokens))
			})
		}
	}
}

func renderCollabProviderIconLive(readIcon func() *ui.SVG, hovered ui.Reader[bool], readSelected, readMuted func() bool) {
	ink := theme.Color(func(t *theme.Tokens) s.Color {
		switch {
		case readSelected() || hovered.Get():
			return t.Text.Primary
		case readMuted():
			return t.Text.Muted
		default:
			return t.Text.Secondary
		}
	})
	ui.Icon(readIcon).Key("provider-icon").
		Style(s.Width(collabProviderIconSize), s.Height(collabProviderIconSize), s.NoShrink(true), s.TextColor(ink)).AccessHidden(true)
}

func collabFallbackIcon(rel CollabRelation, runtime session.RuntimeKind) *ui.SVG {
	if rel == CollabRelationSubagent {
		return icons.Bot()
	}
	switch runtime {
	case session.RuntimeCLI:
		return icons.Terminal()
	case session.RuntimeExec:
		return icons.Cpu()
	default:
		return icons.Sparkles()
	}
}

func renderCollabMicroPillLive(key string, text, tooltip prop.Text, tabular bool, toneFn func(*theme.Tokens) theme.Tone) {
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
	if tooltip != nil {
		pill.Tooltip(tooltip)
	}
}

func renderCollabMicroPill(key, text, tooltip string, tabular bool, toneFn func(*theme.Tokens) theme.Tone) {
	var tip prop.Text
	if tooltip != "" {
		tip = prop.Str(tooltip)
	}
	renderCollabMicroPillLive(key, prop.Str(text), tip, tabular, toneFn)
}

func collabRowOverlayBg(tok theme.Tokens, selected, hovered, pressed bool) s.Color {
	switch {
	case selected && pressed:
		return tok.Selection.SurfacePressed
	case selected && hovered:
		return tok.Selection.SurfaceHover
	case selected:
		return tok.Selection.Surface
	case pressed:
		return tok.RestingSurface(tok.Surface.Pressed)
	case hovered:
		return tok.RestingSurface(tok.Surface.Hover)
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
