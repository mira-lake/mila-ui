package threadpanel

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

const (
	artifactsListPaneWidth        float32 = 280
	artifactsHeaderHeight         float32 = 36
	artifactsTitleMinWidth        float32 = 80
	artifactsProvenanceLabelWidth float32 = 76
	artifactsVersionPopupWidth    float32 = 228
	artifactsCodeMaxHeight        float32 = 420
	artifactsRowActionsWidth      float32 = 44
	artifactsMediaWellSize        float32 = 44
	artifactsUnsupportedMinHeight float32 = 140
)

type artifactFilterChoice struct {
	kind     ArtifactKind
	key      string
	labelKey string
}

var artifactFilterChoices = []artifactFilterChoice{
	{kind: "", key: "all", labelKey: "threadPanelArtifactsFilterAll"},
	{kind: ArtifactKindDoc, key: "doc", labelKey: "threadPanelArtifactsFilterDocs"},
	{kind: ArtifactKindImage, key: "image", labelKey: "threadPanelArtifactsFilterImages"},
	{kind: ArtifactKindData, key: "data", labelKey: "threadPanelArtifactsFilterData"},
	{kind: ArtifactKindPage, key: "page", labelKey: "threadPanelArtifactsFilterPages"},
}

type artifactCopyKey struct {
	slot       string
	artifactID string
	revisionID string
}

type artifactVersionPickerKey struct {
	artifactID string
}

// ArtifactsPanel renders a reusable desktop session deliverables inspector with
// filtering, multi-version previewing, older-version notices, and provenance
// navigation. Narrow widths (< WideSplitThreshold) drill down from the list
// into the preview pane; wide widths (>= WideSplitThreshold) render a
// side-by-side master-detail split. All state is caller-owned and no filesystem
// or network I/O is performed.
func ArtifactsPanel(c *ui.Context, state *ArtifactsState, data ArtifactsData, o ArtifactsOptions) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	tok := theme.TokensOf(c)
	reduced := motion.Reduced(c, o.ReduceMotion)
	effectiveWidth := o.Width
	if effectiveWidth <= 0 {
		effectiveWidth, _ = c.Size()
	}
	wide := effectiveWidth >= WideSplitThreshold
	if state.ProvenanceOpen == nil {
		open := wide
		state.ProvenanceOpen = &open
	}

	label := o.Label
	if label == "" {
		label = panelText(c, "threadPanelArtifactsTitle", nil)
	}
	currentSession := panelText(c, "threadPanelArtifactsCurrentSession", nil)

	// Narrow detail fast path: avoid sorting or filtering the entire deliverable
	// list when only the selected item and its siblings are rendered.
	if !wide && state.DetailOpen && state.SelectedID != "" {
		if selectedItem, byID, ok := resolveArtifactWithSiblings(data.Items, state.SelectedID); ok {
			root := ui.Column(c).Fill().MinWidth(0).MinHeight(0).Role(ui.RoleRegion).Label(label)
			root.Children(func() {
				ui.Column(c.Key("narrow-preview")).Fill().MinWidth(0).MinHeight(0).Children(func() {
					renderArtifactsPreviewPane(c, state, selectedItem, byID, data.Now, currentSession, false, reduced, o)
				})
			})
			return root
		}
	}

	ordered, byID := prepareArtifacts(data.Items)
	filtered := filterArtifacts(ordered, state.KindFilter, state.Query, currentSession)

	selectedItem, hasSelected := Artifact{}, false
	if state.SelectedID != "" {
		selectedItem, hasSelected = byID[state.SelectedID]
	}
	if !hasSelected {
		state.activePreviewKey = artifactRevisionKey{}
	}

	root := ui.Column(c).Fill().MinWidth(0).MinHeight(0).Role(ui.RoleRegion).Label(label)
	root.Children(func() {
		if wide {
			ui.Row(c.Key("wide-split")).Fill().MinWidth(0).MinHeight(0).Children(func() {
				listCol := ui.Column(c.Key("list-column")).Width(artifactsListPaneWidth).Shrink(0).FillHeight().MinHeight(0)
				applyLeadingPaneDivider(c, tok, listCol).Children(func() {
					renderArtifactsListPane(c, state, filtered, data.Now, currentSession, true, reduced, o)
				})
				ui.Column(c.Key("preview-column")).Grow(1).MinWidth(0).FillHeight().MinHeight(0).Children(func() {
					if hasSelected {
						renderArtifactsPreviewPane(c, state, selectedItem, byID, data.Now, currentSession, true, reduced, o)
					} else {
						renderEmptyPanelState(c, icons.FileText(), panelText(c, "threadPanelArtifactsSelectItem", nil), "")
					}
				})
			})
			return
		}
		ui.Column(c.Key("narrow-list")).Fill().MinWidth(0).MinHeight(0).Children(func() {
			renderArtifactsListPane(c, state, filtered, data.Now, currentSession, false, reduced, o)
		})
	})
	return root
}

