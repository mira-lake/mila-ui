package threadpanel

import (
	"fmt"
	"math"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

const (
	// Shared right-column alignment geometry inside the Overview scroll panel.
	// Commit RelativeTime buttons carry 4 DIP horizontal padding + 1 DIP border
	// on each side (5 DIP), placing their right text edge 47 DIP inside the panel
	// right edge (scrollPad 4 + cardPad 8 + actionSlot 24 + gap 6 + buttonFace 5).
	overviewScrollPadX        float32 = 4
	overviewCardPadX          float32 = 8
	overviewSectionInnerPadX  float32 = overviewScrollPadX + overviewCardPadX
	overviewRowActionWidth    float32 = 24
	overviewRowActionGap      float32 = 6
	overviewRelativeTimeInset float32 = 5
	overviewRightColumnInset  float32 = overviewSectionInnerPadX + overviewRowActionWidth + overviewRowActionGap + overviewRelativeTimeInset
	overviewFileStatsPadX     float32 = 4
	overviewFileTreeEdgePadX  float32 = 8

	// Derived trailing insets so Collaboration counts, Commit timestamps,
	// Files changed totals, and FileTree rows share overviewRightColumnInset.
	overviewFilesHeaderPadEnd  float32 = overviewRightColumnInset - overviewScrollPadX - overviewCardPadX - overviewFileStatsPadX
	overviewFileRowStatsPadEnd float32 = overviewRightColumnInset - overviewSectionInnerPadX - overviewFileTreeEdgePadX - overviewFileStatsPadX
	overviewFileDirCountPadEnd float32 = overviewRightColumnInset - overviewSectionInnerPadX - overviewFileTreeEdgePadX
	overviewFileTrailingWidth  float32 = 76 + overviewFileRowStatsPadEnd
	overviewCollabCountWidth   float32 = 16 + overviewRelativeTimeInset

	overviewSelectMinimalLeadingInset float32 = -8
)

// Overview renders the session summary inspector panel showing thread metadata,
// optional automations, collaboration tree, Git commits and changed file tree,
// and deliverables. It performs no I/O and renders full-bleed inside its parent.
func Overview(c *ui.Context, state *OverviewState, data OverviewData, o OverviewOptions) ui.Element {
	if state == nil {
		state = &OverviewState{}
	}
	state.EnsureInitialized(data)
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

func overviewCopyButton(c *ui.Context, label, value string, reduced bool) ui.Element {
	tok := theme.TokensOf(c)
	b := button.CopyButton(c, label, value, button.CopyButtonOptions{
		Style: button.Style{
			Variant:      button.Quiet,
			Size:         button.Small,
			IconOnly:     true,
			ReduceMotion: true,
		},
	}).Size(overviewRowActionWidth, overviewRowActionWidth).Shrink(0)
	_ = reduced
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
					Variant: picker.SelectMinimal,
					Label:   parentLabel,
					Query:   &state.ParentQuery,
					OnChange: func() {
						if o.OnParentChange != nil {
							o.OnParentChange(state.Parent)
						}
					},
				}).MarginStart(overviewSelectMinimalLeadingInset)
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
						Variant: picker.SelectMinimal,
						Label:   notifyLabel,
						OnChange: func() {
							if o.OnNotifyChange != nil {
								o.OnNotifyChange(state.Notify)
							}
						},
					}).MarginStart(overviewSelectMinimalLeadingInset)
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
			SingleLine: !strings.HasPrefix(c.Locale(), "en"),
			Content: func() {
				picker.Select(c, &state.Base, baseChoices, picker.SelectOptions{
					Variant: picker.SelectMinimal,
					Label:   baseLabel,
					Query:   &state.BaseQuery,
					OnChange: func() {
						if o.OnBaseChange != nil {
							o.OnBaseChange(state.Base)
						}
					},
				}).Font(tok.Typography.MonoFont).MarginStart(overviewSelectMinimalLeadingInset)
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
	if strings.HasPrefix(c.Locale(), "en") {
		labelWidth = 132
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
	ui.Column(c).MinWidth(0).Margin(0, -6).Children(func() {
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

func renderOverviewAutomations(c *ui.Context, state *OverviewState, data OverviewData, reduced bool) {
	label := panelText(c, "threadPanelOverviewAutomations", nil)
	items := make([]list.Item, 0, len(data.Automations))
	for _, auto := range data.Automations {
		items = append(items, list.Item{
			ID:      auto.ID,
			Title:   auto.Title,
			Context: auto.Schedule,
			Icon:    icons.Clock(),
		})
	}
	renderOverviewSection(c, state, "automations", label, len(items), true, nil, func() {
		renderOverviewListRows(c, state, "automations", label, items, false, 0, false, nil)
	}, reduced)
}

type overviewCollabIndex struct {
	byID        map[string]OverviewCollaborator
	children    map[string][]string
	descendants map[string]int
}

func buildOverviewCollabIndex(collaborators []OverviewCollaborator) overviewCollabIndex {
	idx := overviewCollabIndex{
		byID:        make(map[string]OverviewCollaborator, len(collaborators)),
		children:    make(map[string][]string, len(collaborators)+1),
		descendants: make(map[string]int, len(collaborators)),
	}
	for _, item := range collaborators {
		if _, exists := idx.byID[item.ID]; !exists {
			idx.byID[item.ID] = item
		}
		idx.children[item.ParentID] = append(idx.children[item.ParentID], item.ID)
	}
	state := make(map[string]uint8, len(collaborators)) // 1=visiting, 2=done
	var count func(id string) int
	count = func(id string) int {
		if state[id] == 2 {
			return idx.descendants[id]
		}
		if state[id] == 1 {
			return 0
		}
		state[id] = 1
		total := 0
		for _, child := range idx.children[id] {
			if state[child] == 1 {
				continue
			}
			total += 1 + count(child)
		}
		state[id] = 2
		idx.descendants[id] = total
		return total
	}
	for _, item := range collaborators {
		count(item.ID)
	}
	return idx
}

func overviewCollaboratorByID(collaborators []OverviewCollaborator, id string) OverviewCollaborator {
	for _, item := range collaborators {
		if item.ID == id {
			return item
		}
	}
	return OverviewCollaborator{}
}

func overviewFindCollaborator(collaborators []OverviewCollaborator, ref string) (OverviewCollaborator, bool) {
	if ref == "" {
		return OverviewCollaborator{}, false
	}
	for _, item := range collaborators {
		if item.ID == ref {
			return item, true
		}
	}
	for _, item := range collaborators {
		if item.Title == ref {
			return item, true
		}
	}
	return OverviewCollaborator{}, false
}

func resolveOverviewArtifactVersion(state *OverviewState, art Artifact) string {
	if len(art.Revisions) == 0 {
		return ""
	}
	if state != nil && state.ArtifactVersions != nil {
		if cur := state.ArtifactVersions[art.ID]; cur != "" {
			for _, rev := range art.Revisions {
				if rev.ID == cur {
					return cur
				}
			}
		}
	}
	return art.Revisions[len(art.Revisions)-1].ID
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

func renderOverviewCollaboration(c *ui.Context, state *OverviewState, data OverviewData, o OverviewOptions, reduced bool) {
	tok := theme.TokensOf(c)
	title := panelText(c, "threadPanelOverviewCollaboration", nil)
	openSessionLabel := panelText(c, "threadPanelOverviewOpenSession", nil)

	var actions func()
	revealActions := !state.CollaborationSearch
	if o.OnOpenCollaboration != nil {
		revealActions = false
		actions = func() {
			overviewDrillButton(c, panelText(c, "threadPanelOverviewOpenSection", map[string]any{"section": title}), o.OnOpenCollaboration, reduced)
		}
	} else {
		actions = func() {
			overviewSearchAction(
				c,
				state.Open["collaboration"],
				&state.CollaborationSearch,
				&state.CollaborationQuery,
				&state.collabQueryField,
				&state.collabSearchButton,
				panelText(c, "threadPanelOverviewSearchCollaboration", nil),
				panelText(c, "threadPanelOverviewCloseCollaborationSearch", nil),
				reduced,
			)
		}
	}

	renderOverviewSection(c, state, "collaboration", title, len(data.Collaborators), revealActions, actions, func() {
		if o.OnOpenCollaboration == nil && state.CollaborationSearch {
			searchLabel := panelText(c, "threadPanelOverviewSearchCollaboration", nil)
			ed := input.SearchInput(c.Key("collaboration-query"), &state.CollaborationQuery, input.SearchOptions{
				Label:        searchLabel,
				Placeholder:  searchLabel,
				Size:         button.Small,
				HideIcon:     true,
				ReduceMotion: reduced,
			}).Bind(&state.collabQueryField)
			if state.CollaborationQuery == "" {
				ed.OnShortcut(0, ui.KeyEscape, func() {
					state.CollaborationSearch = false
					state.CollaborationQuery = ""
					state.collabSearchButton.Focus(c)
				})
			}
		}

		idx := buildOverviewCollabIndex(data.Collaborators)
		roots := idx.children[""]
		children := func(id string) []string { return idx.children[id] }
		filtered := o.OnOpenCollaboration == nil && strings.TrimSpace(state.CollaborationQuery) != ""
		if filtered {
			projection := make(map[string][]string)
			needle := strings.ToLower(strings.TrimSpace(state.CollaborationQuery))
			visiting := make(map[string]bool)
			var project func(string) bool
			project = func(id string) bool {
				if visiting[id] {
					return false
				}
				visiting[id] = true
				defer delete(visiting, id)
				item := idx.byID[id]
				for _, child := range idx.children[id] {
					if project(child) {
						projection[id] = append(projection[id], child)
					}
				}
				return strings.Contains(strings.ToLower(item.Title), needle) || len(projection[id]) > 0
			}
			roots = nil
			for _, root := range idx.children[""] {
				if project(root) {
					roots = append(roots, root)
				}
			}
			children = func(id string) []string { return projection[id] }
			key := c.Locale() + ":" + needle
			if state.collabFilterKey != key {
				state.collabFilterKey = key
				state.CollaborationFilterOpen = make(map[string]*bool)
				for id := range projection {
					*state.collabDisclosure(id, true) = true
				}
			}
		} else {
			state.collabFilterKey = ""
		}

		if len(roots) == 0 {
			ui.Text(c, panelText(c, "threadPanelOverviewNoCollaborators", nil)).
				FontSize(tok.Typography.Label).TextColor(tok.Text.Muted).Padding(6, 0)
			return
		}

		openCollab := func(id string) {
			state.CollaborationRequested = id
			if o.OnOpenSession != nil {
				o.OnOpenSession(id)
			}
		}

		treeKey := "collaboration-tree"
		if filtered {
			treeKey += "-search"
		}
		tree := ui.TreeBase(c.Key(treeKey))
		tree.Root.Label(title).FillWidth().MinWidth(0).Gap(2).Children(func() {
			visiting := make(map[string]bool)
			var build func(string)
			build = func(id string) {
				if visiting[id] {
					return
				}
				visiting[id] = true
				defer delete(visiting, id)
				item := idx.byID[id]
				kids := children(id)
				var open *bool
				if len(kids) > 0 {
					open = state.collabDisclosure(id, filtered)
				}
				part := tree.Item(open)
				isCurrent := data.CurrentCollaboratorID != "" && data.CurrentCollaboratorID == id
				row := sidebar.StyleNavigationRow(c, part.Row, 0, isCurrent).
					Height(28).Padding(0).PaddingStart(float32(part.Depth()) * 16).
					Gap(overviewRowActionGap).Label(item.Title).TextColor(tok.Text.Primary).FontWeight(400).
					OnClick(func() { openCollab(id) })
				count := idx.descendants[id]
				statusText := status.SessionStatusText(c, item.Tone)
				row.Description(statusText)
				if isCurrent {
					row.Background(tok.Surface.Hover)
				}
				if row.Focused() {
					state.CollaborationSelected = id
					// Source location also needs a visible focus cue after a
					// pointer action, without asserting the host's current session.
					if !row.FocusVisible() {
						ink, radius := tok.Border.Subtle, tok.Radius.Small
						row.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, ink, radius, 1) })
					}
				}
				row.Children(func() {
					arrow := ui.Box(c.Key("disclosure")).Size(14, 28).Shrink(0).Center().AccessHidden(true)
					if open != nil {
						arrow.Cursor(ui.CursorPointer).OnClick(func() { *open = !*open })
						glyph := icons.ChevronRight()
						if c.Direction() == ui.RightToLeft {
							glyph = icons.ChevronLeft()
						}
						if *open {
							glyph = icons.ChevronDown()
						}
						arrow.Children(func() { ui.Icon(c, glyph).Size(12, 12).TextColor(tok.Text.Muted) })
					}
					status.SessionStatusDot(c, status.SessionStatusOptions{Tone: item.Tone})
					titleEl := ui.Text(c, item.Title).FontSize(tok.Typography.Label).FontWeight(400).SingleLine().Ellipsis("…").MinWidth(0).Grow(1)
					w, _ := c.MeasureText(0, ui.Span{Text: item.Title, Font: tok.Typography.UIFont, Size: tok.Typography.Label, Weight: 400})
					if bounds := titleEl.Bounds(); bounds.W > 0 && bounds.W < w {
						titleEl.Tooltip(item.Title)
					}
					if count > 0 {
						direct := len(idx.children[id])
						ui.Text(c, fmt.Sprint(count)).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(tok.Text.Muted).
							Width(overviewCollabCountWidth).PaddingEnd(overviewRelativeTimeInset).TextAlign(ui.End).Shrink(0).
							Tooltip(panelText(c, "threadPanelOverviewTreeCounts", map[string]any{"direct": direct, "total": count}))
					}
					sidebar.RowAction(c.Key("open-session"), row, openSessionLabel+": "+item.Title, icons.ArrowUpRight()).
						Size(overviewRowActionWidth, overviewRowActionWidth).OnClick(func() { openCollab(id) })
				})
				if state.collabReveal == id && !filtered {
					row.Focus().ScrollIntoView()
					state.CollaborationSelected = id
					state.collabReveal = ""
				}
				part.Group(func() {
					for _, child := range kids {
						c.Key(threadPanelSafeKey("collab-", child))
						build(child)
					}
				}).Gap(2)
			}
			for _, root := range roots {
				c.Key(threadPanelSafeKey("collab-", root))
				build(root)
			}
		})
	}, reduced)
}

func overviewTimestamp(c *ui.Context, ts, now time.Time) {
	timer.RelativeTime(c, timer.RelativeTimeOptions{
		Time:  ts,
		Now:   now,
		Label: panelText(c, "threadPanelOverviewUpdated", nil),
	})
}

// Match RelativeTime's 12-DIP medium tabular label, four-DIP button insets,
// and one-DIP border on each side (transparent in the quiet face).
// Measure before constructing the list so every timestamp shares one right edge.
func overviewTimestampWidth(c *ui.Context, ts, now time.Time) float32 {
	tok := theme.TokensOf(c)
	value := timer.FormatRelativeTime(ts, now, c.Locale())
	w, _ := c.MeasureText(0, ui.Span{
		Text:     value,
		Font:     tok.Typography.UIFont,
		Size:     tok.Typography.Caption,
		Weight:   500,
		Features: "tnum",
	})
	return float32(math.Ceil(float64(w))) + 2*overviewRelativeTimeInset
}

func renderOverviewGit(c *ui.Context, state *OverviewState, data OverviewData, o OverviewOptions, reduced, trailingDivider bool) {
	tok := theme.TokensOf(c)
	gitTitle := panelText(c, "threadPanelGitTitle", nil)
	gitCol := ui.Column(c.Key("git")).FillWidth().MinWidth(0).
		Role(ui.RoleGroup).Label(gitTitle)
	if trailingDivider {
		gitCol.BorderWidth(0, 0, 1, 0).BorderColor(seamColor(tok))
	}
	gitCol.Children(func() {
		ui.Text(c, gitTitle).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Text.Muted).Padding(10, 12, 0)
		if len(data.Forks) > 0 {
			renderOverviewForks(c, state, data, reduced)
		}
		renderOverviewCommits(c, state, data, o, reduced)
		renderOverviewFileSection(
			c, state, "files",
			panelText(c, "threadPanelOverviewFilesChanged", nil),
			panelText(c, "threadPanelOverviewCommittedStats", nil),
			data.CommittedFiles, data, o, reduced,
		)
		if len(data.UncommittedFiles) > 0 {
			renderOverviewFileSection(
				c, state, "uncommitted",
				panelText(c, "threadPanelOverviewUncommitted", nil),
				panelText(c, "threadPanelOverviewWorkingStats", nil),
				data.UncommittedFiles, data, o, reduced,
			)
		}
	})
}

func renderOverviewForks(c *ui.Context, state *OverviewState, data OverviewData, reduced bool) {
	title := panelText(c, "threadPanelOverviewForks", nil)
	items := make([]list.Item, 0, len(data.Forks))
	var timeWidth float32
	for _, fork := range data.Forks {
		f := fork
		if !f.UpdatedAt.IsZero() && !data.Now.IsZero() {
			timeWidth = max(timeWidth, overviewTimestampWidth(c, f.UpdatedAt, data.Now))
		}
		var trailing func(*ui.Context)
		if !f.UpdatedAt.IsZero() && !data.Now.IsZero() {
			trailing = func(c *ui.Context) { overviewTimestamp(c, f.UpdatedAt, data.Now) }
		}
		items = append(items, list.Item{
			ID:       f.ID,
			Title:    f.Title,
			Icon:     icons.GitFork(),
			Trailing: trailing,
		})
	}
	renderOverviewSection(c, state, "forks", title, len(items), true, nil, func() {
		renderOverviewListRows(c, state, "forks", title, items, false, timeWidth, false, nil)
	}, reduced).BorderWidth(0)
}

func renderOverviewCommits(c *ui.Context, state *OverviewState, data OverviewData, o OverviewOptions, reduced bool) {
	title := panelText(c, "threadPanelOverviewCommits", nil)
	copySHALabel := panelText(c, "threadPanelCopySHA", nil)
	items := make([]list.Item, 0, len(data.Commits))
	var timeWidth float32
	for _, commit := range data.Commits {
		cm := commit
		subject := cm.Subject
		if subject == "" {
			subject = shortCommitSHA(cm)
		}
		var trailing func(*ui.Context)
		if !cm.Timestamp.IsZero() && !data.Now.IsZero() {
			timeWidth = max(timeWidth, overviewTimestampWidth(c, cm.Timestamp, data.Now))
			trailing = func(c *ui.Context) { overviewTimestamp(c, cm.Timestamp, data.Now) }
		}
		items = append(items, list.Item{
			ID:       cm.SHA,
			Title:    subject,
			Trailing: trailing,
			Actions: func(c *ui.Context) {
				overviewCopyButton(c, copySHALabel, cm.SHA, reduced)
			},
		})
	}
	var actions func()
	revealActions := true
	if o.OnOpenGit != nil {
		revealActions = false
		actions = func() {
			overviewDrillButton(c, panelText(c, "threadPanelOverviewOpenSection", map[string]any{"section": title}), o.OnOpenGit, reduced)
		}
	}
	renderOverviewSection(c, state, "commits", title, len(items), revealActions, actions, func() {
		renderOverviewListRows(c, state, "commits", title, items, true, timeWidth, o.FitViewport, o.OnSelectCommit)
	}, reduced).BorderWidth(0)
}

func overviewFileTotals(files []GitCommitFile) (added, deleted uint64) {
	for _, file := range files {
		added = saturatingAddUint64(added, file.Added)
		deleted = saturatingAddUint64(deleted, file.Deleted)
	}
	return added, deleted
}

func overviewFileStats(c *ui.Context, added, deleted uint64, label string, interactive bool) {
	variant := diffviewer.StatsNumbers
	if interactive {
		variant = diffviewer.StatsCompact
	}
	stats := diffviewer.DiffStats(c, diffviewer.DiffStatsOptions{
		Added:      added,
		Deleted:    deleted,
		Status:     diffviewer.StatsComplete,
		Variant:    variant,
		Label:      label,
		CountWidth: 32,
	}).Padding(0, overviewFileStatsPadX).BorderWidth(0)
	if interactive {
		stats.Height(overviewRowActionWidth)
	}
}

func renderOverviewFileSection(c *ui.Context, state *OverviewState, id, title, statsLabel string, files []GitCommitFile, data OverviewData, o OverviewOptions, reduced bool) {
	added, deleted := overviewFileTotals(files)
	renderOverviewSection(c, state, id, title, len(files), false, func() {
		if o.OnOpenChanges != nil {
			// Reserve 1 DIP after DiffStats's 4-DIP padding (5 DIP total) + 6-DIP
			// gap + 24-DIP drill button so DiffStats right edge stays aligned on
			// overviewRightColumnInset (47 DIP from panel right edge).
			ui.Row(c).AlignItems(ui.Center).Gap(overviewRowActionGap).Children(func() {
				ui.Row(c).AlignItems(ui.Center).PaddingEnd(overviewRelativeTimeInset - overviewFileStatsPadX).Children(func() {
					overviewFileStats(c, added, deleted, statsLabel, false)
				})
				overviewDrillButton(c, panelText(c, "threadPanelOverviewOpenSection", map[string]any{"section": title}), o.OnOpenChanges, reduced)
			})
		} else {
			ui.Row(c).AlignItems(ui.Center).PaddingEnd(overviewFilesHeaderPadEnd).Children(func() {
				overviewFileStats(c, added, deleted, statsLabel, false)
			})
		}
	}, func() {
		renderOverviewFiles(c, state, id, files, data, o, reduced)
	}, reduced).BorderWidth(0)
}

func newOverviewFileTree(rootPath, id string, files []GitCommitFile) *overviewFileTree {
	tree := &overviewFileTree{
		state:    filetree.State{Ref: filetree.FileRef{Root: rootPath, Source: "git", Window: id}},
		files:    make(map[string]GitCommitFile, len(files)),
		counts:   make(map[string]int),
		snapshot: slices.Clone(files),
	}
	directories := make(map[string]*filetree.FileNode)
	var directory func(string) *filetree.FileNode
	directory = func(name string) *filetree.FileNode {
		if name == "." || name == "/" || name == "" {
			return nil
		}
		if node := directories[name]; node != nil {
			return node
		}
		parent := directory(path.Dir(name))
		node := &filetree.FileNode{ID: name, Name: path.Base(name), Path: name, Directory: true, Loaded: true, Expanded: true}
		directories[name] = node
		if parent == nil {
			tree.state.Nodes = append(tree.state.Nodes, node)
		} else {
			parent.Children = append(parent.Children, node)
		}
		return node
	}
	for _, file := range files {
		tree.files[file.Path] = file
		parent := directory(path.Dir(file.Path))
		node := &filetree.FileNode{
			ID:          file.Path,
			Name:        path.Base(file.Path),
			Path:        file.Path,
			Icon:        icons.File(),
			StatusLabel: fmt.Sprintf("+%d −%d", file.Added, file.Deleted),
		}
		if parent == nil {
			tree.state.Nodes = append(tree.state.Nodes, node)
		} else {
			parent.Children = append(parent.Children, node)
		}
		for dir := path.Dir(file.Path); dir != "." && dir != "/"; dir = path.Dir(dir) {
			tree.counts[dir]++
		}
	}
	for name, node := range directories {
		node.StatusLabel = fmt.Sprint(tree.counts[name])
	}
	return tree
}

func renderOverviewFiles(c *ui.Context, state *OverviewState, id string, files []GitCommitFile, data OverviewData, o OverviewOptions, reduced bool) {
	tok := theme.TokensOf(c)
	shown := files
	hiddenCount := 0
	if o.FitViewport && id == "files" && state.autoFilesLimit > 0 && state.autoFilesLimit < len(files) && !state.FilesExpanded[id] {
		shown = files[:state.autoFilesLimit]
		hiddenCount = len(files) - state.autoFilesLimit
	}
	rootPath := data.RootPath
	if rootPath == "" {
		rootPath = data.Directory
	}
	tree := state.fileTrees[id]
	if tree == nil {
		tree = newOverviewFileTree(rootPath, id, shown)
		state.fileTrees[id] = tree
	} else if !slices.Equal(tree.snapshot, shown) {
		next := newOverviewFileTree(rootPath, id, shown)
		tree.state.Replace(next.state.Nodes)
		tree.files, tree.counts, tree.snapshot = next.files, next.counts, next.snapshot
	}
	filetree.FileTree(c.Key(id), &tree.state, filetree.Options{
		Label:      panelText(c, "threadPanelOverviewFilesChanged", nil),
		HideHeader: true,
		FitContent: true,
		Height:     800,
		Compact:    true,
		ReadOnly:   true,
		IconTint:   theme.TintPercent(0),
		OnSelection: func(items []filetree.Item) {
			if len(items) == 1 {
				state.Selected[id] = items[0].Ref.Path
				if o.OnSelectFile != nil {
					o.OnSelectFile(items[0].Ref.Path)
				}
			}
		},
		TrailingWidth: overviewFileTrailingWidth,
		Trailing: func(c *ui.Context, item filetree.Item) {
			if file, ok := tree.files[item.Ref.Path]; ok {
				ui.Row(c).AlignItems(ui.Center).PaddingEnd(overviewFileRowStatsPadEnd).Children(func() {
					overviewFileStats(c, file.Added, file.Deleted, file.Path, true)
				})
			} else {
				count := tree.counts[item.Ref.Path]
				ui.Text(c, fmt.Sprint(count)).FontSize(tok.Typography.Caption).FontFeatures("tnum").
					TextColor(tok.Text.Muted).PaddingEnd(overviewFileDirCountPadEnd).
					Tooltip(panelText(c, "threadPanelOverviewChangedFileCount", map[string]any{"count": count}))
			}
		},
	}).BorderWidth(0).Radius(0)

	if hiddenCount > 0 {
		moreLabel := panelText(c, "threadPanelMoreItems", map[string]any{"count": hiddenCount})
		c.Key("files-more-" + id)
		button.Button(c, moreLabel, button.Options{
			Icon: icons.ChevronDown(),
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				ReduceMotion: reduced,
			},
		}).FillWidth().Justify(ui.Start).TextColor(tok.Text.Muted).OnClick(func() {
			state.FilesExpanded[id] = true
			state.userToggled[id] = true
		})
	}
	// Replace can clear a removed cursor without an input-driven OnSelection.
	state.Selected[id] = tree.state.Selected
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
	if activeVer != "" {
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
					Label:   panelText(c, "threadPanelArtifactsVersion", nil),
					Variant: picker.SelectMinimal,
					OnChange: func() {
						state.ArtifactVersions[art.ID] = versionID
					},
				}).MarginStart(overviewSelectMinimalLeadingInset)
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
			needle = strings.ToLower(strings.TrimSpace(state.ArtifactQuery))
		}
		artifactByID := make(map[string]Artifact, len(data.Artifacts))
		items := make([]list.Item, 0, len(data.Artifacts))
		for _, artifact := range data.Artifacts {
			art := artifact
			artifactByID[art.ID] = art
			pop := state.popoverFor(art.ID)
			searchText := art.Title
			for _, rev := range art.Revisions {
				searchText += "\n" + rev.Path
			}
			if needle != "" && !strings.Contains(strings.ToLower(searchText), needle) {
				continue
			}
			ver := resolveOverviewArtifactVersion(state, art)
			if ver != "" {
				state.ArtifactVersions[art.ID] = ver
			} else {
				delete(state.ArtifactVersions, art.ID)
			}
			var trailing func(*ui.Context)
			if ver != "" {
				verLabel := "v" + ver
				trailing = func(c *ui.Context) {
					toggle := func() {
						if pop.open {
							pop.open = false
						} else {
							state.OpenArtifactDetails(art.ID)
						}
					}
					itemTok := theme.TokensOf(c)
					black := itemTok.Mode == theme.AppearanceBlack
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
					if pop.open {
						c.Key(threadPanelSafeKey("art-pop-", art.ID))
					} else {
						anchor.Tooltip(detailsLabel)
					}
					popup := ui.PopoverBase(c, anchor, &pop.open, func(panel ui.Element) {
						width, _ := c.Size()
						theme.TokensOf(c).ApplyFloating(panel).Column().Width(min(360, width-24)).MaxWidthPercent(100).MinWidth(0).
							Padding(theme.SpaceControl).Gap(theme.SpaceTight).Radius(itemTok.Radius.Card).
							AttachEdgeMargin(theme.SpaceControl).Label(detailsLabel).TabStop(true).FocusRing(false)
						// Focus belongs to the open overlay, so Escape does not also
						// reach the expandable section under the original title.
						if pop.focus {
							panel.Focus()
							pop.focus = false
						}
						renderOverviewArtifactDetails(c, state, data, art, pop, reduced)
					})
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
		ui.Column(c.Key("artifact-list")).MinWidth(0).Margin(0, -6).Children(func() {
			list.List(c, &state.artifactList, items, list.Options{
				Label:         title,
				TrailingWidth: 36,
				SelectedID:    state.ArtifactSelected,
				EmptyMessage:  panelText(c, "threadPanelOverviewNoArtifacts", nil),
				Limit:         artLimit,
				Expanded:      state.Expanded["artifacts"],
				MoreLabel:     panelText(c, "threadPanelMoreItems", map[string]any{"count": max(0, len(items)-artLimit)}),
				LessLabel:     panelText(c, "threadPanelLessItems", nil),
				OnSelect:      func(id string) { state.ArtifactSelected = id },
				OnActivate: func(id string) {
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

func overviewVisibleTreeRows(files []GitCommitFile) int {
	dirs := make(map[string]struct{}, len(files))
	for _, f := range files {
		for dir := path.Dir(f.Path); dir != "." && dir != "/"; dir = path.Dir(dir) {
			dirs[dir] = struct{}{}
		}
	}
	return len(dirs) + len(files)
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
	availH := state.viewportHandle.Bounds(c).H
	if availH <= 0 {
		// On the first frame before container bounds commit, fall back to the
		// available window height and refine once viewportHandle bounds arrive.
		_, availH = c.Size()
	}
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

	type secEntry struct {
		id    string
		open  *bool
		total int
		limit *int
	}
	allSecondary := []secEntry{
		{"commits", commitsOpen, len(data.Commits), &state.autoCommitsLimit},
		{"files", filesOpen, len(data.CommittedFiles), &state.autoFilesLimit},
	}
	if includeArtifacts {
		allSecondary = append(allSecondary, secEntry{"artifacts", artifactsOpen, len(data.Artifacts), &state.autoArtifactsLimit})
	}
	var autoGroup []secEntry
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
		autoGroup = append(autoGroup, sec)
	}
	if len(autoGroup) == 0 {
		return
	}

	// Tier 0: all auto-managed sections fit completely within one screen.
	var fullTotal float32
	for _, sec := range autoGroup {
		fullTotal += sectionCost(sec.id, 0)
	}
	if remaining >= fullTotal {
		for _, sec := range autoGroup {
			*sec.open = true
			*sec.limit = 0
		}
		return
	}

	// Tier 1: find the largest synchronized equal item quota (k >= 2) where every
	// auto-managed section stays open with balanced visual weight and zero scroll.
	for k := 5; k >= 2; k-- {
		var sum float32
		for _, sec := range autoGroup {
			sum += sectionCost(sec.id, k)
		}
		if sum <= remaining {
			for _, sec := range autoGroup {
				*sec.open = true
				if k < sec.total {
					*sec.limit = k
				} else {
					*sec.limit = 0
				}
			}
			return
		}
	}

	// Tier 2: not enough room for balanced open previews -> fold all in sync.
	for _, sec := range autoGroup {
		*sec.open = false
		*sec.limit = 0
	}
}
