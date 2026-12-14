package workbench

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
)

const (
	launchModeChat = "chat"
	launchModeCLI  = "cli"

	launchCLIKindAgent = "agent"
	launchCLIKindShell = "shell"
)

// The segmented selection and its integrated menu share one CLI choice.
type launchModeControl struct {
	selected, kind *ui.Signal[string]
	menuOpen       *ui.Signal[bool]
}

func newLaunchModeControl(mode, kind string) launchModeControl {
	return launchModeControl{ui.NewSignal(mode), ui.NewSignal(kind), ui.NewSignal(false)}
}

func (m launchModeControl) render(locale string, reduced bool, changed func(mode, kind string)) {
	menuLabel := wbText(locale, "CLI 运行模式", "CLI mode")
	renderMenu := func(parts *ui.MenuParts) {
		agent := ui.NewMemo(func() bool { return m.kind.Get() == launchCLIKindAgent })
		shell := ui.NewMemo(func() bool { return m.kind.Get() == launchCLIKindShell })
		menu.BuildPopup(parts, []menu.MenuGroup{{
			ID: "cli-mode",
			Items: []menu.Entry{
				{ID: launchCLIKindAgent, Label: "CLI", Icon: icons.Terminal(), Selected: agent},
				{ID: launchCLIKindShell, Label: "Shell", Icon: icons.Terminal(), Selected: shell},
			},
		}}, menu.Options{
			Label: prop.Str(menuLabel), Placement: menu.MenuBelowEnd, Width: 132,
			OnAction: func(id string) {
				m.menuOpen.Set(false)
				m.selected.Set(launchModeCLI)
				m.kind.Set(id)
				changed(launchModeCLI, id)
			},
		}, true)
	}
	wbWithReduced(reduced, func() {
		segmented.Segmented(m.selected, func() []segmented.SegmentOption {
			label := "CLI"
			if m.kind.Get() == launchCLIKindShell {
				label = "Shell"
			}
			return []segmented.SegmentOption{
				{ID: launchModeChat, Label: wbText(locale, "对话", "Chat"), Width: 60},
				{ID: launchModeCLI, Label: label, Width: 60, MenuOpen: m.menuOpen, MenuLabel: menuLabel, RenderMenu: renderMenu},
			}
		}, segmented.Options{
			Label: wbProp(locale, "启动方式", "Launch mode"), Size: button.Compact,
			OnChange: func(id string) { changed(id, m.kind.Peek()) },
		}).Key("wb-launch-mode")
	})
}

func (m launchModeControl) prompt(locale string) composer.Options {
	isChat := func() bool { return m.selected.Get() == launchModeChat }
	return composer.Options{
		Label: wbProp(locale, "新会话输入框", "New session prompt"),
		Placeholder: func() string {
			if m.selected.Get() == launchModeChat {
				return wbText(locale, "输入首条消息，或按 @ 引用文件、/ 调用命令…", "Type your first message, or use @ for files and / for commands…")
			}
			if m.kind.Get() == launchCLIKindShell {
				return wbText(locale, "输入首条终端命令，或直接按 Enter 进入 Shell…", "Enter an initial shell command, or press Enter to open shell…")
			}
			return wbText(locale, "输入首条指令，或直接按 Enter 启动 CLI…", "Enter an initial command, or press Enter to launch CLI…")
		},
		SubmitShortcut:     composer.SubmitEnter,
		SendModeVisibility: composer.SendModeHidden,
		MinLines:           2,
		MaxLines:           6,
		DisableExpand:      true,
		AllowEmptySubmit:   func() bool { return m.selected.Get() == launchModeCLI },
		Dock:               composer.DockOptions{ShowReferences: isChat},
		Attachments:        composer.AttachmentOptions{Enabled: isChat, InlineAnchors: isChat},
	}
}
