package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
)

type buttonExample struct {
	On, Build, Open, Busy, Disabled, Reduced bool
	Angle                                    float32
	Last                                     string
}

type buttonFamilyDemo struct {
	Examples map[string]*buttonExample
	Previews map[string]*buttonExample
}

func buttonExampleState(states *map[string]*buttonExample, id string) *buttonExample {
	if *states == nil {
		*states = make(map[string]*buttonExample)
	}
	if (*states)[id] == nil {
		(*states)[id] = &buttonExample{}
	}
	return (*states)[id]
}

func buttonCatalogEntry(index int, id, name, purpose string) CatalogEntry {
	return CatalogEntry{Index: index, ID: id, Name: name, ShortName: name, Purpose: purpose,
		NavigationGroup: "基础控件", NavigationModule: "按钮与动作", Category: "基础与动作",
		Doc: "docs/buttons.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.buttonSections(id) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.buttonSections(id) },
	}
}

func (s *State) buttonSpecimen(id, title, description, snippet string, preview func(*ui.Context, *buttonExample), settings bool) documentSection {
	return documentSection{ID: id, Title: title, Body: func(c *ui.Context, width float32) {
		d := buttonExampleState(&s.ButtonFamily.Examples, id)
		ui.Text(c, description).FontSize(mila.FontBody).TextColor(mila.Colors(s.Dark).Secondary).LineHeight(1.6)
		o := documentExampleOptions{ID: id, Label: title, Code: snippet, Preview: func() {
			mila.ActionGroup(c).Gap(12).Children(func() { preview(c, d) })
		}}
		if settings {
			o.Settings = func() {
				ui.Row(c).Wrap().Gap(16).Children(func() {
					ui.Checkbox(c, &d.Disabled, "禁用此示例")
					ui.Checkbox(c, &d.Reduced, "减少此示例动效")
				})
			}
		}
		if d.Last != "" {
			o.Feedback = func() { ui.Text(c, d.Last).FontSize(mila.FontBody).LineHeight(1.5) }
		}
		s.documentExample(c, o)
	}}
}

func buttonStyle(d *buttonExample) mila.ButtonStyle {
	return mila.ButtonStyle{Disabled: d.Disabled, ReduceMotion: d.Reduced}
}

