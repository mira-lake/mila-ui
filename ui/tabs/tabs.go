package tabs

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TabsVariant selects an underlined strip or individually outlined cards.
type TabsVariant uint8

const (
	TabsLine TabsVariant = iota
	TabsCard
)

// TabItem is a local content page with a nonempty, unique, stable ID. Attention
// is a host-owned notice, independent of selection, also exposed as a description.
// Content builds under a keyed native Hidden parent even when inactive, keeping
// editing state and undo. It must not start work or I/O merely by rendering.
type TabItem struct {
	ID, Label          string
	Icon               *ui.SVG
	Disabled, Closable bool
	Attention          string
	Content            func(*ui.Context)
}

// TabsOptions configures a finite, host-owned page set. A zero Accent uses the
// theme's readable emphasis. Custom accent contrast belongs to the host.
// OnClose/OnAdd are intents; the component never deletes data or creates pages.
// Missing callbacks disable the corresponding action. Selection changes only
// local content; an external controller must apply changes on the UI thread.
type TabsOptions struct {
	Label   string
	Variant TabsVariant
	Accent  ui.Color
	// MaxTabWidth defaults to 260 DIP; constrain it to the host slot for smaller containers.
	MaxTabWidth float32
	Disabled    bool
	OnClose     func(string)
	OnAdd       func()
}

type tabsLocal struct {
	add             ui.Handle
	shownID         string
	index           int
	selected        ui.Handle
	strip           ui.ScrollState
	reveal          bool
	focusAfterClose bool
}

// Tabs composes native TabsBase, scrolling, buttons and keyed content regions.
// The selected ID is caller-owned. Empty, removed or disabled selections choose
// an enabled neighbor at the previous position, then to its right, then left;
// no enabled pages clears the ID. Reordering/renaming preserves existing IDs.
// Programmatic selection and attention never explicitly move keyboard focus.
// Native arrowsWorkspace switch pages; Delete requests close for a focused tab.
func Tabs(c *ui.Context, selectedID *string, items []TabItem, o TabsOptions) ui.Element {
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Disabled(o.Disabled)
	local := ui.Local(root, "tabs", func() tabsLocal { return tabsLocal{} })
	previousIndex := local.index
	index := -1
	for i, item := range items {
		if item.ID == *selectedID && !item.Disabled {
			index = i
			break
		}
	}
	if index < 0 {
		index = enabledTabIndex(items, local.index)
	}
	selected := index
	if index < 0 {
		index = 0
	}
	elements := make([]ui.Element, len(items))
	root.Children(func() {
		c.Key("strip")
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Border(1, c.Theme().Border).BorderWidth(0, 0, 1, 0).Children(func() {
			c.Key("scroll")
			ui.ScrollHorizontal(c).Grow(1).MinWidth(0).TrackScroll(&local.strip).Children(func() {
				c.Key("list")
				tabs := ui.TabsBase(c, &index, len(items))
				label := o.Label
				if label == "" {
					label = i18n.Text(c, "tabsLabel", nil)
				}
				tabs.List.Label(label).Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
					for i, item := range items {
						c.Key(item.ID)
						tab := tabs.Tab(i).Label(item.Label).Tooltip(item.Label).Description(item.Attention).Disabled(item.Disabled)
						elements[i] = tab
						on := selected >= 0 && index == i
						styleTab(c, tab, on, o)
						tab.Checked(on)
						closeLabel := ""
						if item.Closable {
							closeLabel = i18n.Text(c, "tabsClose", map[string]any{"label": item.Label})
						}
						close := func() {
							if o.OnClose != nil && !item.Disabled && !o.Disabled {
								local.focusAfterClose = true
								o.OnClose(item.ID)
							}
						}
						tab.Children(func() {
							if item.Icon != nil {
								ui.Icon(c, item.Icon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).AccessHidden(true)
							}
							ui.Text(c, item.Label).MinWidth(0).SingleLine()
							if item.Attention != "" {
								ui.Text(c, "•").TextColor(theme.EmphasisColor(c, o.Accent)).Shrink(0).AccessHidden(true)
							}
							if item.Closable {
								c.Key("close")
								button.IconButton(c, closeLabel, icons.X(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: o.OnClose == nil, ReduceMotion: true}).TabStop(false).OnClick(close)
							}
							if item.Closable && o.OnClose != nil {
								c.OnShortcut(0, ui.KeyDelete, close)
							}
						})
					}
				})
			})
			if o.OnAdd != nil {
				c.Key("add")
				button.IconButton(c, i18n.Text(c, "tabsAdd", nil), icons.Plus(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small, ReduceMotion: true}).Bind(&local.add).OnClick(o.OnAdd)
			}
		})
		selected = -1
		if len(items) > 0 && index >= 0 && index < len(items) && !items[index].Disabled {
			selected = index
			*selectedID = items[index].ID
			local.index = index
		} else {
			*selectedID = ""
		}
		c.Key("panels")
		ui.Column(c).FillWidth().MinWidth(0).Children(func() {
			for i, item := range items {
				c.Key(item.ID)
				panel := ui.Column(c).FillWidth().MinWidth(0).Hidden(i != selected).Role(ui.RoleRegion).Label(item.Label).LabelledBy(elements[i])
				elements[i].Controls(panel)
				if item.Content != nil {
					panel.Children(func() { item.Content(c) })
				}
			}
		})
	})
	if selected >= 0 {
		elements[selected].Bind(&local.selected)
	}
	if selected >= 0 && (local.shownID != *selectedID || previousIndex != selected) {
		// Wait for committed geometry, then reveal only inside this strip.
		// ScrollIntoView would also move an enclosing page on first mount.
		local.reveal = true
		c.After(0)
	} else if local.reveal && selected >= 0 {
		viewport, tab := local.strip.Bounds(c), local.selected.Bounds(c)
		if viewport.W > 0 && tab.W > 0 {
			delta := float32(0)
			if tab.X < viewport.X {
				delta = tab.X - viewport.X
			} else if tab.X+tab.W > viewport.X+viewport.W {
				delta = tab.X + tab.W - viewport.X - viewport.W
			}
			if c.Direction() == ui.RightToLeft {
				delta = -delta
			}
			local.strip.X += delta
			local.reveal = false
			if delta != 0 {
				c.After(0)
			}
		}
	}
	local.shownID = *selectedID
	if local.focusAfterClose {
		if selected >= 0 {
			local.selected.Focus(c)
		} else if o.OnAdd != nil {
			local.add.Focus(c)
		}
		local.focusAfterClose = false
	}
	return root
}

