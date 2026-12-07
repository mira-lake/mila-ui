package sidebar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// WorkspaceProject describes one top-level collapsible project header in a
// [WorkspaceTree]. Git projects populate Worktrees (placing their primary
// branch first); non-Git projects leave Worktrees empty and populate Sessions
// directly. Disclosure writes through Open if supplied, otherwise to Expanded.
// Callers retain the slice and disclosure flags across frames.
type WorkspaceProject struct {
	ID        string
	Label     string
	Icon      *ui.SVG
	Expanded  bool
	Open      *bool
	Disabled  bool
	Worktrees []WorkspaceWorktree
	Sessions  []WorkspaceSession
}

// WorkspaceWorktree describes one Git worktree container row under a project
// (such as the primary checkout or a standalone feature worktree).
// Disclosure writes through Open if supplied, otherwise to Expanded.
type WorkspaceWorktree struct {
	ID     string
	Branch string
	// Node is an optional short host/server identifier (recommended 4–5
	// characters, such as "west1" or "desk") shown in a fixed-width muted
	// column before the branch name when ShowWorktrees is true and
	// HideWorktreeNodes is false. Empty strings omit the label; when no
	// worktree under a project provides a Node, the column takes zero width.
	Node         string
	Primary      bool
	Expanded     bool
	Open         *bool
	Disabled     bool
	ActiveShells int
	Sessions     []WorkspaceSession
}

// WorkspaceSession describes one persistent single-line session row
// (such as RuntimeAgent or resumable RuntimeCLI) in a [WorkspaceTree].
type WorkspaceSession struct {
	ID            string
	Title         string
	ProviderIcon  *ui.SVG
	Runtime       status.SessionRuntimeKind
	Status        status.SessionStatusOptions
	ActiveWorkers int
	Disabled      bool
	// Exiting marks an accepted-archive row still showing its brief check
	// phase; it renders inert so pointer and keyboard input skip it.
	Exiting bool
}

// RuntimeTagMode controls when persistent session rows in a [WorkspaceTree]
// display their runtime kind badge (such as "Agent" or "CLI"). The zero value
// is [RuntimeTagHover], keeping resting rows calm and wide while revealing the
// runtime kind on pointer hover or keyboard focus.
type RuntimeTagMode uint8

const (
	// RuntimeTagHover reveals the runtime tag only when its row is hovered or focused.
	RuntimeTagHover RuntimeTagMode = iota
	// RuntimeTagAlways displays the runtime tag continuously on every session row.
	RuntimeTagAlways
	// RuntimeTagHidden omits the runtime tag completely.
	RuntimeTagHidden
)

