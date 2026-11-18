package reorderlist

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Item describes one host-owned entry in a reorderable priority list.
// ID must be nonempty, unique within items, and stable across reorders and
// copy edits so focus, motion and local child state stay with the original
// object. Disabled prevents dragging or keyboard-moving this entry while
// leaving its body text selectable; row-local Actions control their own
// disabled states independently. Leading, Trailing and Actions build
// synchronously within the current frame and must not retain Context or
// returned elements.
type Item struct {
	ID       string
	Title    string
	Detail   string
	Icon     *ui.SVG
	Disabled bool
	Leading  func(*ui.Context)
	Trailing func(*ui.Context)
	Actions  func(*ui.Context)
}

// Options configures a reorderable priority list. Host state owns the
// authoritative order and persistence: during pointer drag the list previews
// neighbor displacement locally and calls OnReorder once on a valid release at
// a changed slot (or immediately on a keyboard move). If OnReorder is nil,
// Disabled is true, fewer than two items are supplied, or IDs are empty or
// duplicated, grip handles become non-interactive while body copy and row
// Actions remain usable.
type Options struct {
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
	// vertical scrolling and bounded edge auto-scroll during grip drag.
	Height float32
	// MaxHeight caps the viewport height in DIP with native vertical scrolling
	// and bounded edge auto-scroll during grip drag when Height <= 0.
	MaxHeight    float32
	ReduceMotion bool
	OnReorder    func(Move)
}

// List renders a vertical stack of reorderable priority cards modeled for
// short, user-curated sequences (typically up to several dozen entries; it
// does not virtualize unbounded datasets). Pass a dedicated retained State and
// set a stable c.Key before mounting. Only the leading grip handle initiates
// pointer or keyboard reordering; row text remains selectable and
// Trailing/Actions slots receive normal pointer and keyboard input without
// triggering moves.
func List(c *ui.Context, state *State, items []Item, o Options) ui.Element {
	return renderList(c, state, items, o, listConfig{})
}

