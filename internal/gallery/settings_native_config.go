package gallery

import (
	"encoding/json"
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"sort"
)

type SettingsNativeConfigDemo struct {
	Host     ProgramNativeHost
	Model    mila.NativeConfigState
	Defaults mila.NativeDefaults
	Section  string
}

func NewSettingsNativeConfigDemo() *SettingsNativeConfigDemo {
	d := &SettingsNativeConfigDemo{Section: "原生配置"}
	d.Model.Operation = *d.Host.operation("config-account-A")
	d.Model.MemoryOperation = *d.Host.operation("native-memory-account-A")
	d.Model.Writable = true
	d.Model.FineApproval = true
	d.Model.Source = "公开合成配置层\n/synthetic/native/config.toml\n优先顺序由宿主提供，不读取系统配置"
	d.Model.ParsedFact = "公开合成权威快照 v1"
	d.Model.Memory = "公开示例：这是原生记忆测试正文，与主体记忆无关。"
	d.Model.Capability = "公开合成能力目录 · 非真实CLI查询"
	d.Model.Fields = map[string]*mila.NativeConfigField{}
	for _, id := range []string{"model", "effort", "plan_effort", "service_tier", "verbosity", "summary", "profile", "approval", "sandbox", "search", "login_shell", "tool_path", "approval_sandbox", "approval_rules", "approval_mcp", "approval_request", "approval_exec", "context_window", "compact_threshold", "memory", "memory_generate", "memory_use", "analytics", "feedback", "check_update"} {
		f := &mila.NativeConfigField{Supported: true}
		f.Choices = []string{"公开选项A", "公开选项B"}
		v := "公开选项A"
		if id == "context_window" || id == "compact_threshold" {
			v = "9007199254740993"
		}
		programNativeField(&d.Host, &f.Text, id, v)
		programNativeField(&d.Host, &f.Flag, id+"-flag", true)
		d.Model.Fields[id] = f
	}
	d.Model.Raw = d.snapshot()
	for _, x := range []struct {
		f     *mila.PreferenceField[string]
		id, v string
	}{{&d.Defaults.Model, "default-model", "目录外合法模型"}, {&d.Defaults.Effort, "default-effort", "medium"}, {&d.Defaults.Mode, "default-mode", "普通"}, {&d.Defaults.Permission, "default-permission", "只读"}, {&d.Defaults.Fast, "default-fast", "普通"}} {
		programNativeField(&d.Host, x.f, x.id, x.v)
	}
	d.Defaults.Intervals = make([]mila.PreferenceField[mila.NativeCapacityInterval], 3)
	for i, v := range []mila.NativeCapacityInterval{{Amount: "1", Unit: "分钟"}, {Amount: "2", Unit: "分钟"}, {Amount: "30", Unit: "秒"}} {
		programNativeField(&d.Host, &d.Defaults.Intervals[i], fmt.Sprint("capacity-", i), v)
	}
	programNativeField(&d.Host, &d.Defaults.Capacity, "capacity-auto", false)
	d.Defaults.CatalogFact = "公开合成缓存 · 程序v0示例 · 账号A · 采样时点由宿主提供"
	d.Defaults.CurrentSession = "未观察，不受默认保存替代"
	for i := 0; i < 3; i++ {
		r := &mila.NativeModelRow{ID: fmt.Sprint("model-", i), Name: fmt.Sprint("公开模型 ", i), Capability: "合成目录：medium；Fast不支持"}
		programNativeField(&d.Host, &r.Favorite, r.ID+"-favorite", false)
		programNativeField(&d.Host, &r.Hidden, r.ID+"-hidden", false)
		programNativeField(&d.Host, &r.Order, r.ID+"-order", fmt.Sprint(i))
		d.Defaults.Models = append(d.Defaults.Models, r)
	}
	return d
}
func (d *SettingsNativeConfigDemo) snapshot() string {
	values := map[string]json.RawMessage{}
	_ = json.Unmarshal([]byte(d.Model.Raw), &values)
	for id, f := range d.Model.Fields {
		if configFlag(id) {
			values[id], _ = json.Marshal(f.Flag.Stored)
		} else {
			values[id], _ = json.Marshal(f.Text.Stored)
		}
	}
	raw, _ := json.MarshalIndent(values, "", "  ")
	return string(raw)
}
func configFlag(id string) bool {
	for _, v := range []string{"login_shell", "approval_sandbox", "approval_rules", "approval_mcp", "approval_request", "approval_exec", "memory", "memory_generate", "memory_use", "analytics", "feedback", "check_update"} {
		if v == id {
			return true
		}
	}
	return false
}
func (d *SettingsNativeConfigDemo) adoptRaw(raw string, apply bool) bool {
	values := map[string]json.RawMessage{}
	if json.Unmarshal([]byte(raw), &values) != nil {
		return false
	}
	keys := make([]string, 0, len(values))
	for id := range values {
		keys = append(keys, id)
	}
	sort.Strings(keys)
	// Validate the complete synthetic snapshot before changing any field.
	for _, id := range keys {
		if d.Model.Fields[id] == nil {
			continue
		}
		if configFlag(id) {
			var v bool
			if json.Unmarshal(values[id], &v) != nil {
				return false
			}
		} else {
			var v string
			if json.Unmarshal(values[id], &v) != nil {
				return false
			}
		}
	}
	if !apply {
		return true
	}
	for _, id := range keys {
		f := d.Model.Fields[id]
		if f == nil {
			continue
		}
		if configFlag(id) {
			var v bool
			_ = json.Unmarshal(values[id], &v)
			f.Flag.Value = v
			f.Flag.Stored = v
		} else {
			var v string
			_ = json.Unmarshal(values[id], &v)
			f.Text.Value = v
			f.Text.Stored = v
		}
	}
	return true
}
func (d *SettingsNativeConfigDemo) View(c *ui.Context) {
	mila.SettingsPage(c, true, &d.Host.Scroll, func() { d.content(c) })
}

