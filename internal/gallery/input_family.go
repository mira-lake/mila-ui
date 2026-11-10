package gallery

import (
	"strings"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
)

type inputExample struct {
	Value, Second, Choice, Last, Sent         string
	Disabled, ReadOnly, Invalid, Reveal, Busy bool
	Code                                      *mila.CodeInputState
}
type inputFamilyDemo struct {
	Examples map[string]*inputExample
	Previews map[string]*inputExample
}

func inputExampleState(states *map[string]*inputExample, id string) *inputExample {
	if *states == nil {
		*states = map[string]*inputExample{}
	}
	if (*states)[id] == nil {
		d := &inputExample{Choice: "浙江", Code: mila.NewCodeInput(6)}
		switch strings.TrimPrefix(id, "input-") {
		case "segments":
			d.Value, d.Second = "0571", "26888888"
		case "select":
			d.Value = "西湖区，杭州"
		case "number":
			d.Value = "5"
		case "decimal":
			d.Value = "12.50"
		case "affixes":
			d.Value = "100"
		case "password-disabled":
			d.Value = "demo-only"
		}
		(*states)[id] = d
	}
	return (*states)[id]
}

type inputSpec struct{ ID, Title, Description string }

func inputSpecs(kind string) []inputSpec {
	switch kind {
	case "input-text":
		return []inputSpec{{"plain", "普通输入", "编辑单行文字，原生选择、撤销与键盘操作保持可用。"}}
	case "input-icon":
		return []inputSpec{{"icon", "前置图标", "用搜索图标辅助识别，图标不是输入值。"}, {"end-icon", "后置图标", "后置图标提供装饰信息，点击动作另用按钮表达。"}}
	case "input-prefix":
		return []inputSpec{{"prefix", "文字前缀", "固定美元符号保持在编辑内容之前，不参与可编辑值。"}}
	case "input-affixes":
		return []inputSpec{{"affixes", "文字前后缀", "前置币种符号与后置单位共同说明当前字段。"}}
	case "input-placeholder":
		return []inputSpec{{"placeholder", "占位提示", "空时显示 sk-… 提示，输入后消失；提示不算已填写或已保存的值。"}}
	case "input-label-help":
		return []inputSpec{{"label-help", "标签与说明", "标签说明要填什么，常驻帮助说明约束；它们不占用输入值。"}}
	case "input-tooltip":
		return []inputSpec{{"tooltip", "悬浮提示", "悬停查看补充提示，字段本身仍有明确名称。"}}
	case "input-password":
		return []inputSpec{{"password", "内置显示切换", "眼睛按钮只切换当前本地密码的呈现，保留编辑内容。"}, {"password-outside", "外置显示按钮", "同一原生输入搭配独立按钮，展示另一种明确的排列。"}, {"password-disabled", "禁用密码输入", "不可编辑时保留密码遮罩；此处为合成演示内容。"}}
	case "input-appearance":
		return []inputSpec{{"outlined", "轮廓外观", "以弱边界界定字段，焦点与错误状态有明确反馈。"}, {"filled", "填充外观", "用表面色区分输入区，聚焦和错误仍可辨认。"}, {"underlined", "底线外观", "以底边界表达字段，保留同一原生编辑行为。"}, {"custom-edge", "局部边框颜色", "自定义只影响静止边框，焦点与错误颜色继续优先。"}, {"textarea", "多行外观", "长文字使用真实原生文本域；它有自己的行数与编辑语义。"}}
	case "input-segments":
		return []inputSpec{{"segments", "分段字段输入组", "区号与号码各自编辑，值和焦点分别保留，不是分段选择器。"}}
	case "input-action":
		return []inputSpec{{"action-text", "输入与文字按钮", "输入框与提交按钮紧凑衔接；Enter 和点击使用同一入口。"}, {"action-prefix", "协议前缀与搜索按钮", "固定协议、可编辑地址及独立搜索动作各有自己的职责。"}}
	case "input-select":
		return []inputSpec{{"select", "选择与文本输入", "选择省份不会清空地址，两份值分别由宿主持有。"}}
	case "input-loading":
		return []inputSpec{{"loading-icon", "图标操作加载", "搜索动作处理中使用前轮的加载按钮，继续编辑不覆盖已提交内容。"}, {"loading-text", "文字操作加载", "文字按钮保留自己的进度槽，处理中阻止重复提交。"}}
	case "input-code":
		return []inputSpec{{"code-digits", "六位数字验证码", "逐格输入或粘贴完整验证码，填满后等待明确操作。"}, {"code-uppercase", "字母数字与大写格式", "接受字母数字，输入小写时转为大写，不执行登录或订阅请求。"}}
	case "input-number":
		return []inputSpec{{"number", "整数步进", "减／加操作收在同一个输入外框内，也可用上下键调整；范围为 0 到 10。"}, {"decimal", "精确小数步进", "同一内嵌布局，步长为 0.05；精确调整小数值。"}}
	}
	return nil
}

