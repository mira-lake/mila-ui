package composer

import (
	"fmt"
	"math"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	plusMenuWidth       float32 = 264
	quotaPopoverWidth   float32 = 268
	footerControlHeight float32 = 24
)

// ToolbarAction describes an entry inside the leading "+" composer menu.
// Toggle items reflect host-owned Active state (except IsPlanMode, which
// synchronizes directly with State.PlanMode and OnPlanModeChange). Entries
// marked Pinnable expose a right-aligned pin toggle in the "+" menu so users
// can pin them onto the inner bottom toolbar without closing the menu.
type ToolbarAction struct {
	ID          string
	Label       string
	ShortLabel  string
	Description string
	Shortcut    string
	Icon        *ui.SVG
	Toggle      bool
	Active      bool
	Pinnable    bool
	IsPlanMode  bool
	Disabled    bool
	Group       string
}

// SelectorOptions configures a minimal upward-opening selector inside the
// composer toolbar or outer workspace footer. When Choices is empty, the
// selector hides completely rather than rendering a disabled placeholder.
type SelectorOptions struct {
	Value             string
	Choices           []picker.SelectOption
	Label             string
	Placeholder       string
	Searchable        bool
	SearchPlaceholder string
	PopupWidth        float32
	PopupMaxHeight    float32
	Disabled          bool
	OnChange          func(id string)
}

// ContextOptions configures the compact 28-DIP context-capacity ring in the
// trailing inner toolbar. When State is nil, the ring is omitted. Compaction
// shares meter.ContextWindow's host-owned compaction lifecycle contract.
type ContextOptions struct {
	State           *meter.ContextCapacityState
	Read            func(meter.ContextRead)
	Compaction      meter.ContextCompaction
	OnCompact       func()
	CompactDisabled bool
	Compacting      bool
	Buffer          *meter.ContextAmount
	ReserveLabel    string
	ReduceMotion    bool
}

// ToolbarOptions configures the built-in inner bottom toolbar controls: the
// leading "+" action menu with Pin-to-Toolbar, optional legacy left-side
// permission/model/effort selectors, the unified right-side Session Execution
// picker (model + reasoning effort slider + Fast toggle + permission posture),
// and the trailing compact context capacity ring. Unconfigured controls hide
// cleanly.
type ToolbarOptions struct {
	Actions          []ToolbarAction
	OnAction         func(id string)
	OnPinnedChange   func(pinned []string)
	CompactDraftDock bool

	Permissions SelectorOptions
	Model       SelectorOptions
	Effort      SelectorOptions
	Execution   ExecutionOptions
	Context     ContextOptions
}

// QuotaEntry describes one breakdown line inside the workspace quota popover.
// Set ShowBar to true to render a compact occupancy rail from UsedRatio
// (clamped to [0, 1]).
type QuotaEntry struct {
	Label     string
	Value     string
	ShowBar   bool
	UsedRatio float64
	ResetAt   string
	Warning   bool
	Critical  bool
}

// QuotaOptions configures the right-side subscription/usage quota readout in
// the outer workspace footer and its upward detail popover.
type QuotaOptions struct {
	Label       string
	DetailTitle string
	DetailMeta  string
	Icon        *ui.SVG
	Entries     []QuotaEntry
	Footnote    string
	Warning     bool
	Critical    bool
	OnRefresh   func()
}

// WorkspaceOptions configures the optional outer footer strip below the
// composer card (host/environment readout, Git branch or worktree selector,
// and subscription quota summary with upward detail popover). Empty sections
// are omitted cleanly.
type WorkspaceOptions struct {
	Host        string
	HostIcon    *ui.SVG
	HostTitle   string
	OnHostClick func()
	Branch      SelectorOptions
	Quota       QuotaOptions
}

func hasToolbarSelectors(o ToolbarOptions) bool {
	return len(o.Permissions.Choices) > 0 || len(o.Model.Choices) > 0 || len(o.Effort.Choices) > 0
}

func hasToolbarExecution(o ToolbarOptions) bool {
	return len(o.Execution.Models) > 0 || len(o.Execution.Permissions) > 0
}

