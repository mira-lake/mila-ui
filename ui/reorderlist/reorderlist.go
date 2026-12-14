package reorderlist

import (
	"slices"
	"strconv"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Surface selects how a reorderable list frames its container and rows.
// SurfaceCards is the zero-value default.
type Surface int

const (
	// SurfaceCards wraps elevated individual row cards inside a subtle recessed
	// tray with inter-row gaps.
	SurfaceCards Surface = iota
	// SurfaceInset groups rows inside a single rounded bordered container with
	// crisp hairline dividers; only the actively pressed or lifted row elevates
	// into a floating card.
	SurfaceInset
	// SurfaceFlush omits the outer tray chrome and renders borderless rows with
	// hairline dividers so lists embed cleanly inside settings sections, cards,
	// drawers, or popovers without card-in-card nesting.
	SurfaceFlush
)

// DragHandle controls which region of a row initiates pointer reordering.
// HandleGripOnly is the zero-value default.
type DragHandle int

const (
	// HandleGripOnly restricts pointer drag initiation to the leading grip
	// handle so row Title and Detail text remain freely selectable.
	HandleGripOnly DragHandle = iota
	// HandleRow allows pointer dragging from anywhere on the row's non-action
	// surface (grip, icon, and body) while keeping Trailing and Actions controls
	// independent and clickable. Title and Detail disable text selection in this
	// mode so pointer drags never fight text highlighting.
	HandleRow
)

// Item describes one host-owned entry in a reorderable priority list.
// ID must be nonempty, unique within items, and stable across reorders and
// copy edits so focus, motion and local child state stay with the original
// object. Revision optionally versions the item's custom Leading, Body,
// Trailing and Actions slot closures: when non-zero and unchanged across list
// updates, mounted slot subtrees (including focus and native input undo state)
// are preserved without remounting; leave zero to rebuild non-nil custom slots
// whenever the list snapshot changes. Disabled prevents dragging or
// keyboard-moving this entry while leaving its body text selectable; row-local
// Actions control their own disabled states independently. Body, when non-nil,
// replaces the default Title/Detail center stack while Title continues to
// supply accessible handle labels and live move announcements. Leading, Body,
// Trailing and Actions build synchronously within the current scope.
type Item struct {
	ID       string
	Revision uint64
	Title    string
	Detail   string
	Icon     *ui.SVG
	Disabled bool
	Leading  func()
	Body     func()
	Trailing func()
	Actions  func()
}

// Options configures a reorderable priority list. Host state owns the
// authoritative order, selection and persistence. During a drag, the list
// previews the new slot. A drop or keyboard move calls OnReorder once after
// verifying that the list is still visible and enabled. If OnReorder is nil,
// the list is disabled via native Element.Disabled, fewer than two items are
// supplied, or IDs are empty or duplicated, drag handles become non-interactive
// while body copy, selection and row Actions remain usable.
// Configure reduced motion via theme.WithReducedMotion or motion.Adopt.
type Options struct {
	// Surface selects container and row framing (SurfaceCards, SurfaceInset,
	// or SurfaceFlush).
	Surface Surface
	// DragHandle selects grip-only (HandleGripOnly) or full non-action row
	// surface (HandleRow) pointer drag initiation.
	DragHandle DragHandle
	// Compact keeps each item on one line with a 32-DIP grip and no detail.
	Compact      bool
	Label        prop.Text
	EmptyMessage prop.Text
	Accent       s.Color
	// HideNumbers omits the trailing two-digit 1-based ordinal readout.
	HideNumbers bool
	// Wrap allows long Title and Detail text to wrap across lines instead of
	// eliding on a single line with a tooltip.
	Wrap bool
	// Height fixes an explicit bounded viewport height in DIP with native
	// vertical scrolling and bounded edge auto-scroll during drag.
	Height float32
	// MaxHeight caps the viewport height in DIP with native vertical scrolling
	// and bounded edge auto-scroll during drag when Height <= 0.
	MaxHeight float32
	// Scroll optionally binds an enclosing host ScrollState for edge auto-scroll
	// when Height and MaxHeight are unset.
	Scroll *ui.ScrollState
	// SelectedID highlights the matching item row when nonempty.
	SelectedID prop.Text
	// OnSelect fires when the user clicks a row's non-action body without
	// initiating a reorder drag.
	OnSelect func(id string)
	// CanMove optionally validates whether a candidate Move is permitted during
	// drag preview and keyboard navigation. Returning false blocks landing on
	// that slot without mutating host state.
	CanMove   func(Move) bool
	OnReorder func(Move)
}

func (o Options) bounded() bool {
	return reordercore.FinitePositive(o.Height) || reordercore.FinitePositive(o.MaxHeight)
}

// List renders a vertical stack of reorderable priority cards modeled for
// short, user-curated sequences (typically up to several dozen entries; it
// does not virtualize unbounded datasets). Pass a dedicated retained State
// (a nil State normalizes safely to internal state). By default only the
// leading grip handle initiates pointer or keyboard reordering so row text
// remains selectable; Options.DragHandle = HandleRow extends pointer dragging
// across the non-action row body while Trailing and Actions stay independent.
func List[V ui.ListValue[Item]](state *State, items V, o Options) ui.Element {
	return mountList(state, revisions(readers.CloneSource(items, slices.Clone[[]Item])), o)
}

func mountList(state *State, readItems func() *revision[Item], o Options) ui.Element {
	buildSource := func(_ *State) listSnapshot {
		vi := readItems()
		list := vi.items
		var cfg listConfig
		if o.CanMove != nil {
			allowMove := func(from, to int) bool {
				if from < 0 || from >= len(list) || to < 0 || to >= len(list) || from == to {
					return false
				}
				return o.CanMove(Move{ID: list[from].ID, From: from, To: to})
			}
			cfg.allowMove = allowMove
			cfg.canStart = func(i int) bool { return reordercore.HasAnyAllowedSlot(i, len(list), allowMove) }
		}
		return listSnapshot{
			items:         list,
			config:        cfg,
			onReorder:     o.OnReorder,
			validGroupIDs: true,
			sourceGen:     vi.gen,
		}
	}

	return renderList(state, o, buildSource, false)
}

// listConfig keeps grouped row structure and policy out of the public value API.
type listConfig struct {
	grouped          bool
	layout           *reordercore.GroupLayout
	allowMove        func(int, int) bool
	normalizeTarget  func(from, rawSlot int) int
	matchSnapshot    func([]string) bool
	position         func(int) (int, int)
	ordinal          func(int) int
	canStart         func(int) bool
	movable          []bool
	headers          []*groupHeaderMeta
	groupTitle       func(int) string
	onToggleCollapse func(groupID string, collapsed bool)
}

type listSnapshot struct {
	items         []Item
	config        listConfig
	onReorder     func(Move)
	validGroupIDs bool
	sourceGen     uint64
}

// prepareMovable evaluates host policy once per enabled row and snapshot. Input,
// focus and grip presentation share the answer; release still rechecks the move.
func (cfg *listConfig) prepareMovable(state *State, items []Item) bool {
	movable, anyMovable := reordercore.PrepareMovable(state.movableScratch, itemSlice(items), cfg.movable, cfg.canStart)
	cfg.movable = movable
	if movable != nil {
		state.movableScratch = movable
	}
	return anyMovable
}

func (cfg listConfig) movableAt(i int) bool {
	return cfg.movable == nil || cfg.movable[i]
}

type rowSlotState struct {
	revision  uint64
	hasLead   bool
	leadVer   uint64
	hasBody   bool
	bodyVer   uint64
	hasTrail  bool
	trailVer  uint64
	hasAct    bool
	actVer    uint64
	hasHdrAct bool
	hdrActVer uint64
}

type listController struct {
	cWeak   weak.Pointer[ui.Context]
	grouped bool
	alive   bool

	curState  *State
	opts      Options
	bounded   bool
	itemsView itemSlice

	rootEl         ui.Element
	disProbe       ui.Element
	deliveryProbes [2]ui.Element
	deliveryInView [2]ui.Reader[bool]
	scrollEl       ui.Element
	listEl         ui.Element

	effDis             ui.Reader[bool]
	tokens             ui.Reader[*theme.Tokens]
	dirReader          ui.Reader[ui.Direction]
	rootInView         ui.Reader[bool]
	rootSize           ui.Reader[ui.Size]
	winHidden          ui.Reader[bool]
	winActive          ui.Reader[bool]
	winSize            ui.Reader[ui.Size]
	seenInView         bool
	lastRawInView      bool
	inViewOverride     bool
	paintRecoverQueued bool

	baseReduced ui.Reader[bool]

	onToggleCollapse func(string, bool)
	buildSource      func(*State) listSnapshot

	narrowGuard reordercore.NarrowLayout

	// Current reconciled snapshot & option values.
	snap          listSnapshot
	rowKeys       []string
	rowViewByKey  map[string]rowViewState
	rows          map[string]*rowRecord
	idsValid      bool
	available     bool
	canReorder    bool
	curDisabled   bool
	curReduced    bool
	curNarrow     bool
	curSelectedID string

	// Reactive signals driving structural views & shortcuts.
	rowKeysSig          *ui.Signal[[]string]
	isEmptySig          *ui.Signal[bool]
	dragEscapeActiveSig *ui.Signal[bool]
	dragWatchActiveSig  *ui.Signal[bool]
	ordHoldRevSig       *ui.Signal[uint64]

	// Per-row slot version tracking without reflect/unsafe.
	rowSlots         map[string]rowSlotState
	lastSrcGen       uint64
	slotsInitialized bool

	// Pointer drag, landing well, and cancelable timers / loops.
	ptr                 pointerInputState
	landingWell         reordercore.LandingWell
	autoScrollCancel    func()
	dropGlowCancel      func()
	settleLoop          *ui.FrameLoop
	pendingSettles      []pendingSettle
	settleNeedOrdHold   bool
	settleStarted       bool
	revealLoop          *ui.FrameLoop
	pendingRevealRec    *rowRecord
	pendingRevealScroll *ui.ScrollState
	revealWaited        bool
	pendingCommit       *reordercore.MoveCommit
	pendingCommitIdx    int
	deliverRetryQueued  bool
	refreshing          bool
}

func (ctrl *listController) ctx() *ui.Context {
	return ctrl.cWeak.Value()
}

func isHostDisabledSync(host, disProbe ui.Element, effDis ui.Reader[bool]) bool {
	ui.Flush()
	if !host.Valid() {
		return true
	}
	if !disProbe.Valid() {
		return effDis.Peek()
	}
	if !paintutil.DisabledNow(host, disProbe) {
		return false
	}
	_, _, ok := host.WindowToLocal(0, 0)
	return ok || effDis.Peek()
}

func renderList(state *State, o Options, buildSource func(*State) listSnapshot, grouped bool) ui.Element {
	c := ui.Current()
	st := state
	if st == nil {
		st = &State{}
	}
	st.ensureSignals()

	baseReduced := motion.Reduced(false)
	bounded := o.bounded()

	ctrl := &listController{
		cWeak:               weak.Make(c),
		grouped:             grouped,
		alive:               true,
		curState:            st,
		opts:                o,
		bounded:             bounded,
		baseReduced:         baseReduced,
		buildSource:         buildSource,
		rowViewByKey:        make(map[string]rowViewState),
		rows:                make(map[string]*rowRecord),
		rowSlots:            make(map[string]rowSlotState),
		pendingCommitIdx:    -1,
		curReduced:          baseReduced.Peek(),
		rowKeysSig:          ui.NewSignalFunc[[]string](nil, slices.Equal).OwnedWrite(),
		isEmptySig:          ui.NewSignal(false).OwnedWrite(),
		dragEscapeActiveSig: ui.NewSignal(false).OwnedWrite(),
		dragWatchActiveSig:  ui.NewSignal(false).OwnedWrite(),
		ordHoldRevSig:       ui.NewSignal[uint64](0).OwnedWrite(),
	}

	ctrl.hookStateCancel(st)

	root := ui.Column().
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(0),
		).
		DimDisabled(false)
	ctrl.rootEl = root

	root.ObserveInput(func(ev ui.InputEvent) {
		if !ctrl.alive {
			return
		}
		if ev.Kind == ui.InputPointerDown {
			if st.focus.KeyboardFocusID != "" {
				st.focus.KeyboardFocusID = ""
				ctrl.syncVisualState()
				ctrl.repaintAllRows()
			}
			if ev.Button != 0 && ctrl.ptr.active {
				ctrl.cancelPointerGesture(true)
			}
		}
	})

	ctrl.effDis = paintutil.EffectiveDisabled(root)
	ctrl.disProbe = paintutil.DisabledProbe(root)
	ctrl.tokens = paintutil.ObserveTheme(root)
	ctrl.dirReader = mount.WatchDirection(c, root)
	ctrl.rootInView = root.InView(ui.InViewOptions{})
	ctrl.rootSize = root.Size()
	ctrl.winHidden = c.WindowHidden()
	ctrl.winActive = c.WindowActive()
	ctrl.winSize = c.Size()

	// Passive paint leaf detects painted visibility recovery when rootInView
	// temporarily lagged after a hidden-to-visible transition.
	if paintLeaf, ok := paintutil.PassiveLeaf(root, paintutil.ProbeStyle); ok {
		paintLeaf.Draw(func(_ *ui.Painter, _ ui.Rect) {
			if !ctrl.alive || !ctrl.seenInView || ctrl.rootInView.Peek() || ctrl.inViewOverride || ctrl.paintRecoverQueued {
				return
			}
			ctrl.paintRecoverQueued = true
			c.Post(func() {
				ctrl.paintRecoverQueued = false
				if !ctrl.alive || ctrl.rootInView.Peek() {
					return
				}
				ctrl.inViewOverride = true
				ctrl.refreshSnapshot(false)
			})
		})
	}

	readers.WatchBool(ctrl.effDis.Get, func(dis, _ bool) {
		if !ctrl.alive {
			return
		}
		if dis && (ctrl.ptr.active || st.drag.PressID != "" || st.drag.Commit != nil) {
			ctrl.cancelPointerGesture(false)
		}
		ctrl.refreshSnapshot(false)
	})

	// Create persistent component-owned frame loops once at mount so ui.Watch
	// re-evaluations never dispose an active settle or reveal loop.
	ctrl.settleLoop = ui.OnFrame(func(f ui.Frame) bool { return ctrl.stepSettleLoop(f) })
	ctrl.settleLoop.Stop()
	ctrl.revealLoop = ui.OnFrame(func(f ui.Frame) bool { return ctrl.stepRevealLoop(f) })
	ctrl.revealLoop.Stop()

	// Ping-pong passive visibility probes confirm layout/visibility after a
	// frame completes (outside paint and without moving keyboard focus) before
	// delivering pending reorder commits.
	for idx := range ctrl.deliveryProbes {
		dp, _ := paintutil.PassiveCanvas(root, paintutil.ProbeStyle)
		dp.Hidden(true)
		ctrl.deliveryProbes[idx] = dp
		ctrl.deliveryInView[idx] = dp.InView(ui.InViewOptions{})
		readers.WatchBool(ctrl.deliveryInView[idx].Get, func(in, prev bool) {
			if in && !prev {
				if dp.Valid() {
					dp.Hidden(true)
				}
				ctrl.onDeliveryProbeVisible(idx)
			}
		})
	}

	resolvedLabel := func() string {
		if l := prop.ReadText(o.Label); l != "" {
			return l
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "reorderListLabel", nil)
	}

	if o.Surface != SurfaceFlush || bounded {
		root.Style(s.Dynamic(func() s.Attr {
			tok := ctrl.tokens.Get()
			empty := ctrl.isEmptySig.Get()
			if empty {
				return s.Of(
					s.Radius(0),
					s.BorderWidth(0),
					s.Background(s.Transparent),
					s.Overflow(s.Visible),
				)
			}
			overflow := s.Overflow(s.Visible)
			if bounded {
				overflow = s.Overflow(s.Clip)
			}
			switch o.Surface {
			case SurfaceInset:
				return s.Of(
					s.Radius(tok.Radius.Panel),
					s.BorderWidth(1),
					s.BorderColor(tok.InsetBorder()),
					s.Background(tok.Surface.Inset),
					overflow,
				)
			case SurfaceFlush:
				return s.Of(
					s.Radius(0),
					s.BorderWidth(0),
					s.Background(s.Transparent),
					overflow,
				)
			default:
				return s.Of(
					s.Radius(tok.Radius.Panel),
					s.BorderWidth(1),
					s.BorderColor(tok.InsetBorder()),
					s.Background(tok.Surface.Subtle),
					overflow,
				)
			}
		}))
	}

	// Perform initial synchronous snapshot build so Frame 1 renders populated rows.
	ctrl.refreshSnapshot(false)

	topPad, gap := reordercore.SurfaceMetrics(surfaceKind(o.Surface))
	flatSurface := o.Surface == SurfaceInset || o.Surface == SurfaceFlush

	buildStack := func() ui.Element {
		list := ui.Column().
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Padding(topPad),
				s.Gap(gap),
			).
			Role(ui.RoleList).
			Label(resolvedLabel)

		ctrl.listEl = list
		ui.OnCleanup(func() {
			if ctrl.listEl == list {
				ctrl.listEl = ui.Element{}
			}
		})

		list.Draw(func(p *ui.Painter, r ui.Rect) {
			if !ctrl.landingWell.Visible {
				return
			}
			tok := paintutil.PaintTokens(ctrl.tokens.Peek(), p.Theme())
			rtl := ctrl.dirReader.Peek() == ui.RightToLeft
			paintLandingWell(p, r, ctrl.landingWell, tok, o.Accent, flatSurface, rtl)
		})

		list.Children(func() {
			ui.For(ctrl.rowKeysSig.Get, func(k string) string { return k }, func(k string) { ctrl.mountRow(k) })
		})
		return list
	}

	root.Children(func() {
		// Watch Escape keydown before shortcut dispatch while a pointer drag is
		// active: if a text editor now holds focus, cancel the drag and drop the
		// window Escape shortcut BEFORE shortcut resolution so the editor/host
		// receives Escape untouched.
		ui.Show(ctrl.dragWatchActiveSig, func() {
			readers.WatchBool(func() bool {
				return c.KeyDown(ui.KeyEscape)
			}, func(down, prev bool) {
				if down && !prev && ctrl.alive && ctrl.ptr.active && !ctrl.ptr.canceled && c.FocusTakesText() {
					ctrl.cancelPointerGesture(false)
				}
			})
		})

		// Active-drag Escape shortcut: mounted ONLY while a pointer gesture is
		// active, available, and no text editor has focus.
		ui.Show(ctrl.dragEscapeActiveSig, func() {
			ui.Shortcut(0, ui.KeyEscape, func() {
				ctrl.handleEscapeCancel()
			})
		})

		// Empty placeholder view.
		ui.Show(ctrl.isEmptySig, func() {
			emptyText := func() string {
				if msg := prop.ReadText(o.EmptyMessage); msg != "" {
					return msg
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "reorderListEmpty", nil)
			}
			emptyAttrs := []s.Attr{
				s.Width(s.Fill),
				s.MinWidth(0),
				s.MinHeight(reordercore.RowMinHeight),
				s.Padding(14, 16),
				s.Align(s.Center),
				s.Justify(s.Center),
			}
			if o.Surface != SurfaceFlush {
				emptyAttrs = append(emptyAttrs,
					paintutil.PanelRadius(ctrl.tokens),
					paintutil.HairlineBorder(ctrl.tokens),
					paintutil.SurfaceSubtle(ctrl.tokens),
				)
			}
			ui.Column().
				Style(s.Width(s.Fill), s.MinWidth(0)).
				Role(ui.RoleList).
				Label(resolvedLabel).
				Children(func() {
					ui.Row().Style(emptyAttrs...).Children(func() {
						ui.Text(emptyText).Style(paintutil.Caption(ctrl.tokens))
					})
				})
		})

		// Populated list view (bounded ScrollView or unbounded stack).
		ui.Show(func() bool { return !ctrl.isEmptySig.Get() }, func() {
			if bounded {
				scrollSt := st.ensureScroll()
				scrollAttrs := []s.Attr{
					s.Width(s.Fill),
					s.MinWidth(0),
				}
				if reordercore.FinitePositive(o.Height) {
					scrollAttrs = append(scrollAttrs, s.Height(o.Height))
				} else if reordercore.FinitePositive(o.MaxHeight) {
					scrollAttrs = append(scrollAttrs, s.MaxHeight(o.MaxHeight))
				}
				scroller := ui.ScrollView().
					TrackScroll(scrollSt).
					ScrollbarInsets(s.Edges{Top: 6, Right: 6, Bottom: 6, Left: 6}).
					Style(scrollAttrs...)
				ctrl.scrollEl = scroller
				ui.OnCleanup(func() {
					if ctrl.scrollEl == scroller {
						ctrl.scrollEl = ui.Element{}
					}
				})

				var listEl ui.Element
				scroller.Children(func() {
					listEl = buildStack()
				})

				if o.Surface != SurfaceFlush {
					scroller.DrawOver(func(p *ui.Painter, r ui.Rect) {
						if !listEl.Valid() {
							return
						}
						topAlpha, bottomAlpha, fadeH, show := reordercore.ScrollEdgeFade(uiRectToCore(r), uiRectToCore(listEl.Bounds()))
						if !show {
							return
						}
						tok := paintutil.PaintTokens(ctrl.tokens.Peek(), p.Theme())
						trayFill := tok.Surface.Subtle
						if o.Surface == SurfaceInset {
							trayFill = tok.Surface.Inset
						}
						trayFill = paintutil.Color(p.Theme(), trayFill)
						if topAlpha > 0 {
							topBox := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: fadeH}
							p.FillGradient(topBox, ui.LinearGradient{
								From:  trayFill.Alpha(topAlpha),
								To:    s.Transparent,
								Angle: 180,
								Oklab: true,
							}, 0)
						}
						if bottomAlpha > 0 {
							botBox := ui.Rect{X: r.X, Y: r.Y + r.H - fadeH, W: r.W, H: fadeH}
							p.FillGradient(botBox, ui.LinearGradient{
								From:  trayFill.Alpha(bottomAlpha),
								To:    s.Transparent,
								Angle: 0,
								Oklab: true,
							}, 0)
						}
					})
				}
				return
			}
			buildStack()
		})
	})

	// Central reactive watch synchronizing items/groups, selection, layout width,
	// availability, and host-driven FLIP transitions.
	var (
		pendingSnap listSnapshot
		hasPending  bool
		syncGen     uint64
	)
	readers.WatchUint64(func() uint64 {
		_ = st.rev.Get()
		pendingSnap = ctrl.buildSource(st)
		hasPending = true
		_ = prop.ReadText(o.SelectedID)
		_ = baseReduced.Get()
		_ = ctrl.effDis.Get()
		_ = ctrl.rootInView.Get()
		_ = ctrl.rootSize.Get()
		_ = ctrl.winHidden.Get()
		_ = ctrl.winActive.Get()
		_ = ctrl.winSize.Get()
		_ = ctrl.ordHoldRevSig.Get()
		syncGen++
		return syncGen
	}, func(_, _ uint64) {
		if !hasPending {
			return
		}
		snap := pendingSnap
		pendingSnap = listSnapshot{}
		hasPending = false
		ctrl.refreshSnapshotWith(false, &snap)
	})

	// Record resting order once layout commits row bounds so subsequent host
	// permutations can compute exact FLIP residuals.
	var (
		lastRootSz ui.Size
		lastWinSz  ui.Size
		sizeGen    uint64
		sizeReady  bool
	)
	readers.WatchUint64(func() uint64 {
		rs := ctrl.rootSize.Get()
		ws := ctrl.winSize.Get()
		if !sizeReady || rs != lastRootSz || ws != lastWinSz {
			lastRootSz, lastWinSz = rs, ws
			sizeGen++
		}
		return sizeGen
	}, func(_, _ uint64) {
		sizeReady = true
		if !ctrl.alive {
			return
		}
		ctrl.recordIdleIfReady()
		ctrl.consumePendingFocusAndReveal()
	})

	ui.OnCleanup(func() {
		ctrl.alive = false
		ctrl.clearPendingDelivery()
		ctrl.stopAutoScroll()
		ctrl.stopDropGlowTimer()
		ctrl.stopSettleLoop()
		ctrl.stopRevealLoop()
		ctrl.ptr.reset()
		ctrl.rootEl = ui.Element{}
		ctrl.disProbe = ui.Element{}
		ctrl.listEl = ui.Element{}
		ctrl.scrollEl = ui.Element{}
		ctrl.deliveryProbes = [2]ui.Element{}
		clear(ctrl.rows)
		clear(ctrl.rowViewByKey)
		clear(ctrl.rowSlots)
		st.onCancel = nil
		st.retire()
	})

	return root
}

