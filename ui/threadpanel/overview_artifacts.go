package threadpanel

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func resolveOverviewArtifactVersion(state *OverviewState, art Artifact) string {
	var selected map[string]string
	if state != nil {
		selected = state.ArtifactVersions
	}
	return threadcore.ResolveSelectedVersionID(art.ID, len(art.Revisions), func(i int) string {
		return art.Revisions[i].ID
	}, selected)
}

func renderOverviewArtifactDetails(c *ui.Context, state *OverviewState, data OverviewData, art Artifact, pop *overviewArtifactPopover, reduced bool) {
	tok := theme.TokensOf(c)
	activeVer := resolveOverviewArtifactVersion(state, art)
	options := make([]picker.SelectOption, 0, len(art.Revisions))
	var revision ArtifactRevision
	for _, rev := range art.Revisions {
		options = append(options, picker.SelectOption{ID: rev.ID, Label: "v" + rev.ID})
		if rev.ID == activeVer {
			revision = rev
		}
	}
	if activeVer != "" && art.ID != "" {
		state.ArtifactVersions[art.ID] = activeVer
	}

	ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, artifactKindIcon(art.Kind)).Size(16, 16).Shrink(0).TextColor(tok.Text.Muted)
		ui.Text(c, art.Title).FontSize(tok.Typography.Body).FontWeight(500).MinWidth(0).Grow(1)
		button.IconButton(c.Key("close-details"), panelText(c, "threadPanelOverviewCloseArtifactDetails", nil), icons.X(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Small,
			ReduceMotion: reduced,
		}).Size(overviewRowActionWidth, overviewRowActionWidth).OnClick(func() {
			pop.open = false
			pop.anchor.Focus(c)
		})
	})

	versionID := activeVer
	updatedText := ""
	if !revision.UpdatedAt.IsZero() {
		updatedText = revision.UpdatedAt.Format("2006-01-02 15:04")
	}
	descItems := []descriptions.DescriptionItem{
		{
			ID: "version", Label: panelText(c, "threadPanelArtifactsVersion", nil), SingleLine: true,
			Content: func() {
				picker.Select(c, &versionID, options, picker.SelectOptions{
					Label:        panelText(c, "threadPanelArtifactsVersion", nil),
					Variant:      picker.SelectMinimal,
					FlushLeading: true,
					OnChange: func() {
						state.ArtifactVersions[art.ID] = versionID
					},
				})
			},
		},
		{
			ID: "source", Label: panelText(c, "threadPanelArtifactsSource", nil), SingleLine: true,
			Content: func() {
				if art.SourceAgent == "" {
					ui.Text(c, panelText(c, "threadPanelOverviewCurrentThread", nil)).FontSize(tok.Typography.Label)
					return
				}
				if collab, ok := overviewFindCollaborator(data.Collaborators, art.SourceAgent); ok {
					button.Button(c, collab.Title, button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: reduced},
					}).Padding(0).Height(overviewRowActionWidth).FillWidth().MinWidth(0).Justify(ui.Start).
						TextColor(tok.Brand.Text).
						Label(panelText(c, "threadPanelOverviewLocateArtifactSource", nil)).
						Tooltip(collab.Title).
						OnClick(func() {
							pop.open = false
							state.RevealCollaborator(data.Collaborators, collab.ID)
						})
					return
				}
				ui.Text(c, art.SourceAgent).FontSize(tok.Typography.Label)
			},
		},
	}
	if updatedText != "" {
		descItems = append(descItems, descriptions.DescriptionItem{
			ID: "updated", Label: panelText(c, "threadPanelOverviewUpdated", nil), SingleLine: true, Value: updatedText,
		})
	}
	if revision.Path != "" {
		descItems = append(descItems, descriptions.DescriptionItem{
			ID: "path", Label: panelText(c, "threadPanelOverviewArtifactLocation", nil), SingleLine: true,
			Content: func() {
				overviewPath(c, revision.Path, panelText(c, "threadPanelOverviewCopyArtifactPath", nil), reduced)
			},
		})
	}
	descriptions.Descriptions(c, descriptions.Options{
		Label:      panelText(c, "threadPanelOverviewArtifactDetails", nil),
		Compact:    true,
		LabelWidth: 76,
		Items:      descItems,
	})
}