func hasPinnedPlanAction(state *State, actions []ToolbarAction) bool {
	if state == nil || len(state.PinnedActions) == 0 || len(actions) == 0 {
		return false
	}
	for _, a := range actions {
		if a.IsPlanMode && a.Pinnable && a.ID != "" && state.IsActionPinned(a.ID) {
			return true
		}
	}
	return false
}

func actionIsActive(state *State, a ToolbarAction) bool {
	if a.IsPlanMode {
		return state != nil && state.PlanMode
	}
	return a.Toggle && a.Active
}

func invokeToolbarAction(state *State, o Options, a ToolbarAction) {
	if a.IsPlanMode {
		state.PlanMode = !state.PlanMode
		if o.OnPlanModeChange != nil {
			o.OnPlanModeChange(state.PlanMode)
		}
	}
	if o.Toolbar.OnAction != nil && a.ID != "" {
		o.Toolbar.OnAction(a.ID)
	}
}

func renderPlusMenu(c *ui.Context, state *State, o Options, palette composerPalette, reduced bool) {
	if len(o.Toolbar.Actions) == 0 {
		state.plusMenuOpen = false
		return
	}
	disabled := o.Disabled || o.ReadOnly
	if disabled {
		state.plusMenuOpen = false
	}
	label := i18n.Text(c, "composerPlusMenuLabel", nil)
	c.Key("plus-menu")
	plusBtn := button.IconButton(c, label, icons.Plus(), button.ButtonStyle{
		Variant:      button.Quiet,
		Size:         button.Small,
		IconOnly:     true,
		Disabled:     disabled,
		ReduceMotion: reduced,
	}).HasPopup(ui.PopupMenu).Expanded(state.plusMenuOpen)
	if !state.plusMenuOpen {
		plusBtn.Tooltip(label)
	}
	if state.plusMenuOpen && !plusBtn.IsDisabled() {
		plusBtn.Background(c.Theme().SurfacePressed)
	}
	if !disabled {
		plusBtn.OnClick(func() {
			state.plusMenuOpen = !state.plusMenuOpen
		})
	}

	winW, _ := c.Size()
	panelW := plusMenuWidth
	if winW > 0 {
		panelW = min(panelW, max(float32(180), winW-24))
	}
	surface.PopoverWith(c, plusBtn, &state.plusMenuOpen, surface.PopoverOptions{
		Placement:  surface.PopoverAboveStart,
		Width:      panelW,
		MaxHeight:  380,
		NoPadding:  true,
		Appearance: o.Appearance,
	}, func() {
		t := c.Theme()
		ui.Column(c).FillWidth().MinWidth(0).Padding(6).Gap(2).Children(func() {
			group := ""
			seenKeys := make(map[string]int, len(o.Toolbar.Actions))
			for i, a := range o.Toolbar.Actions {
				if a.Group != group {
					group = a.Group
					if group != "" {
						topPad := float32(6)
						if i == 0 {
							topPad = 2
						}
						c.Key(fmt.Sprintf("plus-group-%d", i))
						ui.Text(c, group).
							FontSize(11).FontWeight(600).TextColor(t.TextMuted).
							Padding(topPad, 10, 2, 10).SingleLine()
					}
				}
				rowKey := a.ID
				if rowKey == "" {
					rowKey = fmt.Sprintf("action-%d", i)
				}
				seenKeys[rowKey]++
				if seenKeys[rowKey] > 1 {
					rowKey = fmt.Sprintf("%s-%d", rowKey, seenKeys[rowKey])
				}
				c.Key("plus-row-" + rowKey)
				renderPlusMenuRow(c, state, o, a, palette)
			}
		})
	})
}

