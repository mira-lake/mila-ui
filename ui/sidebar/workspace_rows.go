package sidebar

import (
	"strings"
	"time"

	mygoi18n "github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type workspaceVirtualGuide uint8

const (
	workspaceGuideNone workspaceVirtualGuide = 0
	workspaceGuideLine workspaceVirtualGuide = 1 << iota
	workspaceGuideFirst
	workspaceGuideLast
)

type worktreeClickState struct {
	firstClickToggled bool
	toggledAt         time.Time
	suppressRelease   bool
}

// workspaceLabelTemplates resolves parameterized i18n message identities at most
// once per WorkspaceTree build so row label caches immediately reflect runtime
// i18n.Register overrides without reformatting every row on warm frames.
type workspaceLabelTemplates struct {
	locale            string
	shellCount        *mygoi18n.Message
	shellCountSet     bool
	workersActive     *mygoi18n.Message
	workersActiveSet  bool
	runningCount      *mygoi18n.Message
	runningCountSet   bool
	worktreeBranch    *mygoi18n.Message
	worktreeBranchSet bool
	withUnread        *mygoi18n.Message
	withUnreadSet     bool
	withPaused        *mygoi18n.Message
	withPausedSet     bool
}

func (t *workspaceLabelTemplates) resolve(key string, cached **mygoi18n.Message, set *bool) *mygoi18n.Message {
	if !*set {
		lang := t.locale
		if lang == "" {
			lang = "zh-Hans"
		}
		m, _, _ := i18n.Catalog.Message(lang, key)
		*cached = m
		*set = true
	}
	return *cached
}

type worktreeLabelKey struct {
	locale           string
	branch           string
	node             string
	activeShells     int
	showFoldedStats  bool
	hideWorkerBadges bool
	workers          int
	running          int
	shellMsg         *mygoi18n.Message
	workersMsg       *mygoi18n.Message
	runningMsg       *mygoi18n.Message
}

type worktreeLabelCache struct {
	ready bool
	key   worktreeLabelKey
	label string
}

type sessionLabelKey struct {
	locale           string
	title            string
	branch           string
	hideWorkerBadges bool
	activeWorkers    int
	statusText       string
	unread           bool
	queuePaused      bool
	branchMsg        *mygoi18n.Message
	workersMsg       *mygoi18n.Message
	unreadMsg        *mygoi18n.Message
	pausedMsg        *mygoi18n.Message
}

type sessionLabelCache struct {
	ready bool
	key   sessionLabelKey
	label string
}

func workspaceWorktreeLabel(c *ui.Context, row ui.Element, t *workspaceLabelTemplates, branch, node string, activeShells int, showFoldedStats, hideWorkerBadges bool, workers, running int) string {
	key := worktreeLabelKey{
		locale:           t.locale,
		branch:           branch,
		node:             node,
		activeShells:     activeShells,
		showFoldedStats:  showFoldedStats,
		hideWorkerBadges: hideWorkerBadges,
		workers:          workers,
		running:          running,
	}
	if activeShells > 0 {
		key.shellMsg = t.resolve("sessionShellCount", &t.shellCount, &t.shellCountSet)
	}
	if showFoldedStats {
		if !hideWorkerBadges && workers > 0 {
			key.workersMsg = t.resolve("sessionWorkersActive", &t.workersActive, &t.workersActiveSet)
		}
		if running > 0 {
			key.runningMsg = t.resolve("sessionRunningCount", &t.runningCount, &t.runningCountSet)
		}
	}
	cache := ui.Local(row, "wt-label", func() worktreeLabelCache { return worktreeLabelCache{} })
	if cache.ready && cache.key == key {
		return cache.label
	}
	label := key.branch
	if key.node != "" {
		label += " · " + key.node
	}
	if key.activeShells > 0 {
		label += " · " + i18n.Text(c, "sessionShellCount", map[string]any{"count": key.activeShells})
	}
	if key.showFoldedStats {
		if !key.hideWorkerBadges && key.workers > 0 {
			label += " · " + i18n.Text(c, "sessionWorkersActive", map[string]any{"count": key.workers})
		}
		if key.running > 0 {
			label += " · " + i18n.Text(c, "sessionRunningCount", map[string]any{"count": key.running})
		}
	}
	cache.ready = true
	cache.key = key
	cache.label = label
	return label
}

func workspaceSessionLabel(c *ui.Context, row ui.Element, t *workspaceLabelTemplates, title, branch string, hideWorkerBadges bool, activeWorkers int, tone status.SessionTone, unread, queuePaused bool) string {
	wrapUnread := unread && tone != status.SessionUnread
	key := sessionLabelKey{
		locale:           t.locale,
		title:            title,
		branch:           branch,
		hideWorkerBadges: hideWorkerBadges,
		activeWorkers:    activeWorkers,
		statusText:       status.SessionStatusText(c, tone),
		unread:           wrapUnread,
		queuePaused:      queuePaused,
	}
	if branch != "" {
		key.branchMsg = t.resolve("sessionWorktreeBranch", &t.worktreeBranch, &t.worktreeBranchSet)
	}
	if !hideWorkerBadges && activeWorkers > 0 {
		key.workersMsg = t.resolve("sessionWorkersActive", &t.workersActive, &t.workersActiveSet)
	}
	if wrapUnread {
		key.unreadMsg = t.resolve("sessionWithUnread", &t.withUnread, &t.withUnreadSet)
	}
	if queuePaused {
		key.pausedMsg = t.resolve("sessionWithQueuePaused", &t.withPaused, &t.withPausedSet)
	}
	cache := ui.Local(row, "sess-label", func() sessionLabelCache { return sessionLabelCache{} })
	if cache.ready && cache.key == key {
		return cache.label
	}
	label := key.title
	if key.branch != "" {
		label += " · " + i18n.Text(c, "sessionWorktreeBranch", map[string]any{"branch": key.branch})
	}
	if !key.hideWorkerBadges && key.activeWorkers > 0 {
		label += " · " + i18n.Text(c, "sessionWorkersActive", map[string]any{"count": key.activeWorkers})
	}
	statusText := key.statusText
	if key.unread {
		statusText = i18n.Text(c, "sessionWithUnread", map[string]any{"status": statusText})
	}
	if key.queuePaused {
		statusText = i18n.Text(c, "sessionWithQueuePaused", map[string]any{"status": statusText})
	}
	label += " · " + statusText
	cache.ready = true
	cache.key = key
	cache.label = label
	return label
}

func workspaceWorktreeContainsSelected(w *WorkspaceWorktree, selectedID string) bool {
	if selectedID == "" || w.ID == selectedID {
		return false
	}
	for i := range w.Sessions {
		if w.Sessions[i].ID == selectedID && !w.Sessions[i].Exiting {
			return true
		}
	}
	return false
}

func workspaceRowActionFocused(row ui.Element) bool {
	return row.FocusWithin() && !row.Focused()
}

func projectHasWorktreeNodes(proj *WorkspaceProject, o WorkspaceTreeOptions) bool {
	if !o.ShowWorktrees || o.HideWorktreeNodes {
		return false
	}
	for i := range proj.Worktrees {
		if strings.TrimSpace(proj.Worktrees[i].Node) != "" {
			return true
		}
	}
	return false
}

func renderWorkspaceProjectRow(
	c *ui.Context,
	tree ui.TreeParts,
	rb *workspaceRowBuild,
	animation *workspaceMotionState,
	spotlight *workspaceSpotlightFrame,
	tok theme.Tokens,
	black, rtl bool,
	proj *WorkspaceProject,
	hasTopGap, treeDisabled bool,
	o WorkspaceTreeOptions,
	animate bool,
) (part ui.TreeItemParts, row ui.Element, projDisabled bool, projOpen *bool, projWasOpen, focusVisible bool) {
	projDisabled = treeDisabled || proj.Disabled
	projOpen = workspaceProjectOpen(proj)
	projNodeID := workspaceProjectNodeID(proj.ID)
	projKey := projNodeID.rowKey()
	projWasOpen = animation.initialized && animation.openGroups[projNodeID]
	if *projOpen {
		animation.nextOpen[projNodeID] = true
	}

	if projDisabled {
		c.Key(projKey)
		row = ui.Row(c).Role(ui.RoleTreeItem).Shrink(0).IgnoreInput(true).Expanded(*projOpen)
	} else {
		openBefore := *projOpen
		part, row, focusVisible = attachWorkspaceNavigableRow(c, tree, rb, projNodeID, projKey, projOpen, true)
		if !rb.virtual && *projOpen != openBefore && rb.recordProjectToggle != nil {
			rb.recordProjectToggle(proj.ID, *projOpen)
		}
	}
	row.Level(1).Disabled(projDisabled).FillWidth().MinWidth(0).
		Height(workspaceProjectHeight).Shrink(0).
		Padding(0, theme.SpaceTight).Gap(theme.SpaceInline).
		AlignItems(ui.Center).Radius(tok.Radius.Control).Label(proj.Label)
	if hasTopGap {
		row.Margin(theme.SpaceTight, 0, 0, 0)
	}
	dragActive := rb.drag.isActiveDrag()
	isDragged := rb.drag.isLifted(projNodeID) || rb.drag.isPreLifted(projNodeID)
	inLiftedCard := rb.drag.isInsideLiftedCard(projNodeID)
	styleWorkspaceRowSurface(c, row, tok, black, false, false, !projDisabled && !dragActive, focusVisible && !isDragged, inLiftedCard && !rb.virtual)
	if !isDragged && spotlight.mode == workspaceSpotlightWorktree {
		row.Opacity(workspaceWorktreeDimProject)
	}
	if !projDisabled {
		var dragState *workspaceDragState
		if rb.drag != nil {
			dragState = rb.drag.state
		}
		projID := proj.ID
		row.OnClick(func() {
			if dragState.suppressClick(projNodeID) {
				return
			}
			*projOpen = !*projOpen
			if o.OnProjectToggle != nil {
				o.OnProjectToggle(projID, *projOpen)
			}
		})
	}
	if animate && animation.initialized {
		row.Transition(workspaceRowColorTransition)
	} else {
		row.Transition(workspaceImmediateTransition)
	}

	hovered := row.Hovered() && !projDisabled && !dragActive && !isDragged
	projIcon := proj.Icon
	if projIcon == nil {
		if *projOpen {
			projIcon = icons.FolderOpen()
		} else {
			projIcon = icons.Folder()
		}
	}
	row.Children(func() {
		iconColor := tok.Text.Secondary
		if hovered {
			iconColor = tok.Text.Primary
		}
		if projDisabled {
			iconColor = tok.Disabled.Icon
		}
		ui.Icon(c, projIcon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(iconColor).AccessHidden(true)

		textColor := tok.Text.Primary
		if projDisabled {
			textColor = tok.Disabled.Text
		}
		ui.Text(c, proj.Label).Grow(1).MinWidth(0).
			FontSize(tok.Typography.Label).FontWeight(600).
			TextColor(textColor).SingleLine().Ellipsis("…")

		if o.OnProjectTail != nil {
			c.Key("proj-tail-slot")
			tailBox := ui.Box(c).Size(workspaceTailSlotWidth, workspaceTailSlotWidth).
				Absolute().Top(1).Bottom(1).Center()
			if rtl {
				tailBox.Left(theme.SpaceTight)
			} else {
				tailBox.Right(theme.SpaceTight)
			}
			tailBox.Children(func() {
				o.OnProjectTail(c, *proj, row)
			})
			if dragActive {
				tailBox.Opacity(0).IgnoreInput(true)
			}
		}
	})
	if o.OnProjectRow != nil {
		o.OnProjectRow(c, *proj, row)
	}
	return part, row, projDisabled, projOpen, projWasOpen, focusVisible
}

func renderWorkspaceWorktreeRow(
	c *ui.Context,
	tree ui.TreeParts,
	rb *workspaceRowBuild,
	animation *workspaceMotionState,
	spotlight *workspaceSpotlightFrame,
	tok theme.Tokens,
	black, rtl bool,
	proj *WorkspaceProject,
	wt *WorkspaceWorktree,
	hasTopGap, showNodeColumn, parentDisabled bool,
	o WorkspaceTreeOptions,
	rowAnimate, reduced, shouldReveal bool,
) (part ui.TreeItemParts, row ui.Element, wtDisabled, hasSessions bool, wtOpen *bool, wtWasOpen, selected, focusVisible bool) {
	wtDisabled = parentDisabled || wt.Disabled
	hasSessions = len(wt.Sessions) > 0
	wtOpen = workspaceWorktreeOpen(wt)
	wtNodeID := workspaceWorktreeNodeID(proj.ID, wt.ID)
	wtKey := wtNodeID.rowKey()
	wtWasOpen = animation.initialized && animation.openGroups[wtNodeID]
	if hasSessions && *wtOpen {
		animation.nextOpen[wtNodeID] = true
	}
	wtHero := spotlight.mode == workspaceSpotlightWorktree
	wtDimmed := spotlight.mode == workspaceSpotlightJump
	showFoldedStats := hasSessions && (!*wtOpen || wtHero)
	var running, workers int
	if showFoldedStats {
		running, workers = workspaceWorktreeSummary(wt)
	}
	selected = o.SelectedID == wt.ID
	containsSelected := !selected && hasSessions && !*wtOpen && workspaceWorktreeContainsSelected(wt, o.SelectedID)
	nodeText := ""
	if showNodeColumn {
		nodeText = strings.TrimSpace(wt.Node)
	}

	if wtDisabled {
		c.Key(wtKey)
		row = ui.Row(c).Role(ui.RoleTreeItem).Shrink(0).IgnoreInput(true).Expanded(hasSessions && *wtOpen)
	} else if hasSessions {
		openBefore := *wtOpen
		part, row, focusVisible = attachWorkspaceNavigableRow(c, tree, rb, wtNodeID, wtKey, wtOpen, true)
		if !rb.virtual && *wtOpen != openBefore && rb.recordWorktreeToggle != nil {
			rb.recordWorktreeToggle(proj.ID, wt.ID, *wtOpen)
		}
	} else {
		part, row, focusVisible = attachWorkspaceNavigableRow(c, tree, rb, wtNodeID, wtKey, nil, false)
	}
	wtLabel := workspaceWorktreeLabel(c, row, &spotlight.labels, wt.Branch, nodeText, wt.ActiveShells, showFoldedStats, o.HideWorkerBadges, workers, running)
	row.Level(2).Disabled(wtDisabled).Selected(selected).
		FillWidth().MinWidth(0).Height(workspaceWorktreeHeight).Shrink(0).
		Padding(0, theme.SpaceTight).PaddingStart(workspaceWorktreeIndent).
		Gap(theme.SpaceMicro).AlignItems(ui.Center).Radius(tok.Radius.Control).
		Label(wtLabel)
	if hasTopGap {
		row.Margin(workspaceWorktreeTopGap, 0, 0, 0)
	}
	dragActive := rb.drag.isActiveDrag()
	isDragged := rb.drag.isLifted(wtNodeID) || rb.drag.isPreLifted(wtNodeID)
	inLiftedCard := rb.drag.isInsideLiftedCard(wtNodeID)
	styleWorkspaceRowSurface(c, row, tok, black, selected, containsSelected && !wtDisabled, !wtDisabled && !dragActive, focusVisible && !isDragged, inLiftedCard && !rb.virtual)
	if rowAnimate {
		row.Transition(workspaceRowColorTransition)
	} else {
		row.Transition(workspaceImmediateTransition)
	}
	if shouldReveal && o.RevealID == wt.ID {
		row.ScrollIntoView()
	}

	// Single click on the worktree row toggles disclosure (matching project headers);
	// double click opens the worktree workspace, undoes click #1's fold only if
	// click #1 actually toggled disclosure, and suppresses click #2's trailing
	// release so coalesced delivery and canceled presses never invert fold state.
	if !wtDisabled {
		projID, wtID := proj.ID, wt.ID
		st := ui.Local(row, "wt-dbl-guard", func() worktreeClickState { return worktreeClickState{} })
		clicked := row.Clicked()
		dblClicked := row.DoubleClicked()
		btn, held := row.PressedButton()
		primaryHeld := held && btn == 0
		if rb.drag != nil && rb.drag.state.suppressClick(wtNodeID) {
			st.firstClickToggled = false
			st.suppressRelease = false
		} else if dblClicked {
			if hasSessions && st.firstClickToggled && c.Now().Sub(st.toggledAt) <= overlay.HoldConfirmDuration {
				*wtOpen = !*wtOpen
				if rb.recordWorktreeToggle != nil {
					rb.recordWorktreeToggle(projID, wtID, *wtOpen)
				}
			}
			st.firstClickToggled = false
			st.suppressRelease = !clicked && primaryHeld
			if o.OnSelectWorktree != nil {
				o.OnSelectWorktree(projID, wtID)
			}
		} else if clicked {
			if st.suppressRelease {
				st.suppressRelease = false
			} else if hasSessions {
				*wtOpen = !*wtOpen
				st.firstClickToggled = true
				st.toggledAt = c.Now()
				if rb.recordWorktreeToggle != nil {
					rb.recordWorktreeToggle(projID, wtID, *wtOpen)
				}
			}
		} else if !primaryHeld && !row.Hovered() {
			st.firstClickToggled = false
		}
		if !primaryHeld {
			st.suppressRelease = false
		}
	}

	hovered := row.Hovered() && !wtDisabled && !dragActive && !isDragged
	tailRevealed := !dragActive && (hovered || focusVisible || workspaceRowActionFocused(row))
	row.Children(func() {
		if hasSessions {
			progress := float32(0)
			if *wtOpen {
				progress = 1
			}
			if !reduced {
				progress = row.AnimateTo("wt-disclosure", progress, ui.Smooth)
			} else {
				row.Jump("wt-disclosure", progress)
			}
			angle := -90 * (1 - progress)
			if rtl {
				angle = -angle
			}
			chevColor := tok.Text.Muted
			if *wtOpen {
				chevColor = tok.Text.Muted.Mix(tok.Surface.Canvas, 0.35)
			}
			if hovered || selected || containsSelected || wtHero {
				chevColor = tok.Text.Secondary
			}
			if wtDisabled {
				chevColor = tok.Disabled.Icon
			}
			ui.Box(c).Size(12, 12).Shrink(0).Center().AccessHidden(true).Children(func() {
				ui.Icon(c, icons.ChevronDown()).Size(12, 12).Shrink(0).Rotate(angle).TextColor(chevColor).AccessHidden(true)
			})
		} else {
			// Empty worktree retains its 12-DIP leading gutter so branch glyphs stay aligned.
			ui.Box(c).Size(12, 12).Shrink(0).AccessHidden(true)
		}

		ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
			branchIconColor := tok.Text.Muted.Mix(tok.Surface.Canvas, 0.20)
			if selected || containsSelected || hovered || wtHero {
				branchIconColor = tok.Text.Primary
			} else if wtDimmed {
				branchIconColor = tok.Disabled.Icon
			}
			if wtDisabled {
				branchIconColor = tok.Disabled.Icon
			}
			ui.Icon(c, icons.GitBranch()).Size(13, 13).Shrink(0).TextColor(branchIconColor).AccessHidden(true)

			if showNodeColumn {
				if nodeText != "" {
					nodeBg := tok.Surface.Inset
					if black {
						nodeBg = tok.Surface.Canvas.Mix(tok.Selection.Surface, 0.56)
					}
					nodeInk := tok.Text.Muted
					if selected || containsSelected || hovered || wtHero {
						nodeInk = tok.Text.Secondary
					} else if wtDimmed {
						nodeInk = tok.Text.Muted.Mix(tok.Surface.Canvas, 0.35)
					}
					if wtDisabled {
						nodeInk = tok.Disabled.Text
					}
					nodePill := ui.Box(c).Width(workspaceNodeSlotWidth).Height(18).Shrink(0).
						Padding(0, 4).Radius(tok.Radius.Small).Center().Background(nodeBg).AccessHidden(true)
					if wtDimmed {
						nodePill.Opacity(workspaceJumpDimOpacity)
					}
					nodePill.Children(func() {
						ui.Text(c, nodeText).MaxWidth(workspaceNodeSlotWidth - 8).
							Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).
							TextColor(nodeInk).SingleLine().Ellipsis("…").AccessHidden(true)
					})
				} else {
					ui.Box(c).Width(workspaceNodeSlotWidth).Height(18).Shrink(0).AccessHidden(true)
				}
			}

			textColor := tok.Text.Muted
			fontWeight := 400
			if selected {
				textColor = tok.Selection.Text
				fontWeight = 500
			} else if containsSelected || wtHero {
				textColor = tok.Text.Primary
				fontWeight = 500
			} else if hovered {
				textColor = tok.Text.Primary
			} else if wtDimmed {
				textColor = tok.Text.Muted.Mix(tok.Surface.Canvas, 0.35)
			}
			if wtDisabled {
				textColor = tok.Disabled.Text
			}
			ui.Text(c, wt.Branch).Grow(1).MinWidth(0).
				Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).FontWeight(fontWeight).
				TextColor(textColor).SingleLine().Ellipsis("…")
		})

		// Information-conservation trailing badges ordered left-to-right from
		// rarest to most frequent: active shells -> purple workers -> right-anchored running.
		// During the worktree perspective spotlight, expanded worktrees surface
		// their exact folded summary; during 1..9 jump spotlight, badges dim to
		// quiet monochrome gray without layout shift.
		renderWorkspaceRollupBadges(
			c, wt.ActiveShells, workers, running,
			showFoldedStats, o.HideWorkerBadges,
			spotlight.badgeTint, wtDimmed,
			o.OnWorktreeTail != nil && tailRevealed && !wtHero,
		)

		if o.OnWorktreeTail != nil {
			c.Key("wt-tail-slot")
			tailRow := ui.Row(c).Height(workspaceTailSlotWidth).Shrink(0).
				Absolute().Top(1).Bottom(1).AlignItems(ui.Center).Gap(theme.SpaceHairline)
			if rtl {
				tailRow.Left(theme.SpaceTight)
			} else {
				tailRow.Right(theme.SpaceTight)
			}
			tailRow.Children(func() {
				o.OnWorktreeTail(c, *proj, *wt, row)
			})
			if dragActive {
				tailRow.Opacity(0).IgnoreInput(true)
			}
		}
		if !wtDisabled {
			attachWorkspaceRevealSweep(c, row, wt.ID, animation, tok, reduced, rtl)
		}
	})
	if o.OnWorktreeRow != nil {
		o.OnWorktreeRow(c, *proj, *wt, row)
	}
	return part, row, wtDisabled, hasSessions, wtOpen, wtWasOpen, selected, focusVisible
}

