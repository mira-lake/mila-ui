package threadpanel

import (
	"math"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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

type artifactsSnapshot struct {
	kind        ArtifactKind
	now         time.Time
	ordered     []Artifact
	byID        map[string]Artifact
	selected    Artifact
	hasSelected bool
	mode        int
}

// ArtifactsPanel renders a reusable desktop session deliverables inspector with
// filtering, multi-version previewing, older-version notices, and provenance
// navigation. Narrow widths (< WideSplitThreshold) drill down from the list
// into the preview pane; wide widths (>= WideSplitThreshold) render a
// side-by-side master-detail split. All state is caller-owned and no filesystem
// or network I/O is performed.
func ArtifactsPanel(state *ArtifactsState, data *ui.Signal[*ArtifactsData], o ArtifactsOptions) ui.Element {
	if state == nil {
		panic("threadpanel: ArtifactsPanel requires a non-nil *ArtifactsState")
	}
	c := ui.Current()
	tokens := theme.TokensOf()

	readData := func() ArtifactsData {
		state.changes()
		if d := readPtr(data); d != nil {
			return *d
		}
		return ArtifactsData{}
	}
	isWide := ui.NewMemo(func() bool {
		w := o.Width
		if !isFinitePositive(w) {
			w = c.Size().Get().Width
		}
		return w >= WideSplitThreshold
	})

	snapshot := ui.NewMemo(func() *artifactsSnapshot {
		d := readData()
		wide := isWide.Get()
		if state.ProvenanceOpen == nil {
			open := wide
			state.ProvenanceOpen = &open
		}
		snap := &artifactsSnapshot{now: d.Now, kind: state.KindFilter}
		if !wide && state.DetailOpen && state.SelectedID != "" {
			snap.selected, snap.byID, snap.hasSelected = resolveArtifactWithSiblings(d.Items, state.SelectedID)
			if snap.hasSelected {
				state.preparedCache = artifactsPreparedCache{}
				snap.mode = 1
				return snap
			}
		}
		snap.ordered, snap.byID = prepareArtifactsCached(state, d.Items)
		if wide {
			snap.mode = 2
			snap.selected, snap.hasSelected = snap.byID[state.SelectedID]
		}
		return snap
	})

	root := panelFrame().Role(ui.RoleRegion).Label(propTextOrI18n(c, o.Label, "threadPanelArtifactsTitle"))
	return root.Children(func() {
		var narrowList ui.Element
		var returnToList bool
		back := func() {
			returnToList = true
			resetArtifactVersion(state, state.SelectedID)
			state.DetailOpen = false
			state.Refresh()
		}
		// Layout mode: 0 = narrow list, 1 = narrow detail, 2 = wide split.
		mount.KeyedInt(func() int { return snapshot.Get().mode }, func(mode int) {
			restore := returnToList
			returnToList = false
			switch mode {
			case 1:
				ui.Column().Key("narrow-preview").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
					renderArtifactsPreviewPane(state, snapshot, back, ui.Untrack(narrowList.FocusWithin), nil, o)
				})
			case 2:
				ui.Row().Key("wide-split").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
					var hasItems ui.Reader[bool]
					listCol := ui.Column().Key("list-column").Style(s.Width(artifactsListPaneWidth), s.NoShrink(true), s.Height(s.Fill), s.MinHeight(0))
					applyLeadingPaneDivider(tokens, listCol).Children(func() {
						hasItems = renderArtifactsListPane(state, snapshot, true, o)
					})
					focusList := func() {
						if !listCol.Valid() || hasItems == nil || !hasItems.Peek() {
							return
						}
						state.List.Focus()
					}
					ui.Column().Key("preview-column").Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
						renderArtifactsPreviewPane(state, snapshot, nil, false, focusList, o)
					})
				})
			default:
				ui.Column().Ref(&narrowList).Key("narrow-list").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
					ui.OnCleanup(func() { narrowList = ui.Element{} })
					hasItems := renderArtifactsListPane(state, snapshot, false, o)
					if restore {
						// List.Focus survives an empty filter and would claim the next search result.
						scheduleDrillFocus(c, hasItems.Peek, func() { state.List.Focus() })
					}
				})
			}
		})
	})
}

