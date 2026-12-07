package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const actionClusterBasePage = 812

var actionClusterIDs = [...]string{
	"action-cluster-fan",
	"action-cluster-corner",
	"action-cluster-rail",
}

type actionClusterDemo struct {
	// Form 0: centered fan & interactive parameter bench.
	FanOpen      bool
	LayoutKey    string
	SizeKey      string
	ShowShortcut bool
	HoverOpen    bool
	ReduceMotion bool
	FanLast      string
	FanCount     int

	// Form 1: bottom-right 90-degree corner cluster.
	CornerOpen     bool
	HoldWasPressed bool
	NoteVisible    bool
	TermVisible    bool
	TaskCount      int
	CornerLast     string

	// Form 2: fixed top-right vertical stack + floating guard bot rail.
	HeaderOpen     bool
	CompactContext bool
	WarmRefresh    bool
	KeepAlive      bool
	HeaderLast     string

	BotOpen    bool
	BotBuildOn bool
	BotTestOn  bool
	BotAlertOn bool
	BotLast    string
	code       exampleCodeCache[actionClusterCodeKey]
}

type actionClusterCodeKey struct {
	index        int
	layoutKey    string
	sizeKey      string
	showShortcut bool
	hoverOpen    bool
	reduceMotion bool
}

type actionClusterFamily struct {
	Forms, Modules [len(actionClusterIDs)]actionClusterDemo
}

func newActionClusterFamily() actionClusterFamily {
	makeBase := func() actionClusterDemo {
		return actionClusterDemo{
			LayoutKey:      "fan-up",
			SizeKey:        "medium",
			ShowShortcut:   false,
			TaskCount:      2,
			CompactContext: true,
			BotBuildOn:     true,
			BotAlertOn:     true,
		}
	}
	var fam actionClusterFamily
	for i := range actionClusterIDs {
		fam.Forms[i] = makeBase()
		fam.Modules[i] = makeBase()
	}
	return fam
}

func actionClusterCopy(locale, key string) string {
	return galleryText(locale, "actionCluster"+key)
}

func actionClusterItemLabel(locale, id string) string {
	switch id {
	case "new-file":
		return actionClusterCopy(locale, "ActNewFile")
	case "add-image":
		return actionClusterCopy(locale, "ActAddImage")
	case "new-folder":
		return actionClusterCopy(locale, "ActNewFolder")
	case "quick-note":
		return actionClusterCopy(locale, "CornerNote")
	case "open-terminal":
		return actionClusterCopy(locale, "CornerTerm")
	case "add-task":
		return actionClusterCopy(locale, "CornerTask")
	case "compact-context":
		return actionClusterCopy(locale, "HeaderCompact")
	case "refresh-cache":
		return actionClusterCopy(locale, "HeaderRefresh")
	case "auto-keepalive":
		return actionClusterCopy(locale, "HeaderKeepAlive")
	case "build-guard":
		return actionClusterCopy(locale, "BotBuild")
	case "test-watcher":
		return actionClusterCopy(locale, "BotTest")
	case "alert-guard":
		return actionClusterCopy(locale, "BotAlert")
	default:
		return id
	}
}

func actionClusterLayoutValue(key string) actioncluster.Layout {
	switch key {
	case "auto":
		return actioncluster.LayoutAuto
	case "corner-tl":
		return actioncluster.LayoutCornerTopLeft
	case "line-down":
		return actioncluster.LayoutLineDown
	case "line-up":
		return actioncluster.LayoutLineUp
	case "line-left":
		return actioncluster.LayoutLineLeft
	default:
		return actioncluster.LayoutFanUp
	}
}

func actionClusterLayoutGoName(key string) string {
	switch key {
	case "auto":
		return "actioncluster.LayoutAuto"
	case "corner-tl":
		return "actioncluster.LayoutCornerTopLeft"
	case "line-down":
		return "actioncluster.LayoutLineDown"
	case "line-up":
		return "actioncluster.LayoutLineUp"
	case "line-left":
		return "actioncluster.LayoutLineLeft"
	default:
		return "actioncluster.LayoutFanUp"
	}
}

func actionClusterSizeValue(key string) actioncluster.Size {
	switch key {
	case "small":
		return actioncluster.SizeSmall
	case "large":
		return actioncluster.SizeLarge
	default:
		return actioncluster.SizeMedium
	}
}

