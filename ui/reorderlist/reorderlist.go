package reorderlist

import (
	"fmt"
	"math"
	"strconv"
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
// authoritative order, selection and persistence: during pointer drag the list
// previews neighbor displacement locally and calls OnReorder once on a valid
// release at a changed slot (or immediately on a keyboard move). If OnReorder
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
	guard := ui.Local(root, "reorderlist-layout", func() layoutMemory { return layoutMemory{} })
	pool := handlepool.For(c)
	mount.Bind(c, root, "reorderlist-mount", state, func(s *State) {
		s.retire()
		for _, handle := range s.handles {
			pool.Put(*handle)
		}
		clear(s.handles)
	})

	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	windowHidden := c.WindowHidden()
	disabled := root.IsDisabled()
	idsValid := validUniqueIDs(items)
	state.pruneItems(pool, items)
	pool = handlepool.For(c)
	resolvePostCommitDrag(c, state, items, reduced, o, config)

	tok := theme.TokensFor(c.Theme())
	if len(items) == 0 {
		state.drag.resetAll()
		state.clearIdleGeometry()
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

	canReorder := o.OnReorder != nil && !disabled && !windowHidden && len(items) > 1 && idsValid && config.prepareMovable(items)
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
		rows := make([]ui.Element, len(items))
		grips := make([]ui.Element, len(items))
		surfaces := make([]ui.Element, len(items))
		keyDirs := make([]keyMoveDir, len(items))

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

		list := ui.Column(c).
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
				rowKey := item.ID
				if !idsValid || rowKey == "" {
					rowKey = "idx-" + strconv.Itoa(i)
				}
				c.Key(rowKey)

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
					row.Gap(8).Padding(3, 8, 3, 3).AlignItems(ui.Center)
				} else if stackAccessories {
					row.Gap(8).Padding(8, 12, 8, 8).AlignItems(ui.Start)
				} else if guard.narrow {
					row.Gap(8).Padding(7, 12, 7, 7).AlignItems(ui.Center)
				} else {
					row.Gap(10).Padding(7, 14, 7, 7).AlignItems(ui.Center)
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

				renderLeading := func() {
					if item.Leading == nil && item.Icon == nil {
						return
					}
					c.Key("leading")
					lead := ui.Row(c).Shrink(0).AlignItems(ui.Center)
					lead.Children(func() {
						if item.Leading != nil {
							item.Leading(c)
							return
						}
						iconInk := tok.Text.Secondary
						if o.Disabled {
							iconInk = tok.Disabled.Icon
						}
						if o.Compact {
							ui.Row(c).Size(20, 20).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
								ui.Icon(c, item.Icon).
									Size(15, 15).
									Shrink(0).
									TextColor(iconInk).
									AccessHidden(true)
							})
							return
						}
						chipSz := float32(32)
						chipRad := float32(8)
						if guard.narrow {
							chipSz = 28
							chipRad = 7
						}
						iconChip := ui.Row(c).
							Size(chipSz, chipSz).
							Radius(chipRad).
							AlignItems(ui.Center).
							Justify(ui.Center).
							Background(tok.Surface.Inset).
							Border(1, tok.Border.Hairline)
						iconChip.Children(func() {
							ui.Icon(c, item.Icon).
								Size(theme.IconDefault, theme.IconDefault).
								Shrink(0).
								TextColor(iconInk).
								AccessHidden(true)
						})
					})
				}

				renderCopy := func() {
					c.Key("copy")
					copyCol := ui.Column(c).Grow(1).MinWidth(0).Gap(3)
					copyCol.Children(func() {
						if item.Body != nil {
							item.Body(c)
							return
						}
						c.Key("title")
						titleColor := tok.Text.Primary
						if o.Disabled {
							titleColor = tok.Disabled.Text
						}
						titleEl := ui.Text(c, item.Title).
							FontSize(theme.FontBody).
							FontWeight(500).
							TextColor(titleColor).
							MinWidth(0).
							Hidden(item.Title == "")
						if allowTextSelect {
							titleEl.Selectable()
						}
						if o.Wrap && !o.Compact {
							titleEl.LineHeight(theme.LineHeightHeading)
						} else {
							titleEl.SingleLine().Tooltip(item.Title)
						}

						c.Key("detail")
						detailColor := tok.Text.Muted
						if o.Disabled {
							detailColor = tok.Disabled.Text
						}
						detailEl := ui.Text(c, item.Detail).
							FontSize(theme.FontCaption).
							TextColor(detailColor).
							MinWidth(0).
							Hidden(item.Detail == "" || o.Compact)
						if allowTextSelect {
							detailEl.Selectable()
						}
						if o.Wrap && !o.Compact {
							detailEl.LineHeight(theme.LineHeightCaption)
						} else {
							detailEl.SingleLine().Tooltip(item.Detail)
						}
					})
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
					ordText := formatOrdinal(ordPos)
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
						motion.NumericText(c, ordText, float64(ordPos), motion.NumericOptions{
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
					gripFill, gripInk := ui.Transparent, tok.Text.Secondary
					if tok.Mode != theme.AppearanceLight && !flatSurface {
						gripFill = tok.Surface.Inset
					}
					if !rowReorderable {
						gripInk = tok.Disabled.Icon
					} else {
						grip.Cursor(ui.CursorGrab)
						if grip.Hovered() || grip.FocusVisible() {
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
							keyDirs[i] = keyMoveUp
						case down:
							keyDirs[i] = keyMoveDown
						case home:
							keyDirs[i] = keyMoveHome
						case end:
							keyDirs[i] = keyMoveEnd
						}
					}
					grips[i] = grip
				}

				needSurface := o.DragHandle == HandleRow || o.OnSelect != nil
				attachSurfaceBehavior := func(el ui.Element) {
					surfaces[i] = el
					if disabled {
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
								renderLeading()
								renderCopy()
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
							renderLeading()
							renderCopy()
						})
					} else {
						renderLeading()
						renderCopy()
					}
					renderTrailing(true)
					renderActions()
					renderOrdinal(item.Actions != nil || item.Trailing != nil)
				})
			}

			// Commit at most one keyboard move when no pointer gesture or commit is active.
			if canReorder && state.drag.pressID == "" && state.drag.awaitCommitID == "" {
				for from, dir := range keyDirs {
					if dir == keyMoveNone {
						continue
					}
					to := resolveKeyboardTarget(from, len(items), dir, config.allowMove)
					if to < 0 || to == from {
						continue
					}
					movedID := items[from].ID
					slots := captureRowSlots(list, rows, items, topPad, gap)
					state.drag.awaitCommitID = movedID
					state.drag.awaitCommitFrom = from
					state.drag.awaitCommitTo = to
					state.drag.awaitSlots = slots
					state.drag.awaitVisualYs = captureRowVisualYs(list, rows, items)
					state.drag.awaitKeyboard = true
					state.pendingFocusID = movedID
					state.revealID = movedID
					emitMove := Move{ID: movedID, From: from, To: to}
					root.SetChanged().OnChange(func() {
						o.OnReorder(emitMove)
					})
					break
				}
			}

			detectHostPermutationFLIP(state, list, rows, items, idsValid, reduced || windowHidden, o, config)

			stepReorderDrag(c, state, root, list, rows, grips, surfaces, items, canReorder, scrollTarget, reduced || windowHidden, o, config)

			if idsValid && state.drag.pressID == "" && state.drag.awaitCommitID == "" {
				state.recordIdleOrder(list, rows, items)
			}
		})

		return list, rows
	}

	var rowEls []ui.Element
	root.Children(func() {
		if boundedScroll {
			c.Key("scroll")
			scroller := ui.Scroll(c).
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
				c.Key("list")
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
			c.Key("list")
			_, rowEls = buildStack()
		}
	})

	if state.pendingFocusID != "" {
		idx := itemIndexByID(items, state.pendingFocusID)
		if idx >= 0 && canReorder && !items[idx].Disabled && config.movableAt(idx) {
			state.handleFor(pool, state.pendingFocusID).Focus(c)
			state.pendingFocusID = ""
			// The SDK can defer focus until the grip's enabled state commits.
			c.Invalidate()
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

func renderGroupHeaderRow(
	c *ui.Context,
	tok theme.Tokens,
	selection theme.SelectionTokens,
	item Item,
	hdr *groupHeaderMeta,
	o Options,
	onToggleCollapse func(string, bool),
	targetGroupID, sourceGroupID, disallowedGroupID string,
	first bool,
) ui.Element {
	flatSurface := o.Surface == SurfaceInset || o.Surface == SurfaceFlush
	isTarget := targetGroupID != "" && targetGroupID == hdr.id && targetGroupID != sourceGroupID
	isDisallowed := disallowedGroupID != "" && disallowedGroupID == hdr.id

	wrap := ui.Column(c).FillWidth().MinWidth(0).Gap(4).TransformOrigin(.5, .5)
	padTop := float32(6)
	if !first && flatSurface {
		padTop = 10
	}
	wrap.Padding(padTop, 10, 4, 10).Radius(theme.RadiusPanel - 2)
	if isTarget {
		wrap.Background(selection.SurfaceHover)
	} else if isDisallowed {
		wrap.Background(tok.Status.Danger.Surface)
	} else if flatSurface && !first {
		wrap.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, tok.Border.Hairline, 0)
		})
	}

	wrap.Children(func() {
		topBar := ui.Row(c).FillWidth().MinWidth(0).MinHeight(24).Gap(6).AlignItems(ui.Center)
		topBar.Children(func() {
			if onToggleCollapse != nil {
				gid := hdr.id
				nextCollapsed := !hdr.collapsed
				toggleLabel := i18n.Text(c, "reorderListGroupCollapse", map[string]any{"title": hdr.title})
				if hdr.collapsed {
					toggleLabel = i18n.Text(c, "reorderListGroupExpand", map[string]any{"title": hdr.title})
				}
				c.Key("collapse")
				btn := ui.ButtonBase(c).Size(20, 20).Shrink(0).Radius(4).
					AlignItems(ui.Center).Justify(ui.Center).
					Label(toggleLabel).Expanded(!hdr.collapsed).
					Cursor(ui.CursorPointer).TextColor(tok.Text.Muted)
				if btn.Hovered() || btn.FocusVisible() {
					btn.Background(tok.Action.GhostHover).TextColor(tok.Text.Primary)
				}
				tok.ConfigureFocusRing(btn, false).OnClick(func() {
					onToggleCollapse(gid, nextCollapsed)
				})
				btn.Children(func() {
					glyph := icons.ChevronDown()
					if hdr.collapsed {
						glyph = icons.ChevronRight()
						if c.Direction() == ui.RightToLeft {
							glyph = icons.ChevronLeft()
						}
					}
					ui.Icon(c, glyph).Size(12, 12).AccessHidden(true)
				})
			}

			if hdr.icon != nil {
				icColor := tok.Text.Muted
				if isTarget {
					icColor = selection.Mark
				}
				ui.Icon(c, hdr.icon).Size(13, 13).Shrink(0).TextColor(icColor).AccessHidden(true)
			}

			headingTitleColor := tok.Text.Muted
			if isTarget {
				headingTitleColor = selection.Text
			} else if isDisallowed {
				headingTitleColor = tok.Status.Danger.Text
			}

			c.Key("heading")
			headingRow := ui.Row(c).Grow(1).MinWidth(0).Gap(6).AlignItems(ui.Center).
				Role(ui.RoleHeading).Label(item.Title)
			if hdr.rejectIncoming {
				headingRow.Description(i18n.Text(c, "reorderListGroupRejectIncoming", nil))
			}
			headingRow.Children(func() {
				ui.Text(c, hdr.title).
					FontSize(theme.FontCaption).
					FontWeight(600).
					TextColor(headingTitleColor).
					SingleLine().
					MinWidth(0).
					Tooltip(hdr.title)

				pillBg := tok.Surface.Inset
				if isTarget {
					pillBg = selection.SurfacePressed
				}
				ui.Row(c).Shrink(0).Padding(1, 6).Radius(999).Background(pillBg).AlignItems(ui.Center).Children(func() {
					ui.Text(c, strconv.Itoa(hdr.count)).
						FontSize(11).
						FontWeight(500).
						FontFeatures("tnum").
						TextColor(headingTitleColor).
						SingleLine()
				})

				if hdr.rejectIncoming {
					banColor := tok.Text.Secondary
					if isDisallowed {
						banColor = tok.Status.Danger.Mark
					}
					ui.Icon(c, icons.Ban()).
						Size(12, 12).
						Shrink(0).
						TextColor(banColor).
						Tooltip(i18n.Text(c, "reorderListGroupRejectIncoming", nil)).
						AccessHidden(true)
				}

				if hdr.description != "" {
					ui.Text(c, hdr.description).
						FontSize(11).
						TextColor(tok.Text.Muted).
						SingleLine().
						MinWidth(0).
						Tooltip(hdr.description)
				}
			})

			if hdr.headerActions != nil {
				c.Key("header-actions")
				ui.Row(c).Shrink(0).Gap(4).AlignItems(ui.Center).Children(func() {
					hdr.headerActions(c)
				})
			}
		})

		if hdr.count == 0 && !hdr.collapsed && hdr.emptyMessage != "" {
			c.Key("empty-drop-hint")
			dropBorder, dropBg, dropText := tok.Border.Subtle, tok.Surface.Inset, tok.Text.Muted
			if isTarget {
				dropBorder, dropBg, dropText = selection.Border, selection.SurfaceHover, selection.Text
			} else if isDisallowed {
				dropBorder = tok.Status.Danger.Border
			}
			ui.Row(c).FillWidth().MinWidth(0).MinHeight(38).
				Padding(8, 12).Radius(theme.RadiusPanel-2).
				Border(1, dropBorder).Background(dropBg).
				AlignItems(ui.Center).Justify(ui.Center).
				Children(func() {
					ui.Text(c, hdr.emptyMessage).
						FontSize(theme.FontCaption).
						TextColor(dropText).
						SingleLine().
						Tooltip(hdr.emptyMessage)
				})
		}
	})

	return wrap
}

