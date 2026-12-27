package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
	FanOpen      *ui.Signal[bool]
	LayoutKey    *ui.Signal[string]
	SizeKey      *ui.Signal[string]
	ShowShortcut *ui.Signal[bool]
	HoverOpen    *ui.Signal[bool]
	ReduceMotion *ui.Signal[bool]
	FanLast      *ui.Signal[string]
	FanCount     *ui.Signal[int]

	// Form 1: bottom-right 90-degree corner cluster.
	CornerOpen  *ui.Signal[bool]
	NoteVisible *ui.Signal[bool]
	TermVisible *ui.Signal[bool]
	TaskCount   *ui.Signal[int]
	CornerLast  *ui.Signal[string]

	// Form 2: fixed top-right vertical stack + floating guard bot rail.
	HeaderOpen     *ui.Signal[bool]
	CompactContext *ui.Signal[bool]
	WarmRefresh    *ui.Signal[bool]
	KeepAlive      *ui.Signal[bool]
	HeaderLast     *ui.Signal[string]

	BotOpen    *ui.Signal[bool]
	BotBuildOn *ui.Signal[bool]
	BotTestOn  *ui.Signal[bool]
	BotAlertOn *ui.Signal[bool]
	BotLast    *ui.Signal[string]
}

type actionClusterFamily struct {
	initialized    bool
	Forms, Modules [len(actionClusterIDs)]actionClusterDemo
}

