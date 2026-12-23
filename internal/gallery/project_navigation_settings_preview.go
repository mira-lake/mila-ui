package gallery

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

type navSettingsTopic uint8

const (
	navTopicOverview navSettingsTopic = iota
	navTopicShowWorktrees
	navTopicGuides
	navTopicWorktreeNodes
	navTopicSort
	navTopicWorkerBadges
	navTopicRuntimeTag
	navTopicBadgeTint
	navTopicDotSemantics
	navTopicDotSaturation
	navTopicHoverEnabled
	navTopicHoverWarm
	navTopicHoverFields
	navTopicJumpEnabled
	navTopicJumpModifier
	navTopicWorktreePeekEnabled
	navTopicWorktreePeekModifier
)

func (t navSettingsTopic) groupKey() string {
	switch t {
	case navTopicShowWorktrees, navTopicGuides, navTopicWorktreeNodes, navTopicSort:
		return "hierarchy"
	case navTopicWorkerBadges, navTopicRuntimeTag, navTopicBadgeTint:
		return "badges"
	case navTopicDotSemantics, navTopicDotSaturation:
		return "dots"
	case navTopicHoverEnabled, navTopicHoverWarm, navTopicHoverFields:
		return "hover"
	case navTopicJumpEnabled, navTopicJumpModifier, navTopicWorktreePeekEnabled, navTopicWorktreePeekModifier:
		return "spotlight"
	default:
		return "dots"
	}
}

func navDefaultTopicForGroup(group string) navSettingsTopic {
	switch group {
	case "hierarchy":
		return navTopicShowWorktrees
	case "badges":
		return navTopicRuntimeTag
	case "hover":
		return navTopicHoverFields
	case "spotlight":
		return navTopicJumpEnabled
	default:
		return navTopicDotSemantics
	}
}

type navSettingsPreviewState struct {
	settingsScroll  *ui.ScrollState
	specimenScroll  *ui.ScrollState
	narrowPinned    *ui.Signal[bool]
	narrowViewMode  *ui.Signal[string]
	lensGroup       *ui.Signal[string]
	hoveredTopic    *ui.Signal[navSettingsTopic]
	focusedTopic    *ui.Signal[navSettingsTopic]
	activeTopic     *ui.Signal[navSettingsTopic]
	editedSpotlight *ui.Signal[navSettingsTopic]
	editedField     *ui.Signal[string]
	pointerInTree   *ui.Signal[bool]
	lastPoint       ui.Point
	hasPoint        bool
	initialized     bool
}

func (st *navSettingsPreviewState) init() {
	if st.initialized {
		return
	}
	st.settingsScroll = ui.NewScrollState()
	st.specimenScroll = ui.NewScrollState()
	st.narrowPinned = ui.NewSignal(true)
	st.narrowViewMode = ui.NewSignal("tree")
	st.lensGroup = ui.NewSignal("dots")
	st.hoveredTopic = ui.NewSignal(navTopicOverview)
	st.focusedTopic = ui.NewSignal(navTopicOverview)
	st.activeTopic = ui.NewSignal(navTopicOverview)
	st.editedSpotlight = ui.NewSignal(navTopicOverview)
	st.editedField = ui.NewSignal("")
	st.pointerInTree = ui.NewSignal(false)
	st.initialized = true
}

func (st *navSettingsPreviewState) clearTransient() {
	if !st.initialized {
		return
	}
	st.hasPoint = false
	st.editedField.Set("")
	st.hoveredTopic.Set(navTopicOverview)
	st.focusedTopic.Set(navTopicOverview)
	st.editedSpotlight.Set(navTopicOverview)
	st.pointerInTree.Set(false)
}

func (st *navSettingsPreviewState) resetFocus() {
	if !st.initialized {
		return
	}
	st.clearTransient()
	st.activeTopic.Set(navTopicOverview)
	st.lensGroup.Set("dots")
}

func isNavSpotlightTopic(t navSettingsTopic) bool {
	return t == navTopicJumpEnabled || t == navTopicJumpModifier ||
		t == navTopicWorktreePeekEnabled || t == navTopicWorktreePeekModifier
}

