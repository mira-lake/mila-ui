package threadpanel

import (
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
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
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

const (
	artifactsListPaneWidth        float32 = 300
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

// ArtifactsPanel renders a reusable desktop session deliverables inspector with
// filtering, multi-version previewing, older-version notices, and provenance
// navigation. Narrow widths (< WideSplitThreshold) drill down from the list
// into the preview pane; wide widths (>= WideSplitThreshold) render a
// side-by-side master-detail split. All state is caller-owned and no filesystem
// or network I/O is performed.
func ArtifactsPanel(state *ArtifactsState, data ArtifactsData, o ArtifactsOptions) ui.Element {
	if state == nil {
		panic("threadpanel: ArtifactsPanel requires a non-nil *ArtifactsState")
	}

	root := panelFrame()
	return root.Children(func() {
		mountSnapshot(&state.panelUpdates, ui.Current().Size(), data, o, o.Snapshot, func(d ArtifactsData, options ArtifactsOptions) { renderArtifactsPanel(state, d, options) })
	})
}

func renderArtifactsPanel(state *ArtifactsState, data ArtifactsData, o ArtifactsOptions) ui.Element {
	c := ui.Current()

	tok := *theme.TokensOf().Peek()
	reduced := motion.Reduced(o.ReduceMotion).Peek()
	effectiveWidth := o.Width
	if effectiveWidth <= 0 {
		effectiveWidth, _ = c.Size().Peek().Width, c.Size().Peek().Height
	}
	wide := effectiveWidth >= WideSplitThreshold
	if state.ProvenanceOpen == nil {
		open := wide
		state.ProvenanceOpen = &open
	}

	label := o.Label
	if label == "" {
		label = panelText("threadPanelArtifactsTitle", nil)
	}
	currentSession := panelText("threadPanelArtifactsCurrentSession", nil)

	// Narrow detail fast path: avoid sorting or filtering the entire deliverable
	// list when only the selected item and its siblings are rendered.
	if !wide && state.DetailOpen && state.SelectedID != "" {
		if selectedItem, byID, ok := resolveArtifactWithSiblings(data.Items, state.SelectedID); ok {
			root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Role(ui.RoleRegion).Label(label)
			root.Children(func() {
				ui.Column().Key("narrow-preview").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
					renderArtifactsPreviewPane(state, selectedItem, byID, data.Now, currentSession, false, reduced, o)
				})
			})
			return root
		}
	}

	ordered, byID := prepareArtifactsCached(state, data.Items)

	selectedItem, hasSelected := Artifact{}, false
	if state.SelectedID != "" {
		selectedItem, hasSelected = byID[state.SelectedID]
	}
	if !hasSelected {
		state.activePreviewKey = artifactRevisionKey{}
	}

	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Role(ui.RoleRegion).Label(label)
	root.Children(func() {
		if wide {
			ui.Row().Key("wide-split").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
				listCol := ui.Column().Key("list-column").Style(s.Width(artifactsListPaneWidth), s.NoShrink(true), s.Height(s.Fill), s.MinHeight(0))
				applyLeadingPaneDivider(tok, listCol).Children(func() {
					renderArtifactsListPane(state, ordered, data.Now, currentSession, true, reduced, o)
				})
				ui.Column().Key("preview-column").Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
					if hasSelected {
						renderArtifactsPreviewPane(state, selectedItem, byID, data.Now, currentSession, true, reduced, o)
					} else {
						renderEmptyPanelState(icons.FileText(), panelText("threadPanelArtifactsSelectItem", nil), "")
					}
				})
			})
			return
		}
		ui.Column().Key("narrow-list").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
			renderArtifactsListPane(state, ordered, data.Now, currentSession, false, reduced, o)
		})
	})
	return root
}