func renderArtifactsFilterHeader(state *ArtifactsState, query *ui.Signal[string]) {
	c := ui.Current()
	tokens := theme.TokensOf()
	searchLabel := i18n.Live(c, "threadPanelArtifactsSearch")
	ui.Column().Key("filter-header").Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.NoShrink(true),
		s.Padding(theme.SpaceTight),
		s.Gap(theme.SpaceInline),
		seamBorderColor(tokens),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
	).Children(func() {
		input.SearchInput(query, input.SearchOptions{
			Label:       searchLabel,
			Placeholder: searchLabel,
			Size:        button.Small,
		}).Key("search")
		ui.Row().Key("kind-filters").Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(theme.SpaceMicro), s.Align(s.Center)).Children(func() {
			for _, choice := range artifactFilterChoices {
				kind := choice.kind
				bindPanelClick(button.Button(i18n.Live(c, choice.labelKey), button.Options{
					Style: button.Style{
						Variant:  button.Quiet,
						Size:     button.Compact,
						Selected: func() bool { state.changes(); return state.KindFilter == kind },
					},
				}).Key(choice.key).Style(s.Padding(0, theme.SpaceTight)), func() {
					defer state.Refresh()
					state.KindFilter = kind
				})
			}
		})
	})
}

type artifactsListSnap struct {
	items           []list.Item
	timestamps      []time.Time
	hasMultiVersion bool
}