func renderOverviewArtifacts(c *ui.Context, state *OverviewState, data OverviewData, o OverviewOptions, reduced bool) {
	title := panelText(c, "threadPanelArtifactsTitle", nil)
	detailsLabel := panelText(c, "threadPanelOverviewArtifactDetails", nil)

	var actions func()
	revealActions := !state.ArtifactSearch
	if o.OnOpenArtifacts != nil {
		revealActions = false
		actions = func() {
			overviewDrillButton(c, panelText(c, "threadPanelOverviewOpenSection", map[string]any{"section": title}), o.OnOpenArtifacts, reduced)
		}
	} else {
		actions = func() {
			overviewSearchAction(
				c,
				state.Open["artifacts"],
				&state.ArtifactSearch,
				&state.ArtifactQuery,
				&state.artQueryField,
				&state.artSearchButton,
				panelText(c, "threadPanelOverviewSearchArtifacts", nil),
				panelText(c, "threadPanelOverviewCloseArtifactsSearch", nil),
				reduced,
			)
		}
	}

	renderOverviewSection(c, state, "artifacts", title, len(data.Artifacts), revealActions, actions, func() {
		if o.OnOpenArtifacts == nil && state.ArtifactSearch {
			searchLabel := panelText(c, "threadPanelOverviewSearchArtifacts", nil)
			ed := input.SearchInput(c.Key("artifact-query"), &state.ArtifactQuery, input.SearchOptions{
				Label:        searchLabel,
				Placeholder:  searchLabel,
				Size:         button.Small,
				HideIcon:     true,
				ReduceMotion: reduced,
			}).Bind(&state.artQueryField)
			if state.ArtifactQuery == "" {
				ed.OnShortcut(0, ui.KeyEscape, func() {
					state.ArtifactSearch = false
					state.ArtifactQuery = ""
					state.artSearchButton.Focus(c)
				})
			}
		}

		needle := ""
		if o.OnOpenArtifacts == nil {
			needle = threadcore.NormalizeQuery(state.ArtifactQuery)
		}
		artifactByID := make(map[string]Artifact, len(data.Artifacts))
		for _, artifact := range data.Artifacts {
			if artifact.ID != "" {
				artifactByID[artifact.ID] = artifact
			}
		}
		var anonRows map[string]struct{}
		items := make([]list.Item, 0, len(data.Artifacts))
		for idx, artifact := range data.Artifacts {
			art := artifact
			if needle != "" {
				matched := threadcore.ContainsFold(art.Title, needle)
				for i := 0; !matched && i < len(art.Revisions); i++ {
					matched = threadcore.ContainsFold(art.Revisions[i].Path, needle)
				}
				if !matched {
					continue
				}
			}
			ver := resolveOverviewArtifactVersion(state, art)
			if art.ID == "" {
				rowKey := "anon:" + strconv.Itoa(idx)
				for _, exists := artifactByID[rowKey]; exists; _, exists = artifactByID[rowKey] {
					rowKey += "_"
				}
				if anonRows == nil {
					anonRows = make(map[string]struct{})
				}
				anonRows[rowKey] = struct{}{}
				var trailing func()
				if ver != "" {
					verLabel := "v" + ver
					trailing = func() {
						itemTok := theme.TokensOf(c)
						ui.Text(c, verLabel).
							Padding(0, 6).Height(20).MinWidth(28).
							Font(itemTok.Typography.MonoFont).FontSize(itemTok.Typography.Micro).FontWeight(500).FontFeatures("tnum").
							TextColor(itemTok.Text.Muted).SingleLine().Shrink(0)
					}
				}
				items = append(items, list.Item{
					ID:       rowKey,
					Title:    art.Title,
					Icon:     artifactKindIcon(art.Kind),
					Trailing: trailing,
				})
				continue
			}
			pop := state.popoverFor(art.ID)
			if ver != "" {
				state.ArtifactVersions[art.ID] = ver
			} else {
				delete(state.ArtifactVersions, art.ID)
			}
			var trailing func()
			if ver != "" {
				verLabel := "v" + ver
				trailing = func() {
					toggle := func() {
						if pop.open {
							pop.open = false
						} else {
							state.OpenArtifactDetails(art.ID)
						}
					}
					itemTok := theme.TokensOf(c)
					black := itemTok.Traits.StrokeElevation
					anchor := button.Button(c, verLabel, button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: reduced},
					}).Bind(&pop.anchor).
						Label(detailsLabel+": "+art.Title).Description(detailsLabel).
						Padding(0, 6).Height(20).MinWidth(28).Radius(itemTok.Radius.Small).
						Font(itemTok.Typography.MonoFont).FontSize(itemTok.Typography.Micro).FontWeight(500).FontFeatures("tnum").
						TextColor(itemTok.Text.Muted).
						OnClick(toggle).OnShortcut(0, ui.KeyEnter, toggle)
					active := pop.open || anchor.Hovered() || anchor.FocusVisible()
					if black {
						edge := itemTok.Border.Subtle
						if active {
							edge = itemTok.Text.Muted
							anchor.TextColor(itemTok.Text.Primary)
						}
						anchor.Border(1, edge).Background(ui.Transparent)
					} else if active {
						anchor.Background(itemTok.Surface.Hover).Border(1, itemTok.Border.Strong).TextColor(itemTok.Text.Primary)
					} else {
						anchor.Background(itemTok.Surface.Subtle).Border(1, itemTok.Border.Hairline)
					}
					if !pop.open {
						anchor.Tooltip(detailsLabel)
					}
					c.Key(threadPanelSafeKey("art-pop-", art.ID))
					popup := surface.PopoverWith(c, anchor, &pop.open, surface.PopoverOptions{
						Width:   360,
						Padding: theme.SpaceControl,
						Gap:     theme.SpaceTight,
					}, func() {
						renderOverviewArtifactDetails(c, state, data, art, pop, reduced)
					})
					if popup.Valid() {
						popup.MaxWidthPercent(100).Radius(itemTok.Radius.Card).Label(detailsLabel).TabStop(true).FocusRing(false)
						// Focus belongs to the open overlay, so Escape does not also
						// reach the expandable section under the original title.
						if pop.focus {
							popup.Focus()
							pop.focus = false
						}
					}
					if popup.Dismissed() && !popup.PressedOutside() {
						pop.anchor.Focus(c)
					}
				}
			}
			items = append(items, list.Item{
				ID:       art.ID,
				Title:    art.Title,
				Icon:     artifactKindIcon(art.Kind),
				Trailing: trailing,
			})
		}

		artLimit := 0
		if o.FitViewport && !state.ArtifactSearch && state.autoArtifactsLimit > 0 && state.autoArtifactsLimit < len(items) && !state.Expanded["artifacts"] {
			artLimit = state.autoArtifactsLimit
		}
		ui.Column(c.Key("artifact-list")).MinWidth(0).Margin(0, -theme.SpaceInline).Children(func() {
			list.List(c, &state.artifactList, items, list.Options{
				Label:         title,
				TrailingWidth: 36,
				SelectedID:    state.ArtifactSelected,
				EmptyMessage:  panelText(c, "threadPanelOverviewNoArtifacts", nil),
				Limit:         artLimit,
				Expanded:      state.Expanded["artifacts"],
				MoreLabel:     panelText(c, "threadPanelMoreItems", map[string]any{"count": max(0, len(items)-artLimit)}),
				LessLabel:     panelText(c, "threadPanelLessItems", nil),
				OnSelect: func(id string) {
					if _, isAnon := anonRows[id]; isAnon {
						return
					}
					state.ArtifactSelected = id
				},
				OnActivate: func(id string) {
					if _, isAnon := anonRows[id]; isAnon {
						return
					}
					art, ok := artifactByID[id]
					if !ok {
						return
					}
					resolvedVer := resolveOverviewArtifactVersion(state, art)
					if o.OnOpenArtifact != nil {
						o.OnOpenArtifact(id, resolvedVer)
						return
					}
					if resolvedVer != "" {
						state.OpenArtifactDetails(id)
					}
				},
				OnExpandedChange: func(value bool) {
					state.Expanded["artifacts"] = value
					if value {
						state.userToggled["artifacts"] = true
					}
				},
			})
		})
	}, reduced)
}