func renderArtifactsFilterHeader(state *ArtifactsState, query *ui.Signal[string], reduced bool) {
	tok := *theme.TokensOf().Peek()
	searchLabel := panelText("threadPanelArtifactsSearch", nil)
	ui.Column().Key("filter-header").Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Padding(theme.SpaceTight), s.Gap(theme.SpaceInline), s.BorderColor(seamColor(tok)), s.BorderWidth(0, 0, theme.BorderWidthBase, 0)).Children(func() {
		input.SearchInput(query, input.SearchOptions{
			Label:       prop.Str(searchLabel),
			Placeholder: prop.Str(searchLabel),
			Size:        button.Small,
		}).Key("search")
		ui.Row().Key("kind-filters").Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(theme.SpaceMicro), s.Align(s.Center)).Children(func() {
			for _, choice := range artifactFilterChoices {
				kind := choice.kind
				onPanelClick(button.Button(panelText(choice.labelKey, nil), button.Options{
					Style: button.Style{
						Variant:  button.Quiet,
						Size:     button.Compact,
						Selected: prop.Flag(state.KindFilter == kind),
					},
				}).Key(choice.key).Style(s.Padding(0, theme.SpaceTight)), func() {
					defer state.Refresh()
					state.KindFilter = kind
				})
			}
		})
	})
}

func renderArtifactsListPane(state *ArtifactsState, ordered []Artifact, now time.Time, currentSession string, wide, reduced bool, o ArtifactsOptions) {
	c := ui.Current()
	query := fieldSignal(&state.Query)
	renderArtifactsFilterHeader(state, query, reduced)
	ui.DynamicOn(query.Get, func(q string) {
		items := filterArtifacts(ordered, state.KindFilter, q, currentSession)
		if len(items) == 0 {
			renderEmptyPanelState(icons.Files(), panelText("threadPanelArtifactsEmpty", nil), "")
			return
		}

		copyLabel := panelText("threadPanelCopyPath", nil)
		openLabel := panelText("threadPanelOpenInWorkspace", nil)
		updatedLabel := panelText("threadPanelArtifactsUpdated", nil)
		listLabel := panelText("threadPanelArtifactsTitle", nil)
		locale := c.Locale()

		tok := *theme.TokensOf().Peek()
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
				w := ui.Untrack(func() float32 {
					return state.relTimeWidthCache.Measure(textmeasure.Key{
						Text:     relTime,
						Font:     tok.Typography.UIFont,
						Size:     tok.Typography.Caption,
						Features: "tnum",
					})
				})
				maxTimeWidth = max(maxTimeWidth, float32(math.Ceil(float64(w)))+4)
			}
			sourceLabel := artifactSourceLabel(item, currentSession)
			verTag := ""
			if multi {
				verTag = versionTag(latestRev.ID, latestIdx)
			}

			itemID := item.ID
			itemTitle := item.Title
			revPath := latestRev.Path
			revTime := latestRev.UpdatedAt

			var trailing func()
			if multi || hasTime {
				trailing = func() {
					ui.Row().Style(s.MinWidth(0), s.Gap(theme.SpaceMicro), s.Align(s.Center), s.Justify(s.End)).Children(func() {
						if multi {
							renderVersionBadge(verTag, reduced)
						}
						if hasTime {
							timer.RelativeTime(
								func() time.Time { return revTime },
								func() time.Time { return now },
								timer.RelativeTimeOptions{
									Label: prop.Str(updatedLabel + ": " + itemTitle),
								},
							).Key("reltime").Style(s.AlignSelf(s.Center)).Style(s.NoShrink(true))
						}
					})
				}
			}

			listItems = append(listItems, list.Item{
				ID:       itemID,
				Title:    itemTitle,
				Context:  sourceLabel,
				Time:     relTime,
				Icon:     artifactKindIcon(item.Kind),
				Trailing: trailing,
				Actions: func() {
					ui.Row().Style(s.Gap(theme.SpaceHairline), s.Align(s.Center), s.Justify(s.End)).Children(func() {
						button.CopyButton(copyLabel+": "+itemTitle, revPath, button.CopyButtonOptions{
							Style: button.Style{
								Variant:  button.Quiet,
								Size:     button.Mini,
								IconOnly: true,
							},
						}).Disabled(revPath == "").Key(threadPanelSafeKey("copy-", itemID)).Style(s.AlignSelf(s.Center))
						onPanelClick(button.IconButton(openLabel+": "+itemTitle, icons.ArrowUpRight(), button.Style{
							Variant: button.Quiet,
							Size:    button.Mini,
						}).Disabled(o.OnOpenInWorkspace == nil || revPath == "").Key(threadPanelSafeKey("open-", itemID)).Tooltip(openLabel), func() {
							if o.OnOpenInWorkspace != nil && revPath != "" {
								o.OnOpenInWorkspace(itemID, revPath)
							}
						})
					})
				},
			})
		}

		trailingWidth := listTrailingWidth(hasMultiVersion, hasTimestamps, maxTimeWidth)
		selectArtifact := func(id string, openDetail bool) {
			changed := state.SelectedID != id
			state.SelectedID = id
			if openDetail {
				state.DetailOpen = true
			}
			if changed {
				scrollState(&state.PreviewScroll).ScrollTo(0, 0)
				if o.OnSelect != nil {
					o.OnSelect(id)
				}
			}
		}

		ui.ScrollView().Key("list-scroll").TrackScroll(scrollState(&state.ListScroll)).Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Grow(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceMicro)).Children(func() {
				list.List(&state.List, listItems, list.Options{
					Label:         prop.Str(listLabel),
					SelectedID:    prop.Str(state.SelectedID),
					EmptyMessage:  panelTextLive("threadPanelArtifactsEmpty", nil),
					RevealActions: true,
					TrailingWidth: trailingWidth,
					ActionsWidth:  artifactsRowActionsWidth,
					OnSelect: func(id string) {
						defer state.Refresh()
						selectArtifact(id, false)
					},
					OnActivate: func(id string) {
						defer state.Refresh()
						selectArtifact(id, !wide)
					},
				}).Key("artifacts-list")
			})
		})
	})
}