func (ctrl *listController) hookStateCancel(st *State) {
	if st == nil {
		return
	}
	st.onCancel = func() {
		if !ctrl.alive {
			return
		}
		ctrl.clearPendingDelivery()
		ctrl.stopAutoScroll()
		ctrl.stopDropGlowTimer()
		ctrl.stopSettleLoop()
		ctrl.stopRevealLoop()
		if ctrl.ptr.active {
			ctrl.ptr.canceled = true
		}
		ctrl.clearDragVisualAndPoses(false)
		ctrl.syncVisualState()
	}
}

func (ctrl *listController) activeScrollTarget() *ui.ScrollState {
	if ctrl.bounded {
		if ctrl.curState != nil {
			return ctrl.curState.ensureScroll()
		}
	}
	return ctrl.opts.Scroll
}

func (ctrl *listController) effectiveInView() bool {
	if !ctrl.seenInView {
		return true
	}
	return ctrl.rootInView.Peek() || ctrl.inViewOverride
}

func (ctrl *listController) canAnimateNow() bool {
	if !ctrl.alive || ctrl.curReduced || ctrl.curDisabled {
		return false
	}
	if ctrl.winHidden.Peek() || !ctrl.winActive.Peek() {
		return false
	}
	if !ctrl.effectiveInView() {
		return false
	}
	return true
}