// WorkspaceTreeOptions configures [WorkspaceTree] presentation, disclosure,
// dynamic change animations, and row-level callbacks. Callers retain project
// slices, Scroll state, selection, and per-row action state.
type WorkspaceTreeOptions struct {
	Label      string
	SelectedID string
	// ShowWorktrees switches between flattened 2-level sessions (the zero value,
	// Project -> Session, attaching a compact worktree icon badge to standalone
	// worktree sessions) and a 3-level Git worktree tree (Project -> Worktree ->
	// Session when true). Non-Git projects always render 2 levels.
	ShowWorktrees bool
	// RuntimeTagMode selects when session rows show their runtime tag.
	// Zero value is [RuntimeTagHover] (reveal on hover/focus).
	RuntimeTagMode RuntimeTagMode
	// HideWorkerBadges suppresses the purple active background worker count
	// badge on session and worktree rows (zero value shows badges). When true,
	// slot 2 collapses to zero footprint so runtime tags sit flush beside the
	// trailing status/archive slot.
	HideWorkerBadges bool
	// BadgeTint controls decorative badge color. Its zero value follows the appearance.
	BadgeTint theme.Tint
	// StatusDotSemantics controls whether trailing session status dots render
	// the full ten-tone set (zero value) or simplified focus semantics that
	// quiet resting idle and hibernated rows.
	StatusDotSemantics status.SessionDotSemantics
	// StatusDotSaturation scales semantic status dot color saturation
	// independently of pill badge tinting (standard, soft, or monochrome).
	StatusDotSaturation status.SessionDotSaturation
	// Jump configures the hold-modifier 1..9 session jump spotlight (default
	// ui.Alt). Pressing Modifier+1..9 jumps immediately; holding Modifier dims
	// competing badges to quiet monochrome gray while showing right-edge 1..9
	// keycaps.
	Jump WorkspaceJumpOptions
	// WorktreePeek configures the hold-modifier worktree summary perspective
	// spotlight (default ui.Alt|ui.Shift). Holding Modifier highlights every
	// worktree with its folded [>_ N][• N][● N] summary while dimming child
	// sessions into a quiet desaturated backdrop.
	WorktreePeek WorkspaceWorktreePeekOptions
	// HideWorktreeGuides omits the subtle vertical hairline connecting an
	// expanded worktree to its child sessions.
	HideWorktreeGuides bool
	// HideWorktreeNodes omits the fixed-width host/server short-name column on
	// worktree rows. The zero value shows node labels whenever ShowWorktrees is
	// true and at least one worktree under a project provides a non-empty Node.
	HideWorktreeNodes bool
	AnimateChanges    bool
	ReduceMotion      bool
	Disabled          bool
	ContentPadding    [4]float32
	Scroll            *ui.ScrollState
	// RevealID and RevealSeq optionally expand collapsed ancestors and scroll
	// a newly inserted or targeted worktree or session row into view once
	// whenever RevealSeq advances.
	RevealID  string
	RevealSeq uint64
	// RevealHighlight optionally plays a one-shot soft reveal sweep across the
	// targeted worktree or session row when RevealSeq advances (zero value is
	// false). Suppressed when reduced motion, disabled state, or a hidden
	// window applies, or when RevealID is absent from the rendered projects.
	RevealHighlight bool
	Header          func(*ui.Context)
	Footer          func(*ui.Context)

	// OnSelectWorktree runs when the user double-clicks a worktree row (or when
	// caller-injected tail/menu actions open the worktree workspace). Single
	// clicking a non-empty worktree row toggles its disclosure directly.
	OnSelectWorktree func(projectID, worktreeID string)
	OnSelectSession  func(projectID, worktreeID, sessionID string)

	// OnProjectTail builds an optional quiet right-edge action revealed on
	// project row hover or keyboard focus (for example "+ New session").
	// Use RowAction or StyleRowAction to coordinate visibility with the row.
	OnProjectTail func(c *ui.Context, project WorkspaceProject, row ui.Element)
	// OnWorktreeTail builds optional quiet right-edge actions revealed on
	// worktree row hover or keyboard focus (for example "[Open workspace] [+]"),
	// laid out in a right-aligned row so the rightmost primary action aligns
	// vertically with project and session rows. Style the controls with RowAction
	// or StyleRowAction.
	OnWorktreeTail func(c *ui.Context, project WorkspaceProject, wt WorkspaceWorktree, row ui.Element)
	// OnSessionTail builds an optional primary tail action (such as an archive
	// UndoButton) that replaces the resting 28-DIP status slot on hover, focus,
	// or while active is true. Build the action with RowAction or StyleRowAction.
	// Flattened Git sessions retain wt; direct project sessions receive nil.
	OnSessionTail func(c *ui.Context, project WorkspaceProject, wt *WorkspaceWorktree, sess WorkspaceSession, row ui.Element) (active bool)

	// OnProjectRow, OnWorktreeRow, and OnSessionRow attach caller overlays
	// (such as context menus or slow hover cards) to the current-build row.
	// Callbacks run as siblings inside the enclosing tree group, so callers
	// must key created overlays by row ID (for example "menu:" + wt.ID).
	OnProjectRow  func(c *ui.Context, project WorkspaceProject, row ui.Element)
	OnWorktreeRow func(c *ui.Context, project WorkspaceProject, wt WorkspaceWorktree, row ui.Element)
	OnSessionRow  func(c *ui.Context, project WorkspaceProject, wt *WorkspaceWorktree, sess WorkspaceSession, row ui.Element)
}

const (
	workspaceProjectHeight    float32 = 30
	workspaceWorktreeHeight   float32 = 30
	workspaceWorktreeTopGap   float32 = theme.SpaceMicro
	workspaceSessionHeight    float32 = 34
	workspaceTailSlotWidth    float32 = 28
	workspaceWorkerSlotWidth  float32 = 28
	workspaceNodeSlotWidth    float32 = 44
	workspaceBadgeCountMax    int     = 9
	workspaceWorktreeIndent   float32 = 12
	workspaceSessionIndent    float32 = 28
	workspaceFlatIndent       float32 = 12
	workspaceGuideCenterX     float32 = 18
	workspaceVirtualThreshold int     = 48
	workspaceVirtualOverscan  int     = 6
)

