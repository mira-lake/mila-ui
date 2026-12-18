// Package badgeexamples contains canonical, compilable Mila UI badge usage examples.
package badgeexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/menubar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

// Model holds host-owned state for badge examples.
type Model struct {
	Unread      *ui.Signal[int]
	HasUnread   *ui.Signal[bool]
	Count       *ui.Signal[int]
	ShowUnread  *ui.Signal[bool]
	ShowZero    *ui.Signal[bool]
	CLIPresence *ui.Signal[badge.BadgePresence]
	OpenMenuID  *ui.Signal[string]
	Folder      *ui.Signal[string]
}

// Badge01 demonstrates a numeric count badge with overflow capping and an inline text badge.
//
//mila:example Badge-01
func Badge01(state *Model) {
	// Initialize state.Unread with ui.NewSignal(12) on the owning model.
	badge.Box(state.Unread.Get, badge.Options{
		Max:  99,
		Tone: func() badge.Tone { return badge.Brand },
		Size: badge.Medium,
	}, func() {
		ui.Icon(icons.Mail()).Style(style.Width(20), style.Height(20))
	})
	badge.Text("NEW", badge.Options{
		Tone: func() badge.Tone { return badge.Accent },
	})
}

// Badge02 demonstrates a dot notification badge and an inline status presence badge.
//
//mila:example Badge-02
func Badge02(state *Model) {
	// Initialize state.HasUnread with ui.NewSignal(true) on the owning model.
	badge.Box(0, badge.Options{
		Dot:       true,
		Invisible: func() bool { return !state.HasUnread.Get() },
		Tone:      func() badge.Tone { return badge.Danger },
		Size:      badge.Medium,
	}, func() {
		ui.Icon(icons.Bell()).Style(style.Width(20), style.Height(20))
	})
	badge.StatusBadge("Regional Gateway", badge.Options{
		Presence: func() badge.BadgePresence { return badge.PresenceOnline },
	})
}

// Badge03 demonstrates dynamic badge visibility and zero-value display control.
//
//mila:example Badge-03
func Badge03(state *Model) {
	// Initialize state.Count, state.ShowUnread, and state.ShowZero on the owning model.
	badge.Box(state.Count.Get, badge.Options{
		ShowZero:  state.ShowZero.Peek(),
		Invisible: func() bool { return !state.ShowUnread.Get() },
		Tone:      func() badge.Tone { return badge.Accent },
		Size:      badge.Medium,
	}, func() {
		ui.Icon(icons.Mail()).Style(style.Width(20), style.Height(20))
	})
	toggle.Switch(state.ShowUnread, toggle.SwitchOptions{
		Label: prop.Str("Show unread count"),
	})
}

// Badge04 demonstrates badges with explicit custom colors.
//
//mila:example Badge-04
func Badge04() {
	iconTile := func(glyph *ui.SVG) func() {
		return func() {
			ui.Icon(glyph).Style(style.Width(20), style.Height(20))
		}
	}
	badge.Box(8, badge.Options{
		Color: func() style.Color { return style.Hex("#93c5fd") },
		Size:  badge.Medium,
	}, iconTile(icons.Folder()))
	badge.Box(2, badge.Options{
		Color: func() style.Color { return style.Hex("#68b86c") },
		Size:  badge.Medium,
	}, iconTile(icons.Calendar()))
	badge.Box(1, badge.Options{
		Color: func() style.Color { return style.Hex("#dc3545") },
		Size:  badge.Medium,
	}, iconTile(icons.TriangleAlert()))
}

// Badge05 demonstrates presence avatars for services and collaborators.
//
//mila:example Badge-05
func Badge05(state *Model) {
	// Initialize state.CLIPresence with ui.NewSignal(badge.PresenceOnline) on the owning model.
	badge.PresenceAvatar("claude-code CLI", badge.PresenceAvatarOptions{
		Icon:     icons.Terminal,
		Shape:    badge.AvatarTile,
		TileTint: theme.Color(func(tok *theme.Tokens) style.Color { return tok.Accent.Teal.Mark }),
		Presence: state.CLIPresence.Get,
	})
	badge.PresenceAvatar("Aniseed Alpha", badge.PresenceAvatarOptions{
		Shape:    badge.AvatarCircle,
		Presence: func() badge.BadgePresence { return badge.PresenceOnline },
	})
}

// Badge06 demonstrates integrating badge items into a menu bar and a sidebar tree.
//
//mila:example Badge-06
func Badge06(state *Model, mailGroups []menu.MenuGroup, handleMailAction func(string)) {
	// Initialize state.OpenMenuID, state.Folder, and state.Unread on the owning model.
	menubar.MenuBar(state.OpenMenuID, func() []menubar.MenuBarMenu {
		return []menubar.MenuBarMenu{{
			ID:     "mail",
			Label:  "Mail",
			Icon:   icons.Mail(),
			Groups: mailGroups,
			Badge:  &badge.Item{Count: state.Unread.Get(), Tone: badge.Accent},
		}}
	}, menubar.Options{
		Label:    prop.Str("Mail bar"),
		OnAction: handleMailAction,
	})
	sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
		return []sidebar.SidebarNode{{
			ID:        "inbox",
			Label:     "Inbox",
			Icon:      icons.Inbox(),
			IconBadge: &badge.Item{Count: state.Unread.Get(), Tone: badge.Accent},
		}}
	}, sidebar.Options{
		Label:      prop.Str("Mail folders"),
		SelectedID: state.Folder.Get,
		OnSelect:   state.Folder.Set,
	}).Style(style.Width(248), style.Height(156))
}
