package threadpanel

import (
	"slices"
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

// Version is part of the activation target. A version swap retires
// the previous title and details button, including any pending press.
type overviewArtifactRowStruct struct {
	rowKey  string
	id      string
	title   string
	kind    ArtifactKind
	version overviewArtifactVersion
}

type overviewArtifactVersion struct {
	ver    string
	verIdx int
}

type overviewArtifactsLive struct {
	locale        string
	rows          []overviewArtifactRowStruct
	artifactByID  map[string]Artifact
	collaborators []OverviewCollaborator
	selected      string
	artLimit      int
	expanded      bool
}

type overviewArtifactsStruct struct {
	locale string
	rows   []overviewArtifactRowStruct
}

func sameOverviewArtifactsStruct(a, b *overviewArtifactsStruct) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.locale == b.locale && slices.Equal(a.rows, b.rows)
}

func overviewVersion(art Artifact, selected map[string]string, hint int) overviewArtifactVersion {
	revs := art.Revisions
	if id := selected[art.ID]; art.ID != "" && id != "" && hint < len(revs) && revs[hint].ID == id {
		return overviewArtifactVersion{ver: id, verIdx: hint}
	}
	// The resolver's final lookup is the selected revision or its fallback.
	var index int
	id := threadcore.ResolveSelectedVersionID(art.ID, len(revs), func(i int) string {
		index = i
		return revs[i].ID
	}, selected)
	return overviewArtifactVersion{ver: id, verIdx: index}
}

func overviewArtifactMatches(art Artifact, needle string) bool {
	if needle == "" || threadcore.ContainsFold(art.Title, needle) {
		return true
	}
	for _, r := range art.Revisions {
		if threadcore.ContainsFold(r.Path, needle) {
			return true
		}
	}
	return false
}

func (state *OverviewState) projectArtifacts(artifacts []Artifact, needle string) overviewArtifactsLive {
	artifactByID := make(map[string]Artifact, len(artifacts))
	for _, artifact := range artifacts {
		if artifact.ID != "" {
			artifactByID[artifact.ID] = artifact
		}
	}

	rows := make([]overviewArtifactRowStruct, 0, len(artifacts))
	for idx, art := range artifacts {
		if !overviewArtifactMatches(art, needle) {
			continue
		}
		var version overviewArtifactVersion
		if art.ID == "" {
			version = overviewVersion(art, nil, 0)
		} else if pop := state.artifactPopovers[art.ID]; pop != nil {
			version = pop.version
		}
		rowKey := art.ID
		if art.ID == "" {
			rowKey = "anon:" + strconv.Itoa(idx)
			for _, exists := artifactByID[rowKey]; exists; _, exists = artifactByID[rowKey] {
				rowKey += "_"
			}
		}
		rows = append(rows, overviewArtifactRowStruct{
			rowKey:  rowKey,
			id:      art.ID,
			title:   art.Title,
			kind:    art.Kind,
			version: version,
		})
	}
	return overviewArtifactsLive{rows: rows, artifactByID: artifactByID}
}