func inputOptions(id string, d *inputExample) mila.InputOptions {
	o := mila.InputOptions{Label: "输入示例", Placeholder: "请输入内容", Disabled: d.Disabled, ReadOnly: d.ReadOnly, Invalid: d.Invalid}
	switch id {
	case "plain":
		o.Label, o.Placeholder = "项目名称", "请输入项目名称"
	case "icon":
		o.Label, o.Placeholder, o.Icon = "按名称搜索", "搜索项目", icons.Search()
	case "end-icon":
		o.Label, o.Placeholder, o.EndIcon = "邮箱地址", "name@example.com", icons.Mail()
	case "prefix":
		o.Label, o.Placeholder, o.Prefix = "金额（美元）", "输入金额", "$"
	case "affixes":
		o.Label, o.Prefix, o.Suffix = "金额（人民币）", "¥", "RMB"
	case "placeholder":
		o.Label, o.Placeholder, o.Password = "新的 API Key", "sk-…", true
	case "label-help":
		o.Label, o.Placeholder = "项目名称", "例如 mila-ui"
	case "tooltip":
		o.Label, o.Placeholder = "补充提示示例", "输入一个编号"
	case "password":
		o.Label, o.Placeholder, o.Password, o.Reveal = "本地密码", "输入密码", true, &d.Reveal
	case "password-outside":
		o.Label, o.Placeholder, o.Password = "外置切换密码", "输入密码", !d.Reveal
	case "password-disabled":
		o.Label, o.Password, o.Disabled = "禁用密码", true, true
	case "filled":
		o.Appearance = mila.InputFilled
	case "underlined":
		o.Appearance = mila.InputUnderlined
	case "custom-edge":
		o.Label = "自定义边框"
	case "action-text":
		o.Label, o.Placeholder = "提交内容", "输入后提交"
	case "action-prefix":
		o.Label, o.Placeholder, o.Prefix = "网站地址（不含协议）", "example.com", "https://"
	case "select":
		o.Label, o.Placeholder = "详细地址", "输入街道地址"
	case "loading-icon", "loading-text":
		o.Label, o.Placeholder = "搜索内容", "输入搜索内容"
	}
	return o
}

func (s *State) inputSections(kind string) []documentSection {
	var sections []documentSection
	for _, spec := range inputSpecs(kind) {
		sections = append(sections, documentSection{ID: spec.ID, Title: spec.Title, Body: func(c *ui.Context, width float32) {
			d := inputExampleState(&s.InputFamily.Examples, spec.ID)
			ui.Text(c, spec.Description).FontSize(mila.FontBody).TextColor(mila.Colors(s.Dark).Secondary).LineHeight(1.6)
			o := documentExampleOptions{ID: spec.ID, Label: spec.Title, Code: inputCode(spec.ID, d), Preview: func() {
				ui.Column(c).Width(min(float32(420), max(float32(0), width-48))).MinWidth(0).Gap(12).Children(func() { renderInputExample(c, spec.ID, d) })
			}, Settings: func() {
				ui.Row(c).Wrap().Gap(16).Children(func() {
					ui.Checkbox(c, &d.Disabled, "禁用此示例")
					if kind != "input-number" {
						ui.Checkbox(c, &d.ReadOnly, "只读此示例")
					}
					if kind == "input-loading" {
						ui.Checkbox(c, &d.Busy, "模拟处理中")
					} else if kind != "input-code" && kind != "input-number" {
						ui.Checkbox(c, &d.Invalid, "展示错误状态")
					}
				})
			}}
			if d.Last != "" {
				o.Feedback = func() { ui.Text(c, d.Last).FontSize(mila.FontBody).LineHeight(1.6) }
			}
			s.documentExample(c, o)
		}})
	}
	sections = append(sections, documentSection{ID: "contract", Title: "操作约定", Body: func(c *ui.Context, width float32) {
		ui.Text(c, inputContract(kind)).FontSize(mila.FontBody).LineHeight(1.7)
	}}, documentSection{ID: "api", Title: "API", Body: func(c *ui.Context, width float32) {
		for _, line := range inputAPI(kind) {
			ui.Text(c, line).FontSize(mila.FontBody).LineHeight(1.7).Selectable()
		}
	}})
	return sections
}

