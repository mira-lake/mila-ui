package gallery

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/shortcut"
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
	pointerInTree   *ui.Signal[bool]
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
	st.pointerInTree = ui.NewSignal(false)
	st.initialized = true
}

func (st *navSettingsPreviewState) clearTransient() {
	if !st.initialized {
		return
	}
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
		if f := st.focusedTopic.Peek(); f != navTopicOverview {
			st.activeTopic.Set(f)
			st.lensGroup.Set(f.groupKey())
		}
	}
}

func (st *navSettingsPreviewState) focusRow(topic navSettingsTopic, in bool) {
	st.init()
	if in {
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
		if h := st.hoveredTopic.Peek(); h != navTopicOverview {
			st.activeTopic.Set(h)
			st.lensGroup.Set(h.groupKey())
		}
	}
}

func (st *navSettingsPreviewState) editRow(topic navSettingsTopic) {
	st.init()
	st.activeTopic.Set(topic)
	st.lensGroup.Set(topic.groupKey())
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
	if d.JumpSimulated.Get() || d.WorktreePeekSimulated.Get() {
		return false
	}
	live := d.SettingsUI.liveSpotlightTopic()
	return live == navTopicJumpEnabled || live == navTopicJumpModifier
}

func (d *navWorkbenchDemo) extraPeekPreviewActive() bool {
	if d.JumpSimulated.Get() || d.WorktreePeekSimulated.Get() {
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
		d.SettingsUI.hoverRow(topic, in)
	})
	row.OnPointerMove(func(float32, float32) {
		if d.SettingsUI.activeTopic.Peek() != topic || d.SettingsUI.hoveredTopic.Peek() != topic {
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
		for _, f := range *d.HoverFields.Get() {
			if f.visible {
				enabled++
			}
		}
		badge := galleryText(locale, "projectNavSettingsStateFieldsCount", map[string]any{"count": enabled})
		tone := tag.Processing
		cue := navSettingsCopy(locale, "CueHoverFields")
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

func navSettingsLensOptions(locale string) []segmented.SegmentOption {
	return []segmented.SegmentOption{
		{ID: "hierarchy", Label: navSettingsCopy(locale, "LensHierarchy")},
		{ID: "badges", Label: navSettingsCopy(locale, "LensBadges")},
		{ID: "dots", Label: navSettingsCopy(locale, "LensDots")},
		{ID: "hover", Label: navSettingsCopy(locale, "LensHover")},
		{ID: "spotlight", Label: navSettingsCopy(locale, "LensSpotlight")},
	}
}

func renderNavSettingsLensBar(d *navWorkbenchDemo, locale string) {
	segmented.Segmented(d.SettingsUI.lensGroup, navSettingsLensOptions(locale), segmented.Options{
		Label: prop.Str(navSettingsCopy(locale, "LensLabel")),
		Size:  button.Small,
		Block: true,
		OnChange: func(id string) {
			d.SettingsUI.selectLens(id)
		},
	}).Key("preview-lens-bar")
}

func renderNavSettingsSpecimenBody(d *navWorkbenchDemo, locale string, maxH float32) {
	card := ui.Column().Key("specimen-card").Style(
		style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true),
		style.Padding(8, 10), style.Gap(6),
		theme.Style(func(tok *theme.Tokens) style.Attr {
			return style.Of(
				style.Radius(tok.Radius.Control),
				style.Background(tok.Surface.Inset),
				style.BorderWidth(theme.BorderWidthBase),
				style.BorderColor(tok.Border.Hairline),
			)
		}),
	)
	if maxH > 0 {
		card.Style(style.Height(maxH))
	}
	card.Children(func() {
		renderNavSettingsLensBar(d, locale)
		ui.ScrollView().Key("specimen-scroll").TrackScroll(d.SettingsUI.specimenScroll).Style(
			style.Width(style.Fill), style.MinWidth(0), style.Grow(1), style.MinHeight(0),
		).Children(func() {
			ui.DynamicOn(d.SettingsUI.lensGroup.Get, func(group string) {
				d.SettingsUI.specimenScroll.ScrollTo(0, 0)
				switch group {
				case "hierarchy":
					renderNavSpecimenHierarchy(d, locale)
				case "badges":
					renderNavSpecimenBadges(d, locale)
				case "hover":
					renderNavSpecimenHoverCard(d, locale)
				case "spotlight":
					renderNavSpecimenSpotlight(d, locale)
				default:
					renderNavSpecimenDots(d)
				}
			})
		})
	})
}

func renderNavSpecimenDots(d *navWorkbenchDemo) {
	renderNavDotSampleGrid(d, false)
}

func renderNavSpecimenHierarchy(d *navWorkbenchDemo, locale string) {
	tokens := theme.TokensOf()
	dotKey := func() uint64 {
		return uint64(d.dotSemantics())<<2 | uint64(d.dotSaturation())
	}
	renderLiveRunningDot := func() {
		ui.DynamicOn(dotKey, func(k uint64) {
			session.StatusDot(func() session.Tone { return session.Running }, session.StatusOptions{
				Unread:      prop.True,
				QueuePaused: prop.True,
				Semantics:   session.DotSemantics(k >> 2),
				Saturation:  session.DotSaturation(k & 3),
			})
		})
	}
	galleryWithReduced(d.Reduced, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
			ui.Show(func() bool { d.Filter.Track(); return d.Prefs.ShowWorktrees() }, func() {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(2)).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Height(26), style.Padding(0, 6), style.Align(style.Center), style.Gap(6)).Children(func() {
						ui.Icon(icons.ChevronDown()).Style(style.Width(12), style.Height(12), style.NoShrink(true), paintutil.MutedText(tokens)).AccessHidden(true)
						ui.Show(func() bool { d.Filter.Track(); return d.Prefs.ShowWorktreeNodes() }, func() {
							ui.Text("desk").Key("specimen-wt-node").Style(
								style.Width(38), style.NoShrink(true), style.SingleLine(true), style.Ellipsis("…"),
								theme.Style(func(t *theme.Tokens) style.Attr {
									return style.Of(style.Font(t.Typography.MonoFont), style.FontSize(t.Typography.Micro), style.TextColor(t.Text.Muted))
								}),
							)
						})
						ui.Icon(icons.GitBranch()).Style(style.Width(12), style.Height(12), style.NoShrink(true), paintutil.MutedText(tokens)).AccessHidden(true)
						ui.Text("feat/session-nav").Style(
							style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"),
							theme.Style(func(t *theme.Tokens) style.Attr {
								return style.Of(style.Font(t.Typography.MonoFont), style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Secondary))
							}),
						)
						session.ShellBadge(1, session.ShellBadgeOptions{Max: 9})
					})
					ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Stretch), style.PaddingStart(12)).Children(func() {
						ui.Box().Key("specimen-guide-line").Style(
							style.Width(1), style.NoShrink(true), style.Margin(0, 10, 0, 0),
							theme.Style(func(t *theme.Tokens) style.Attr {
								d.Filter.Track()
								if !d.Prefs.ShowWorktreeGuides() {
									return style.Background(style.Transparent)
								}
								return style.Background(t.Border.Separator)
							}),
						).AccessHidden(true)
						ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Height(28), style.Align(style.Center), style.Gap(6)).Children(func() {
							ui.Icon(brands.OpenAI()).Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall), style.NoShrink(true), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color {
								return session.UnreadInk(t, d.dotSaturation())
							}))).AccessHidden(true)
							ui.Text(navWorkbenchCopy(locale, "SessRouting")).Style(
								style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"),
								paintutil.CaptionSize(tokens), paintutil.PrimaryText(tokens),
							)
							renderLiveRunningDot()
						})
					})
				})
			}, func() {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(4)).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Height(28), style.Padding(0, 6), style.Align(style.Center), style.Gap(6)).Children(func() {
						ui.Icon(brands.OpenAI()).Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall), style.NoShrink(true), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color {
							return session.UnreadInk(t, d.dotSaturation())
						}))).AccessHidden(true)
						session.WorktreeBadge("feat/session-nav", session.WorktreeOptions{})
						ui.Text(navWorkbenchCopy(locale, "SessRouting")).Style(
							style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"),
							paintutil.CaptionSize(tokens), paintutil.PrimaryText(tokens),
						)
						renderLiveRunningDot()
					})
					ui.Text(navSettingsCopy(locale, "SpecimenFlattenedNote")).Style(
						style.Padding(0, 6), paintutil.MicroSize(tokens), paintutil.TertiaryText(tokens),
					)
				})
			})

			divider.Divider(divider.Options{Hairline: true, Decorative: true})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(6)).Children(func() {
				ui.Text(navSettingsCopy(locale, "SpecimenSortOrder")).Style(style.NoShrink(true), paintutil.MicroSize(tokens), paintutil.MutedText(tokens))
				ui.Text(func() string { return d.currentSortPreviewOrder(locale) }).TooltipTruncated().Style(
					style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"),
					paintutil.MicroSize(tokens), paintutil.SecondaryText(tokens),
				)
			})
		})
	}, style.Width(style.Fill), style.MinWidth(0))
}