func renderOverviewArtifactDetailsLive(
	state *OverviewState,
	artLiveMemo *ui.Memo[*overviewArtifactsLive],
	artID string,
	pop *overviewArtifactPopover,
	open *ui.Signal[bool],
	onClose func(),
) {
	c := ui.Current()
	tokens := theme.TokensOf()

	type detailsSnap struct {
		locale            string
		artID             string
		title             string
		kind              ArtifactKind
		activeVer         string
		revIDs            []string
		sourceAgent       string
		sourceCollabID    string
		sourceCollabTitle string
		updatedText       string
		revPath           string
	}
	snapMemo := ui.NewMemoFunc(func() *detailsSnap {
		lv := artLiveMemo.Get()
		art, ok := lv.artifactByID[artID]
		if !ok {
			return &detailsSnap{locale: lv.locale, artID: artID}
		}
		activeVer := pop.version.ver
		revIDs := make([]string, len(art.Revisions))
		var revision ArtifactRevision
		for i, rev := range art.Revisions {
			revIDs[i] = rev.ID
			if rev.ID == activeVer {
				revision = rev
			}
		}
		updatedText := ""
		if !revision.UpdatedAt.IsZero() {
			updatedText = revision.UpdatedAt.Format("2006-01-02 15:04")
		}
		var sourceCollabID, sourceCollabTitle string
		if art.SourceAgent != "" {
			if collab, found := overviewFindCollaborator(lv.collaborators, art.SourceAgent); found {
				sourceCollabID = collab.ID
				sourceCollabTitle = collab.Title
			}
		}
		return &detailsSnap{
			locale:            lv.locale,
			artID:             art.ID,
			title:             art.Title,
			kind:              art.Kind,
			activeVer:         activeVer,
			revIDs:            revIDs,
			sourceAgent:       art.SourceAgent,
			sourceCollabID:    sourceCollabID,
			sourceCollabTitle: sourceCollabTitle,
			updatedText:       updatedText,
			revPath:           revision.Path,
		}
	}, func(a, b *detailsSnap) bool {
		if a == nil || b == nil {
			return a == b
		}
		return a.locale == b.locale &&
			a.artID == b.artID &&
			a.title == b.title &&
			a.kind == b.kind &&
			a.activeVer == b.activeVer &&
			a.sourceAgent == b.sourceAgent &&
			a.sourceCollabID == b.sourceCollabID &&
			a.sourceCollabTitle == b.sourceCollabTitle &&
			a.updatedText == b.updatedText &&
			a.revPath == b.revPath &&
			slices.Equal(a.revIDs, b.revIDs)
	})

	ui.DynamicOn(snapMemo.Get, func(ds *detailsSnap) {
		options := make([]picker.SelectOption, 0, len(ds.revIDs))
		for i, id := range ds.revIDs {
			options = append(options, picker.SelectOption{ID: id, Label: versionTag(id, i)})
		}

		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight), s.Align(s.Center)).Children(func() {
			ui.Icon(artifactKindIcon(ds.kind)).Style(s.Width(16), s.Height(16), s.NoShrink(true), paintutil.MutedText(tokens))
			ui.Text(ds.title).Style(paintutil.BodySize(tokens), s.FontWeight(500), s.MinWidth(0), s.Grow(1))
			bindPanelClick(button.IconButton(i18n.Live(c, "threadPanelOverviewCloseArtifactDetails"), icons.X(), button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			}).Key("close-details").Style(s.Width(overviewRowActionWidth), s.Height(overviewRowActionWidth)), func() {
				open.Set(false)
				if onClose != nil {
					onClose()
				}
			})
		})

		versionID := ui.NewSignal(ds.activeVer)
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
							if state.ArtifactVersions == nil {
								state.ArtifactVersions = make(map[string]string)
							}
							state.ArtifactVersions[ds.artID] = versionID.Peek()
						},
					})
				},
			},
			{
				ID: "source", Label: i18n.Live(c, "threadPanelArtifactsSource"), SingleLine: true,
				Content: func() {
					if ds.sourceAgent == "" {
						ui.Text(i18n.Live(c, "threadPanelOverviewCurrentThread")).Style(paintutil.LabelSize(tokens))
						return
					}
					if ds.sourceCollabID != "" {
						collabID := ds.sourceCollabID
						bindPanelClick(button.Button(ds.sourceCollabTitle, button.Options{
							Style: button.Style{Variant: button.Quiet, Size: button.Small},
						}).Style(
							s.Padding(0),
							s.Height(overviewRowActionWidth),
							s.Width(s.Fill),
							s.MinWidth(0),
							s.Justify(s.Start),
							s.TextColor(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Brand.Text })),
						).Label(i18n.Live(c, "threadPanelOverviewLocateArtifactSource")).Tooltip(ds.sourceCollabTitle), func() {
							pop.open = false
							state.RevealCollaborator(artLiveMemo.Peek().collaborators, collabID)
						})
						return
					}
					ui.Text(ds.sourceAgent).Style(paintutil.LabelSize(tokens))
				},
			},
		}
		if ds.updatedText != "" {
			descItems = append(descItems, descriptions.DescriptionItem{
				ID: "updated", Label: i18n.Live(c, "threadPanelOverviewUpdated"), SingleLine: true, Value: prop.Str(ds.updatedText),
			})
		}
		if ds.revPath != "" {
			revPath := ds.revPath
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
	})
}