func (st *navSettingsPreviewState) hoverRow(topic navSettingsTopic, in bool) {
	st.init()
	if in {
		st.pointerInTree.Set(false)
		st.hoveredTopic.Set(topic)
		st.activeTopic.Set(topic)
		st.lensGroup.Set(topic.groupKey())
		if !isNavSpotlightTopic(topic) {
			st.editedSpotlight.Set(navTopicOverview)
		}
		return
	}
	if st.hoveredTopic.Peek() == topic {
		st.hoveredTopic.Set(navTopicOverview)
		if isNavSpotlightTopic(topic) && st.editedSpotlight.Peek() == topic {
			st.editedSpotlight.Set(navTopicOverview)
		}
		if f := st.focusedTopic.Peek(); f != navTopicOverview && st.activeTopic.Peek() == topic {
			st.activeTopic.Set(f)
			st.lensGroup.Set(f.groupKey())
		}
	}
}

func (st *navSettingsPreviewState) focusRow(topic navSettingsTopic, in bool) {
	st.init()
	if in {
		st.pointerInTree.Set(false)
		st.focusedTopic.Set(topic)
		st.activeTopic.Set(topic)
		st.lensGroup.Set(topic.groupKey())
		if !isNavSpotlightTopic(topic) {
			st.editedSpotlight.Set(navTopicOverview)
		}
		return
	}
	if st.focusedTopic.Peek() == topic {
		st.focusedTopic.Set(navTopicOverview)
		if isNavSpotlightTopic(topic) && st.editedSpotlight.Peek() == topic {
			st.editedSpotlight.Set(navTopicOverview)
		}
		if h := st.hoveredTopic.Peek(); h != navTopicOverview && st.activeTopic.Peek() == topic {
			st.activeTopic.Set(h)
			st.lensGroup.Set(h.groupKey())
		}
	}
}

func (st *navSettingsPreviewState) editRow(topic navSettingsTopic) {
	st.init()
	st.pointerInTree.Set(false)
	st.activeTopic.Set(topic)
	st.lensGroup.Set(topic.groupKey())
	st.editedField.Set("")
	if isNavSpotlightTopic(topic) {
		st.editedSpotlight.Set(topic)
	} else {
		st.editedSpotlight.Set(navTopicOverview)
	}
}

func (st *navSettingsPreviewState) selectLens(group string) {
	st.init()
	st.lensGroup.Set(group)
	if group != "spotlight" {
		st.editedSpotlight.Set(navTopicOverview)
	}
	if st.activeTopic.Peek().groupKey() != group {
		st.activeTopic.Set(navDefaultTopicForGroup(group))
	}
}

// Scroll and modifier updates can retarget a stationary pointer. Only a
// change in window coordinates should take over from keyboard focus.
func (st *navSettingsPreviewState) moved(el ui.Element, x, y float32) bool {
	wx, wy := el.LocalToWindow(x, y)
	p := ui.Point{X: wx, Y: wy}
	if st.hasPoint && st.lastPoint == p {
		return false
	}
	st.lastPoint, st.hasPoint = p, true
	return true
}

func (st *navSettingsPreviewState) bindTreePointer(pane ui.Element) {
	pane.OnHover(func(in bool) {
		if !in {
			st.setPointerInTree(false)
		}
	})
	pane.OnPointerMove(func(x, y float32) {
		if st.moved(pane, x, y) {
			st.setPointerInTree(true)
		}
	})
}

func (st *navSettingsPreviewState) setPointerInTree(in bool) {
	st.init()
	st.pointerInTree.Set(in)
	if in {
		st.editedSpotlight.Set(navTopicOverview)
	}
}

func (st *navSettingsPreviewState) liveSpotlightTopic() navSettingsTopic {
	if !st.initialized || st.pointerInTree.Get() {
		return navTopicOverview
	}
	h := st.hoveredTopic.Get()
	f := st.focusedTopic.Get()
	e := st.editedSpotlight.Get()
	a := st.activeTopic.Get()
	if a != navTopicOverview && (a == h || a == f || a == e) {
		return a
	}
	if h != navTopicOverview {
		return h
	}
	if f != navTopicOverview {
		return f
	}
	return e
}

func (d *navWorkbenchDemo) extraJumpPreviewActive() bool {
	if !d.JumpEnabled.Get() || d.jumpSimulationActive() || d.peekSimulationActive() {
		return false
	}
	live := d.SettingsUI.liveSpotlightTopic()
	return live == navTopicJumpEnabled || live == navTopicJumpModifier
}