func (d *navWorkbenchDemo) currentSortPreviewOrder(locale string) string {
	d.Filter.Track()
	projects, _ := d.Filter.FilterProjects(d.Projects, d.Prefs)
	titles := make([]string, 0, 3)
	for _, p := range projects {
		for _, w := range p.Worktrees {
			for _, s := range w.Sessions {
				titles = append(titles, s.Title)
				if len(titles) == 3 {
					return strings.Join(titles, " → ")
				}
			}
		}
		for _, s := range p.Sessions {
			titles = append(titles, s.Title)
			if len(titles) == 3 {
				return strings.Join(titles, " → ")
			}
		}
	}
	if len(titles) == 0 {
		return navWorkbenchCopy(locale, "SortRecent")
	}
	return strings.Join(titles, " → ")
}

func renderNavSpecimenBadges(d *navWorkbenchDemo, locale string) {
	tokens := theme.TokensOf()
	liveTint := func() theme.Tint {
		return d.BadgeTintEdit.PreviewTint(d.BadgeTint.Get())
	}
	showWorkers := func() bool {
		d.Filter.Track()
		return d.Prefs.ShowWorkerBadges()
	}
	dotKey := func() uint64 {
		return uint64(d.dotSemantics())<<2 | uint64(d.dotSaturation())
	}
	renderSampleRow := func(labelKey string, hovered bool) {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
			ui.Text(navSettingsCopy(locale, labelKey)).Style(style.NoShrink(true), paintutil.MicroSize(tokens), paintutil.MutedText(tokens))
			ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(6)).Children(func() {
				ui.Show(func() bool {
					mode := d.runtimeTagMode()
					if mode == sidebar.RuntimeTagHidden {
						return false
					}
					return mode == sidebar.RuntimeTagAlways || hovered
				}, func() {
					session.RuntimeTag(func() session.RuntimeKind { return session.RuntimeAgent }, session.RuntimeOptions{
						Tint: liveTint,
					})
				})
				ui.Show(showWorkers, func() {
					session.WorkerBadge(3, session.WorkerBadgeOptions{
						Tone: func() session.WorkerBadgeTone { return session.WorkerActive },
						Max:  9,
						Tint: liveTint,
					})
				})
				ui.DynamicOn(dotKey, func(k uint64) {
					session.StatusDot(func() session.Tone { return session.Running }, session.StatusOptions{
						Unread:           prop.True,
						QueuePaused:      prop.True,
						ReservePauseSlot: true,
						Semantics:        session.DotSemantics(k >> 2),
						Saturation:       session.DotSaturation(k & 3),
					})
				})
			})
		})
	}
	galleryWithReduced(d.Reduced, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8)).Children(func() {
			renderSampleRow("SpecimenResting", false)
			renderSampleRow("SpecimenHovered", true)
			divider.Divider(divider.Options{Hairline: true, Decorative: true})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				ui.Text(navSettingsCopy(locale, "SpecimenWorktreeRollup")).Style(style.NoShrink(true), paintutil.MicroSize(tokens), paintutil.MutedText(tokens))
				ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(6)).Children(func() {
					session.ShellBadge(1, session.ShellBadgeOptions{Max: 9})
					ui.Show(showWorkers, func() {
						session.WorkerBadge(3, session.WorkerBadgeOptions{
							Tone: func() session.WorkerBadgeTone { return session.WorkerActive },
							Max:  9,
							Tint: liveTint,
						})
					})
					session.RunningBadge(1, session.RunningBadgeOptions{
						Max:  9,
						Tint: liveTint,
					})
				})
			})
		})
	}, style.Width(style.Fill), style.MinWidth(0))
}

