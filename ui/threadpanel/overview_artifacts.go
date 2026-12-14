package threadpanel

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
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

func renderOverviewArtifactDetails(state *OverviewState, data OverviewData, art Artifact, pop *overviewArtifactPopover, open *ui.Signal[bool], reduced bool) {
	tok := *theme.TokensOf().Peek()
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

	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight), s.Align(s.Center)).Children(func() {
		ui.Icon(artifactKindIcon(art.Kind)).Style(s.Width(16), s.Height(16), s.NoShrink(true), s.TextColor(tok.Text.Muted))
		ui.Text(art.Title).Style(s.FontSize(tok.Typography.Body), s.FontWeight(500), s.MinWidth(0), s.Grow(1))
		onPanelClick(button.IconButton(panelText("threadPanelOverviewCloseArtifactDetails", nil), icons.X(), button.Style{
			Variant: button.Quiet,
			Size:    button.Small,
		}).Key("close-details").Style(s.Width(overviewRowActionWidth), s.Height(overviewRowActionWidth)), func() {
			open.Set(false)
			pop.anchor.Focus()
		})
	})

	versionID := ui.NewSignal(activeVer)
	updatedText := ""
	if !revision.UpdatedAt.IsZero() {
		updatedText = revision.UpdatedAt.Format("2006-01-02 15:04")
	}
	descItems := []descriptions.DescriptionItem{
		{
			ID: "version", Label: func() string { return panelText("threadPanelArtifactsVersion", nil) }, SingleLine: true,
			Content: func() {
				picker.Select(versionID, options, picker.SelectOptions{
					Label:        prop.Str(panelText("threadPanelArtifactsVersion", nil)),
					Variant:      picker.SelectMinimal,
					FlushLeading: true,
					OnChange: func() {
						defer state.Refresh()
						state.ArtifactVersions[art.ID] = versionID.Peek()
					},
				})
			},
		},
		{
			ID: "source", Label: func() string { return panelText("threadPanelArtifactsSource", nil) }, SingleLine: true,
			Content: func() {
				if art.SourceAgent == "" {
					ui.Text(panelText("threadPanelOverviewCurrentThread", nil)).Style(s.FontSize(tok.Typography.Label))
					return
				}
				if collab, ok := overviewFindCollaborator(data.Collaborators, art.SourceAgent); ok {
					onPanelClick(button.Button(collab.Title, button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).Style(s.Padding(0)).Style(s.Height(overviewRowActionWidth)).Style(s.Width(s.Fill)).Style(s.MinWidth(0)).Style(s.Justify(s.Start)).Style(s.TextColor(tok.Brand.Text)).
						Label(panelText("threadPanelOverviewLocateArtifactSource", nil)).
						Tooltip(collab.Title), func() {
						defer state.Refresh()
						pop.open = false
						state.RevealCollaborator(data.Collaborators, collab.ID)
					})
					return
				}
				ui.Text(art.SourceAgent).Style(s.FontSize(tok.Typography.Label))
			},
		},
	}
	if updatedText != "" {
		descItems = append(descItems, descriptions.DescriptionItem{
			ID: "updated", Label: func() string { return panelText("threadPanelOverviewUpdated", nil) }, SingleLine: true, Value: prop.Str(updatedText),
		})
	}
	if revision.Path != "" {
		descItems = append(descItems, descriptions.DescriptionItem{
			ID: "path", Label: func() string { return panelText("threadPanelOverviewArtifactLocation", nil) }, SingleLine: true,
			Content: func() {
				overviewPath(revision.Path, panelText("threadPanelOverviewCopyArtifactPath", nil), reduced)
			},
		})
	}
	descriptions.Descriptions(descItems, descriptions.Options{
		Label:      func() string { return panelText("threadPanelOverviewArtifactDetails", nil) },
		Compact:    true,
		LabelWidth: 76,
	})
}