func (d *navWorkbenchDemo) extraPeekPreviewActive() bool {
	if !d.peekEnabled() || d.jumpSimulationActive() || d.peekSimulationActive() {
		return false
	}
	live := d.SettingsUI.liveSpotlightTopic()
	return live == navTopicWorktreePeekEnabled || live == navTopicWorktreePeekModifier
}

func (d *navWorkbenchDemo) bindSettingsRowFocus(row ui.Element, topic navSettingsTopic) ui.Element {
	if !row.Valid() {
		return row
	}
	row.OnHover(func(in bool) {
		if !in {
			d.SettingsUI.hoverRow(topic, false)
		}
	})
	row.OnPointerMove(func(x, y float32) {
		if d.SettingsUI.moved(row, x, y) {
			d.SettingsUI.hoverRow(topic, true)
		}
	})
	firstFocus := true
	ui.Watch(row.FocusWithin, func(in, _ bool) {
		if firstFocus {
			firstFocus = false
			if !in {
				return
			}
		}
		d.SettingsUI.focusRow(topic, in)
	})
	return row
}

type navFocusMeta struct {
	title string
	badge string
	cue   string
	tone  tag.Tone
}

func (d *navWorkbenchDemo) focusMeta(locale string, topic navSettingsTopic) navFocusMeta {
	d.Filter.Track()
	onOff := func(on bool) (string, tag.Tone) {
		if on {
			return navSettingsCopy(locale, "StateOn"), tag.Processing
		}
		return navSettingsCopy(locale, "StateOff"), tag.Neutral
	}
	switch topic {
	case navTopicShowWorktrees:
		if d.Prefs.ShowWorktrees() {
			return navFocusMeta{
				title: navSettingsCopy(locale, "ShowWorktreesTitle"),
				badge: navWorkbenchCopy(locale, "SummaryWorktrees"),
				cue:   navSettingsCopy(locale, "CueShowWorktreesOn"),
				tone:  tag.Processing,
			}
		}
		return navFocusMeta{
			title: navSettingsCopy(locale, "ShowWorktreesTitle"),
			badge: navWorkbenchCopy(locale, "SummaryFlattened"),
			cue:   navSettingsCopy(locale, "CueShowWorktreesOff"),
			tone:  tag.Neutral,
		}
	case navTopicGuides:
		if !d.Prefs.ShowWorktrees() {
			return navFocusMeta{
				title: navSettingsCopy(locale, "GuidesTitle"),
				badge: navSettingsCopy(locale, "StateNeedsWorktrees"),
				cue:   navSettingsCopy(locale, "CueShowWorktreesOff"),
				tone:  tag.Neutral,
			}
		}
		b, tone := onOff(d.Prefs.ShowWorktreeGuides())
		cue := navSettingsCopy(locale, "CueGuidesOff")
		if d.Prefs.ShowWorktreeGuides() {
			cue = navSettingsCopy(locale, "CueGuidesOn")
		}
		return navFocusMeta{title: navSettingsCopy(locale, "GuidesTitle"), badge: b, cue: cue, tone: tone}
	case navTopicWorktreeNodes:
		if !d.Prefs.ShowWorktrees() {
			return navFocusMeta{
				title: navSettingsCopy(locale, "WorktreeNodesTitle"),
				badge: navSettingsCopy(locale, "StateNeedsWorktrees"),
				cue:   navSettingsCopy(locale, "CueShowWorktreesOff"),
				tone:  tag.Neutral,
			}
		}
		b, tone := onOff(d.Prefs.ShowWorktreeNodes())
		cue := navSettingsCopy(locale, "CueNodesOff")
		if d.Prefs.ShowWorktreeNodes() {
			cue = navSettingsCopy(locale, "CueNodesOn")
		}
		return navFocusMeta{title: navSettingsCopy(locale, "WorktreeNodesTitle"), badge: b, cue: cue, tone: tone}
	case navTopicSort:
		modeLabel := navWorkbenchCopy(locale, "SortRecent")
		switch d.Prefs.EffectiveSort() {
		case sidebar.WorkspaceSortName:
			modeLabel = navWorkbenchCopy(locale, "SortName")
		case sidebar.WorkspaceSortStatus:
			modeLabel = navWorkbenchCopy(locale, "SortStatus")
		}
		return navFocusMeta{
			title: navSettingsCopy(locale, "SortTitle"),
			badge: modeLabel,
			cue:   galleryText(locale, "projectNavSettingsCueSort", map[string]any{"mode": modeLabel}),
			tone:  tag.Processing,
		}
	case navTopicWorkerBadges:
		b, tone := onOff(d.Prefs.ShowWorkerBadges())
		cue := navSettingsCopy(locale, "CueWorkerBadgesOff")
		if d.Prefs.ShowWorkerBadges() {
			cue = navSettingsCopy(locale, "CueWorkerBadgesOn")
		}
		return navFocusMeta{title: navSettingsCopy(locale, "WorkerBadgesTitle"), badge: b, cue: cue, tone: tone}
	case navTopicRuntimeTag:
		switch d.runtimeTagMode() {
		case sidebar.RuntimeTagAlways:
			return navFocusMeta{
				title: navSettingsCopy(locale, "RuntimeTagTitle"),
				badge: navSettingsCopy(locale, "RuntimeAlways"),
				cue:   navSettingsCopy(locale, "CueRuntimeAlways"),
				tone:  tag.Processing,
			}
		case sidebar.RuntimeTagHidden:
			return navFocusMeta{
				title: navSettingsCopy(locale, "RuntimeTagTitle"),
				badge: navSettingsCopy(locale, "RuntimeHidden"),
				cue:   navSettingsCopy(locale, "CueRuntimeHidden"),
				tone:  tag.Neutral,
			}
		default:
			return navFocusMeta{
				title: navSettingsCopy(locale, "RuntimeTagTitle"),
				badge: navSettingsCopy(locale, "RuntimeHover"),
				cue:   navSettingsCopy(locale, "CueRuntimeHover"),
				tone:  tag.Processing,
			}
		}
	case navTopicBadgeTint:
		tint := d.BadgeTintEdit.PreviewTint(d.BadgeTint.Get())
		pct := int(math.Round(float64(tint.Percent(theme.DefaultTintAmount))))
		badgeText := fmt.Sprintf("%d%%", pct)
		if !tint.IsSet() {
			badgeText = galleryText(locale, "projectNavSettingsStateFollowGlobal", map[string]any{"pct": pct})
		}
		return navFocusMeta{
			title: navSettingsCopy(locale, "BadgeTintTitle"),
			badge: badgeText,
			cue:   navSettingsCopy(locale, "CueBadgeTint"),
			tone:  tag.Processing,
		}
	case navTopicDotSemantics:
		if d.dotSemantics() == session.DotMinimal {
			return navFocusMeta{
				title: navSettingsCopy(locale, "DotSemanticsTitle"),
				badge: navWorkbenchCopy(locale, "DotSemMinimal"),
				cue:   navSettingsCopy(locale, "CueDotSemanticsMinimal"),
				tone:  tag.Processing,
			}
		}
		return navFocusMeta{
			title: navSettingsCopy(locale, "DotSemanticsTitle"),
			badge: navWorkbenchCopy(locale, "DotSemFull"),
			cue:   navSettingsCopy(locale, "CueDotSemanticsFull"),
			tone:  tag.Processing,
		}
	case navTopicDotSaturation:
		modeLabel := navWorkbenchCopy(locale, "DotSatStandard")
		switch d.dotSaturation() {
		case session.DotSoft:
			modeLabel = navWorkbenchCopy(locale, "DotSatSoft")
		case session.DotMonochrome:
			modeLabel = navWorkbenchCopy(locale, "DotSatMono")
		}
		return navFocusMeta{
			title: navSettingsCopy(locale, "DotSaturationTitle"),
			badge: modeLabel,
			cue:   galleryText(locale, "projectNavSettingsCueDotSaturation", map[string]any{"mode": modeLabel}),
			tone:  tag.Processing,
		}
	case navTopicHoverEnabled:
		b, tone := onOff(d.Prefs.HoverEnabled())
		cue := navSettingsCopy(locale, "CueHoverEnabledOff")
		if d.Prefs.HoverEnabled() {
			cue = navSettingsCopy(locale, "CueHoverEnabledOn")
		}
		return navFocusMeta{title: navSettingsCopy(locale, "HoverEnabledTitle"), badge: b, cue: cue, tone: tone}
	case navTopicHoverWarm:
		if !d.Prefs.HoverEnabled() {
			return navFocusMeta{
				title: navHoverCopy(locale, "WarmLabel"),
				badge: navSettingsCopy(locale, "StateOff"),
				cue:   navSettingsCopy(locale, "CueHoverEnabledOff"),
				tone:  tag.Neutral,
			}
		}
		modeLabel := navHoverCopy(locale, "WarmCalm")
		if d.HoverWarmMode.Get() == "instant" {
			modeLabel = navHoverCopy(locale, "WarmInstant")
		}
		return navFocusMeta{
			title: navHoverCopy(locale, "WarmLabel"),
			badge: modeLabel,
			cue:   galleryText(locale, "projectNavSettingsCueHoverWarm", map[string]any{"mode": modeLabel}),
			tone:  tag.Processing,
		}
	case navTopicHoverFields:
		enabled := 0
		cue := navSettingsCopy(locale, "CueHoverFields")
		// The edited row can be below the fold in the full card.
		edited := d.SettingsUI.editedField.Get()
		for _, f := range *d.HoverFields.Get() {
			if f.visible {
				enabled++
			}
			if f.id == edited {
				label := navHoverCopy(locale, "Field_"+f.id)
				value, _ := onOff(f.visible)
				if _, _, meta := d.hoverSpecimenData(); f.visible && meta != nil && meta.Values[f.id] != "" {
					value = meta.Values[f.id]
				}
				cue = label + " · " + value
			}
		}
		badge := galleryText(locale, "projectNavSettingsStateFieldsCount", map[string]any{"count": enabled})
		tone := tag.Processing
		if !d.Prefs.HoverEnabled() {
			badge = navSettingsCopy(locale, "StateOff")
			tone = tag.Neutral
			cue = navSettingsCopy(locale, "CueHoverEnabledOff")
		}
		return navFocusMeta{
			title: navHoverCopy(locale, "FieldOrderTitle"),
			badge: badge,
			cue:   cue,
			tone:  tone,
		}
	case navTopicJumpEnabled, navTopicJumpModifier:
		mod := d.jumpModifierLabel()
		title := navSettingsCopy(locale, "JumpTitle")
		if topic == navTopicJumpModifier {
			title = navSettingsCopy(locale, "JumpModTitle")
		}
		if !d.JumpEnabled.Get() {
			return navFocusMeta{
				title: title,
				badge: navSettingsCopy(locale, "StateOff"),
				cue:   galleryText(locale, "projectNavSettingsCueJumpOff", map[string]any{"mod": mod}),
				tone:  tag.Neutral,
			}
		}
		return navFocusMeta{
			title: title,
			badge: mod + "+1–9",
			cue:   galleryText(locale, "projectNavSettingsCueJump", map[string]any{"mod": mod}),
			tone:  tag.Processing,
		}
	case navTopicWorktreePeekEnabled, navTopicWorktreePeekModifier:
		mod := d.worktreePeekModifierLabel()
		title := navSettingsCopy(locale, "WorktreePeekTitle")
		if topic == navTopicWorktreePeekModifier {
			title = navSettingsCopy(locale, "WorktreePeekModTitle")
		}
		if !d.Prefs.ShowWorktrees() {
			return navFocusMeta{
				title: title,
				badge: navSettingsCopy(locale, "StateNeedsWorktrees"),
				cue:   navSettingsCopy(locale, "CueShowWorktreesOff"),
				tone:  tag.Neutral,
			}
		}
		if !d.WorktreePeekEnabled.Get() {
			return navFocusMeta{
				title: title,
				badge: navSettingsCopy(locale, "StateOff"),
				cue:   galleryText(locale, "projectNavSettingsCuePeekOff", map[string]any{"mod": mod}),
				tone:  tag.Neutral,
			}
		}
		return navFocusMeta{
			title: title,
			badge: mod,
			cue:   galleryText(locale, "projectNavSettingsCuePeek", map[string]any{"mod": mod}),
			tone:  tag.Processing,
		}
	default:
		return navFocusMeta{
			title: navSettingsCopy(locale, "LiveStageTitle"),
			badge: navWorkbenchCopy(locale, "DotSemFull"),
			cue:   navSettingsCopy(locale, "CueOverview"),
			tone:  tag.Neutral,
		}
	}
}