func renderArtifactsListPane(state *ArtifactsState, snapshot *ui.Memo[*artifactsSnapshot], wide bool, o ArtifactsOptions) ui.Reader[bool] {
	c := ui.Current()
	tokens := theme.TokensOf()
	query := state.bindString(&state.Query)
	renderArtifactsFilterHeader(state, query)

	// A ticking clock updates visible timestamps and their shared width. Only
	// a change in clock availability changes which rows carry timestamps.
	now := ui.NewMemo(func() time.Time { return snapshot.Get().now })
	listSource := ui.NewMemoFunc(snapshot.Get, func(a, b *artifactsSnapshot) bool {
		return a.kind == b.kind && a.now.IsZero() == b.now.IsZero() &&
			len(a.ordered) == len(b.ordered) && (len(a.ordered) == 0 || &a.ordered[0] == &b.ordered[0])
	})
	listSnap := ui.NewMemo(func() *artifactsListSnap {
		d := listSource.Get()
		q := query.Get()
		locale := c.Locale()
		currentSession := panelTextFor(locale, "threadPanelArtifactsCurrentSession", nil)
		items := filterArtifacts(d.ordered, d.kind, q, currentSession)
		if len(items) == 0 {
			return &artifactsListSnap{}
		}

		copyLabel := panelTextFor(locale, "threadPanelCopyPath", nil)
		openLabel := panelTextFor(locale, "threadPanelOpenInWorkspace", nil)
		updatedLabel := panelTextFor(locale, "threadPanelArtifactsUpdated", nil)
		hasMultiVersion := false
		var timestamps []time.Time
		listItems := make([]list.Item, 0, len(items))
		for _, item := range items {
			latestRev, latestIdx, hasRev := latestRevisionAt(item)
			multi := len(item.Revisions) > 1
			if multi {
				hasMultiVersion = true
			}
			hasTime := hasRev && !latestRev.UpdatedAt.IsZero() && !d.now.IsZero()
			if hasTime && (len(timestamps) == 0 || timestamps[len(timestamps)-1] != latestRev.UpdatedAt) {
				timestamps = append(timestamps, latestRev.UpdatedAt)
			}
			sourceLabel := artifactSourceLabel(item, currentSession)
			verTag := ""
			if multi {
				verTag = versionTag(latestRev.ID, latestIdx)
			}

			itemID := item.ID
			rowID := itemID
			if rowID == "" {
				rowID = "anonymous-" + strconv.Itoa(len(listItems))
				for {
					if _, exists := d.byID[rowID]; !exists {
						break
					}
					rowID += "-"
				}
			}
			itemTitle := item.Title
			revPath := latestRev.Path
			revTime := latestRev.UpdatedAt

			var trailing func()
			if multi || hasTime {
				trailing = func() {
					ui.Row().Style(s.MinWidth(0), s.Gap(theme.SpaceMicro), s.Align(s.Center), s.Justify(s.End)).Children(func() {
						if multi {
							renderVersionBadge(verTag)
						}
						if hasTime {
							timer.RelativeTime(
								func() time.Time { return revTime },
								now.Get,
								timer.RelativeTimeOptions{
									Label: prop.Str(updatedLabel + ": " + itemTitle),
								},
							).Key("reltime").Style(s.AlignSelf(s.Center), s.NoShrink(true))
						}
					})
				}
			}

			listItems = append(listItems, list.Item{
				ID:       rowID,
				Title:    itemTitle,
				Context:  sourceLabel,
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
						}).Disabled(revPath == "").Key(threadPanelSafeKey("copy-", rowID)).Style(s.AlignSelf(s.Center))
						bindPanelClick(button.IconButton(openLabel+": "+itemTitle, icons.ArrowUpRight(), button.Style{
							Variant: button.Quiet,
							Size:    button.Mini,
						}).Disabled(itemID == "" || o.OnOpenInWorkspace == nil || revPath == "").Key(threadPanelSafeKey("open-", rowID)).Tooltip(openLabel), func() {
							if itemID != "" && o.OnOpenInWorkspace != nil && revPath != "" {
								o.OnOpenInWorkspace(itemID, revPath)
							}
						})
					})
				},
			})
		}

		return &artifactsListSnap{
			items:      listItems,
			timestamps: timestamps, hasMultiVersion: hasMultiVersion,
		}
	})

	trailingWidth := func() int {
		rows := listSnap.Get()
		tok := tokens.Get()
		_ = c.Zoom()
		locale, clock := c.Locale(), now.Get()
		var widest float32
		for _, event := range rows.timestamps {
			text := timer.FormatRelativeTime(event, clock, locale)
			w := ui.Untrack(func() float32 {
				return state.relTimeWidthCache.MeasureIn(c, textmeasure.Key{
					Text: text, Font: tok.Typography.UIFont, Size: tok.Typography.Caption, Features: "tnum",
				})
			})
			widest = max(widest, w)
		}
		return int(listTrailingWidth(rows.hasMultiVersion, len(rows.timestamps) > 0, float32(math.Ceil(float64(widest)))+4))
	}

	selectArtifact := func(id string, openDetail bool) {
		if _, ok := snapshot.Peek().byID[id]; !ok {
			return
		}
		changed := state.SelectedID != id
		if wide && changed {
			resetArtifactVersion(state, state.SelectedID)
		}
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

	emptyText := func() string {
		key := "threadPanelArtifactsEmpty"
		if len(listSource.Get().ordered) > 0 {
			key = "threadPanelOverviewNoArtifacts"
		}
		return panelTextIn(c, key, nil)
	}

	hasItems := ui.NewMemo(func() bool { return len(listSnap.Get().items) > 0 })
	ui.Show(hasItems, func() {
		ui.ScrollView().Key("list-scroll").TrackScroll(scrollState(&state.ListScroll)).Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Grow(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceMicro)).Children(func() {
				mount.KeyedInt(trailingWidth, func(tw int) {
					var ignoreRepeat func() bool
					listEl := list.List(&state.List, func() []list.Item { return listSnap.Get().items }, list.Options{
						Label: i18n.Live(c, "threadPanelArtifactsTitle"),
						SelectedID: func() string {
							if _, ok := snapshot.Get().byID[state.SelectedID]; ok {
								return state.SelectedID
							}
							return ""
						},
						EmptyMessage:    emptyText,
						RevealActions:   true,
						TrailingWidth:   float32(tw),
						ActionsWidth:    artifactsRowActionsWidth,
						ActivateOnClick: !wide,
						OnSelect: func(id string) {
							defer state.Refresh()
							selectArtifact(id, false)
						},
						OnActivate: func(id string) {
							if ignoreRepeat != nil && ignoreRepeat() {
								return
							}
							defer state.Refresh()
							selectArtifact(id, !wide)
						},
					}).Key("artifacts-list")
					ignoreRepeat = trackInheritedEnterRepeat(listEl)
				})
			})
		})
	}, func() {
		renderEmptyPanelState(icons.Files(), emptyText, nil)
	})
	return hasItems
}

func renderVersionBadge(verTag string) {
	badge.Text(verTag, badge.Options{
		Tone:       func() badge.Tone { return badge.Neutral },
		Size:       badge.Small,
		Decorative: true,
	}).Key("ver-badge").Style(s.NoShrink(true))
}