func renderWorkspaceWorktree(
	c *ui.Context,
	tree ui.TreeParts,
	rb *workspaceRowBuild,
	rowIdx *int,
	animation *workspaceMotionState,
	spotlight *workspaceSpotlightFrame,
	tok theme.Tokens,
	black, rtl bool,
	proj *WorkspaceProject,
	wt *WorkspaceWorktree,
	hasTopGap, showNodeColumn, parentDisabled bool,
	o WorkspaceTreeOptions,
	animate, rowAnimate, reduced, shouldReveal bool,
) {
	wtNodeID := workspaceWorktreeNodeID(proj.ID, wt.ID)
	wtKey := wtNodeID.rowKey()
	c.Key("wunit-" + wtKey)
	wtUnit := ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Gap(theme.SpaceHairline)
	if hasTopGap {
		wtUnit.Margin(workspaceWorktreeTopGap, 0, 0, 0)
	}
	if rowAnimate {
		wtUnit.Transition(workspaceRowTransition)
	} else {
		wtUnit.Transition(workspaceImmediateTransition)
	}
	wtUnit.Children(func() {
		rb.rowIdx = *rowIdx
		rb.sessionIdx = -1
		rb.parentKey = workspaceProjectNodeID(proj.ID)
		*rowIdx++
		part, row, wtDisabled, hasSessions, wtOpen, wtWasOpen, wtSelected, wtFocusVisible := renderWorkspaceWorktreeRow(
			c, tree, rb, animation, spotlight, tok, black, rtl, proj, wt, false, showNodeColumn, parentDisabled, o, rowAnimate, reduced, shouldReveal,
		)
		rb.drag.register(workspaceDragEntry{
			kind:         workspaceDragWorktree,
			nodeID:       wtNodeID,
			projectID:    proj.ID,
			worktreeID:   wt.ID,
			hasWorktree:  true,
			itemID:       wt.ID,
			projectIdx:   rb.projectIdx,
			worktreeIdx:  rb.worktreeIdx,
			sessionIdx:   -1,
			eligible:     !wtDisabled && o.OnReorderWorktree != nil && len(proj.Worktrees) > 1 && proj.ID != "" && wt.ID != "",
			selected:     wtSelected,
			focusVisible: wtFocusVisible,
		}, row, wtUnit)

		if !hasSessions {
			return
		}

		buildSessions := func() {
			sessAnimate := animate && wtWasOpen
			for si := range wt.Sessions {
				rb.rowIdx = *rowIdx
				rb.sessionIdx = si
				rb.parentKey = wtNodeID
				*rowIdx++
				renderWorkspaceSession(c, tree, rb, animation, spotlight, tok, black, rtl, proj, wt, wt.Sessions[si], len(wt.Sessions), wtDisabled, 3, workspaceSessionIndent, -1, workspaceGuideNone, o, sessAnimate, reduced, shouldReveal)
			}
		}

		var group ui.Element
		if !wtDisabled {
			group = part.Group(buildSessions)
		} else if *wtOpen {
			c.Key("grp-" + wtKey)
			group = ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Disabled(true)
			group.Children(buildSessions)
		}
		if group.Valid() {
			group.FillWidth().MinWidth(0).Gap(theme.SpaceHairline)
			if !o.HideWorktreeGuides && len(wt.Sessions) > 0 {
				guideInk := tok.Border.Subtle
				group.Draw(func(p *ui.Painter, r ui.Rect) {
					if r.H <= 8 {
						return
					}
					x := r.X + workspaceGuideCenterX
					if rtl {
						x = r.X + r.W - workspaceGuideCenterX - 1
					}
					p.Fill(ui.Rect{X: x, Y: r.Y + 4, W: 1, H: r.H - 8}, guideInk, 0)
				})
			}
			if animate {
				group.Transition(workspaceGroupTransition)
			} else {
				group.Transition(workspaceImmediateTransition)
			}
		}
	})
}