func renderInputExample(c *ui.Context, id string, d *inputExample) {
	o := inputOptions(id, d)
	switch id {
	case "label-help":
		errorText := ""
		if d.Invalid {
			errorText = "请核对项目名称。"
		}
		mila.SettingRow(c, mila.FieldOptions{Label: "项目名称", Help: "使用便于辨认的名称。", Error: errorText, Stacked: true}, func() ui.Element { return mila.Input(c, &d.Value, o) })
	case "tooltip":
		mila.Input(c, &d.Value, o).Tooltip("编号可以包含数字和字母。")
	case "password", "password-disabled":
		mila.PasswordInput(c, &d.Value, o)
	case "password-outside":
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Children(func() { mila.Input(c, &d.Value, o) })
			label := "显示"
			if d.Reveal {
				label = "隐藏"
			}
			mila.Button(c, label, mila.ButtonOptions{Style: mila.ButtonStyle{Disabled: d.Disabled}}).OnClick(func() { d.Reveal = !d.Reveal })
		})
	case "custom-edge":
		edge := mila.Colors(c.Theme().Dark).Brand.Alpha(.6)
		o.BorderColor = &edge
		mila.Input(c, &d.Value, o)
	case "textarea":
		mila.StyleInput(c, ui.TextArea(c, &d.Value)).Height(100).Label("多行正文").Placeholder("写下多行内容…").Disabled(d.Disabled).ReadOnly(d.ReadOnly).Invalid(d.Invalid)
	case "segments":
		mila.InputGroup(c, "联系电话", []mila.InputSegment{
			{ID: "area", Value: &d.Value, Width: 88, Options: mila.InputOptions{Label: "区号", Placeholder: "区号", Disabled: d.Disabled, ReadOnly: d.ReadOnly, Invalid: d.Invalid}},
			{ID: "phone", Value: &d.Second, Options: mila.InputOptions{Label: "电话号码", Placeholder: "电话号码", Disabled: d.Disabled, ReadOnly: d.ReadOnly, Invalid: d.Invalid}},
		})
	case "select":
		mila.SelectInput(c, &d.Choice, []string{"浙江", "江苏", "上海"}, &d.Value, mila.SelectInputOptions{Input: o, SelectLabel: "省份"})
	case "action-text", "action-prefix", "loading-icon", "loading-text":
		action, icon, iconOnly, progress := "提交", (*ui.SVG)(nil), false, false
		if id == "action-prefix" || id == "loading-icon" {
			action, icon, iconOnly = "搜索", icons.Search(), true
		}
		if id == "loading-text" {
			action = "搜索"
		}
		if id == "loading-icon" || id == "loading-text" {
			progress = true
		}
		variant := mila.Primary
		if id == "action-prefix" {
			variant = mila.Neutral
		}
		mila.ActionInput(c, &d.Value, mila.ActionInputOptions{Input: o, Action: action, Icon: icon, IconOnly: iconOnly, Progress: progress, Busy: d.Busy, Variant: variant, Submit: func(value string) {
			d.Sent = value
			d.Last = "已记录本次“" + action + "”示例操作。"
			if progress {
				d.Busy = true
			}
		}})
	case "code-digits", "code-uppercase":
		label := "数字验证码"
		if id == "code-uppercase" {
			label = "字母数字验证码"
		}
		mila.CodeInput(c, d.Code, mila.CodeInputOptions{Label: label, Uppercase: id == "code-uppercase", Disabled: d.Disabled, ReadOnly: d.ReadOnly})
		if d.Code.Complete() {
			ui.Text(c, "已填写 6 位；等待明确验证操作。").FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
		}
	case "number", "decimal":
		lo, hi, step, label := "0", "10", "1", "数量"
		if id == "decimal" {
			lo, hi, step, label = "0.00", "100.00", "0.05", "精确金额"
		}
		ui.Column(c).Width(240).MaxWidthPercent(100).Children(func() {
			mila.DecimalInput(c, &d.Value, mila.DecimalInputOptions{Label: label, Min: lo, Max: hi, Step: step, Disabled: d.Disabled})
		})
	default:
		mila.Input(c, &d.Value, o)
	}
}

