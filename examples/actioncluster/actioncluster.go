// Package actionclusterexamples contains canonical, compilable Mila UI action cluster usage examples.
package actionclusterexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// FanModel holds host-owned state for ActionCluster01.
type FanModel struct {
	Open *ui.Signal[bool]
}

// CornerModel holds host-owned state for ActionCluster02.
type CornerModel struct {
	Open        *ui.Signal[bool]
	NoteVisible *ui.Signal[bool]
	TermVisible *ui.Signal[bool]
}

// RailModel holds host-owned state for ActionCluster03.
type RailModel struct {
	HeaderOpen *ui.Signal[bool]
	Compact    *ui.Signal[bool]
	Refresh    *ui.Signal[bool]
	KeepAlive  *ui.Signal[bool]
	BotOpen    *ui.Signal[bool]
	BotBuildOn *ui.Signal[bool]
	BotTestOn  *ui.Signal[bool]
	BotAlertOn *ui.Signal[bool]
}

// ActionCluster01 demonstrates a floating circular trigger expanding in an upward fan.
//
//mila:example ActionCluster-01
func ActionCluster01(model *FanModel, handleAction func(string)) {
	// Floating circular trigger expanding with liquid metaball adhesion.
	actioncluster.Cluster(model.Open, []actioncluster.Item{
		{ID: "new-file", Label: "New file", Icon: icons.FilePlus()},
		{ID: "add-image", Label: "Add image", Icon: icons.Image()},
		{ID: "new-folder", Label: "New folder", Icon: icons.FolderPlus()},
	}, actioncluster.Options{
		Label:    prop.Str("Quick actions"),
		Layout:   actioncluster.LayoutFanUp,
		Size:     actioncluster.SizeMedium,
		OnSelect: handleAction,
	})
}

// ActionCluster02 demonstrates a bottom-right quadrant action cluster with single-key shortcuts.
//
//mila:example ActionCluster-02
func ActionCluster02(model *CornerModel, handleQuickTool func(string)) {
	// Bottom-right 90-degree quadrant with single-key shortcuts and controlled open state.
	actioncluster.Cluster(model.Open, func() []actioncluster.Item {
		return []actioncluster.Item{
			{ID: "note", Label: "Quick note", Icon: icons.StickyNote(), Shortcut: "1", Active: model.NoteVisible.Get()},
			{ID: "term", Label: "Open terminal", Icon: icons.Terminal(), Shortcut: "2", Active: model.TermVisible.Get()},
			{ID: "task", Label: "New task", Icon: icons.ListPlus(), Shortcut: "3"},
		}
	}, actioncluster.Options{
		Label:    prop.Str("Quick tools"),
		Layout:   actioncluster.LayoutCornerTopLeft,
		OnSelect: handleQuickTool,
	})
}

// ActionCluster03 demonstrates stacked maintenance and guard-bot rails with live status dots.
//
//mila:example ActionCluster-03
func ActionCluster03(model *RailModel, toggleSessionTool, toggleGuardBot func(string)) {
	// Maintenance stack: fixed top-right drop rail with independent controlled open state.
	actioncluster.Cluster(model.HeaderOpen, func() []actioncluster.Item {
		return []actioncluster.Item{
			{ID: "compact", Label: "Compact context", Icon: icons.Minimize2(), Active: model.Compact.Get(), KeepOpen: true},
			{ID: "refresh", Label: "Refresh cache", Icon: icons.RefreshCw(), Active: model.Refresh.Get(), KeepOpen: true},
			{ID: "keepalive", Label: "Auto keep-alive", Icon: icons.Sparkles(), Active: model.KeepAlive.Get(), KeepOpen: true},
		}
	}, actioncluster.Options{
		Label:    prop.Str("Session tools"),
		Icon:     icons.SlidersHorizontal,
		Layout:   actioncluster.LayoutLineDown,
		Size:     actioncluster.SizeSmall,
		OnSelect: toggleSessionTool,
	})

	// Guard bot stack: upward rail with live status indicators, pulse, and independent open state.
	botStatus := func(on bool, tone actioncluster.StatusTone) actioncluster.StatusTone {
		if on {
			return tone
		}
		return actioncluster.StatusNone
	}
	actioncluster.Cluster(model.BotOpen, func() []actioncluster.Item {
		return []actioncluster.Item{
			{ID: "build-guard", Label: "Build guard", Icon: icons.ShieldCheck(), Active: model.BotBuildOn.Get(), Status: botStatus(model.BotBuildOn.Get(), actioncluster.StatusSuccess), Pulse: model.BotBuildOn.Get(), KeepOpen: true},
			{ID: "test-watcher", Label: "Test watcher", Icon: icons.Activity(), Active: model.BotTestOn.Get(), Status: botStatus(model.BotTestOn.Get(), actioncluster.StatusInfo), Pulse: model.BotTestOn.Get(), KeepOpen: true},
			{ID: "alert-guard", Label: "Alert guard", Icon: icons.Bell(), Active: model.BotAlertOn.Get(), Status: botStatus(model.BotAlertOn.Get(), actioncluster.StatusWarning), Pulse: model.BotAlertOn.Get(), KeepOpen: true},
		}
	}, actioncluster.Options{
		Label:    prop.Str("Guard bots"),
		Icon:     icons.Bot,
		Layout:   actioncluster.LayoutLineUp,
		Size:     actioncluster.SizeSmall,
		OnSelect: toggleGuardBot,
	})
}
