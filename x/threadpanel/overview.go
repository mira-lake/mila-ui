package threadpanel

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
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
func Overview(state *OverviewState, data *ui.Signal[*OverviewData], o OverviewOptions) ui.Element {
	if state == nil {
		panic("threadpanel: Overview requires a non-nil *OverviewState")
	}
	c := ui.Current()
	tokens := theme.TokensOf()

	peekData := func() OverviewData {
		if d := peekPtr(data); d != nil {
			return *d
		}
		return OverviewData{}
	}

	root := panelFrame().Role(ui.RoleGroup).Label(i18n.Live(c, "threadPanelOverviewTitle")).Ref(&state.viewportHandle)
	ui.OnCleanup(func() {
		if state.viewportHandle == root {
			state.viewportHandle = ui.Element{}
		}
	})

	sizeRev := ui.NewSignal(uint64(0)).OwnedWrite()
	fitRev := ui.NewSignal(uint64(0)).OwnedWrite()
	var lastRootSize ui.Size
	mount.WatchSize(root, &lastRootSize, func(wChanged, hChanged bool) {
		if wChanged {
			sizeRev.Set(sizeRev.Peek() + 1)
		}
		if o.FitViewport && (wChanged || hChanged) {
			fitRev.Set(fitRev.Peek() + 1)
		}
	})

	prepare := func() {
		var d OverviewData
		if p := peekPtr(data); p != nil {
			d = *p
		}
		state.EnsureInitialized(d)
		syncOverviewFileTreeRoot(state, d)
		hasArtifacts := len(d.Artifacts) > 0 || o.OnOpenArtifacts != nil
		if o.FitViewport {
			detectOverviewUserToggles(state)
			var collabIdx threadcore.OverviewCollabIndex
			var hasIdx bool
			getIdx := func() threadcore.OverviewCollabIndex {
				if !hasIdx {
					collabIdx = buildOverviewCollabIndex(d.Collaborators)
					hasIdx = true
				}
				return collabIdx
			}
			applyOverviewViewportFit(state, d, hasArtifacts, getIdx)
			recordOverviewOpenSnapshot(state)
		}
	}
	prepare()

	prepGen := ui.NewSignal(uint64(0)).OwnedWrite()
	readers.WatchChange(func() any {
		d := readPtr(data)
		rev := state.changes()
		var fr uint64
		if o.FitViewport {
			fr = fitRev.Get()
		}
		return struct {
			d   *OverviewData
			rev uint64
			fr  uint64
		}{d, rev, fr}
	}, func() {
		prepare()
		prepGen.Set(prepGen.Peek() + 1)
	})

	return root.Children(func() {
		ui.ScrollView().TrackScroll(scrollState(&state.Scroll)).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(8, overviewScrollPadX, 12)).Children(func() {
				// Metadata section.
				ui.DynamicOn(func() any {
					tok := tokens.Get()
					return struct {
						gen    uint64
						sizeR  uint64
						locale string
						font   string
						size   float32
					}{prepGen.Get(), sizeRev.Get(), c.Locale(), tok.Typography.UIFont, tok.Typography.Label}
				}, func(v any) {
					locale := v.(struct {
						gen    uint64
						sizeR  uint64
						locale string
						font   string
						size   float32
					}).locale
					renderOverviewMetadata(state, peekData(), o, locale)
				})

				// Automations section.
				ui.DynamicOn(func() any {
					return struct {
						gen    uint64
						locale string
					}{prepGen.Get(), c.Locale()}
				}, func(v any) {
					locale := v.(struct {
						gen    uint64
						locale string
					}).locale
					d := peekData()
					if len(d.Automations) > 0 {
						renderOverviewAutomations(state, d, locale)
					}
				})

				// Collaboration section (outer card + SearchInput stay mounted across data, theme, and locale updates).
				renderOverviewCollaboration(state, peekData, prepGen, o)

				// Git section (forks, commits, files changed, uncommitted).
				ui.DynamicOn(func() any {
					tok := tokens.Get()
					return struct {
						gen    uint64
						locale string
						font   string
						size   float32
					}{prepGen.Get(), c.Locale(), tok.Typography.UIFont, tok.Typography.Caption}
				}, func(v any) {
					locale := v.(struct {
						gen    uint64
						locale string
						font   string
						size   float32
					}).locale
					d := peekData()
					hasArtifacts := len(d.Artifacts) > 0 || o.OnOpenArtifacts != nil
					renderOverviewGit(state, d, o, hasArtifacts, locale)
				})

				// Artifacts section (outer card + SearchInput stay mounted across data, theme, and locale updates).
				renderOverviewArtifacts(state, peekData, prepGen, o)
			})
		})
	})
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