var (
	workspaceGroupTransition = ui.ElementTransition{
		Duration:     theme.DurationNormal,
		ExitDuration: theme.DurationFast,
		Ease:         overlay.EnterEase,
		ExitEase:     ui.EaseIn,
		Enter:        &ui.Motion{Collapse: true, Opacity: 1},
		Exit:         &ui.Motion{Collapse: true, Opacity: 0},
	}
	workspaceRowTransition = ui.ElementTransition{
		Duration:     theme.DurationNormal,
		ExitDuration: theme.DurationFast,
		Position:     true,
		Colors:       true,
		Ease:         overlay.EnterEase,
		ExitEase:     ui.EaseIn,
		Enter:        &ui.Motion{Collapse: true, Opacity: 0},
		Exit:         &ui.Motion{Collapse: true, Opacity: 0},
	}
	workspaceImmediateTransition = ui.ElementTransition{
		Duration:     -1,
		ExitDuration: -1,
	}
)

type workspaceMotionState struct {
	initialized   bool
	showWorktrees bool
	wasVirtual    bool
	lastRevealSeq uint64
	lastRevealID  string
	revealSweep   paintutil.RevealSweep
	holdMode      workspaceSpotlightMode
	holdSince     time.Time
	openGroups    map[string]bool
	nextOpen      map[string]bool
}

func workspaceRevealTarget(projects []WorkspaceProject, showWorktrees bool, revealID string) (found, canSweep bool) {
	if revealID == "" {
		return false, false
	}
	for pi := range projects {
		proj := &projects[pi]
		if showWorktrees && len(proj.Worktrees) > 0 {
			for wi := range proj.Worktrees {
				wt := &proj.Worktrees[wi]
				if wt.ID == revealID {
					*workspaceProjectOpen(proj) = true
					return true, !proj.Disabled && !wt.Disabled
				}
				for si := range wt.Sessions {
					sess := &wt.Sessions[si]
					if sess.ID == revealID {
						if sess.Exiting {
							return false, false
						}
						*workspaceProjectOpen(proj) = true
						*workspaceWorktreeOpen(wt) = true
						return true, !proj.Disabled && !wt.Disabled && !sess.Disabled
					}
				}
			}
			continue
		}
		if len(proj.Worktrees) > 0 {
			for wi := range proj.Worktrees {
				wt := &proj.Worktrees[wi]
				for si := range wt.Sessions {
					sess := &wt.Sessions[si]
					if sess.ID == revealID {
						if sess.Exiting {
							return false, false
						}
						*workspaceProjectOpen(proj) = true
						return true, !proj.Disabled && !wt.Disabled && !sess.Disabled
					}
				}
			}
			continue
		}
		for si := range proj.Sessions {
			sess := &proj.Sessions[si]
			if sess.ID == revealID {
				if sess.Exiting {
					return false, false
				}
				*workspaceProjectOpen(proj) = true
				return true, !proj.Disabled && !sess.Disabled
			}
		}
	}
	return false, false
}

func workspaceProjectOpen(p *WorkspaceProject) *bool {
	if p.Open != nil {
		return p.Open
	}
	return &p.Expanded
}

func workspaceWorktreeOpen(w *WorkspaceWorktree) *bool {
	if w.Open != nil {
		return w.Open
	}
	return &w.Expanded
}

func workspaceWorktreeSummary(w *WorkspaceWorktree) (running, workers int) {
	for i := range w.Sessions {
		s := &w.Sessions[i]
		if s.Exiting {
			continue
		}
		if s.Status.Tone == status.SessionRunning || s.Status.Tone == status.SessionInterrupting {
			running++
		}
		if s.ActiveWorkers > 0 {
			workers += s.ActiveWorkers
		}
	}
	return running, workers
}