type artifactsPreviewSnap struct {
	hasSelected    bool
	item           Artifact
	siblings       []Artifact
	activeRev      ArtifactRevision
	activeIdx      int
	isLatest       bool
	hasRev         bool
	activeID       string
	now            time.Time
	locale         string
	currentSession string
}

func sameArtifactRevision(a, b ArtifactRevision) bool {
	return a.ID == b.ID &&
		a.Path == b.Path &&
		a.SizeLabel == b.SizeLabel &&
		sameTimeWithLocation(a.UpdatedAt, b.UpdatedAt) &&
		a.Content == b.Content &&
		a.Language == b.Language &&
		a.Summary == b.Summary
}

func sameRevisionChoices(a, b []ArtifactRevision) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].SizeLabel != b[i].SizeLabel || !sameTimeWithLocation(a[i].UpdatedAt, b[i].UpdatedAt) {
			return false
		}
	}
	return true
}

func sameArtifactSiblings(a, b []Artifact) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].Kind != b[i].Kind || a[i].Title != b[i].Title {
			return false
		}
	}
	return true
}

func sameArtifactsPreviewBody(a, b *artifactsPreviewSnap) bool {
	if a.hasSelected != b.hasSelected {
		return false
	}
	if !a.hasSelected {
		return true
	}
	return a.item.ID == b.item.ID &&
		a.activeID == b.activeID &&
		a.item.Kind == b.item.Kind &&
		a.hasRev == b.hasRev &&
		a.item.Title == b.item.Title &&
		a.item.SourceAgent == b.item.SourceAgent &&
		a.item.SourceTurnID == b.item.SourceTurnID &&
		a.item.TurnExcerpt == b.item.TurnExcerpt &&
		a.currentSession == b.currentSession &&
		sameArtifactRevision(a.activeRev, b.activeRev) &&
		sameArtifactSiblings(a.siblings, b.siblings)
}

func sameArtifactsPreviewHeader(a, b *artifactsPreviewSnap) bool {
	if a.hasSelected != b.hasSelected {
		return false
	}
	if !a.hasSelected {
		return true
	}
	return a.item.ID == b.item.ID &&
		a.activeID == b.activeID &&
		a.item.Kind == b.item.Kind &&
		a.hasRev == b.hasRev &&
		a.isLatest == b.isLatest &&
		a.activeIdx == b.activeIdx &&
		a.item.Title == b.item.Title &&
		a.activeRev.Path == b.activeRev.Path &&
		a.activeRev.ID == b.activeRev.ID &&
		a.locale == b.locale &&
		sameRevisionChoices(a.item.Revisions, b.item.Revisions)
}

func sameArtifactsPreviewSnap(a, b *artifactsPreviewSnap) bool {
	return sameArtifactsPreviewHeader(a, b) && sameArtifactsPreviewBody(a, b) && sameTimeWithLocation(a.now, b.now)
}