func renderArtifactsFilterHeader(c *ui.Context, state *ArtifactsState, reduced bool) {
	tok := theme.TokensOf(c)
	searchLabel := panelText(c, "threadPanelArtifactsSearch", nil)
	ui.Column(c.Key("filter-header")).FillWidth().MinWidth(0).Shrink(0).
		Padding(theme.SpaceTight).Gap(theme.SpaceInline).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seamColor(tok)).Children(func() {
		c.Key("search")
		input.SearchInput(c, &state.Query, input.SearchOptions{
			Label:        searchLabel,
			Placeholder:  searchLabel,
			Size:         button.Small,
			ReduceMotion: reduced,
		})
		ui.Row(c.Key("kind-filters")).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
			for _, choice := range artifactFilterChoices {
				kind := choice.kind
				c.Key(choice.key)
				button.Button(c, panelText(c, choice.labelKey, nil), button.Options{
					Style: button.Style{
						Variant:      button.Quiet,
						Size:         button.Compact,
						Selected:     state.KindFilter == kind,
						ReduceMotion: reduced,
					},
				}).Padding(0, theme.SpaceTight).OnClick(func() {
					state.KindFilter = kind
				})
			}
		})
	})
}

func renderArtifactsListPane(c *ui.Context, state *ArtifactsState, items []Artifact, now time.Time, currentSession string, wide, reduced bool, o ArtifactsOptions) {
	renderArtifactsFilterHeader(c, state, reduced)
	if len(items) == 0 {
		renderEmptyPanelState(c, icons.Files(), panelText(c, "threadPanelArtifactsEmpty", nil), "")
		return
	}

	copyLabel := panelText(c, "threadPanelCopyPath", nil)
	openLabel := panelText(c, "threadPanelOpenInWorkspace", nil)
	updatedLabel := panelText(c, "threadPanelArtifactsUpdated", nil)
	listLabel := panelText(c, "threadPanelArtifactsTitle", nil)
	locale := c.Locale()

	tok := theme.TokensOf(c)
	hasMultiVersion := false
	hasTimestamps := false
	var maxTimeWidth float32
	listItems := make([]list.Item, 0, len(items))
	for _, item := range items {
		latestRev, latestIdx, hasRev := latestRevisionAt(item)
		multi := len(item.Revisions) > 1
		if multi {
			hasMultiVersion = true
		}
		hasTime := hasRev && !latestRev.UpdatedAt.IsZero() && !now.IsZero()
		if hasTime {
			hasTimestamps = true
		}
		relTime := ""
		if hasTime {
			relTime = timer.FormatRelativeTime(latestRev.UpdatedAt, now, locale)
			w, _ := c.MeasureText(0, ui.Span{
				Text:     relTime,
				Font:     tok.Typography.UIFont,
				Size:     tok.Typography.Caption,
				Features: "tnum",
			})
			maxTimeWidth = max(maxTimeWidth, float32(math.Ceil(float64(w)))+4)
		}
		sourceLabel := ""
		if !wide {
			sourceLabel = artifactSourceLabel(item, currentSession)
		}
		verTag := ""
		if multi {
			verTag = versionTag(latestRev.ID, latestIdx)
		}

		itemID := item.ID
		itemTitle := item.Title
		revPath := latestRev.Path
		revTime := latestRev.UpdatedAt

		var trailing func(*ui.Context)
		if !wide && (multi || hasTime) {
			trailing = func(rc *ui.Context) {
				ui.Row(rc).MinWidth(0).Gap(theme.SpaceMicro).AlignItems(ui.Center).Justify(ui.End).Children(func() {
					if multi {
						renderVersionBadge(rc, verTag, reduced)
					}
					if hasTime {
						rc.Key("reltime")
						timer.RelativeTime(rc, timer.RelativeTimeOptions{
							Time:  revTime,
							Now:   now,
							Label: updatedLabel + ": " + itemTitle,
						}).AlignSelf(ui.Center).Shrink(0)
					}
				})
			}
		} else if wide && multi {
			trailing = func(rc *ui.Context) {
				renderVersionBadge(rc, verTag, reduced)
			}
		}

		listItems = append(listItems, list.Item{
			ID:       itemID,
			Title:    itemTitle,
			Context:  sourceLabel,
			Time:     relTime,
			Icon:     artifactKindIcon(item.Kind),
			Trailing: trailing,
			Actions: func(rc *ui.Context) {
				ui.Row(rc).Gap(theme.SpaceHairline).AlignItems(ui.Center).Justify(ui.End).Children(func() {
					rc.Key("copy-" + itemID)
					button.CopyButton(rc, copyLabel+": "+itemTitle, revPath, button.CopyButtonOptions{
						Style: button.Style{
							Variant:      button.Quiet,
							Size:         button.Mini,
							IconOnly:     true,
							Disabled:     revPath == "",
							ReduceMotion: reduced,
						},
					}).AlignSelf(ui.Center)
					rc.Key("open-" + itemID)
					button.IconButton(rc, openLabel+": "+itemTitle, icons.ArrowUpRight(), button.Style{
						Variant:      button.Quiet,
						Size:         button.Mini,
						Disabled:     o.OnOpenInWorkspace == nil || revPath == "",
						ReduceMotion: reduced,
					}).Tooltip(openLabel).OnClick(func() {
						if o.OnOpenInWorkspace != nil && revPath != "" {
							o.OnOpenInWorkspace(itemID, revPath)
						}
					})
				})
			},
		})
	}

	trailingWidth := listTrailingWidth(wide, hasMultiVersion, hasTimestamps, maxTimeWidth)
	selectArtifact := func(id string, openDetail bool) {
		changed := state.SelectedID != id
		state.SelectedID = id
		if openDetail {
			state.DetailOpen = true
		}
		if changed {
			state.PreviewScroll.X = 0
			state.PreviewScroll.Y = 0
			if o.OnSelect != nil {
				o.OnSelect(id)
			}
		}
	}

	ui.Scroll(c.Key("list-scroll")).TrackScroll(&state.ListScroll).FillWidth().MinWidth(0).MinHeight(0).Grow(1).Children(func() {
		ui.Column(c).FillWidth().MinWidth(0).Padding(theme.SpaceMicro).Children(func() {
			c.Key("artifacts-list")
			list.List(c, &state.List, listItems, list.Options{
				Label:         listLabel,
				SelectedID:    state.SelectedID,
				EmptyMessage:  panelText(c, "threadPanelArtifactsEmpty", nil),
				RevealActions: true,
				TrailingWidth: trailingWidth,
				ActionsWidth:  artifactsRowActionsWidth,
				OnSelect: func(id string) {
					selectArtifact(id, false)
				},
				OnActivate: func(id string) {
					selectArtifact(id, !wide)
				},
			})
		})
	})
}