func (ctrl *listController) checkAvailableBase() bool {
	if !ctrl.alive || !ctrl.rootEl.Valid() {
		return false
	}
	if isHostDisabledSync(ctrl.rootEl, ctrl.disProbe, ctrl.effDis) || ctrl.winHidden.Peek() {
		return false
	}
	if !ctrl.effectiveInView() {
		return false
	}
	return true
}

// checkAvailableSync synchronously verifies enablement, window visibility, and
// clipped/offscreen bounds without moving keyboard focus.
func (ctrl *listController) checkAvailableSync() bool {
	ui.Flush()
	if !ctrl.checkAvailableBase() {
		return false
	}
	if ctrl.seenInView {
		rb := ctrl.rootEl.Bounds()
		ws := ctrl.winSize.Peek()
		if rb.W > 0 && rb.H > 0 && (rb.X+rb.W <= 0 || rb.Y+rb.H <= 0 || rb.X >= ws.Width || rb.Y >= ws.Height) {
			return false
		}
	}
	return true
}

func (ctrl *listController) refreshSnapshot(fromDelivery bool) {
	ctrl.refreshSnapshotWith(fromDelivery, nil)
}

func (ctrl *listController) refreshSnapshotWith(fromDelivery bool, prebuilt *listSnapshot) {
	if !ctrl.alive || ctrl.refreshing {
		return
	}
	ctrl.refreshing = true
	defer func() { ctrl.refreshing = false }()

	st := ctrl.curState
	rawInView := ctrl.rootInView.Peek()
	if rawInView != ctrl.lastRawInView {
		ctrl.lastRawInView = rawInView
		ctrl.inViewOverride = false
	}
	if rawInView {
		ctrl.seenInView = true
	}
	inView := rawInView || ctrl.inViewOverride
	winHidden := ctrl.winHidden.Peek()
	ctrl.curDisabled = isHostDisabledSync(ctrl.rootEl, ctrl.disProbe, ctrl.effDis)
	ctrl.available = !ctrl.curDisabled && !winHidden && (!ctrl.seenInView || inView)
	ctrl.curReduced = ctrl.baseReduced.Peek() || !ctrl.available
	ctrl.curSelectedID = readers.PeekText(ctrl.opts.SelectedID)

	// Update unscaled container narrow-layout hysteresis.
	rootW := ctrl.rootSize.Peek().Width
	if rootW <= 0 && ctrl.rootEl.Valid() {
		rootW = ctrl.rootEl.LayoutBounds().W
	}
	narrow, _ := ctrl.narrowGuard.Update(rootW, ctrl.winSize.Peek().Width)
	ctrl.curNarrow = narrow

	var snap listSnapshot
	if prebuilt != nil {
		snap = *prebuilt
	} else {
		readers.Untrack(func() { snap = ctrl.buildSource(st) })
	}
	ctrl.onToggleCollapse = snap.config.onToggleCollapse
	ctrl.idsValid = st.syncItems(snap.items) && (!ctrl.grouped || snap.validGroupIDs)
	ctrl.canReorder = ctrl.available && snap.onReorder != nil && len(snap.items) > 1 && ctrl.idsValid && snap.config.prepareMovable(st, snap.items)
	ctrl.snap = snap

	ctrl.reconcileRowSlots(snap)
	_ = fromDelivery

	// Cancel in-flight gestures when unavailable or host mutated item/group IDs mid-drag.
	if st.drag.PressID != "" && !st.drag.Canceled {
		scrollTarget := ctrl.activeScrollTarget()
		scrollChanged := st.pressScroll != scrollTarget
		curIdx := reordercore.ItemIndexByID(itemSlice(snap.items), st.drag.PressID)
		itemLocked := curIdx < 0 || snap.items[curIdx].Disabled || !snap.config.movableAt(curIdx)
		snapshotChanged := !slices.Equal(st.drag.StartSnapshot, snap.config.gestureIDs(st))
		if !ctrl.available || !ctrl.canReorder || scrollChanged || itemLocked || snapshotChanged {
			ctrl.cancelPointerGesture(false)
		}
	}

	if !ctrl.available || !ctrl.idsValid {
		ctrl.clearPendingDelivery()
		st.drag.Commit = nil
		st.focus.KeyboardFocusID = ""
		st.identity.ClearIdleGeometry()
		ctrl.stopDropGlowTimer()
		ctrl.stopSettleLoop()
		ctrl.stopRevealLoop()
		if ctrl.curDisabled || ctrl.curReduced {
			st.drag.ClearSettles()
			ctrl.clearDragVisualAndPoses(true)
		}
	}

	if !ctrl.winActive.Peek() {
		ctrl.stopAutoScroll()
	}

	// If ReduceMotion / window-inactive toggled mid-flight, stop timers and snap poses.
	if !ctrl.canAnimateNow() && !st.drag.Dragging() {
		ctrl.stopDropGlowTimer()
		ctrl.stopSettleLoop()
		st.drag.ClearSettles()
		st.drag.DropGlowID = ""
		ctrl.snapAllPosesToZero()
	}

	// Empty state resets drag, focus, reveal, and idle geometry.
	empty := len(snap.items) == 0
	if empty {
		ctrl.clearPendingDelivery()
		st.drag.ResetAll()
		st.pressScroll = nil
		st.identity.ClearIdleGeometry()
		st.focus.KeyboardFocusID = ""
		st.focus.RevealID = ""
		ctrl.ptr.reset()
		ctrl.stopAutoScroll()
		ctrl.stopDropGlowTimer()
		ctrl.stopSettleLoop()
		ctrl.stopRevealLoop()
		ctrl.rowKeys = nil
		if ctrl.isEmptySig.Peek() != true {
			ctrl.isEmptySig.Set(true)
		}
		if len(ctrl.rowKeysSig.Peek()) != 0 {
			ctrl.rowKeysSig.Set(nil)
		}
		ctrl.syncVisualState()
		return
	}
	if ctrl.isEmptySig.Peek() != false {
		ctrl.isEmptySig.Set(false)
	}

	// Reconcile delivered commits BEFORE computing new row keys / FLIP so
	// SettleCommitRows captures the prior visual positions cleanly.
	if ctrl.available && ctrl.idsValid && st.drag.Commit != nil && st.drag.Commit.Phase == reordercore.PhaseDelivered {
		ctrl.reconcileAfterDelivery()
	} else if st.drag.PressID == "" && st.drag.Commit == nil {
		// Host-driven permutation FLIP when idle (including read-only lists).
		ctrl.detectHostPermutationFLIP()
	}

	ctrl.buildAndPushRowStates()
	ctrl.recordIdleIfReady()
	ctrl.consumePendingFocusAndReveal()
}