func renderVersionBadge(verTag string, reduced bool) {
	withPanelReduced(reduced, func() {
		badge.Text(verTag, badge.Options{
			Tone:       func() badge.Tone { return badge.BadgeNeutral },
			Size:       badge.BadgeSmall,
			Decorative: true,
		}).Key("ver-badge").Style(s.NoShrink(true))
	}, s.NoShrink(true))
}

func listTrailingWidth(hasMultiVersion, hasTimestamps bool, measuredTimeWidth float32) float32 {
	timeSlot := max(float32(48), measuredTimeWidth)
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

func renderArtifactsPreviewPane(state *ArtifactsState, item Artifact, byID map[string]Artifact, now time.Time, currentSession string, wide, reduced bool, o ArtifactsOptions) {
	activeRev, activeIdx, isLatest, hasRev := activeRevisionAt(state, item)
	activeID := ""
	if hasRev {
		activeID = revisionSelectID(activeRev, activeIdx)
	}
	previewKey := artifactRevisionKey{artifactID: item.ID, revisionID: activeID, valid: true}
	if state.activePreviewKey.valid && state.activePreviewKey != previewKey {
		scrollState(&state.PreviewScroll).ScrollTo(0, 0)
	}
	state.activePreviewKey = previewKey

	if !wide {
		renderDrillBackBar(panelText("threadPanelArtifactsTitle", nil), func() {
			state.DetailOpen = false
			state.Refresh()
		}, nil, reduced)
	}

	renderArtifactsPreviewHeader(state, item, activeRev, activeID, hasRev, now, reduced, o)

	if hasRev && len(item.Revisions) > 1 && !isLatest {
		renderArtifactsOlderBanner(state, item, activeRev, activeIdx, reduced, o)
	}

	siblings := resolveSiblings(item, byID)
	ui.ScrollView().Key("preview-scroll").TrackScroll(scrollState(&state.PreviewScroll)).Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Grow(1)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceGroup), s.Gap(theme.SpaceGroup)).Children(func() {
			renderArtifactsPreviewBody(state, item, activeRev, activeID, hasRev, reduced, o)
			renderArtifactsProvenance(state, item, activeRev, activeID, hasRev, siblings, now, currentSession, reduced, o)
		})
	})
}

