package threadpanel

import (
	"fmt"
	"math"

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
func Overview(c *ui.Context, state *OverviewState, data OverviewData, o OverviewOptions) ui.Element {
	if state == nil {
		panic("threadpanel: Overview requires a non-nil *OverviewState")
	}
	state.EnsureInitialized(data)
	syncOverviewFileTreeRoot(state, data)
	reduced := motion.Reduced(c, o.ReduceMotion)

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
		applyOverviewViewportFit(c, state, data, hasArtifacts, getCollabIdx)
		recordOverviewOpenSnapshot(state)
	}

	root := ui.Column(c).Fill().MinWidth(0).MinHeight(0).Bind(&state.viewportHandle).
		Role(ui.RoleGroup).Label(panelText(c, "threadPanelOverviewTitle", nil))
	root.Children(func() {
		ui.Scroll(c).TrackScroll(&state.Scroll).Fill().Children(func() {
			ui.Column(c).FillWidth().MinWidth(0).Padding(8, overviewScrollPadX, 12).Children(func() {
				renderOverviewMetadata(c, state, data, o, reduced)
				if len(data.Automations) > 0 {
					renderOverviewAutomations(c, state, data, reduced)
				}
				renderOverviewCollaboration(c, state, data, o, reduced, getCollabIdx)
				renderOverviewGit(c, state, data, o, reduced, hasArtifacts)
				if hasArtifacts {
					renderOverviewArtifacts(c, state, data, o, reduced)
				}
			})
		})
	})

	if o.FitViewport && detectOverviewUserToggles(state) {
		recordOverviewOpenSnapshot(state)
		c.Invalidate()
	}
	return root
}

// renderOverviewTrailingSlot aligns a section header or row metric against a
// shared trailing action slot so Collaboration counts, Commit timestamps,
// Files changed totals, and FileTree rows share one right-column edge.
func renderOverviewTrailingSlot(c *ui.Context, content, action func()) {
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(overviewRowActionGap).Children(func() {
		if content != nil {
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Justify(ui.End).Children(content)
		}
		if action != nil {
			action()
		} else {
			ui.Box(c).Size(overviewRowActionWidth, overviewRowActionWidth).Shrink(0).AccessHidden(true)
		}
	})
}

func overviewCopyButton(c *ui.Context, label, value string, reduced bool) ui.Element {
	tok := theme.TokensOf(c)
	b := button.CopyButton(c, label, value, button.CopyButtonOptions{
		Style: button.Style{
			Variant:      button.Quiet,
			Size:         button.Small,
			IconOnly:     true,
			ReduceMotion: reduced,
		},
	}).Size(overviewRowActionWidth, overviewRowActionWidth).Shrink(0)
	if !b.Hovered() && !b.FocusVisible() {
		b.TextColor(tok.Text.Muted)
	}
	return b
}

func overviewDrillButton(c *ui.Context, label string, onClick func(), reduced bool) ui.Element {
	tok := theme.TokensOf(c)
	b := button.IconButton(c, label, icons.ArrowUpRight(), button.Style{
		Variant:      button.Quiet,
		Size:         button.Small,
		ReduceMotion: reduced,
	}).Size(overviewRowActionWidth, overviewRowActionWidth).Shrink(0).Tooltip(label).OnClick(onClick)
	if !b.Hovered() && !b.FocusVisible() {
		b.TextColor(tok.Text.Muted)
	}
	return b
}