func actionClusterSizeGoName(key string) string {
	switch key {
	case "small":
		return "actioncluster.SizeSmall"
	case "large":
		return "actioncluster.SizeLarge"
	default:
		return "actioncluster.SizeMedium"
	}
}

func renderActionClusterPreview(c *ui.Context, index int) {
	tok := theme.TokensFor(c.Theme())
	surface := tok.Surface.Overlay
	border := tok.Border.Floating
	if tok.Mode == theme.AppearanceBlack {
		surface = tok.Surface.Canvas
		border = tok.Border.Control
	}
	triggerBorder := tok.Border.Control
	triggerInk := tok.Text.Primary
	box := ui.Box(c).FillWidth().Height(84).Radius(theme.TokensOf(c).Radius.Control).
		Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Hairline)
	box.DrawOver(func(p *ui.Painter, r ui.Rect) {
		cx := r.X + r.W*0.5
		cy := r.Y + r.H*0.5
		var trigger [2]float32
		var items [3][2]float32
		switch index {
		case 1:
			// Bottom-right 90-degree quadrant schematic.
			trigger = [2]float32{r.X + r.W - 22, r.Y + r.H - 20}
			items = [3][2]float32{
				{trigger[0], trigger[1] - 34},
				{trigger[0] - 24, trigger[1] - 24},
				{trigger[0] - 34, trigger[1]},
			}
		case 2:
			// Vertical drop rail schematic.
			trigger = [2]float32{cx, r.Y + 16}
			items = [3][2]float32{
				{cx, trigger[1] + 20},
				{cx, trigger[1] + 40},
				{cx, trigger[1] + 60},
			}
		default:
			// Symmetric fan arc schematic.
			trigger = [2]float32{cx, cy + 16}
			items = [3][2]float32{
				{cx - 28, cy - 6},
				{cx, cy - 18},
				{cx + 28, cy - 6},
			}
		}
		var path ui.Path
		for _, pt := range items {
			path.Reset().Circle(pt[0], pt[1], 9)
			p.FillPath(&path, surface)
			p.StrokePath(&path, 1, border)
		}
		path.Reset().Circle(trigger[0], trigger[1], 11)
		p.FillPath(&path, surface)
		p.StrokePath(&path, 1.2, triggerBorder)
		path.Reset().Cap(ui.RoundCap).
			MoveTo(trigger[0]-4, trigger[1]).LineTo(trigger[0]+4, trigger[1]).
			MoveTo(trigger[0], trigger[1]-4).LineTo(trigger[0], trigger[1]+4)
		p.StrokePath(&path, 1.4, triggerInk)
	})
}

func renderActionClusterFan(c *ui.Context, d *actionClusterDemo) {
	tok := theme.TokensFor(c.Theme())
	locale := c.Locale()

	sc := func(k string) string {
		if d.ShowShortcut {
			return k
		}
		return ""
	}
	items := []actioncluster.Item{
		{ID: "new-file", Label: actionClusterCopy(locale, "ActNewFile"), Icon: icons.FilePlus(), Shortcut: sc("1")},
		{ID: "add-image", Label: actionClusterCopy(locale, "ActAddImage"), Icon: icons.Image(), Shortcut: sc("2")},
		{ID: "new-folder", Label: actionClusterCopy(locale, "ActNewFolder"), Icon: icons.FolderPlus(), Shortcut: sc("3")},
	}

	ui.Column(c).FillWidth().Gap(12).Children(func() {
		stage := tok.ApplyInset(ui.Box(c.Key("fan-stage")).FillWidth().Height(252)).Center()
		stage.Children(func() {
			c.Key("fan-cluster")
			actioncluster.Cluster(c, &d.FanOpen, items, actioncluster.Options{
				Label:        actionClusterCopy(locale, "OpenQuick"),
				CloseLabel:   actionClusterCopy(locale, "CloseQuick"),
				Layout:       actionClusterLayoutValue(d.LayoutKey),
				Size:         actionClusterSizeValue(d.SizeKey),
				HoverOpen:    d.HoverOpen,
				ReduceMotion: d.ReduceMotion,

				OnSelect: func(id string) {
					d.FanCount++
					d.FanLast = id
				},
			})
		})

		status := actionClusterCopy(locale, "FanIdle")
		if d.FanCount > 0 {
			status = fmt.Sprintf("%s: %s (%d)", actionClusterCopy(locale, "LastAction"), actionClusterItemLabel(locale, d.FanLast), d.FanCount)
		}
		ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Wrap().Gap(8).Children(func() {
			theme.TokensOf(c).Typography.Apply(ui.Text(c, status), theme.TextCaption).TextColor(tok.Text.Secondary)
			c.Key("fan-toggle")
			toggleLabel := actionClusterCopy(locale, "ExpandBtn")
			if d.FanOpen {
				toggleLabel = actionClusterCopy(locale, "CollapseBtn")
			}
			button.Button(c, toggleLabel, button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: d.ReduceMotion},
			}).OnClick(func() {
				d.FanOpen = !d.FanOpen
			})
		})
	})
}