func renderArtifactsPreviewHeader(state *ArtifactsState, item Artifact, activeRev ArtifactRevision, activeID string, hasRev bool, now time.Time, reduced bool, o ArtifactsOptions) {
	tok := *theme.TokensOf().Peek()
	copyLabel := panelText("threadPanelCopyPath", nil)
	openLabel := panelText("threadPanelOpenInWorkspace", nil)
	itemID := item.ID
	revPath := activeRev.Path

	ui.Row().Key("preview-header").Style(s.Width(s.Fill), s.MinWidth(0), s.Height(artifactsHeaderHeight), s.NoShrink(true), s.Padding(0, theme.SpaceControl), s.Align(s.Center), s.Gap(theme.SpaceMicro), s.BorderColor(seamColor(tok)), s.BorderWidth(0, 0, theme.BorderWidthBase, 0)).Children(func() {
		ui.Icon(artifactKindIcon(item.Kind)).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.NoShrink(true), s.TextColor(tok.Text.Muted)).AccessHidden(true)
		ui.Text(item.Title).Style(s.FontSize(tok.Typography.Body), s.FontWeight(600), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(artifactsTitleMinWidth), s.Grow(1)).Tooltip(item.Title)

		if len(item.Revisions) > 1 && hasRev {
			renderVersionPicker(state, item, activeID, now, o)
		}

		button.CopyButton(copyLabel, revPath, button.CopyButtonOptions{
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				IconOnly: true,
			},
		}).Disabled(!hasRev || revPath == "").Key(threadPanelHashKey("art-copy-header-", itemID, activeID)).Style(s.AlignSelf(s.Center)).Style(s.NoShrink(true))

		onPanelClick(button.IconButton(openLabel, icons.ArrowUpRight(), button.Style{
			Variant: button.Quiet,
			Size:    button.Compact,
		}).Disabled(!hasRev || revPath == "" || o.OnOpenInWorkspace == nil).Key("preview-open").Tooltip(openLabel).Style(s.NoShrink(true)), func() {
			if o.OnOpenInWorkspace != nil && revPath != "" {
				o.OnOpenInWorkspace(itemID, revPath)
			}
		})
	})
}

func renderVersionPicker(state *ArtifactsState, item Artifact, activeID string, now time.Time, o ArtifactsOptions) {
	c := ui.Current()
	locale := c.Locale()
	latestLabel := panelText("threadPanelArtifactsLatest", nil)
	versionLabel := panelText("threadPanelArtifactsVersion", nil)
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
	selection := ui.NewSignal(activeID)
	picker.Select(selection, choices, picker.SelectOptions{
		Variant:    picker.SelectMinimal,
		Placement:  picker.SelectBelowEnd,
		PopupWidth: artifactsVersionPopupWidth,
		Label:      prop.Str(versionLabel),
		OnChange: func() {
			defer state.Refresh()
			chosen := selection.Peek()
			if chosen == "" {
				return
			}
			setSelectedVersion(state, itemID, chosen, o.OnSelectVersion)
		},
	}).Key(threadPanelSafeKey("art-ver-", itemID)).Style(s.NoShrink(true))
}

