package list

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options separates inspection selection, activation and local expansion.
// SelectedID is caller-controlled. Native row clicks and keyboard navigation
// request OnSelect; title clicks, Enter and native double-click submission
// request OnActivate. Merely focusing a list never activates an object.
// An absent SelectedID renders no selection without rewriting caller data.
// Limit <= 0 shows all supplied items; a positive Limit shows a finite window
// while Expanded is false. Empty MoreLabel and LessLabel use localized hidden
// counts and collapse text; nonempty labels are displayed verbatim. The
// independent expansion button counts only supplied items. The window is not
// a loading, pagination or virtualization API.
type Options struct {
	Label, SelectedID, EmptyMessage string
	Disabled, Timeline              bool
	// Bordered frames standalone lists in a quiet container; ignored when Flush is true.
	Bordered bool
	// Flush leaves row and expansion-control horizontal insets to the host.
	Flush bool
	// RevealActions reveals reserved action slots on row hover or keyboard focus.
	// Focus inside an action keeps it visible independently of the pointer.
	RevealActions               bool
	Limit                       int
	Expanded                    bool
	MoreLabel, LessLabel        string
	TrailingWidth, ActionsWidth float32
	OnSelect, OnActivate        func(string)
	OnExpandedChange            func(bool)
}

// List composes compact rows in a native MyGo List with stable original keys.
// Supply a retained State for each instance and a stable c.Key before mounting.
// The default height fits the visible rows; set Height on the returned column
// for a bounded scrolling viewport. All slots finish within the current build.
func List(c *ui.Context, state *State, items []Item, o Options) ui.Element {
	if state == nil {
		panic("list: a retained State is required")
	}
	count := len(items)
	if o.Limit > 0 && !o.Expanded {
		count = min(count, o.Limit)
	}
	canExpand := o.Limit > 0 && len(items) > o.Limit
	leading := o.Timeline || canExpand
	if !leading {
		for i := range items {
			if items[i].Icon != nil {
				leading = true
				break
			}
		}
	}
	t := c.Theme()
	black := theme.ModeOf(t) == theme.AppearanceBlack
	quiet := *t
	quiet.Accent, quiet.AccentText = ui.Transparent, t.Text
	quiet.InactiveAccent = ui.Transparent
	quiet.SurfaceHover = ui.Transparent
	state.cursor = -1
	for i := range count {
		if items[i].ID == o.SelectedID {
			state.cursor = i
			break
		}
	}
	state.updateReveal(c, items, count)
	state.native.Selected = &state.cursor
	selected := state.cursor
	state.native.Label = func(i int) string { return items[i].Title }
	root := ui.Column(c).FillWidth().MinWidth(0).Disabled(o.Disabled)
	if o.Bordered && !o.Flush {
		switch {
		case black:
			root.Background(t.Background).Border(1, theme.FloatingBorderColor(t))
		case t.Dark:
			root.Background(t.Surface.Mix(t.Background, .35)).Border(1, t.Border.Alpha(.58))
		default:
			root.Background(theme.OverlaySurfaceColor(t).Mix(t.Background, .28)).Border(1, t.Border.Alpha(.65))
		}
		root.Radius(8).Padding(4)
	}
	root.Children(func() {
		if state.revealIssued {
			// A fresh key gets bounds only once the request's layout commits.
			// A second build pass can still see the previous list viewport.
			ui.Box(c.Key(state.revealKey)).Absolute().Size(1, 1).IgnoreInput(true).AccessHidden(true).Bind(&state.revealLayout)
		}
		if count == 0 {
			padX := float32(6)
			if o.Flush {
				padX = 0
			}
			ui.Text(c, o.EmptyMessage).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus).Padding(8, padX)
		} else {
			c.Key("items")
			// Themed scopes also cover rows built later during native layout.
			// Keep slot controls on the caller's original theme, including when
			// this list is itself inside another appearance scope.
			ui.Themed(c, &quiet).Background(ui.Transparent).FillWidth().MinWidth(0).
				Height(float32(count) * rowHeight).MinHeight(0).Grow(1).Children(func() {
				native := ui.List(c, &state.native, count).Label(o.Label).FillWidth().FillHeight().MinWidth(0).MinHeight(0).
					ItemKey(func(i int) any { return items[i].ID })
				firstRow := true
				native.Rows(func(r ui.ListRow) {
					if firstRow {
						firstRow = false
						// MyGo follows the previous selection key during Rows,
						// before it processes input. Restore the host's choice
						// here so navigation starts from the right item.
						if state.cursor != selected {
							state.cursor = selected
							// The first native row may have already styled the
							// reconciled cursor. Refresh it after layout.
							c.Invalidate()
						}
					}
					item := items[r.Index]
					chosen := r.Index == state.cursor
					var activate func()
					if o.OnActivate != nil {
						activate = func() {
							if !o.Disabled && !item.Disabled {
								o.OnActivate(item.ID)
							}
						}
					}
					ui.Themed(r.Context, t).Background(ui.Transparent).FillWidth().MinWidth(0).Children(func() {
						Row(r.Context, item, RowOptions{Timeline: o.Timeline, First: r.Index == 0, Last: r.Index == count-1,
							ReserveLeading: leading, Flush: o.Flush, Selected: chosen, RevealActions: o.RevealActions,
							ActionsRevealed: chosen && r.ListFocused(),
							TrailingWidth:   o.TrailingWidth, ActionsWidth: o.ActionsWidth, OnActivate: activate})
					})
				})
				native.OnChange(func() {
					if state.cursor >= 0 && state.cursor < count && o.OnSelect != nil {
						o.OnSelect(items[state.cursor].ID)
					}
				}).OnSubmit(func() {
					if state.native.Focused(c) && state.cursor >= 0 && state.cursor < count && !items[state.cursor].Disabled && o.OnActivate != nil {
						o.OnActivate(items[state.cursor].ID)
					}
				})
			})
		}
		if canExpand {
			label := o.MoreLabel
			description := i18n.Text(c, "listMore", map[string]any{"count": len(items) - count})
			if label == "" {
				label = description
				description = ""
			}
			if o.Expanded {
				label = o.LessLabel
				if label == "" {
					label = i18n.Text(c, "listLess", nil)
				}
				description = ""
			}
			if o.Bordered && !o.Flush && count > 0 {
				sepEdge := t.Border.Alpha(.42)
				if black {
					sepEdge = t.Border.Alpha(.55)
				}
				ui.Box(c.Key("expansion-sep")).FillWidth().Height(1).Margin(3, 4, 2, 4).Background(sepEdge).AccessHidden(true)
			}
			c.Key("expansion")
			control := ui.ButtonBase(c).Label(label).Description(description).Height(26).AlignSelf(ui.Start).MinWidth(0).MaxWidthPercent(100).Shrink(0).
				Padding(0, 8, 0, 6).Gap(6).Justify(ui.Start).AlignItems(ui.Center).Radius(t.Radius).FocusRingOffset(0).
				TextColor(t.TextMuted).Expanded(o.Expanded).Disabled(o.OnExpandedChange == nil).OnClick(func() {
				if o.OnExpandedChange != nil {
					o.OnExpandedChange(!o.Expanded)
				}
			})
			if !o.Bordered || o.Flush {
				control.Margin(2, 0, 0, 0)
			}
			if o.Flush {
				control.Padding(0, 6, 0, 0)
			}
			if !control.IsDisabled() {
				hovered, pressed, focused := control.Hovered(), control.Pressed(), control.FocusVisible()
				if black {
					if pressed || focused {
						edge, radius := t.Text, t.Radius
						control.TextColor(t.Text).DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, edge, radius, 1) })
					} else if hovered {
						edge, radius := t.TextMuted, t.Radius
						control.TextColor(t.Text).DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, edge, radius, 1) })
					}
				} else {
					if pressed {
						control.Background(t.SurfacePressed)
					} else if hovered {
						control.Background(t.SurfaceHover.Alpha(.75))
					}
					if hovered || focused {
						control.TextColor(t.Text)
					}
				}
			}
			control.Children(func() {
				glyph := icons.ChevronDown()
				if o.Expanded {
					glyph = icons.ChevronUp()
				}
				ui.Box(c).Size(leadingWidth, 26).Shrink(0).Center().AccessHidden(true).Children(func() { ui.Icon(c, glyph).Size(12, 12).AccessHidden(true) })
				ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(500).FontFeatures("tnum").SingleLine().Ellipsis("…").MinWidth(0)
			})
		}
	})
	return root
}