func renderActionClusterCorner(c *ui.Context, d *actionClusterDemo) {
	tok := theme.TokensFor(c.Theme())
	locale := c.Locale()

	items := []actioncluster.Item{
		{
			ID:       "quick-note",
			Label:    actionClusterCopy(locale, "CornerNote"),
			Icon:     icons.StickyNote(),
			Shortcut: "1",
			Active:   d.NoteVisible,
			OnAction: func() { d.NoteVisible = !d.NoteVisible },
		},
		{
			ID:       "open-terminal",
			Label:    actionClusterCopy(locale, "CornerTerm"),
			Icon:     icons.Terminal(),
			Shortcut: "2",
			Active:   d.TermVisible,
			OnAction: func() { d.TermVisible = !d.TermVisible },
		},
		{
			ID:       "add-task",
			Label:    actionClusterCopy(locale, "CornerTask"),
			Icon:     icons.ListPlus(),
			Shortcut: "3",
			OnAction: func() { d.TaskCount++ },
		},
	}

	tok.ApplyPanel(ui.Column(c.Key("corner-card")).FillWidth().Padding(16).Gap(12)).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Wrap().Gap(8).Children(func() {
			ui.Column(c).Gap(2).MinWidth(0).Children(func() {
				theme.TokensOf(c).Typography.Apply(ui.Text(c, actionClusterCopy(locale, "CornerTitle")), theme.TextLabel).FontWeight(600).TextColor(tok.Text.Primary)
				theme.TokensOf(c).Typography.Apply(ui.Text(c, actionClusterCopy(locale, "CornerHint")), theme.TextCaption).TextColor(tok.Text.Muted)
			})
			// Controlled press-and-hold preview button demonstrating how a host
			// shortcut can pop the cluster open while held and retract on release.
			c.Key("corner-hold")
			holdBtn := button.Button(c, actionClusterCopy(locale, "HoldToPeek"), button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: d.ReduceMotion},
				Icon:  icons.Zap(),
			})
			pressed := holdBtn.Pressed()
			if pressed && !d.HoldWasPressed {
				d.CornerOpen = true
			} else if !pressed && d.HoldWasPressed {
				d.CornerOpen = false
			}
			d.HoldWasPressed = pressed
		})

		// Simulated workbench canvas with the action cluster anchored bottom-right.
		canvas := tok.ApplyInset(ui.Box(c.Key("corner-canvas")).FillWidth().Height(232))
		canvas.Children(func() {
			ui.Column(c).FillWidth().Padding(16).Gap(8).Children(func() {
				ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
					theme.TokensOf(c).Typography.Apply(ui.Text(c, fmt.Sprintf("%s: %d", actionClusterCopy(locale, "TaskCounter"), d.TaskCount)), theme.TextCaption).
						Font(theme.TokensOf(c).Typography.MonoFont).TextColor(tok.Text.Primary)
					if d.NoteVisible {
						theme.TokensOf(c).Typography.Apply(ui.Text(c, "· "+actionClusterCopy(locale, "NoteOpen")), theme.TextCaption).TextColor(tok.Brand.Text)
					}
					if d.TermVisible {
						theme.TokensOf(c).Typography.Apply(ui.Text(c, "· "+actionClusterCopy(locale, "TermOpen")), theme.TextCaption).TextColor(tok.Status.Info.Text)
					}
				})
				if d.CornerLast != "" {
					theme.TokensOf(c).Typography.Apply(ui.Text(c, fmt.Sprintf("%s: %s", actionClusterCopy(locale, "LastAction"), actionClusterItemLabel(locale, d.CornerLast))), theme.TextCaption).
						TextColor(tok.Text.Muted)
				}
			})

			ui.Box(c.Key("corner-slot")).Absolute().Right(18).Bottom(18).Children(func() {
				c.Key("corner-cluster")
				actioncluster.Cluster(c, &d.CornerOpen, items, actioncluster.Options{
					Label:        actionClusterCopy(locale, "CornerTrigger"),
					CloseLabel:   actionClusterCopy(locale, "CloseQuick"),
					Layout:       actioncluster.LayoutCornerTopLeft,
					Size:         actioncluster.SizeMedium,
					ReduceMotion: d.ReduceMotion,

					OnSelect: func(id string) {
						d.CornerLast = id
					},
				})
			})
		})
	})
}

