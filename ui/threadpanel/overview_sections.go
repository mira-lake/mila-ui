package threadpanel

import (
	"fmt"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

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
		var hoverScope *hovercard.Scope
		if local := ui.Local(tree.Root, "overview-collab-hover-scope", func() companionLocalHoverScope {
			return companionLocalHoverScope{}
		}); local != nil {
			hoverScope = &local.scope
		}
		openCollabAndCloseHover := func(id string) {
			if hoverScope != nil {
				hoverScope.Close()
			}
			openCollab(id)
		}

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
				effectiveTone := collabEffectiveTone(item.Tone)
				runtimeKind := effectiveCollabRuntime(item.Relation, item.Runtime)
				completedCheck := item.Completed && effectiveTone != status.SessionError
				statusText := status.SessionStatusText(c, effectiveTone)
				if completedCheck {
					statusText = panelText(c, "threadPanelCollabStatusCompleted", nil)
				}
				leadIcon := item.ProviderIcon
				if leadIcon == nil {
					leadIcon = collabFallbackIcon(item.Relation, runtimeKind)
				}

				row := navrow.StyleNavigationRow(c, part.Row, 0, isCurrent).
					Height(28).Padding(0).PaddingStart(float32(part.Depth()) * 16).
					Gap(theme.SpaceMicro).Label(item.Title).TextColor(tok.Text.Primary).FontWeight(400).
					OnClick(func() { openCollabAndCloseHover(id) })
				count := idx.descendants[id]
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
				hovered := row.Hovered()
				iconColor := tok.Text.Secondary
				titleColor := tok.Text.Primary
				if item.Completed {
					iconColor = tok.Text.Muted
					titleColor = tok.Text.Secondary
				}
				if isCurrent || hovered {
					iconColor = tok.Text.Primary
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
					ui.Icon(c.Key("provider-icon"), leadIcon).
						Size(collabProviderIconSize, collabProviderIconSize).
						Shrink(0).TextColor(iconColor).AccessHidden(true)

					ui.Row(c.Key("title-wrap")).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
						titleEl := ui.Text(c.Key("title"), item.Title).
							FontSize(tok.Typography.Label).FontWeight(400).TextColor(titleColor).
							SingleLine().Ellipsis("…").MinWidth(0).Shrink(1)
						if bounds := titleEl.Bounds(); bounds.W > 0 {
							w := state.collabTitleWidthCache.Measure(c, textmeasure.Key{
								Text:   item.Title,
								Font:   tok.Typography.UIFont,
								Size:   tok.Typography.Label,
								Weight: 400,
							})
							if bounds.W < w {
								titleEl.Tooltip(item.Title)
							}
						}
						if wt := strings.TrimSpace(item.Worktree); wt != "" {
							c.Key("worktree")
							status.SessionWorktreeBadge(c, status.SessionWorktreeOptions{Branch: wt})
						}
						if count > 0 && open != nil && !*open {
							direct := len(idx.children[id])
							tip := panelText(c, "threadPanelOverviewTreeCounts", map[string]any{"direct": direct, "total": count})
							renderCollabMicroPill(c, "descendants", fmt.Sprintf("(+%d)", count), tip, true, tok.Status.Neutral, tok)
						}
					})

					trailingContent := func() {
						ui.Row(c.Key("collab-meta")).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
							if !item.Completed && item.Duration != "" {
								ui.Text(c.Key("duration"), item.Duration).
									FontSize(tok.Typography.Caption).FontFeatures("tnum").
									TextColor(tok.Text.Muted).SingleLine().Shrink(0)
							}
							ui.Box(c.Key("status-slot")).Size(14, 14).Shrink(0).Center().Children(func() {
								if completedCheck {
									ui.Box(c.Key("status-completed")).Size(14, 14).Shrink(0).Center().
										Role(ui.RoleStatus).Label(statusText).Children(func() {
										ui.Icon(c, icons.CircleCheck()).Size(13, 13).TextColor(tok.Text.Muted).AccessHidden(true)
									})
									return
								}
								c.Key("status")
								status.SessionStatusDot(c, status.SessionStatusOptions{
									Tone:         effectiveTone,
									Unread:       false,
									QueuePaused:  item.QueuePaused,
									ReduceMotion: reduced,
								})
							})
						})
					}
					renderOverviewTrailingSlot(c, trailingContent, func() {
						navrow.RowAction(c.Key("open-session"), row, openSessionLabel+": "+item.Title, icons.ArrowUpRight()).
							Size(overviewRowActionWidth, overviewRowActionWidth).OnClick(func() { openCollabAndCloseHover(id) })
					})
				})
				if overviewCollaboratorHasHoverMeta(item, runtimeKind) {
					hovercard.HoverCard(c, row, hovercard.Options{
						ID:           id,
						Scope:        hoverScope,
						Placement:    hovercard.StartStart,
						Width:        268,
						OpenDelay:    hovercard.SlowOpenDelay,
						WarmDelay:    hovercard.SlowWarmDelay,
						ReduceMotion: reduced,
					}, func() {
						renderOverviewCollaboratorHoverCard(c, item, leadIcon, effectiveTone, runtimeKind, completedCheck, statusText, reduced)
					})
				}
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