func renderPlusMenuRow(c *ui.Context, state *State, o Options, a ToolbarAction, palette composerPalette) {
	t := c.Theme()
	rowDisabled := o.Disabled || o.ReadOnly || a.Disabled
	active := actionIsActive(state, a)
	pinned := a.Pinnable && a.ID != "" && state.IsActionPinned(a.ID)

	row := ui.Row(c).FillWidth().MinWidth(0).MinHeight(34).Radius(6).Padding(2, 5, 2, 4).
		AlignItems(ui.Center).Gap(4)
	rowHovered := !rowDisabled && (row.Hovered() || row.FocusWithin())
	switch {
	case rowHovered:
		row.Background(palette.rowHoverBg)
	case active && !rowDisabled:
		if a.IsPlanMode {
			row.Background(palette.planFill)
		} else {
			row.Background(t.Accent.Alpha(.09))
		}
	}

	row.Children(func() {
		c.Key("action")
		mainBtn := ui.ButtonBase(c).Grow(1).MinWidth(0).MinHeight(28).Padding(4, 6).Radius(5).
			Background(ui.Transparent).
			AlignItems(ui.Center).Gap(8).Label(a.Label).Disabled(rowDisabled)
		if a.Toggle || a.IsPlanMode {
			mainBtn.AccessSelected(active)
		}
		if rowDisabled {
			mainBtn.Opacity(.5)
		} else {
			mainBtn.Cursor(ui.CursorPointer)
		}
		iconColor := t.TextMuted
		if a.IsPlanMode && active {
			iconColor = palette.planText
		} else if active {
			iconColor = t.Accent
		} else if !rowDisabled && (mainBtn.Hovered() || mainBtn.Focused()) {
			iconColor = t.Text
		}

		mainBtn.Children(func() {
			if a.Icon != nil {
				ui.Icon(c, a.Icon).Size(15, 15).TextColor(iconColor).Shrink(0).AccessHidden(true)
			}
			ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).Children(func() {
					labelWeight := 400
					if active {
						labelWeight = 500
					}
					ui.Text(c, a.Label).Grow(1).MinWidth(0).FontSize(13).FontWeight(labelWeight).
						TextColor(t.Text).SingleLine().Ellipsis("…").AccessHidden(true)
					if a.Shortcut != "" {
						ui.Text(c, a.Shortcut).FontSize(11).TextColor(t.TextMuted).
							SingleLine().Shrink(0).AccessHidden(true)
					}
				})
				if a.Description != "" {
					ui.Text(c, a.Description).FontSize(11).TextColor(t.TextMuted).
						SingleLine().Ellipsis("…").AccessHidden(true)
				}
			})
			if active {
				checkColor := t.Accent
				if a.IsPlanMode {
					checkColor = palette.planText
				}
				ui.Icon(c, icons.Check()).Size(13, 13).TextColor(checkColor).Shrink(0).AccessHidden(true)
			}
		})
		if !rowDisabled {
			mainBtn.OnClick(func() {
				invokeToolbarAction(state, o, a)
				state.plusMenuOpen = false
			})
		}

		if a.Pinnable && a.ID != "" {
			c.Key("pin")
			pinLabel := i18n.Text(c, "composerPinAction", map[string]any{"label": a.Label})
			if pinned {
				pinLabel = i18n.Text(c, "composerUnpinAction", map[string]any{"label": a.Label})
			}
			pinDisabled := o.Disabled || o.ReadOnly
			pinBtn := ui.ButtonBase(c).Size(24, 24).Shrink(0).Radius(5).
				Background(ui.Transparent).
				AlignItems(ui.Center).Justify(ui.Center).
				Label(pinLabel).Tooltip(pinLabel).AccessSelected(pinned).Disabled(pinDisabled)
			if !pinDisabled {
				pinBtn.Cursor(ui.CursorPointer)
			}
			pinHovered := !pinDisabled && (pinBtn.Hovered() || pinBtn.Focused())
			pinIcon := icons.Pin()
			pinColor := t.TextMuted
			switch {
			case pinned && pinHovered:
				pinIcon = icons.PinOff()
				pinColor = t.Accent
				if a.IsPlanMode {
					pinColor = palette.planText
				}
				pinBtn.Background(t.Text.Alpha(.09))
			case pinned:
				pinColor = t.Accent
				if a.IsPlanMode {
					pinColor = palette.planText
				}
				pinBtn.Background(pinColor.Alpha(.12))
			case pinHovered:
				pinColor = t.Text
				pinBtn.Background(t.Text.Alpha(.08))
			case rowHovered:
				pinColor = t.TextMuted
			default:
				pinColor = t.TextMuted.Alpha(.42)
			}
			pinBtn.Children(func() {
				ui.Icon(c, pinIcon).Size(13, 13).TextColor(pinColor).AccessHidden(true)
			})
			if !pinDisabled {
				actionID := a.ID
				pinBtn.OnClick(func() {
					state.TogglePinAction(actionID)
					if o.Toolbar.OnPinnedChange != nil {
						o.Toolbar.OnPinnedChange(slices.Clone(state.PinnedActions))
					}
				})
			}
		}
	})
}