func (d *SettingsNativeConfigDemo) content(c *ui.Context) {

	mila.StyleInput(c, ui.Select(c, &d.Section, []string{"原生配置", "模型与默认"}))
	c.Key("config")
	ui.Column(c).Hidden(d.Section != "原生配置").Children(func() {
		prefs := d.preferences(c, "原生配置")
		change := d.change
		if prefs.Change == nil {
			change = nil
		}
		mila.NativeConfigSettings(c, &d.Model, mila.NativeConfigOptions{Preferences: prefs, Change: change, Check: func(r mila.ManagedRequest) { d.Host.Last = "核对原配置请求 " + r.Operation }, Reload: func() { d.Host.Last = "重读意图；保留现有稿" }, Parse: func(raw string) {
			if d.adoptRaw(raw, false) {
				d.Model.ParsedFact = "公开合成稿解析有效；保存后才替换权威快照"
			} else {
				d.Model.ParsedFact = "合成稿解析失败；保留原文与权威快照"
			}
		}})
	})
	c.Key("defaults")
	ui.Column(c).Hidden(d.Section != "模型与默认").Children(func() {
		mila.NativeDefaultsSettings(c, &d.Defaults, d.preferences(c, "模型与默认"), []string{"model-0", "model-1", "model-2"}, []string{"low", "medium"}, []string{"普通", "计划"}, []string{"只读", "按需询问"}, nil)
	})
	d.Host.controls(c)
}

func (*SettingsNativeConfigDemo) Title() string { return "原生固定配置与稳定默认" }

// Each retained alternative owns its current write and location callbacks.
// Hiding preserves pending receipts and editor state, but cannot end an edit.
func (d *SettingsNativeConfigDemo) preferences(c *ui.Context, section string) mila.PreferencePageOptions {
	o := d.Host.prefs(c)
	if d.Section != section {
		o.Change, o.Action, o.Locate = nil, nil, nil
	}
	return o
}

func (d *SettingsNativeConfigDemo) change(x mila.NativeConfigChange) {
	d.Host.Pending = append(d.Host.Pending, func(state mila.SaveState) {
		if x.Preference == nil && !x.Memory && state == mila.Confirmed {
			if !d.adoptRaw(x.Text, false) {
				state = mila.SaveFailed
			}
		}
		op := &d.Model.Operation
		if x.Memory {
			op = &d.Model.MemoryOperation
		}
		current := x.Request.Draft == op.Revision
		if !op.Receive(x.Request, state, op.Version+1, "公开合成回执") {
			return
		}
		if x.Preference != nil {
			p := x.Preference
			d.Host.Fields[p.Field](p.PreferenceRequest, state, "公开合成回执", "真实采用未验证")
			if state == mila.Confirmed && current {
				d.Model.Raw = d.snapshot()
			}
		}
		if x.Preference == nil && !x.Memory && state == mila.Confirmed && current {
			d.adoptRaw(x.Text, true)
		}
	})

}