func (ctrl *listController) reconcileRowSlots(snap listSnapshot) {
	if ctrl.slotsInitialized && snap.sourceGen == ctrl.lastSrcGen {
		return
	}
	ctrl.slotsInitialized = true
	ctrl.lastSrcGen = snap.sourceGen
	if len(snap.items) == 0 {
		clear(ctrl.rowSlots)
		return
	}
	seen := make(map[string]struct{}, len(snap.items))
	for i, it := range snap.items {
		k := ctrl.rowKeyAt(i)
		seen[k] = struct{}{}
		hasLead := it.Leading != nil
		hasBody := it.Body != nil
		hasTrail := it.Trailing != nil
		hasAct := it.Actions != nil
		hasHdrAct := snap.config.grouped && i < len(snap.config.headers) && snap.config.headers[i] != nil && snap.config.headers[i].headerActions != nil
		prev, ok := ctrl.rowSlots[k]
		if !ok {
			ctrl.rowSlots[k] = rowSlotState{
				revision:  it.Revision,
				hasLead:   hasLead,
				leadVer:   1,
				hasBody:   hasBody,
				bodyVer:   1,
				hasTrail:  hasTrail,
				trailVer:  1,
				hasAct:    hasAct,
				actVer:    1,
				hasHdrAct: hasHdrAct,
				hdrActVer: 1,
			}
			continue
		}
		preserve := it.Revision != 0 && prev.revision == it.Revision
		prev.revision = it.Revision
		if hasLead != prev.hasLead || (hasLead && !preserve) {
			prev.hasLead = hasLead
			prev.leadVer++
		}
		if hasBody != prev.hasBody || (hasBody && !preserve) {
			prev.hasBody = hasBody
			prev.bodyVer++
		}
		if hasTrail != prev.hasTrail || (hasTrail && !preserve) {
			prev.hasTrail = hasTrail
			prev.trailVer++
		}
		if hasAct != prev.hasAct || (hasAct && !preserve) {
			prev.hasAct = hasAct
			prev.actVer++
		}
		if hasHdrAct != prev.hasHdrAct || (hasHdrAct && !preserve) {
			prev.hasHdrAct = hasHdrAct
			prev.hdrActVer++
		}
		ctrl.rowSlots[k] = prev
	}
	for k := range ctrl.rowSlots {
		if _, ok := seen[k]; !ok {
			delete(ctrl.rowSlots, k)
		}
	}
}

