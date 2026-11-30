package sidebar

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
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
	ID           string
	Branch       string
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
	// BadgeTintIntensity scales color saturation of pill badges ([• N],
	// [Agent]/[CLI], [● N]) between neutral monochrome and full accent in
	// (0, 1]. Zero uses [DefaultWorkspaceBadgeTint] (0.60). Semantic status
	// dots are unaffected.
	BadgeTintIntensity float32
	// MonochromeBadges renders pill badges in 0% neutral monochrome regardless
	// of BadgeTintIntensity. Semantic status dots keep their independent setting.
	MonochromeBadges bool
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
	AnimateChanges     bool
	ReduceMotion       bool
	Disabled           bool
	ContentPadding     [4]float32
	Scroll             *ui.ScrollState
	// RevealID and RevealSeq optionally scroll a newly inserted or targeted
	// worktree or session row into view once whenever RevealSeq advances.
	RevealID  string
	RevealSeq uint64
	Header    func(*ui.Context)
	Footer    func(*ui.Context)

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
	workspaceProjectHeight   float32 = 30
	workspaceWorktreeHeight  float32 = 30
	workspaceSessionHeight   float32 = 34
	workspaceTailSlotWidth   float32 = 28
	workspaceWorkerSlotWidth float32 = 28
	workspaceBadgeCountMax   int     = 9
	workspaceWorktreeIndent  float32 = 12
	workspaceSessionIndent   float32 = 28
	workspaceFlatIndent      float32 = 12
	workspaceGuideCenterX    float32 = 18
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
	lastRevealSeq uint64
	holdMode      workspaceSpotlightMode
	holdSince     time.Time
	openGroups    map[string]bool
	nextOpen      map[string]bool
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
		scroller := ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).
			Padding(pad[0], pad[1], pad[2], pad[3]).
			ScrollbarInsets(4, 0, 4, 0)
		if o.Scroll != nil {
			scroller.TrackScroll(o.Scroll)
		}
		scroller.Children(func() {
			tree := ui.TreeBase(c)
			animation := ui.Local(tree.Root, "workspace-tree-animation", func() workspaceMotionState {
				return workspaceMotionState{
					openGroups: make(map[string]bool),
					nextOpen:   make(map[string]bool),
				}
			})
			modeSwitched := animation.initialized && animation.showWorktrees != o.ShowWorktrees
			reduced := motion.Reduced(c, o.ReduceMotion)
			animate := o.AnimateChanges && !reduced && !modeSwitched
			shouldReveal := o.RevealID != "" && o.RevealSeq != 0 && o.RevealSeq != animation.lastRevealSeq
			if shouldReveal {
				animation.lastRevealSeq = o.RevealSeq
			}
			spotlightUnavailable := treeDisabled || !root.InView()
			spotlight := resolveWorkspaceSpotlight(c, animation, o, spotlightUnavailable)
			clear(animation.nextOpen)

			tree.Root.Label(o.Label).FillWidth().MinWidth(0).Gap(theme.SpaceHairline).Children(func() {
				for pi := range projects {
					proj := &projects[pi]
					projDisabled := treeDisabled || proj.Disabled
					projOpen := workspaceProjectOpen(proj)
					projKey := "p:" + proj.ID
					projWasOpen := animation.initialized && animation.openGroups[projKey]
					if *projOpen {
						animation.nextOpen[projKey] = true
					}

					c.Key(projKey)
					var part ui.TreeItemParts
					var row ui.Element
					if projDisabled {
						row = ui.Row(c).Role(ui.RoleTreeItem).Shrink(0).IgnoreInput(true).Expanded(*projOpen)
					} else {
						part = tree.Item(projOpen)
						row = part.Row
					}
					row.Level(1).Disabled(projDisabled).FillWidth().MinWidth(0).
						Height(workspaceProjectHeight).Shrink(0).
						Padding(0, theme.SpaceTight).Gap(theme.SpaceInline).
						AlignItems(ui.Center).Radius(tok.Radius.Control).Label(proj.Label)
					if pi > 0 {
						row.Margin(theme.SpaceTight, 0, 0, 0)
					}
					styleWorkspaceRowSurface(c, row, tok, black, false, false, !projDisabled, 0)
					if spotlight.mode == workspaceSpotlightWorktree {
						row.Opacity(workspaceWorktreeDimProject)
					}
					if !projDisabled {
						row.OnClick(func() { *projOpen = !*projOpen })
					}
					if animate && animation.initialized {
						row.Transition(workspaceRowTransition)
					} else {
						row.Transition(workspaceImmediateTransition)
					}

					hovered := row.Hovered() && !projDisabled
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
						}
					})
					if o.OnProjectRow != nil {
						o.OnProjectRow(c, *proj, row)
					}

					buildProjectChildren := func() {
						childAnimate := animate && projWasOpen
						if o.ShowWorktrees && len(proj.Worktrees) > 0 {
							for wi := range proj.Worktrees {
								wt := &proj.Worktrees[wi]
								renderWorkspaceWorktree(c, tree, animation, &spotlight, tok, black, rtl, proj, wt, projDisabled, o, animate, childAnimate, reduced, shouldReveal)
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
						if len(proj.Worktrees) > 0 {
							for wi := range proj.Worktrees {
								wt := &proj.Worktrees[wi]
								for si := range wt.Sessions {
									renderWorkspaceSession(c, tree, &spotlight, tok, black, proj, wt, wt.Sessions[si], projDisabled, 2, sessIndent, o, childAnimate, reduced, shouldReveal)
								}
							}
							return
						}
						for si := range proj.Sessions {
							renderWorkspaceSession(c, tree, &spotlight, tok, black, proj, nil, proj.Sessions[si], projDisabled, 2, sessIndent, o, childAnimate, reduced, shouldReveal)
						}
					}

					var group ui.Element
					if !projDisabled {
						group = part.Group(buildProjectChildren)
					} else if *projOpen {
						c.Key(row.ID())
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

			bindWorkspaceJumpShortcuts(c, &spotlight, o, spotlightUnavailable)

			animation.openGroups, animation.nextOpen = animation.nextOpen, animation.openGroups
			animation.showWorktrees = o.ShowWorktrees
			animation.initialized = true
		})
		if o.Footer != nil {
			c.Key("footer")
			ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Children(func() { o.Footer(c) })
		}
	})
	return root
}
