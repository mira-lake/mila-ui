package threadpanel

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	overviewScrollPadX     float32 = theme.SpaceMicro
	overviewRowActionWidth float32 = 24
	overviewRowActionGap   float32 = theme.SpaceInline
	overviewFileStatsWidth float32 = 76
)

// Overview renders the session summary inspector panel showing thread metadata,
// optional automations, collaboration tree, Git commits and changed file tree,
// and deliverables. It performs no I/O and renders full-bleed inside its parent.
func Overview(state *OverviewState, data OverviewData, o OverviewOptions) ui.Element {
	if state == nil {
		panic("threadpanel: Overview requires a non-nil *OverviewState")
	}

	root := panelFrame().Ref(&state.viewportHandle)
	return root.Children(func() {
		mountSnapshot(&state.panelUpdates, root.Size(), data, o, o.Snapshot, func(d OverviewData, options OverviewOptions) { renderOverview(state, d, options) })
	})
}

func renderOverview(state *OverviewState, data OverviewData, o OverviewOptions) ui.Element {
	state.EnsureInitialized(data)
	syncOverviewFileTreeRoot(state, data)
	reduced := motion.Reduced(o.ReduceMotion).Peek()

	var collabIdx threadcore.OverviewCollabIndex
	var hasCollabIdx bool
	getCollabIdx := func() threadcore.OverviewCollabIndex {
		if !hasCollabIdx {
			collabIdx = buildOverviewCollabIndex(data.Collaborators)
			hasCollabIdx = true
		}
		return collabIdx
	}

	hasArtifacts := len(data.Artifacts) > 0 || o.OnOpenArtifacts != nil
	if o.FitViewport {
		detectOverviewUserToggles(state)
		applyOverviewViewportFit(state, data, hasArtifacts, getCollabIdx)
		recordOverviewOpenSnapshot(state)
	}

	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).
		Role(ui.RoleGroup).Label(panelText("threadPanelOverviewTitle", nil))
	root.Children(func() {
		ui.ScrollView().TrackScroll(scrollState(&state.Scroll)).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Style(s.Padding(8, overviewScrollPadX, 12)).Children(func() {
				renderOverviewMetadata(state, data, o, reduced)
				if len(data.Automations) > 0 {
					renderOverviewAutomations(state, data, reduced)
				}
				renderOverviewCollaboration(state, data, o, reduced, getCollabIdx)
				renderOverviewGit(state, data, o, reduced, hasArtifacts)
				if hasArtifacts {
					renderOverviewArtifacts(state, data, o, reduced)
				}
			})
		})
	})

	if o.FitViewport && detectOverviewUserToggles(state) {
		recordOverviewOpenSnapshot(state)
	}
	return root
}

// renderOverviewTrailingSlot aligns a section header or row metric against a
// shared trailing action slot so Collaboration counts, Commit timestamps,
// Files changed totals, and FileTree rows share one right-column edge.
func renderOverviewTrailingSlot(content, action func()) {
	ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(overviewRowActionGap)).Children(func() {
		if content != nil {
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.End)).Children(content)
		}
		if action != nil {
			action()
		} else {
			ui.Box().Style(s.Width(overviewRowActionWidth), s.Height(overviewRowActionWidth), s.NoShrink(true)).AccessHidden(true)
		}
	})
}

func overviewCopyButton(label, value string, reduced bool) ui.Element {
	tok := *theme.TokensOf().Peek()
	b := button.CopyButton(label, value, button.CopyButtonOptions{
		RetainFocus: true,
		Style: button.Style{
			Variant:  button.Quiet,
			Size:     button.Small,
			IconOnly: true,
		},
	}).Style(s.Width(overviewRowActionWidth), s.Height(overviewRowActionWidth)).Style(s.NoShrink(true))
	b.Style(s.TextColor(tok.Text.Muted), s.Hover(s.TextColor(tok.Text.Primary)), s.FocusVisible(s.TextColor(tok.Text.Primary)))
	return b
}

func overviewDrillButton(label string, onClick func(), reduced bool) ui.Element {
	tok := *theme.TokensOf().Peek()
	b := onPanelClick(button.IconButton(label, icons.ArrowUpRight(), button.Style{
		Variant: button.Quiet,
		Size:    button.Small,
	}).Style(s.Width(overviewRowActionWidth), s.Height(overviewRowActionWidth)).Style(s.NoShrink(true)).Tooltip(label), onClick)
	b.Style(s.TextColor(tok.Text.Muted), s.Hover(s.TextColor(tok.Text.Primary)), s.FocusVisible(s.TextColor(tok.Text.Primary)))
	return b
}