func inputCatalogEntry(index int, id, name, module, purpose string) CatalogEntry {
	return CatalogEntry{Index: index, ID: id, Name: name, ShortName: name, Purpose: purpose, NavigationGroup: "基础控件", NavigationModule: module, Category: "输入与选择", Doc: "docs/inputs.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.inputSections(id) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.inputSections(id) },
	}
}
func (s *State) inputPreview(c *ui.Context, entry CatalogEntry) {
	specs := inputSpecs(entry.ID)
	if len(specs) == 0 {
		return
	}
	d := inputExampleState(&s.InputFamily.Previews, entry.ID)
	renderInputExample(c, specs[0].ID, d)
}
func inputContract(kind string) string {
	switch kind {
	case "input-code":
		return "粘贴完整验证码从首格分配；短粘贴从当前格开始。输入推进焦点，空格退格返回上一位；左右键换格，Tab 依次经过。只接受明确字符范围，填满不自动提交。各格使用原生编辑／撤销，跨格分配不冒称一次原子撤销。"
	case "input-number":
		return "直接复用 MyGo 精确十进制输入：加减及上下键按步长变更，范围外／精度不符的文字保持并标错。合法值失焦后格式化，清空后失焦会恢复上一值；它与允许长期空白的普通文本草稿合同不同。"
	case "input-password":
		return "显示切换只改变本地密码的呈现，不读取存量凭证、不清空当前文字。隐藏时保留原生密码的剪贴板／输入法保护；只有主动显示后才按普通文本呈现。示例不执行登录或持久保存。"
	case "input-loading":
		return "点击和 Enter 共用一个明确提交入口；处理中阻止重复操作，仍可编辑下一份当前输入。提交时刻的内容由宿主持有，加载结束不自动宣称成功或清空新稿。"
	case "input-segments", "input-select":
		return "各字段及选择值分别由宿主持有，改变一项不自动清空另一项。Tab／原生选择键保持各控件语义，整体布局不吞掉字段的焦点、名称或错误状态。"
	default:
		return "输入值是宿主持有的一份当前草稿。图标、前后缀、占位、标签和帮助分别属于展示／说明，不自动拼进值。保留原生选择、撤销、输入法与 Enter；只读可选中，禁用不可编辑，错误不覆盖输入内容。"
	}
}
func inputAPI(kind string) []string {
	if kind == "input-code" {
		return []string{"CodeInput(c, *CodeInputState, CodeInputOptions) → ui.Element", "NewCodeInput(6) 创建一次；Value() 读取当前格，Complete() 检查是否填满。", "CodeInputOptions：Label、Alphanumeric、Uppercase、Disabled、ReadOnly；无自动提交。"}
	}
	if kind == "input-number" {
		return []string{"DecimalInput(c, value *string, DecimalInputOptions) → ui.Element", "DecimalInputOptions：Label、Min、Max、Step、Disabled；步长为正的精确十进制，默认 1。", "编辑、格式化、边界及加减步进行为由原生 MyGo DecimalInput 提供。"}
	}
	signature := "Input(c, value *string, InputOptions) → ui.Element（真实编辑器）"
	switch kind {
	case "input-password":
		signature = "PasswordInput(c, value *string, InputOptions) → ui.Element；Reveal 指向宿主持有的显示状态"
	case "input-segments":
		signature = "InputGroup(c, label, []InputSegment) → ui.Element；每段独立 ID／Value／Options／Width／Handle"
	case "input-select":
		signature = "SelectInput(c, selection, choices, value, SelectInputOptions) → ui.Element"
	case "input-action", "input-loading":
		signature = "ActionInput(c, value, ActionInputOptions) → ui.Element；Submit(string)、Busy、Progress 由宿主接线"
	}
	return []string{signature, "InputOptions：Label、Placeholder、Icon／EndIcon、Prefix／Suffix、Size、Appearance、BorderColor、Disabled／ReadOnly／Invalid、Password／Reveal。", "先设置稳定 c.Key，再构造控件；仅保存值、模型与 ui.Handle，不跨帧保存返回的 ui.Element。"}
}