func (f *actionClusterFamily) ensure() *actionClusterFamily {
	if f.initialized {
		return f
	}
	makeBase := func() actionClusterDemo {
		return actionClusterDemo{
			FanOpen:        ui.NewSignal(false),
			LayoutKey:      ui.NewSignal("fan-up"),
			SizeKey:        ui.NewSignal("medium"),
			ShowShortcut:   ui.NewSignal(false),
			HoverOpen:      ui.NewSignal(false),
			ReduceMotion:   ui.NewSignal(false),
			FanLast:        ui.NewSignal(""),
			FanCount:       ui.NewSignal(0),
			CornerOpen:     ui.NewSignal(false),
			NoteVisible:    ui.NewSignal(false),
			TermVisible:    ui.NewSignal(false),
			TaskCount:      ui.NewSignal(2),
			CornerLast:     ui.NewSignal(""),
			HeaderOpen:     ui.NewSignal(false),
			CompactContext: ui.NewSignal(true),
			WarmRefresh:    ui.NewSignal(false),
			KeepAlive:      ui.NewSignal(false),
			HeaderLast:     ui.NewSignal(""),
			BotOpen:        ui.NewSignal(false),
			BotBuildOn:     ui.NewSignal(true),
			BotTestOn:      ui.NewSignal(false),
			BotAlertOn:     ui.NewSignal(true),
			BotLast:        ui.NewSignal(""),
		}
	}
	for i := range actionClusterIDs {
		f.Forms[i] = makeBase()
		f.Modules[i] = makeBase()
	}
	f.initialized = true
	return f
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

func renderActionClusterPreview(index int) {
	tokens := theme.TokensOf()
	box := ui.Box().Style(style.Width(style.Fill), style.Height(84), style.Dynamic(func() style.Attr {
		tok := tokens.Get()
		return style.Of(style.Radius(tok.Radius.Control), style.Background(tok.Surface.Inset), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Hairline))
	}))
	box.DrawOver(func(p *ui.Painter, r ui.Rect) {
		tok := theme.TokensPtrFor(p.Theme())
		surface, border := tok.Surface.Overlay, tok.Border.Floating
		if tok.Mode == theme.AppearanceBlack {
			surface, border = tok.Surface.Canvas, tok.Border.Control
		}
		triggerBorder, triggerInk := tok.Border.Control, tok.Text.Primary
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

func clusterTypography(role theme.TextRole, ink func(*theme.Tokens) style.Color) style.Attr {
	tokens := theme.TokensOf()
	return style.Dynamic(func() style.Attr {
		tok := tokens.Get()
		return style.Of(tok.Typography.Attr(role), style.TextColor(ink(tok)))
	})
}

func clusterCaption() style.Attr {
	return clusterTypography(theme.TextCaption, func(t *theme.Tokens) style.Color { return t.Text.Muted })
}

func clusterCounter() style.Attr {
	tokens := theme.TokensOf()
	return style.Dynamic(func() style.Attr {
		tok := tokens.Get()
		return style.Of(tok.Typography.Attr(theme.TextCaption), style.Font(tok.Typography.MonoFont), style.TextColor(tok.Text.Primary))
	})
}

func clusterHeading(title, hint string) {
	ui.Column().Style(style.Gap(2), style.MinWidth(0)).Children(func() {
		ui.Text(liveText(actionClusterCopy, title)).Style(clusterTypography(theme.TextLabel, func(t *theme.Tokens) style.Color { return t.Text.Primary }), style.FontWeight(600))
		ui.Text(liveText(actionClusterCopy, hint)).Style(clusterCaption())
	})
}

func clusterLastAction(last *ui.Signal[string], textStyle style.Attr) {
	c := ui.Current()
	ui.Text(func() string {
		locale := c.Locale()
		return fmt.Sprintf("%s: %s", actionClusterCopy(locale, "LastAction"), actionClusterItemLabel(locale, last.Get()))
	}).Style(textStyle).Hidden(textEquals(last, ""))
}

func renderActionClusterFan(d *actionClusterDemo) {
	c := ui.Current()
	tokens := theme.TokensOf()

	sc := func(k string) string {
		if d.ShowShortcut.Get() {
			return k
		}
		return ""
	}
	items := func() []actioncluster.Item {
		locale := c.Locale()
		return []actioncluster.Item{
			{ID: "new-file", Label: actionClusterCopy(locale, "ActNewFile"), Icon: icons.FilePlus(), Shortcut: sc("1")},
			{ID: "add-image", Label: actionClusterCopy(locale, "ActAddImage"), Icon: icons.Image(), Shortcut: sc("2")},
			{ID: "new-folder", Label: actionClusterCopy(locale, "ActNewFolder"), Icon: icons.FolderPlus(), Shortcut: sc("3")},
		}
	}

	ui.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
		stage := ui.Box().Key("fan-stage").Style(style.Width(style.Fill), style.Height(252), paintutil.Inset(tokens)).Style(style.Align(style.Center), style.Justify(style.Center))
		stage.Children(func() {
			type fanCfg struct {
				layout actioncluster.Layout
				size   actioncluster.Size
				hover  bool
			}
			galleryWithReduced(d.ReduceMotion.Get, func() {
				ui.DynamicOn(func() fanCfg {
					return fanCfg{
						layout: actionClusterLayoutValue(d.LayoutKey.Get()),
						size:   actionClusterSizeValue(d.SizeKey.Get()),
						hover:  d.HoverOpen.Get(),
					}
				}, func(cfg fanCfg) {
					actioncluster.Cluster(d.FanOpen, items, actioncluster.Options{
						Label:      liveText(actionClusterCopy, "OpenQuick"),
						CloseLabel: liveText(actionClusterCopy, "CloseQuick"),
						Layout:     cfg.layout,
						Size:       cfg.size,
						HoverOpen:  cfg.hover,
						OnSelect: func(id string) {
							d.FanCount.Set(d.FanCount.Peek() + 1)
							d.FanLast.Set(id)
						},
					})
				})
			})
		})

		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Wrap(true), style.Gap(8)).Children(func() {
			ui.Text(func() string {
				locale := c.Locale()
				if d.FanCount.Get() == 0 {
					return actionClusterCopy(locale, "FanIdle")
				}
				return fmt.Sprintf("%s: %s (%d)", actionClusterCopy(locale, "LastAction"), actionClusterItemLabel(locale, d.FanLast.Get()), d.FanCount.Get())
			}).Style(clusterTypography(theme.TextCaption, func(t *theme.Tokens) style.Color { return t.Text.Secondary }))
			toggleLabel := func() string {
				if d.FanOpen.Get() {
					return actionClusterCopy(c.Locale(), "CollapseBtn")
				}
				return actionClusterCopy(c.Locale(), "ExpandBtn")
			}
			button.Button(toggleLabel, button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).OnClick(func() {
				d.FanOpen.Set(!d.FanOpen.Peek())
			})
		})
	})
}

