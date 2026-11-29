package reorderlist

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/icons"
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
	Leading  func(*ui.Context)
	Body     func(*ui.Context)
	Trailing func(*ui.Context)
	Actions  func(*ui.Context)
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
	var cfg listConfig
	if o.CanMove != nil {
		cfg.allowMove = func(from, to int) bool {
			if from < 0 || from >= len(items) || to < 0 || to >= len(items) || from == to {
				return false
			}
			return o.CanMove(Move{ID: items[from].ID, From: from, To: to})
		}
		cfg.canStart = func(i int) bool { return hasAnyAllowedSlot(i, len(items), cfg.allowMove) }
	}
	return renderList(c, state, items, o, cfg)
}

// listConfig keeps grouped row structure and policy out of the public value API.
type listConfig struct {
	grouped          bool
	allowMove        func(int, int) bool
	normalizeTarget  func(from, rawSlot int) int
	position         func(int) (int, int)
	ordinal          func(int) int
	canStart         func(int) bool
	movable          []bool
	headers          []*groupHeaderMeta
	sourceGroups     []Group
	itemGroupTitles  []string
	fullSnapshot     []string
	groupIDAt        func(slot int, previewActive bool, from, to int) string
	onToggleCollapse func(groupID string, collapsed bool)
}

// prepareMovable evaluates host policy once per enabled row and build. Input,
// focus and grip presentation share the answer; release still rechecks the move.
func (cfg *listConfig) prepareMovable(items []Item) bool {
	if cfg.movable == nil && cfg.canStart == nil {
		return true
	}
	eligible := cfg.movable
	if eligible == nil {
		cfg.movable = make([]bool, len(items))
	}
	anyMovable := false
	for i, item := range items {
		cfg.movable[i] = !item.Disabled && (eligible == nil || eligible[i]) &&
			(cfg.canStart == nil || cfg.canStart(i))
		anyMovable = anyMovable || cfg.movable[i]
	}
	return anyMovable
}

func (cfg listConfig) movableAt(i int) bool {
	return cfg.movable == nil || cfg.movable[i]
}