func renderVersionBadge(c *ui.Context, verTag string, reduced bool) {
	c.Key("ver-badge")
	badge.Badge(c, badge.Options{
		Text:         verTag,
		Tone:         badge.BadgeNeutral,
		Size:         badge.BadgeSmall,
		Decorative:   true,
		ReduceMotion: reduced,
	}).Shrink(0)
}

func listTrailingWidth(wide, hasMultiVersion, hasTimestamps bool, measuredTimeWidth float32) float32 {
	timeSlot := max(float32(48), measuredTimeWidth)
	if wide {
		switch {
		case hasMultiVersion && hasTimestamps:
			return max(float32(36), timeSlot)
		case hasTimestamps:
			return timeSlot
		case hasMultiVersion:
			return 36
		default:
			return 0
		}
	}
	switch {
	case hasMultiVersion && hasTimestamps:
		return max(float32(88), 36+timeSlot)
	case hasTimestamps:
		return max(float32(58), timeSlot+10)
	case hasMultiVersion:
		return 36
	default:
		return 0
	}
}

func renderArtifactsPreviewPane(c *ui.Context, state *ArtifactsState, item Artifact, byID map[string]Artifact, now time.Time, currentSession string, wide, reduced bool, o ArtifactsOptions) {
	activeRev, activeIdx, isLatest, hasRev := activeRevisionAt(state, item)
	activeID := ""
	if hasRev {
		activeID = revisionSelectID(activeRev, activeIdx)
	}
	previewKey := artifactRevisionKey{artifactID: item.ID, revisionID: activeID, valid: true}
	if state.activePreviewKey.valid && state.activePreviewKey != previewKey {
		state.PreviewScroll.X = 0
		state.PreviewScroll.Y = 0
	}
	state.activePreviewKey = previewKey

	if !wide {
		renderDrillBackBar(c, panelText(c, "threadPanelArtifactsTitle", nil), func() {
			state.DetailOpen = false
		}, nil, reduced)
	}

	renderArtifactsPreviewHeader(c, state, item, activeRev, activeID, hasRev, now, reduced, o)

	if hasRev && len(item.Revisions) > 1 && !isLatest {
		renderArtifactsOlderBanner(c, state, item, activeRev, activeIdx, reduced, o)
	}

	siblings := resolveSiblings(item, byID)
	ui.Scroll(c.Key("preview-scroll")).TrackScroll(&state.PreviewScroll).FillWidth().MinWidth(0).MinHeight(0).Grow(1).Children(func() {
		ui.Column(c).FillWidth().MinWidth(0).Padding(theme.SpaceGroup).Gap(theme.SpaceGroup).Children(func() {
			renderArtifactsPreviewBody(c, state, item, activeRev, activeID, hasRev, reduced, o)
			renderArtifactsProvenance(c, state, item, activeRev, activeID, hasRev, siblings, now, currentSession, reduced, o)
		})
	})
}