func (s *State) buttonSections(kind string) []documentSection {
	spec := s.buttonSpecimen
	var sections []documentSection
	switch kind {
	case "button":
		sections = []documentSection{
			spec("button-faces", "动作层级", "用文字清楚表达动作。主要动作、普通动作、轻操作和危险动作分别展示。", buttonCode("faces"), renderButtonFaces, true),
			spec("button-sizes", "尺寸", "紧凑、标准和宽松三种高度；同一行的图标与文字沿用对应尺度。", buttonCode("sizes"), renderButtonSizes, false),
			spec("button-disabled", "禁用", "不可执行时保留动作名称，并停止鼠标和键盘触发。", buttonCode("disabled"), func(c *ui.Context, d *buttonExample) {
				mila.Button(c, "暂不可保存", mila.ButtonOptions{Style: mila.ButtonStyle{Disabled: true}})
			}, false),
		}
	case "button-icon-text":
		sections = []documentSection{
			spec("button-leading", "前置图标", "图标帮助辨认动作，名称仍由文字表达。", buttonCode("leading"), func(c *ui.Context, d *buttonExample) {
				mila.Button(c, "添加项目", mila.ButtonOptions{Style: buttonStyle(d), Icon: icons.Plus()}).OnClick(func() { d.Last = "已触发添加项目示例；未创建真实项目。" })
			}, true),
			spec("button-trailing", "后置图标", "后置箭头表达继续或前往，保持文字与图标的统一间距。", buttonCode("trailing"), func(c *ui.Context, d *buttonExample) {
				mila.Button(c, "继续", mila.ButtonOptions{Style: buttonStyle(d), EndIcon: icons.ArrowRight()}).OnClick(func() { d.Last = "已触发继续示例；当前页面保持不变。" })
			}, true),
		}
	case "button-icon":
		sections = []documentSection{
			spec("button-icon-actions", "图标动作", "复制、刷新与移除使用相同的方形命中区域；悬停显示动作名。", buttonCode("icon"), func(c *ui.Context, d *buttonExample) {
				for _, item := range []struct {
					label string
					icon  *ui.SVG
				}{{"复制示例", icons.Copy()}, {"刷新示例", icons.RefreshCw()}, {"撤销示例", icons.Undo2()}, {"重做示例", icons.Redo2()}, {"移除示例", icons.Trash()}} {
					c.Key(item.label)
					style := buttonStyle(d)
					style.Variant = mila.Quiet
					if item.label == "移除示例" {
						style.Variant = mila.Danger
					}
					mila.IconButton(c, item.label, item.icon, style).OnClick(func() { d.Last = "已触发“" + item.label + "”；仅更新本地示例。" })
				}
			}, true),
		}
	case "button-toggle":
		sections = []documentSection{
			spec("button-fast", "文字与图标开关", "Fast 名称保持不变，按下后持续高亮，再点关闭。", buttonCode("toggle"), func(c *ui.Context, d *buttonExample) {
				mila.ToggleButton(c, &d.On, "Fast", mila.ButtonOptions{Style: buttonStyle(d), Icon: icons.Zap()})
			}, true),
			spec("button-star", "纯图标开关", "收藏图标保留同一个动作名称，以持续按下状态表达开启。", buttonCode("star"), func(c *ui.Context, d *buttonExample) {
				style := buttonStyle(d)
				style.IconOnly = true
				mila.ToggleButton(c, &d.On, "收藏", mila.ButtonOptions{Style: style, Icon: icons.Star()})
			}, true),
		}
	case "button-mode":
		sections = []documentSection{
			spec("button-plan-build", "原位切换", "点击 Plan 后，原位置整体变成 Build；再点切回。名称、图标和外观一起更新。", buttonCode("mode"), func(c *ui.Context, d *buttonExample) {
				mila.ModeButton(c, &d.Build, mila.ButtonMode{Label: "Plan", Icon: icons.Lightbulb(), Variant: mila.Neutral}, mila.ButtonMode{Label: "Build", Icon: icons.Wrench(), Variant: mila.Primary}, buttonStyle(d))
			}, true),
		}
	case "button-menu":
		sections = []documentSection{
			spec("button-menu-text", "文字菜单按钮", "点击整个按钮打开菜单；方向键选择，Escape 关闭并返回触发按钮。", buttonCode("menu"), func(c *ui.Context, d *buttonExample) {
				menu := mila.MenuButton(c, &d.Open, "操作", mila.ButtonOptions{Style: buttonStyle(d)})
				s.buttonMenu(c, menu, d)
			}, true),
			spec("button-menu-icon", "纯图标菜单按钮", "更多图标只展开菜单，本身不执行列表内的动作。", buttonCode("icon-menu"), func(c *ui.Context, d *buttonExample) {
				style := buttonStyle(d)
				style.IconOnly = true
				menu := mila.MenuButton(c, &d.Open, "更多操作", mila.ButtonOptions{Style: style, Icon: icons.Ellipsis()})
				s.buttonMenu(c, menu, d)
			}, true),
		}
	case "button-split":
		sections = []documentSection{
			spec("button-split-actions", "主动作与独立菜单", "左侧直接执行导出示例；右侧只打开其他导出选项。两个区域各自获得焦点。", buttonCode("split"), func(c *ui.Context, d *buttonExample) {
				action, menu := mila.SplitButton(c, &d.Open, "导出", "其他导出选项", mila.ButtonOptions{Style: buttonStyle(d), Icon: icons.Download()})
				action.OnClick(func() { d.Last = "已触发默认导出示例；未写入真实文件。" })
				menu.Popup(func(panel ui.Element) {
					mila.StyleMenuPanel(c, panel, s.Appearance)
					for _, label := range []string{"导出 Markdown", "导出 JSON"} {
						c.Key(label)
						mila.StyleMenuItem(c, menu.Item()).Label(label).Children(func() { ui.Text(c, label) }).OnClick(func() { d.Last = "已选择“" + label + "”示例；未写入真实文件。" })
					}
				})
			}, true),
		}
	case "button-loading":
		sections = []documentSection{
			s.loadingSpec("button-loading-text", "文字与加载图标", "点击提交进入本地处理中状态，使用下方设置结束；没有真实任务。", "loading-text", nil, false),
			s.loadingSpec("button-loading-replace", "原图标替换为加载", "提交后用加载指示替换原图标，文字、宽度和位置保持稳定。", "loading-replace", icons.Download(), false),
			s.loadingSpec("button-loading-icon", "纯图标加载", "加载占用原图标位置，保留方形命中区域和可访问名称。", "loading-icon", icons.RefreshCw(), true),
		}
	case "button-motion":
		sections = []documentSection{
			spec("button-motion-icon", "图标转动", "点击让刷新图标转动一圈，文字保持静止；只演示动效，不发起请求。", buttonCode("motion"), func(c *ui.Context, d *buttonExample) {
				mila.Button(c, "转动图标", mila.ButtonOptions{Style: buttonStyle(d), Icon: icons.RefreshCw(), IconAngle: d.Angle}).OnClick(func() { d.Angle += 360 })
			}, true),
			spec("button-motion-toggle", "图标随状态转向", "同一按钮切换展开状态，箭头在原位转向；减少动效后立即呈现新方向。", buttonCode("motion-toggle"), func(c *ui.Context, d *buttonExample) {
				angle := float32(0)
				if d.On {
					angle = 180
				}
				mila.ToggleButton(c, &d.On, "展开详情", mila.ButtonOptions{Style: buttonStyle(d), Icon: icons.ChevronDown(), IconAngle: angle})
			}, true),
		}
	}
	sections = append(sections, documentSection{ID: "contract", Title: "操作约定", Body: func(c *ui.Context, width float32) {
		ui.Text(c, buttonContract(kind)).FontSize(mila.FontBody).LineHeight(1.7)
	}})
	sections = append(sections, documentSection{ID: "api", Title: "API", Body: func(c *ui.Context, width float32) {
		for _, row := range buttonAPI(kind) {
			ui.Column(c).FillWidth().Gap(6).Padding(12, 0).BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border.Alpha(.4)).Children(func() {
				ui.Text(c, row[0]).Font("monospace").FontSize(13).Selectable()
				ui.Text(c, row[1]).FontSize(mila.FontBody).LineHeight(1.6).TextColor(mila.Colors(s.Dark).Secondary)
			})
		}
	}})
	return sections
}