func renderArtifactsPreviewPane(state *ArtifactsState, snapshot *ui.Memo[*artifactsSnapshot], back func(), takeFocus bool, focusList func(), o ArtifactsOptions) {
	c := ui.Current()
	previewSnap := ui.NewMemoFunc(func() *artifactsPreviewSnap {
		d := snapshot.Get()
		locale := c.Locale()
		selectedItem, byID, hasSelected := d.selected, d.byID, d.hasSelected
		if !hasSelected {
			return &artifactsPreviewSnap{locale: locale}
		}
		activeRev, activeIdx, isLatest, hasRev := activeRevisionAt(state, selectedItem)
		activeID := ""
		if hasRev {
			activeID = revisionSelectID(activeRev, activeIdx)
		}
		return &artifactsPreviewSnap{
			hasSelected:    true,
			item:           selectedItem,
			siblings:       resolveSiblings(selectedItem, byID),
			activeRev:      activeRev,
			activeIdx:      activeIdx,
			isLatest:       isLatest,
			hasRev:         hasRev,
			activeID:       activeID,
			now:            d.now,
			locale:         locale,
			currentSession: panelTextFor(locale, "threadPanelArtifactsCurrentSession", nil),
		}
	}, sameArtifactsPreviewSnap)
	headerSnap := ui.NewMemoFunc(func() *artifactsPreviewSnap {
		return previewSnap.Get()
	}, sameArtifactsPreviewHeader)
	bodySnap := ui.NewMemoFunc(func() *artifactsPreviewSnap {
		return previewSnap.Get()
	}, sameArtifactsPreviewBody)

	ui.Watch(previewSnap.Get, func(ps, _ *artifactsPreviewSnap) {
		if ps == nil || !ps.hasSelected {
			return
		}
		previewKey := artifactRevisionKey{artifactID: ps.item.ID, revisionID: ps.activeID, valid: true}
		if state.activePreviewKey.valid && state.activePreviewKey != previewKey {
			resetArtifactCodePosition(&state.CodeState)
			scrollState(&state.PreviewScroll).ScrollTo(0, 0)
		}
		state.activePreviewKey = previewKey
	})

	hasSelected := ui.NewMemo(func() bool { return previewSnap.Get().hasSelected })
	readNow := func() time.Time { return previewSnap.Get().now }
	ui.Show(hasSelected, func() {
		var backBtn, latestBtn ui.Element
		if back != nil {
			backBtn = renderDrillBackBar(i18n.Live(c, "threadPanelArtifactsTitle"), takeFocus, back)
		}
		latestFocus := &mount.HandoffOnRemoval{
			PreventScroll: true,
			Candidates: func() []ui.Element {
				if latestBtn.Valid() {
					return []ui.Element{latestBtn}
				}
				if backBtn.Valid() {
					return []ui.Element{backBtn}
				}
				if focusList != nil {
					focusList()
				}
				return nil
			},
		}

		mount.Keyed(headerSnap.Get, func(ps *artifactsPreviewSnap) {
			if !ps.hasSelected {
				return
			}
			renderArtifactsPreviewHeader(state, ps.item, ps.activeRev, ps.activeID, ps.hasRev, readNow, ps.locale, o)
			if ps.hasRev && len(ps.item.Revisions) > 1 && !ps.isLatest {
				latestBtn = renderArtifactsOlderBanner(state, ps.item, ps.activeRev, ps.activeIdx, latestFocus, o)
			}
		})

		ui.ScrollView().Key("preview-scroll").TrackScroll(scrollState(&state.PreviewScroll)).Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Grow(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceGroup), s.Gap(theme.SpaceGroup)).Children(func() {
				mount.Keyed(bodySnap.Get, func(ps *artifactsPreviewSnap) {
					if !ps.hasSelected {
						return
					}
					renderArtifactsPreviewBody(state, ps.item, ps.activeRev, ps.activeID, ps.hasRev, o)
					mount.KeyedAny(func() any { snapshot.Get(); return state.ProvenanceOpen }, func(any) {
						renderArtifactsProvenance(state, ps.item, ps.activeRev, ps.activeID, ps.hasRev, ps.siblings, readNow, ps.currentSession, o)
					})
				})
			})
		})
	}, func() {
		if back == nil {
			renderEmptyPanelState(icons.FileText(), i18n.Live(c, "threadPanelArtifactsSelectItem"), nil)
		}
	})
}

func renderArtifactsPreviewHeader(state *ArtifactsState, item Artifact, activeRev ArtifactRevision, activeID string, hasRev bool, readNow func() time.Time, locale string, o ArtifactsOptions) {
	c := ui.Current()
	tokens := theme.TokensOf()
	copyLabel := i18n.Live(c, "threadPanelCopyPath")
	openLabel := i18n.Live(c, "threadPanelOpenInWorkspace")
	itemID := item.ID
	revPath := activeRev.Path

	ui.Row().Key("preview-header").Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Height(artifactsHeaderHeight),
		s.NoShrink(true),
		s.Padding(0, theme.SpaceControl),
		s.Align(s.Center),
		s.Gap(theme.SpaceMicro),
		seamBorderColor(tokens),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
	).Children(func() {
		ui.Icon(artifactKindIcon(item.Kind)).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.NoShrink(true), paintutil.MutedText(tokens)).AccessHidden(true)
		ui.Text(item.Title).Style(paintutil.PrimaryBody(tokens), s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(artifactsTitleMinWidth), s.Grow(1)).Tooltip(item.Title)

		if len(item.Revisions) > 1 && hasRev {
			renderVersionPicker(state, item, activeID, readNow, locale, o)
		}

		button.CopyButton(copyLabel, revPath, button.CopyButtonOptions{
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				IconOnly: true,
			},
		}).Disabled(!hasRev || revPath == "").Key(threadPanelHashKey("art-copy-header-", itemID, activeID)).Style(s.AlignSelf(s.Center), s.NoShrink(true))

		bindPanelClick(button.IconButton(openLabel, icons.ArrowUpRight(), button.Style{
			Variant: button.Quiet,
			Size:    button.Compact,
		}).Disabled(!hasRev || revPath == "" || o.OnOpenInWorkspace == nil).Key("preview-open").Tooltip(openLabel).Style(s.NoShrink(true)), func() {
			if o.OnOpenInWorkspace != nil && revPath != "" {
				o.OnOpenInWorkspace(itemID, revPath)
			}
		})
	})
}