func renderArtifactsPreviewHeader(c *ui.Context, state *ArtifactsState, item Artifact, activeRev ArtifactRevision, activeID string, hasRev bool, now time.Time, reduced bool, o ArtifactsOptions) {
	tok := theme.TokensOf(c)
	copyLabel := panelText(c, "threadPanelCopyPath", nil)
	openLabel := panelText(c, "threadPanelOpenInWorkspace", nil)
	itemID := item.ID
	revPath := activeRev.Path

	ui.Row(c.Key("preview-header")).FillWidth().MinWidth(0).Height(artifactsHeaderHeight).Shrink(0).
		Padding(0, theme.SpaceControl).AlignItems(ui.Center).Gap(theme.SpaceMicro).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seamColor(tok)).Children(func() {
		ui.Icon(c, artifactKindIcon(item.Kind)).Size(theme.IconDefault, theme.IconDefault).Shrink(0).
			TextColor(tok.Text.Muted).AccessHidden(true)
		ui.Text(c, item.Title).FontSize(tok.Typography.Body).FontWeight(600).TextColor(tok.Text.Primary).
			SingleLine().Ellipsis("…").Tooltip(item.Title).MinWidth(artifactsTitleMinWidth).Grow(1)

		if len(item.Revisions) > 1 && hasRev {
			renderVersionPicker(c, state, item, activeID, now, o)
		}

		c.Key(artifactCopyKey{slot: "header", artifactID: itemID, revisionID: activeID})
		button.CopyButton(c, copyLabel, revPath, button.CopyButtonOptions{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				IconOnly:     true,
				Disabled:     !hasRev || revPath == "",
				ReduceMotion: reduced,
			},
		}).AlignSelf(ui.Center).Shrink(0)

		c.Key("preview-open")
		button.IconButton(c, openLabel, icons.ArrowUpRight(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			Disabled:     !hasRev || revPath == "" || o.OnOpenInWorkspace == nil,
			ReduceMotion: reduced,
		}).Tooltip(openLabel).Shrink(0).OnClick(func() {
			if o.OnOpenInWorkspace != nil && revPath != "" {
				o.OnOpenInWorkspace(itemID, revPath)
			}
		})
	})
}