func buttonAPI(kind string) [][2]string {
	common := [][2]string{{"ButtonStyle", "Variant、Size、Disabled、Busy、ReduceMotion；统一外观与可用状态。"}, {"ButtonOptions", "Style、Icon、EndIcon、Progress、IconAngle；图标为装饰，宿主持有资源与动效目标。"}}
	var specific [][2]string
	switch kind {
	case "button-toggle":
		specific = [][2]string{{"ToggleButton(c, on, label, options) → ui.Element", "on 为持续复用的 *bool；原生按下状态，OnChange 观察切换后的值。"}}
	case "button-mode":
		specific = [][2]string{{"ModeButton(c, second, first, alternate, style) → ui.Element", "second 为宿主持有的 *bool；first / alternate 是 ButtonMode（Label、Icon、Variant），名称与外观原位切换。"}}
	case "button-menu":
		specific = [][2]string{{"MenuButton(c, open, label, options) → ui.MenuParts", "open 为宿主持有的 *bool；在同一构建内填写 Popup 和原生菜单项，不跨帧保存 parts。"}}
	case "button-split":
		specific = [][2]string{{"SplitButton(c, open, label, menuLabel, options) → (ui.Element, ui.MenuParts)", "分别返回默认动作按钮和原生菜单 parts；只在当前构建接线，不跨帧保存。"}}
	case "button-loading":
		specific = [][2]string{{"LoadingButton(c, label, options) → ui.Element", "始终预留进度槽；Style.Busy 决定是否处理中，Style.IconOnly 选择纯图标形态。"}}
	case "button-icon":
		specific = [][2]string{{"IconButton(c, label, icon, style) → ui.Element", "label 同时提供可访问名称与提示；方形目标中保留图标／处理中指示的位置。"}}
	default:
		specific = [][2]string{{"Button(c, label, options) → ui.Element", "普通原生动作；OnClick 接宿主回调。EndIcon 为后置图标，IconAngle 为前置图标的旋转目标。"}}
	}
	return append(specific, common...)
}