// listConfig keeps grouped row structure and policy out of the public value API.
type listConfig struct {
	grouped   bool
	allowMove func(int, int) bool
	position  func(int) (int, int)
	movable   func(string) bool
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
	guard := ui.Local(root, "reorderlist-mount", func() mountGuard {
		return mountGuard{state: state}
	})
	guard.state = state

	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	state.pruneItems(items)
	resolvePostCommitDrag(c, state, items, reduced, config)

	if len(items) == 0 {
		state.drag.resetAll()
		state.pendingFocusID = ""
		state.revealID = ""
		empty := o.EmptyMessage
		if empty == "" {
			empty = i18n.Text(c, "reorderListEmpty", nil)
		}
		t := c.Theme()
		edge := t.Border.Mix(t.Surface, .4)
		root.Role(ui.RoleList).Label(label).Children(func() {
			c.Key("empty")
			ui.Row(c).FillWidth().MinWidth(0).MinHeight(rowMinHeight).
				Padding(14, 16).Radius(theme.RadiusPanel).
				Border(1, edge).Background(t.Surface.Mix(t.Background, .45)).
				AlignItems(ui.Center).Justify(ui.Center).
				Children(func() {
					ui.Text(c, empty).FontSize(theme.FontCaption).TextColor(t.TextMuted)
				})
		})
		return root
	}

	idsValid := validUniqueIDs(items)
	canReorder := o.OnReorder != nil && !o.Disabled && len(items) > 1 && idsValid
	fixedH := finitePositive(o.Height)
	maxH := finitePositive(o.MaxHeight)
	boundedScroll := fixedH || maxH

	const (
		narrowEnterWidth = 440
		narrowExitWidth  = 468
	)
	availW := root.Bounds().W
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

	tRoot := c.Theme()
	trayFill := traySurfaceColor(tRoot)
	trayEdge := trayBorderColor(tRoot, trayFill)
	root.Radius(trayRadius).Border(1, trayEdge).Background(trayFill)
	if boundedScroll {
		root.Clip()
	}

	buildStack := func() (ui.Element, []ui.Element) {
		rows := make([]ui.Element, len(items))
		grips := make([]ui.Element, len(items))
		keyTargets := make([]int, len(items))
		for i := range keyTargets {
			keyTargets[i] = -1
		}

		visActive, visFrom, visTo := previewVisualOrder(&state.drag, len(items))
		t := c.Theme()
		topPad := trayPad
		minRowHeight := rowMinHeight
		if o.Compact {
			minRowHeight = 40
		}
		gSize := gripSize
		if guard.narrow {
			gSize = narrowGripSize
		}
		if o.Compact {
			gSize = 32
		}

		list := ui.Column(c).
			FillWidth().
			MinWidth(0).
			Padding(trayPad).
			Gap(rowGap).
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

				ordPos := previewOrdinal(i, visActive, visFrom, visTo)
				prevOrd := ordPos
				if idsValid && item.ID != "" {
					prevOrd = state.recordPosition(item.ID, ordPos)
				}

				rowReorderable := canReorder && !item.Disabled && (config.movable == nil || config.movable(item.ID))
				pinnedRow := item.Disabled && !o.Disabled
				stackAccessories := !o.Compact && guard.narrow && (item.Trailing != nil || item.Actions != nil)
				cardFill := cardSurfaceColor(t)
				edge := t.Border.Mix(cardFill, .48)
				shadeColor := ui.RGBA(24, 22, 16, .048)
				if t.Dark {
					edge = t.Border.Mix(cardFill, .22)
					shadeColor = ui.RGBA(0, 0, 0, .22)
				}

				row := ui.Row(c).
					FillWidth().
					MinWidth(0).
					MinHeight(minRowHeight).
					Radius(theme.RadiusPanel).
					Border(1, edge).
					Background(cardFill).
					TransformOrigin(.5, .5).
					Role(ui.RoleListItem)
				if !(config.grouped && isGroupHeader(item)) {
					row.Shadow(0, 1, 2, 0, shadeColor)
				}
				rowHovered := !visActive && row.Hovered()
				if rowHovered && !o.Disabled {
					hoverEdge := t.Border.Mix(cardFill, .20)
					if t.Dark {
						hoverEdge = t.Border.Mix(t.TextMuted, .16)
					}
					row.BorderColor(hoverEdge)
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
						Animation: &ui.Animation{Duration: 120 * time.Millisecond},
					})
				}
				rows[i] = row
				if config.grouped && isGroupHeader(item) {
					row.MinHeight(36).Padding(6, 10).Background(ui.Transparent).Border(0, ui.Transparent).Role(ui.RoleHeading)
					row.Children(func() {
						grips[i] = ui.Row(c).Size(0, 0).AccessHidden(true)
						ui.Text(c, item.Title).FontSize(theme.FontCaption).FontWeight(600).TextColor(t.TextMuted).SingleLine().Tooltip(item.Title)
					})
					continue
				}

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
						chipSz := float32(32)
						chipRad := float32(8)
						if guard.narrow {
							chipSz = 28
							chipRad = 7
						}
						chipBg := t.Background.Mix(cardFill, .35)
						if t.Dark {
							chipBg = t.Surface.Mix(cardFill, .35)
						}
						iconChip := ui.Row(c).
							Size(chipSz, chipSz).
							Radius(chipRad).
							AlignItems(ui.Center).
							Justify(ui.Center).
							Background(chipBg).
							Border(1, edge.Alpha(.72))
						iconChip.Children(func() {
							ic := ui.Icon(c, item.Icon).
								Size(theme.IconDefault, theme.IconDefault).
								Shrink(0).
								TextColor(t.Text.Mix(t.TextMuted, .26)).
								AccessHidden(true)
							if o.Disabled {
								ic.TextColor(t.TextMuted.Alpha(.55))
							}
						})
					})
				}

				renderCopy := func() {
					c.Key("copy")
					copyCol := ui.Column(c).Grow(1).MinWidth(0).Gap(3)
					copyCol.Children(func() {
						c.Key("title")
						titleColor := t.Text
						if o.Disabled {
							titleColor = t.Text.Mix(t.TextMuted, .45)
						}
						titleEl := ui.Text(c, item.Title).
							FontSize(theme.FontBody).
							FontWeight(500).
							TextColor(titleColor).
							MinWidth(0).
							Selectable().
							Hidden(item.Title == "")
						if o.Wrap && !o.Compact {
							titleEl.LineHeight(theme.LineHeightHeading)
						} else {
							titleEl.SingleLine().Tooltip(item.Title)
						}

						c.Key("detail")
						detailColor := t.TextMuted
						if o.Disabled {
							detailColor = t.TextMuted.Alpha(.7)
						}
						detailEl := ui.Text(c, item.Detail).
							FontSize(theme.FontCaption).
							TextColor(detailColor).
							MinWidth(0).
							Selectable().
							Hidden(item.Detail == "" || o.Compact)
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
					ordColor := t.TextMuted
					if visActive && i == visFrom {
						ordColor = theme.EmphasisColor(c, o.Accent)
					} else if pinnedRow {
						ordColor = t.TextMuted.Alpha(.75)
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
							ui.Row(c).Size(1, 14).Shrink(0).Background(t.Border.Alpha(.48))
						}
						c.Key("num")
						numEl := ui.Text(c, ordText).
							FontSize(theme.FontCaption).
							FontWeight(500).
							FontFeatures("tnum").
							TextColor(ordColor).
							Shrink(0)
						if !reduced {
							numEl.ContentTransition(ui.ContentTransition{
								Numeric:   true,
								Down:      prevOrd > 0 && ordPos < prevOrd,
								Animation: &ordinalSpring,
							})
						}
					})
				}

				row.Children(func() {
					c.Key("grip")
					grip := ui.ButtonBase(c).
						Size(gSize, gSize).
						Shrink(0).
						Radius(gripRadius).
						FocusRingOffset(2).
						AlignItems(ui.Center).
						Justify(ui.Center).
						Label(handleLabel).
						Description(handleHint).
						Disabled(!rowReorderable).
						TabStop(rowReorderable).
						DimDisabled(false)
					if idsValid && item.ID != "" {
						grip.Bind(state.handleFor(item.ID))
					}
					gripFill := gripRestSurface(t, cardFill)
					gripInk := gripRestInk(t, cardFill)
					if !rowReorderable {
						if t.Dark {
							gripFill = gripFill.Alpha(.55)
						} else {
							gripFill = ui.Transparent
						}
						gripInk = t.TextMuted.Alpha(.5)
					} else {
						grip.Cursor(ui.CursorGrab)
						if grip.Hovered() || grip.FocusVisible() {
							gripFill = gripHoverSurface(t)
							gripInk = t.Text
						} else if rowHovered {
							gripFill = gripRowHoverSurface(t, cardFill)
							gripInk = t.Text.Mix(t.TextMuted, .38)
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
						// innermost focused handle claims Up/DownWorkspace before Scroll.
						up := grip.Shortcut(0, ui.KeyUp) || grip.Shortcut(ui.Alt, ui.KeyUp)
						down := grip.Shortcut(0, ui.KeyDown) || grip.Shortcut(ui.Alt, ui.KeyDown)
						home := grip.Shortcut(0, ui.KeyHome)
						end := grip.Shortcut(0, ui.KeyEnd)
						switch {
						case up && i > 0:
							keyTargets[i] = i - 1
						case down && i+1 < len(items):
							keyTargets[i] = i + 1
						case home && i > 0:
							keyTargets[i] = 0
							if config.allowMove != nil {
								keyTargets[i] = 1
							}
						case end && i+1 < len(items):
							keyTargets[i] = len(items) - 1
						}
					}
					grips[i] = grip

					if stackAccessories {
						c.Key("stack")
						ui.Column(c).Grow(1).MinWidth(0).Gap(6).Children(func() {
							c.Key("primary")
							ui.Row(c).FillWidth().MinWidth(0).MinHeight(gSize).Gap(8).AlignItems(ui.Center).Children(func() {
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

					renderLeading()
					renderCopy()
					renderTrailing(true)
					renderActions()
					renderOrdinal(item.Actions != nil || item.Trailing != nil)
				})
			}

			// Commit at most one keyboard move when no pointer gesture or commit is active.
			if canReorder && state.drag.pressID == "" && state.drag.awaitCommitID == "" {
				for from, to := range keyTargets {
					if to < 0 || to == from || to >= len(items) || (config.allowMove != nil && !config.allowMove(from, to)) {
						continue
					}
					movedID := items[from].ID
					slots := captureRowSlots(list, rows, items, topPad)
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

			stepReorderDrag(c, state, root, list, rows, grips, items, canReorder, boundedScroll, reduced, o, config)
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
			fadeColor := trayFill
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
						From:  fadeColor.Alpha(alpha),
						To:    fadeColor.Alpha(0),
						Angle: 180,
						Oklab: true,
					}, 0)
				}
				if overBottom := (lb.Y + lb.H) - (r.Y + r.H); overBottom > 1 {
					alpha := min(float32(1), overBottom/12)
					botBox := ui.Rect{X: r.X, Y: r.Y + r.H - fadeH, W: r.W, H: fadeH}
					p.FillGradient(botBox, ui.LinearGradient{
						From:  fadeColor.Alpha(alpha),
						To:    fadeColor.Alpha(0),
						Angle: 0,
						Oklab: true,
					}, 0)
				}
			})
		} else {
			c.Key("list")
			_, rowEls = buildStack()
		}
	})

	if state.pendingFocusID != "" {
		idx := itemIndexByID(items, state.pendingFocusID)
		if idx >= 0 && canReorder && !items[idx].Disabled {
			state.handleFor(state.pendingFocusID).Focus(c)
		}
		state.pendingFocusID = ""
	}
	if state.revealID != "" {
		idx := itemIndexByID(items, state.revealID)
		if boundedScroll && idx >= 0 {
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

func formatOrdinal(pos int) string {
	if pos < 100 {
		return fmt.Sprintf("%02d", max(1, pos))
	}
	return strconv.Itoa(pos)
}

func finitePositive(v float32) bool {
	return v > 0 && !math.IsInf(float64(v), 0) && !math.IsNaN(float64(v))
}

func traySurfaceColor(t *ui.Theme) ui.Color {
	if t.Dark {
		if t.Background == ui.Hex("#000000") {
			return ui.Hex("#0a0a0a")
		}
		return t.Background.Mix(t.Surface, .18)
	}
	return t.Background.Mix(ui.Hex("#ffffff"), .28)
}

func trayBorderColor(t *ui.Theme, trayFill ui.Color) ui.Color {
	if t.Dark {
		return t.Border.Mix(trayFill, .42)
	}
	return t.Border.Mix(trayFill, .46)
}

func cardSurfaceColor(t *ui.Theme) ui.Color {
	if t.Dark && t.Background == ui.Hex("#000000") {
		return t.Surface.Mix(t.SurfaceHover, .42)
	}
	return theme.OverlaySurfaceColor(t)
}

func gripRestSurface(t *ui.Theme, cardFill ui.Color) ui.Color {
	if t.Dark {
		if t.Background == ui.Hex("#000000") {
			return ui.Hex("#161616")
		}
		return t.Background.Mix(cardFill, .24)
	}
	return ui.Transparent
}

func gripRestInk(t *ui.Theme, cardFill ui.Color) ui.Color {
	if t.Dark {
		return t.TextMuted.Mix(cardFill, .24)
	}
	return t.TextMuted.Alpha(.82)
}

func gripRowHoverSurface(t *ui.Theme, cardFill ui.Color) ui.Color {
	if t.Dark {
		return t.SurfaceHover.Mix(cardFill, .35)
	}
	return t.Background.Mix(t.Surface, .48)
}

func gripHoverSurface(t *ui.Theme) ui.Color {
	if t.Dark {
		return t.SurfaceHover.Mix(t.SurfacePressed, .35)
	}
	return t.Surface.Mix(t.SurfaceHover, .55)
}

func gripActiveSurface(t *ui.Theme) ui.Color {
	if t.Dark {
		return t.SurfacePressed
	}
	return t.SurfaceHover.Mix(t.SurfacePressed, .45)
}