func renderVersionPicker(c *ui.Context, state *ArtifactsState, item Artifact, activeID string, now time.Time, o ArtifactsOptions) {
	locale := c.Locale()
	latestLabel := panelText(c, "threadPanelArtifactsLatest", nil)
	versionLabel := panelText(c, "threadPanelArtifactsVersion", nil)
	latestIdx := len(item.Revisions) - 1
	choices := make([]picker.SelectOption, 0, len(item.Revisions))
	for i := latestIdx; i >= 0; i-- {
		rev := item.Revisions[i]
		rel := ""
		if !rev.UpdatedAt.IsZero() && !now.IsZero() {
			rel = timer.FormatRelativeTime(rev.UpdatedAt, now, locale)
		}
		meta := ""
		if i == latestIdx {
			meta = latestLabel
		}
		choices = append(choices, picker.SelectOption{
			ID:          revisionSelectID(rev, i),
			Label:       versionTag(rev.ID, i),
			Description: joinMiddleDot(rel, rev.SizeLabel),
			Meta:        meta,
		})
	}
	state.versionSelection = activeID
	itemID := item.ID
	c.Key(artifactVersionPickerKey{artifactID: itemID})
	picker.Select(c, &state.versionSelection, choices, picker.SelectOptions{
		Variant:    picker.SelectMinimal,
		Placement:  picker.SelectBelowEnd,
		PopupWidth: artifactsVersionPopupWidth,
		Label:      versionLabel,
		OnChange: func() {
			chosen := state.versionSelection
			if chosen == "" {
				return
			}
			setSelectedVersion(state, itemID, chosen, o.OnSelectVersion)
		},
	}).Shrink(0)
}

func renderArtifactsOlderBanner(c *ui.Context, state *ArtifactsState, item Artifact, activeRev ArtifactRevision, activeIdx int, reduced bool, o ArtifactsOptions) {
	tok := theme.TokensOf(c)
	tone := tok.Status.Warning
	latestRev, latestIdx, ok := latestRevisionAt(item)
	if !ok {
		return
	}
	latestID := revisionSelectID(latestRev, latestIdx)
	itemID := item.ID
	bannerText := panelText(c, "threadPanelArtifactsOlderBanner", map[string]any{
		"current": versionNumber(activeRev.ID, activeIdx),
		"total":   len(item.Revisions),
	})
	latestLabel := panelText(c, "threadPanelArtifactsLatest", nil)

	ui.Row(c.Key("older-version-banner")).FillWidth().MinWidth(0).Shrink(0).
		Padding(theme.SpaceInline, theme.SpaceControl).Gap(theme.SpaceTight).AlignItems(ui.Center).
		Background(tone.Surface).BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(tone.Border).
		Role(ui.RoleStatus).Children(func() {
		ui.Icon(c, icons.History()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).
			TextColor(tone.Mark).AccessHidden(true)
		ui.Text(c, bannerText).FontSize(tok.Typography.Caption).FontWeight(500).
			TextColor(tone.Text).MinWidth(0).Grow(1)
		c.Key("restore-latest")
		button.Button(c, latestLabel, button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				ReduceMotion: reduced,
			},
		}).TextColor(tone.Text).Shrink(0).OnClick(func() {
			setSelectedVersion(state, itemID, latestID, o.OnSelectVersion)
		})
	})
}