func enabledTabIndex(items []TabItem, from int) int {
	if len(items) == 0 {
		return -1
	}
	from = max(0, min(from, len(items)-1))
	for i := from; i < len(items); i++ {
		if !items[i].Disabled {
			return i
		}
	}
	for i := from - 1; i >= 0; i-- {
		if !items[i].Disabled {
			return i
		}
	}
	return -1
}

func styleTab(c *ui.Context, tab ui.Element, on bool, o TabsOptions) {
	t := c.Theme()
	color := theme.EmphasisColor(c, o.Accent)
	maxWidth := o.MaxTabWidth
	if maxWidth <= 0 {
		maxWidth = 260
	}
	tab.Height(button.Medium.Height()).Padding(0, theme.SpaceControl).Gap(theme.SpaceInline).MinWidth(0).MaxWidth(maxWidth).Shrink(0).FontSize(theme.FontBody).
		TextColor(t.TextMuted).Border(1, ui.Transparent).BorderWidth(0, 0, 2, 0)
	if tab.Hovered() && !tab.IsDisabled() {
		tab.Background(t.SurfaceHover)
	}
	if o.Variant == TabsCard {
		tab.Radius(t.Radius, t.Radius, 0, 0).Border(1, t.Border).BorderWidth(1, 1, 2, 1)
		if on {
			tab.Background(t.Surface)
		}
	}
	if on {
		tab.TextColor(color).FontWeight(600).BorderColor(color)
	}
	if tab.IsDisabled() {
		tab.TextColor(t.TextMuted.Alpha(.55))
	}
}