func renderPinnedActions(c *ui.Context, state *State, o Options, palette composerPalette, narrow, reduced bool) {
	if len(state.PinnedActions) == 0 || len(o.Toolbar.Actions) == 0 {
		return
	}
	byID := make(map[string]ToolbarAction, len(o.Toolbar.Actions))
	for _, a := range o.Toolbar.Actions {
		if a.ID != "" && a.Pinnable {
			if _, exists := byID[a.ID]; !exists {
				byID[a.ID] = a
			}
		}
	}
	seen := make(map[string]bool, len(state.PinnedActions))
	for _, id := range state.PinnedActions {
		if id == "" || seen[id] {
			continue
		}
		a, ok := byID[id]
		if !ok {
			continue
		}
		seen[id] = true
		c.Key("pinned-" + id)
		renderPinnedActionButton(c, state, o, a, palette, narrow, reduced)
	}
}

func renderPinnedActionButton(c *ui.Context, state *State, o Options, a ToolbarAction, palette composerPalette, narrow, reduced bool) {
	t := c.Theme()
	disabled := o.Disabled || o.ReadOnly || a.Disabled
	active := actionIsActive(state, a)

	short := a.ShortLabel
	if short == "" {
		short = a.Label
	}
	tip := a.Label
	if a.Shortcut != "" {
		tip += " (" + a.Shortcut + ")"
	}
	iconOnly := narrow && a.Icon != nil

	radius := c.Theme().Radius
	if active {
		radius = toolbarControlHeight / 2
	}
	b := ui.ButtonBase(c).Height(toolbarControlHeight).Shrink(0).Radius(radius).
		AlignItems(ui.Center).Justify(ui.Center).Gap(4).
		Label(a.Label).Tooltip(tip).Disabled(disabled)
	if a.Toggle || a.IsPlanMode {
		b.Selected(active)
	}
	if iconOnly {
		b.Width(toolbarControlHeight).Padding(0)
	} else {
		b.Padding(0, 8)
	}

	var bg, border, fg ui.Color
	switch {
	case a.IsPlanMode && active:
		bg = palette.planFill
		if !disabled {
			if b.Pressed() {
				bg = palette.planPress
			} else if b.Hovered() {
				bg = palette.planHover
			}
		}
		border = palette.planBorder
		fg = palette.planText
	case active:
		bg = t.Accent.Alpha(.10)
		if !disabled {
			if b.Pressed() {
				bg = t.Accent.Alpha(.20)
			} else if b.Hovered() {
				bg = t.Accent.Alpha(.15)
			}
		}
		border = t.Accent.Alpha(.26)
		fg = t.Text.Mix(t.Accent, .64)
	default:
		fg = t.TextMuted
		if !disabled {
			if b.Pressed() {
				bg = t.SurfacePressed
				fg = t.Text
			} else if b.Hovered() || b.Focused() {
				bg = t.SurfaceHover
				fg = t.Text
			}
		}
	}
	b.Background(bg).TextColor(fg)
	if border.A > 0 {
		b.Border(1, border)
	}
	if disabled {
		b.Opacity(.5)
	}

	b.Children(func() {
		if a.Icon != nil {
			ui.Icon(c, a.Icon).Size(theme.IconSmall, theme.IconSmall).TextColor(fg).Shrink(0).AccessHidden(true)
		}
		if !iconOnly {
			weight := 400
			if active {
				weight = 500
			}
			ui.Text(c, short).FontSize(theme.FontCaption).FontWeight(weight).
				TextColor(fg).SingleLine().Shrink(0).AccessHidden(true)
		}
	})
	if !disabled {
		b.OnClick(func() {
			invokeToolbarAction(state, o, a)
		})
	}
	_ = reduced
}