func overviewPath(c *ui.Context, value, label string, reduced bool) {
	row := ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).AlignItems(ui.Center)
	row.Children(func() {
		descriptions.PathValue(c, value, descriptions.PathValueOptions{Compact: true, Mono: true}).Grow(1).MinWidth(0)
		action := overviewCopyButton(c.Key("copy"), label, value, reduced)
		if !row.Hovered() && !row.FocusWithin() {
			// Unlike a navigation row, this read-only field has no keyboard
			// stop that can reveal the action first. Keep the button tabbable.
			action.Opacity(0)
		}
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

func overviewComparisonLabel(c *ui.Context, base string, data OverviewData) string {
	ref := base
	if data.BaseRevision != "" {
		if ref != "" {
			ref += " · " + data.BaseRevision
		} else {
			ref = data.BaseRevision
		}
	}
	return panelText(c, "threadPanelOverviewAheadBehind", map[string]any{
		"ahead":  data.Ahead,
		"behind": data.Behind,
		"ref":    ref,
	})
}

func overviewSearchAction(c *ui.Context, sectionOpen, open *bool, query *string, target, trigger *ui.Handle, label, closeLabel string, reduced bool) {
	glyph := icons.Search()
	if *open {
		glyph, label = icons.X(), closeLabel
	}
	button.IconButton(c, label, glyph, button.Style{
		Variant:      button.Quiet,
		Size:         button.Small,
		ReduceMotion: reduced,
	}).Bind(trigger).Size(overviewRowActionWidth, overviewRowActionWidth).OnClick(func() {
		*open = !*open
		if !*open {
			*query = ""
		} else {
			*sectionOpen = true
			target.Focus(c)
		}
	})
}

func renderOverviewMetadata(c *ui.Context, state *OverviewState, data OverviewData, o OverviewOptions, reduced bool) {
	tok := theme.TokensOf(c)
	var items []descriptions.DescriptionItem

	if len(data.ParentOptions) > 0 {
		parentLabel := panelText(c, "threadPanelOverviewParent", nil)
		parentChoices := overviewSelectChoices(data.ParentOptions)
		items = append(items, descriptions.DescriptionItem{
			ID:         "parent",
			Label:      parentLabel,
			SingleLine: true,
			Content: func() {
				field := picker.Select(c, &state.Parent, parentChoices, picker.SelectOptions{
					Variant:      picker.SelectMinimal,
					FlushLeading: true,
					Label:        parentLabel,
					Query:        &state.ParentQuery,
					OnChange: func() {
						if o.OnParentChange != nil {
							o.OnParentChange(state.Parent)
						}
					},
				})
				if state.Parent == "none" || state.Parent == "" {
					field.TextColor(tok.Text.Muted)
				}
			},
		})
		if state.Parent != "" && state.Parent != "none" {
			notifyLabel := panelText(c, "threadPanelOverviewNotify", nil)
			notifyChoices := overviewSelectChoices(data.NotifyOptions)
			if len(notifyChoices) == 0 {
				notifyChoices = []picker.SelectOption{
					{ID: "changes", Label: panelText(c, "threadPanelOverviewOnChanges", nil)},
					{ID: "off", Label: panelText(c, "threadPanelOverviewOff", nil)},
				}
			}
			items = append(items, descriptions.DescriptionItem{
				ID:         "notify",
				Label:      notifyLabel,
				SingleLine: true,
				Content: func() {
					picker.Select(c, &state.Notify, notifyChoices, picker.SelectOptions{
						Variant:      picker.SelectMinimal,
						FlushLeading: true,
						Label:        notifyLabel,
						OnChange: func() {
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
			ID: "project", Label: panelText(c, "threadPanelOverviewProject", nil), SingleLine: true, Value: data.Project,
		})
	}
	if data.Environment != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "environment", Label: panelText(c, "threadPanelOverviewEnvironment", nil), SingleLine: true, Value: data.Environment,
		})
	}
	if data.Machine != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "machine", Label: panelText(c, "threadPanelOverviewMachine", nil), SingleLine: true, Value: data.Machine,
		})
	}
	if data.Directory != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "directory", Label: panelText(c, "threadPanelOverviewDirectory", nil), SingleLine: true,
			Content: func() {
				overviewPath(c, data.Directory, panelText(c, "threadPanelOverviewCopyDirectory", nil), reduced)
			},
		})
	}
	if data.Branch != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "branch", Label: panelText(c, "threadPanelGitBranch", nil), SingleLine: true,
			Content: func() {
				overviewPath(c, data.Branch, panelText(c, "threadPanelOverviewCopyBranch", nil), reduced)
			},
		})
	}
	if len(data.BaseOptions) > 0 {
		baseLabel := panelText(c, "threadPanelOverviewBase", nil)
		baseChoices := overviewSelectChoices(data.BaseOptions)
		items = append(items, descriptions.DescriptionItem{
			ID:         "base",
			Label:      baseLabel,
			SingleLine: true,
			Content: func() {
				picker.Select(c, &state.Base, baseChoices, picker.SelectOptions{
					Variant:      picker.SelectMinimal,
					FlushLeading: true,
					Label:        baseLabel,
					Query:        &state.BaseQuery,
					OnChange: func() {
						if o.OnBaseChange != nil {
							o.OnBaseChange(state.Base)
						}
					},
				}).Font(tok.Typography.MonoFont)
			},
		})
	}
	if data.Branch != "" || len(data.BaseOptions) > 0 || data.Ahead > 0 || data.Behind > 0 {
		statusDesc := overviewComparisonLabel(c, state.Base, data)
		items = append(items, descriptions.DescriptionItem{
			ID: "git", Label: panelText(c, "threadPanelOverviewGitStatus", nil), SingleLine: true,
			Content: func() {
				ui.Text(c, fmt.Sprintf("↑ %d   ↓ %d", data.Ahead, data.Behind)).
					FontSize(tok.Typography.Label).FontFeatures("tnum").
					Tooltip(statusDesc).Label(statusDesc)
			},
		})
	}
	if data.PullRequest != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "pr", Label: panelText(c, "threadPanelOverviewPullRequest", nil), SingleLine: true, Value: data.PullRequest,
		})
	}
	if len(items) == 0 {
		return
	}

	labelWidth := float32(76)
	var labelWidths [12]float32
	for i, item := range items {
		w := state.metaLabelWidthCache.Measure(c, textmeasure.Key{
			Text: item.Label,
			Font: tok.Typography.UIFont,
			Size: tok.Typography.Label,
		})
		if i < len(labelWidths) {
			labelWidths[i] = w
		}
		if need := float32(math.Ceil(float64(w))) + theme.SpaceControl; need > labelWidth {
			labelWidth = need
		}
	}
	labelWidth = min(float32(132), max(float32(76), labelWidth))
	panelW := state.viewportHandle.Bounds(c).W
	if panelW <= 0 {
		panelW, _ = c.Size()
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
	descriptions.Descriptions(c, descriptions.Options{
		Label:      panelText(c, "threadPanelOverviewMetadata", nil),
		Compact:    true,
		LabelWidth: labelWidth,
		Items:      items,
	}).Padding(0, 12, 12).BorderWidth(0, 0, 1, 0).BorderColor(seamColor(tok))
}