func renderButtonFaces(c *ui.Context, d *buttonExample) {
	for _, item := range []struct {
		label   string
		variant mila.Variant
	}{{"保存", mila.Primary}, {"取消", mila.Neutral}, {"稍后处理", mila.Quiet}, {"移除", mila.Danger}} {
		c.Key(item.label)
		style := buttonStyle(d)
		style.Variant = item.variant
		mila.Button(c, item.label, mila.ButtonOptions{Style: style}).OnClick(func() { d.Last = "已触发“" + item.label + "”示例；不改变真实数据。" })
	}
}

func renderButtonSizes(c *ui.Context, d *buttonExample) {
	for _, item := range []struct {
		label string
		size  mila.Size
	}{{"紧凑", mila.Small}, {"标准", mila.Medium}, {"宽松", mila.Large}} {
		c.Key(item.label)
		mila.Button(c, item.label, mila.ButtonOptions{Style: mila.ButtonStyle{Size: item.size}}).OnClick(func() { d.Last = "已触发“" + item.label + "”尺寸示例。" })
	}
}

func (s *State) buttonMenu(c *ui.Context, menu ui.MenuParts, d *buttonExample) {
	menu.Popup(func(panel ui.Element) {
		mila.StyleMenuPanel(c, panel, s.Appearance)
		for _, label := range []string{"复制链接", "重命名", "归档"} {
			c.Key(label)
			mila.StyleMenuItem(c, menu.Item()).Label(label).Children(func() { ui.Text(c, label) }).OnClick(func() { d.Last = "已选择“" + label + "”；仅记录本地示例意图。" })
		}
	})
}

func (s *State) loadingSpec(id, title, description, codeID string, icon *ui.SVG, iconOnly bool) documentSection {
	return documentSection{ID: id, Title: title, Body: func(c *ui.Context, width float32) {
		d := buttonExampleState(&s.ButtonFamily.Examples, id)
		ui.Text(c, description).FontSize(mila.FontBody).TextColor(mila.Colors(s.Dark).Secondary).LineHeight(1.6)
		s.documentExample(c, documentExampleOptions{ID: id, Label: title, Code: buttonCode(codeID), Preview: func() {
			style := buttonStyle(d)
			style.Busy = d.Busy
			style.Variant = mila.Primary
			style.IconOnly = iconOnly
			button := mila.LoadingButton(c, "提交", mila.ButtonOptions{Style: style, Icon: icon}).AlignSelf(ui.Start)
			if iconOnly {
				button.Tooltip("提交")
			}
			button.OnClick(func() { d.Busy = true })
		}, Settings: func() {
			ui.Row(c).Wrap().Gap(16).Children(func() {
				ui.Checkbox(c, &d.Busy, "模拟处理中")
				ui.Checkbox(c, &d.Reduced, "减少此示例动效")
			})
		}})
	}}
}

func buttonContract(kind string) string {
	switch kind {
	case "button-toggle":
		return "宿主持有开关值；Space 或点击切换，Tab / Shift+Tab 移动焦点。高亮表示持续开启，原生按下语义提供状态，不能只凭鼠标按住判断。"
	case "button-mode":
		return "宿主持有当前模式。点击或 Space 原位切换，保持同一控件身份、焦点及足以容纳两种名称的宽度。可访问名称同时说明当前模式和下一模式；它不是同时展示多个选项的分段选择器。"
	case "button-menu", "button-split":
		return "原生菜单处理 Enter / Space / 向下打开、方向键选择、Escape 关闭与焦点返回。菜单选择和主动作分别接线；未选择、关闭或重复打开不能执行动作。"
	case "button-loading":
		return "处理中阻止重复激活，进度槽始终保留。宿主负责实际任务及完成／失败，按钮不启动计时器，不自行宣称成功。减少动画保留静态处理中提示。"
	case "button-motion":
		return "只移动图标，文字和命中区域保持稳定。动效由显式状态变化触发；遵循系统及局部减少动画设置，不用持续转动冒充真实任务。此页是原生旋转，未接入图形形变引擎。"
	default:
		return "Tab / Shift+Tab 移动焦点，Enter / Space 执行动作。禁用和处理中不接收激活。纯图标必须有明确名称与提示；图标继承当前文字颜色，业务执行与结果由宿主负责。"
	}
}