func (d *navWorkbenchDemo) hoverSpecimenData(locale string) (sidebar.WorkspaceSession, string, *navWorkbenchSessionMeta) {
	for pi := range d.Projects {
		p := &d.Projects[pi]
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			for si := range w.Sessions {
				if w.Sessions[si].ID == "wb-sess-routing" && !w.Sessions[si].Exiting {
					return w.Sessions[si], w.Branch, d.ensureSessionMeta(w.Sessions[si], w)
				}
			}
		}
	}
	for pi := range d.Projects {
		p := &d.Projects[pi]
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			for si := range w.Sessions {
				if !w.Sessions[si].Exiting {
					return w.Sessions[si], w.Branch, d.ensureSessionMeta(w.Sessions[si], w)
				}
			}
		}
		for si := range p.Sessions {
			if !p.Sessions[si].Exiting {
				return p.Sessions[si], "", d.ensureSessionMeta(p.Sessions[si], nil)
			}
		}
	}
	fallback := sidebar.WorkspaceSession{
		ID: "wb-sess-routing", Title: navWorkbenchCopy(locale, "SessRouting"),
		ProviderIcon: brands.OpenAI(), Runtime: session.RuntimeAgent, ActiveWorkers: 3,
		Status: sidebar.SessionStatus{Tone: session.Running, Unread: true, QueuePaused: true},
	}
	return fallback, "feat/session-nav", initialWorkbenchSessionMeta(locale)["wb-sess-routing"]
}

