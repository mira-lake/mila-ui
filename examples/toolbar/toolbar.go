// Package toolbarexamples contains canonical, compilable Mila UI toolbar usage examples.
package toolbarexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

// Host holds host-owned toolbar state and callbacks for toolbar examples.
type Host struct {
	Bar            toolbar.State
	Overview       *ui.Signal[bool]
	TerminalOpen   *ui.Signal[bool]
	KeepAwake      *ui.Signal[bool]
	Target         *ui.Signal[string]
	RunnerPresence badge.BadgePresence
	AlertUnread    bool
	Dispatch       func(string)
}

// Toolbar01 demonstrates an adaptive grouped action toolbar with disabled and danger items.
//
//mila:example Toolbar-01
func Toolbar01(host *Host) {
	// Retain host.Bar (toolbar.State) on the owning host and call Dismiss on teardown.
	groups := []toolbar.Group{
		{ID: "session", Items: []toolbar.Item{
			{ID: "overview", Label: "Overview", Icon: icons.TableProperties()},
			{ID: "run-checks", Label: "Run checks", Icon: icons.Play(), ShowLabel: true},
		}},
		{ID: "workspace", Items: []toolbar.Item{
			{ID: "switch-branch", Label: "Switch branch", Icon: icons.GitBranch(), ShowLabel: true},
			{ID: "audit-policy", Label: "Audit policy", Icon: icons.Lock(), Disabled: true},
		}},
		{ID: "danger", Items: []toolbar.Item{
			{ID: "clear-cache", Label: "Clear cache", Icon: icons.Trash2(), ShowLabel: true, Danger: true},
		}},
	}
	toolbar.Toolbar(&host.Bar, groups, toolbar.Options{
		Label:    prop.Str("Workspace actions toolbar"),
		Size:     button.Medium,
		Chrome:   true,
		OnAction: host.Dispatch,
	})
}

// Toolbar02 demonstrates a compact right-aligned session toolbar with switches and a scoped shortcut.
//
//mila:example Toolbar-02
func Toolbar02(host *Host) {
	// host.Overview, host.TerminalOpen, and host.KeepAwake are boolean signals; call host.Bar.Dismiss() to close active menus.
	groups := []toolbar.Group{
		{ID: "view", Items: []toolbar.Item{
			{ID: "overview", Label: "Overview", Icon: icons.TableProperties(), Variant: toolbar.VariantSubtle, Checked: host.Overview},
		}},
		{ID: "tools", Items: []toolbar.Item{
			{ID: "terminal", Label: "Terminal", Icon: icons.Terminal(), Checked: host.TerminalOpen},
			{ID: "new-terminal", Label: "New terminal", Icon: icons.SquarePlus()},
			{ID: "run-task", Label: "Run task", Icon: icons.Play()},
			{ID: "open-folder", Label: "Open folder", Icon: icons.Folder()},
		}},
		{ID: "chat", Items: []toolbar.Item{
			{ID: "side-chat", Label: "Side chat", Icon: icons.MessageSquare(), Shortcut: &menu.MenuShortcut{Hint: "Ctrl+;", Modifiers: ui.Ctrl, Key: ui.KeySemicolon}},
		}},
		{ID: "power", Items: []toolbar.Item{
			{ID: "keep-awake", Label: "Keep computer awake", Description: "Only for this session", Checked: host.KeepAwake, Switch: true},
		}},
	}
	bar := toolbar.Toolbar(&host.Bar, groups, toolbar.Options{
		Label:    prop.Str("Session controls toolbar"),
		Size:     button.Small,
		Align:    toolbar.AlignEnd,
		OnAction: host.Dispatch,
	})
	bar.OnShortcut(ui.Ctrl, ui.KeySemicolon, func() {
		host.Dispatch("side-chat")
	})
}

// Toolbar03 demonstrates count, presence, and unread badges with an overflow summary dot.
//
//mila:example Toolbar-03
func Toolbar03(host *Host) {
	// Retain host.Bar (toolbar.State) on the owning host and call Dismiss on teardown.
	reviewBadge := badge.Item{Count: 3, Tone: badge.Brand, Label: "Pending reviews"}
	runnerBadge := badge.Item{
		Presence: host.RunnerPresence,
		Dot:      host.RunnerPresence != badge.PresenceNone,
		Anchor:   badge.BottomEnd,
		Overlap:  badge.Circular,
	}
	alertBadge := badge.Item{Dot: true, Invisible: !host.AlertUnread, Tone: badge.Danger}
	groups := []toolbar.Group{
		{ID: "triage", Items: []toolbar.Item{
			{ID: "reviews", Label: "Reviews", Icon: icons.MessageSquare(), ShowLabel: true, Badge: &reviewBadge},
			{ID: "runner", Label: "Runner health", Icon: icons.Server(), ShowLabel: true, IconBadge: &runnerBadge},
		}},
		{ID: "signals", Items: []toolbar.Item{
			{ID: "alerts", Label: "Alerts", Icon: icons.Bell(), IconBadge: &alertBadge},
		}},
	}
	toolbar.Toolbar(&host.Bar, groups, toolbar.Options{
		Label:           prop.Str("Operations badged toolbar"),
		OverflowSummary: toolbar.OverflowSummaryDot,
		Size:            button.Medium,
		Chrome:          true,
		OnAction:        host.Dispatch,
	})
}

// Toolbar04 demonstrates a pinned primary execution button alongside a submenu target selector.
//
//mila:example Toolbar-04
func Toolbar04(host *Host, targetMenuGroups []menu.MenuGroup) {
	// Retain host.Bar (toolbar.State) and host.Target on the owning host and call Dismiss on teardown.
	target := host.Target
	if target == nil {
		target = ui.NewSignal("Target: Staging")
	}
	groups := func() []toolbar.Group {
		return []toolbar.Group{
			{ID: "prepare", Items: []toolbar.Item{
				{ID: "format", Label: "Format config", Icon: icons.SlidersHorizontal(), ShowLabel: true},
				{ID: "target", Label: target.Get(), Icon: icons.Folder(), ShowLabel: true, Children: targetMenuGroups},
			}},
			{ID: "execute", Items: []toolbar.Item{
				{ID: "run-pipeline", Label: "Run pipeline", Icon: icons.Play(), ShowLabel: true, Pinned: true, Variant: toolbar.VariantPrimary},
			}},
		}
	}
	toolbar.Toolbar(&host.Bar, groups, toolbar.Options{
		Label:  prop.Str("Pipeline execution toolbar"),
		Size:   button.Medium,
		Chrome: true,
		OnAction: func(id string) {
			for _, g := range targetMenuGroups {
				for _, item := range g.Items {
					if item.ID == id {
						target.Set("Target: " + item.Label)
					}
				}
			}
			if host.Dispatch != nil {
				host.Dispatch(id)
			}
		},
	})
}