func formatOrdinal(pos int) string {
	if pos < 100 {
		return fmt.Sprintf("%02d", max(1, pos))
	}
	return strconv.Itoa(pos)
}

func finitePositive(v float32) bool {
	return v > 0 && !math.IsInf(float64(v), 0) && !math.IsNaN(float64(v))
}

func reorderSelection(tok theme.Tokens, accent ui.Color) theme.SelectionTokens {
	selection := tok.Selection
	if accent.A == 0 {
		return selection
	}
	tone := theme.ToneFromSeed(accent, tok.Mode, tok.HighContrast)
	selection.Border, selection.Mark, selection.Text = tone.Border, tone.Mark, tone.Text
	selection.SurfaceHover, selection.SurfacePressed = tone.SurfaceHover, tone.SurfacePressed
	if tok.Mode != theme.AppearanceBlack {
		selection.Surface = tone.Surface
	}
	return selection
}

func styleSelectedRow(c *ui.Context, row ui.Element, selection theme.SelectionTokens, hovered, flat, outline bool) {
	fill := selection.Surface
	if hovered {
		fill = selection.SurfaceHover
	}
	row.Background(fill)
	var edge ui.Color
	if !flat {
		row.BorderColor(selection.Border)
	} else if outline {
		row.Radius(theme.RadiusControl)
		edge = selection.Border
	}
	styleRowOverlay(row, edge, theme.RadiusControl, selection.Mark, !flat || outline, c.Direction() == ui.RightToLeft)
}

func styleRowOverlay(row ui.Element, edge ui.Color, radius float32, mark ui.Color, inset, rtl bool) {
	// Paint the perimeter first so the selection mark stays visible inside
	// it. An overlay stroke leaves flat rows' layout width intact on lift.
	row.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if edge.A != 0 {
			p.Stroke(r, edge, radius, 1)
		}
		if mark.A == 0 {
			return
		}
		const width = 2
		offset := float32(0)
		if inset {
			offset = 2
		}
		x := r.X + offset
		if rtl {
			x = r.X + r.W - offset - width
		}
		p.Fill(ui.Rect{X: x, Y: r.Y + 4, W: width, H: max(4, r.H-8)}, mark, 1)
	})
}