func renderNavSpecimenHoverCard(d *navWorkbenchDemo, locale string) {
	tokens := theme.TokensOf()
	galleryWithReduced(d.Reduced, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(6)).Children(func() {
				timing := func() string {
					if d.hoverDisabled() {
						return navSettingsCopy(locale, "SpecimenHoverDisabled")
					}
					warm := navHoverCopy(locale, "WarmCalm")
					if d.HoverWarmMode.Get() == "instant" {
						warm = navHoverCopy(locale, "WarmInstant")
					}
					return galleryText(locale, "projectNavSettingsSpecimenHoverTiming", map[string]any{"warm": warm})
				}
				ui.Text(timing).Style(paintutil.MicroSize(tokens), paintutil.TertiaryText(tokens), style.SingleLine(true), style.Ellipsis("…"))
			})
			type hoverSnap struct {
				fields     navFieldSet
				semantics  session.DotSemantics
				saturation session.DotSaturation
				disabled   bool
			}
			ui.Column().Key("specimen-hover-card-frame").Disabled(d.hoverDisabled).Style(
				style.Width(style.Fill), style.MinWidth(0), style.Padding(10, 12),
				theme.Style(func(t *theme.Tokens) style.Attr {
					bg := t.Surface.Base
					if t.Mode == theme.AppearanceBlack {
						bg = t.Surface.Canvas
					}
					return style.Of(
						style.Background(bg),
						style.Radius(t.Radius.Control),
						style.BorderWidth(theme.BorderWidthBase),
						style.BorderColor(t.Border.Subtle),
					)
				}),
			).Children(func() {
				ui.DynamicOn(func() hoverSnap {
					return hoverSnap{
						fields:     *d.HoverFields.Get(),
						semantics:  d.dotSemantics(),
						saturation: d.dotSaturation(),
						disabled:   d.hoverDisabled(),
					}
				}, func(snap hoverSnap) {
					sess, branch, meta := d.hoverSpecimenData(locale)
					dot := sess.Status
					dot.Semantics = snap.semantics
					dot.Saturation = snap.saturation
					sidebar.SessionHoverCardContent(sidebar.SessionHoverCardOptions{
						ID:             "preview-" + sess.ID,
						Title:          prop.Str(sess.Title),
						Program:        prop.Str(meta.Program),
						ProgramIcon:    func() *ui.SVG { return sess.ProviderIcon },
						Runtime:        func() session.RuntimeKind { return sess.Runtime },
						Status:         func() sidebar.SessionStatus { return dot },
						WorktreeBranch: prop.Str(branch),
						Fields:         func() []sidebar.SessionHoverField { return buildSessionHoverFields(locale, snap.fields, meta.Values) },
						Workers:        func() []sidebar.SessionHoverWorker { return meta.Workers },
						ActiveWorkers:  func() int { return sess.ActiveWorkers },
						FamilyWorkers:  func() int { return meta.FamilyWorkers },
					})
				})
			})
		})
	}, style.Width(style.Fill), style.MinWidth(0))
}