func renderToolbarSelector(
	c *ui.Context,
	key string,
	sel SelectorOptions,
	query *string,
	defaultLabel string,
	defaultSearchPlaceholder string,
	maxW float32,
	disabled bool,
	appearance *theme.Appearance,
) {
	if len(sel.Choices) == 0 {
		if query != nil {
			*query = ""
		}
		return
	}
	label := sel.Label
	if label == "" {
		label = defaultLabel
	}
	searchPlaceholder := sel.SearchPlaceholder
	if searchPlaceholder == "" {
		searchPlaceholder = defaultSearchPlaceholder
	}
	effectiveDisabled := disabled || sel.Disabled
	selected := sel.Value
	opts := picker.SelectOptions{
		Variant:           picker.SelectMinimal,
		Placement:         picker.SelectAboveStart,
		PopupWidth:        sel.PopupWidth,
		PopupMaxHeight:    sel.PopupMaxHeight,
		Label:             label,
		Placeholder:       sel.Placeholder,
		SearchPlaceholder: searchPlaceholder,
		Disabled:          effectiveDisabled,
		Appearance:        appearance,
		OnChange: func() {
			if sel.OnChange != nil {
				sel.OnChange(selected)
			}
		},
	}
	if sel.Searchable && query != nil {
		opts.Query = query
		opts.PopupSearch = true
	}
	c.Key(key)
	wrap := ui.Row(c).MinWidth(0).Shrink(1).AlignItems(ui.Center)
	if maxW > 0 {
		wrap.MaxWidth(maxW)
	}
	wrap.Children(func() {
		c.Key("select")
		picker.Select(c, &selected, sel.Choices, opts)
	})
}

func renderContextCapacity(c *ui.Context, o Options) {
	if o.Toolbar.Context.State == nil {
		return
	}
	if o.Disabled {
		o.Toolbar.Context.State.Close()
	}
	c.Key("context-capacity-wrap")
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Disabled(o.Disabled).Children(func() {
		meter.ContextCapacityWith(c, o.Toolbar.Context.State, meter.ContextCapacityOptions{
			Read:            o.Toolbar.Context.Read,
			Compaction:      o.Toolbar.Context.Compaction,
			OnCompact:       o.Toolbar.Context.OnCompact,
			CompactDisabled: o.Toolbar.Context.CompactDisabled,
			Compacting:      o.Toolbar.Context.Compacting,
			Buffer:          o.Toolbar.Context.Buffer,
			ReserveLabel:    o.Toolbar.Context.ReserveLabel,
			ReduceMotion:    o.Toolbar.Context.ReduceMotion,
			Compact:         true,
			Placement:       surface.PopoverAboveEnd,
			Appearance:      o.Appearance,
		})
	})
}

func hasWorkspaceFooter(w WorkspaceOptions) bool {
	return w.Host != "" || len(w.Branch.Choices) > 0 || w.Quota.Label != ""
}

func renderWorkspaceFooter(c *ui.Context, state *State, o Options, narrow, reduced bool) {
	w := o.Workspace
	if !hasWorkspaceFooter(w) {
		state.quotaPopoverOpen = false
		return
	}
	t := c.Theme()

	row := ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8)
	if narrow {
		row.Wrap().Gap(4).Justify(ui.SpaceBetween)
	}
	row.Children(func() {
		if w.Host != "" || len(w.Branch.Choices) > 0 {
			c.Key("workspace-left")
			left := ui.Row(c).MinWidth(0).Shrink(1).AlignItems(ui.Center).Gap(6)
			left.Children(func() {
				if w.Host != "" {
					renderWorkspaceHost(c, w, o.Disabled, reduced)
				}
				if w.Host != "" && len(w.Branch.Choices) > 0 {
					ui.Text(c, "·").FontSize(theme.FontCaption).TextColor(t.TextMuted.Alpha(.45)).
						Shrink(0).AccessHidden(true)
				}
				if len(w.Branch.Choices) > 0 {
					branchMaxW := float32(220)
					if narrow {
						branchMaxW = 156
					}
					c.Key("workspace-branch-row")
					ui.Row(c).MinWidth(0).Shrink(1).Height(footerControlHeight).AlignItems(ui.Center).Gap(3).Children(func() {
						ui.Icon(c, icons.GitBranch()).Size(13, 13).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
						renderToolbarSelector(
							c,
							"workspace-branch",
							w.Branch,
							&state.branchQuery,
							i18n.Text(c, "composerBranchLabel", nil),
							i18n.Text(c, "composerBranchSearch", nil),
							branchMaxW,
							o.Disabled || o.ReadOnly,
							o.Appearance,
						)
					})
				}
			})
		}

		if !narrow {
			ui.Spacer(c).MinWidth(4)
		}

		if w.Quota.Label != "" {
			renderWorkspaceQuota(c, state, o, reduced)
		} else {
			state.quotaPopoverOpen = false
		}
	})
}

