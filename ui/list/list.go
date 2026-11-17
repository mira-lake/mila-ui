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
	quiet := *t
	quiet.Accent, quiet.AccentText = t.Surface.Mix(t.Accent, .14), t.Text
	quiet.InactiveAccent = t.SurfaceHover
	state.cursor = -1
	for i := range count {
		if items[i].ID == o.SelectedID {
			state.cursor = i
			break
		}
	}
	if state.revealPending {
		found := false
		for i, item := range items {
			if item.ID == state.reveal {
				found = true
				if i < count {
					// Keep the original ID until committed layout confirms it
					// is shown. Hidden lists cannot consume an index request:
					// their items may move again before layout resumes.
					first, last := state.native.Visible()
					bounds := state.native.Handle.Bounds(c)
					if state.revealIndex == i && bounds.W > 0 && bounds.H > 0 && i >= first && i <= last {
						state.reveal, state.revealPending = "", false
					}
					state.revealIndex = i
					state.native.ScrollIntoView(i)
				}
				break
			}
		}
		if !found {
			state.reveal, state.revealPending = "", false
			// A hidden list may still hold the last index request. Replace
			// it with its previous viewport rather than locating a neighbor.
			first, _ := state.native.Visible()
			state.native.ScrollIntoView(first)
		}
	}
	state.native.Selected = &state.cursor
	selected := state.cursor
	state.native.Label = func(i int) string { return items[i].Title }
	root := ui.Column(c).FillWidth().MinWidth(0).Disabled(o.Disabled)
	root.Children(func() {
		if count == 0 {
			ui.Text(c, o.EmptyMessage).FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus).Padding(6)
		} else {
			c.Key("items")
			// Themed scopes also cover rows built later during native layout.
			// Keep slot controls on the caller's original theme, including when
			// this list is itself inside another appearance scope.
			ui.Themed(c, &quiet).Background(ui.Transparent).FillWidth().MinWidth(0).
				Height(float32(count) * rowHeight).MinHeight(0).Grow(1).Children(func() {
				native := ui.List(c, &state.native, count).Label(o.Label).FillWidth().FillHeight().MinWidth(0).MinHeight(0).
					ItemKey(func(i int) any { return items[i].ID })
				native.Rows(func(r ui.ListRow) {
					item := items[r.Index]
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
							ReserveLeading: leading, Flush: o.Flush, Selected: r.Selected(), RevealActions: o.RevealActions,
							ActionsRevealed: r.Selected() && r.ListFocused(),
							TrailingWidth:   o.TrailingWidth, ActionsWidth: o.ActionsWidth, OnActivate: activate})
					})
				})
				// The SDK also follows its previous selection key when the
				// numeric index is unchanged. A host-selected replacement at
				// that index must win unless input explicitly chose another row.
				// Request a fresh frame because Rows already styled its choice.
				if !native.Changed() && state.cursor != selected {
					state.cursor = selected
					c.Invalidate()
				}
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
			c.Key("expansion")
			control := ui.ButtonBase(c).Label(label).Description(description).Height(28).FillWidth().MinWidth(0).Shrink(0).
				Padding(0, 6).Gap(6).Justify(ui.Start).AlignItems(ui.Center).Radius(t.Radius).FocusRingOffset(0).
				TextColor(t.TextMuted).Expanded(o.Expanded).Disabled(o.OnExpandedChange == nil).OnClick(func() {
				if o.OnExpandedChange != nil {
					o.OnExpandedChange(!o.Expanded)
				}
			})
			if o.Flush {
				control.Padding(0)
			}
			if !control.IsDisabled() {
				if control.Pressed() {
					control.Background(t.SurfacePressed)
				} else if control.Hovered() {
					control.Background(t.SurfaceHover)
				}
				if control.Hovered() || control.FocusVisible() {
					control.TextColor(t.Text)
				}
			}
			control.Children(func() {
				glyph := icons.ChevronDown()
				if o.Expanded {
					glyph = icons.ChevronUp()
				}
				ui.Box(c).Size(leadingWidth, 28).Shrink(0).Center().AccessHidden(true).Children(func() { ui.Icon(c, glyph).Size(12, 12).AccessHidden(true) })
				ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(400).FontFeatures("tnum").SingleLine().Ellipsis("…").MinWidth(0)
			})
		}
	})
	return root
}
