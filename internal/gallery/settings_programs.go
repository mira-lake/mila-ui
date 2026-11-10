package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"image"
	"image/color"
	"strings"
)

// ProgramNativeHost publishes only through the owning window. Set Update once
// after window creation. Synthetic controls never claim real storage or execution.
type ProgramNativeHost struct {
	Locate                     func(mila.SettingsTarget, ui.Element, bool)
	Window                     string
	bindWindow                 []func(string)
	Route                      func(mila.ManagedRequest)
	Closers                    []func()
	Width                      float32
	Composed, Active, TestOpen bool
	// Inactive follows the retaining host, independently of test-control layout.
	Inactive bool
	Update   func(func())
	Scroll   ui.ScrollState
	Pending  []func(mila.SaveState)
	Fields   map[string]func(mila.PreferenceRequest, mila.SaveState, string, string) bool
	Last     string
}

func (h *ProgramNativeHost) operation(id string) *mila.ManagedOperation {
	return &mila.ManagedOperation{Ref: mila.ManagedRef{ID: id, Source: "public-synthetic", Window: "g13-original-window"}, Version: 1}
}
func programNativeField[T comparable](h *ProgramNativeHost, f *mila.PreferenceField[T], id string, v T) {
	*f = mila.PreferenceField[T]{Ref: mila.PreferenceRef{Target: id, Window: "g13-original-window", Scope: "合成设置", Source: "public-synthetic"}, ID: id, Value: v, Stored: v, Known: true, StoredKnown: true, Version: 1}
	if h.Fields == nil {
		h.Fields = map[string]func(mila.PreferenceRequest, mila.SaveState, string, string) bool{}
	}
	h.Fields[id] = f.Receive
	h.Closers = append(h.Closers, f.Close)
	h.bindWindow = append(h.bindWindow, func(window string) { f.Ref.Window = window })
}

// width is supplied by the composed host; standalone consumers use their window.
func (h *ProgramNativeHost) width(c *ui.Context) float32 {
	if h.Width > 0 {
		return h.Width
	}
	w, _ := c.Size()
	return max(0, w-40) // SettingsPage owns 20 DIP on each side.
}
func (h *ProgramNativeHost) prefs(c *ui.Context) mila.PreferencePageOptions {
	o := mila.PreferencePageOptions{Width: h.width(c), Change: func(x mila.PreferenceChange) {
		fn := h.Fields[x.Field]
		h.Pending = append(h.Pending, func(state mila.SaveState) {
			if fn != nil {
				fn(x.PreferenceRequest, state, "合成回执", "未验证真实采用")
			}
		})
	}, Action: func(id string) { h.Last = id }}
	o.Locate = h.Locate
	if h.Inactive || (h.Composed && !h.Active) {
		o.Change = nil
		o.Action = nil
		o.Locate = nil
	}
	return o
}
func (h *ProgramNativeHost) options(c *ui.Context, receive func(mila.ProgramIntent, mila.SaveState)) mila.ProgramsOptions {
	return mila.ProgramsOptions{Width: h.width(c), Intent: func(x mila.ProgramIntent) {
		h.Last = x.Request.Operation + " · " + x.Request.Ref.ID
		h.Pending = append(h.Pending, func(state mila.SaveState) { receive(x, state) })
	}, Read: func(r mila.ManagedRequest) {
		h.Last = "只读/核对 · " + r.Operation + " · " + r.Ref.ID
		if h.Route != nil {
			h.Route(r)
		}
	}, Cancel: func(r mila.ManagedRequest) {
		h.Last = "取消原请求意图 · " + r.Ref.ID + " · 未确认外部取消"
	}, Refresh: func() { h.Last = "重新读取合成观察；未执行程序" }}
}
func (h *ProgramNativeHost) controls(c *ui.Context) { h.test(c, func() { h.receipts(c) }) }
func (h *ProgramNativeHost) test(c *ui.Context, body func()) {
	if !h.Composed {
		body()
		return
	}
	c.Key("synthetic-test-controls")
	mila.AdvancedSettings(c, "演示与回执测试", &h.TestOpen, body)
}