func renderArtifactsOlderBanner(state *ArtifactsState, item Artifact, activeRev ArtifactRevision, activeIdx int, reduced bool, o ArtifactsOptions) {
	tok := *theme.TokensOf().Peek()
	tone := tok.Status.Warning
	latestRev, latestIdx, ok := latestRevisionAt(item)
	if !ok {
		return
	}
	latestID := revisionSelectID(latestRev, latestIdx)
	itemID := item.ID
	bannerText := panelText("threadPanelArtifactsOlderBanner", map[string]any{
		"current": versionNumber(activeRev.ID, activeIdx),
		"total":   len(item.Revisions),
	})
	latestLabel := panelText("threadPanelArtifactsLatest", nil)

	surface.Banner(surface.BannerOptions{
		Tone:    func() surface.BannerTone { return surface.BannerWarning },
		Icon:    func() *ui.SVG { return icons.History() },
		Flush:   true,
		Message: prop.Str(bannerText),
		Actions: func() {
			onPanelClick(button.Button(latestLabel, button.Options{
				Style: button.Style{
					Variant: button.Quiet,
					Size:    button.Compact,
				},
			}).Key("restore-latest").Style(s.TextColor(tone.Text)).Style(s.NoShrink(true)), func() {
				defer state.Refresh()
				setSelectedVersion(state, itemID, latestID, o.OnSelectVersion)
			})
		},
	}).Key("older-version-banner").Style(s.NoShrink(true)).Style(s.Padding(theme.SpaceInline, theme.SpaceControl)).Style(s.BorderColor(tone.Border))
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

func renderArtifactsPreviewBody(state *ArtifactsState, item Artifact, rev ArtifactRevision, activeID string, hasRev, reduced bool, o ArtifactsOptions) {
	unsupportedText := panelText("threadPanelArtifactsUnsupported", nil)
	if !hasRev {
		renderUnsupportedPreview(icons.File(), unsupportedText)
		return
	}
	switch normalizeArtifactKind(item.Kind) {
	case ArtifactKindDoc:
		if strings.TrimSpace(rev.Content) == "" {
			renderUnsupportedPreview(icons.FileText(), unsupportedText)
			return
		}
		source := truncatePreviewContent(rev.Content)
		ui.Column().Key("doc-preview").Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			withPanelReduced(reduced, func() {
				markdown.MarkdownReader(&state.markdownState, source, markdown.MarkdownReaderOptions{
					Label:      prop.Str(item.Title),
					HideHeader: true,
					CopyCode:   true,
				}).Key("markdown-preview")
			}, s.Width(s.Fill), s.MinWidth(0))
		})
	case ArtifactKindData:
		if rev.Content == "" {
			renderUnsupportedPreview(icons.FileJson(), unsupportedText)
			return
		}
		codeKey := artifactRevisionKey{artifactID: item.ID, revisionID: activeID, valid: true}
		state.activeCodeKey = codeKey
		source := truncatePreviewContent(rev.Content)
		codeblock.CodeBlock(&state.CodeState, source, codeblock.Options{
			Title:     prop.Str(pathBaseOrTitle(rev.Path, item.Title)),
			Language:  prop.Str(rev.Language),
			Label:     prop.Str(item.Title),
			Copy:      true,
			Compact:   true,
			Controls:  true,
			MaxHeight: artifactsCodeMaxHeight,
		}).Key(threadPanelHashKey("art-code-", item.ID, activeID))
	case ArtifactKindImage, ArtifactKindPage:
		renderArtifactsMediaCard(item, rev, reduced, o)
	default:
		renderUnsupportedPreview(icons.File(), unsupportedText)
	}
}

func renderUnsupportedPreview(icon *ui.SVG, message string) {
	ui.Column().Key("unsupported-preview").Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(artifactsUnsupportedMinHeight)).Children(func() {
		renderEmptyPanelState(icon, message, "")
	})
}