func overviewCopyButton(label prop.Text, value string) ui.Element {
	b := button.CopyButton(propTextOr(label, ""), value, button.CopyButtonOptions{
		RetainFocus: true,
		Style: button.Style{
			Variant:  button.Quiet,
			Size:     button.Small,
			IconOnly: true,
		},
	}).Style(s.Width(overviewRowActionWidth), s.Height(overviewRowActionWidth), s.NoShrink(true))
	b.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
		hot := s.TextColor(tok.Text.Primary)
		return s.Of(s.TextColor(tok.Text.Muted), s.Hover(hot), s.FocusVisible(hot))
	}))
	return b
}

func overviewDrillButton(label prop.Text, onClick func()) ui.Element {
	lbl := propTextOr(label, "")
	b := bindPanelClick(button.IconButton(lbl, icons.ArrowUpRight(), button.Style{
		Variant: button.Quiet,
		Size:    button.Small,
	}).Style(s.Width(overviewRowActionWidth), s.Height(overviewRowActionWidth), s.NoShrink(true)).Tooltip(lbl), onClick)
	b.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
		hot := s.TextColor(tok.Text.Primary)
		return s.Of(s.TextColor(tok.Text.Muted), s.Hover(hot), s.FocusVisible(hot))
	}))
	return b
}