func renderNavSpecimenSpotlight(d *navWorkbenchDemo, locale string) {
	tokens := theme.TokensOf()
	renderKeyRow := func(key string, parts func() []string, suffix string, actionText string, active, enabled func() bool, stateText func() string) {
		ui.Row().Key(key).Style(
			style.Width(style.Fill), style.MinWidth(0), style.Wrap(true),
			style.Padding(7, 8), style.Gap(8), style.Align(style.Center), style.Justify(style.SpaceBetween),
			theme.Style(func(t *theme.Tokens) style.Attr {
				bg := style.Transparent
				border := t.Border.Hairline
				if active() {
					bg = t.Selection.Surface
					border = t.Selection.Border
				}
				return style.Of(style.Background(bg), style.Radius(t.Radius.Small), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(border))
			}),
		).Children(func() {
			ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(4)).Children(func() {
				ui.DynamicOn(func() string {
					return strings.Join(parts(), "+")
				}, func(joined string) {
					caps := strings.Split(joined, "+")
					for i, capText := range caps {
						if i > 0 {
							ui.Text("+").AccessHidden(true).Style(paintutil.MicroSize(tokens), paintutil.MutedText(tokens))
						}
						shortcut.Kbd(capText, shortcut.KbdOptions{
							Size:    shortcut.CapSmall,
							Pressed: func() bool { return active() && enabled() },
							Muted:   func() bool { return !enabled() },
						})
					}
					if suffix != "" {
						ui.Text("+").AccessHidden(true).Style(paintutil.MicroSize(tokens), paintutil.MutedText(tokens))
						shortcut.Kbd(suffix, shortcut.KbdOptions{
							Size:    shortcut.CapSmall,
							Pressed: func() bool { return active() && enabled() },
							Muted:   func() bool { return !enabled() },
						})
					}
				})
			})
			ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Justify(style.End), style.Gap(6)).Children(func() {
				ui.Text(actionText).TooltipTruncated().Style(
					style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"),
					paintutil.MicroSize(tokens),
					style.TextColor(theme.Color(func(t *theme.Tokens) style.Color {
						if !enabled() {
							return t.Disabled.Text
						}
						return t.Text.Secondary
					})),
				)
				tag.Tag(stateText, tag.Options{
					Size: tag.Micro,
					Pill: true,
					Tone: func() tag.Tone {
						if enabled() {
							return tag.Processing
						}
						return tag.Neutral
					},
				}).Style(style.NoShrink(true))
			})
		})
	}

	jumpFocused := func() bool {
		t := d.SettingsUI.activeTopic.Get()
		return d.JumpSimulated.Get() || t == navTopicJumpEnabled || t == navTopicJumpModifier
	}
	peekFocused := func() bool {
		t := d.SettingsUI.activeTopic.Get()
		return d.WorktreePeekSimulated.Get() || t == navTopicWorktreePeekEnabled || t == navTopicWorktreePeekModifier
	}
	peekEnabled := func() bool { return d.WorktreePeekEnabled.Get() && !d.worktreesHidden() }

	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
		renderKeyRow(
			"specimen-jump",
			d.jumpModifierParts,
			"1–9",
			navSettingsCopy(locale, "SpecimenJumpAction"),
			jumpFocused,
			d.JumpEnabled.Get,
			func() string {
				if d.JumpEnabled.Get() {
					return navSettingsCopy(locale, "StateOn")
				}
				return navSettingsCopy(locale, "StateOff")
			},
		)
		renderKeyRow(
			"specimen-peek",
			d.worktreePeekModifierParts,
			"",
			navSettingsCopy(locale, "SpecimenPeekAction"),
			peekFocused,
			peekEnabled,
			func() string {
				if d.worktreesHidden() {
					return navSettingsCopy(locale, "StateNeedsWorktrees")
				}
				if d.WorktreePeekEnabled.Get() {
					return navSettingsCopy(locale, "StateOn")
				}
				return navSettingsCopy(locale, "StateOff")
			},
		)
	})
}

func renderNavSettingsPreviewPane(d *navWorkbenchDemo, locale string, specimenH float32) {
	tokens := theme.TokensOf()
	ui.Column().Key("live-stage").Style(
		style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0),
		style.Padding(12), style.Gap(8), paintutil.Panel(tokens),
	).Children(func() {
		renderNavSettingsFocusBanner(d, locale)
		renderNavWorkbenchPaneWith(d, navWorkbenchPaneOptions{
			fillWidth:          true,
			flexGrow:           true,
			minHeight:          230,
			extraJumpActive:    d.extraJumpPreviewActive,
			extraPeekActive:    d.extraPeekPreviewActive,
			onTreePointerHover: d.SettingsUI.setPointerInTree,
		})
		ui.Row().Key("spotlight-actions").Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Wrap(true), style.Align(style.Center), style.Gap(6)).Children(func() {
			d.spotlightButtons(locale, true)
		})
		renderNavSettingsSpecimenBody(d, locale, specimenH)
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
				fillWidth:          true,
				height:             treeH,
				extraJumpActive:    d.extraJumpPreviewActive,
				extraPeekActive:    d.extraPeekPreviewActive,
				onTreePointerHover: d.SettingsUI.setPointerInTree,
			})
			ui.Row().Key("spotlight-actions").Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Gap(6)).Children(func() {
				d.spotlightButtons(locale, true)
			})
		})
		ui.Column().Key("narrow-detail-wrap").Hidden(isTree).Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
			renderNavSettingsSpecimenBody(d, locale, 160)
		})
		ui.Show(textDiffers(d.LastEvent, ""), func() {
			ui.Text(d.LastEvent.Get).TooltipTruncated().Style(
				style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"),
				paintutil.MicroSize(tokens), paintutil.TertiaryText(tokens),
			).Role(ui.RoleStatus)
		})
	})
}