func renderArtifactsMediaCard(item Artifact, rev ArtifactRevision, reduced bool, o ArtifactsOptions) {
	tok := *theme.TokensOf().Peek()
	kind := normalizeArtifactKind(item.Kind)
	tint := tok.Accent.Purple.Mark
	if kind == ArtifactKindPage {
		tint = tok.Accent.Teal.Mark
	}
	openLabel := panelText("threadPanelOpenInWorkspace", nil)
	itemID := item.ID
	revPath := rev.Path

	frame := ui.Column().Key("media-preview-card").Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpacePanel), s.Gap(theme.SpaceControl))
	frame.Style(tok.PanelStyle()).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl), s.Align(s.Center)).Children(func() {
			well := ui.Box().Style(s.Width(artifactsMediaWellSize), s.Height(artifactsMediaWellSize), s.NoShrink(true), s.Radius(tok.Radius.Card), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true)
			well.Style(tok.IconWellStyle(tint)).Children(func() {
				ui.Icon(artifactKindIcon(kind)).Style(s.Width(theme.IconLarge), s.Height(theme.IconLarge), s.TextColor(tok.IconWellGlyph(tint)))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
				ui.Text(item.Title).Style(s.FontSize(tok.Typography.Subheading), s.FontWeight(600), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.Ellipsis("…")).Tooltip(item.Title)
				if rev.SizeLabel != "" {
					ui.Text(rev.SizeLabel).Style(s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted))
				}
			})
		})
		if rev.Summary != "" {
			ui.Text(rev.Summary).Style(s.FontSize(tok.Typography.Body), s.LineHeight(1.5), s.TextColor(tok.Text.Secondary), s.MinWidth(0))
		}
		if revPath != "" {
			pathBox := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceInline, theme.SpaceTight), s.Align(s.Center))
			pathBox.Style(tok.InsetStyle()).Children(func() {
				descriptions.PathValue(revPath, descriptions.PathValueOptions{Compact: true}).Key("media-path").Style(s.Grow(1))
			})
		}
		onPanelClick(button.Button(openLabel, button.Options{
			Style: button.Style{
				Variant: button.Neutral,
				Size:    button.Small,
			},
			Icon: icons.ArrowUpRight,
		}).Disabled(revPath == "" || o.OnOpenInWorkspace == nil).Key("media-open").Style(s.AlignSelf(s.Start)), func() {
			if o.OnOpenInWorkspace != nil && revPath != "" {
				o.OnOpenInWorkspace(itemID, revPath)
			}
		})
	})
}