func renderVersionPicker(state *ArtifactsState, item Artifact, activeID string, readNow func() time.Time, locale string, o ArtifactsOptions) {
	c := ui.Current()
	latestLabel := panelTextFor(locale, "threadPanelArtifactsLatest", nil)
	versionLabel := i18n.Live(c, "threadPanelArtifactsVersion")
	latestIdx := len(item.Revisions) - 1
	choices := func() []picker.SelectOption {
		now := readNow()
		out := make([]picker.SelectOption, 0, len(item.Revisions))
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
			out = append(out, picker.SelectOption{
				ID:          revisionSelectID(rev, i),
				Label:       versionTag(rev.ID, i),
				Description: joinMiddleDot(rel, rev.SizeLabel),
				Meta:        meta,
			})
		}
		return out
	}
	itemID := item.ID
	selection := ui.NewSignal(activeID)
	picker.Select(selection, choices, picker.SelectOptions{
		Variant:    picker.SelectMinimal,
		Placement:  picker.SelectBelowEnd,
		PopupWidth: artifactsVersionPopupWidth,
		Label:      versionLabel,
		OnChange: func() {
			defer state.Refresh()
			chosen := selection.Peek()
			if chosen == "" {
				return
			}
			setSelectedVersion(state, item, chosen, o.OnSelectVersion)
			if rev, idx, _, ok := activeRevisionAt(state, item); ok {
				selection.Set(revisionSelectID(rev, idx))
			}
		},
	}).Key(threadPanelSafeKey("art-ver-", itemID)).Style(s.NoShrink(true))
}

func renderArtifactsOlderBanner(state *ArtifactsState, item Artifact, activeRev ArtifactRevision, activeIdx int, handoff *mount.HandoffOnRemoval, o ArtifactsOptions) ui.Element {
	c := ui.Current()
	latestRev, latestIdx, ok := latestRevisionAt(item)
	if !ok {
		return ui.Element{}
	}
	latestID := revisionSelectID(latestRev, latestIdx)
	warnText := theme.Color(func(t *theme.Tokens) s.Color { return t.Status.Warning.Text })
	warnBorder := theme.Color(func(t *theme.Tokens) s.Color { return t.Status.Warning.Border })
	bannerText := panelTextLive("threadPanelArtifactsOlderBanner", map[string]any{
		"current": versionNumber(activeRev.ID, activeIdx),
		"total":   len(item.Revisions),
	})
	latestLabel := i18n.Live(c, "threadPanelArtifactsLatest")

	var latestBtn ui.Element
	surface.Banner(surface.BannerOptions{
		Tone:    func() surface.BannerTone { return surface.BannerWarning },
		Icon:    func() *ui.SVG { return icons.History() },
		Flush:   true,
		Message: bannerText,
		Actions: func() {
			latestBtn = bindPanelClick(button.Button(latestLabel, button.Options{
				Style: button.Style{
					Variant: button.Quiet,
					Size:    button.Compact,
				},
			}).Key("restore-latest").Style(s.TextColor(warnText), s.NoShrink(true)), func() {
				defer state.Refresh()
				setSelectedVersion(state, item, latestID, o.OnSelectVersion)
			})
			if handoff != nil {
				handoff.Watch(latestBtn)
			}
		},
	}).Key("older-version-banner").Style(s.NoShrink(true), s.Padding(theme.SpaceInline, theme.SpaceControl), s.BorderColor(warnBorder))
	return latestBtn
}

func resetArtifactVersion(state *ArtifactsState, id string) {
	if state != nil && id != "" {
		delete(state.SelectedVersions, id)
	}
}

