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
	resolvePostCommitDrag(c, state, items, reduced)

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
		narrowExitWidth  = 456
	)
	hasAccessories := false
	for i := range items {
		if items[i].Trailing != nil || items[i].Actions != nil {
			hasAccessories = true
			break
		}
	}
	if hasAccessories {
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
				if availW >= narrowExitWidth {
					guard.narrow = false
				}
			} else if availW < narrowEnterWidth {
				guard.narrow = true
			}
		}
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
		topPad := float32(0)

		list := ui.Column(c).FillWidth().MinWidth(0).Gap(rowGap).Role(ui.RoleList).Label(label)
		if boundedScroll {
			// Reserve slight inset room inside the scroll viewport so focus rings,
			// center-origin scale lift and card shadows do not clip against edges.
			topPad = 4
			list.Padding(topPad, 6, 4, 6)
		}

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

				rowReorderable := canReorder && !item.Disabled
				stackAccessories := guard.narrow && (item.Trailing != nil || item.Actions != nil)
				cardFill := cardSurfaceColor(t)
				edge := t.Border.Mix(cardFill, .24)
				shade := float32(.045)
				if t.Dark {
					edge = t.Border.Mix(cardFill, .16)
					shade = .18
				}

				row := ui.Row(c).
					FillWidth().
					MinWidth(0).
					MinHeight(rowMinHeight).
					Gap(10).
					Radius(theme.RadiusPanel).
					Border(1, edge).
					Background(cardFill).
					Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, shade)).
					TransformOrigin(.5, .5).
					Role(ui.RoleListItem)
				if stackAccessories {
					row.Padding(9, 14, 9, 8).AlignItems(ui.Start)
				} else {
					row.Padding(7, 16, 7, 7).AlignItems(ui.Center)
				}
				if !reduced {
					row.Transition(ui.ElementTransition{
						Colors:    true,
						Animation: &ui.Animation{Duration: 120 * time.Millisecond},
					})
				}
				rows[i] = row

				titleForLabel := item.Title
				if titleForLabel == "" {
					titleForLabel = i18n.Text(c, "reorderListUntitled", map[string]any{"position": ordPos})
				}
				handleLabel := i18n.Text(c, "reorderListHandle", map[string]any{
					"title":    titleForLabel,
					"position": ordPos,
					"total":    len(items),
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
						iconChip := ui.Row(c).
							Size(32, 32).
							Radius(8).
							AlignItems(ui.Center).
							Justify(ui.Center).
							Background(t.Surface.Mix(cardFill, .35)).
							Border(1, edge.Alpha(.7))
						iconChip.Children(func() {
							ic := ui.Icon(c, item.Icon).
								Size(theme.IconDefault, theme.IconDefault).
								Shrink(0).
								TextColor(t.Text.Mix(t.TextMuted, .28)).
								AccessHidden(true)
							if item.Disabled {
								ic.TextColor(t.TextMuted.Alpha(.55))
							}
						})
					})
				}

				renderCopy := func() {
					c.Key("copy")
					copyCol := ui.Column(c).Grow(1).MinWidth(0).Gap(2)
					copyCol.Children(func() {
						c.Key("title")
						titleColor := t.Text
						if item.Disabled && !o.Disabled {
							titleColor = t.Text.Mix(t.TextMuted, .42)
						}
						titleEl := ui.Text(c, item.Title).
							FontSize(theme.FontBody).
							FontWeight(500).
							TextColor(titleColor).
							MinWidth(0).
							Selectable().
							Hidden(item.Title == "")
						if o.Wrap {
							titleEl.LineHeight(theme.LineHeightHeading)
						} else {
							titleEl.SingleLine().Tooltip(item.Title)
						}

						c.Key("detail")
						detailColor := t.TextMuted
						if item.Disabled && !o.Disabled {
							detailColor = t.TextMuted.Alpha(.72)
						}
						detailEl := ui.Text(c, item.Detail).
							FontSize(theme.FontCaption).
							TextColor(detailColor).
							MinWidth(0).
							Selectable().
							Hidden(item.Detail == "")
						if o.Wrap {
							detailEl.LineHeight(theme.LineHeightCaption)
						} else {
							detailEl.SingleLine().Tooltip(item.Detail)
						}
					})
				}

				renderTrailing := func() {
					if item.Trailing == nil {
						return
					}
					c.Key("trailing")
					ui.Row(c).Shrink(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
						item.Trailing(c)
					})
				}

				renderActions := func() {
					if item.Actions == nil {
						return
					}
					c.Key("actions")
					ui.Row(c).Shrink(0).Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
						item.Actions(c)
					})
				}

				renderOrdinal := func() {
					if o.HideNumbers {
						return
					}
					c.Key("ordinal")
					ordText := formatOrdinal(ordPos)
					ordColor := t.TextMuted
					if visActive && i == visFrom {
						ordColor = theme.EmphasisColor(c, o.Accent)
					} else if item.Disabled && !o.Disabled {
						ordColor = t.TextMuted.Alpha(.6)
					}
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
				}

				row.Children(func() {
					c.Key("grip")
					grip := ui.ButtonBase(c).
						Size(gripSize, gripSize).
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
						grip.Bind(state.handleFor(item.ID))
					}
					gripFill := gripRestSurface(t)
					gripInk := t.TextMuted
					if !rowReorderable {
						gripFill = gripFill.Alpha(.65)
						gripInk = t.TextMuted.Alpha(.42)
					} else {
						grip.Cursor(ui.CursorGrab)
						if grip.Hovered() || grip.FocusVisible() {
							gripFill = gripHoverSurface(t)
							gripInk = t.Text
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
						case end && i+1 < len(items):
							keyTargets[i] = len(items) - 1
						}
					}
					grips[i] = grip

					if stackAccessories {
						c.Key("stack")
						ui.Column(c).Grow(1).MinWidth(0).Gap(8).Children(func() {
							c.Key("primary")
							ui.Row(c).FillWidth().MinWidth(0).MinHeight(gripSize).Gap(10).AlignItems(ui.Center).Children(func() {
								renderLeading()
								renderCopy()
								renderOrdinal()
							})
							c.Key("accessories")
							ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
								renderTrailing()
								ui.Spacer(c)
								renderActions()
							})
						})
						return
					}

					renderLeading()
					renderCopy()
					renderTrailing()
					renderActions()
					renderOrdinal()
				})
			}

			// Commit at most one keyboard move when no pointer gesture or commit is active.
			if canReorder && state.drag.pressID == "" && state.drag.awaitCommitID == "" {
				for from, to := range keyTargets {
					if to < 0 || to == from || to >= len(items) {
						continue
					}
					movedID := items[from].ID
					slots := captureRowSlots(list, rows, items, topPad)
					state.drag.awaitCommitID = movedID
					state.drag.awaitStartIDs = snapshotIDs(items)
					state.drag.awaitCommitFrom = from
					state.drag.awaitCommitTo = to
					state.drag.awaitSlots = slots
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

			stepReorderDrag(c, state, root, list, rows, grips, items, canReorder, boundedScroll, reduced, o)
		})

		return list, rows
	}

	var listEl ui.Element
	var rowEls []ui.Element
	root.Children(func() {
		if boundedScroll {
			c.Key("scroll")
			scroller := ui.Scroll(c).
				FillWidth().
				MinWidth(0).
				TrackScroll(&state.scroll).
				ScrollbarInsets(4)
			if fixedH {
				scroller.Height(o.Height)
			} else if maxH {
				scroller.MaxHeight(o.MaxHeight)
			}
			scroller.Children(func() {
				c.Key("list")
				listEl, rowEls = buildStack()
			})
		} else {
			c.Key("list")
			listEl, rowEls = buildStack()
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
			revealItemInScroll(c, &state.scroll, listEl, rowEls, idx, reduced)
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

func cardSurfaceColor(t *ui.Theme) ui.Color {
	if t.Dark && t.Background == ui.Hex("#000000") {
		return t.Surface.Mix(t.SurfaceHover, .42)
	}
	return theme.OverlaySurfaceColor(t)
}

func gripRestSurface(t *ui.Theme) ui.Color {
	if t.Dark {
		if t.Background == ui.Hex("#000000") {
			return ui.Hex("#181818")
		}
		return t.Background.Mix(t.Surface, .45)
	}
	return t.Background.Mix(t.Surface, .4)
}

func gripHoverSurface(t *ui.Theme) ui.Color {
	if t.Dark {
		return t.SurfaceHover.Mix(t.SurfacePressed, .3)
	}
	return t.Surface.Mix(t.SurfaceHover, .65)
}

func gripActiveSurface(t *ui.Theme) ui.Color {
	if t.Dark {
		return t.SurfacePressed
	}
	return t.SurfaceHover.Mix(t.SurfacePressed, .45)
}