func renderOverviewArtifacts(state *OverviewState, query *ui.Signal[string], peekData func() OverviewData, prepGen *ui.Signal[uint64], o OverviewOptions) {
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
						"artifacts",
						&state.ArtifactSearch,
						&state.ArtifactQuery,
						&state.artQueryField,
						&state.artSearchButton,
						i18n.Live(c, "threadPanelOverviewSearchArtifacts"),
						i18n.Live(c, "threadPanelOverviewCloseArtifactsSearch"),
					)
				}
			}

			renderOverviewSection(state, prepGen, "artifacts", title, func() int {
				prepGen.Get()
				return len(peekData().Artifacts)
			}, revealActions, actions, func() {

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

				var cached overviewArtifactsLive
				var source []Artifact
				var lastQuery string
				var versions uint64
				artLiveMemo := ui.NewMemoFunc(func() *overviewArtifactsLive {
					prepGen.Get()
					locale := c.Locale()
					data := peekData()
					needle := ""
					if searching {
						needle = threadcore.NormalizeQuery(query.Get())
					}
					sameSource := len(source) == len(data.Artifacts) && (len(source) == 0 || &source[0] == &data.Artifacts[0])
					if !sameSource || versions != state.artifactVersionRev || needle != lastQuery || cached.rows == nil {
						source, lastQuery = data.Artifacts, needle
						versions = state.artifactVersionRev
						cached = state.projectArtifacts(source, needle)
					}
					live := cached
					live.locale = locale
					live.collaborators = data.Collaborators
					live.selected = state.ArtifactSelected
					if _, exists := live.artifactByID[live.selected]; !exists {
						live.selected = ""
					}
					live.expanded = state.Expanded["artifacts"]
					live.artLimit = 0
					if o.FitViewport && !searching && state.autoArtifactsLimit > 0 && state.autoArtifactsLimit < len(live.rows) {
						live.artLimit = state.autoArtifactsLimit
					}
					return &live
				}, nil)

				artStructMemo := ui.NewMemoFunc(func() *overviewArtifactsStruct {
					lv := artLiveMemo.Get()
					return &overviewArtifactsStruct{
						locale: lv.locale,
						rows:   lv.rows,
					}
				}, sameOverviewArtifactsStruct)

				artSelectedMemo := ui.NewMemo(func() string { return artLiveMemo.Get().selected })
				artLimitMemo := ui.NewMemo(func() int { return artLiveMemo.Get().artLimit })
				artExpandedMemo := ui.NewMemo(func() bool { return artLiveMemo.Get().expanded })
				artHiddenCountMemo := ui.NewMemo(func() int {
					lv := artLiveMemo.Get()
					return max(0, len(lv.rows)-lv.artLimit)
				})

				ui.DynamicOn(artStructMemo.Get, func(st *overviewArtifactsStruct) {
					detailsLabel := panelTextFor(st.locale, "threadPanelOverviewArtifactDetails", nil)
					items := make([]list.Item, 0, len(st.rows))
					for _, row := range st.rows {
						rk := row.rowKey
						artID := row.id
						artTitle := row.title
						var trailing func()
						if row.version.ver != "" {
							label := versionTag(row.version.ver, row.version.verIdx)
							if artID == "" {
								trailing = func() {
									ui.Text(label).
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
							} else {
								pop := state.artifactPopovers[artID]
								trailing = func() {
									toggle := func() {
										if state.ArtifactVersions[artID] != row.version.ver {
											return
										}
										if pop.open {
											pop.open = false
											state.Refresh()
										} else {
											state.OpenArtifactDetails(artID)
										}
									}
									open := state.bindBool(&pop.open)
									anchor := bindPanelClickWithEnter(button.Button(label, button.Options{
										Style: button.Style{Variant: button.Quiet, Size: button.Small},
									}).
										Label(detailsLabel+": "+artTitle).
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
												bg := itemTok.RestingSurface(itemTok.Surface.Subtle)
												edge := itemTok.Border.Frame
												ink := itemTok.Text.Muted
												if active {
													bg = itemTok.RestingSurface(itemTok.Surface.Hover)
													edge = itemTok.Border.FrameFocus
													ink = itemTok.Text.Primary
												}
												return s.Of(s.Background(bg), s.BorderWidth(1), s.BorderColor(edge), s.TextColor(ink), hover)
											}),
										), toggle)
									anchor.Tooltip(func() string {
										if open.Get() {
											return ""
										}
										return detailsLabel
									})
									anchorAlive := mount.Alive()
									active, winHidden := c.WindowActive(), c.WindowHidden()
									openGen := uint64(1)
									var postedGen uint64
									hadOpenerFocus := open.Peek() && (ui.Untrack(c.Root().FocusWithin) || c.FocusInOverlay())
									readers.WatchBool(open.Get, func(on, wasOn bool) {
										if on && !wasOn {
											openGen++
											hadOpenerFocus = ui.Untrack(c.Root().FocusWithin) || c.FocusInOverlay()
										}
									})
									scheduleAnchorFallback := func() {
										if hadOpenerFocus || postedGen == openGen {
											return
										}
										postedGen = openGen
										gen := openGen
										c.Post(func() {
											if !*anchorAlive || openGen != gen || open.Peek() || !anchor.Valid() {
												return
											}
											if !active.Peek() || winHidden.Peek() || c.FocusInOverlay() || ui.Untrack(c.Root().FocusWithin) {
												return
											}
											anchor.Focus(ui.FocusOptions{PreventScroll: true})
										})
									}
									surface.PopoverWith(anchor, open, surface.PopoverOptions{
										Label: prop.Str(detailsLabel),
										Configure: func(p ui.Element) {
											p.Style(paintutil.CardRadius(tokens)).TabStop(true).FocusRing(false)
											if pop.focus {
												p.AutoFocus()
												pop.focus = false
											}
										},
										OnDismiss: scheduleAnchorFallback,
										Width:     360,
										Padding:   theme.SpaceControl,
										Gap:       theme.SpaceTight,
									}, func() {
										renderOverviewArtifactDetailsLive(state, artLiveMemo, artID, pop, open, scheduleAnchorFallback)
									})
								}
							}
						}
						items = append(items, list.Item{
							ID:       rk,
							Title:    artTitle,
							Icon:     artifactKindIcon(row.kind),
							Trailing: trailing,
						})
					}

					ui.Column().Key("artifact-list").Style(s.MinWidth(0), s.Margin(0, -theme.SpaceInline)).Children(func() {
						list.List(&state.artifactList, items, list.Options{
							Label:         title,
							TrailingWidth: 36,
							SelectedID:    artSelectedMemo.Get,
							EmptyMessage:  panelTextLive("threadPanelOverviewNoArtifacts", nil),
							Limit:         artLimitMemo.Get,
							Expanded:      artExpandedMemo.Get,
							MoreLabel: func() string {
								return panelTextFor(st.locale, "threadPanelMoreItems", map[string]any{"count": artHiddenCountMemo.Get()})
							},
							LessLabel: panelTextLive("threadPanelLessItems", nil),
							OnSelect: func(id string) {
								if _, ok := artLiveMemo.Peek().artifactByID[id]; ok {
									state.ArtifactSelected = id
									state.Refresh()
								}
							},
							OnActivate: func(id string) {
								lv := artLiveMemo.Peek()
								art, ok := lv.artifactByID[id]
								if !ok {
									return
								}
								pop := state.artifactPopovers[id]
								if pop == nil {
									return
								}
								version := overviewVersion(art, state.ArtifactVersions, pop.version.verIdx)
								if version != pop.version {
									return
								}
								if o.OnOpenArtifact != nil {
									o.OnOpenArtifact(id, version.ver)
								} else if version.ver != "" {
									state.OpenArtifactDetails(id)
								}
							},
							OnExpandedChange: func(value bool) {
								state.setListExpanded("artifacts", value)
							},
						})
					})
				})
			})
		})
	})
}