func (h *ProgramNativeHost) receipts(c *ui.Context) {
	mila.SettingsGroup(c, "合成宿主回包", "经原 Window.Update；本示例只处理最近发起的原请求，批量其余项保持待回包。", func() {
		ui.Text(c, h.Last).Selectable()
		for _, a := range []struct {
			label string
			s     mila.SaveState
		}{{"合成确认原请求", mila.Confirmed}, {"合成失败保稿", mila.SaveFailed}, {"合成结果未知", mila.SaveUnknown}} {
			a := a
			mila.StyleButton(c, ui.Button(c, a.label), mila.ButtonStyle{Size: mila.Small, Disabled: h.Update == nil || len(h.Pending) == 0}).OnClick(func() {
				if h.Update != nil && len(h.Pending) > 0 {
					reply := h.Pending[len(h.Pending)-1]
					h.Update(func() { reply(a.s) })
				}
			})
		}
	})
}
func programNativeReceive(op *mila.ManagedOperation, x mila.ProgramIntent, state mila.SaveState, adopt func()) {
	if op.Receive(x.Request, state, op.Version+1, "合成回执 · 不代表真实业务") && state == mila.Confirmed && adopt != nil {
		adopt()
	}
}

type SettingsProgramsDemo struct {
	Host  ProgramNativeHost
	Model mila.ProgramsState
}

func NewSettingsProgramsDemo() *SettingsProgramsDemo {
	d := &SettingsProgramsDemo{}
	for i, name := range []string{"Codex", "公开演示程序"} {
		op := d.Host.operation(fmt.Sprint("program-", i))
		r := &mila.ProgramRow{Ref: op.Ref, Version: 1, Operation: op, Name: name, VersionText: "v0.0.0-public-example", Status: "更新状态未知", Path: "/synthetic/bin/program", PathDraft: "/synthetic/bin/program", Method: "宿主提供的安装方式", Checked: "公开合成采样", Running: "未观测", Installed: true, Supported: i == 0, Managed: i == 0, Favorite: false, History: "维护记录（公开合成）\n尚未执行安装、更新或修复。", Output: strings.Repeat("公开合成维护输出：保留完整中段与尾部。\n", 60) + "维护输出末尾"}
		d.Model.Rows = append(d.Model.Rows, r)
	}
	d.Model.Selected = d.Model.Rows[0].Ref.ID
	img := image.NewNRGBA(image.Rect(0, 0, 128, 64))
	for y := 8; y < 56; y++ {
		for x := 8; x < 120; x++ {
			img.Set(x, y, color.NRGBA{R: 70, G: 130, B: 160, A: 180})
		}
	}
	bitmap := ui.NewBitmap(img)
	for i, name := range []string{"Codex", "未接入程序的共享图标"} {
		op := d.Host.operation(fmt.Sprint("icon-", i))
		d.Model.Assets = append(d.Model.Assets, &mila.ProgramIconAsset{Ref: op.Ref, Version: 1, Operation: op, Name: name, Bitmap: bitmap, Candidate: bitmap, Custom: true, Fact: "公开生成128×64透明候选，无文件读取"})
	}
	return d
}
func (d *SettingsProgramsDemo) View(c *ui.Context) {
	mila.SettingsPage(c, true, &d.Host.Scroll, func() { d.content(c) })
}

func (d *SettingsProgramsDemo) content(c *ui.Context) {

	mila.ProgramsSettings(c, &d.Model, d.Host.options(c, func(x mila.ProgramIntent, state mila.SaveState) {
		for _, r := range d.Model.Rows {
			if r.Ref == x.Request.Ref {
				programNativeReceive(r.Operation, x, state, func() {
					r.Version = r.Operation.Version
					if x.Request.Operation == "managed" {
						r.Managed = x.Value == "true"
					}
					if x.Request.Operation == "favorite" {
						r.Favorite = x.Value == "true"
					}
				})
			}
		}
		for _, r := range d.Model.Assets {
			if r.Ref == x.Request.Ref {
				programNativeReceive(r.Operation, x, state, func() {
					r.Version = r.Operation.Version
					if x.Request.Operation == "upload-icon" {
						r.Bitmap = x.Picture
						r.Custom = true
					}
					if x.Request.Operation == "restore-icon" {
						r.Custom = false
					}
				})
			}
		}
	}))
	d.Host.controls(c)
}

func (*SettingsProgramsDemo) Title() string { return "程序与共享图标" }

func (h *ProgramNativeHost) close() {
	for _, close := range h.Closers {
		close()
	}
	h.Closers = nil
	h.bindWindow = nil
	h.Fields = nil
	h.Locate = nil
	h.Pending = nil
	h.Update = nil
	h.Route = nil
}

func (h *ProgramNativeHost) attach(window string) {
	if h.Window == window {
		return
	}
	h.Window = window
	for _, bind := range h.bindWindow {
		bind(window)
	}
}