func overviewPath(value, label string, reduced bool) {
	row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro), s.Align(s.Center))
	row.Children(func() {
		descriptions.PathValue(value, descriptions.PathValueOptions{Compact: true, Mono: true}).Style(s.Grow(1)).Style(s.MinWidth(0))
		action := overviewCopyButton(label, value, reduced)
		over := hoverOf(row)
		action.Style(ui.LiveOpacity(func() float32 {
			if over.Get() || row.FocusWithin() {
				return 1
			}
			return 0
		}))
	})
}

func overviewSelectChoices(opts []OverviewSelectOption) []picker.SelectOption {
	out := make([]picker.SelectOption, 0, len(opts))
	for _, opt := range opts {
		label := opt.Label
		if label == "" {
			label = opt.ID
		}
		out = append(out, picker.SelectOption{ID: opt.ID, Label: label})
	}
	return out
}

func overviewComparisonLabel(base string, data OverviewData) string {
	ref := base
	if data.BaseRevision != "" {
		if ref != "" {
			ref += " · " + data.BaseRevision
		} else {
			ref = data.BaseRevision
		}
	}
	return panelText("threadPanelOverviewAheadBehind", map[string]any{
		"ahead":  data.Ahead,
		"behind": data.Behind,
		"ref":    ref,
	})
}

func overviewSearchAction(state *OverviewState, sectionOpen, open *bool, query *string, target, trigger *ui.Element, label, closeLabel string, reduced bool) {
	glyph := icons.Search()
	if *open {
		glyph, label = icons.X(), closeLabel
	}
	btn := button.IconButton(label, glyph, button.Style{
		Variant: button.Quiet,
		Size:    button.Small,
	}).Ref(trigger).Style(s.Width(overviewRowActionWidth), s.Height(overviewRowActionWidth))
	if *open {
		// A new close action can appear under the pointer during search.
		// Its first layout must finish before a warm tooltip can take over.
		size := btn.Size()
		btn.Tooltip(func() string {
			if size.Get().Width == 0 {
				return ""
			}
			return label
		})
	}
	onPanelClick(btn, func() {
		defer state.Refresh()
		*open = !*open
		if !*open {
			*query = ""
		} else {
			*sectionOpen = true
			state.pendingSearch = target
		}
	})
}