func renderWorkspaceHost(c *ui.Context, w WorkspaceOptions, disabled, reduced bool) {
	t := c.Theme()
	icon := w.HostIcon
	if icon == nil {
		icon = icons.Server()
	}
	tip := w.HostTitle
	if tip == "" {
		tip = w.Host
	}
	c.Key("workspace-host")
	if w.OnHostClick != nil {
		b := ui.ButtonBase(c).Height(footerControlHeight).MinWidth(0).Shrink(1).Radius(6).
			Padding(0, 6).AlignItems(ui.Center).Gap(5).
			Label(w.Host).Tooltip(tip).Disabled(disabled)
		fg := t.TextMuted
		if !disabled {
			b.Cursor(ui.CursorPointer)
			if b.Pressed() {
				b.Background(t.SurfacePressed)
				fg = t.Text
			} else if b.Hovered() || b.Focused() {
				b.Background(t.SurfaceHover)
				fg = t.Text
			}
		} else {
			b.Opacity(.5)
		}
		b.Children(func() {
			ui.Icon(c, icon).Size(13, 13).TextColor(fg).Shrink(0).AccessHidden(true)
			ui.Text(c, w.Host).MinWidth(0).FontSize(theme.FontCaption).TextColor(fg).SingleLine().Ellipsis("…").AccessHidden(true)
		})
		if !disabled {
			b.OnClick(w.OnHostClick)
		}
		_ = reduced
		return
	}

	ui.Row(c).MinWidth(0).Shrink(1).Height(footerControlHeight).AlignItems(ui.Center).Gap(5).
		Tooltip(tip).Children(func() {
		ui.Icon(c, icon).Size(13, 13).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
		ui.Text(c, w.Host).MinWidth(0).FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine().Ellipsis("…")
	})
}

func quotaHasDetail(q QuotaOptions) bool {
	return len(q.Entries) > 0 || q.DetailMeta != "" || q.Footnote != "" || q.OnRefresh != nil
}