func setSelectedVersion(state *ArtifactsState, artifactID, revisionID string, onSelectVersion func(artifactID, revisionID string)) {
	if state.SelectedVersions == nil {
		state.SelectedVersions = make(map[string]string)
	}
	if state.SelectedVersions[artifactID] == revisionID {
		return
	}
	state.SelectedVersions[artifactID] = revisionID
	if onSelectVersion != nil {
		onSelectVersion(artifactID, revisionID)
	}
}

func renderArtifactsPreviewBody(c *ui.Context, state *ArtifactsState, item Artifact, rev ArtifactRevision, activeID string, hasRev, reduced bool, o ArtifactsOptions) {
	unsupportedText := panelText(c, "threadPanelArtifactsUnsupported", nil)
	if !hasRev {
		renderUnsupportedPreview(c, icons.File(), unsupportedText)
		return
	}
	switch normalizeArtifactKind(item.Kind) {
	case ArtifactKindDoc:
		if strings.TrimSpace(rev.Content) == "" {
			renderUnsupportedPreview(c, icons.FileText(), unsupportedText)
			return
		}
		source := truncatePreviewContent(rev.Content)
		ui.Column(c.Key("doc-preview")).FillWidth().MinWidth(0).Children(func() {
			c.Key("markdown-preview")
			markdown.MarkdownReader(c, &state.markdownState, source, markdown.MarkdownReaderOptions{
				Label:        item.Title,
				HideHeader:   true,
				CopyCode:     true,
				ReduceMotion: reduced,
			})
		})
	case ArtifactKindData:
		if rev.Content == "" {
			renderUnsupportedPreview(c, icons.FileJson(), unsupportedText)
			return
		}
		codeKey := artifactRevisionKey{artifactID: item.ID, revisionID: activeID, valid: true}
		if state.activeCodeKey.valid && state.activeCodeKey != codeKey {
			state.CodeState = codeblock.State{
				Wrap:        state.CodeState.Wrap,
				LineNumbers: state.CodeState.LineNumbers,
			}
		}
		state.activeCodeKey = codeKey
		source := truncatePreviewContent(rev.Content)
		c.Key(codeKey)
		codeblock.CodeBlock(c, &state.CodeState, source, codeblock.Options{
			Title:     pathBaseOrTitle(rev.Path, item.Title),
			Language:  rev.Language,
			Label:     item.Title,
			Copy:      true,
			Compact:   true,
			Controls:  true,
			MaxHeight: artifactsCodeMaxHeight,
		})
	case ArtifactKindImage, ArtifactKindPage:
		renderArtifactsMediaCard(c, item, rev, reduced, o)
	default:
		renderUnsupportedPreview(c, icons.File(), unsupportedText)
	}
}

func renderUnsupportedPreview(c *ui.Context, icon *ui.SVG, message string) {
	ui.Column(c.Key("unsupported-preview")).FillWidth().MinWidth(0).MinHeight(artifactsUnsupportedMinHeight).Children(func() {
		renderEmptyPanelState(c, icon, message, "")
	})
}