func renderOverviewMetadata(state *OverviewState, data OverviewData, o OverviewOptions, reduced bool) {
	c := ui.Current()
	tok := *theme.TokensOf().Peek()
	var items []descriptions.DescriptionItem

	if len(data.ParentOptions) > 0 {
		parentLabel := panelText("threadPanelOverviewParent", nil)
		parentChoices := overviewSelectChoices(data.ParentOptions)
		items = append(items, descriptions.DescriptionItem{
			ID:         "parent",
			Label:      prop.Str(parentLabel),
			SingleLine: true,
			Content: func() {
				choice := ui.NewSignal(state.Parent)

				field := picker.Select(choice, parentChoices, picker.SelectOptions{
					Variant:      picker.SelectMinimal,
					FlushLeading: true,
					Label:        prop.Str(parentLabel),
					Query:        fieldSignal(&state.ParentQuery),
					OnChange: func() {
						state.Parent = choice.Peek()
						defer state.Refresh()
						if o.OnParentChange != nil {
							o.OnParentChange(state.Parent)
						}
					},
				})
				if state.Parent == "none" || state.Parent == "" {
					field.Style(s.TextColor(tok.Text.Muted))
				}
			},
		})
		if state.Parent != "" && state.Parent != "none" {
			notifyLabel := panelText("threadPanelOverviewNotify", nil)
			notifyChoices := overviewSelectChoices(data.NotifyOptions)
			if len(notifyChoices) == 0 {
				notifyChoices = []picker.SelectOption{
					{ID: "changes", Label: panelText("threadPanelOverviewOnChanges", nil)},
					{ID: "off", Label: panelText("threadPanelOverviewOff", nil)},
				}
			}
			items = append(items, descriptions.DescriptionItem{
				ID:         "notify",
				Label:      prop.Str(notifyLabel),
				SingleLine: true,
				Content: func() {
					choice := ui.NewSignal(state.Notify)

					picker.Select(choice, notifyChoices, picker.SelectOptions{
						Variant:      picker.SelectMinimal,
						FlushLeading: true,
						Label:        prop.Str(notifyLabel),
						OnChange: func() {
							state.Notify = choice.Peek()
							defer state.Refresh()
							if o.OnNotifyChange != nil {
								o.OnNotifyChange(state.Notify)
							}
						},
					})
				},
			})
		}
	}

	if data.Project != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "project", Label: func() string { return panelText("threadPanelOverviewProject", nil) }, SingleLine: true, Value: prop.Str(data.Project),
		})
	}
	if data.Environment != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "environment", Label: func() string { return panelText("threadPanelOverviewEnvironment", nil) }, SingleLine: true, Value: prop.Str(data.Environment),
		})
	}
	if data.Machine != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "machine", Label: func() string { return panelText("threadPanelOverviewMachine", nil) }, SingleLine: true, Value: prop.Str(data.Machine),
		})
	}
	if data.Directory != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "directory", Label: func() string { return panelText("threadPanelOverviewDirectory", nil) }, SingleLine: true,
			Content: func() {
				overviewPath(data.Directory, panelText("threadPanelOverviewCopyDirectory", nil), reduced)
			},
		})
	}
	if data.Branch != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "branch", Label: func() string { return panelText("threadPanelGitBranch", nil) }, SingleLine: true,
			Content: func() {
				overviewPath(data.Branch, panelText("threadPanelOverviewCopyBranch", nil), reduced)
			},
		})
	}
	if len(data.BaseOptions) > 0 {
		baseLabel := panelText("threadPanelOverviewBase", nil)
		baseChoices := overviewSelectChoices(data.BaseOptions)
		items = append(items, descriptions.DescriptionItem{
			ID:         "base",
			Label:      prop.Str(baseLabel),
			SingleLine: true,
			Content: func() {
				choice := ui.NewSignal(state.Base)

				picker.Select(choice, baseChoices, picker.SelectOptions{
					Variant:      picker.SelectMinimal,
					FlushLeading: true,
					Label:        prop.Str(baseLabel),
					Query:        fieldSignal(&state.BaseQuery),
					OnChange: func() {
						state.Base = choice.Peek()
						defer state.Refresh()
						if o.OnBaseChange != nil {
							o.OnBaseChange(state.Base)
						}
					},
				}).Style(s.Font(tok.Typography.MonoFont))
			},
		})
	}
	if data.Branch != "" || len(data.BaseOptions) > 0 || data.Ahead > 0 || data.Behind > 0 {
		statusDesc := overviewComparisonLabel(state.Base, data)
		items = append(items, descriptions.DescriptionItem{
			ID: "git", Label: func() string { return panelText("threadPanelOverviewGitStatus", nil) }, SingleLine: true,
			Content: func() {
				ui.Textf("↑ %d   ↓ %d", data.Ahead, data.Behind).
					Style(s.FontSize(tok.Typography.Label), s.FontFeatures("tnum")).
					Tooltip(statusDesc).Label(statusDesc)
			},
		})
	}
	if data.PullRequest != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "pr", Label: func() string { return panelText("threadPanelOverviewPullRequest", nil) }, SingleLine: true, Value: prop.Str(data.PullRequest),
		})
	}
	if len(items) == 0 {
		return
	}

	labelWidth := float32(76)
	var labelWidths [12]float32
	for i, item := range items {
		w := ui.Untrack(func() float32 {
			return state.metaLabelWidthCache.Measure(textmeasure.Key{
				Text: prop.ReadText(item.Label),
				Font: tok.Typography.UIFont,
				Size: tok.Typography.Label,
			})
		})
		if i < len(labelWidths) {
			labelWidths[i] = w
		}
		if need := float32(math.Ceil(float64(w))) + theme.SpaceControl; need > labelWidth {
			labelWidth = need
		}
	}
	labelWidth = min(float32(132), max(float32(76), labelWidth))
	panelW := state.viewportHandle.Bounds().W
	if panelW <= 0 {
		panelW, _ = c.Size().Peek().Width, c.Size().Peek().Height
	}
	rowW := max(float32(0), panelW-2*overviewScrollPadX-24)
	effectiveLabelCol := labelWidth
	if rowW > 0 {
		effectiveLabelCol = min(labelWidth, rowW*0.42)
	}
	textBudget := max(float32(0), effectiveLabelCol-theme.SpaceControl)
	for i := range items {
		var w float32
		if i < len(labelWidths) {
			w = labelWidths[i]
		}
		items[i].SingleLine = w <= textBudget
	}
	descriptions.Descriptions(items, descriptions.Options{
		Label:      func() string { return panelText("threadPanelOverviewMetadata", nil) },
		Compact:    true,
		LabelWidth: labelWidth,
	}).Style(s.Padding(0, 12, 12)).Style(s.BorderWidth(0, 0, 1, 0)).Style(s.BorderColor(seamColor(tok)))
}