func renderWorkspaceQuota(c *ui.Context, state *State, o Options, reduced bool) {
	q := o.Workspace.Quota
	t := c.Theme()
	icon := q.Icon
	if icon == nil {
		icon = icons.Gauge()
	}

	tone := t.TextMuted
	switch {
	case q.Critical:
		tone = t.Danger
	case q.Warning:
		tone = t.Warning
	}

	if !quotaHasDetail(q) {
		state.quotaPopoverOpen = false
		c.Key("workspace-quota-readout")
		ui.Row(c).Shrink(0).Height(footerControlHeight).AlignItems(ui.Center).Gap(5).Children(func() {
			ui.Icon(c, icon).Size(13, 13).TextColor(tone).Shrink(0).AccessHidden(true)
			ui.Text(c, q.Label).FontSize(theme.FontCaption).TextColor(tone).SingleLine()
		})
		return
	}

	if o.Disabled {
		state.quotaPopoverOpen = false
	}

	c.Key("workspace-quota")
	trigger := ui.ButtonBase(c).Height(footerControlHeight).Shrink(0).Radius(6).
		Padding(0, 6).AlignItems(ui.Center).Gap(5).
		Label(q.Label).HasPopup(ui.PopupDialog).Expanded(state.quotaPopoverOpen).
		Disabled(o.Disabled)
	fg := tone
	if !o.Disabled {
		trigger.Cursor(ui.CursorPointer)
		switch {
		case state.quotaPopoverOpen || trigger.Pressed():
			trigger.Background(t.SurfacePressed)
			if !q.Warning && !q.Critical {
				fg = t.Text
			}
		case trigger.Hovered() || trigger.Focused():
			trigger.Background(t.SurfaceHover)
			if !q.Warning && !q.Critical {
				fg = t.Text
			}
		}
	} else {
		trigger.Opacity(.5)
	}
	trigger.Children(func() {
		ui.Icon(c, icon).Size(13, 13).TextColor(fg).Shrink(0).AccessHidden(true)
		ui.Text(c, q.Label).FontSize(theme.FontCaption).TextColor(fg).SingleLine().AccessHidden(true)
	})
	if !o.Disabled {
		trigger.OnClick(func() {
			state.quotaPopoverOpen = !state.quotaPopoverOpen
		})
	}

	winW, _ := c.Size()
	panelW := quotaPopoverWidth
	if winW > 0 {
		panelW = min(panelW, max(float32(180), winW-24))
	}
	surface.PopoverWith(c, trigger, &state.quotaPopoverOpen, surface.PopoverOptions{
		Placement:  surface.PopoverAboveEnd,
		Width:      panelW,
		Appearance: o.Appearance,
	}, func() {
		title := q.DetailTitle
		if title == "" {
			title = i18n.Text(c, "composerQuotaTitle", nil)
		}

		ui.Column(c).FillWidth().MinWidth(0).Padding(2, 2).Gap(10).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
					ui.Text(c, title).FontSize(13).FontWeight(600).TextColor(t.Text).SingleLine()
					if q.DetailMeta != "" {
						ui.Text(c, q.DetailMeta).FontSize(11).TextColor(t.TextMuted).SingleLine()
					}
				})
				if q.OnRefresh != nil {
					refreshLabel := i18n.Text(c, "composerQuotaRefresh", nil)
					c.Key("quota-refresh")
					button.IconButton(c, refreshLabel, icons.RefreshCw(), button.ButtonStyle{
						Variant:      button.Quiet,
						Size:         button.Small,
						IconOnly:     true,
						Disabled:     o.Disabled,
						ReduceMotion: reduced,
					}).Size(24, 24).Tooltip(refreshLabel).OnClick(q.OnRefresh)
				}
			})

			for i, entry := range q.Entries {
				c.Key(fmt.Sprintf("quota-entry-%d", i))
				renderQuotaEntry(c, entry)
			}

			if q.Footnote != "" {
				ui.Text(c, q.Footnote).FontSize(11).TextColor(t.TextMuted)
			}
		})
	})
}

func renderQuotaEntry(c *ui.Context, entry QuotaEntry) {
	t := c.Theme()
	valColor := t.Text
	fillColor := t.Accent
	switch {
	case entry.Critical:
		valColor = t.Danger
		fillColor = t.Danger
	case entry.Warning:
		valColor = t.Warning
		fillColor = t.Warning
	}
	ui.Column(c).FillWidth().MinWidth(0).Gap(4).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, entry.Label).Grow(1).MinWidth(0).FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine()
			ui.Text(c, entry.Value).FontSize(theme.FontCaption).FontWeight(500).TextColor(valColor).SingleLine().Shrink(0)
		})
		if entry.ShowBar && !math.IsNaN(entry.UsedRatio) && !math.IsInf(entry.UsedRatio, 0) {
			clamped := float32(min(1, max(0, entry.UsedRatio)))
			trackColor := t.Border.Alpha(.55)
			ui.Box(c).FillWidth().Height(4).Draw(func(p *ui.Painter, r ui.Rect) {
				if r.W <= 0 || r.H <= 0 {
					return
				}
				p.Fill(r, trackColor, 2)
				if clamped <= 0 {
					return
				}
				fillW := min(r.W, max(r.H, r.W*clamped))
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: fillW, H: r.H}, fillColor, 2)
			})
		}
		if entry.ResetAt != "" {
			ui.Text(c, entry.ResetAt).FontSize(11).TextColor(t.TextMuted).SingleLine()
		}
	})
}