func renderArtifactsProvenance(state *ArtifactsState, item Artifact, rev ArtifactRevision, activeID string, hasRev bool, siblings []Artifact, now time.Time, currentSession string, reduced bool, o ArtifactsOptions) {
	tok := *theme.TokensOf().Peek()
	sourceHeading := panelText("threadPanelArtifactsSource", nil)
	sourceLabel := artifactSourceLabel(item, currentSession)
	updatedLabel := panelText("threadPanelArtifactsUpdated", nil)
	sizeLabel := panelText("threadPanelArtifactsSize", nil)
	pathLabel := panelText("threadPanelArtifactsPath", nil)
	copyLabel := panelText("threadPanelCopyPath", nil)
	jumpLabel := panelText("threadPanelArtifactsJumpToTurn", nil)
	siblingsLabel := panelText("threadPanelArtifactsSiblings", nil)

	descItems := make([]descriptions.DescriptionItem, 0, 4)
	descItems = append(descItems, descriptions.DescriptionItem{
		ID:         "source",
		Label:      prop.Str(sourceHeading),
		Value:      prop.Str(sourceLabel),
		Detail:     prop.Str(item.TurnExcerpt),
		SingleLine: true,
	})
	if hasRev && !rev.UpdatedAt.IsZero() {
		updatedAt := rev.UpdatedAt
		descItems = append(descItems, descriptions.DescriptionItem{
			ID:         "updated",
			Label:      prop.Str(updatedLabel),
			SingleLine: true,
			Content: func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.Gap(theme.SpaceInline)).Children(func() {
					ui.Text(updatedAt.Format("2006-01-02 15:04")).Style(s.FontSize(tok.Typography.Label), s.FontFeatures("tnum"), s.TextColor(tok.Text.Primary), s.SingleLine(true))
					if !now.IsZero() {
						timer.RelativeTime(
							func() time.Time { return updatedAt },
							func() time.Time { return now },
							timer.RelativeTimeOptions{
								Label: prop.Str(updatedLabel),
							},
						).Key("prov-reltime").Style(s.AlignSelf(s.Center))
					}
				})
			},
		})
	}
	if hasRev && rev.SizeLabel != "" {
		descItems = append(descItems, descriptions.DescriptionItem{
			ID:         "size",
			Label:      prop.Str(sizeLabel),
			Value:      prop.Str(rev.SizeLabel),
			SingleLine: true,
		})
	}
	if hasRev && rev.Path != "" {
		revPath := rev.Path
		itemID := item.ID
		descItems = append(descItems, descriptions.DescriptionItem{
			ID:         "path",
			Label:      prop.Str(pathLabel),
			SingleLine: true,
			Content: func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
					descriptions.PathValue(revPath, descriptions.PathValueOptions{Compact: true}).Key("prov-path").Style(s.Grow(1))
					button.CopyButton(copyLabel+": "+revPath, revPath, button.CopyButtonOptions{
						Style: button.Style{
							Variant:  button.Quiet,
							Size:     button.Mini,
							IconOnly: true,
						},
					}).Key(threadPanelHashKey("art-copy-prov-", itemID, activeID)).Style(s.AlignSelf(s.Center)).Style(s.NoShrink(true))
				})
			},
		})
	}

	frame := ui.Column().Key("provenance-card").Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceMicro, theme.SpaceTight))
	frame.Style(tok.PanelStyle()).Children(func() {
		card.ExpandableCard(fieldSignal(state.ProvenanceOpen), card.ExpandableCardOptions{
			Title:             prop.Str(sourceHeading),
			Flat:              true,
			LeadingDisclosure: true,
			Summary: func() {
				ui.Text(sourceLabel).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.Ellipsis("…"))
			},
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight), s.Padding(theme.SpaceMicro, 0)).Children(func() {
				descriptions.Descriptions(descItems, descriptions.Options{
					Label:      prop.Str(sourceHeading),
					Compact:    true,
					LabelWidth: artifactsProvenanceLabelWidth,
				}).Key("provenance-desc")
				if item.SourceTurnID != "" {
					itemID := item.ID
					turnID := item.SourceTurnID
					onPanelClick(button.Button(jumpLabel, button.Options{
						Style: button.Style{
							Variant: button.Quiet,
							Size:    button.Compact,
						},
						Icon: icons.MessageSquare,
					}).Disabled(o.OnJumpToTurn == nil).Key("jump-to-turn").Style(s.AlignSelf(s.Start)), func() {
						if o.OnJumpToTurn != nil {
							o.OnJumpToTurn(itemID, turnID)
						}
					})
				}
				if len(siblings) > 0 {
					ui.Column().Key("siblings").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
						ui.Text(siblingsLabel).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(tok.Text.Muted))
						ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(theme.SpaceMicro), s.Align(s.Center)).Children(func() {
							for _, sib := range siblings {
								sibID := sib.ID
								onPanelClick(button.Button(sib.Title, button.Options{
									Style: button.Style{
										Variant: button.Neutral,
										Size:    button.Compact,
										Pill:    true,
									},
									Icon: func() *ui.SVG { return artifactKindIcon(sib.Kind) },
								}).Key(threadPanelSafeKey("sibling-", sibID)), func() {
									defer state.Refresh()
									changed := state.SelectedID != sibID
									state.SelectedID = sibID
									state.DetailOpen = true
									if changed {
										scrollState(&state.PreviewScroll).ScrollTo(0, 0)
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
		}).Key("provenance-disclosure").Style(s.BorderWidth(0))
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
