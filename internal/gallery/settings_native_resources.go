package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"strings"
)

type SettingsNativeResourcesDemo struct {
	Scenario           string
	Host               ProgramNativeHost
	Model              mila.NativeResourcesState
	Installed, Catalog map[mila.NativeResourceKind][]*mila.NativeResourceRow
}

func NewSettingsNativeResourcesDemo() *SettingsNativeResourcesDemo {
	d := &SettingsNativeResourcesDemo{Installed: map[mila.NativeResourceKind][]*mila.NativeResourceRow{}, Catalog: map[mila.NativeResourceKind][]*mila.NativeResourceRow{}}
	d.Model.Kind = mila.NativeSkill
	d.Model.Categories = map[mila.NativeResourceKind]*mila.NativeResourceCategory{}
	for _, kind := range []mila.NativeResourceKind{mila.NativeSkill, mila.NativeMCP, mila.NativePlugin, mila.NativeApp, mila.NativeHook} {
		cat := &mila.NativeResourceCategory{}
		for i := 0; i < 18; i++ {
			op := d.Host.operation(fmt.Sprintf("%s-%d", kind, i))
			cat.Rows = append(cat.Rows, &mila.NativeResourceRow{Ref: op.Ref, Version: 1, Operation: op, Name: fmt.Sprintf("公开%s %d", kind, i), Source: "公开合成 /native/example", Installed: "已安装", Enabled: "已启用", Connection: "未知", Tools: "未知", Trust: "待确认本次定义", Detail: "公开定义；工具说明、参数与资源模板由宿主提供。", Raw: "{\"public_example\":true,\"exact_integer\":9007199254740993}", Actions: map[string]bool{"enable": true, "disable": true, "authenticate": kind == mila.NativeMCP, "install": false, "uninstall": true, "trust": kind == mila.NativeHook, "defer": kind == mila.NativeHook}})
		}
		d.Installed[kind] = cat.Rows
		for i := 0; i < 18; i++ {
			op := d.Host.operation(fmt.Sprintf("catalog-%s-%d", kind, i))
			d.Catalog[kind] = append(d.Catalog[kind], &mila.NativeResourceRow{Ref: op.Ref, Version: 1, Operation: op, Name: fmt.Sprintf("目录候选%s %d", kind, i), Source: "公开合成官方目录缓存", Installed: "未安装", Enabled: "不适用", Connection: "未观测", Tools: "未知", Trust: "待核定义", Raw: "公开目录正文", Actions: map[string]bool{"install": true}})
		}
		for _, r := range d.Installed[kind] {
			if kind != mila.NativeMCP {
				delete(r.Actions, "authenticate")
			}
			if kind != mila.NativeHook {
				delete(r.Actions, "trust")
				delete(r.Actions, "defer")
			}
		}
		cat.Page = mila.PageOptions{Page: 1, PageSize: 6, Total: -1}
		k := kind
		cat.Page.Next = func() { cat.Page.Page++; d.applyPage(k) }
		cat.Page.Previous = func() {
			if cat.Page.Page > 1 {
				cat.Page.Page--
				d.applyPage(k)
			}
		}
		d.Model.Categories[kind] = cat
	}
	for k := range d.Model.Categories {
		d.applyPage(k)
	}
	programNativeField(&d.Host, &d.Model.Queue, "native-queue", false)
	programNativeField(&d.Host, &d.Model.SessionPreference, "native-session", false)
	programNativeField(&d.Host, &d.Model.Idle, "native-idle", "30分钟")
	return d
}
func (d *SettingsNativeResourcesDemo) View(c *ui.Context) {
	mila.SettingsPage(c, true, &d.Host.Scroll, func() { d.content(c) })
}

func (d *SettingsNativeResourcesDemo) content(c *ui.Context) {

	if !d.Host.Composed {
		d.scenario(c)
	}
	mila.NativeResourcesSettings(c, &d.Model, mila.NativeResourcesOptions{Query: func(kind mila.NativeResourceKind, q string, catalog bool) {
		d.Model.Categories[kind].Page.Page = 1
		d.applyPage(kind)
	}, Preferences: d.Host.prefs(c), ProgramsOptions: d.Host.options(c, func(x mila.ProgramIntent, state mila.SaveState) {
		for _, dataset := range []map[mila.NativeResourceKind][]*mila.NativeResourceRow{d.Installed, d.Catalog} {
			for _, rows := range dataset {
				for _, r := range rows {
					if r.Ref == x.Request.Ref {
						programNativeReceive(r.Operation, x, state, func() { r.Version = r.Operation.Version; r.Enabled = "合成确认：" + x.Request.Operation })
					}
				}
			}
		}
	})})
	if d.Host.Composed {
		d.Host.test(c, func() { d.scenario(c); d.Host.receipts(c) })
	} else {
		d.Host.controls(c)
	}
}

func (*SettingsNativeResourcesDemo) Title() string { return "CLI原生五类资源与直通" }

func (d *SettingsNativeResourcesDemo) applyPage(kind mila.NativeResourceKind) {
	cat := d.Model.Categories[kind]
	all := d.Installed[kind]
	if cat.Catalog {
		all = d.Catalog[kind]
	}
	filtered := []*mila.NativeResourceRow{}
	for _, r := range all {
		if strings.Contains(strings.ToLower(r.Name), strings.ToLower(cat.Query)) {
			filtered = append(filtered, r)
		}
	}
	start := (cat.Page.Page - 1) * 6
	if start > len(filtered) {
		start = len(filtered)
	}
	end := min(start+6, len(filtered))
	cat.Rows = filtered[start:end]
	cat.Page.Loaded = end - start
	cat.Page.HasMore = end < len(filtered)
	cat.Status = mila.CollectionStatus{Count: end - start}
	cat.Unavailable = ""
	switch d.Scenario {
	case "读取中":
		cat.Status.Loading = true
	case "目录失败保旧":
		cat.Status.Error = "公开合成502 NATIVE_PLUGINS_RESPONSE_INVALID"
	case "未知":
		cat.Status.Unknown = true
	case "空目录":
		cat.Rows = nil
		cat.Status.Count = 0
		cat.Page.Loaded = 0
		cat.Page.HasMore = false
	case "不支持":
		cat.Unavailable = "此合成来源不支持本类；保留先前只读观察"
	}

}

func (d *SettingsNativeResourcesDemo) scenario(c *ui.Context) {
	mila.StyleInput(c, ui.Select(c, &d.Scenario, []string{"正常", "读取中", "目录失败保旧", "未知", "空目录", "不支持"})).OnChange(func() { d.applyPage(d.Model.Kind) })
}