func (ctrl *listController) rowKeyAt(i int) string {
	snap := ctrl.snap
	if snap.config.grouped && i < len(snap.config.headers) && snap.config.headers[i] != nil {
		if ctrl.idsValid {
			return "group:" + reordercore.SanitizeRowKey(snap.config.headers[i].id)
		}
		return "group-idx:" + strconv.Itoa(i)
	}
	if ctrl.idsValid {
		if snap.config.grouped {
			return "item:" + reordercore.SanitizeRowKey(snap.items[i].ID)
		}
		return reordercore.SanitizeRowKey(snap.items[i].ID)
	}
	return "idx:" + strconv.Itoa(i)
}

func (ctrl *listController) buildAndPushRowStates() {
	st := ctrl.curState
	snap := ctrl.snap
	items := snap.items
	n := len(items)

	visActive, visFrom, visTo := st.drag.PreviewVisualOrder(n)
	sourceGroupID, targetGroupID, disallowedGroupID := "", "", ""
	if snap.config.grouped && snap.config.layout != nil {
		sourceGroupID, targetGroupID, disallowedGroupID = snap.config.layout.ActiveGroupHighlights(
			visActive, visFrom, visTo, st.drag.DisallowedTarget, st.drag.DisallowedSlot,
		)
	}

	pressIdx := -1
	if st.drag.PressID != "" && !st.drag.Canceled && !st.drag.Lifted {
		pressIdx = reordercore.ItemIndexByID(itemSlice(items), st.drag.PressID)
	}
	dropGlowIdx := -1
	if st.drag.DropGlowID != "" && !ctrl.curReduced {
		dropGlowIdx = reordercore.ItemIndexByID(itemSlice(items), st.drag.DropGlowID)
	}

	keys := make([]string, n)
	clear(ctrl.rowViewByKey)
	for i := range n {
		k := ctrl.rowKeyAt(i)
		keys[i] = k
		it := items[i]
		var hdr groupHeaderMeta
		isHdr := snap.config.grouped && i < len(snap.config.headers) && snap.config.headers[i] != nil
		if isHdr {
			hdr = *snap.config.headers[i]
		}
		prevIsHdr := i > 0 && snap.config.grouped && i-1 < len(snap.config.headers) && snap.config.headers[i-1] != nil

		ordPos := reordercore.PreviewOrdinal(i, visActive, visFrom, visTo)
		if snap.config.ordinal != nil {
			ordPos = snap.config.ordinal(i)
		}
		displayOrd := st.drag.DisplayOrdinal(it.ID, ordPos, ctrl.curReduced, visActive)

		handlePos, handleTotal := ordPos, n
		if snap.config.position != nil {
			handlePos, handleTotal = snap.config.position(i)
		}
		groupTitle := ""
		if snap.config.grouped && snap.config.groupTitle != nil {
			groupTitle = snap.config.groupTitle(i)
		}

		isLifted := visActive && i == visFrom
		isPressed := !visActive && i == pressIdx
		isDisallowed := isLifted && st.drag.DisallowedTarget
		isDropGlow := !visActive && i == dropGlowIdx
		zIndex := 0
		if isLifted {
			zIndex = 20
		} else if isPressed {
			zIndex = 10
		} else if sp, ok := st.drag.Settles[it.ID]; ok && sp.Primary {
			zIndex = 8
		}

		slotSt := ctrl.rowSlots[k]
		rvs := rowViewState{
			index:               i,
			total:               n,
			item:                it,
			isHeader:            isHdr,
			header:              hdr,
			prevIsHeader:        prevIsHdr,
			ordPos:              ordPos,
			displayOrd:          displayOrd,
			handlePos:           handlePos,
			handleTotal:         handleTotal,
			groupTitle:          groupTitle,
			rowReorderable:      !isHdr && ctrl.canReorder && !it.Disabled && snap.config.movableAt(i),
			pinnedRow:           !isHdr && it.Disabled && !ctrl.curDisabled,
			selectedRow:         !isHdr && ctrl.curSelectedID != "" && it.ID == ctrl.curSelectedID,
			disabled:            ctrl.curDisabled,
			available:           ctrl.available,
			reduced:             ctrl.curReduced,
			narrow:              ctrl.curNarrow,
			visActive:           visActive,
			visFrom:             visFrom,
			visTo:               visTo,
			isLifted:            isLifted,
			isPressed:           isPressed,
			isDisallowed:        isDisallowed,
			isDropGlow:          isDropGlow,
			zIndex:              zIndex,
			keyboardFocusActive: !isHdr && st.focus.KeyboardFocusID != "" && st.focus.KeyboardFocusID == it.ID,
			isTargetGroup:       isHdr && targetGroupID != "" && targetGroupID == hdr.id && targetGroupID != sourceGroupID,
			isDisallowedGroup:   isHdr && disallowedGroupID != "" && disallowedGroupID == hdr.id,
			hasLead:             it.Leading != nil,
			leadVer:             slotSt.leadVer,
			hasBody:             it.Body != nil,
			bodyVer:             slotSt.bodyVer,
			hasTrail:            it.Trailing != nil,
			trailVer:            slotSt.trailVer,
			hasAct:              it.Actions != nil,
			actVer:              slotSt.actVer,
			hasHdrAct:           hdr.headerActions != nil,
			hdrActVer:           slotSt.hdrActVer,
		}
		ctrl.rowViewByKey[k] = rvs
		if rec := ctrl.rows[k]; rec != nil {
			rec.set(rvs)
		}
	}

	ctrl.rowKeys = keys
	ctrl.rowKeysSig.Set(keys)
	ctrl.syncEscapeActive()
}