func renderActionClusterCorner(d *actionClusterDemo) {
	c := ui.Current()
	tokens := theme.TokensOf()

	items := func() []actioncluster.Item {
		locale := c.Locale()
		return []actioncluster.Item{
			{
				ID:       "quick-note",
				Label:    actionClusterCopy(locale, "CornerNote"),
				Icon:     icons.StickyNote(),
				Shortcut: "1",
				Active:   d.NoteVisible.Get(),
				OnAction: toggleFlag(d.NoteVisible),
			},
			{
				ID:       "open-terminal",
				Label:    actionClusterCopy(locale, "CornerTerm"),
				Icon:     icons.Terminal(),
				Shortcut: "2",
				Active:   d.TermVisible.Get(),
				OnAction: toggleFlag(d.TermVisible),
			},
			{
				ID:       "add-task",
				Label:    actionClusterCopy(locale, "CornerTask"),
				Icon:     icons.ListPlus(),
				Shortcut: "3",
				OnAction: func() { d.TaskCount.Set(d.TaskCount.Peek() + 1) },
			},
		}
	}

	ui.Column().Key("corner-card").Style(style.Width(style.Fill), style.Padding(16), style.Gap(12), paintutil.Panel(tokens)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Wrap(true), style.Gap(8)).Children(func() {
			clusterHeading("CornerTitle", "CornerHint")
			holdBtn := button.Button(liveText(actionClusterCopy, "HoldToPeek"), button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
				Icon:  icons.Zap,
			})
			// Another button can take capture without sending a release here.
			// Keep Space and pointer holds separate from the trigger's own toggle.
			held := false
			hold := func(down bool) {
				if held == down {
					return
				}
				held = down
				d.CornerOpen.Set(down)
			}
			release := func() { hold(false) }
			holdBtn.OnPress(hold).OnPressOutside(release).OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerPress {
					hold(ev.Button == 0)
				}
				if ev.Kind == ui.PointerCancel || ev.Kind == ui.PointerRelease {
					release()
				}
			})
			ui.OnCleanup(release)
		})

		// Simulated workbench canvas with the action cluster anchored bottom-right.
		canvas := ui.Box().Key("corner-canvas").Style(style.Width(style.Fill), style.Height(232), paintutil.Inset(tokens))
		canvas.Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Padding(16), style.Gap(8)).Children(func() {
				ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
					ui.Text(func() string {
						return fmt.Sprintf("%s: %d", actionClusterCopy(c.Locale(), "TaskCounter"), d.TaskCount.Get())
					}).Style(clusterCounter())
					ui.Text(func() string { return "· " + actionClusterCopy(c.Locale(), "NoteOpen") }).Style(clusterTypography(theme.TextCaption, func(t *theme.Tokens) style.Color { return t.Brand.Text })).Hidden(inverted(d.NoteVisible))
					ui.Text(func() string { return "· " + actionClusterCopy(c.Locale(), "TermOpen") }).Style(clusterTypography(theme.TextCaption, func(t *theme.Tokens) style.Color { return t.Status.Info.Text })).Hidden(inverted(d.TermVisible))
				})
				clusterLastAction(d.CornerLast, clusterCaption())
			})

			ui.Box().Key("corner-slot").Style(style.Position(style.Absolute), style.Right(18), style.Bottom(18)).Children(func() {
				galleryWithReduced(d.ReduceMotion.Get, func() {
					actioncluster.Cluster(d.CornerOpen, items, actioncluster.Options{
						Label:      liveText(actionClusterCopy, "CornerTrigger"),
						CloseLabel: liveText(actionClusterCopy, "CloseQuick"),
						Layout:     actioncluster.LayoutCornerTopLeft,
						Size:       actioncluster.SizeMedium,
						OnSelect: func(id string) {
							d.CornerLast.Set(id)
						},
					})
				})
			})
		})
	})
}