func setSelectedVersion(state *ArtifactsState, item Artifact, key string, onSelectVersion func(artifactID, revisionID string)) {
	id, changed := state.revisionSelection.Select(&state.SelectedVersions, item.ID, key, len(item.Revisions), func(i int) string {
		return item.Revisions[i].ID
	})
	if changed && onSelectVersion != nil {
		onSelectVersion(item.ID, id)
	}
}

func renderArtifactsPreviewBody(state *ArtifactsState, item Artifact, rev ArtifactRevision, activeID string, hasRev bool, o ArtifactsOptions) {
	c := ui.Current()
	unsupportedText := i18n.Live(c, "threadPanelArtifactsUnsupported")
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
			markdown.Reader(&state.markdownState, source, markdown.ReaderOptions{
				Label:      prop.Str(item.Title),
				HideHeader: true,
				CopyCode:   true,
			}).Key("markdown-preview").Style(s.Width(s.Fill), s.MinWidth(0))
		})
	case ArtifactKindData:
		if rev.Content == "" {
			renderUnsupportedPreview(icons.FileJson(), unsupportedText)
			return
		}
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
		renderArtifactsMediaCard(item, rev, o)
	default:
		renderUnsupportedPreview(icons.File(), unsupportedText)
	}
}

func renderUnsupportedPreview(icon *ui.SVG, message prop.Text) {
	ui.Column().Key("unsupported-preview").Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(artifactsUnsupportedMinHeight)).Children(func() {
		renderEmptyPanelState(icon, message, nil)
	})
}

