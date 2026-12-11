package reorderlist

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/motion"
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
// object. Disabled prevents dragging or keyboard-moving this entry while
// leaving its body text selectable; row-local Actions control their own
// disabled states independently. Body, when non-nil, replaces the default
// Title/Detail center stack while Title continues to supply accessible handle
// labels and live move announcements. Leading, Body, Trailing and Actions build
// synchronously within the current frame and must not retain Context or
// returned elements.
type Item struct {
	ID       string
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
// layout confirms that the list is still visible and enabled. If OnReorder
// is nil, Disabled is true, fewer than two items are supplied, or IDs are empty
// or duplicated, drag handles become non-interactive while body copy, selection
// and row Actions remain usable.
type Options struct {
	// Surface selects container and row framing (SurfaceCards, SurfaceInset,
	// or SurfaceFlush).
	Surface Surface
	// DragHandle selects grip-only (HandleGripOnly) or full non-action row
	// surface (HandleRow) pointer drag initiation.
	DragHandle DragHandle
	// Compact keeps each item on one line with a 32-DIP grip and no detail.
	Compact      bool
	Label        string
	EmptyMessage string
	Accent       ui.Color
	Disabled     bool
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
	SelectedID string
	// OnSelect fires when the user clicks a row's non-action body without
	// initiating a reorder drag.
	OnSelect func(id string)
	// CanMove optionally validates whether a candidate Move is permitted during
	// drag preview and keyboard navigation. Returning false blocks landing on
	// that slot without mutating host state.
	CanMove      func(Move) bool
	ReduceMotion bool
	OnReorder    func(Move)
}

// List renders a vertical stack of reorderable priority cards modeled for
// short, user-curated sequences (typically up to several dozen entries; it
// does not virtualize unbounded datasets). Pass a dedicated retained State and
// set a stable c.Key before mounting. By default only the leading grip handle
// initiates pointer or keyboard reordering so row text remains selectable;
// Options.DragHandle = HandleRow extends pointer dragging across the non-action
// row body while Trailing and Actions stay independent.
func List(c *ui.Context, state *State, items []Item, o Options) ui.Element {
	if state == nil {
		panic("reorderlist: List requires a non-nil *State")
	}
	var cfg listConfig
	if o.CanMove != nil {
		allowMove := func(from, to int) bool {
			if from < 0 || from >= len(items) || to < 0 || to >= len(items) || from == to {
				return false
			}
			return o.CanMove(Move{ID: items[from].ID, From: from, To: to})
		}
		cfg.allowMove = allowMove
		cfg.canStart = func(i int) bool { return reordercore.HasAnyAllowedSlot(i, len(items), allowMove) }
	}
	return renderList(c, state, items, o, cfg)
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

// prepareMovable evaluates host policy once per enabled row and build. Input,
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

func renderList(c *ui.Context, state *State, items []Item, o Options, config listConfig) ui.Element {
	label := o.Label
	if label == "" {
		label = i18n.Text(c, "reorderListLabel", nil)
	}

	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0).Disabled(o.Disabled)
	root.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown {
			state.focus.KeyboardFocusID = ""
		}
	})
	guard := ui.Local(root, "reorderlist-layout", func() reordercore.NarrowLayout { return reordercore.NarrowLayout{} })
	pool := handlepool.For(c)
	mount.Bind(c, root, "reorderlist-mount", state, func(s *State) {
		s.retire(pool)
	})

	available := !root.IsDisabled() && !c.WindowHidden() && root.InView()
	reduced := motion.Reduced(c, o.ReduceMotion) || !available
	idsValid := state.syncItems(pool, items)
	// Collect handles released by syncItems before binding replacement rows.
	pool = handlepool.For(c)
	canReorder := available && o.OnReorder != nil && len(items) > 1 && idsValid && config.prepareMovable(state, items)
	if available && idsValid {
		state.reconcileMove(c, root, items, o, config, canReorder, reduced)
	} else {
		state.drag.Commit = nil
		state.focus.KeyboardFocusID = ""
		state.identity.ClearIdleGeometry()
	}

	tok := theme.TokensOf(c)
	if len(items) == 0 {
		state.drag.ResetAll()
		state.pressScroll = nil
		state.identity.ClearIdleGeometry()
		state.focus.KeyboardFocusID = ""
		state.focus.RevealID = ""
		empty := o.EmptyMessage
		if empty == "" {
			empty = i18n.Text(c, "reorderListEmpty", nil)
		}
		root.Role(ui.RoleList).Label(label).Children(func() {
			c.Key("empty")
			emptyRow := ui.Row(c).FillWidth().MinWidth(0).MinHeight(reordercore.RowMinHeight).
				Padding(14, 16).
				AlignItems(ui.Center).Justify(ui.Center)
			if o.Surface != SurfaceFlush {
				emptyRow.Radius(tok.Radius.Panel).
					Border(1, tok.Border.Base).Background(tok.Surface.Subtle)
			}
			emptyRow.Children(func() {
				ui.Text(c, empty).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
			})
		})
		return root
	}

	fixedH := reordercore.FinitePositive(o.Height)
	maxH := reordercore.FinitePositive(o.MaxHeight)
	boundedScroll := fixedH || maxH
	var scrollTarget *ui.ScrollState
	if boundedScroll {
		scrollTarget = &state.scroll
	} else if o.Scroll != nil {
		scrollTarget = o.Scroll
	}

	winW, _ := c.Size()
	narrow, needLayoutFrame := guard.Update(root.LayoutBounds().W, winW)
	if needLayoutFrame {
		motion.RequestLayoutFrame(c)
	}

	selection := reorderSelection(tok, o.Accent)
	trayFill := tok.Surface.Subtle
	if o.Surface == SurfaceInset {
		trayFill = tok.Surface.Inset
	}
	rowEdge := tok.InsetBorder()
	switch o.Surface {
	case SurfaceInset:
		root.Radius(tok.Radius.Panel).Border(1, rowEdge).Background(trayFill)
	case SurfaceFlush:
		// The host section owns framing.
	default:
		root.Radius(tok.Radius.Panel).Border(1, rowEdge).Background(trayFill)
	}
	if boundedScroll {
		root.Clip()
	}

	topPad, gap := reordercore.SurfaceMetrics(surfaceKind(o.Surface))
	flatSurface := o.Surface == SurfaceInset || o.Surface == SurfaceFlush
	trayBg := theme.Composite(trayFill, tok.Surface.Canvas)
	if o.Surface == SurfaceFlush {
		trayBg = tok.Surface.Canvas
	}

	buildStack := func() (ui.Element, []ui.Element) {
		var rowScratch, gripScratch, surfaceScratch [16]ui.Element
		n := len(items)
		var rows, grips, surfaces []ui.Element
		if n <= len(rowScratch) {
			rows, grips, surfaces = rowScratch[:n], gripScratch[:n], surfaceScratch[:n]
		} else {
			rows, grips, surfaces = make([]ui.Element, n), make([]ui.Element, n), make([]ui.Element, n)
		}

		visActive, visFrom, visTo := state.drag.PreviewVisualOrder(len(items))
		minRowHeight, gSize := reordercore.RowSizing(o.Compact, narrow)

		sourceGroupID, targetGroupID, disallowedGroupID := "", "", ""
		if config.grouped {
			sourceGroupID, targetGroupID, disallowedGroupID = config.layout.ActiveGroupHighlights(
				visActive, visFrom, visTo, state.drag.DisallowedTarget, state.drag.DisallowedSlot,
			)
		}

		rb := rowBuilder{
			state:             state,
			pool:              pool,
			items:             items,
			o:                 o,
			config:            config,
			tok:               tok,
			selection:         selection,
			rowEdge:           rowEdge,
			trayBg:            trayBg,
			available:         available,
			idsValid:          idsValid,
			canReorder:        canReorder,
			reduced:           reduced,
			narrow:            narrow,
			flatSurface:       flatSurface,
			minRowHeight:      minRowHeight,
			gripSize:          gSize,
			visActive:         visActive,
			visFrom:           visFrom,
			visTo:             visTo,
			sourceGroupID:     sourceGroupID,
			targetGroupID:     targetGroupID,
			disallowedGroupID: disallowedGroupID,
			keyFrom:           -1,
		}
		if canReorder {
			rb.handleHint = i18n.Text(c, "reorderListHandleHint", nil)
		}

		// Native capture and row-local state belong to this list owner.
		list := ui.Column(c.Key("list-" + state.keyID())).
			FillWidth().
			MinWidth(0).
			Padding(topPad).
			Gap(gap).
			Role(ui.RoleList).
			Label(label)

		list.Children(func() {
			for i := range items {
				rows[i], grips[i], surfaces[i] = rb.buildRow(c, i)
			}

			// Commit at most one keyboard move when no pointer gesture or commit is active.
			if rb.keyFrom >= 0 {
				if state.focus.KeyboardFocusID != items[rb.keyFrom].ID {
					state.focus.KeyboardFocusID = items[rb.keyFrom].ID
					c.Invalidate()
				}
				var isHeader func(int) bool
				if config.grouped {
					isHeader = config.layout.IsHeader
				}
				reordercore.BeginKeyboardMove(
					&state.drag,
					itemSlice(items),
					rb.keyFrom,
					rb.keyDir,
					config.allowMove,
					config.gestureIDs(state),
					uiRectToCore(list.Bounds()),
					func(i int) reordercore.Rect { return uiRectToCore(rows[i].Bounds()) },
					topPad,
					gap,
					reduced,
					o.HideNumbers,
					isHeader,
					config.ordinal,
				)
			}

			detectHostPermutationFLIP(state, list, rows, items, idsValid, reduced, o, config)

			stepReorderDrag(c, state, root, list, rows, grips, surfaces, items, canReorder, scrollTarget, reduced, o, selection, config)
			state.observeGesture(c, root, items, config)

			if available && idsValid && state.drag.PressID == "" && state.drag.Commit == nil {
				state.recordIdleOrder(list, rows)
			}
		})

		return list, rows
	}

	var rowEls []ui.Element
	root.Children(func() {
		if boundedScroll {
			if state.scroll.Handle == (ui.Handle{}) {
				state.scroll.Handle = pool.Take()
			}
			scroller := ui.Scroll(c.Key("scroll-" + state.keyID())).
				FillWidth().
				MinWidth(0).
				TrackScroll(&state.scroll).
				ScrollbarInsets(6)
			if fixedH {
				scroller.Height(o.Height)
			} else if maxH {
				scroller.MaxHeight(o.MaxHeight)
			}
			var listEl ui.Element
			scroller.Children(func() {
				listEl, rowEls = buildStack()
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
					if topAlpha > 0 {
						topBox := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: fadeH}
						p.FillGradient(topBox, ui.LinearGradient{
							From:  trayFill.Alpha(topAlpha),
							To:    ui.Transparent,
							Angle: 180,
							Oklab: true,
						}, 0)
					}
					if bottomAlpha > 0 {
						botBox := ui.Rect{X: r.X, Y: r.Y + r.H - fadeH, W: r.W, H: fadeH}
						p.FillGradient(botBox, ui.LinearGradient{
							From:  trayFill.Alpha(bottomAlpha),
							To:    ui.Transparent,
							Angle: 0,
							Oklab: true,
						}, 0)
					}
				})
			}
		} else {
			_, rowEls = buildStack()
		}
	})

	justFocusedID := ""
	if focusID, ok := reordercore.ConsumePendingFocus(&state.focus, itemSlice(items), canReorder, config.movableAt); ok {
		justFocusedID = focusID
		state.handleFor(pool, focusID).Focus(c)
		// The SDK can defer focus until the grip's enabled state commits.
		c.Invalidate()
	}
	keyboardCommitID := ""
	if p := state.drag.Commit; p != nil && p.Keyboard {
		keyboardCommitID = p.Move.ID
	}
	state.focus.ReconcileKeyboardFocus(available, idsValid, canReorder, justFocusedID, keyboardCommitID, func(id string) bool {
		h := state.handles[id]
		return h != nil && h.Focused(c)
	})
	if idx, ok := reordercore.ConsumeReveal(&state.focus, itemSlice(items), scrollTarget != nil); ok {
		// A host transfer can change the keyed row's slot this frame.
		// Resolve its new layout before revealing it.
		options := ui.ScrollIntoViewOptions{}
		if !reduced {
			options.Animation = &settleSpring
		}
		rowEls[idx].ScrollIntoView(options)
	}

	return root
}