func renderOverviewSection(c *ui.Context, state *OverviewState, id, title string, count int, revealActions bool, actions, body func(), reduced bool) ui.Element {
	tok := theme.TokensOf(c)
	open := state.Open[id]
	if open == nil {
		v := true
		state.Open[id] = &v
		open = &v
	}
	c.Key(id)
	section := card.ExpandableCard(c, open, card.ExpandableCardOptions{
		Title:             title,
		Flat:              true,
		LeadingDisclosure: true,
		RevealActions:     revealActions,
		ReduceMotion:      reduced,
		Summary: func() {
			ui.Text(c, fmt.Sprint(count)).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(tok.Text.Muted)
		},
		Actions: actions,
	}, body)
	if id == "artifacts" {
		section.BorderWidth(0)
	}
	return section
}

func renderOverviewListRows(c *ui.Context, state *OverviewState, id, label string, items []list.Item, timeline bool, trailing float32, fitViewport bool, onSelect func(string)) {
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
	c.Key(id)
	// Omit FillWidth so the stretched column absorbs both -6 DIP horizontal
	// margins and keeps list.Row's 6-DIP insets aligned with both edges of the section.
	ui.Column(c).MinWidth(0).Margin(0, -theme.SpaceInline).Children(func() {
		list.List(c, lState, items, list.Options{
			Label:         label,
			SelectedID:    state.Selected[id],
			Timeline:      timeline,
			Limit:         limit,
			Expanded:      state.Expanded[id],
			TrailingWidth: trailing,
			ActionsWidth:  overviewRowActionWidth,
			RevealActions: true,
			MoreLabel:     panelText(c, "threadPanelMoreItems", map[string]any{"count": max(0, len(items)-limit)}),
			LessLabel:     panelText(c, "threadPanelLessItems", nil),
			OnSelect: func(key string) {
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

func gitCommitFilePath(f GitCommitFile) string { return f.Path }

func overviewGitPathParts(raw string) (dir, base string) {
	return threadcore.GitPathParts(raw)
}

func overviewVisibleTreeRows(files []GitCommitFile) int {
	return threadcore.OverviewVisibleTreeRows(files, gitCommitFilePath)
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

func applyOverviewViewportFit(c *ui.Context, state *OverviewState, data OverviewData, includeArtifacts bool, getCollabIdx func() threadcore.OverviewCollabIndex) {
	availH := resolveViewportFitHeight(c, state.viewportHandle)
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