func renderOverviewSection(state *OverviewState, id, title string, count int, revealActions bool, actions, body func(), reduced bool) ui.Element {
	tok := *theme.TokensOf().Peek()
	open := state.Open[id]
	if open == nil {
		v := true
		state.Open[id] = &v
		open = &v
	}
	var section ui.Element
	withPanelReduced(reduced, func() {
		section = card.ExpandableCard(fieldSignal(open, state.Refresh), card.ExpandableCardOptions{
			Title:             prop.Str(title),
			Flat:              true,
			LeadingDisclosure: true,
			RevealActions:     revealActions,
			Summary: func() {
				ui.Text(fmt.Sprint(count)).Style(s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted))
			},
			Actions: actions,
		}, body).Key(id)
		if id == "artifacts" {
			section.Style(s.BorderWidth(0))
		}
	}, s.Width(s.Fill), s.MinWidth(0))
	return section
}

func renderOverviewListRows(state *OverviewState, id, label string, items []list.Item, timeline bool, trailing float32, fitViewport bool, onSelect func(string)) {
	lState := state.lists[id]
	if lState == nil {
		lState = &list.State{}
		state.lists[id] = lState
	}
	limit := 0
	if len(items) > 6 {
		limit = 5
	}
	if fitViewport && id == "commits" && state.autoCommitsLimit > 0 && state.autoCommitsLimit < len(items) && !state.Expanded[id] {
		limit = state.autoCommitsLimit
	}
	// Omit FillWidth so the stretched column absorbs both -6 DIP horizontal
	// margins and keeps list.Row's 6-DIP insets aligned with both edges of the section.
	ui.Column().Style(s.MinWidth(0), s.Margin(0, -theme.SpaceInline)).Children(func() {
		list.List(lState, items, list.Options{
			Label:         prop.Str(label),
			SelectedID:    prop.Str(state.Selected[id]),
			Timeline:      timeline,
			Limit:         func() int { return limit },
			Expanded:      prop.Flag(state.Expanded[id]),
			TrailingWidth: trailing,
			ActionsWidth:  overviewRowActionWidth,
			RevealActions: true,
			MoreLabel:     panelTextLive("threadPanelMoreItems", map[string]any{"count": max(0, len(items)-limit)}),
			LessLabel:     panelTextLive("threadPanelLessItems", nil),
			OnSelect: func(key string) {
				defer state.Refresh()
				state.Selected[id] = key
				if onSelect != nil {
					onSelect(key)
				}
			},
			OnExpandedChange: func(value bool) {
				state.Expanded[id] = value
				if value {
					state.userToggled[id] = true
				}
			},
		})
	})
}

func detectOverviewUserToggles(state *OverviewState) bool {
	changed := false
	for id, open := range state.Open {
		if open == nil {
			continue
		}
		if prev, seen := state.lastOpen[id]; seen && *open != prev {
			state.userToggled[id] = true
			if *open {
				switch id {
				case "files":
					state.FilesExpanded[id] = true
				case "commits", "artifacts":
					state.Expanded[id] = true
				}
			}
			changed = true
		}
	}
	return changed
}

func recordOverviewOpenSnapshot(state *OverviewState) {
	for id, open := range state.Open {
		if open != nil {
			state.lastOpen[id] = *open
		}
	}
}

func overviewEffectiveRootPath(data OverviewData) string {
	if data.RootPath != "" {
		return data.RootPath
	}
	return data.Directory
}

// syncOverviewFileTreeRoot retires every cached file-section tree and selection
// before conditional section rendering whenever the effective repository root
// changes, so sections omitted in the next repository (such as empty
// UncommittedFiles) cannot retain stale state if the host later switches back.
func syncOverviewFileTreeRoot(state *OverviewState, data OverviewData) {
	rootPath := overviewEffectiveRootPath(data)
	if !state.hasFileTreeRoot {
		state.fileTreeRoot = rootPath
		state.hasFileTreeRoot = true
		return
	}
	if state.fileTreeRoot == rootPath {
		return
	}
	state.fileTreeRoot = rootPath
	state.fileTreeGen++
	for id := range state.fileTrees {
		delete(state.Selected, id)
	}
	delete(state.Selected, "files")
	delete(state.Selected, "uncommitted")
	clear(state.fileTrees)
}