func renderActionClusterRail(c *ui.Context, d *actionClusterDemo, width float32) {
	tok := theme.TokensFor(c.Theme())
	locale := c.Locale()

	headerItems := []actioncluster.Item{
		{
			ID:       "compact-context",
			Label:    actionClusterCopy(locale, "HeaderCompact"),
			Icon:     icons.Minimize2(),
			Active:   d.CompactContext,
			KeepOpen: true,
			OnAction: func() { d.CompactContext = !d.CompactContext },
		},
		{
			ID:       "refresh-cache",
			Label:    actionClusterCopy(locale, "HeaderRefresh"),
			Icon:     icons.RefreshCw(),
			Active:   d.WarmRefresh,
			KeepOpen: true,
			OnAction: func() { d.WarmRefresh = !d.WarmRefresh },
		},
		{
			ID:       "auto-keepalive",
			Label:    actionClusterCopy(locale, "HeaderKeepAlive"),
			Icon:     icons.Sparkles(),
			Active:   d.KeepAlive,
			KeepOpen: true,
			OnAction: func() { d.KeepAlive = !d.KeepAlive },
		},
	}

	botStatus := func(on bool, tone actioncluster.StatusTone) actioncluster.StatusTone {
		if on {
			return tone
		}
		return actioncluster.StatusNone
	}
	botItems := []actioncluster.Item{
		{
			ID:       "build-guard",
			Label:    actionClusterCopy(locale, "BotBuild"),
			Icon:     icons.ShieldCheck(),
			Active:   d.BotBuildOn,
			Status:   botStatus(d.BotBuildOn, actioncluster.StatusSuccess),
			Pulse:    d.BotBuildOn,
			KeepOpen: true,
			OnAction: func() { d.BotBuildOn = !d.BotBuildOn },
		},
		{
			ID:       "test-watcher",
			Label:    actionClusterCopy(locale, "BotTest"),
			Icon:     icons.Activity(),
			Active:   d.BotTestOn,
			Status:   botStatus(d.BotTestOn, actioncluster.StatusInfo),
			Pulse:    d.BotTestOn,
			KeepOpen: true,
			OnAction: func() { d.BotTestOn = !d.BotTestOn },
		},
		{
			ID:       "alert-guard",
			Label:    actionClusterCopy(locale, "BotAlert"),
			Icon:     icons.Bell(),
			Active:   d.BotAlertOn,
			Status:   botStatus(d.BotAlertOn, actioncluster.StatusWarning),
			Pulse:    d.BotAlertOn,
			KeepOpen: true,
			OnAction: func() { d.BotAlertOn = !d.BotAlertOn },
		},
	}

	cols := 2
	if width > 0 && width < 640 {
		cols = 1
	}

	ui.Grid(c.Key("rail-grid")).Columns(cols).Gap(14).FillWidth().Children(func() {
		// Card A: Fixed top-right small icon dropping neatly downward for infrequent session tools.
		tok.ApplyPanel(ui.Column(c.Key("header-rail-card")).FillWidth().Padding(16).Gap(12)).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Column(c).Gap(2).MinWidth(0).Children(func() {
					theme.TokensOf(c).Typography.Apply(ui.Text(c, actionClusterCopy(locale, "HeaderTitle")), theme.TextLabel).FontWeight(600).TextColor(tok.Text.Primary)
					theme.TokensOf(c).Typography.Apply(ui.Text(c, actionClusterCopy(locale, "HeaderHint")), theme.TextCaption).TextColor(tok.Text.Muted)
				})
				c.Key("header-cluster")
				actioncluster.Cluster(c, &d.HeaderOpen, headerItems, actioncluster.Options{
					Label:        actionClusterCopy(locale, "HeaderTrigger"),
					CloseLabel:   actionClusterCopy(locale, "CloseQuick"),
					Icon:         icons.SlidersHorizontal(),
					Layout:       actioncluster.LayoutLineDown,
					Size:         actioncluster.SizeSmall,
					ReduceMotion: d.ReduceMotion,

					OnSelect: func(id string) {
						d.HeaderLast = id
					},
				})
			})

			tok.ApplyInset(ui.Column(c).FillWidth().Height(176).Padding(14).Gap(8)).Children(func() {
				var activeModes []string
				if d.CompactContext {
					activeModes = append(activeModes, actionClusterCopy(locale, "HeaderCompact"))
				}
				if d.WarmRefresh {
					activeModes = append(activeModes, actionClusterCopy(locale, "HeaderRefresh"))
				}
				if d.KeepAlive {
					activeModes = append(activeModes, actionClusterCopy(locale, "HeaderKeepAlive"))
				}
				summary := actionClusterCopy(locale, "NoneEnabled")
				if len(activeModes) > 0 {
					summary = strings.Join(activeModes, " · ")
				}
				theme.TokensOf(c).Typography.Apply(ui.Text(c, actionClusterCopy(locale, "ActiveModesLabel")), theme.TextCaption).TextColor(tok.Text.Muted)
				theme.TokensOf(c).Typography.Apply(ui.Text(c, summary), theme.TextLabel).TextColor(tok.Text.Primary)
				if d.HeaderLast != "" {
					theme.TokensOf(c).Typography.Apply(ui.Text(c, fmt.Sprintf("%s: %s", actionClusterCopy(locale, "LastAction"), actionClusterItemLabel(locale, d.HeaderLast))), theme.TextCaption).
						TextColor(tok.Text.Tertiary)
				}
			})
		})

		// Card B: Floating guard bot vertical stack with live status dots & pulse.
		tok.ApplyPanel(ui.Column(c.Key("bot-rail-card")).FillWidth().Padding(16).Gap(12)).Children(func() {
			ui.Column(c).Gap(2).MinWidth(0).Children(func() {
				theme.TokensOf(c).Typography.Apply(ui.Text(c, actionClusterCopy(locale, "BotTitle")), theme.TextLabel).FontWeight(600).TextColor(tok.Text.Primary)
				theme.TokensOf(c).Typography.Apply(ui.Text(c, actionClusterCopy(locale, "BotHint")), theme.TextCaption).TextColor(tok.Text.Muted)
			})

			stage := tok.ApplyInset(ui.Box(c).FillWidth().Height(176))
			stage.Children(func() {
				running := 0
				if d.BotBuildOn {
					running++
				}
				if d.BotTestOn {
					running++
				}
				if d.BotAlertOn {
					running++
				}
				ui.Column(c).Padding(14).Gap(6).Children(func() {
					theme.TokensOf(c).Typography.Apply(ui.Text(c, fmt.Sprintf("%s: %d / 3", actionClusterCopy(locale, "BotsRunning"), running)), theme.TextCaption).
						Font(theme.TokensOf(c).Typography.MonoFont).TextColor(tok.Text.Primary)
					if d.BotLast != "" {
						theme.TokensOf(c).Typography.Apply(ui.Text(c, fmt.Sprintf("%s: %s", actionClusterCopy(locale, "LastAction"), actionClusterItemLabel(locale, d.BotLast))), theme.TextCaption).
							TextColor(tok.Text.Muted)
					}
				})

				ui.Box(c.Key("bot-slot")).Absolute().Right(16).Bottom(16).Children(func() {
					c.Key("bot-cluster")
					actioncluster.Cluster(c, &d.BotOpen, botItems, actioncluster.Options{
						Label:        actionClusterCopy(locale, "BotTrigger"),
						CloseLabel:   actionClusterCopy(locale, "CloseQuick"),
						Icon:         icons.Bot(),
						Layout:       actioncluster.LayoutLineUp,
						Size:         actioncluster.SizeSmall,
						HoverOpen:    d.HoverOpen,
						ReduceMotion: d.ReduceMotion,

						OnSelect: func(id string) {
							d.BotLast = id
						},
					})
				})
			})
		})
	})
}