func renderNavSettingsFocusBanner(d *navWorkbenchDemo, locale string) {
	meta := ui.NewMemo(func() navFocusMeta {
		return d.focusMeta(locale, d.SettingsUI.activeTopic.Get())
	})
	tokens := theme.TokensOf()
	ui.Column().Key("focus-banner").Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Gap(4)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
			title := func() string { return meta.Get().title }
			ui.Text(title).Key("focus-title").TooltipTruncated().Style(
				style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"),
				navCaption(), style.FontWeight(600), paintutil.PrimaryText(tokens),
			)
			ui.Show(func() bool { return d.SettingsUI.activeTopic.Get() != navTopicOverview }, func() {
				tag.Tag(func() string { return meta.Get().badge }, tag.Options{
					Size: tag.Micro,
					Pill: true,
					Tone: func() tag.Tone { return meta.Get().tone },
				}).Key("focus-badge").Style(style.NoShrink(true), style.MaxWidth(156))
			})
		})
		cue := func() string { return meta.Get().cue }
		ui.Text(cue).Key("focus-cue").TooltipTruncated().Style(
			style.Width(style.Fill), style.MinWidth(0), style.MaxLines(2), style.LineHeight(1.38),
			paintutil.MicroSize(tokens), paintutil.TertiaryText(tokens),
		)
	})
}

