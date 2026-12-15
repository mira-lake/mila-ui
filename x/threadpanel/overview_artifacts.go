package threadpanel

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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

func renderOverviewArtifactDetails(state *OverviewState, data OverviewData, art Artifact, pop *overviewArtifactPopover, open *ui.Signal[bool]) {
	c := ui.Current()
	tokens := theme.TokensOf()
	activeVer := resolveOverviewArtifactVersion(state, art)
	options := make([]picker.SelectOption, 0, len(art.Revisions))
	var revision ArtifactRevision
	for i, rev := range art.Revisions {
		options = append(options, picker.SelectOption{ID: rev.ID, Label: versionTag(rev.ID, i)})
		if rev.ID == activeVer {
			revision = rev
		}
	}
	if activeVer != "" && art.ID != "" {
		state.ArtifactVersions[art.ID] = activeVer
	}

	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight), s.Align(s.Center)).Children(func() {
		ui.Icon(artifactKindIcon(art.Kind)).Style(s.Width(16), s.Height(16), s.NoShrink(true), paintutil.MutedText(tokens))
		ui.Text(art.Title).Style(paintutil.BodySize(tokens), s.FontWeight(500), s.MinWidth(0), s.Grow(1))
		bindPanelClick(button.IconButton(i18n.Live(c, "threadPanelOverviewCloseArtifactDetails"), icons.X(), button.Style{
			Variant: button.Quiet,
			Size:    button.Small,
		}).Key("close-details").Style(s.Width(overviewRowActionWidth), s.Height(overviewRowActionWidth)), func() {
			open.Set(false)
			if pop.anchor.Valid() {
				pop.anchor.Focus()
			}
		})
	})

	versionID := ui.NewSignal(activeVer)
	updatedText := ""
	if !revision.UpdatedAt.IsZero() {
		updatedText = revision.UpdatedAt.Format("2006-01-02 15:04")
	}
	descItems := []descriptions.DescriptionItem{
		{
			ID: "version", Label: i18n.Live(c, "threadPanelArtifactsVersion"), SingleLine: true,
			Content: func() {
				picker.Select(versionID, options, picker.SelectOptions{
					Label:        i18n.Live(c, "threadPanelArtifactsVersion"),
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
			ID: "source", Label: i18n.Live(c, "threadPanelArtifactsSource"), SingleLine: true,
			Content: func() {
				if art.SourceAgent == "" {
					ui.Text(i18n.Live(c, "threadPanelOverviewCurrentThread")).Style(paintutil.LabelSize(tokens))
					return
				}
				if collab, ok := overviewFindCollaborator(data.Collaborators, art.SourceAgent); ok {
					bindPanelClick(button.Button(collab.Title, button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).Style(
						s.Padding(0),
						s.Height(overviewRowActionWidth),
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Justify(s.Start),
						s.TextColor(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Brand.Text })),
					).Label(i18n.Live(c, "threadPanelOverviewLocateArtifactSource")).Tooltip(collab.Title), func() {
						defer state.Refresh()
						pop.open = false
						state.RevealCollaborator(data.Collaborators, collab.ID)
					})
					return
				}
				ui.Text(art.SourceAgent).Style(paintutil.LabelSize(tokens))
			},
		},
	}
	if updatedText != "" {
		descItems = append(descItems, descriptions.DescriptionItem{
			ID: "updated", Label: i18n.Live(c, "threadPanelOverviewUpdated"), SingleLine: true, Value: prop.Str(updatedText),
		})
	}
	if revision.Path != "" {
		revPath := revision.Path
		descItems = append(descItems, descriptions.DescriptionItem{
			ID: "path", Label: i18n.Live(c, "threadPanelOverviewArtifactLocation"), SingleLine: true,
			Content: func() {
				overviewPath(revPath, i18n.Live(c, "threadPanelOverviewCopyArtifactPath"))
			},
		})
	}
	descriptions.Descriptions(descItems, descriptions.Options{
		Label:      i18n.Live(c, "threadPanelOverviewArtifactDetails"),
		Compact:    true,
		LabelWidth: 76,
	})
}

