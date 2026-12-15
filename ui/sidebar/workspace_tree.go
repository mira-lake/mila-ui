package sidebar

import (
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// WorkspaceState retains per-instance command state for one mounted
// [WorkspaceTree]. A zero WorkspaceState is ready to use; callers may pass nil
// when programmatic reveal commands are unnecessary.
type WorkspaceState struct {
	revealID    string
	revealSeq   uint64
	consumedSeq uint64
	sig         *ui.Signal[uint64]
}

func (st *WorkspaceState) ensureSig() *ui.Signal[uint64] {
	if st.sig == nil {
		st.sig = ui.NewSignal(st.revealSeq)
	}
	return st.sig
}

// Reveal requests expanding collapsed ancestors and scrolling the targeted
// worktree or session row into view once, optionally playing a one-shot reveal
// highlight when WorkspaceTreeOptions.RevealHighlight is true. Calling Reveal
// before mount stores the request for the next mount; repeated calls with the
// same id re-trigger reveal, and a missing target is consumed without
// lingering. Safe to call on nil or outside a window.
func (st *WorkspaceState) Reveal(id string) {
	if st == nil {
		return
	}
	st.revealID = id
	st.revealSeq++
	if st.sig != nil {
		st.sig.Set(st.revealSeq)
	}
}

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
// slices, Scroll state, selection, and per-row action state. Disable the tree
// by chaining Element.Disabled on the returned element or an ancestor.
type WorkspaceTreeOptions struct {
	Label      prop.Text
	SelectedID prop.Text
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
	// worktree with its folded summary while dimming child sessions into a
	// quiet desaturated backdrop.
	WorktreePeek WorkspaceWorktreePeekOptions
	// HideWorktreeGuides omits the subtle vertical hairline connecting an
	// expanded worktree to its child sessions.
	HideWorktreeGuides bool
	// HideWorktreeNodes omits the fixed-width host/server short-name column on
	// worktree rows. The zero value shows node labels whenever ShowWorktrees is
	// true and at least one worktree under a project provides a non-empty Node.
	HideWorktreeNodes bool
	AnimateChanges    bool
	// DisableReorder disables pointer drag-to-reorder across all hierarchy
	// levels (for example while search or facet filtering is active).
	DisableReorder prop.Bool
	ContentPadding [4]float32
	Scroll         *ui.ScrollState
	// RevealHighlight optionally plays a one-shot soft reveal sweep across the
	// targeted worktree or session row when [WorkspaceState.Reveal] fires.
	// Suppressed when reduced motion, disabled state, or a hidden window applies,
	// or when the targeted ID is absent from the rendered projects.
	RevealHighlight prop.Bool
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
	// worktree row hover or keyboard focus, laid out in a right-aligned row so
	// the rightmost primary action aligns vertically with project and session
	// rows. Style the controls with RowAction or StyleRowAction.
	OnWorktreeTail func(project WorkspaceProject, wt WorkspaceWorktree, row ui.Element)
	// OnSessionTail builds an optional primary tail action (such as an archive
	// undobutton.Button) that replaces the resting 28-DIP status slot on hover, focus,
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
// Static slices remain borrowed for disclosure writeback; pass a reactive
// reader or closure for live project updates. A nil state uses local state
// scoped to the mounted tree lifetime.
func WorkspaceTree[V ui.ListValue[WorkspaceProject]](state *WorkspaceState, projects V, o WorkspaceTreeOptions) ui.Element {
	list := readers.SplitList[WorkspaceProject](projects)
	return mountWorkspaceTree(state, list.Getter(), o)
}

type workspaceSource struct {
	projects workspaceTreeAdapter
}

type workspaceView struct {
	ctx                 weak.Pointer[ui.Context]
	state               *WorkspaceState
	o                   WorkspaceTreeOptions
	source              *ui.Memo[*workspaceSource]
	model               *ui.Signal[*workspaceModel]
	changed             *ui.Signal[uint64]
	rows                map[sidebarcore.NodeID]*workspaceRow
	tree, scroller      ui.Element
	scroll              *ui.ScrollState
	viewport            ui.Reader[ui.Size]
	predicted           *ui.Signal[*float32]
	visible, reduced    ui.Reader[bool]
	tokens              ui.Reader[*theme.Tokens]
	disReader           ui.Reader[bool]
	disabledSync        func() bool
	focused             *ui.Signal[sidebarcore.NodeID]
	pendingFocus        sidebarcore.NodeID
	pendingFocusVisible bool
	focusLocation       *ui.Memo[*sidebarcore.VirtualPlan]
	lastIndex           int
	mode                *ui.Signal[workspaceSpotlightMode]
	drag                workspaceDrag
	sweep               paintutil.RevealSweep
	sweepID             sidebarcore.NodeID
	sweepStart          bool
	sweepLoop           *ui.FrameLoop
	lastWindow          *windowSnap
	alive               bool
}

func mountWorkspaceTree(state *WorkspaceState, readProjects func() []WorkspaceProject, o WorkspaceTreeOptions) ui.Element {
	if state == nil {
		state = new(WorkspaceState)
	}
	state.ensureSig()
	changed := ui.NewSignal[uint64](0).OwnedWrite()
	src := ui.NewMemo(func() *workspaceSource {
		changed.Get()
		return &workspaceSource{projects: readProjects()}
	})
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip))
	tokens := paintutil.ObserveTheme(root)
	disReader, disSync := observeHostDisabled(root)
	scroll := o.Scroll
	if scroll == nil {
		scroll = ui.NewScrollState()
	}

	v := &workspaceView{
		ctx:          weak.Make(ui.Current()),
		state:        state,
		o:            o,
		source:       src,
		changed:      changed,
		alive:        true,
		scroll:       scroll,
		rows:         make(map[sidebarcore.NodeID]*workspaceRow),
		tokens:       tokens,
		disReader:    disReader,
		disabledSync: disSync,
		reduced:      motion.Reduced(),
		focused:      ui.NewSignal(sidebarcore.NodeID{}).OwnedWrite(),
		mode:         ui.NewSignal(workspaceSpotlightNone).OwnedWrite(),
		model:        ui.NewSignal[*workspaceModel](nil).OwnedWrite(),
	}
	ui.OnCleanup(func() {
		v.alive = false
		v.ctx = weak.Pointer[ui.Context]{}
		v.tree = ui.Element{}
		v.scroller = ui.Element{}
		clear(v.rows)
	})
	v.visible = root.InView(ui.InViewOptions{})

	pad := workspacePadding(o)
	mountTreePane(root, v.scroll, o.Header, o.Footer, s.Padding(pad[0], pad[1], pad[2], pad[3]), func(scroller ui.Element) {
		v.scroller = scroller
		v.viewport = v.scroller.Size()
		v.predicted = ui.NewSignal[*float32](nil).OwnedWrite()
		ui.Watch(v.scroll.Y, func(y, prev float32) {
			if y != prev {
				v.predicted.Set(nil)
			}
		})
		v.scroller.Children(func() {
			v.tree = ui.Column().Role(ui.RoleTree).FocusGroup(ui.Vertical).Style(s.Width(s.Fill), s.NoShrink(true), s.MinWidth(0))
			if o.Label != nil {
				v.tree.Label(o.Label)
			}
			v.bindDrag()
			v.bindSpotlight()
			v.focusLocation = ui.NewMemoFunc(func() *sidebarcore.VirtualPlan {
				m := v.model.Get()
				focus := v.focused.Get()
				if !focus.Valid() || m == nil {
					return &sidebarcore.VirtualPlan{}
				}
				plan := sidebarcore.InspectVirtualTree(m.src.projects, false, v.o.ShowWorktrees, workspaceLayoutMetrics, nil, "", focus, sidebarcore.NodeID{})
				return &plan
			}, nil)
			v.bindModel()
			v.tree.Children(func() {
				window := ui.NewMemo(func() *windowSnap { return v.window() })
				mount.ForStrings(func() []string { return window.Get().keys }, func(k string) {
					// During an exit animation the row still reads its last published slot.
					var last *workspaceSlot
					slot := ui.NewMemoFunc(func() *workspaceSlot {
						snap := window.Get()
						if i, ok := snap.byKey[k]; ok {
							last = &snap.slots[i]
						}
						return last
					}, func(a, b *workspaceSlot) bool {
						return a == b || (a != nil && b != nil && *a == *b)
					})
					v.mount(k, slot)
				})
			})
		})
	})
	return root
}

func (v *workspaceView) blocked() bool {
	c := v.ctx.Value()
	if !v.alive || c == nil || v.disabledSync() || c.WindowHidden().Peek() {
		return true
	}
	src := v.source.Peek()
	return v.model.Peek() == nil || v.model.Peek().src != src
}

func workspacePadding(o WorkspaceTreeOptions) [4]float32 {
	if o.ContentPadding == ([4]float32{}) {
		return [4]float32{theme.SpaceTight, theme.SpaceTight, theme.SpaceTight, theme.SpaceTight}
	}
	return o.ContentPadding
}