func workspaceSessionHighlightsInWorktreePeek(wt *WorkspaceWorktree, sess WorkspaceSession, unread bool) bool {
	if wt != nil || sess.Exiting {
		return false
	}
	if unread || sess.Status.QueuePaused || sess.ActiveWorkers > 0 {
		return true
	}
	switch sess.Status.Tone {
	case status.SessionRunning, status.SessionWaiting, status.SessionInterrupting,
		status.SessionAgents, status.SessionUnread, status.SessionError:
		return true
	default:
		return false
	}
}

func renderWorkspaceSession(
	c *ui.Context,
	tree ui.TreeParts,
	rb *workspaceRowBuild,
	animation *workspaceMotionState,
	spotlight *workspaceSpotlightFrame,
	tok theme.Tokens,
	black, rtl bool,
	proj *WorkspaceProject,
	wt *WorkspaceWorktree,
	sess WorkspaceSession,
	siblingCount int,
	parentDisabled bool,
	level int,
	indent float32,
	preassignedJumpSlot int,
	virtualGuide workspaceVirtualGuide,
	o WorkspaceTreeOptions,
	rowAnimate, reduced, shouldReveal bool,
) {
	sessDisabled := parentDisabled || sess.Disabled
	interactive := workspaceSessionInteractive(parentDisabled, &sess)
	selected := o.SelectedID == sess.ID && !sess.Exiting
	jumpMode := spotlight.mode == workspaceSpotlightJump
	wtMode := spotlight.mode == workspaceSpotlightWorktree
	dotOpts := sess.Status
	dotOpts.ReservePauseSlot = true
	if dotOpts.Semantics == status.SessionDotFull && o.StatusDotSemantics != status.SessionDotFull {
		dotOpts.Semantics = o.StatusDotSemantics
	}
	if dotOpts.Saturation == status.SessionDotStandard && o.StatusDotSaturation != status.SessionDotStandard {
		dotOpts.Saturation = o.StatusDotSaturation
	}
	if reduced {
		dotOpts.ReduceMotion = true
	}
	unread := status.SessionHasUnread(dotOpts.Tone, dotOpts.Unread)
	wtDim := wtMode && !workspaceSessionHighlightsInWorktreePeek(wt, sess, unread)

	hasWorktree := wt != nil
	wtID := ""
	if wt != nil {
		wtID = wt.ID
	}
	jumpSlot := 0
	if preassignedJumpSlot >= 0 {
		jumpSlot = preassignedJumpSlot
	} else if interactive {
		jumpSlot = spotlight.nextJumpSlot(proj.ID, wtID, sess.ID)
	}

	branchForLabel := ""
	if !o.ShowWorktrees && wt != nil && !wt.Primary && wt.Branch != "" {
		branchForLabel = wt.Branch
	}

	sessNodeID := workspaceSessionNodeID(proj.ID, wtID, hasWorktree, sess.ID)
	sessKey := sessNodeID.rowKey()
	var row ui.Element
	var focusVisible bool
	if !interactive {
		c.Key(sessKey)
		row = ui.Row(c).Role(ui.RoleTreeItem).Shrink(0).IgnoreInput(true)
	} else {
		_, row, focusVisible = attachWorkspaceNavigableRow(c, tree, rb, sessNodeID, sessKey, nil, false)
	}
	rowLabel := workspaceSessionLabel(c, row, &spotlight.labels, sess.Title, branchForLabel, o.HideWorkerBadges, sess.ActiveWorkers, dotOpts.Tone, unread, dotOpts.QueuePaused)
	row.Level(level).Disabled(sessDisabled).Selected(selected).
		FillWidth().MinWidth(0).Height(workspaceSessionHeight).Shrink(0).
		Padding(0, theme.SpaceTight).PaddingStart(indent).
		Gap(theme.SpaceInline).AlignItems(ui.Center).Radius(tok.Radius.Control).
		Label(rowLabel)
	if sess.Exiting {
		row.IgnoreInput(true).AccessDisabled(true)
	}
	dragActive := rb.drag.isActiveDrag()
	isDragged := rb.drag.isLifted(sessNodeID) || rb.drag.isPreLifted(sessNodeID)
	inLiftedCard := rb.drag.isInsideLiftedCard(sessNodeID)
	styleWorkspaceRowSurface(c, row, tok, black, selected, false, interactive && !dragActive, focusVisible && !isDragged, inLiftedCard && !rb.virtual)
	virtualLiftedSeam := rb.virtual && inLiftedCard && !isDragged
	if virtualGuide&workspaceGuideLine != 0 || virtualLiftedSeam {
		var seamFill ui.Color
		if virtualLiftedSeam {
			seamFill, _, _ = workspaceLiftedChrome(tok, dragActive)
		}
		drawGuide := virtualGuide&workspaceGuideLine != 0
		guideInk := tok.Border.Subtle
		first := virtualGuide&workspaceGuideFirst != 0
		last := virtualGuide&workspaceGuideLast != 0
		row.Draw(func(p *ui.Painter, r ui.Rect) {
			if seamFill.A != 0 {
				p.Fill(ui.Rect{X: r.X, Y: r.Y - theme.SpaceHairline, W: r.W, H: theme.SpaceHairline}, seamFill, 0)
			}
			if !drawGuide {
				return
			}
			y0 := r.Y - theme.SpaceHairline
			if first {
				y0 = r.Y + 4
			}
			y1 := r.Y + r.H
			if last {
				y1 = r.Y + r.H - 4
			}
			if y1 <= y0 {
				return
			}
			x := r.X + workspaceGuideCenterX
			if rtl {
				x = r.X + r.W - workspaceGuideCenterX - 1
			}
			p.Fill(ui.Rect{X: x, Y: y0, W: 1, H: y1 - y0}, guideInk, 0)
		})
	}
	if wtDim && !isDragged {
		row.Opacity(workspaceWorktreeDimSession)
	}
	if rowAnimate {
		row.Transition(workspaceRowTransition)
	} else {
		row.Transition(workspaceImmediateTransition)
	}
	if shouldReveal && o.RevealID == sess.ID {
		row.ScrollIntoView()
	}

	if onSelect := o.OnSelectSession; interactive && onSelect != nil {
		projID, sessID := proj.ID, sess.ID
		var dragState *workspaceDragState
		if rb.drag != nil {
			dragState = rb.drag.state
		}
		row.OnClick(func() {
			if dragState.suppressClick(sessNodeID) {
				return
			}
			onSelect(projID, wtID, sessID)
		})
	}
	rb.drag.register(workspaceDragEntry{
		kind:         workspaceDragSession,
		nodeID:       sessNodeID,
		projectID:    proj.ID,
		worktreeID:   wtID,
		hasWorktree:  hasWorktree,
		itemID:       sess.ID,
		projectIdx:   rb.projectIdx,
		worktreeIdx:  rb.worktreeIdx,
		sessionIdx:   rb.sessionIdx,
		staticY:      rb.staticY,
		eligible:     interactive && o.OnReorderSession != nil && siblingCount > 1 && proj.ID != "" && sess.ID != "" && (!hasWorktree || wtID != ""),
		selected:     selected,
		focusVisible: focusVisible,
	}, row, row)

	hovered := row.Hovered() && interactive && !dragActive && !isDragged
	row.Children(func() {
		if sess.ProviderIcon != nil {
			c.Key("provider-icon")
			iconColor := tok.Text.Secondary
			if selected || hovered {
				iconColor = tok.Text.Primary
			}
			if unread {
				iconColor = status.SessionUnreadInk(c.Theme(), dotOpts.Saturation)
			}
			if wtDim {
				iconColor = tok.Text.Muted
			}
			if sessDisabled {
				iconColor = tok.Disabled.Icon
			}
			ui.Icon(c, sess.ProviderIcon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(iconColor).AccessHidden(true)
		}

		// Show compact icon-only worktree membership badge only in flattened
		// mode for sessions attached to a standalone (non-primary) worktree.
		if !o.ShowWorktrees && wt != nil && !wt.Primary && wt.Branch != "" {
			c.Key("wt-badge")
			wtBadge := status.SessionWorktreeBadge(c, status.SessionWorktreeOptions{Branch: wt.Branch})
			if jumpMode && wtBadge.Valid() {
				wtBadge.Opacity(workspaceJumpDimOpacity)
			}
		}

		textColor := tok.Text.Primary
		fontWeight := 400
		if selected {
			textColor = tok.Selection.Text
			fontWeight = 500
		}
		if wtDim {
			textColor = tok.Text.Secondary
		}
		if sessDisabled {
			textColor = tok.Disabled.Text
		}
		c.Key("title")
		ui.Text(c, sess.Title).Grow(1).MinWidth(0).
			FontSize(tok.Typography.Label).FontWeight(fontWeight).
			TextColor(textColor).SingleLine().Ellipsis("…")

		// Strict 3-slot trailing alignment (left-to-right: Slot 3 runtime tag ->
		// Slot 2 purple worker badge -> Slot 1 fixed 28-DIP status/archive/keycap).
		// Runtime tags are completely independent of keyboard shortcuts and never
		// replace purple worker badges: when worker badges are enabled and slot 3
		// is shown, slot 2 reserves a fixed 28-DIP width for 0.0 DIP jitter.
		// During either spotlight shortcut, competing pill badges desaturate to
		// monochrome gray and dim without shifting layout.
		actionFocused := workspaceRowActionFocused(row)
		showRuntime := sess.Runtime != "" && (o.RuntimeTagMode == RuntimeTagAlways ||
			(o.RuntimeTagMode == RuntimeTagHover && (hovered || focusVisible || actionFocused)))
		showWorker := !o.HideWorkerBadges && sess.ActiveWorkers > 0
		reserveWorkerSlot := !o.HideWorkerBadges && (showWorker || showRuntime)
		pillTint := spotlight.badgeTint
		if jumpMode || wtDim {
			pillTint = theme.TintPercent(0)
		}

		if showRuntime {
			c.Key("runtime-tag")
			tag := status.SessionRuntimeTag(c, status.SessionRuntimeOptions{
				Kind: sess.Runtime,
				Tint: pillTint,
			})
			if tag.Valid() {
				if jumpMode {
					tag.Opacity(workspaceJumpDimOpacity)
				} else if !reduced && o.RuntimeTagMode == RuntimeTagHover {
					tag.Transition(ui.ElementTransition{
						Duration:     overlay.ActionRevealDuration,
						ExitDuration: -1,
						Ease:         ui.EaseOut,
						Enter:        &ui.Motion{Opacity: 0},
					})
				}
			}
		}
		if reserveWorkerSlot {
			c.Key("worker-slot")
			ui.Row(c).MinWidth(workspaceWorkerSlotWidth).Shrink(0).Justify(ui.End).AlignItems(ui.Center).Children(func() {
				if showWorker {
					wb := status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{
						Count: sess.ActiveWorkers,
						Tone:  status.SessionWorkerActive,
						Max:   workspaceBadgeCountMax,
						Tint:  pillTint,
					})
					if wb.Valid() {
						wb.MinWidth(workspaceWorkerSlotWidth)
						if jumpMode {
							wb.Opacity(workspaceJumpDimOpacity)
						}
					}
				}
			})
		}

		showJumpCap := jumpMode && jumpSlot > 0
		c.Key("tail-slot")
		ui.Box(c).Size(workspaceTailSlotWidth, workspaceTailSlotWidth).Shrink(0).Children(func() {
			c.Key("observation")
			dotLayer := ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Center()
			dotLayer.Children(func() {
				status.SessionStatusDot(c, dotOpts)
			})
			tailActive := false
			if o.OnSessionTail != nil {
				c.Key("session-tail")
				tailBox := ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Center()
				tailBox.Children(func() {
					tailActive = o.OnSessionTail(c, *proj, wt, sess, row)
				})
				if (showJumpCap || dragActive) && !tailActive {
					tailBox.Opacity(0).IgnoreInput(true)
				}
			}
			// While an active archive undo window is running, keep it visible;
			// otherwise modifier peek renders the restrained 1..9 keycap in place.
			if showJumpCap && !tailActive {
				c.Key("jump-keycap")
				capLayer := ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Center()
				capLayer.Children(func() {
					capEl := renderWorkspaceJumpKeycap(c, jumpSlot)
					if capEl.Valid() && !reduced {
						capEl.Transition(ui.ElementTransition{
							Duration:     overlay.ActionRevealDuration,
							ExitDuration: -1,
							Ease:         ui.EaseOut,
							Enter:        &ui.Motion{Opacity: 0},
						})
					}
				})
			}
			tailReplacesDot := !dragActive && o.OnSessionTail != nil && (hovered || focusVisible || actionFocused)
			if dotLayer.Valid() && (tailActive || tailReplacesDot || showJumpCap) {
				dotLayer.Opacity(0).IgnoreInput(true)
			}
		})
		if !sessDisabled && !sess.Exiting {
			attachWorkspaceRevealSweep(c, row, sess.ID, animation, tok, reduced, rtl)
		}
	})
	if o.OnSessionRow != nil {
		o.OnSessionRow(c, *proj, wt, sess, row)
	}
}

