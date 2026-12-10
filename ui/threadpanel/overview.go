package threadpanel

import (
	"fmt"
	"math"
	"path"
	"strings"

	"github.com/egoist/mygo/ui"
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

	hasArtifacts := len(data.Artifacts) > 0 || o.OnOpenArtifacts != nil
	if o.FitViewport {
		detectOverviewUserToggles(state)
		applyOverviewViewportFit(c, state, data, hasArtifacts)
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
				renderOverviewCollaboration(c, state, data, o, reduced)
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

// overviewGitPathParts splits a Git repository-relative path strictly on '/'
// while preserving literal backslashes inside file or directory names.
func overviewGitPathParts(raw string) (dir, base string) {
	cleaned := strings.TrimPrefix(path.Clean(raw), "./")
	dir = path.Dir(cleaned)
	if dir == "." || dir == "/" || dir == "" {
		dir = ""
	}
	base = path.Base(cleaned)
	return dir, base
}

func overviewVisibleTreeRows(files []GitCommitFile) int {
	dirs := make(map[string]struct{}, len(files))
	seen := make(map[string]bool, len(files))
	fileCount := 0
	for _, f := range files {
		if f.Path == "" || seen[f.Path] {
			continue
		}
		seen[f.Path] = true
		fileCount++
		dir, _ := overviewGitPathParts(f.Path)
		for cur := dir; cur != "" && cur != "." && cur != "/"; cur = path.Dir(cur) {
			dirs[cur] = struct{}{}
		}
	}
	return len(dirs) + fileCount
}

func overviewCountVisibleCollaborators(state *OverviewState, idx overviewCollabIndex) int {
	visiting := make(map[string]bool)
	var count func(parent string) int
	count = func(parent string) int {
		total := 0
		for _, id := range idx.children[parent] {
			if visiting[id] {
				continue
			}
			visiting[id] = true
			total++
			if state.CollaborationOpen[id] != nil && *state.CollaborationOpen[id] {
				total += count(id)
			}
			delete(visiting, id)
		}
		return total
	}
	return count("")
}

func overviewMetadataRowCount(state *OverviewState, data OverviewData) int {
	rows := 0
	if len(data.ParentOptions) > 0 {
		rows++
		if state.Parent != "" && state.Parent != "none" {
			rows++
		}
	}
	if data.Project != "" {
		rows++
	}
	if data.Environment != "" {
		rows++
	}
	if data.Machine != "" {
		rows++
	}
	if data.Directory != "" {
		rows++
	}
	if data.Branch != "" {
		rows++
	}
	if len(data.BaseOptions) > 0 {
		rows++
	}
	if data.Branch != "" || len(data.BaseOptions) > 0 || data.Ahead > 0 || data.Behind > 0 {
		rows++
	}
	if data.PullRequest != "" {
		rows++
	}
	return rows
}

func applyOverviewViewportFit(c *ui.Context, state *OverviewState, data OverviewData, includeArtifacts bool) {
	availH := resolveViewportFitHeight(c, state.viewportHandle)
	if availH <= 0 {
		return
	}

	const (
		scrollPadH   float32 = 20
		metaRowH     float32 = 28
		metaBasePadH float32 = 20
		sectionHeadH float32 = 42
		sectionPadH  float32 = 10
		gitHeadingH  float32 = 26
		listRowH     float32 = 28
		treeRowH     float32 = 26
		moreRowH     float32 = 28
	)

	metaRows := overviewMetadataRowCount(state, data)
	used := scrollPadH
	if metaRows > 0 {
		used += float32(metaRows)*metaRowH + metaBasePadH
	}

	if len(data.Automations) > 0 {
		autoOpen := state.ensureOpenFlag("automations", true)
		used += sectionHeadH
		if *autoOpen {
			shown := len(data.Automations)
			if shown > 6 && !state.Expanded["automations"] {
				shown = 5
				used += moreRowH
			}
			used += float32(shown)*listRowH + sectionPadH
		}
	}

	collabIdx := buildOverviewCollabIndex(data.Collaborators)
	collabOpen := state.ensureOpenFlag("collaboration", true)
	used += sectionHeadH
	if *collabOpen {
		used += float32(overviewCountVisibleCollaborators(state, collabIdx))*listRowH + sectionPadH
		if state.CollaborationSearch {
			used += 36
		}
	}

	used += gitHeadingH

	if len(data.Forks) > 0 {
		forksOpen := state.ensureOpenFlag("forks", true)
		used += sectionHeadH
		if *forksOpen {
			shown := len(data.Forks)
			if shown > 6 && !state.Expanded["forks"] {
				shown = 5
				used += moreRowH
			}
			used += float32(shown)*listRowH + sectionPadH
		}
	}

	if len(data.UncommittedFiles) > 0 {
		uncommittedOpen := state.ensureOpenFlag("uncommitted", true)
		used += sectionHeadH
		if *uncommittedOpen {
			used += float32(overviewVisibleTreeRows(data.UncommittedFiles))*treeRowH + sectionPadH
		}
	}

	// Reserve collapsed headers for the synchronized secondary group
	// (Commits, Files changed, and Artifacts when present) so every section header stays visible.
	commitsOpen := state.ensureOpenFlag("commits", false)
	filesOpen := state.ensureOpenFlag("files", false)
	var artifactsOpen *bool
	if includeArtifacts {
		artifactsOpen = state.ensureOpenFlag("artifacts", false)
		used += 3 * sectionHeadH
	} else {
		used += 2 * sectionHeadH
	}

	remaining := availH - used
	state.autoCommitsLimit = 0
	state.autoFilesLimit = 0
	state.autoArtifactsLimit = 0

	sectionCost := func(id string, quota int) float32 {
		switch id {
		case "commits":
			total := len(data.Commits)
			shown := total
			if quota > 0 && quota < total {
				shown = quota
			} else if quota == 0 && total > 6 && !state.Expanded["commits"] {
				shown = 5
			}
			cost := float32(shown)*listRowH + sectionPadH
			if shown < total {
				cost += moreRowH
			}
			return cost
		case "files":
			total := len(data.CommittedFiles)
			shown := total
			if quota > 0 && quota < total {
				shown = quota
			}
			cost := float32(overviewVisibleTreeRows(data.CommittedFiles[:shown]))*treeRowH + sectionPadH
			if shown < total {
				cost += moreRowH
			}
			return cost
		case "artifacts":
			total := len(data.Artifacts)
			shown := total
			if quota > 0 && quota < total {
				shown = quota
			}
			cost := float32(shown)*listRowH + sectionPadH
			if shown < total {
				cost += moreRowH
			}
			if state.ArtifactSearch {
				cost += 36
			}
			return cost
		default:
			return 0
		}
	}

	type secondarySpec struct {
		id    string
		open  *bool
		total int
		limit *int
	}
	allSecondary := []secondarySpec{
		{"commits", commitsOpen, len(data.Commits), &state.autoCommitsLimit},
		{"files", filesOpen, len(data.CommittedFiles), &state.autoFilesLimit},
	}
	if includeArtifacts {
		allSecondary = append(allSecondary, secondarySpec{"artifacts", artifactsOpen, len(data.Artifacts), &state.autoArtifactsLimit})
	}
	autoGroup := make([]viewportFitSection, 0, len(allSecondary))
	for _, sec := range allSecondary {
		manual := state.userToggled[sec.id] ||
			(sec.id == "commits" && state.Expanded["commits"]) ||
			(sec.id == "files" && state.FilesExpanded["files"]) ||
			(sec.id == "artifacts" && (state.Expanded["artifacts"] || state.ArtifactSearch))
		if manual {
			if *sec.open {
				remaining -= sectionCost(sec.id, 0)
			}
			continue
		}
		secID := sec.id
		autoGroup = append(autoGroup, viewportFitSection{
			open:  sec.open,
			total: sec.total,
			limit: sec.limit,
			cost: func(quota int) float32 {
				return sectionCost(secID, quota)
			},
		})
	}

	fitViewportSections(autoGroup, viewportFitConfig{
		remaining:      remaining,
		minQuota:       2,
		maxQuota:       5,
		foldOnOverflow: true,
	})
}