func renderOverviewArtifacts(state *OverviewState, data OverviewData, o OverviewOptions, reduced bool) {
	title := panelText("threadPanelArtifactsTitle", nil)
	detailsLabel := panelText("threadPanelOverviewArtifactDetails", nil)

	var actions func()
	revealActions := !state.ArtifactSearch
	if o.OnOpenArtifacts != nil {
		revealActions = false
		actions = func() {
			overviewDrillButton(panelText("threadPanelOverviewOpenSection", map[string]any{"section": title}), o.OnOpenArtifacts, reduced)
		}
	} else {
		actions = func() {
			overviewSearchAction(state,

				state.Open["artifacts"],
				&state.ArtifactSearch,
				&state.ArtifactQuery,
				&state.artQueryField,
				&state.artSearchButton,
				panelText("threadPanelOverviewSearchArtifacts", nil),
				panelText("threadPanelOverviewCloseArtifactsSearch", nil),
				reduced,
			)
		}
	}

	renderOverviewSection(state, "artifacts", title, len(data.Artifacts), revealActions, actions, func() {
		query := fieldSignal(&state.ArtifactQuery)
		if o.OnOpenArtifacts == nil && state.ArtifactSearch {
			searchLabel := panelText("threadPanelOverviewSearchArtifacts", nil)
			ed := input.SearchInput(query, input.SearchOptions{
				Label:       prop.Str(searchLabel),
				Placeholder: prop.Str(searchLabel),
				Size:        button.Small,
				HideIcon:    true,
			})
			ed.Key("artifact-query").Ref(&state.artQueryField)
			if state.pendingSearch == &state.artQueryField {
				state.pendingSearch = nil
				focusWhenMounted(ed.Element)
			}
			onEmptySearchEscape(ed, query, func() {
				state.ArtifactSearch = false
				state.artSearchButton.Focus()
				state.Refresh()
			})
		}
		ui.DynamicOn(query.Get, func(q string) {
			needle := ""
			if o.OnOpenArtifacts == nil {
				needle = threadcore.NormalizeQuery(q)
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
							itemTok := *theme.TokensOf().Peek()
							ui.Text(verLabel).
								Style(s.Padding(0, 6), s.Height(20), s.MinWidth(28), s.Font(itemTok.Typography.MonoFont), s.FontSize(itemTok.Typography.Micro), s.FontWeight(500), s.FontFeatures("tnum"), s.TextColor(itemTok.Text.Muted), s.SingleLine(true), s.NoShrink(true))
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
							defer state.Refresh()
							if pop.open {
								pop.open = false
							} else {
								state.OpenArtifactDetails(art.ID)
							}
						}
						itemTok := *theme.TokensOf().Peek()
						black := itemTok.Traits.StrokeElevation
						anchor := onPanelClick(button.Button(verLabel, button.Options{
							Style: button.Style{Variant: button.Quiet, Size: button.Small},
						}).Ref(&pop.anchor).
							Label(detailsLabel+": "+art.Title).Description(detailsLabel).Style(s.Padding(0, 6)).Style(s.Height(20)).Style(s.MinWidth(28)).Style(s.Radius(itemTok.Radius.Small)).Style(s.Font(itemTok.Typography.MonoFont)).Style(s.FontSize(itemTok.Typography.Micro)).Style(s.FontWeight(500)).Style(s.FontFeatures("tnum")).Style(s.TextColor(itemTok.Text.Muted)), toggle).OnShortcut(0, ui.KeyEnter, toggle)
						active := pop.open
						anchor.Style(s.Hover(s.TextColor(itemTok.Text.Primary), s.BorderColor(itemTok.Border.Strong)))
						if black {
							edge := itemTok.Border.Subtle
							if active {
								edge = itemTok.Text.Muted
								anchor.Style(s.TextColor(itemTok.Text.Primary))
							}
							anchor.Style(s.BorderWidth(1), s.BorderColor(edge)).Style(s.Background(s.Transparent))
						} else if active {
							anchor.Style(s.Background(itemTok.Surface.Hover)).Style(s.BorderWidth(1), s.BorderColor(itemTok.Border.Strong)).Style(s.TextColor(itemTok.Text.Primary))
						} else {
							anchor.Style(s.Background(itemTok.Surface.Subtle)).Style(s.BorderWidth(1), s.BorderColor(itemTok.Border.Hairline))
						}
						if !pop.open {
							anchor.Tooltip(detailsLabel)
						}
						open := fieldSignal(&pop.open)
						surface.PopoverWith(anchor, open, surface.PopoverOptions{
							Label: prop.Str(detailsLabel), Configure: func(p ui.Element) {
								p.Style(s.Radius(itemTok.Radius.Card)).TabStop(true).FocusRing(false)
								if pop.focus {
									p.AutoFocus()
									pop.focus = false
								}
							}, OnDismiss: func() { pop.anchor.Focus() },
							Width:   360,
							Padding: theme.SpaceControl,
							Gap:     theme.SpaceTight,
						}, func() {
							renderOverviewArtifactDetails(state, data, art, pop, open, reduced)
						})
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
			ui.Column().Key("artifact-list").Style(s.MinWidth(0), s.Margin(0, -theme.SpaceInline)).Children(func() {
				list.List(&state.artifactList, items, list.Options{
					Label:         prop.Str(title),
					TrailingWidth: 36,
					SelectedID:    prop.Str(state.ArtifactSelected),
					EmptyMessage:  panelTextLive("threadPanelOverviewNoArtifacts", nil),
					Limit:         func() int { return artLimit },
					Expanded:      prop.Flag(state.Expanded["artifacts"]),
					MoreLabel:     panelTextLive("threadPanelMoreItems", map[string]any{"count": max(0, len(items)-artLimit)}),
					LessLabel:     panelTextLive("threadPanelLessItems", nil),
					OnSelect: func(id string) {
						defer state.Refresh()
						if _, isAnon := anonRows[id]; isAnon {
							return
						}
						state.ArtifactSelected = id
					},
					OnActivate: func(id string) {
						defer state.Refresh()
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
		})
	}, reduced)
}