func renderNavSettingsPreviewPane(d *navWorkbenchDemo, locale string, stageHeight func() float32) {
	// Reserve room for the tree, a two-line hint and wrapping actions.
	specimenH := func() float32 { return max(136, min(196, stageHeight()-320)) }
	tokens := theme.TokensOf()
	ui.Column().Key("live-stage").Style(
		style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0),
		style.Padding(12), style.Gap(8), paintutil.Panel(tokens),
	).Children(func() {
		renderNavSettingsFocusBanner(d, locale)
		renderNavWorkbenchPaneWith(d, navWorkbenchPaneOptions{
			fillWidth:       true,
			flexGrow:        true,
			minHeight:       110,
			extraJumpActive: d.extraJumpPreviewActive,
			extraPeekActive: d.extraPeekPreviewActive,
			bindTreePointer: d.SettingsUI.bindTreePointer,
		})
		ui.Row().Key("spotlight-actions").Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Wrap(true), style.Align(style.Center), style.Gap(6)).Children(func() {
			d.spotlightButtons(locale, true)
		})
		renderNavSettingsSpecimenBody(d, locale, style.Height(specimenH))
		ui.Show(textDiffers(d.LastEvent, ""), func() {
			ui.Text(d.LastEvent.Get).TooltipTruncated().Style(
				style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.SingleLine(true), style.Ellipsis("…"),
				paintutil.MicroSize(tokens), paintutil.TertiaryText(tokens),
			).Role(ui.RoleStatus)
		})
	})
}