func renderActionClusterRail(d *actionClusterDemo, width float32) {
	c := ui.Current()
	tokens := theme.TokensOf()

	headerItems := func() []actioncluster.Item {
		locale := c.Locale()
		return []actioncluster.Item{
			{
				ID:       "compact-context",
				Label:    actionClusterCopy(locale, "HeaderCompact"),
				Icon:     icons.Minimize2(),
				Active:   d.CompactContext.Get(),
				KeepOpen: true,
				OnAction: toggleFlag(d.CompactContext),
			},
			{
				ID:       "refresh-cache",
				Label:    actionClusterCopy(locale, "HeaderRefresh"),
				Icon:     icons.RefreshCw(),
				Active:   d.WarmRefresh.Get(),
				KeepOpen: true,
				OnAction: toggleFlag(d.WarmRefresh),
			},
			{
				ID:       "auto-keepalive",
				Label:    actionClusterCopy(locale, "HeaderKeepAlive"),
				Icon:     icons.Sparkles(),
				Active:   d.KeepAlive.Get(),
				KeepOpen: true,
				OnAction: toggleFlag(d.KeepAlive),
			},
		}
	}

	botStatus := func(on bool, tone actioncluster.StatusTone) actioncluster.StatusTone {
		if on {
			return tone
		}
		return actioncluster.StatusNone
	}
	botItems := func() []actioncluster.Item {
		locale := c.Locale()
		return []actioncluster.Item{
			{
				ID:       "build-guard",
				Label:    actionClusterCopy(locale, "BotBuild"),
				Icon:     icons.ShieldCheck(),
				Active:   d.BotBuildOn.Get(),
				Status:   botStatus(d.BotBuildOn.Get(), actioncluster.StatusSuccess),
				Pulse:    d.BotBuildOn.Get(),
				KeepOpen: true,
				OnAction: toggleFlag(d.BotBuildOn),
			},
			{
				ID:       "test-watcher",
				Label:    actionClusterCopy(locale, "BotTest"),
				Icon:     icons.Activity(),
				Active:   d.BotTestOn.Get(),
				Status:   botStatus(d.BotTestOn.Get(), actioncluster.StatusInfo),
				Pulse:    d.BotTestOn.Get(),
				KeepOpen: true,
				OnAction: toggleFlag(d.BotTestOn),
			},
			{
				ID:       "alert-guard",
				Label:    actionClusterCopy(locale, "BotAlert"),
				Icon:     icons.Bell(),
				Active:   d.BotAlertOn.Get(),
				Status:   botStatus(d.BotAlertOn.Get(), actioncluster.StatusWarning),
				Pulse:    d.BotAlertOn.Get(),
				KeepOpen: true,
				OnAction: toggleFlag(d.BotAlertOn),
			},
		}
	}

	const railItemCount = 3
	railSize := actioncluster.SizeSmall
	railEdgeInset := theme.SpaceGroup
	railItemGap := theme.SpaceTight
	railStackSpan := railSize.TriggerDiameter() + railItemCount*(railSize.ItemDiameter()+railItemGap)
	railStageHeight := railStackSpan + 2*(railEdgeInset+theme.BorderWidthBase)
	railSlotReserve := railEdgeInset + railSize.TriggerDiameter() + theme.SpaceGroup

	cols := 2
	if width > 0 && width < 640 {
		cols = 1
	}

	ui.Box().Key("rail-grid").Style(style.Columns(style.Repeat(cols, style.Fr(1))), style.Gap(14), style.Width(style.Fill)).Children(func() {
		// Card A: Fixed top-right small icon dropping neatly downward for infrequent session tools.
		ui.Column().Key("header-rail-card").Style(style.Width(style.Fill), style.Padding(16), style.Gap(12), paintutil.Panel(tokens)).Children(func() {
			clusterHeading("HeaderTitle", "HeaderHint")

			headerStage := ui.Box().Key("header-stage").Style(style.Width(style.Fill), style.MinHeight(railStageHeight), style.Grow(1), paintutil.Inset(tokens))
			headerStage.Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(14, railSlotReserve, 14, 14), style.Gap(8)).Children(func() {
					ui.Text(liveText(actionClusterCopy, "ActiveModesLabel")).Style(clusterCaption())
					ui.Text(func() string {
						locale := c.Locale()
						var activeModes []string
						if d.CompactContext.Get() {
							activeModes = append(activeModes, actionClusterCopy(locale, "HeaderCompact"))
						}
						if d.WarmRefresh.Get() {
							activeModes = append(activeModes, actionClusterCopy(locale, "HeaderRefresh"))
						}
						if d.KeepAlive.Get() {
							activeModes = append(activeModes, actionClusterCopy(locale, "HeaderKeepAlive"))
						}
						if len(activeModes) == 0 {
							return actionClusterCopy(locale, "NoneEnabled")
						}
						return strings.Join(activeModes, " · ")
					}).Style(clusterTypography(theme.TextLabel, func(t *theme.Tokens) style.Color { return t.Text.Primary }))
					clusterLastAction(d.HeaderLast, clusterTypography(theme.TextCaption, func(t *theme.Tokens) style.Color { return t.Text.Tertiary }))
				})

				ui.Box().Key("header-slot").Style(style.Position(style.Absolute), style.Top(railEdgeInset), style.Right(railEdgeInset)).Children(func() {
					galleryWithReduced(d.ReduceMotion.Get, func() {
						actioncluster.Cluster(d.HeaderOpen, headerItems, actioncluster.Options{
							Label:      liveText(actionClusterCopy, "HeaderTrigger"),
							CloseLabel: liveText(actionClusterCopy, "CloseQuick"),
							Icon:       icons.SlidersHorizontal,
							Layout:     actioncluster.LayoutLineDown,
							Size:       railSize,
							OnSelect: func(id string) {
								d.HeaderLast.Set(id)
							},
						})
					})
				})
			})
		})

		// Card B: Floating guard bot vertical stack with live status dots & pulse.
		ui.Column().Key("bot-rail-card").Style(style.Width(style.Fill), style.Padding(16), style.Gap(12), paintutil.Panel(tokens)).Children(func() {
			clusterHeading("BotTitle", "BotHint")

			stage := ui.Box().Key("bot-stage").Style(style.Width(style.Fill), style.MinHeight(railStageHeight), style.Grow(1), paintutil.Inset(tokens))
			stage.Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(14, railSlotReserve, 14, 14), style.Gap(6)).Children(func() {
					ui.Text(func() string {
						running := 0
						if d.BotBuildOn.Get() {
							running++
						}
						if d.BotTestOn.Get() {
							running++
						}
						if d.BotAlertOn.Get() {
							running++
						}
						return fmt.Sprintf("%s: %d / 3", actionClusterCopy(c.Locale(), "BotsRunning"), running)
					}).Style(clusterCounter())
					ui.Row().Style(style.Wrap(true), style.Gap(10), style.Align(style.Center)).Children(func() {
						legend := func(key string, dot func(*theme.Tokens) style.Color) {
							ui.Row().Style(style.Gap(5), style.Align(style.Center)).Children(func() {
								ui.Box().Style(style.Size(7, 7), style.Radius(theme.RadiusPill), style.NoShrink(true),
									style.Background(func() style.Color { return dot(tokens.Get()) })).AccessHidden(true)
								ui.Text(liveText(actionClusterCopy, key)).Style(clusterCaption())
							})
						}
						legend("BotLegendHealthy", func(t *theme.Tokens) style.Color { return t.Status.Success.Mark })
						legend("BotLegendWatching", func(t *theme.Tokens) style.Color { return t.Status.Info.Mark })
						legend("BotLegendWarning", func(t *theme.Tokens) style.Color { return t.Status.Warning.Mark })
					})
					clusterLastAction(d.BotLast, clusterCaption())
				})

				ui.Box().Key("bot-slot").Style(style.Position(style.Absolute), style.Right(railEdgeInset), style.Bottom(railEdgeInset)).Children(func() {
					galleryWithReduced(d.ReduceMotion.Get, func() {
						ui.DynamicOn(d.HoverOpen.Get, func(hover bool) {
							actioncluster.Cluster(d.BotOpen, botItems, actioncluster.Options{
								Label:      liveText(actionClusterCopy, "BotTrigger"),
								CloseLabel: liveText(actionClusterCopy, "CloseQuick"),
								Icon:       icons.Bot,
								Layout:     actioncluster.LayoutLineUp,
								Size:       railSize,
								HoverOpen:  hover,
								OnSelect: func(id string) {
									d.BotLast.Set(id)
								},
							})
						})
					})
				})
			})
		})
	})
}