func renderArtifactsMediaCard(item Artifact, rev ArtifactRevision, o ArtifactsOptions) {
	c := ui.Current()
	tokens := theme.TokensOf()
	kind := normalizeArtifactKind(item.Kind)
	tintOf := func(tok *theme.Tokens) s.Color {
		if kind == ArtifactKindPage {
			return tok.Accent.Teal.Mark
		}
		return tok.Accent.Purple.Mark
	}
	openLabel := i18n.Live(c, "threadPanelOpenInWorkspace")
	itemID := item.ID
	revPath := rev.Path

	frame := ui.Column().Key("media-preview-card").Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpacePanel), s.Gap(theme.SpaceControl), paintutil.Panel(tokens))
	frame.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl), s.Align(s.Center)).Children(func() {
			well := ui.Box().Style(
				s.Width(artifactsMediaWellSize),
				s.Height(artifactsMediaWellSize),
				s.NoShrink(true),
				paintutil.CardRadius(tokens),
				s.Align(s.Center),
				s.Justify(s.Center),
				theme.Style(func(tok *theme.Tokens) s.Attr { return tok.IconWellStyle(tintOf(tok)) }),
			).AccessHidden(true)
			well.Children(func() {
				ui.Icon(artifactKindIcon(kind)).Style(
					s.Width(theme.IconLarge),
					s.Height(theme.IconLarge),
					s.TextColor(theme.Color(func(tok *theme.Tokens) s.Color { return tok.IconWellGlyph(tintOf(tok)) })),
				)
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
				ui.Text(item.Title).Style(
					s.FontSize(func() float32 { return tokens.Get().Typography.Subheading }),
					s.FontWeight(600),
					paintutil.PrimaryText(tokens),
					s.SingleLine(true),
					s.Ellipsis("…"),
				).Tooltip(item.Title)
				if rev.SizeLabel != "" {
					ui.Text(rev.SizeLabel).Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"))
				}
			})
		})
		if rev.Summary != "" {
			ui.Text(rev.Summary).Style(paintutil.SecondaryBody(tokens), s.LineHeight(1.5), s.MinWidth(0))
		}
		if revPath != "" {
			pathBox := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceInline, theme.SpaceTight), s.Align(s.Center), paintutil.Inset(tokens))
			pathBox.Children(func() {
				descriptions.PathValue(revPath, descriptions.PathValueOptions{Compact: true}).Key("media-path").Style(s.Grow(1))
			})
		}
		bindPanelClick(button.Button(openLabel, button.Options{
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

func renderArtifactsProvenance(state *ArtifactsState, item Artifact, rev ArtifactRevision, activeID string, hasRev bool, siblings []Artifact, readNow func() time.Time, currentSession string, o ArtifactsOptions) {
	c := ui.Current()
	tokens := theme.TokensOf()
	sourceHeading := i18n.Live(c, "threadPanelArtifactsSource")
	sourceLabel := artifactSourceLabel(item, currentSession)
	updatedLabel := i18n.Live(c, "threadPanelArtifactsUpdated")
	sizeLabel := i18n.Live(c, "threadPanelArtifactsSize")
	pathLabel := i18n.Live(c, "threadPanelArtifactsPath")
	copyLabel := i18n.Live(c, "threadPanelCopyPath")
	jumpLabel := i18n.Live(c, "threadPanelArtifactsJumpToTurn")
	siblingsLabel := i18n.Live(c, "threadPanelArtifactsSiblings")

	descItems := make([]descriptions.DescriptionItem, 0, 4)
	descItems = append(descItems, descriptions.DescriptionItem{
		ID:         "source",
		Label:      sourceHeading,
		Value:      prop.Str(sourceLabel),
		Detail:     prop.Str(item.TurnExcerpt),
		SingleLine: true,
	})
	if hasRev && !rev.UpdatedAt.IsZero() {
		updatedAt := rev.UpdatedAt
		descItems = append(descItems, descriptions.DescriptionItem{
			ID:         "updated",
			Label:      updatedLabel,
			SingleLine: true,
			Content: func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.Gap(theme.SpaceInline)).Children(func() {
					ui.Text(updatedAt.Format("2006-01-02 15:04")).Style(paintutil.PrimaryLabel(tokens), s.FontFeatures("tnum"), s.SingleLine(true))
					ui.Show(func() bool { return !readNow().IsZero() }, func() {
						timer.RelativeTime(
							func() time.Time { return updatedAt },
							readNow,
							timer.RelativeTimeOptions{
								Label: updatedLabel,
							},
						).Key("prov-reltime").Style(s.AlignSelf(s.Center))
					})
				})
			},
		})
	}
	if hasRev && rev.SizeLabel != "" {
		descItems = append(descItems, descriptions.DescriptionItem{
			ID:         "size",
			Label:      sizeLabel,
			Value:      prop.Str(rev.SizeLabel),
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
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
					descriptions.PathValue(revPath, descriptions.PathValueOptions{Compact: true}).Key("prov-path").Style(s.Grow(1))
					button.CopyButton(func() string { return copyLabel() + ": " + revPath }, revPath, button.CopyButtonOptions{
						Style: button.Style{
							Variant:  button.Quiet,
							Size:     button.Mini,
							IconOnly: true,
						},
					}).Key(threadPanelHashKey("art-copy-prov-", itemID, activeID)).Style(s.AlignSelf(s.Center), s.NoShrink(true))
				})
			},
		})
	}

	frame := ui.Column().Key("provenance-card").Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceMicro, theme.SpaceTight), paintutil.Panel(tokens))
	frame.Children(func() {
		card.ExpandableCard(state.bindBool(state.ProvenanceOpen), card.ExpandableCardOptions{
			Title:             sourceHeading,
			Flat:              true,
			LeadingDisclosure: true,
			Summary: func() {
				ui.Text(sourceLabel).Style(paintutil.MutedCaption(tokens), s.SingleLine(true), s.Ellipsis("…"))
			},
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight), s.Padding(theme.SpaceMicro, 0)).Children(func() {
				descriptions.Descriptions(descItems, descriptions.Options{
					Label:      sourceHeading,
					Compact:    true,
					LabelWidth: artifactsProvenanceLabelWidth,
				}).Key("provenance-desc")
				if item.SourceTurnID != "" {
					itemID := item.ID
					turnID := item.SourceTurnID
					bindPanelClick(button.Button(jumpLabel, button.Options{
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
						ui.Text(siblingsLabel).Style(paintutil.MutedCaption(tokens), s.FontWeight(500))
						ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(theme.SpaceMicro), s.Align(s.Center)).Children(func() {
							for _, sib := range siblings {
								sibID := sib.ID
								sibKind := sib.Kind
								bindPanelClick(button.Button(sib.Title, button.Options{
									Style: button.Style{
										Variant: button.Neutral,
										Size:    button.Compact,
										Pill:    true,
									},
									Icon: func() *ui.SVG { return artifactKindIcon(sibKind) },
								}).Key(threadPanelSafeKey("sibling-", sibID)), func() {
									defer state.Refresh()
									changed := state.SelectedID != sibID
									if changed {
										resetArtifactVersion(state, state.SelectedID)
									}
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