func overviewGitPathParts(raw string) (dir, base string) {
	return threadcore.GitPathParts(raw)
}

func overviewVisibleTreeRows(files []GitCommitFile) int {
	return threadcore.OverviewVisibleTreeRows(len(files), func(i int) string {
		return files[i].Path
	})
}

func overviewCountVisibleCollaborators(state *OverviewState, idx threadcore.OverviewCollabIndex) int {
	return threadcore.CountVisibleOverviewCollabs(idx, func(id string) bool {
		return state.CollaborationOpen[id] != nil && *state.CollaborationOpen[id]
	})
}

func overviewMetadataRowCount(state *OverviewState, data OverviewData) int {
	return threadcore.OverviewMetadataRowCount(threadcore.OverviewMetadataCounts{
		HasParentOptions: len(data.ParentOptions) > 0,
		ParentID:         state.Parent,
		HasProject:       data.Project != "",
		HasEnvironment:   data.Environment != "",
		HasMachine:       data.Machine != "",
		HasDirectory:     data.Directory != "",
		HasBranch:        data.Branch != "",
		HasBaseOptions:   len(data.BaseOptions) > 0,
		Ahead:            data.Ahead,
		Behind:           data.Behind,
		HasPullRequest:   data.PullRequest != "",
	})
}

func applyOverviewViewportFit(state *OverviewState, data OverviewData, includeArtifacts bool, getCollabIdx func() threadcore.OverviewCollabIndex) {
	availH := resolveViewportFitHeight(state.viewportHandle)
	if availH <= 0 {
		return
	}

	autoOpen := false
	if len(data.Automations) > 0 {
		autoOpen = *state.ensureOpenFlag("automations", true)
	}
	collabOpen := *state.ensureOpenFlag("collaboration", true)
	collabVisible := 0
	if collabOpen {
		collabVisible = overviewCountVisibleCollaborators(state, getCollabIdx())
	}
	forksOpen := false
	if len(data.Forks) > 0 {
		forksOpen = *state.ensureOpenFlag("forks", true)
	}
	uncommittedOpen := false
	uncommittedRows := 0
	if len(data.UncommittedFiles) > 0 {
		uncommittedOpen = *state.ensureOpenFlag("uncommitted", true)
		if uncommittedOpen {
			uncommittedRows = overviewVisibleTreeRows(data.UncommittedFiles)
		}
	}

	commitsOpen := state.ensureOpenFlag("commits", false)
	filesOpen := state.ensureOpenFlag("files", false)
	var artifactsOpen *bool
	if includeArtifacts {
		artifactsOpen = state.ensureOpenFlag("artifacts", false)
	}

	limits := threadcore.ComputeOverviewViewportFit(threadcore.OverviewViewportFitInput{
		AvailH:              availH,
		MetaRows:            overviewMetadataRowCount(state, data),
		AutomationsCount:    len(data.Automations),
		AutomationsOpen:     autoOpen,
		AutomationsExpanded: state.Expanded["automations"],
		CollabOpen:          collabOpen,
		CollabVisibleRows:   collabVisible,
		CollabSearchOpen:    state.CollaborationSearch,
		ForksCount:          len(data.Forks),
		ForksOpen:           forksOpen,
		ForksExpanded:       state.Expanded["forks"],
		UncommittedCount:    len(data.UncommittedFiles),
		UncommittedOpen:     uncommittedOpen,
		UncommittedTreeRows: uncommittedRows,
		CommitsCount:        len(data.Commits),
		CommitsOpen:         commitsOpen,
		CommitsManual:       state.userToggled["commits"] || state.Expanded["commits"],
		CommitsExpanded:     state.Expanded["commits"],
		FilesCount:          len(data.CommittedFiles),
		FilesOpen:           filesOpen,
		FilesManual:         state.userToggled["files"] || state.FilesExpanded["files"],
		FilesTreeRowsFor: func(shown int) int {
			return overviewVisibleTreeRows(data.CommittedFiles[:shown])
		},
		IncludeArtifacts: includeArtifacts,
		ArtifactsCount:   len(data.Artifacts),
		ArtifactsOpen:    artifactsOpen,
		ArtifactsManual:  state.userToggled["artifacts"] || state.Expanded["artifacts"] || state.ArtifactSearch,
		ArtifactSearch:   state.ArtifactSearch,
	})
	state.autoCommitsLimit = limits.Commits
	state.autoFilesLimit = limits.Files
	state.autoArtifactsLimit = limits.Artifacts
}
