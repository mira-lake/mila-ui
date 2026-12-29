package reorderlist

import (
	"slices"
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
	// HandleHeader adds a dedicated drag area above the row contents.
	// Body, Detail, Trailing and Actions remain independent of pointer dragging.
	HandleHeader
)

func (h DragHandle) usesSurface() bool { return h == HandleRow || h == HandleHeader }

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
	// ID is the nonempty, unique, stable identity for this entry across reorders and edits.
	ID string
	// Revision optionally versions custom slot closures; unchanged non-zero values preserve mounted slot subtrees.
	Revision uint64
	// Title is the primary row label and accessible handle description.
	Title string
	// Detail is optional secondary copy displayed below Title in non-compact rows.
	Detail string
	// Icon optionally renders a leading glyph when Leading is nil.
	Icon *ui.SVG
	// Disabled prevents dragging or keyboard-moving this entry while keeping text selectable.
	Disabled bool
	// Leading builds custom leading content synchronously in the current scope.
	Leading func()
	// Body replaces the default Title/Detail stack with custom content built synchronously.
	Body func()
	// Trailing builds custom trailing metadata synchronously in the current scope.
	Trailing func()
	// Actions builds independent row-level action controls synchronously in the current scope.
	Actions func()
}

// Options configures a reorderable priority list. Host state owns the
// authoritative order, selection and persistence. During a drag, the list
// previews the new slot. A drop or keyboard move calls OnReorder once after
// verifying that the list is still visible and enabled. Disabling the list via
// native Element.Disabled follows standard disabled semantics and suppresses
// selection, clicks, and reordering. When the list is enabled but lacks
// reorder conditions (OnReorder is nil, fewer than two items are supplied, or
// IDs are empty or duplicated), drag handles become non-interactive while body
// copy, selection, and row Actions remain usable.
// Configure reduced motion via theme.WithReducedMotion or motion.Adopt.
type Options struct {
	// Surface selects container and row framing (SurfaceCards, SurfaceInset,
	// or SurfaceFlush).
	Surface Surface
	// DragHandle selects grip-only (HandleGripOnly) or full non-action row
	// surface (HandleRow), or a dedicated header (HandleHeader).
	// HandleHeader uses the item's title unless Header is supplied.
	DragHandle DragHandle
	// Header replaces the title in the HandleHeader drag area. It follows the same
	// revision contract as Body. Keep interactive controls in Body or Actions.
	Header func(Item)
	// Compact keeps each item on one line with a 32-DIP grip and no detail.
	Compact bool
	// Label supplies an optional accessible name for the reorderable list.
	Label prop.Text
	// EmptyMessage overrides the localized placeholder shown when no items are present.
	EmptyMessage prop.Text
	// Accent optionally overrides the active drag and selection highlight color.
	Accent s.Color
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
	// initiating a reorder drag. In HandleHeader mode only the header selects.
	OnSelect func(id string)
	// CanMove optionally validates whether a candidate Move is permitted during
	// drag preview and keyboard navigation. Returning false blocks landing on
	// that slot without mutating host state. Keep it lightweight and side-effect free.
	CanMove func(Move) bool
	// OnReorder fires once on a valid drop or keyboard move with the requested Move.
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
// HandleHeader limits surface dragging and selection to the title or Header.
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

	return renderList(state, o, buildSource, false, o.OnReorder != nil)
}