func workspaceRevealPeakAlpha(mode theme.AppearanceMode) float32 {
	switch mode {
	case theme.AppearanceBlack:
		return 0.22
	case theme.AppearanceDark:
		return 0.18
	default:
		return 0.14
	}
}

// attachWorkspaceRevealSweep mounts a paint-only overlay child inside row when
// a reveal sweep is armed for rowID, preserving row.Draw guides and row.DrawOver
// focus/selection strokes.
func attachWorkspaceRevealSweep(
	c *ui.Context,
	row ui.Element,
	rowID string,
	animation *workspaceMotionState,
	tok theme.Tokens,
	reduced, rtl bool,
) {
	if reduced || animation == nil || rowID == "" || row.IsDisabled() {
		return
	}
	if _, ok := animation.revealSweep.ActiveFor(rowID, c.Now(), paintutil.RevealSweepDuration); !ok {
		return
	}
	sweep := ui.Box(c.Key("reveal-sweep")).Absolute().Left(0).Right(0).Top(0).Bottom(0).
		IgnoreInput(true).AccessHidden(true)
	watch := paintutil.BindDisabledWatch(c, sweep)
	pace := motion.PaceOf(c, motion.CadenceInteractive)
	ink := tok.Selection.Mark
	peakAlpha := workspaceRevealPeakAlpha(tok.Mode)
	radius := tok.Radius.Control
	sweep.Draw(func(p *ui.Painter, r ui.Rect) {
		if watch.Disabled(c) || !paintutil.PaintActive(c, r, p.Visible()) {
			return
		}
		elapsed, ok := animation.revealSweep.ActiveFor(rowID, p.Now(), paintutil.RevealSweepDuration)
		if !ok {
			return
		}
		if paintutil.PaintRevealSweep(p, r, radius, elapsed, paintutil.RevealSweepDuration, ink, peakAlpha, rtl) {
			motion.RequestFrame(p, pace)
		}
	})
}

