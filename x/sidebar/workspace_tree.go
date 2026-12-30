package sidebar

import (
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
)

// WorkspaceState retains per-instance command state for one mounted
// [WorkspaceTree]. A zero WorkspaceState is ready to use; callers may pass nil
// when programmatic reveal commands are unnecessary.
type WorkspaceState struct {
	reveal      WorkspaceTarget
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

// WorkspaceTarget identifies a row in [WorkspaceTree]. The deepest nonempty
// field determines the row kind. Other supplied IDs constrain the search.
type WorkspaceTarget struct {
	// ProjectID targets a project or limits the search to its descendants.
	ProjectID string
	// WorktreeID targets a visible worktree row or scopes a session even
	// when ShowWorktrees is false.
	WorktreeID string
	// SessionID targets a non-exiting session.
	SessionID string
}

// Reveal expands only the ancestors of a unique target and scrolls its row
// into view once. RevealHighlight optionally highlights the row. Calls before
// mount queue the latest request. Repeating a target reveals it again.
// Empty, missing and ambiguous targets clear the highlight without scrolling
// or changing disclosure. Reveal is safe on a nil receiver or outside a window.
func (st *WorkspaceState) Reveal(target WorkspaceTarget) {
	if st == nil {
		return
	}
	st.reveal = target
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
	// ID uniquely identifies the project across updates, disclosure, and drag-to-reorder.
	ID string
	// Label is the display name shown in the project header row.
	Label string
	// Icon optionally renders a leading project SVG glyph.
	Icon *ui.SVG
	// Expanded stores fallback disclosure state when Open is nil.
	Expanded bool
	// Open optionally points to external disclosure state read and updated on toggle.
	Open *bool
	// Disabled prevents interaction and applies disabled styling to the project row.
	Disabled bool
	// Worktrees holds Git worktree branches for Git projects (primary branch first).
	Worktrees []WorkspaceWorktree
	// Sessions holds direct sessions for non-Git projects when Worktrees is empty.
	Sessions []WorkspaceSession
}

// WorkspaceWorktree describes one Git worktree container row under a project
// (such as the primary checkout or a standalone feature worktree).
// Disclosure writes through Open if supplied, otherwise to Expanded.
type WorkspaceWorktree struct {
	// ID uniquely identifies the worktree within its project.
	ID string
	// Branch is the checked-out Git branch name rendered in monospace.
	Branch string
	// Node is an optional short host/server identifier (recommended 4–5
	// characters, such as "west1" or "desk") shown in a fixed-width muted
	// column before the branch name when ShowWorktrees is true and
	// HideWorktreeNodes is false. Empty strings omit the label; when no
	// worktree under a project provides a Node, the column takes zero width.
	Node string
	// Primary marks this checkout as the repository's primary branch.
	Primary bool
	// Expanded stores fallback disclosure state when Open is nil.
	Expanded bool
	// Open optionally points to external disclosure state read and updated on toggle.
	Open *bool
	// Disabled prevents interaction and applies disabled styling to the worktree row.
	Disabled bool
	// ActiveShells reports the count of active terminal shells shown in worktree rollup badges.
	ActiveShells int
	// Sessions lists the sessions belonging to this worktree.
	Sessions []WorkspaceSession
}

// SessionStatus describes one observed session's execution tone and status
// dot presentation in a [WorkspaceSession] or [SessionHoverCardOptions].
type SessionStatus struct {
	// Tone selects the session's lifecycle state and semantic status dot color.
	Tone session.Tone
	// Unread marks the session as having unread updates.
	Unread bool
	// QueuePaused indicates a paused task queue indicator should appear beside the status dot.
	QueuePaused bool
	// ReservePauseSlot reserves fixed horizontal alignment space for the pause indicator even when not paused.
	ReservePauseSlot bool
	// Semantics optionally overrides the tree-level status dot semantics for this session.
	Semantics session.DotSemantics
	// Saturation optionally overrides the tree-level status dot color saturation for this session.
	Saturation session.DotSaturation
	// Label optionally overrides the localized accessible status text.
	Label string
}

func (st SessionStatus) withActiveWorkers(active int) SessionStatus {
	if st.Semantics == session.DotMinimal && active > 0 && (st.Tone == session.Idle || st.Tone == session.Unread) {
		st.Unread = session.HasUnread(st.Tone, st.Unread)
		st.Tone = session.Agents
	}
	return st
}

// WorkspaceSession describes one persistent single-line session row
// (such as RuntimeAgent or resumable RuntimeCLI) in a [WorkspaceTree].
type WorkspaceSession struct {
	// ID uniquely identifies the session across tree updates, selection, and reorder operations.
	ID string
	// Title is the primary single-line session title.
	Title string
	// ProviderIcon optionally renders the model or runtime provider SVG glyph.
	ProviderIcon *ui.SVG
	// Runtime identifies whether the session runs as an agent or CLI runtime.
	Runtime session.RuntimeKind
	// Status carries the session's observed execution tone, unread state, and status dot presentation.
	Status SessionStatus
	// ActiveWorkers reports the number of active background workers displayed in the worker badge.
	ActiveWorkers int
	// Disabled prevents interaction and applies disabled styling to this session row.
	Disabled bool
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
	// RuntimeTagHover reveals the runtime tag only when its row is hovered or
	// focused and the title leaves room; otherwise it is omitted.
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
	// Label sets the accessible label for the workspace navigation tree.
	Label prop.Text
	// SelectedID highlights the active session or worktree row matching this
	// nonempty ID. Both kinds share the same lookup scope.
	SelectedID prop.Text
	// SelectedProjectID optionally scopes SelectedID to one project when
	// worktree IDs repeat across projects.
	SelectedProjectID prop.Text
	// ShowWorktrees switches between flattened 2-level sessions (the zero value,
	// Project -> Session, attaching a compact worktree icon badge to standalone
	// worktree sessions) and a 3-level Git worktree tree (Project -> Worktree ->
	// Session when true). Non-Git projects always render 2 levels.
	ShowWorktrees bool
	// RuntimeTagMode selects when session rows show their runtime tag.
	// Zero value is [RuntimeTagHover] (reveal on hover/focus when space allows).
	RuntimeTagMode RuntimeTagMode
	// HideWorkerBadges suppresses the purple active background worker count
	// badge on session and worktree rows (zero value shows badges). When true,
	// slot 2 collapses to zero footprint so runtime tags sit flush beside the
	// trailing status/archive slot.
	HideWorkerBadges bool
	// BadgeTint controls decorative badge color. Its zero value follows the appearance.
	BadgeTint theme.Tint
	// StatusDotSemantics defaults to [session.DotFull]. [session.DotMinimal]
	// leaves resting marks blank. The provider icon signals unread content,
	// with stronger title weight in monochrome or without an icon.
	// In minimal mode, unread alone marks the folded project icon and leaves
	// the trailing status slot blank.
	StatusDotSemantics session.DotSemantics
	// StatusDotSaturation scales semantic status dot color saturation
	// independently of pill badge tinting (standard, soft, or monochrome).
	StatusDotSaturation session.DotSaturation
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
	// AnimateChanges enables finite native row and disclosure transitions when items are added, removed, or toggled.
	AnimateChanges bool
	// DisableReorder disables pointer drag-to-reorder across all hierarchy
	// levels (for example while search or facet filtering is active).
	DisableReorder prop.Bool
	// ContentPadding insets the scrollable workspace list (top, right, bottom, left) in DIPs; zero uses defaults.
	ContentPadding [4]float32
	// Scroll optionally binds external scroll position tracking for the middle scroll pane.
	Scroll *ui.ScrollState
	// Filter optionally pairs this tree with the [WorkspaceFilterState] passed
	// to [WorkspaceSectionBar] so Down and Enter in the search input navigate
	// into and open matching results in this tree. When nil, those keys stay
	// with the host.
	Filter *WorkspaceFilterState
	// RevealHighlight optionally plays a one-shot soft reveal sweep across the
	// targeted project, worktree or session row when [WorkspaceState.Reveal] fires.
	// Suppressed when reduced motion, disabled state, or a hidden window applies,
	// or when the targeted ID is absent from the rendered projects.
	RevealHighlight prop.Bool
	// Header optionally renders fixed content pinned above the scrollable workspace list.
	Header func()
	// Footer optionally renders fixed content pinned below the scrollable workspace list.
	Footer func()

	// OnSelectWorktree runs when the user double-clicks a worktree row (or when
	// caller-injected tail/menu actions open the worktree workspace). Single
	// clicking a non-empty worktree row toggles its disclosure directly.
	OnSelectWorktree func(projectID, worktreeID string)
	// OnSelectSession is invoked when the user activates a session row (worktreeID is empty for non-Git projects).
	OnSelectSession func(projectID, worktreeID, sessionID string)

	// OnProjectToggle reports user-initiated project expand/collapse changes
	// from pointer clicks, Enter/Space, or tree arrow keys.
	OnProjectToggle func(projectID string, expanded bool)
	// OnWorktreeToggle reports user-initiated worktree expand/collapse changes
	// from pointer clicks (including double-click rollback), Enter/Space, or
	// tree arrow keys.
	OnWorktreeToggle func(projectID, worktreeID string, expanded bool)

	// OnProjectTail builds an optional quiet right-edge action revealed on
	// project row hover or keyboard focus (for example "+ New session").
	// The folded project dot yields to [RowAction] or [StyleRowAction] on
	// hover or keyboard focus. An action kept active after focus and hover
	// leave still occupies this slot and can overlap the returning dot.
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

	// OnProjectRow mounts caller overlays (such as context menus or hover cards) once per project row; bind dynamic data by ID.
	OnProjectRow func(project WorkspaceProject, row ui.Element)
	// OnWorktreeRow mounts caller overlays (such as context menus or hover cards) once per worktree row; bind dynamic data by ID.
	OnWorktreeRow func(project WorkspaceProject, wt WorkspaceWorktree, row ui.Element)
	// OnSessionRow mounts caller overlays (such as context menus or hover cards) once per session row; bind dynamic data by ID.
	OnSessionRow func(project WorkspaceProject, wt *WorkspaceWorktree, sess WorkspaceSession, row ui.Element)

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
// Folded projects show and announce only the highest-priority session
// status: needs attention, running, then unread. The leading icon retains
// its unread cue independently.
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
	source              ui.Reader[*workspaceSource]
	model               *ui.Signal[*workspaceModel]
	changed             *ui.Signal[uint64]
	rows                map[sidebarcore.NodeID]*workspaceRow
	tree, scroller      ui.Element
	scroll              *ui.ScrollState
	viewport            ui.Reader[ui.Size]
	predicted           *ui.Signal[*float32]
	availability        *overlay.AvailabilityGate
	reduced             ui.Reader[bool]
	rtl                 ui.Reader[bool]
	tokens              ui.Reader[*theme.Tokens]
	disabledSync        func() bool
	focused             *ui.Signal[sidebarcore.NodeID]
	pendingFocus        sidebarcore.NodeID
	pendingFocusVisible bool
	focusLocation       ui.Reader[*sidebarcore.VirtualPlan]
	lastIndex           int
	mode                *ui.Signal[workspaceSpotlightMode]
	drag                workspaceDrag
	awaitingRelease     bool
	lastPressRow        sidebarcore.NodeID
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
	src := readers.MemoFunc(func() *workspaceSource {
		changed.Get()
		return &workspaceSource{projects: readProjects()}
	}, func(a, b *workspaceSource) bool { return a == b })
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip))
	tokens := paintutil.ObserveTheme(root)
	rtl := mount.WatchRTL(ui.Current(), root)
	disReader, disSync := mount.ObserveHostDisabled(root)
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
		rtl:          rtl,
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
	v.availability = overlay.TrackAvailability(root, disReader, nil)

	if f := o.Filter; f != nil {
		f.searchKeyID++
		id := f.searchKeyID
		f.searchKey = func(k ui.KeyEvent) bool { return v.handleSearchKey(k) }
		ui.OnCleanup(func() {
			if f.searchKeyID == id {
				f.searchKey = nil
			}
		})
	}
	pad := workspacePadding(o)
	mountTreePane(root, v.scroll, o.Header, o.Footer, s.Padding(pad[0], pad[1], pad[2], pad[3]), func(scroller ui.Element) {
		v.scroller = scroller
		v.viewport = v.scroller.Size()
		v.predicted = ui.NewSignal[*float32](nil).OwnedWrite()
		type scrollSyncKey struct {
			y, tx, ty float32
			hasTarget bool
		}
		var curScroll, prevScroll scrollSyncKey
		scrollSyncReady := false
		readers.Watch(func() bool {
			tx, ty, ok := v.scroll.Target()
			curScroll = scrollSyncKey{y: v.scroll.Y(), tx: tx, ty: ty, hasTarget: ok}
			return scrollSyncReady && curScroll == prevScroll
		}, func() {
			prevScroll = curScroll
			scrollSyncReady = true
			if y := v.predicted.Peek(); y != nil && (!curScroll.hasTarget || curScroll.tx != 0 || curScroll.ty != *y) {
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
			v.focusLocation = readers.MemoFunc(func() *sidebarcore.VirtualPlan {
				m := v.model.Get()
				focus := v.focused.Get()
				if !focus.Valid() || m == nil {
					return &sidebarcore.VirtualPlan{}
				}
				if m.focus == focus {
					return &m.plan
				}
				// The window reads this memo, so consult the published snapshot
				// directly instead of pulling the row's reactive slot.
				if i := v.currentSlotIndex(m, focus); i >= 0 {
					ref := &v.lastWindow.slots[i].ref
					return &sidebarcore.VirtualPlan{FocusFound: true, FocusRowIdx: ref.RowIdx, FocusY: ref.Y, FocusBottom: ref.Bottom}
				}
				plan := sidebarcore.InspectVirtualTree(m.src.projects, false, v.o.ShowWorktrees, workspaceLayoutMetrics, nil, sidebarcore.NodeID{}, focus, sidebarcore.NodeID{})
				return &plan
			}, nil)
			v.bindModel()
			v.tree.Children(func() {
				// Absorb rapid repeat clicks when a removed row shifts another row under the pointer.
				shield := ui.Box().Style(s.Position(s.Absolute), s.Insets(0), s.ZIndex(30)).
					AccessHidden(true).KeepFocus().OnClick(func() {}).PassThrough(true)
				v.tree.OnPressOutside(func() { v.lastPressRow = sidebarcore.NodeID{} })
				mount.ObserveInput(v.tree, func(ev ui.InputEvent) {
					if ev.Kind == ui.InputKeyDown || (ev.Kind == ui.InputPointerDown && (ev.Button != 0 || ev.Clicks == 1)) {
						v.lastPressRow = sidebarcore.NodeID{}
						return
					}
					if ev.Kind != ui.InputPointerDown || ev.Button != 0 || ev.Clicks < 2 || !v.lastPressRow.Valid() {
						return
					}
					live := workspaceTreeAdapter(ui.Untrack(readProjects))
					if resolved, ok := sidebarcore.ResolveFocusKey(live, false, v.o.ShowWorktrees, v.lastPressRow, 0); !ok || resolved != v.lastPressRow {
						shield.PassThrough(false)
						if c := v.ctx.Value(); c != nil {
							c.Post(func() { shield.PassThrough(true) })
						}
					}
				})
				window := readers.MemoFunc(func() *windowSnap { return v.window() }, func(a, b *windowSnap) bool { return a == b })
				mount.ForStrings(func() []string { return window.Get().keys }, func(k string) {
					// During an exit animation the row still reads its last published slot.
					var last *workspaceSlot
					slot := readers.MemoFunc(func() *workspaceSlot {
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

func (v *workspaceView) unavailable() bool {
	a := v.availability.Peek()
	return !v.alive || !a.InView || a.Hidden || a.Disabled || v.disabledSync()
}

func (v *workspaceView) blocked() bool {
	if v.unavailable() {
		return true
	}
	src := v.source.Peek()
	return v.model.Peek() == nil || v.model.Peek().src != src
}

func workspacePadding(o WorkspaceTreeOptions) [4]float32 {
	return finitePadding(o.ContentPadding, [4]float32{theme.SpaceTight, theme.SpaceTight, theme.SpaceTight, theme.SpaceTight})
}