func renderList(c *ui.Context, state *State, items []Item, o Options, config listConfig) ui.Element {
	if state == nil {
		panic("reorderlist: a retained State is required")
	}

	label := o.Label
	if label == "" {
		label = i18n.Text(c, "reorderListLabel", nil)
	}

	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0).Disabled(o.Disabled)
	root.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown {
			state.keyboardFocusID = ""
		}
	})
	guard := ui.Local(root, "reorderlist-layout", func() layoutMemory { return layoutMemory{} })
	pool := handlepool.For(c)
	mount.Bind(c, root, "reorderlist-mount", state, func(s *State) {
		s.retire(pool)
	})

	available := !root.IsDisabled() && !c.WindowHidden() && root.InView()
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion || !available
	idsValid := state.syncItems(pool, items)
	// Collect handles released by syncItems before binding replacement rows.
	pool = handlepool.For(c)
	canReorder := available && o.OnReorder != nil && len(items) > 1 && idsValid && config.prepareMovable(items)
	if available && idsValid {
		state.reconcileMove(c, items, o, config, canReorder, reduced)
	} else {
		state.drag.commit = nil
		state.keyboardFocusID = ""
		state.clearIdleGeometry()
	}

	tok := theme.TokensFor(c.Theme())
	if len(items) == 0 {
		state.drag.resetAll()
		state.clearIdleGeometry()
		state.keyboardFocusID = ""
		state.revealID = ""
		empty := o.EmptyMessage
		if empty == "" {
			empty = i18n.Text(c, "reorderListEmpty", nil)
		}
		root.Role(ui.RoleList).Label(label).Children(func() {
			c.Key("empty")
			emptyRow := ui.Row(c).FillWidth().MinWidth(0).MinHeight(rowMinHeight).
				Padding(14, 16).
				AlignItems(ui.Center).Justify(ui.Center)
			if o.Surface != SurfaceFlush {
				emptyRow.Radius(theme.RadiusPanel).
					Border(1, tok.Border.Base).Background(tok.Surface.Subtle)
			}
			emptyRow.Children(func() {
				ui.Text(c, empty).FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
			})
		})
		return root
	}

	fixedH := finitePositive(o.Height)
	maxH := finitePositive(o.MaxHeight)
	boundedScroll := fixedH || maxH
	var scrollTarget *ui.ScrollState
	if boundedScroll {
		scrollTarget = &state.scroll
	} else if o.Scroll != nil {
		scrollTarget = o.Scroll
	}

	const (
		narrowEnterWidth = 440
		narrowExitWidth  = 468
	)
	availW := root.LayoutBounds().W
	if availW <= 0 {
		winW, _ := c.Size()
		availW = max(float32(0), winW-32)
		if !guard.measured {
			guard.measured = true
			c.AnimationFrame()
		}
	} else {
		guard.measured = true
	}
	if availW > 0 {
		if guard.narrow {
			if availW > narrowExitWidth {
				guard.narrow = false
			}
		} else if availW < narrowEnterWidth {
			guard.narrow = true
		}
	}

	selection := reorderSelection(tok, o.Accent)
	trayFill := tok.Surface.Subtle
	if o.Surface == SurfaceInset {
		trayFill = tok.Surface.Inset
	}
	rowEdge := tok.Border.Subtle
	if tok.Mode == theme.AppearanceBlack || tok.HighContrast {
		rowEdge = tok.Border.Base
	}
	switch o.Surface {
	case SurfaceInset:
		root.Radius(theme.RadiusPanel).Border(1, rowEdge).Background(trayFill)
	case SurfaceFlush:
		// The host section owns framing.
	default:
		root.Radius(trayRadius).Border(1, rowEdge).Background(trayFill)
	}
	if boundedScroll {
		root.Clip()
	}

	topPad, gap := surfaceMetrics(o.Surface)
	flatSurface := o.Surface == SurfaceInset || o.Surface == SurfaceFlush

	buildStack := func() (ui.Element, []ui.Element) {
		var rowScratch, gripScratch, surfaceScratch [16]ui.Element
		n := len(items)
		var rows, grips, surfaces []ui.Element
		if n <= len(rowScratch) {
			rows, grips, surfaces = rowScratch[:n], gripScratch[:n], surfaceScratch[:n]
		} else {
			rows, grips, surfaces = make([]ui.Element, n), make([]ui.Element, n), make([]ui.Element, n)
		}
		keyFrom := -1
		var keyDir keyMoveDir

		visActive, visFrom, visTo := previewVisualOrder(&state.drag, len(items))
		minRowHeight := rowMinHeight
		if o.Compact {
			minRowHeight = compactRowMinHeight
		}
		gSize := gripSize
		if guard.narrow {
			gSize = narrowGripSize
		}
		if o.Compact {
			gSize = 32
		}

		sourceGroupID, targetGroupID, disallowedGroupID := "", "", ""
		if config.grouped && config.groupIDAt != nil && visActive {
			sourceGroupID = config.groupIDAt(visFrom, false, visFrom, visTo)
			if state.drag.disallowedTarget && state.drag.disallowedSlot >= 0 {
				disallowedGroupID = config.groupIDAt(state.drag.disallowedSlot, true, visFrom, state.drag.disallowedSlot)
			} else {
				targetGroupID = config.groupIDAt(visTo, true, visFrom, visTo)
			}
		}

		// Native capture and row-local state belong to this list owner.
		list := ui.Column(c.Key(state)).
			FillWidth().
			MinWidth(0).
			Padding(topPad).
			Gap(gap).
			Role(ui.RoleList).
			Label(label)

		list.Children(func() {
			for i, item := range items {
				item := item
				i := i
				if idsValid {
					c.Key(item.ID)
				} else {
					c.Key(i)
				}

				if config.grouped && config.headers[i] != nil {
					hdr := config.headers[i]
					row := renderGroupHeaderRow(c, tok, selection, item, hdr, o, config.onToggleCollapse, targetGroupID, sourceGroupID, disallowedGroupID, i == 0)
					rows[i] = row
					continue
				}

				ordPos := previewOrdinal(i, visActive, visFrom, visTo)
				if config.ordinal != nil {
					ordPos = config.ordinal(i)
				}

				rowReorderable := canReorder && !item.Disabled && config.movableAt(i)
				pinnedRow := item.Disabled && !o.Disabled
				selectedRow := o.SelectedID != "" && item.ID == o.SelectedID
				stackAccessories := !o.Compact && guard.narrow && (item.Trailing != nil || item.Actions != nil)
				allowTextSelect := o.DragHandle == HandleGripOnly && o.OnSelect == nil

				row := ui.Row(c).
					FillWidth().
					MinWidth(0).
					MinHeight(minRowHeight).
					TransformOrigin(.5, .5).
					Role(ui.RoleListItem)
				if selectedRow {
					row.Selected(true)
				}

				rowHovered := !visActive && row.Hovered()
				if flatSurface {
					row.Radius(0).Background(ui.Transparent)
					if tok.Mode == theme.AppearanceBlack {
						row.Background(tok.Surface.Canvas)
					}
					prevIsHeader := i > 0 && config.grouped && config.headers[i-1] != nil
					showTopDivider := i > 0 && !prevIsHeader && !selectedRow && (!visActive || (i != visFrom && i != visTo))
					if selectedRow {
						styleSelectedRow(c, row, selection, rowHovered && !o.Disabled, true, tok.Mode == theme.AppearanceBlack)
					} else if rowHovered && !o.Disabled {
						row.Background(tok.Surface.Hover)
					}
					if showTopDivider {
						insetX := float32(12)
						if o.Surface == SurfaceFlush {
							insetX = 0
						}
						row.DrawOver(func(p *ui.Painter, r ui.Rect) {
							if r.W <= insetX*2 {
								return
							}
							p.Fill(ui.Rect{X: r.X + insetX, Y: r.Y, W: r.W - insetX*2, H: 1}, tok.Border.Hairline, 0)
						})
					}
				} else {
					row.Radius(theme.RadiusPanel).Border(1, rowEdge).Background(tok.Surface.Raised)
					tok.Shadow.Subtle.Apply(row)
					if selectedRow {
						styleSelectedRow(c, row, selection, rowHovered && !o.Disabled, false, false)
					} else if rowHovered && !o.Disabled {
						row.BorderColor(tok.Border.Control)
					}
				}

				if o.Compact {
					row.Gap(8).Padding(3, 0).PaddingStart(3).PaddingEnd(8).AlignItems(ui.Center)
				} else if stackAccessories {
					row.Gap(8).Padding(8, 0).PaddingStart(8).PaddingEnd(12).AlignItems(ui.Start)
				} else if guard.narrow {
					row.Gap(8).Padding(7, 0).PaddingStart(7).PaddingEnd(12).AlignItems(ui.Center)
				} else {
					row.Gap(10).Padding(7, 0).PaddingStart(7).PaddingEnd(14).AlignItems(ui.Center)
				}
				if !reduced {
					row.Transition(ui.ElementTransition{
						Colors:    true,
						Animation: &ui.Animation{Duration: theme.DurationFast},
					})
				}
				rows[i] = row

				handlePosition, handleTotal := ordPos, len(items)
				if config.position != nil {
					handlePosition, handleTotal = config.position(i)
				}
				titleForLabel := item.Title
				if titleForLabel == "" {
					titleForLabel = i18n.Text(c, "reorderListUntitled", map[string]any{"position": handlePosition})
				}
				handleLabel := i18n.Text(c, "reorderListHandle", map[string]any{
					"title":    titleForLabel,
					"position": handlePosition,
					"total":    handleTotal,
				})
				handleHint := ""
				if rowReorderable {
					handleHint = i18n.Text(c, "reorderListHandleHint", nil)
				}
				if config.grouped && i < len(config.itemGroupTitles) && config.itemGroupTitles[i] != "" {
					if handleHint != "" {
						handleHint = config.itemGroupTitles[i] + " · " + handleHint
					} else {
						handleHint = config.itemGroupTitles[i]
					}
				}

				renderTrailing := func(inlineDesktop bool) {
					if item.Trailing == nil {
						return
					}
					c.Key("trailing")
					tr := ui.Row(c).Shrink(0).Gap(theme.SpaceInline).AlignItems(ui.Center)
					if inlineDesktop && item.Actions != nil {
						tr.PaddingEnd(2)
					}
					if visActive {
						tr.Opacity(.62)
					}
					tr.Children(func() {
						item.Trailing(c)
					})
				}

				renderActions := func() {
					if item.Actions == nil {
						return
					}
					c.Key("actions")
					act := ui.Row(c).Shrink(0).Gap(2).AlignItems(ui.Center)
					if visActive {
						act.Opacity(.58)
					}
					act.Children(func() {
						item.Actions(c)
					})
				}

				renderOrdinal := func(showDivider bool) {
					if o.HideNumbers {
						return
					}
					c.Key("ordinal")
					displayOrd := ordPos
					if !reduced && !visActive {
						if sp, ok := state.drag.settles[item.ID]; ok && sp.fromOrd > 0 && (sp.needBreak || !sp.seeded) {
							// Hold the pre-move ordinal while FLIP seeds the row at its
							// prior Y so digits roll on the exact frame the row begins moving.
							displayOrd = sp.fromOrd
						}
					}
					ordText := formatOrdinal(displayOrd)
					ordColor := tok.Text.Muted
					if visActive && i == visFrom {
						ordColor = selection.Text
					} else if pinnedRow {
						ordColor = tok.Text.Tertiary
					}
					ordWrap := ui.Row(c).Shrink(0).AlignItems(ui.Center).Justify(ui.End)
					if showDivider {
						ordWrap.Gap(10).MinWidth(34)
					} else {
						ordWrap.MinWidth(22)
					}
					ordWrap.Children(func() {
						if showDivider {
							c.Key("sep")
							ui.Row(c).Size(1, 14).Shrink(0).Background(tok.Border.Hairline)
						}
						c.Key("num")
						motion.NumericText(c, ordText, float64(displayOrd), motion.NumericOptions{
							Animation:    &ordinalSpring,
							ReduceMotion: reduced,
						}).
							FontSize(theme.FontCaption).
							FontWeight(500).
							TextColor(ordColor).
							Shrink(0)
					})
				}

				renderGrip := func() {
					c.Key("grip")
					grip := ui.ButtonBase(c).
						Size(gSize, gSize).
						Shrink(0).
						Radius(gripRadius).
						AlignItems(ui.Center).
						Justify(ui.Center).
						Label(handleLabel).
						Description(handleHint).
						Disabled(!rowReorderable).
						TabStop(rowReorderable).
						DimDisabled(false)
					if idsValid && item.ID != "" {
						grip.Bind(state.handleFor(pool, item.ID))
					}
					tok.ConfigureFocusRing(grip, false)
					gripKeyboardFocus := rowReorderable && (grip.FocusVisible() || (grip.Focused() && state.keyboardFocusID == item.ID))
					if rowReorderable && grip.Focused() && !grip.FocusVisible() && state.keyboardFocusID == item.ID {
						tok.ApplyFocusRingRadius(grip, gripRadius, false)
					}
					gripFill, gripInk := ui.Transparent, tok.Text.Secondary
					if tok.Mode != theme.AppearanceLight && !flatSurface {
						gripFill = tok.Surface.Inset
					}
					if !rowReorderable {
						gripInk = tok.Disabled.Icon
					} else {
						grip.Cursor(ui.CursorGrab)
						if grip.Hovered() || gripKeyboardFocus {
							gripFill = tok.Action.GhostHover
							gripInk = tok.Text.Primary
						} else if rowHovered {
							gripFill = tok.Surface.Subtle
						}
						grip.KeyShortcuts(0, ui.KeyUp).
							KeyShortcuts(0, ui.KeyDown).
							KeyShortcuts(0, ui.KeyHome).
							KeyShortcuts(0, ui.KeyEnd)
					}
					grip.Background(gripFill).TextColor(gripInk)
					if !reduced {
						grip.Transition(ui.ElementTransition{
							Colors:    true,
							Animation: &ui.Animation{Duration: 110 * time.Millisecond},
						})
					}
					grip.Children(func() {
						if pinnedRow {
							ui.Icon(c, icons.Lock()).
								Size(theme.IconSmall, theme.IconSmall).
								Shrink(0).
								AccessHidden(true)
							return
						}
						ui.Icon(c, icons.GripVertical()).
							Size(theme.IconDefault, theme.IconDefault).
							Shrink(0).
							AccessHidden(true)
					})
					if rowReorderable {
						// Register keyboard reorder shortcuts every active frame so the
						// innermost focused handle claims Up/Down/Home/End before Scroll.
						up := grip.Shortcut(0, ui.KeyUp) || grip.Shortcut(ui.Alt, ui.KeyUp)
						down := grip.Shortcut(0, ui.KeyDown) || grip.Shortcut(ui.Alt, ui.KeyDown)
						home := grip.Shortcut(0, ui.KeyHome)
						end := grip.Shortcut(0, ui.KeyEnd)
						switch {
						case up:
							keyFrom, keyDir = i, keyMoveUp
						case down:
							keyFrom, keyDir = i, keyMoveDown
						case home:
							keyFrom, keyDir = i, keyMoveHome
						case end:
							keyFrom, keyDir = i, keyMoveEnd
						}
					}
					grips[i] = grip
				}

				needSurface := o.DragHandle == HandleRow || o.OnSelect != nil
				attachSurfaceBehavior := func(el ui.Element) {
					surfaces[i] = el
					if !available {
						return
					}
					if o.DragHandle == HandleRow && rowReorderable {
						el.Cursor(ui.CursorGrab)
					} else if o.OnSelect != nil {
						el.Cursor(ui.CursorPointer)
					}
					// When HandleRow is active on a reorderable row, stepReorderDrag
					// distinguishes a sub-threshold tap (OnSelect) from a drag (>=4 DIP).
					// Otherwise, wire click selection directly on the body surface.
					if o.OnSelect != nil && !(o.DragHandle == HandleRow && rowReorderable) {
						selID := item.ID
						el.OnClick(func() {
							o.OnSelect(selID)
						})
					}
				}

				row.Children(func() {
					renderGrip()

					if stackAccessories {
						c.Key("stack")
						ui.Column(c).Grow(1).MinWidth(0).Gap(6).Children(func() {
							c.Key("primary")
							primary := ui.Row(c).FillWidth().MinWidth(0).MinHeight(gSize).Gap(8).AlignItems(ui.Center)
							if needSurface {
								attachSurfaceBehavior(primary)
							}
							primary.Children(func() {
								renderRowLeading(c, item, o, &tok, guard.narrow)
								renderRowCopy(c, item, o, &tok, allowTextSelect)
								renderOrdinal(false)
							})
							c.Key("accessories")
							ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
								renderTrailing(false)
								renderActions()
							})
						})
						return
					}

					if needSurface {
						c.Key("body-surface")
						bodyGap := float32(10)
						if o.Compact || guard.narrow {
							bodyGap = 8
						}
						surf := ui.Row(c).Grow(1).MinWidth(0).Gap(bodyGap).AlignItems(ui.Center)
						attachSurfaceBehavior(surf)
						surf.Children(func() {
							renderRowLeading(c, item, o, &tok, guard.narrow)
							renderRowCopy(c, item, o, &tok, allowTextSelect)
						})
					} else {
						renderRowLeading(c, item, o, &tok, guard.narrow)
						renderRowCopy(c, item, o, &tok, allowTextSelect)
					}
					renderTrailing(true)
					renderActions()
					renderOrdinal(item.Actions != nil || item.Trailing != nil)
				})
			}

			// Commit at most one keyboard move when no pointer gesture or commit is active.
			if keyFrom >= 0 {
				if state.keyboardFocusID != items[keyFrom].ID {
					state.keyboardFocusID = items[keyFrom].ID
					c.Invalidate()
				}
				if state.drag.pressID == "" && state.drag.commit == nil {
					to := resolveKeyboardTarget(keyFrom, len(items), keyDir, config.allowMove)
					if to >= 0 {
						slots := captureRowSlots(nil, list, rows, items, topPad, gap)
						if !reduced && !o.HideNumbers {
							recordSlotOrdinals(slots, items, config)
						}
						state.drag.commit = &moveCommit{
							move: Move{ID: items[keyFrom].ID, From: keyFrom, To: to}, snapshot: config.gestureIDs(state),
							keyboard: true, slots: slots,
						}
						if !reduced {
							state.drag.commit.visualYs = captureRowVisualYs(list, rows, items)
						}
					}
				}
			}

			detectHostPermutationFLIP(state, list, rows, items, idsValid, reduced, o, config)

			stepReorderDrag(c, state, root, list, rows, grips, surfaces, items, canReorder, scrollTarget, reduced, o, config)
			state.observeGesture(c, root, items, o, config)

			if available && idsValid && state.drag.pressID == "" && state.drag.commit == nil {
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
			scroller := ui.Scroll(c.Key(&state.scroll)).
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
					lb := listEl.Bounds()
					if r.W <= 0 || r.H <= 0 || lb.H <= r.H+1 {
						return
					}
					fadeH := min(float32(16), r.H*.14)
					if overTop := r.Y - lb.Y; overTop > 1 {
						alpha := min(float32(1), overTop/12)
						topBox := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: fadeH}
						p.FillGradient(topBox, ui.LinearGradient{
							From:  trayFill.Alpha(alpha),
							To:    ui.Transparent,
							Angle: 180,
							Oklab: true,
						}, 0)
					}
					if overBottom := (lb.Y + lb.H) - (r.Y + r.H); overBottom > 1 {
						alpha := min(float32(1), overBottom/12)
						botBox := ui.Rect{X: r.X, Y: r.Y + r.H - fadeH, W: r.W, H: fadeH}
						p.FillGradient(botBox, ui.LinearGradient{
							From:  trayFill.Alpha(alpha),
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
	if state.pendingFocusID != "" {
		idx := itemIndexByID(items, state.pendingFocusID)
		if idx >= 0 && canReorder && !items[idx].Disabled && config.movableAt(idx) {
			justFocusedID = state.pendingFocusID
			state.handleFor(pool, state.pendingFocusID).Focus(c)
			state.pendingFocusID = ""
			// The SDK can defer focus until the grip's enabled state commits.
			c.Invalidate()
		}
	}
	if state.keyboardFocusID != "" {
		if !available || !idsValid || !canReorder {
			state.keyboardFocusID = ""
		} else {
			keep := justFocusedID == state.keyboardFocusID ||
				state.pendingFocusID == state.keyboardFocusID ||
				(state.drag.commit != nil && state.drag.commit.keyboard && state.drag.commit.move.ID == state.keyboardFocusID)
			if !keep {
				if h := state.handles[state.keyboardFocusID]; h == nil || !h.Focused(c) {
					state.keyboardFocusID = ""
				}
			}
		}
	}
	if state.revealID != "" {
		idx := itemIndexByID(items, state.revealID)
		if scrollTarget != nil && idx >= 0 {
			// A host transfer can change the keyed row's slot this frame.
			// Resolve its new layout before revealing it.
			options := ui.ScrollIntoViewOptions{}
			if !reduced {
				options.Animation = &settleSpring
			}
			rowEls[idx].ScrollIntoView(options)
		}
		state.revealID = ""
	}

	return root
}

func recordSlotOrdinals(slots []rowSlot, items []Item, cfg listConfig) {
	if len(slots) != len(items) {
		return
	}
	for i := range items {
		if cfg.grouped && cfg.headers[i] != nil {
			continue
		}
		ord := i + 1
		if cfg.ordinal != nil {
			ord = cfg.ordinal(i)
		}
		slots[i].ordinal = ord
	}
}