func (ctrl *listController) syncVisualState() {
	if !ctrl.alive {
		return
	}
	ctrl.buildAndPushRowStates()
}

func (ctrl *listController) syncEscapeActive() {
	c := ctrl.ctx()
	st := ctrl.curState
	dragActive := ctrl.available && ctrl.ptr.active && !ctrl.ptr.canceled && st != nil && st.drag.PressID != "" && !st.drag.Canceled
	if ctrl.dragWatchActiveSig.Peek() != dragActive {
		ctrl.dragWatchActiveSig.Set(dragActive)
	}
	wantEsc := dragActive && c != nil && !c.FocusTakesText()
	if ctrl.dragEscapeActiveSig.Peek() != wantEsc {
		ctrl.dragEscapeActiveSig.Set(wantEsc)
	}
}

func (ctrl *listController) initialRowViewState(key string) rowViewState {
	if rvs, ok := ctrl.rowViewByKey[key]; ok {
		return rvs
	}
	return rowViewState{
		disabled:  ctrl.curDisabled,
		available: ctrl.available,
		reduced:   ctrl.curReduced,
		narrow:    ctrl.curNarrow,
	}
}

func (ctrl *listController) rowAt(i int) *rowRecord {
	if i < 0 || i >= len(ctrl.snap.items) {
		return nil
	}
	return ctrl.rows[ctrl.rowKeyAt(i)]
}