func overviewPath(value string, label prop.Text) {
	row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro), s.Align(s.Center))
	row.Children(func() {
		descriptions.PathValue(value, descriptions.PathValueOptions{Compact: true, Mono: true}).Style(s.Grow(1), s.MinWidth(0))
		action := overviewCopyButton(label, value)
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

func overviewComparisonLabel(locale, base string, data OverviewData) string {
	ref := base
	if data.BaseRevision != "" && data.BaseRevision != ref {
		if ref != "" {
			ref += " · " + data.BaseRevision
		} else {
			ref = data.BaseRevision
		}
	}
	return panelTextFor(locale, "threadPanelOverviewAheadBehind", map[string]any{
		"ahead":  data.Ahead,
		"behind": data.Behind,
		"ref":    ref,
	})
}

func overviewSearchAction(state *OverviewState, sectionOpen, open *bool, query *string, target, trigger *ui.Element, label, closeLabel prop.Text) {
	glyph := icons.Search()
	activeLabel := label
	if *open {
		glyph, activeLabel = icons.X(), closeLabel
	}
	btn := button.IconButton(activeLabel, glyph, button.Style{
		Variant: button.Quiet,
		Size:    button.Small,
	}).Ref(trigger).Style(s.Width(overviewRowActionWidth), s.Height(overviewRowActionWidth))
	ui.OnCleanup(func() {
		if *trigger == btn {
			*trigger = ui.Element{}
		}
	})
	if *open {
		// A new close action can appear under the pointer during search.
		// Its first layout must finish before a warm tooltip can take over.
		size := btn.Size()
		btn.Tooltip(func() string {
			if size.Get().Width == 0 {
				return ""
			}
			return prop.ReadText(activeLabel)
		})
	}
	bindPanelClick(btn, func() {
		defer state.Refresh()
		*open = !*open
		if !*open {
			*query = ""
		} else {
			if sectionOpen != nil {
				*sectionOpen = true
			}
			state.pendingSearch = target
		}
	})
}

func renderOverviewMetadata(state *OverviewState, data OverviewData, o OverviewOptions, locale string) {
	c := ui.Current()
	tokens := theme.TokensOf()
	tok := *tokens.Peek()
	monoFont := func() string { return tokens.Get().Typography.MonoFont }
	var items []descriptions.DescriptionItem

	if len(data.ParentOptions) > 0 {
		parentLabel := i18n.Live(c, "threadPanelOverviewParent")
		parentChoices := overviewSelectChoices(data.ParentOptions)
		items = append(items, descriptions.DescriptionItem{
			ID:         "parent",
			Label:      parentLabel,
			SingleLine: true,
			Content: func() {
				choice := ui.NewSignal(state.Parent)
				field := picker.Select(choice, parentChoices, picker.SelectOptions{
					Variant:      picker.SelectMinimal,
					FlushLeading: true,
					Label:        parentLabel,
					Query:        state.bindString(&state.ParentQuery),
					OnChange: func() {
						state.Parent = choice.Peek()
						defer state.Refresh()
						if o.OnParentChange != nil {
							o.OnParentChange(state.Parent)
						}
					},
				})
				if state.Parent == "none" || state.Parent == "" {
					field.Style(paintutil.MutedText(tokens))
				}
			},
		})
		if state.Parent != "" && state.Parent != "none" {
			notifyLabel := i18n.Live(c, "threadPanelOverviewNotify")
			notifyChoices := overviewSelectChoices(data.NotifyOptions)
			if len(notifyChoices) == 0 {
				notifyChoices = []picker.SelectOption{
					{ID: "changes", Label: panelTextFor(locale, "threadPanelOverviewOnChanges", nil)},
					{ID: "off", Label: panelTextFor(locale, "threadPanelOverviewOff", nil)},
				}
			}
			items = append(items, descriptions.DescriptionItem{
				ID:         "notify",
				Label:      notifyLabel,
				SingleLine: true,
				Content: func() {
					choice := ui.NewSignal(state.Notify)
					picker.Select(choice, notifyChoices, picker.SelectOptions{
						Variant:      picker.SelectMinimal,
						FlushLeading: true,
						Label:        notifyLabel,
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
			ID: "project", Label: i18n.Live(c, "threadPanelOverviewProject"), SingleLine: true, Value: prop.Str(data.Project),
		})
	}
	if data.Environment != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "environment", Label: i18n.Live(c, "threadPanelOverviewEnvironment"), SingleLine: true, Value: prop.Str(data.Environment),
		})
	}
	if data.Machine != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "machine", Label: i18n.Live(c, "threadPanelOverviewMachine"), SingleLine: true, Value: prop.Str(data.Machine),
		})
	}
	if data.Directory != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "directory", Label: i18n.Live(c, "threadPanelOverviewDirectory"), SingleLine: true,
			Content: func() {
				overviewPath(data.Directory, i18n.Live(c, "threadPanelOverviewCopyDirectory"))
			},
		})
	}
	if data.Branch != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "branch", Label: i18n.Live(c, "threadPanelGitBranch"), SingleLine: true,
			Content: func() {
				overviewPath(data.Branch, i18n.Live(c, "threadPanelOverviewCopyBranch"))
			},
		})
	}
	if len(data.BaseOptions) > 0 {
		baseLabel := i18n.Live(c, "threadPanelOverviewBase")
		baseChoices := overviewSelectChoices(data.BaseOptions)
		items = append(items, descriptions.DescriptionItem{
			ID:         "base",
			Label:      baseLabel,
			SingleLine: true,
			Content: func() {
				choice := ui.NewSignal(state.Base)
				picker.Select(choice, baseChoices, picker.SelectOptions{
					Variant:      picker.SelectMinimal,
					FlushLeading: true,
					Label:        baseLabel,
					Query:        state.bindString(&state.BaseQuery),
					OnChange: func() {
						state.Base = choice.Peek()
						defer state.Refresh()
						if o.OnBaseChange != nil {
							o.OnBaseChange(state.Base)
						}
					},
				}).Style(s.Font(monoFont))
			},
		})
	}
	if data.Branch != "" || len(data.BaseOptions) > 0 || data.Ahead > 0 || data.Behind > 0 {
		statusDesc := overviewComparisonLabel(locale, state.Base, data)
		items = append(items, descriptions.DescriptionItem{
			ID: "git", Label: i18n.Live(c, "threadPanelOverviewGitStatus"), SingleLine: true,
			Content: func() {
				ui.Textf("↑ %d   ↓ %d", data.Ahead, data.Behind).
					Style(paintutil.LabelSize(tokens), s.FontFeatures("tnum")).
					Tooltip(statusDesc).Label(statusDesc)
			},
		})
	}
	if data.PullRequest != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "pr", Label: i18n.Live(c, "threadPanelOverviewPullRequest"), SingleLine: true, Value: prop.Str(data.PullRequest),
		})
	}
	items = append(items, data.Metadata...)
	if len(items) == 0 {
		return
	}

	labelWidth := float32(76)
	labelWidths := make([]float32, len(items))
	for i, item := range items {
		w := ui.Untrack(func() float32 {
			return state.metaLabelWidthCache.Measure(textmeasure.Key{
				Text: prop.ReadText(item.Label),
				Font: tok.Typography.UIFont,
				Size: tok.Typography.Label,
			})
		})
		labelWidths[i] = w
		if need := float32(math.Ceil(float64(w))) + theme.SpaceControl; need > labelWidth {
			labelWidth = need
		}
	}
	labelWidth = min(float32(132), max(float32(76), labelWidth))
	panelW := state.viewportHandle.Bounds().W
	if panelW <= 0 {
		panelW = c.Size().Peek().Width
	}
	rowW := max(float32(0), panelW-2*overviewScrollPadX-24)
	effectiveLabelCol := labelWidth
	if rowW > 0 {
		effectiveLabelCol = min(labelWidth, rowW*0.42)
	}
	textBudget := max(float32(0), effectiveLabelCol-theme.SpaceControl)
	for i := range items {
		items[i].SingleLine = labelWidths[i] <= textBudget
	}
	descriptions.Descriptions(items, descriptions.Options{
		Label:      i18n.Live(c, "threadPanelOverviewMetadata"),
		Compact:    true,
		LabelWidth: labelWidth,
	}).Style(s.Padding(0, 12, 12), s.BorderWidth(0, 0, 1, 0), seamBorderColor(tokens))
}