func (s *State) actionClusterSections(index int) documentDetail {
	s.ActionClusters.ensure()
	d := &s.ActionClusters.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.ActionClusters.Modules[index]
	}
	var settings func()
	if index == 0 {
		settings = func() {
			c := ui.Current()
			group := style.Of(style.Direction(style.Horizontal), style.Wrap(true), style.Gap(theme.SpaceControl), style.Align(style.Center), style.MaxWidth(style.Percent(100)))
			ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl), style.Align(style.Start)).Children(func() {
				galleryWithReduced(d.ReduceMotion.Get, func() {
					segmented.Segmented(d.LayoutKey, func() []segmented.SegmentOption {
						locale := c.Locale()
						return []segmented.SegmentOption{
							{ID: "fan-up", Label: actionClusterCopy(locale, "OptFanUp")},
							{ID: "corner-tl", Label: actionClusterCopy(locale, "OptCornerTL")},
							{ID: "line-down", Label: actionClusterCopy(locale, "OptLineDown")},
							{ID: "line-left", Label: actionClusterCopy(locale, "OptLineLeft")},
							{ID: "auto", Label: actionClusterCopy(locale, "OptAuto")},
						}
					}, segmented.Options{Label: func() string { return actionClusterCopy(c.Locale(), "LayoutLabel") }, Size: button.Small})

					segmented.Segmented(d.SizeKey, []segmented.SegmentOption{
						{ID: "small", Label: "36"},
						{ID: "medium", Label: "44"},
						{ID: "large", Label: "52"},
					}, segmented.Options{Label: func() string { return actionClusterCopy(c.Locale(), "SizeLabel") }, Size: button.Small})
				}, group)

				ui.Row().Style(group).Children(func() {
					checkbox.Checkbox(d.ShowShortcut, checkbox.Options{Label: func() string { return actionClusterCopy(c.Locale(), "OptShortcuts") }})
					checkbox.Checkbox(d.HoverOpen, checkbox.Options{Label: func() string { return actionClusterCopy(c.Locale(), "OptHover") }})
					checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: func() string { return actionClusterCopy(c.Locale(), "OptReduceMotion") }})
				})
			})
		}
	} else if index == 2 {
		settings = func() {
			c := ui.Current()
			ui.Row().Style(style.Wrap(true), style.Gap(12), style.Align(style.Center)).Children(func() {
				checkbox.Checkbox(d.HoverOpen, checkbox.Options{Label: func() string { return actionClusterCopy(c.Locale(), "OptBotHover") }})
				checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: func() string { return actionClusterCopy(c.Locale(), "OptReduceMotion") }})
			})
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:       "usage",
			Title:    actionClusterCopy(s.locale, "Usage"),
			Settings: settings,
			Preview: func(width float32) {
				switch index {
				case 1:
					renderActionClusterCorner(d)
				case 2:
					renderActionClusterRail(d, width)
				default:
					renderActionClusterFan(d)
				}
			},
		}},
		Code: compiledExample(fmt.Sprintf("ActionCluster-%02d", index+1)),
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
	}
}