func overviewCollaboratorHasHoverMeta(item OverviewCollaborator, runtimeKind status.SessionRuntimeKind) bool {
	return strings.TrimSpace(item.Summary) != "" ||
		item.Origin != CollabOriginFresh ||
		item.Subscription != "" ||
		item.DeliveryMode != "" ||
		strings.TrimSpace(item.Worktree) != "" ||
		strings.TrimSpace(item.TotalDuration) != "" ||
		strings.TrimSpace(item.UpdatedText) != "" ||
		runtimeKind != "" ||
		item.Relation != ""
}

func renderOverviewCollaboratorHoverCard(
	c *ui.Context,
	item OverviewCollaborator,
	leadIcon *ui.SVG,
	effectiveTone status.SessionTone,
	runtimeKind status.SessionRuntimeKind,
	completedCheck bool,
	statusText string,
	reduced bool,
) {
	dur := strings.TrimSpace(item.TotalDuration)
	if dur == "" && !item.Completed {
		dur = strings.TrimSpace(item.Duration)
	}
	fields := buildCollabHoverFields(c, collabHoverMetaSpec{
		relation:     item.Relation,
		subscription: formatCollabSubscriptionSummary(c, item.Relation, item.Subscription, item.DeliveryMode, true),
		originText:   collabOriginLabel(c, item.Origin),
		runtimeKind:  runtimeKind,
		worktree:     item.Worktree,
		duration:     dur,
	})
	renderCollabHoverCardBody(c, collabHoverCardData{
		icon:        leadIcon,
		title:       item.Title,
		statusText:  statusText,
		completed:   completedCheck,
		tone:        effectiveTone,
		queuePaused: item.QueuePaused,
		summary:     strings.TrimSpace(item.Summary),
		fields:      fields,
		footer:      strings.TrimSpace(item.UpdatedText),
		reduced:     reduced,
	})
}

func overviewTimestamp(c *ui.Context, ts, now time.Time) {
	timer.RelativeTime(c, timer.RelativeTimeOptions{
		Time:  ts,
		Now:   now,
		Label: panelText(c, "threadPanelOverviewUpdated", nil),
	})
}