func styleWorkspaceRowSurface(c *ui.Context, row ui.Element, tok theme.Tokens, black, selected, containedSelected, interactive, focusVisible, inLiftedCard bool) {
	radius := tok.Radius.Control
	hovered := interactive && row.Hovered()
	pressed := interactive && row.Pressed()
	fill := navigationRowFill(tok, selected, hovered, pressed)
	if inLiftedCard && !selected && !containedSelected {
		fill = ui.Transparent
	}
	if !selected && containedSelected {
		if black {
			switch {
			case pressed:
				fill = tok.Selection.Surface
			case hovered:
				fill = tok.Selection.Surface.Mix(tok.Surface.Canvas, 0.25)
			default:
				fill = tok.Selection.Surface.Mix(tok.Surface.Canvas, 0.45)
			}
		} else {
			switch {
			case pressed:
				fill = tok.Selection.SurfacePressed.Mix(tok.Surface.Base, 0.20)
			case hovered:
				fill = tok.Selection.SurfaceHover.Mix(tok.Surface.Base, 0.28)
			default:
				fill = tok.Selection.Surface.Mix(tok.Surface.Base, 0.50)
			}
		}
	}
	row.Background(fill)
	if black {
		if focusVisible {
			paintNavigationFocus(row, tok, radius)
		} else if tok.HighContrast && selected {
			edge := tok.Selection.Border
			row.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, edge, radius, 1) })
		}
		return
	}
	if !selected && containedSelected {
		rtl := c.Direction() == ui.RightToLeft
		markInk := tok.Selection.Mark.Mix(tok.Surface.Base, 0.22)
		row.Draw(func(p *ui.Painter, r ui.Rect) {
			x := r.X
			if rtl {
				x = r.X + r.W - 2
			}
			p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-14)/2, W: 2, H: 14}, markInk, 1)
		})
	}
	if focusVisible {
		paintNavigationFocus(row, tok, radius)
	}
}