// listConfig keeps grouped row structure and policy out of the public value API.
type listConfig struct {
	grouped          bool
	layout           *reordercore.GroupLayout
	allowMove        func(int, int) bool
	normalizeTarget  func(slots []reordercore.RowSlot, from, rawSlot int, dragTop float32) int
	matchSnapshot    func([]string) bool
	position         func(i int, preview bool, from, to int) (int, int)
	ordinal          func(i int, preview bool, from, to int) int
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
// When CanMove is provided, worst-case preparation tests up to n*(n-1)
// candidate pairs when every move is disallowed, so keep CanMove lightweight.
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
	idsValid  bool
	rawID     string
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

type dragPubSnap struct {
	dragging   bool
	activeID   string
	targetIdx  int
	disallowed bool
}

type listController struct {
	cWeak             weak.Pointer[ui.Context]
	grouped           bool
	hasReorderHandler bool
	alive             bool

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
	snap                  listSnapshot
	rowKeys               []string
	rowKeysValid          bool
	lastRowKeysGen        uint64
	lastRowKeysValid      bool
	movableCached         bool
	lastMovableGen        uint64
	lastMovableAvail      bool
	lastMovableIDsValid   bool
	lastMovableHasReorder bool
	lastMovableRev        uint64
	lastMovableSelectedID string
	cachedAnyMovable      bool
	rowViewByKey          map[string]rowViewState
	rows                  map[string]*rowRecord
	idsValid              bool
	available             bool
	canReorder            bool
	curDisabled           bool
	curReduced            bool
	curNarrow             bool
	curSelectedID         string
	lastDragPub           dragPubSnap

	// Reactive signals driving structural views & shortcuts.
	rowKeysSig          *ui.Signal[[]string]
	isEmptySig          *ui.Signal[bool]
	dragEscapeActiveSig *ui.Signal[bool]
	dragWatchActiveSig  *ui.Signal[bool]

	// Per-row slot version tracking without reflect/unsafe.
	rowSlots         map[string]rowSlotState
	lastSrcGen       uint64
	lastSlotsValid   bool
	slotsInitialized bool

	// Pointer drag, landing well, and cancelable timers / loops.
	ptr                   pointerInputState
	landingWell           reordercore.LandingWell
	autoScrollCancel      func()
	dropGlowCancel        func()
	settleLoop            *ui.FrameLoop
	pendingSettles        []pendingSettle
	settleNeedOrdHold     bool
	settleStarted         bool
	revealLoop            *ui.FrameLoop
	pendingRevealRec      *rowRecord
	pendingRevealScroll   *ui.ScrollState
	pendingRevealSeq      uint64
	deliveryRevealSeq     uint64
	revealWaited          bool
	pendingFocusIsRestore bool
	pendingCommit         *reordercore.MoveCommit
	pendingCommitIdx      int
	deliverRetryQueued    bool
	refreshing            bool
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

func renderList(state *State, o Options, buildSource func(*State) listSnapshot, grouped, hasReorderHandler bool) ui.Element {
	c := ui.Current()
	st := state
	if st == nil {
		st = &State{}
	}
	st.ensureSignals()

	baseReduced := motion.Reduced()
	bounded := o.bounded()

	ctrl := &listController{
		cWeak:               weak.Make(c),
		grouped:             grouped,
		hasReorderHandler:   hasReorderHandler,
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
		lastDragPub:         dragPubSnap{targetIdx: -1},
		curReduced:          baseReduced.Peek(),
		rowKeysSig:          ui.NewSignalFunc[[]string](nil, slices.Equal).OwnedWrite(),
		isEmptySig:          ui.NewSignal(false).OwnedWrite(),
		dragEscapeActiveSig: ui.NewSignal(false).OwnedWrite(),
		dragWatchActiveSig:  ui.NewSignal(false).OwnedWrite(),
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
				ctrl.refreshSnapshot()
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
		ctrl.refreshSnapshot()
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
	ctrl.refreshSnapshot()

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
		mount.ObserveInput(list, func(ev ui.InputEvent) {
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
		// receives Escape untouched. Also monitor post-frame layout shifts so
		// container translations or row height changes reproject the active drag.
		ui.Show(ctrl.dragWatchActiveSig, func() {
			readers.WatchBool(func() bool {
				return c.KeyDown(ui.KeyEscape)
			}, func(down, prev bool) {
				if down && !prev && ctrl.alive && ctrl.ptr.active && !ctrl.ptr.canceled && c.FocusTakesText() {
					ctrl.cancelPointerGesture(false)
				}
			})
			ui.AfterFrame(func() { ctrl.checkActiveDragGeometry() })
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
			minEmptyH := reordercore.RowMinHeight
			if reordercore.FinitePositive(o.Height) {
				minEmptyH = min(minEmptyH, o.Height)
			} else if reordercore.FinitePositive(o.MaxHeight) {
				minEmptyH = min(minEmptyH, o.MaxHeight)
			}
			emptyAttrs := []s.Attr{
				s.Width(s.Fill),
				s.MinWidth(0),
				s.MinHeight(minEmptyH),
				s.Padding(14, 16),
				s.Align(s.Center),
				s.Justify(s.Center),
			}
			if reordercore.FinitePositive(o.Height) {
				emptyAttrs = append(emptyAttrs, s.Grow(1))
			}
			if o.Surface != SurfaceFlush {
				emptyAttrs = append(emptyAttrs,
					paintutil.PanelRadius(ctrl.tokens),
					paintutil.HairlineBorder(ctrl.tokens),
					paintutil.SurfaceSubtle(ctrl.tokens),
				)
			}
			buildEmptyBox := func() {
				ui.Row().Style(emptyAttrs...).Children(func() {
					ui.Text(emptyText).Style(
						paintutil.Caption(ctrl.tokens),
						s.MinWidth(0),
						s.SingleLine(false),
					)
				})
			}
			if bounded {
				wrapAttrs := []s.Attr{s.Width(s.Fill), s.MinWidth(0)}
				if reordercore.FinitePositive(o.Height) {
					wrapAttrs = append(wrapAttrs, s.Height(o.Height))
				} else if reordercore.FinitePositive(o.MaxHeight) {
					wrapAttrs = append(wrapAttrs, s.MaxHeight(o.MaxHeight))
				}
				ui.ScrollView().
					Style(wrapAttrs...).
					Role(ui.RoleList).
					Label(resolvedLabel).
					Children(func() {
						colAttrs := []s.Attr{s.Width(s.Fill), s.MinWidth(0)}
						if reordercore.FinitePositive(o.Height) {
							colAttrs = append(colAttrs, s.MinHeight(o.Height))
						}
						ui.Column().Style(colAttrs...).Children(buildEmptyBox)
					})
				return
			}
			ui.Column().
				Style(s.Width(s.Fill), s.MinWidth(0)).
				Role(ui.RoleList).
				Label(resolvedLabel).
				Children(buildEmptyBox)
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

	// Selection and rows can suspend independently. Neither may delay
	// cancellation when the list leaves view or the window is hidden.
	if o.SelectedID != nil {
		readers.WatchSeeded(ctrl.curSelectedID, readers.Memo(o.SelectedID).Get, func(_, _ string) {
			ctrl.refreshSnapshot()
		})
	}
	if ctrl.snap.sourceGen != 0 {
		var pendingSnap listSnapshot
		readers.WatchSeeded(ctrl.snap.sourceGen, func() uint64 {
			pendingSnap = ctrl.buildSource(st)
			return pendingSnap.sourceGen
		}, func(_, _ uint64) {
			ctrl.refreshSnapshotWith(&pendingSnap)
		})
	}
	readers.Watch(func() bool {
		_ = st.rev.Get()
		_ = baseReduced.Get()
		_ = ctrl.effDis.Get()
		_ = ctrl.rootInView.Get()
		_ = ctrl.rootSize.Get()
		_ = ctrl.winHidden.Get()
		_ = ctrl.winActive.Get()
		_ = ctrl.winSize.Get()
		return false
	}, func() { ctrl.refreshSnapshot() })

	// Record resting order once layout commits row bounds so subsequent host
	// permutations can compute exact FLIP residuals. Also re-project any active
	// drag when container or window geometry changes.
	type sizeSnap struct {
		rs ui.Size
		ws ui.Size
	}
	readers.WatchAny(func() any {
		return sizeSnap{
			rs: ctrl.rootSize.Get(),
			ws: ctrl.winSize.Get(),
		}
	}, func(_, _ any) {
		if !ctrl.alive {
			return
		}
		if st.drag.Dragging() && ctrl.ptr.active && !ctrl.ptr.canceled {
			ctrl.reprojectActiveDrag()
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
		if st.owner == ctrl {
			st.onCancel = nil
			st.owner = nil
			st.retire()
		}
	})

	return root
}