// WorkspaceTree renders a compact, keyboard-accessible project, worktree, and
// persistent session navigation tree inside a bounded clipped scroll pane.
//
// Top-level projects render as flush 0-DIP collapsible headers without outer
// tree guides. The zero value (ShowWorktrees: false) flattens all sessions
// cleanly under their project with a compact worktree badge on standalone
// worktree sessions; setting ShowWorktrees: true renders Git projects as a
// 3-level tree with flat sibling worktrees above compactly indented sessions.
// Above 48 visible rows, WorkspaceTree virtualizes the viewport and applies
// row changes immediately regardless of WorkspaceTreeOptions.AnimateChanges.
func WorkspaceTree(c *ui.Context, projects []WorkspaceProject, o WorkspaceTreeOptions) ui.Element {
	tok := theme.TokensOf(c)
	black := tok.Mode == theme.AppearanceBlack
	rtl := c.Direction() == ui.RightToLeft

	pad := o.ContentPadding
	if pad == ([4]float32{}) {
		pad = [4]float32{theme.SpaceTight, theme.SpaceTight, theme.SpaceTight, theme.SpaceTight}
	}

	root := ui.Column(c).FillWidth().MinWidth(0).Clip().Disabled(o.Disabled)
	treeDisabled := o.Disabled || root.IsDisabled()
	root.Children(func() {
		if o.Header != nil {
			c.Key("header")
			ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Children(func() { o.Header(c) })
		}
		c.Key("scroll")
		scrollState := o.Scroll
		if scrollState == nil {
			scrollState = ui.Local(root, "workspace-scroll", func() ui.ScrollState { return ui.ScrollState{} })
		}
		scroller := ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).
			Padding(pad[0], pad[1], pad[2], pad[3]).
			ScrollbarInsets(4, 0, 4, 0).
			TrackScroll(scrollState)
		scroller.Children(func() {
			animation := ui.Local(root, "workspace-tree-animation", func() workspaceMotionState {
				return workspaceMotionState{
					openGroups: make(map[string]bool),
					nextOpen:   make(map[string]bool),
				}
			})
			focus := ui.Local(root, "workspace-tree-focus", func() workspaceFocusState {
				return workspaceFocusState{pool: handlepool.For(c)}
			})

			reduced := motion.Reduced(c, o.ReduceMotion)
			shouldReveal := o.RevealID != "" && o.RevealSeq != 0 && o.RevealSeq != animation.lastRevealSeq
			revealFound, revealCanSweep := false, false
			if shouldReveal {
				animation.lastRevealSeq = o.RevealSeq
				animation.lastRevealID = o.RevealID
				revealFound, revealCanSweep = workspaceRevealTarget(projects, o.ShowWorktrees, o.RevealID)
			} else if o.RevealSeq == 0 || o.RevealID != animation.lastRevealID {
				animation.revealSweep.Clear()
				animation.lastRevealID = o.RevealID
			}
			if !o.RevealHighlight || reduced || treeDisabled || c.WindowHidden() {
				animation.revealSweep.Clear()
			} else if shouldReveal {
				if revealFound && revealCanSweep {
					animation.revealSweep.Trigger(o.RevealID, c.Now())
				} else {
					animation.revealSweep.Clear()
				}
			}

			visibleCount := workspaceCountVisibleRows(projects, o.ShowWorktrees)
			useVirtual := visibleCount > workspaceVirtualThreshold
			modeSwitched := animation.initialized && (animation.showWorktrees != o.ShowWorktrees || animation.wasVirtual != useVirtual)

			c.Key("workspace-tree")
			var tree ui.TreeParts
			var treeRoot ui.Element
			if useVirtual {
				treeRoot = ui.Column(c).Role(ui.RoleTree).FocusGroup(ui.Vertical)
			} else {
				tree = ui.TreeBase(c)
				treeRoot = tree.Root
			}

			treeFocusWithin := treeRoot.FocusWithin()
			if treeFocusWithin {
				focus.pendingKey = ""
				focus.pendingReveal = false
			}
			prevFocusKey := focus.key
			hadFocusWithin := focus.hadFocusWithin
			focus.syncFromPreviousFrame(c, treeFocusWithin)

			navMove := workspaceNavNone
			if useVirtual {
				navMove = workspacePollVirtualNavMove(treeRoot, rtl, treeDisabled)
			}

			wantFocusKey := ""
			wantFocusReveal := false
			if navMove != workspaceNavNone && treeFocusWithin {
				targetKey, moved, toggled := workspaceApplyVirtualNavMove(projects, treeDisabled, o, focus.key, navMove)
				focus.keyboardVisible = true
				if moved {
					focus.key = targetKey
					focus.inChildAction = false
					wantFocusKey = targetKey
					wantFocusReveal = true
				} else if toggled {
					wantFocusKey = focus.key
				}
			}

			if treeFocusWithin && wantFocusKey == "" && focus.key != "" {
				resolvedKey, ok := workspaceResolveFocusKey(projects, treeDisabled, o, focus.key, focus.lastRowIdx)
				if !ok {
					focus.key = ""
					focus.inChildAction = false
				} else if resolvedKey != focus.key {
					focus.key = resolvedKey
					focus.inChildAction = false
					wantFocusKey = resolvedKey
				} else if modeSwitched {
					focus.inChildAction = false
					wantFocusKey = resolvedKey
				}
			}
			if wantFocusKey != "" {
				focus.pendingKey = wantFocusKey
				focus.pendingReveal = wantFocusReveal
			}

			animate := o.AnimateChanges && !reduced && !modeSwitched && !useVirtual
			spotlightUnavailable := treeDisabled || !root.InView()
			spotlight := resolveWorkspaceSpotlight(c, animation, o, spotlightUnavailable)
			clear(animation.nextOpen)

			pendingRowFocused := false
			treeRoot.Label(o.Label).FillWidth().MinWidth(0).Gap(theme.SpaceHairline).Children(func() {
				if useVirtual {
					renderWorkspaceVirtualTree(
						c, animation, focus, &spotlight, tok, black, rtl,
						projects, treeDisabled, o, reduced, shouldReveal,
						scrollState, pad[0], pad[2],
						treeFocusWithin, wantFocusKey, wantFocusReveal, navMove, prevFocusKey, hadFocusWithin,
						&pendingRowFocused,
					)
					return
				}
				rb := workspaceRowBuild{
					wantFocusKey:      wantFocusKey,
					wantFocusReveal:   wantFocusReveal,
					focus:             focus,
					navMove:           navMove,
					prevFocusKey:      prevFocusKey,
					hadFocusWithin:    hadFocusWithin,
					pendingRowFocused: &pendingRowFocused,
				}
				rowIdx := 0
				for pi := range projects {
					proj := &projects[pi]
					rb.rowIdx = rowIdx
					rb.parentKey = ""
					rowIdx++
					part, _, projDisabled, projOpen, projWasOpen := renderWorkspaceProjectRow(
						c, tree, &rb, animation, &spotlight, tok, black, rtl, proj, pi > 0, treeDisabled, o, animate,
					)

					buildProjectChildren := func() {
						childAnimate := animate && projWasOpen
						if o.ShowWorktrees && len(proj.Worktrees) > 0 {
							showNodeColumn := projectHasWorktreeNodes(proj, o)
							for wi := range proj.Worktrees {
								wt := &proj.Worktrees[wi]
								renderWorkspaceWorktree(c, tree, &rb, &rowIdx, animation, &spotlight, tok, black, rtl, proj, wt, wi > 0, showNodeColumn, projDisabled, o, animate, childAnimate, reduced, shouldReveal)
							}
							return
						}
						// Direct 2-level sessions: when ShowWorktrees is enabled, non-Git
						// projects align sessions to the exact same vertical axis as Git
						// worktree child sessions; when flattened, all projects share flat indent.
						sessIndent := workspaceFlatIndent
						if o.ShowWorktrees {
							sessIndent = workspaceSessionIndent
						}
						projKey := workspaceProjectKey(proj.ID)
						if len(proj.Worktrees) > 0 {
							for wi := range proj.Worktrees {
								wt := &proj.Worktrees[wi]
								wtDisabled := projDisabled || wt.Disabled
								for si := range wt.Sessions {
									rb.rowIdx = rowIdx
									rb.parentKey = projKey
									rowIdx++
									renderWorkspaceSession(c, tree, &rb, animation, &spotlight, tok, black, rtl, proj, wt, wt.Sessions[si], wtDisabled, 2, sessIndent, -1, workspaceGuideNone, o, childAnimate, reduced, shouldReveal)
								}
							}
							return
						}
						for si := range proj.Sessions {
							rb.rowIdx = rowIdx
							rb.parentKey = projKey
							rowIdx++
							renderWorkspaceSession(c, tree, &rb, animation, &spotlight, tok, black, rtl, proj, nil, proj.Sessions[si], projDisabled, 2, sessIndent, -1, workspaceGuideNone, o, childAnimate, reduced, shouldReveal)
						}
					}

					var group ui.Element
					if !projDisabled {
						group = part.Group(buildProjectChildren)
					} else if *projOpen {
						c.Key("grp-" + workspaceProjectKey(proj.ID))
						group = ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Disabled(true)
						group.Children(buildProjectChildren)
					}
					if group.Valid() {
						group.FillWidth().MinWidth(0).Gap(theme.SpaceHairline)
						if animate {
							group.Transition(workspaceGroupTransition)
						} else {
							group.Transition(workspaceImmediateTransition)
						}
					}
				}
			})

			if !treeFocusWithin && wantFocusKey == "" && focus.pendingKey != "" && !pendingRowFocused {
				focus.pendingKey = ""
				focus.pendingReveal = false
			}
			focus.hadFocusWithin = treeFocusWithin || wantFocusKey != "" || pendingRowFocused
			bindWorkspaceJumpShortcuts(c, &spotlight, o, spotlightUnavailable)

			animation.openGroups, animation.nextOpen = animation.nextOpen, animation.openGroups
			animation.showWorktrees = o.ShowWorktrees
			animation.wasVirtual = useVirtual
			animation.initialized = true
		})
		if o.Footer != nil {
			c.Key("footer")
			ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Children(func() { o.Footer(c) })
		}
	})
	return root
}