func (d *actionClusterDemo) source(index int) string {
	key := actionClusterCodeKey{
		index:        index,
		layoutKey:    d.LayoutKey,
		sizeKey:      d.SizeKey,
		showShortcut: d.ShowShortcut,
		hoverOpen:    d.HoverOpen,
		reduceMotion: d.ReduceMotion,
	}
	return d.code.get(key, func() string {
		switch index {
		case 1:
			return `// Bottom-right 90-degree quadrant with single-key shortcuts and controlled open state.
c.Key("corner-actions")
actioncluster.Cluster(c, &model.Open, []actioncluster.Item{
    {ID: "note", Label: "Quick note", Icon: icons.StickyNote(), Shortcut: "1", Active: model.NoteVisible},
    {ID: "term", Label: "Open terminal", Icon: icons.Terminal(), Shortcut: "2", Active: model.TermVisible},
    {ID: "task", Label: "New task", Icon: icons.ListPlus(), Shortcut: "3"},
}, actioncluster.Options{
    Label:    "Quick tools",
    Layout:   actioncluster.LayoutCornerTopLeft,
    OnSelect: handleQuickTool,
})`
		case 2:
			return fmt.Sprintf(`// Maintenance stack: fixed top-right drop rail with independent controlled open state.
c.Key("session-maintenance")
actioncluster.Cluster(c, &model.HeaderOpen, []actioncluster.Item{
    {ID: "compact", Label: "Compact context", Icon: icons.Minimize2(), Active: model.Compact, KeepOpen: true},
    {ID: "refresh", Label: "Refresh cache", Icon: icons.RefreshCw(), Active: model.Refresh, KeepOpen: true},
    {ID: "keepalive", Label: "Auto keep-alive", Icon: icons.Sparkles(), Active: model.KeepAlive, KeepOpen: true},
}, actioncluster.Options{
    Label:        "Session tools",
    Icon:         icons.SlidersHorizontal(),
    Layout:       actioncluster.LayoutLineDown,
    Size:         actioncluster.SizeSmall,
    ReduceMotion: %t,
    OnSelect:     toggleSessionTool,
})

// Guard bot stack: upward rail with live status indicators, pulse, and independent open state.
botStatus := func(on bool, tone actioncluster.StatusTone) actioncluster.StatusTone {
    if on {
        return tone
    }
    return actioncluster.StatusNone
}
c.Key("guard-bots")
actioncluster.Cluster(c, &model.BotOpen, []actioncluster.Item{
    {ID: "build-guard", Label: "Build guard", Icon: icons.ShieldCheck(), Active: model.BotBuildOn, Status: botStatus(model.BotBuildOn, actioncluster.StatusSuccess), Pulse: model.BotBuildOn, KeepOpen: true},
    {ID: "test-watcher", Label: "Test watcher", Icon: icons.Activity(), Active: model.BotTestOn, Status: botStatus(model.BotTestOn, actioncluster.StatusInfo), Pulse: model.BotTestOn, KeepOpen: true},
    {ID: "alert-guard", Label: "Alert guard", Icon: icons.Bell(), Active: model.BotAlertOn, Status: botStatus(model.BotAlertOn, actioncluster.StatusWarning), Pulse: model.BotAlertOn, KeepOpen: true},
}, actioncluster.Options{
    Label:        "Guard bots",
    Icon:         icons.Bot(),
    Layout:       actioncluster.LayoutLineUp,
    Size:         actioncluster.SizeSmall,
    HoverOpen:    %t,
    ReduceMotion: %t,
    OnSelect:     toggleGuardBot,
})`, d.ReduceMotion, d.HoverOpen, d.ReduceMotion)
		default:
			return fmt.Sprintf(`// Floating circular trigger expanding with liquid metaball adhesion.
c.Key("quick-actions")
actioncluster.Cluster(c, &model.Open, []actioncluster.Item{
    {ID: "new-file", Label: "New file", Icon: icons.FilePlus(), Shortcut: %q},
    {ID: "add-image", Label: "Add image", Icon: icons.Image(), Shortcut: %q},
    {ID: "new-folder", Label: "New folder", Icon: icons.FolderPlus(), Shortcut: %q},
}, actioncluster.Options{
    Label:        "Quick actions",
    Layout:       %s,
    Size:         %s,
    HoverOpen:    %t,
    ReduceMotion: %t,
    OnSelect:     handleAction,
})`,
				actionClusterShortcut(d.ShowShortcut, "1"),
				actionClusterShortcut(d.ShowShortcut, "2"),
				actionClusterShortcut(d.ShowShortcut, "3"),
				actionClusterLayoutGoName(d.LayoutKey),
				actionClusterSizeGoName(d.SizeKey),
				d.HoverOpen,
				d.ReduceMotion,
			)
		}
	})
}