func (ctrl *listController) repaintAllRows() {
	for _, rec := range ctrl.rows {
		if rec != nil {
			if rec.rowEl.Valid() {
				rec.rowEl.Repaint()
			}
			if rec.gripEl.Valid() {
				rec.gripEl.Repaint()
			}
		}
	}
}

func (ctrl *listController) recordIdleIfReady() {
	st := ctrl.curState
	if st == nil || !ctrl.available || !ctrl.idsValid || st.drag.PressID != "" || st.drag.Commit != nil {
		return
	}
	if !ctrl.listEl.Valid() || len(ctrl.rowKeys) != len(ctrl.snap.items) {
		return
	}
	st.recordIdleOrder(ctrl.listLocalBounds(), len(ctrl.snap.items), func(i int) reordercore.Rect {
		return ctrl.rowLocalBounds(i)
	})
}

func (ctrl *listController) consumePendingFocusAndReveal() {
	c := ctrl.ctx()
	st := ctrl.curState
	if c == nil || st == nil || len(ctrl.snap.items) == 0 {
		return
	}
	justFocusedID := ""
	if st.focus.PendingFocusID != "" {
		idx := reordercore.ItemIndexByID(itemSlice(ctrl.snap.items), st.focus.PendingFocusID)
		if rec := ctrl.rowAt(idx); rec != nil && rec.gripEl.Valid() {
			movableAt := func(i int) bool { return ctrl.snap.config.movableAt(i) }
			if focusID, ok := reordercore.ConsumePendingFocus(&st.focus, itemSlice(ctrl.snap.items), ctrl.canReorder, movableAt); ok {
				justFocusedID = focusID
				rec.gripEl.Focus(ui.FocusOptions{PreventScroll: true})
				// If the grip was just enabled or freshly mounted, retry once on
				// the post-flush pass if focus didn't land immediately.
				if !ui.Untrack(rec.gripEl.Focused) {
					c.Post(func() {
						if !ctrl.alive {
							return
						}
						if rec.gripEl.Valid() {
							rec.gripEl.Focus(ui.FocusOptions{PreventScroll: true})
						}
					})
				}
			}
		}
	}

	keyboardCommitID := ""
	if p := st.drag.Commit; p != nil && p.Keyboard {
		keyboardCommitID = p.Move.ID
	}
	st.focus.ReconcileKeyboardFocus(ctrl.available, ctrl.idsValid, ctrl.canReorder, justFocusedID, keyboardCommitID, func(id string) bool {
		idx := reordercore.ItemIndexByID(itemSlice(ctrl.snap.items), id)
		if rec := ctrl.rowAt(idx); rec != nil && rec.gripEl.Valid() {
			return ui.Untrack(rec.gripEl.Focused)
		}
		return false
	})

	scrollTarget := ctrl.activeScrollTarget()
	if st.focus.RevealID != "" {
		idx := reordercore.ItemIndexByID(itemSlice(ctrl.snap.items), st.focus.RevealID)
		if scrollTarget != nil && idx >= 0 {
			rec := ctrl.rowAt(idx)
			if rec == nil || !rec.rowEl.Valid() {
				// Row is still mounting via ui.For; mountRow will re-invoke.
				return
			}
		}
		if rIdx, ok := reordercore.ConsumeReveal(&st.focus, itemSlice(ctrl.snap.items), scrollTarget != nil); ok {
			if rec := ctrl.rowAt(rIdx); rec != nil && rec.rowEl.Valid() {
				ctrl.revealRow(rec, scrollTarget)
			}
		}
	}
}