func renderOverviewArtifacts(state *OverviewState, peekData func() OverviewData, prepGen *ui.Signal[uint64], o OverviewOptions) {
	c := ui.Current()
	tokens := theme.TokensOf()
	monoFont := func() string { return tokens.Get().Typography.MonoFont }
	hasArtifacts := ui.NewMemo(func() bool {
		prepGen.Get()
		d := peekData()
		return len(d.Artifacts) > 0 || o.OnOpenArtifacts != nil
	})

	ui.Show(hasArtifacts, func() {
		title := i18n.Live(c, "threadPanelArtifactsTitle")
		searchOpen := ui.NewMemo(func() bool {
			state.changes()
			return o.OnOpenArtifacts == nil && state.ArtifactSearch
		})

		mount.KeyedBool(searchOpen.Get, func(searching bool) {
			var actions func()
			revealActions := !searching
			if o.OnOpenArtifacts != nil {
				revealActions = false
				actions = func() {
					overviewDrillButton(func() string {
						return panelTextIn(c, "threadPanelOverviewOpenSection", map[string]any{"section": title()})
					}, o.OnOpenArtifacts)
				}
			} else {
				actions = func() {
					overviewSearchAction(state,
						state.Open["artifacts"],
						&state.ArtifactSearch,
						&state.ArtifactQuery,
						&state.artQueryField,
						&state.artSearchButton,
						i18n.Live(c, "threadPanelOverviewSearchArtifacts"),
						i18n.Live(c, "threadPanelOverviewCloseArtifactsSearch"),
					)
				}
			}

			renderOverviewSection(state, "artifacts", title, func() int {
				prepGen.Get()
				return len(peekData().Artifacts)
			}, revealActions, actions, func() {
				query := state.bindString(&state.ArtifactQuery)
				if searching {
					searchLabel := i18n.Live(c, "threadPanelOverviewSearchArtifacts")
					ed := input.SearchInput(query, input.SearchOptions{
						Label:       searchLabel,
						Placeholder: searchLabel,
						Size:        button.Small,
						HideIcon:    true,
					})
					ed.Key("artifact-query").Ref(&state.artQueryField)
					ui.OnCleanup(func() {
						if state.artQueryField == ed.Element {
							state.artQueryField = ui.Element{}
						}
					})
					flushFocus := func() {
						if state.pendingSearch == &state.artQueryField {
							state.pendingSearch = nil
							focusWhenMounted(ed.Element)
						}
					}
					flushFocus()
					readers.WatchUint64(func() uint64 { return state.changes() }, func(_, _ uint64) {
						flushFocus()
					})
					onEmptySearchEscape(ed, query, func() {
						state.ArtifactSearch = false
						if state.artSearchButton.Valid() {
							state.artSearchButton.Focus()
						}
						state.Refresh()
					})
				}
				ui.DynamicOn(func() any {
					return struct {
						gen    uint64
						q      string
						locale string
					}{prepGen.Get(), query.Get(), c.Locale()}
				}, func(v any) {
					key := v.(struct {
						gen    uint64
						q      string
						locale string
					})
					data := peekData()
					detailsLabel := panelTextFor(key.locale, "threadPanelOverviewArtifactDetails", nil)
					needle := ""
					if o.OnOpenArtifacts == nil {
						needle = threadcore.NormalizeQuery(key.q)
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
						verIdx := 0
						for i, r := range art.Revisions {
							if r.ID == ver {
								verIdx = i
								break
							}
						}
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
								verLabel := versionTag(ver, verIdx)
								trailing = func() {
									ui.Text(verLabel).
										Style(
											s.Padding(0, 6),
											s.Height(20),
											s.MinWidth(28),
											s.Font(monoFont),
											paintutil.MicroSize(tokens),
											s.FontWeight(500),
											s.FontFeatures("tnum"),
											paintutil.MutedText(tokens),
											s.SingleLine(true),
											s.NoShrink(true),
										)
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
							verLabel := versionTag(ver, verIdx)
							trailing = func() {
								toggle := func() {
									defer state.Refresh()
									if pop.open {
										pop.open = false
									} else {
										state.OpenArtifactDetails(art.ID)
									}
								}
								open := state.bindBool(&pop.open)
								anchor := bindPanelClick(button.Button(verLabel, button.Options{
									Style: button.Style{Variant: button.Quiet, Size: button.Small},
								}).Ref(&pop.anchor).
									Label(detailsLabel+": "+art.Title).
									Description(detailsLabel).
									Style(
										s.Padding(0, 6),
										s.Height(20),
										s.MinWidth(28),
										s.Radius(func() float32 { return tokens.Get().Radius.Small }),
										s.Font(monoFont),
										paintutil.MicroSize(tokens),
										s.FontWeight(500),
										s.FontFeatures("tnum"),
										s.Dynamic(func() s.Attr {
											itemTok := tokens.Get()
											active := open.Get()
											hover := s.Hover(s.TextColor(itemTok.Text.Primary), s.BorderColor(itemTok.Border.Strong))
											if itemTok.Traits.StrokeElevation {
												edge := itemTok.Border.Subtle
												ink := itemTok.Text.Muted
												if active {
													edge = itemTok.Text.Muted
													ink = itemTok.Text.Primary
												}
												return s.Of(s.BorderWidth(1), s.BorderColor(edge), s.Background(s.Transparent), s.TextColor(ink), hover)
											}
											if active {
												return s.Of(s.Background(itemTok.Surface.Hover), s.BorderWidth(1), s.BorderColor(itemTok.Border.Strong), s.TextColor(itemTok.Text.Primary), hover)
											}
											return s.Of(s.Background(itemTok.Surface.Subtle), s.BorderWidth(1), s.BorderColor(itemTok.Border.Hairline), s.TextColor(itemTok.Text.Muted), hover)
										}),
									), toggle).OnShortcut(0, ui.KeyEnter, toggle)
								ui.OnCleanup(func() {
									if pop.anchor == anchor {
										pop.anchor = ui.Element{}
									}
								})
								anchor.Tooltip(func() string {
									if open.Get() {
										return ""
									}
									return detailsLabel
								})
								surface.PopoverWith(anchor, open, surface.PopoverOptions{
									Label: prop.Str(detailsLabel),
									Configure: func(p ui.Element) {
										p.Style(paintutil.CardRadius(tokens)).TabStop(true).FocusRing(false)
										if pop.focus {
											p.AutoFocus()
											pop.focus = false
										}
									},
									OnDismiss: func() {
										if pop.anchor.Valid() {
											pop.anchor.Focus()
										}
									},
									Width:   360,
									Padding: theme.SpaceControl,
									Gap:     theme.SpaceTight,
								}, func() {
									renderOverviewArtifactDetails(state, data, art, pop, open)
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
							Label:         title,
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
			})
		})
	})
}