func renderOverviewSection(state *OverviewState, id string, title prop.Text, count func() int, revealActions bool, actions, body func()) ui.Element {
	tokens := theme.TokensOf()
	open := state.Open[id]
	if open == nil {
		v := true
		state.Open[id] = &v
		open = &v
	}
	section := card.ExpandableCard(state.bindBool(open, func() { state.Refresh() }), card.ExpandableCardOptions{
		Title:             title,
		Flat:              true,
		LeadingDisclosure: true,
		RevealActions:     revealActions,
		Summary: func() {
			ui.Show(func() bool { return count() >= 0 }, func() {
				ui.Text(func() string { return fmt.Sprint(count()) }).Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"))
			})
		},
		Actions: actions,
	}, body).Key(id).Style(s.Width(s.Fill), s.MinWidth(0))
	if id == "artifacts" {
		section.Style(s.BorderWidth(0))
	}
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
	if fitViewport && id == "commits" && state.autoCommitsLimit > 0 && state.autoCommitsLimit < len(items) {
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
				state.setListExpanded(id, value)
			},
		})
	})
}

func (state *OverviewState) setListExpanded(id string, expanded bool) {
	if state == nil {
		return
	}
	if state.Expanded == nil {
		state.Expanded = make(map[string]bool)
	}
	state.Expanded[id] = expanded
	if expanded {
		if state.userToggled == nil {
			state.userToggled = make(map[string]bool)
		}
		state.userToggled[id] = true
	}
	state.Refresh()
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

// syncOverviewFileTreeRoot retires cached file-section trees and selections
// before conditional section rendering whenever the effective repository root
// changes or a file group becomes empty, so folded or omitted sections cannot
// retain stale tree models or restore old selections when the same paths return.
func syncOverviewFileTreeRoot(state *OverviewState, data OverviewData) {
	rootPath := overviewEffectiveRootPath(data)
	if !state.hasFileTreeRoot {
		state.fileTreeRoot = rootPath
		state.hasFileTreeRoot = true
	} else if state.fileTreeRoot != rootPath {
		state.fileTreeRoot = rootPath
		state.fileTreeGen++
		for id := range state.fileTrees {
			delete(state.Selected, id)
		}
		delete(state.Selected, "files")
		delete(state.Selected, "uncommitted")
		clear(state.fileTrees)
		return
	}
	retireEmpty := func(id string, empty bool) {
		if !empty {
			return
		}
		if state.fileTrees[id] != nil {
			delete(state.fileTrees, id)
			state.fileTreeGen++
		}
		delete(state.Selected, id)
	}
	retireEmpty("files", len(data.CommittedFiles) == 0)
	retireEmpty("uncommitted", len(data.UncommittedFiles) == 0)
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
	return len(data.Metadata) + threadcore.OverviewMetadataRowCount(threadcore.OverviewMetadataCounts{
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
		CommitsLimit:        state.autoCommitsLimit,
		FilesCount:          len(data.CommittedFiles),
		FilesOpen:           filesOpen,
		FilesManual:         state.userToggled["files"] || state.FilesExpanded["files"],
		FilesTreeRowsFor: func(shown int) int {
			return overviewVisibleTreeRows(data.CommittedFiles[:shown])
		},
		IncludeArtifacts:  includeArtifacts,
		ArtifactsCount:    len(data.Artifacts),
		ArtifactsOpen:     artifactsOpen,
		ArtifactsManual:   state.userToggled["artifacts"] || state.Expanded["artifacts"] || state.ArtifactSearch,
		ArtifactsExpanded: state.Expanded["artifacts"],
		ArtifactsLimit:    state.autoArtifactsLimit,
		ArtifactSearch:    state.ArtifactSearch,
	})
	// Manual sections have no new quota. Keep the preview size so List can
	// offer its collapse button and restore the same rows after expansion.
	if !state.userToggled["commits"] {
		state.autoCommitsLimit = limits.Commits
	}
	state.autoFilesLimit = limits.Files
	if !state.userToggled["artifacts"] {
		state.autoArtifactsLimit = limits.Artifacts
	}
}