func renderNavSettingsNarrowPreview(d *navWorkbenchDemo, locale string, treeH func() float32) {
	tokens := theme.TokensOf()
	meta := ui.NewMemo(func() navFocusMeta {
		return d.focusMeta(locale, d.SettingsUI.activeTopic.Get())
	})
	isTree := func() bool { return d.SettingsUI.narrowViewMode.Get() != "detail" }
	isDetail := func() bool { return d.SettingsUI.narrowViewMode.Get() == "detail" }
	ui.Column().Key("live-stage").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
		cue := func() string { return meta.Get().cue }
		ui.Text(cue).Key("focus-cue").TooltipTruncated().Style(
			style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"),
			paintutil.MicroSize(tokens), paintutil.TertiaryText(tokens),
		)
		// Keep WorkspaceTree mounted via Hidden so switching narrow preview tabs never remounts it.
		ui.Column().Key("narrow-tree-wrap").Hidden(isDetail).Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
			renderNavWorkbenchPaneWith(d, navWorkbenchPaneOptions{
				fillWidth:       true,
				height:          treeH,
				extraJumpActive: d.extraJumpPreviewActive,
				extraPeekActive: d.extraPeekPreviewActive,
				bindTreePointer: d.SettingsUI.bindTreePointer,
			})
			ui.Row().Key("spotlight-actions").Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Gap(6)).Children(func() {
				d.spotlightButtons(locale, true)
			})
		})
		ui.Column().Key("narrow-detail-wrap").Hidden(isTree).Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
			renderNavSettingsSpecimenBody(d, locale, style.Height(160))
		})
		ui.Show(textDiffers(d.LastEvent, ""), func() {
			ui.Text(d.LastEvent.Get).TooltipTruncated().Style(
				style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"),
				paintutil.MicroSize(tokens), paintutil.TertiaryText(tokens),
			).Role(ui.RoleStatus)
		})
	})
}