func overviewTimestampWidth(c *ui.Context, state *OverviewState, ts, now time.Time) float32 {
	tok := theme.TokensOf(c)
	value := timer.FormatRelativeTime(ts, now, c.Locale())
	w := state.timestampWidthCache.Measure(c, textmeasure.Key{
		Text:     value,
		Font:     tok.Typography.UIFont,
		Size:     tok.Typography.Caption,
		Weight:   500,
		Features: "tnum",
	})
	return float32(math.Ceil(float64(w))) + 2*theme.SpaceInline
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
			timeWidth = max(timeWidth, overviewTimestampWidth(c, state, f.UpdatedAt, data.Now))
		}
		var trailing func()
		if !f.UpdatedAt.IsZero() && !data.Now.IsZero() {
			trailing = func() { overviewTimestamp(c, f.UpdatedAt, data.Now) }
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
		var trailing func()
		if !cm.Timestamp.IsZero() && !data.Now.IsZero() {
			timeWidth = max(timeWidth, overviewTimestampWidth(c, state, cm.Timestamp, data.Now))
			trailing = func() { overviewTimestamp(c, cm.Timestamp, data.Now) }
		}
		items = append(items, list.Item{
			ID:       cm.SHA,
			Title:    subject,
			Trailing: trailing,
			Actions: func() {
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
	}).Padding(0, theme.SpaceMicro).BorderWidth(0)
	if interactive {
		stats.Height(overviewRowActionWidth)
	}
}

func renderOverviewFileSection(c *ui.Context, state *OverviewState, id, title, statsLabel string, files []GitCommitFile, data OverviewData, o OverviewOptions, reduced bool) {
	added, deleted := overviewFileTotals(files)
	var drillAction func()
	if o.OnOpenChanges != nil {
		drillAction = func() {
			overviewDrillButton(c, panelText(c, "threadPanelOverviewOpenSection", map[string]any{"section": title}), o.OnOpenChanges, reduced)
		}
	}
	renderOverviewSection(c, state, id, title, len(files), false, func() {
		renderOverviewTrailingSlot(c, func() {
			overviewFileStats(c, added, deleted, statsLabel, false)
		}, drillAction)
	}, func() {
		renderOverviewFiles(c, state, id, files, data, o, reduced)
	}, reduced).BorderWidth(0)
}

const (
	overviewDirIDPrefix  = "dir:"
	overviewFileIDPrefix = "file:"
)

func newOverviewFileTree(rootPath, id string, files []GitCommitFile) *overviewFileTree {
	tree := &overviewFileTree{
		rootPath: rootPath,
		state:    filetree.State{Ref: filetree.FileRef{Root: rootPath, Source: "git", Window: id}},
		files:    make(map[string]GitCommitFile, len(files)),
		counts:   make(map[string]int),
		snapshot: slices.Clone(files),
	}
	directories := make(map[string]*filetree.FileNode)
	seen := make(map[string]bool, len(files))
	var directory func(string) *filetree.FileNode
	directory = func(name string) *filetree.FileNode {
		if name == "." || name == "/" || name == "" {
			return nil
		}
		if node := directories[name]; node != nil {
			return node
		}
		parent := directory(path.Dir(name))
		node := &filetree.FileNode{
			ID:        overviewDirIDPrefix + name,
			Name:      path.Base(name),
			Path:      name,
			Directory: true,
			Loaded:    true,
			Expanded:  true,
		}
		directories[name] = node
		if parent == nil {
			tree.state.Nodes = append(tree.state.Nodes, node)
		} else {
			parent.Children = append(parent.Children, node)
		}
		return node
	}
	for _, file := range files {
		if file.Path == "" || seen[file.Path] {
			continue
		}
		seen[file.Path] = true
		dir, base := overviewGitPathParts(file.Path)
		fileID := overviewFileIDPrefix + file.Path
		tree.files[fileID] = file
		parent := directory(dir)
		node := &filetree.FileNode{
			ID:          fileID,
			Name:        base,
			Path:        file.Path,
			Icon:        icons.File(),
			StatusLabel: fmt.Sprintf("+%d −%d", file.Added, file.Deleted),
		}
		if parent == nil {
			tree.state.Nodes = append(tree.state.Nodes, node)
		} else {
			parent.Children = append(parent.Children, node)
		}
		for cur := dir; cur != "" && cur != "." && cur != "/"; cur = path.Dir(cur) {
			tree.counts[overviewDirIDPrefix+cur]++
		}
	}
	for name, node := range directories {
		node.StatusLabel = fmt.Sprint(tree.counts[overviewDirIDPrefix+name])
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
	rootPath := overviewEffectiveRootPath(data)
	tree := state.fileTrees[id]
	if tree == nil || tree.rootPath != rootPath {
		if tree != nil {
			state.fileTreeGen++
		}
		tree = newOverviewFileTree(rootPath, id, shown)
		tree.gen = state.fileTreeGen
		state.fileTrees[id] = tree
		state.Selected[id] = ""
	} else if !slices.Equal(tree.snapshot, shown) {
		next := newOverviewFileTree(rootPath, id, shown)
		tree.state.Replace(next.state.Nodes)
		tree.files, tree.counts, tree.snapshot = next.files, next.counts, next.snapshot
	}
	captionSize := tok.Typography.Caption
	mutedInk := tok.Text.Muted
	// Extend the trailing edge by FileTree's outer row inset so host-trailing
	// shares the section right edge with list rows and header actions.
	ui.Column(c).MinWidth(0).MarginEnd(-theme.SpaceTight).Children(func() {
		treeKey := id
		if tree.gen > 0 {
			treeKey = id + "#" + strconv.FormatUint(tree.gen, 10)
		}
		filetree.FileTree(c.Key(treeKey), &tree.state, filetree.Options{
			Label:        panelText(c, "threadPanelOverviewFilesChanged", nil),
			RootPath:     rootPath,
			HideHeader:   true,
			FitContent:   true,
			Height:       800,
			Compact:      true,
			ReadOnly:     true,
			ReduceMotion: reduced,
			IconTint:     theme.TintPercent(0),
			OnSelection: func(items []filetree.Item) {
				if len(items) == 1 {
					state.Selected[id] = items[0].Ref.Path
					if o.OnSelectFile != nil {
						o.OnSelectFile(items[0].Ref.Path)
					}
				}
			},
			TrailingWidth: overviewFileStatsWidth + overviewRowActionGap + overviewRowActionWidth,
			Trailing: func(item filetree.Item) {
				if file, ok := tree.files[item.ID]; ok {
					renderOverviewTrailingSlot(c, func() {
						overviewFileStats(c, file.Added, file.Deleted, file.Path, true)
					}, nil)
					return
				}
				count := tree.counts[item.ID]
				renderOverviewTrailingSlot(c, func() {
					ui.Text(c, fmt.Sprint(count)).FontSize(captionSize).FontFeatures("tnum").
						TextColor(mutedInk).PaddingEnd(theme.SpaceMicro).
						Tooltip(panelText(c, "threadPanelOverviewChangedFileCount", map[string]any{"count": count}))
				}, nil)
			},
		}).BorderWidth(0).Radius(0)
	})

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
		}).FillWidth().Justify(ui.Start).TextColor(mutedInk).OnClick(func() {
			state.FilesExpanded[id] = true
			state.userToggled[id] = true
		})
	}
	// Replace can clear a removed cursor without an input-driven OnSelection.
	if file, ok := tree.files[tree.state.Selected]; ok {
		state.Selected[id] = file.Path
	} else if dirPath, ok := strings.CutPrefix(tree.state.Selected, overviewDirIDPrefix); ok {
		state.Selected[id] = dirPath
	} else {
		state.Selected[id] = ""
	}
}
