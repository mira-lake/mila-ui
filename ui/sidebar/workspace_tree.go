package sidebar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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

// SessionStatus describes one observed session's execution tone and status
// dot presentation in a [WorkspaceSession] or [SessionHoverCardOptions].
type SessionStatus struct {
	Tone             status.SessionTone
	Unread           bool
	QueuePaused      bool
	ReservePauseSlot bool
	Semantics        status.SessionDotSemantics
	Saturation       status.SessionDotSaturation
	Label            string
}

// WorkspaceSession describes one persistent single-line session row
// (such as RuntimeAgent or resumable RuntimeCLI) in a [WorkspaceTree].
type WorkspaceSession struct {
	ID            string
	Title         string
	ProviderIcon  *ui.SVG
	Runtime       status.SessionRuntimeKind
	Status        SessionStatus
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
	// SourceID scopes retained rows, focus, pending drops and overlays. Change
	// it when replacing a workspace with another that may reuse the same IDs.
	SourceID   string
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
	// DisableReorder disables pointer drag-to-reorder across all hierarchy
	// levels (for example while search or facet filtering is active).
	DisableReorder bool
	ContentPadding [4]float32
	Scroll         *ui.ScrollState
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
	Header          func()
	Footer          func()

	// OnSelectWorktree runs when the user double-clicks a worktree row (or when
	// caller-injected tail/menu actions open the worktree workspace). Single
	// clicking a non-empty worktree row toggles its disclosure directly.
	OnSelectWorktree func(projectID, worktreeID string)
	OnSelectSession  func(projectID, worktreeID, sessionID string)

	// OnProjectToggle reports user-initiated project expand/collapse changes
	// from pointer clicks, Enter/Space, or tree arrow keys.
	OnProjectToggle func(projectID string, expanded bool)
	// OnWorktreeToggle reports user-initiated worktree expand/collapse changes
	// from pointer clicks (including double-click rollback), Enter/Space, or
	// tree arrow keys.
	OnWorktreeToggle func(projectID, worktreeID string, expanded bool)

	// OnProjectTail builds an optional quiet right-edge action revealed on
	// project row hover or keyboard focus (for example "+ New session").
	// Use RowAction or StyleRowAction to coordinate visibility with the row.
	OnProjectTail func(project WorkspaceProject, row ui.Element)
	// OnWorktreeTail builds optional quiet right-edge actions revealed on
	// worktree row hover or keyboard focus (for example "[Open workspace] [+]"),
	// laid out in a right-aligned row so the rightmost primary action aligns
	// vertically with project and session rows. Style the controls with RowAction
	// or StyleRowAction.
	OnWorktreeTail func(project WorkspaceProject, wt WorkspaceWorktree, row ui.Element)
	// OnSessionTail builds an optional primary tail action (such as an archive
	// UndoButton) that replaces the resting 28-DIP status slot on hover, focus,
	// or while active is true. Build the action with RowAction or StyleRowAction.
	// Flattened Git sessions retain wt; direct project sessions receive nil.
	OnSessionTail func(project WorkspaceProject, wt *WorkspaceWorktree, sess WorkspaceSession, row ui.Element) (active bool)
	// SessionTailActive keeps an already mounted action visible while it is busy.
	SessionTailActive func(projectID, worktreeID, sessionID string) bool

	// OnProjectRow, OnWorktreeRow, and OnSessionRow attach caller overlays
	// (such as context menus or slow hover cards) to the row.
	// Callbacks mount once per row. Bind changing overlay data by ID.
	OnProjectRow  func(project WorkspaceProject, row ui.Element)
	OnWorktreeRow func(project WorkspaceProject, wt WorkspaceWorktree, row ui.Element)
	OnSessionRow  func(project WorkspaceProject, wt *WorkspaceWorktree, sess WorkspaceSession, row ui.Element)

	// OnReorderProject requests moving projectID to final 0-based index toIndex
	// within the top-level projects slice. Leaving this nil disables project
	// drag-to-reorder with zero input overhead.
	OnReorderProject func(projectID string, toIndex int)
	// OnReorderWorktree requests moving worktreeID to final 0-based index
	// toIndex within projectID's worktrees slice (including primary worktrees).
	// Worktrees never re-parent across projects; leaving this nil disables
	// worktree drag-to-reorder.
	OnReorderWorktree func(projectID, worktreeID string, toIndex int)
	// OnReorderSession requests moving sessionID to final 0-based index toIndex
	// within its exact parent container (worktreeID within projectID for Git
	// worktree sessions, or direct projectID sessions when worktreeID is empty).
	// Sessions never re-parent across worktrees or projects; leaving this nil
	// disables session drag-to-reorder.
	OnReorderSession func(projectID, worktreeID, sessionID string, toIndex int)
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

var workspaceLayoutMetrics = sidebarcore.LayoutMetrics{
	RowGap:          theme.SpaceHairline,
	ProjectTopGap:   theme.SpaceTight,
	WorktreeTopGap:  workspaceWorktreeTopGap,
	ProjectHeight:   workspaceProjectHeight,
	WorktreeHeight:  workspaceWorktreeHeight,
	SessionHeight:   workspaceSessionHeight,
	SessionIndent:   workspaceSessionIndent,
	FlatIndent:      workspaceFlatIndent,
	VirtualOverscan: workspaceVirtualOverscan,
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
func WorkspaceTree(projects []WorkspaceProject, o WorkspaceTreeOptions) ui.Element {
	return WorkspaceTreeFunc(func() ([]WorkspaceProject, WorkspaceTreeOptions) { return projects, o })
}

type workspaceSource struct {
	projects workspaceTreeAdapter
	o        WorkspaceTreeOptions
}

type workspaceView struct {
	ctx              *ui.Context
	source           *ui.Memo[*workspaceSource]
	model            *ui.Signal[*workspaceModel]
	changed          *ui.Signal[struct{}]
	rows             map[sidebarcore.NodeID]*workspaceRow
	tree, scroller   ui.Element
	scroll           *ui.ScrollState
	viewport         ui.Reader[ui.Size]
	predicted        *ui.Signal[*float32]
	visible, reduced ui.Reader[bool]
	tokens           ui.Reader[*theme.Tokens]
	disabled         func() bool
	focused          *ui.Signal[sidebarcore.NodeID]
	pendingFocus     sidebarcore.NodeID
	focusLocation    ui.Reader[sidebarcore.VirtualPlan]
	lastIndex        int
	mode             *ui.Signal[workspaceSpotlightMode]
	drag             workspaceDrag
	sweep            paintutil.RevealSweep
	sweepID          sidebarcore.NodeID
	sweepStart       bool
	sweepLoop        *ui.FrameLoop
	sourceID         string
	alive            bool
}

// WorkspaceTreeFunc follows signals read by source. Return retained slices
// for disclosure writeback. Publish host edits with a signal read by source.
// Slot builders mount once per row and can read their own reactive data.
func WorkspaceTreeFunc(source func() ([]WorkspaceProject, WorkspaceTreeOptions)) ui.Element {
	changed := ui.NewSignal(struct{}{}).OwnedWrite()
	src := ui.NewMemo(func() *workspaceSource { changed.Get(); projects, o := source(); return &workspaceSource{projects, o} })
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip))
	root.Children(func() {
		mount.Keyed(func() paneKey { o := src.Get().o; return paneKey{o.SourceID, o.Scroll} }, func(key paneKey) {
			v := &workspaceView{ctx: ui.Current(), source: src, sourceID: key.source, changed: changed, alive: true,
				scroll: key.scroll, rows: make(map[sidebarcore.NodeID]*workspaceRow),
				focused: ui.NewSignal(sidebarcore.NodeID{}).OwnedWrite(), mode: ui.NewSignal(workspaceSpotlightNone).OwnedWrite(),
				model: ui.NewSignal[*workspaceModel](nil).OwnedWrite()}
			ui.OnCleanup(func() { v.alive = false })
			if v.scroll == nil {
				v.scroll = ui.NewScrollState()
			}
			v.reduced = motion.Reduced(func() bool { return src.Get().o.ReduceMotion })
			inner := ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.MinWidth(0)).Disabled(func() bool { return src.Get().o.Disabled })
			probe := paintutil.NewHostProbe(false, nil, nil)
			probe.Attach(inner)
			v.disabled, v.tokens = probe.IsDisabledSync, probe.Tokens()
			v.visible = inner.InView(ui.InViewOptions{})
			o := src.Peek().o
			inner.Children(func() {
				paneSlot(o.Header)
				v.scroller = ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Dynamic(func() s.Attr {
					pad := workspacePadding(src.Get().o)
					return s.Padding(pad[0], pad[1], pad[2], pad[3])
				})).ScrollbarInsets(s.Pad(4, 0, 4, 0)).TrackScroll(v.scroll)
				v.viewport = v.scroller.Size()
				v.predicted = ui.NewSignal[*float32](nil).OwnedWrite()
				ui.Watch(v.scroll.Y, func(y, prev float32) {
					if y != prev {
						v.predicted.Set(nil)
					}
				})
				v.scroller.Children(func() {
					v.tree = ui.Column().Role(ui.RoleTree).Label(func() string { return src.Get().o.Label }).FocusGroup(ui.Vertical).Style(s.Width(s.Fill), s.NoShrink(true), s.MinWidth(0))
					v.bindDrag()
					v.bindSpotlight()
					v.focusLocation = readers.Memo(func() sidebarcore.VirtualPlan {
						m := v.model.Get()
						focus := v.focused.Get()
						if !focus.Valid() || m == nil {
							return sidebarcore.VirtualPlan{}
						}
						return sidebarcore.InspectVirtualTree(m.src.projects, m.src.o.Disabled, m.src.o.ShowWorktrees, workspaceLayoutMetrics, nil, "", focus, sidebarcore.NodeID{})
					})
					v.bindModel()
					v.tree.Children(func() {
						window := ui.NewMemo(v.window)
						ui.For(func() []string { return window.Get().keys }, func(k string) string { return k }, func(k string) {
							// During an exit animation the row still reads its last published slot.
							var last workspaceSlot
							slot := readers.Memo(func() workspaceSlot {
								snap := window.Get()
								if i, ok := snap.byKey[k]; ok {
									last = snap.slots[i]
								}
								return last
							})
							v.mount(k, slot)
						})
					})
				})
				paneSlot(o.Footer)
			})
		})
	})
	return root
}

func (v *workspaceView) blocked() bool {
	if !v.alive || v.disabled() || ui.Current().WindowHidden().Peek() {
		return true
	}
	src := v.source.Peek()
	return src.o.Disabled || src.o.SourceID != v.sourceID || v.model.Peek() == nil || v.model.Peek().src != src
}

func workspacePadding(o WorkspaceTreeOptions) [4]float32 {
	if o.ContentPadding == ([4]float32{}) {
		return [4]float32{theme.SpaceTight, theme.SpaceTight, theme.SpaceTight, theme.SpaceTight}
	}
	return o.ContentPadding
}