func renderArtifactsMediaCard(c *ui.Context, item Artifact, rev ArtifactRevision, reduced bool, o ArtifactsOptions) {
	tok := theme.TokensOf(c)
	kind := normalizeArtifactKind(item.Kind)
	tint := tok.Accent.Purple.Mark
	if kind == ArtifactKindPage {
		tint = tok.Accent.Teal.Mark
	}
	openLabel := panelText(c, "threadPanelOpenInWorkspace", nil)
	itemID := item.ID
	revPath := rev.Path

	frame := ui.Column(c.Key("media-preview-card")).FillWidth().MinWidth(0).
		Padding(theme.SpacePanel).Gap(theme.SpaceControl)
	tok.ApplyPanel(frame).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).AlignItems(ui.Center).Children(func() {
			well := ui.Box(c).Size(artifactsMediaWellSize, artifactsMediaWellSize).Shrink(0).
				Radius(tok.Radius.Card).Center().AccessHidden(true)
			tok.ApplyIconWell(well, tint).Children(func() {
				ui.Icon(c, artifactKindIcon(kind)).Size(theme.IconLarge, theme.IconLarge).
					TextColor(tok.IconWellGlyph(tint))
			})
			ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceHairline).Children(func() {
				ui.Text(c, item.Title).FontSize(tok.Typography.Subheading).FontWeight(600).
					TextColor(tok.Text.Primary).SingleLine().Ellipsis("…").Tooltip(item.Title)
				if rev.SizeLabel != "" {
					ui.Text(c, rev.SizeLabel).FontSize(tok.Typography.Caption).FontFeatures("tnum").
						TextColor(tok.Text.Muted)
				}
			})
		})
		if rev.Summary != "" {
			ui.Text(c, rev.Summary).FontSize(tok.Typography.Body).LineHeight(1.5).
				TextColor(tok.Text.Secondary).MinWidth(0)
		}
		if revPath != "" {
			pathBox := ui.Row(c).FillWidth().MinWidth(0).Padding(theme.SpaceInline, theme.SpaceTight).
				AlignItems(ui.Center)
			tok.ApplyInset(pathBox).Children(func() {
				c.Key("media-path")
				descriptions.PathValue(c, revPath, descriptions.PathValueOptions{Compact: true}).Grow(1)
			})
		}
		c.Key("media-open")
		button.Button(c, openLabel, button.Options{
			Style: button.Style{
				Variant:      button.Neutral,
				Size:         button.Small,
				Disabled:     revPath == "" || o.OnOpenInWorkspace == nil,
				ReduceMotion: reduced,
			},
			Icon: icons.ArrowUpRight(),
		}).AlignSelf(ui.Start).OnClick(func() {
			if o.OnOpenInWorkspace != nil && revPath != "" {
				o.OnOpenInWorkspace(itemID, revPath)
			}
		})
	})
}