func (ctrl *listController) revealRow(rec *rowRecord, scrollTarget *ui.ScrollState) {
	if rec == nil || !rec.rowEl.Valid() || scrollTarget == nil {
		return
	}
	ctrl.stopRevealLoop()
	hasPose := rec.poseY != nil && (rec.poseY.Peek() != 0 || !ui.Untrack(rec.poseY.Settled))
	if !hasPose || !ctrl.scrollEl.Valid() {
		options := ui.ScrollIntoViewOptions{}
		if !ctrl.curReduced && ctrl.canAnimateNow() {
			options.Animation = &settleSpring
		}
		rec.rowEl.ScrollIntoView(options)
		return
	}
	// When a row has an active FLIP pose, ScrollIntoView inspects posed
	// shownBox rather than destination layout bounds. Wait one layout pass so
	// rec.rowEl.LayoutBounds() reflects the settled destination slot, then
	// scroll the container directly to reveal that destination slot.
	ctrl.pendingRevealRec = rec
	ctrl.pendingRevealScroll = scrollTarget
	ctrl.revealWaited = false
	if ctrl.revealLoop != nil {
		ctrl.revealLoop.Start()
	}
}

func (ctrl *listController) stepRevealLoop(_ ui.Frame) bool {
	rec := ctrl.pendingRevealRec
	scrollTarget := ctrl.pendingRevealScroll
	if !ctrl.alive || rec == nil || scrollTarget == nil || !rec.rowEl.Valid() || !ctrl.scrollEl.Valid() {
		ctrl.clearRevealPending()
		return false
	}
	if !ctrl.revealWaited {
		ctrl.revealWaited = true
		return true
	}
	ctrl.clearRevealPending()
	rowRect := rec.rowEl.LayoutBounds()
	viewRect := ctrl.scrollEl.LayoutBounds()
	if rowRect.H <= 0 || viewRect.H <= 0 {
		return false
	}
	var dy float32
	if rowRect.Y < viewRect.Y {
		dy = rowRect.Y - viewRect.Y
	} else if rowRect.Y+rowRect.H > viewRect.Y+viewRect.H {
		dy = min(rowRect.Y+rowRect.H-(viewRect.Y+viewRect.H), rowRect.Y-viewRect.Y)
	}
	if dy == 0 {
		return false
	}
	curX := ui.Untrack(scrollTarget.X)
	curY := ui.Untrack(scrollTarget.Y)
	maxY := ui.Untrack(scrollTarget.MaxY)
	targetY := min(max(curY+dy, 0), maxY)
	if !ctrl.curReduced && ctrl.canAnimateNow() {
		scrollTarget.ScrollTo(curX, targetY, settleSpring)
	} else {
		scrollTarget.ScrollTo(curX, targetY)
	}
	return false
}

func (ctrl *listController) clearRevealPending() {
	ctrl.pendingRevealRec = nil
	ctrl.pendingRevealScroll = nil
	ctrl.revealWaited = false
}

func (ctrl *listController) stopRevealLoop() {
	ctrl.clearRevealPending()
	if ctrl.revealLoop != nil {
		ctrl.revealLoop.Stop()
	}
}