func actionClusterShortcut(show bool, key string) string {
	if show {
		return key
	}
	return ""
}

func (s *State) actionClusterSections(index int) documentDetail {
	d := &s.ActionClusters.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.ActionClusters.Modules[index]
	}
	var settings func(*ui.Context)
	if index == 0 {
		settings = func(c *ui.Context) {
			ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
				c.Key("ac-layout")
				segmented.Segmented(c, &d.LayoutKey, []segmented.SegmentOption{
					{ID: "fan-up", Label: actionClusterCopy(c.Locale(), "OptFanUp")},
					{ID: "corner-tl", Label: actionClusterCopy(c.Locale(), "OptCornerTL")},
					{ID: "line-down", Label: actionClusterCopy(c.Locale(), "OptLineDown")},
					{ID: "line-left", Label: actionClusterCopy(c.Locale(), "OptLineLeft")},
					{ID: "auto", Label: actionClusterCopy(c.Locale(), "OptAuto")},
				}, segmented.Options{Label: actionClusterCopy(c.Locale(), "LayoutLabel"), Size: button.Small, ReduceMotion: d.ReduceMotion})

				c.Key("ac-size")
				segmented.Segmented(c, &d.SizeKey, []segmented.SegmentOption{
					{ID: "small", Label: "36"},
					{ID: "medium", Label: "44"},
					{ID: "large", Label: "52"},
				}, segmented.Options{Label: actionClusterCopy(c.Locale(), "SizeLabel"), Size: button.Small, ReduceMotion: d.ReduceMotion})

				c.Key("ac-shortcuts")
				checkbox.Checkbox(c, &d.ShowShortcut, checkbox.Options{Label: actionClusterCopy(c.Locale(), "OptShortcuts")})
				c.Key("ac-hover")
				checkbox.Checkbox(c, &d.HoverOpen, checkbox.Options{Label: actionClusterCopy(c.Locale(), "OptHover")})
				c.Key("ac-reduce")
				checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: actionClusterCopy(c.Locale(), "OptReduceMotion")})
			})
		}
	} else if index == 2 {
		settings = func(c *ui.Context) {
			ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
				c.Key("ac-rail-hover")
				checkbox.Checkbox(c, &d.HoverOpen, checkbox.Options{Label: actionClusterCopy(c.Locale(), "OptBotHover")})
				c.Key("ac-rail-reduce")
				checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: actionClusterCopy(c.Locale(), "OptReduceMotion")})
			})
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:       "usage",
			Title:    actionClusterCopy(s.locale, "Usage"),
			Settings: settings,
			Preview: func(c *ui.Context, width float32) {
				switch index {
				case 1:
					renderActionClusterCorner(c, d)
				case 2:
					renderActionClusterRail(c, d, width)
				default:
					renderActionClusterFan(c, d)
				}
			},
		}},
		Code: d.source(index),
	}
}

func actionClusterCatalogEntry(index int) CatalogEntry {
	nameKeys := [...]string{
		"catalog_action_cluster_fan_name",
		"catalog_action_cluster_corner_name",
		"catalog_action_cluster_rail_name",
	}
	purposeKeys := [...]string{
		"catalog_action_cluster_fan_purpose",
		"catalog_action_cluster_corner_purpose",
		"catalog_action_cluster_rail_purpose",
	}
	name := galleryText("zh-Hans", nameKeys[index])
	return CatalogEntry{
		Index:            actionClusterBasePage + index,
		ID:               actionClusterIDs[index],
		Name:             name,
		ShortName:        name,
		Purpose:          galleryText("zh-Hans", purposeKeys[index]),
		NavigationGroup:  "基础控件",
		NavigationModule: "液态操作组",
		Category:         "基础与动作",
		Topic:            "action-cluster",
		Guide:            "action-cluster",
		sourceFile:       "action_cluster.go",
		Measure:          MeasureWide,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.actionClusterSections(index) },
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.actionClusterSections(index), d.ContentWidth)
		},
	}
}
