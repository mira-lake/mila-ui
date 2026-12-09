package list

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options separates inspection selection, activation and local expansion.
// SelectedID is caller-controlled. Native row clicks and keyboard navigation
// request OnSelect; title clicks, Enter and native double-click submission
// request OnActivate. In Timeline mode, clicking a row title also requests
// OnSelect so the clicked timeline entry shows selection state. Merely focusing
// a list never activates an object.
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
// List panics if state is nil.
// The default height fits the visible rows; set Height on the returned column
// for a bounded scrolling viewport. All slots finish within the current build.
func List(c *ui.Context, state *State, items []Item, o Options) ui.Element {
	if state == nil {
		panic("list: List requires a non-nil *State")
	}
	count := len(items)
	if o.Limit > 0 && !o.Expanded {
		count = min(count, o.Limit)
	}
	canExpand := o.Limit > 0 && len(items) > o.Limit
	leading := o.Timeline || canExpand
	if !leading {
		for i := range items {
			if items[i].Icon != nil || items[i].Leading != nil {
				leading = true
				break
			}
		}
	}
	t := c.Theme()
	tok := theme.TokensOf(c)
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
	selected := state.cursor
	root := ui.Column(c).FillWidth().MinWidth(0).Disabled(o.Disabled)
	if o.Bordered && !o.Flush {
		tok.ApplyPanel(root).Padding(4)
	}
	root.Children(func() {
		if count == 0 {
			// The last native frame retains the row builder and its source.
			// Keep the window binding across empty builds.
			state.native = ui.ListState{Handle: state.native.Handle}
			state.reveal, state.revealPending, state.revealIssued = "", false, false
			padX := float32(6)
			if o.Flush {
				padX = 0
			}
			ui.Text(c, o.EmptyMessage).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Role(ui.RoleStatus).Padding(8, padX)
		} else {
			state.updateReveal(c, items, count)
			if state.revealIssued {
				// A new key gets bounds only when the requested layout commits.
				ui.Box(c.Key(state.revealKey)).Absolute().Size(1, 1).IgnoreInput(true).AccessHidden(true).Bind(&state.revealLayout)
			}
			state.native.Selected = &state.cursor
			state.native.Label = func(i int) string { return items[i].Title }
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
								if o.Timeline && o.OnSelect != nil && o.SelectedID != item.ID {
									o.OnSelect(item.ID)
								}
								o.OnActivate(item.ID)
							}
						}
					}
					ui.Themed(r.Context, t).Background(ui.Transparent).FillWidth().MinWidth(0).Children(func() {
						renderRow(r.Context, item, RowOptions{Timeline: o.Timeline, First: r.Index == 0, Last: r.Index == count-1,
							ReserveLeading: leading, Flush: o.Flush, Selected: chosen, RevealActions: o.RevealActions,
							ActionsRevealed: chosen && r.ListFocused(),
							TrailingWidth:   o.TrailingWidth, ActionsWidth: o.ActionsWidth, OnActivate: activate}, true)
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
				state.watchFocus(c)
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
				ui.Column(c.Key("expansion-sep")).Margin(3, 4, 2, 4).Shrink(0).Children(func() {
					divider.Divider(c, divider.Options{Hairline: true, Decorative: true})
				})
			}
			glyph := icons.ChevronDown()
			if o.Expanded {
				glyph = icons.ChevronUp()
			}
			control := button.Button(c.Key("expansion"), label, button.Options{
				Style: button.Style{Size: button.Compact, Variant: button.Quiet, Disabled: o.OnExpandedChange == nil},
				Icon:  glyph,
			}).Description(description).Height(26).AlignSelf(ui.Start).MinWidth(0).MaxWidthPercent(100).
				Padding(0).PaddingStart(7).PaddingEnd(8).Gap(7).Justify(ui.Start).
				FocusRingOffset(0).Expanded(o.Expanded).FontFeatures("tnum")
			if o.OnExpandedChange != nil {
				control.OnClick(func() { o.OnExpandedChange(!o.Expanded) })
			}
			if !o.Bordered || o.Flush {
				control.Margin(2, 0, 0, 0)
			}
			if o.Flush {
				control.PaddingStart(1).PaddingEnd(6)
			}
			if !control.IsDisabled() && !control.Hovered() && !control.Pressed() && !control.FocusVisible() {
				control.TextColor(tok.Text.Muted)
			}
		}
	})
	return root
}