func renderArtifactsProvenance(c *ui.Context, state *ArtifactsState, item Artifact, rev ArtifactRevision, activeID string, hasRev bool, siblings []Artifact, now time.Time, currentSession string, reduced bool, o ArtifactsOptions) {
	tok := theme.TokensOf(c)
	sourceHeading := panelText(c, "threadPanelArtifactsSource", nil)
	sourceLabel := artifactSourceLabel(item, currentSession)
	updatedLabel := panelText(c, "threadPanelArtifactsUpdated", nil)
	sizeLabel := panelText(c, "threadPanelArtifactsSize", nil)
	pathLabel := panelText(c, "threadPanelArtifactsPath", nil)
	copyLabel := panelText(c, "threadPanelCopyPath", nil)
	jumpLabel := panelText(c, "threadPanelArtifactsJumpToTurn", nil)
	siblingsLabel := panelText(c, "threadPanelArtifactsSiblings", nil)

	descItems := make([]descriptions.DescriptionItem, 0, 4)
	descItems = append(descItems, descriptions.DescriptionItem{
		ID:         "source",
		Label:      sourceHeading,
		Value:      sourceLabel,
		Detail:     item.TurnExcerpt,
		SingleLine: true,
	})
	if hasRev && !rev.UpdatedAt.IsZero() {
		updatedAt := rev.UpdatedAt
		descItems = append(descItems, descriptions.DescriptionItem{
			ID:         "updated",
			Label:      updatedLabel,
			SingleLine: true,
			Content: func() {
				ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
					ui.Text(c, updatedAt.Format("2006-01-02 15:04")).FontSize(tok.Typography.Label).
						FontFeatures("tnum").TextColor(tok.Text.Primary).SingleLine()
					if !now.IsZero() {
						c.Key("prov-reltime")
						timer.RelativeTime(c, timer.RelativeTimeOptions{
							Time:  updatedAt,
							Now:   now,
							Label: updatedLabel,
						}).AlignSelf(ui.Center)
					}
				})
			},
		})
	}
	if hasRev && rev.SizeLabel != "" {
		descItems = append(descItems, descriptions.DescriptionItem{
			ID:         "size",
			Label:      sizeLabel,
			Value:      rev.SizeLabel,
			SingleLine: true,
		})
	}
	if hasRev && rev.Path != "" {
		revPath := rev.Path
		itemID := item.ID
		descItems = append(descItems, descriptions.DescriptionItem{
			ID:         "path",
			Label:      pathLabel,
			SingleLine: true,
			Content: func() {
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
					c.Key("prov-path")
					descriptions.PathValue(c, revPath, descriptions.PathValueOptions{Compact: true}).Grow(1)
					c.Key(artifactCopyKey{slot: "provenance", artifactID: itemID, revisionID: activeID})
					button.CopyButton(c, copyLabel+": "+revPath, revPath, button.CopyButtonOptions{
						Style: button.Style{
							Variant:      button.Quiet,
							Size:         button.Mini,
							IconOnly:     true,
							ReduceMotion: reduced,
						},
					}).AlignSelf(ui.Center).Shrink(0)
				})
			},
		})
	}

	frame := ui.Column(c.Key("provenance-card")).FillWidth().MinWidth(0).
		Padding(theme.SpaceMicro, theme.SpaceTight)
	tok.ApplyPanel(frame).Children(func() {
		c.Key("provenance-disclosure")
		card.ExpandableCard(c, state.ProvenanceOpen, card.ExpandableCardOptions{
			Title:             sourceHeading,
			Flat:              true,
			LeadingDisclosure: true,
			Summary: func() {
				ui.Text(c, sourceLabel).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).
					SingleLine().Ellipsis("…")
			},
		}, func() {
			ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Padding(theme.SpaceMicro, 0).Children(func() {
				c.Key("provenance-desc")
				descriptions.Descriptions(c, descriptions.Options{
					Label:      sourceHeading,
					Compact:    true,
					LabelWidth: artifactsProvenanceLabelWidth,
					Items:      descItems,
				})
				if item.SourceTurnID != "" {
					itemID := item.ID
					turnID := item.SourceTurnID
					c.Key("jump-to-turn")
					button.Button(c, jumpLabel, button.Options{
						Style: button.Style{
							Variant:      button.Quiet,
							Size:         button.Compact,
							Disabled:     o.OnJumpToTurn == nil,
							ReduceMotion: reduced,
						},
						Icon: icons.MessageSquare(),
					}).AlignSelf(ui.Start).OnClick(func() {
						if o.OnJumpToTurn != nil {
							o.OnJumpToTurn(itemID, turnID)
						}
					})
				}
				if len(siblings) > 0 {
					ui.Column(c.Key("siblings")).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
						ui.Text(c, siblingsLabel).FontSize(tok.Typography.Caption).FontWeight(500).
							TextColor(tok.Text.Muted)
						ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
							for _, sib := range siblings {
								sibID := sib.ID
								c.Key("sibling-" + sibID)
								button.Button(c, sib.Title, button.Options{
									Style: button.Style{
										Variant:      button.Neutral,
										Size:         button.Compact,
										Pill:         true,
										ReduceMotion: reduced,
									},
									Icon: artifactKindIcon(sib.Kind),
								}).OnClick(func() {
									changed := state.SelectedID != sibID
									state.SelectedID = sibID
									state.DetailOpen = true
									if changed {
										state.PreviewScroll.X = 0
										state.PreviewScroll.Y = 0
										if o.OnSelect != nil {
											o.OnSelect(sibID)
										}
									}
								})
							}
						})
					})
				}
			})
		}).BorderWidth(0)
	})
}

func artifactSourceLabel(item Artifact, currentSession string) string {
	if item.SourceAgent != "" {
		return item.SourceAgent
	}
	return currentSession
}

func artifactKindIcon(kind ArtifactKind) *ui.SVG {
	switch normalizeArtifactKind(kind) {
	case ArtifactKindDoc:
		return icons.FileText()
	case ArtifactKindImage:
		return icons.Images()
	case ArtifactKindData:
		return icons.FileJson()
	case ArtifactKindPage:
		return icons.Globe()
	default:
		return icons.File()
	}
}
