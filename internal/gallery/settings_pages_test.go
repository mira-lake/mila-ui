package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func pagesTester(d *SettingsPagesDemo, w *float32, dark bool) *ui.Tester {
	a := mila.NewAppearance(mila.AppearanceOptions{Mode: mila.AppearanceLight})
	if dark {
		a = mila.NewAppearance(mila.AppearanceOptions{Mode: mila.AppearanceDark})
	}
	return ui.NewTester(func(c *ui.Context) { c.SetTheme(a.Theme); d.View(c, *w, 844, a) }, 1280, 844)
}

func TestSettingsPagesAllWidthsThemes(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []float32{1280, 390} {
			t.Run(fmt.Sprintf("%v-%v", width, dark), func(t *testing.T) {
				d := NewSettingsPagesDemo()
				defer d.Close()
				w := width
				tt := pagesTester(d, &w, dark)
				for _, p := range settingsPageSpecs {
					d.Select(mila.SettingsTarget{Page: p.ID})
					tt.Frame()
					tt.Frame()
					if len(d.pages) == 0 {
						t.Fatal("page not mounted")
					}
					if dir := os.Getenv("G14_SHOTS"); dir != "" {
						f, err := os.Create(filepath.Join(dir, fmt.Sprintf("%s-%v-%v.png", p.ID, width, dark)))
						if err != nil {
							t.Fatal(err)
						}
						err = png.Encode(f, tt.Image())
						f.Close()
						if err != nil {
							t.Fatal(err)
						}
					}
				}
				if len(d.pages) != 20 {
					t.Fatal(len(d.pages))
				}
				if d.plugins == nil || len(d.plugins.All) != 12 {
					t.Fatal("same-source plugin data missing")
				}
			})
		}
	}
}

func TestSettingsPagesRetainDraftUndoAndNoHiddenSave(t *testing.T) {
	d := NewSettingsPagesDemo()
	defer d.Close()
	w := float32(1280)
	tt := pagesTester(d, &w, false)
	tt.Frame()
	d.general.Model.NamingOpen = true
	tt.Frame()
	if err := tt.Click("服务地址"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("https://new.example.invalid")
	before := len(d.general.Host.Pending)
	d.Select(mila.SettingsTarget{Page: "N08"})
	tt.Frame()
	tt.Frame()
	if len(d.general.Host.Pending) != before {
		t.Fatal("hidden FocusLeft emitted save")
	}
	d.Select(mila.SettingsTarget{Page: "N01"})
	tt.Frame()
	if d.general.Model.Address.Value != "https://new.example.invalid" {
		t.Fatal("draft lost")
	}
	if err := tt.Click("服务地址"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if d.general.Model.Address.Value == "https://new.example.invalid" {
		t.Fatal("native undo lost")
	}
	// The same keyed editor stays mounted across actual container widths.
	w = 390
	tt.Frame()
	w = 1280
	tt.Frame()
	if err := tt.Click("服务地址"); err != nil {
		t.Fatal(err)
	}
}

func TestSettingsPagesOriginalUpdateAndDisposal(t *testing.T) {
	d := NewSettingsPagesDemo()
	var queue []func()
	d.Update = func(fn func()) { queue = append(queue, fn) }
	w := float32(1280)
	tt := pagesTester(d, &w, false)
	tt.Frame()
	original := d.general
	original.Model.Home.Edit("新建会话")
	r := original.Model.Home.Begin("save")
	d.publish(func() { original.Model.Home.Receive(r.PreferenceRequest, mila.Confirmed, "original window", "") })
	d.Select(mila.SettingsTarget{Page: "N20"})
	tt.Frame()
	queue[0]()
	if original.Model.Home.Stored != "新建会话" {
		t.Fatal("reply retargeted")
	}
	r = original.Model.Home.Begin("save")
	ran := false
	d.publish(func() { ran = true })
	d.Close()
	queue[1]()
	if ran {
		t.Fatal("late publication accepted")
	}
	if original.Model.Home.Receive(r.PreferenceRequest, mila.Confirmed, "late", "") {
		t.Fatal("closed field accepted receipt")
	}
}

func TestSettingsPagesPluginRoutesShareModel(t *testing.T) {
	d := NewSettingsPagesDemo()
	defer d.Close()
	w := float32(1280)
	tt := pagesTester(d, &w, false)
	w = 390
	d.Select(mila.SettingsTarget{Page: "N19"})
	tt.Frame()
	owner := d.plugins
	if err := tt.Click("记忆同步"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if d.Page != "N20" || d.plugins != owner {
		t.Fatal("new source on route")
	}
	if err := tt.Click("返回插件总览"); err != nil {
		t.Fatal(err)
	}
	if d.Page != "N19" || d.plugins != owner {
		t.Fatal("return replaced owner")
	}
}

func TestSettingsPagesVisitedScale(t *testing.T) {
	if testing.Short() {
		t.Skip("scale sample")
	}
	d := NewSettingsPagesDemo()
	defer d.Close()
	w := float32(1280)
	tt := pagesTester(d, &w, true)
	tt.Frame()
	sample := func(label string) {
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		start := time.Now()
		for range 10 {
			tt.Frame()
		}
		elapsed := time.Since(start)
		var after runtime.MemStats
		runtime.ReadMemStats(&after)
		t.Logf("%s visited=%d heap=%d ten-software-frames=%s allocated=%d alloc-count=%d", label, len(d.pages), m.HeapAlloc, elapsed, after.TotalAlloc-m.TotalAlloc, after.Mallocs-m.Mallocs)
	}
	sample("first")
	for _, p := range settingsPageSpecs {
		d.Select(mila.SettingsTarget{Page: p.ID})
		tt.Frame()
	}
	d.Select(mila.SettingsTarget{Page: "N01"})
	tt.Frame()
	sample("all")
}

func TestSettingsPagesThreeDraftOwnersAndUndo(t *testing.T) {
	for _, page := range []string{"N01", "N08", "N14"} {
		t.Run(page, func(t *testing.T) {
			d := NewSettingsPagesDemo()
			defer d.Close()
			w := float32(1280)
			tt := pagesTester(d, &w, false)
			d.Select(mila.SettingsTarget{Page: page})
			tt.Frame()
			var label string
			var value *string
			switch page {
			case "N01":
				d.general.Model.NamingOpen = true
				label = "服务地址"
				value = &d.general.Model.Address.Value
			case "N08":
				label = "新分支名称前缀"
				value = &d.sessions.Git.Prefix.Value
			case "N14":
				label = "用户名"
				value = &d.access.Model.Draft.Username
			}
			tt.Frame()
			if err := tt.Click(label); err != nil {
				tt.Scroll(1270, 700, 0, 1200)
				tt.Frame()
				if err := tt.Click(label); err != nil {
					t.Fatal(err)
				}
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("public-new-draft")
			d.Select(mila.SettingsTarget{Page: "N15"})
			tt.Frame()
			d.Select(mila.SettingsTarget{Page: page})
			tt.Frame()
			if *value != "public-new-draft" {
				t.Fatal("draft lost")
			}
			w = 390
			tt.SetSize(390, 844)
			tt.Frame()
			w = 1280
			tt.SetSize(1280, 844)
			tt.Frame()
			if err := tt.Click(label); err != nil {
				tt.Scroll(1270, 700, 0, 1200)
				tt.Frame()
				if err := tt.Click(label); err != nil {
					t.Fatal(err)
				}
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			if *value == "public-new-draft" {
				t.Fatal("undo lost")
			}
		})
	}
}

func TestSettingsPagesAppearanceOriginalConfirmation(t *testing.T) {
	d := NewSettingsPagesDemo()
	defer d.Close()
	w := float32(1280)
	tt := pagesTester(d, &w, true)
	d.Select(mila.SettingsTarget{Page: "N02"})
	tt.Frame()
	var adopted *mila.Appearance
	d.AdoptAppearance = func(a *mila.Appearance) { adopted = a }
	x := d.appearancePage
	x.Model.Theme.Edit("浅色")
	request := x.Model.Theme.Begin("save")
	x.Model.Theme.Edit("纯黑")
	if x.Model.Theme.Receive(request.PreferenceRequest, mila.Confirmed, "old", "") {
		t.Fatal("old receipt accepted newer draft")
	}
	if adopted != nil {
		t.Fatal("old theme adopted")
	}
	request = x.Model.Theme.Begin("save")
	if !x.Model.Theme.Receive(request.PreferenceRequest, mila.Confirmed, "new", "") {
		t.Fatal("current rejected")
	}
	x.Host.Adopt(request)
	if adopted == nil || adopted.Theme.Background != ui.Hex("#000000") {
		t.Fatal("bundle not adopted")
	}
	x.Model.Theme.Edit("浅色")
	request = x.Model.Theme.Begin("save")
	x.Model.Theme.Receive(request.PreferenceRequest, mila.SaveUnknown, "unknown", "")
	before := adopted
	if x.Model.Theme.Begin("save").Request != 0 {
		t.Fatal("unknown resent")
	}
	if adopted != before {
		t.Fatal("unknown applied")
	}
	// Font size comes from confirmed Stored values, never the latest draft.
	x.Model.Interface.Size.Edit("18")
	request = x.Model.Interface.Size.Begin("save")
	x.Model.Interface.Size.Receive(request.PreferenceRequest, mila.Confirmed, "font", "")
	x.Host.Adopt(request)
	if adopted.Theme.FontSize != 18 {
		t.Fatal("confirmed font size missing")
	}
}

func TestSettingsPagesWindowIsolation(t *testing.T) {
	a, b := NewSettingsPagesDemo(), NewSettingsPagesDemo()
	defer a.Close()
	defer b.Close()
	w := float32(1280)
	ta, tb := pagesTester(a, &w, false), pagesTester(b, &w, false)
	ta.Frame()
	tb.Frame()
	if a.window == b.window {
		t.Fatal("window incarnation reused")
	}
	x, y := &a.general.Model.Home, &b.general.Model.Home
	x.Edit("新建会话")
	y.Edit("新建会话")
	r := x.Begin("save")
	y.Begin("save")
	if y.Receive(r.PreferenceRequest, mila.Confirmed, "other window", "") {
		t.Fatal("foreign window receipt accepted")
	}
	if !x.Receive(r.PreferenceRequest, mila.Confirmed, "original", "") {
		t.Fatal("original rejected")
	}
	a.Select(mila.SettingsTarget{Page: "N09"})
	ta.Frame()
	for _, row := range a.agents.Rows {
		if row.Ref != row.Operation.Ref {
			t.Fatal("row and operation split")
		}
	}
}

func TestSettingsPagesExactLocationAndConditions(t *testing.T) {
	d := NewSettingsPagesDemo()
	defer d.Close()
	w := float32(1280)
	tt := pagesTester(d, &w, false)
	field := mila.SettingsTarget{Page: "N01", Field: "d.Model.Address"}
	if !d.Select(field) {
		t.Fatal("known field refused")
	}
	tt.Frame()
	if d.Location.Pending || !d.general.Model.NamingOpen || !tt.Focused("服务地址") {
		t.Fatal("actual field not reached")
	}
	d.Select(mila.SettingsTarget{Page: "N08", Field: "d.Git.Prefix"})
	tt.Frame()
	if d.Location.Pending || !tt.Focused("新分支名称前缀") {
		t.Fatal("wrong original page")
	}
	d.Select(mila.SettingsTarget{Page: "N02", Field: "d.Model.Input.Mode"})
	tt.Frame()
	if d.Location.Pending || !d.appearancePage.Model.Advanced || !tt.Focused("输入区") {
		t.Fatal("advanced target not revealed")
	}
	d.Select(mila.SettingsTarget{Page: "N02", Field: "d.Model.Input.Custom"})
	tt.Frame()
	if !d.Location.Pending {
		t.Fatal("disabled custom font consumed location")
	}
	d.Select(mila.SettingsTarget{Page: "N05", Field: "d.Model.Mail.Command"})
	tt.Frame()
	if !d.Location.Pending {
		t.Fatal("hidden Gmail alternative consumed location")
	}
	d.notifications.Model.Mail.Mode.Value = "命令"
	tt.Frame()
	if d.Location.Pending || !tt.Focused("可执行命令") {
		t.Fatal("revealed native command was not reached")
	}
	d.Select(mila.SettingsTarget{Page: "N18", Group: "native/permissions"})
	tt.Frame()
	if d.Location.Pending || d.nativeTab != "配置与默认" || d.config.Section != "原生配置" {
		t.Fatal("real native group not reached")
	}
	d.Select(mila.SettingsTarget{Page: "N18", Field: "default-model"})
	tt.Frame()
	if d.Location.Pending || d.config.Section != "模型与默认" {
		t.Fatal("default field not reached")
	}
	d.Visible = false
	d.Select(field)
	tt.Frame()
	if !d.Location.Pending {
		t.Fatal("hidden host stole focus")
	}
	d.Visible = true
	tt.Frame()
	if d.Location.Pending {
		t.Fatal("visible host failed arrival")
	}
	for range 3 {
		tt.Frame()
	}
	if d.Location.Pending {
		t.Fatal("restarted location")
	}
}

func TestSettingsPagesUsageFilterUndoThroughDetail(t *testing.T) {
	d := NewSettingsPagesDemo()
	defer d.Close()
	w := float32(1280)
	tt := pagesTester(d, &w, false)
	d.Select(mila.SettingsTarget{Page: "N11"})
	tt.Frame()
	label := "程序 / 账号 / 模型 / 渠道 / 项目筛选"
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	tt.Type("public-filter-draft")
	d.usage.Detail = true
	tt.Frame()
	d.Select(mila.SettingsTarget{Page: "N01"})
	tt.Frame()
	d.Select(mila.SettingsTarget{Page: "N11"})
	d.usage.Detail = false
	tt.Frame()
	if d.usage.FilterQuery != "public-filter-draft" {
		t.Fatal("report filter draft lost")
	}
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if d.usage.FilterQuery == "public-filter-draft" {
		t.Fatal("report filter undo lost")
	}
}

func TestSettingsPagesUsageViewportFitsBelowHeader(t *testing.T) {
	d := NewSettingsPagesDemo()
	defer d.Close()
	w := float32(390)
	tt := pagesTester(d, &w, false)
	tt.SetSize(390, 844)
	d.Select(mila.SettingsTarget{Page: "N11"})
	tt.Frame()
	scroll, ok := tt.AccessByRole(ui.RoleScroll, "")
	if !ok {
		t.Fatal("no visible report viewport")
	}
	if scroll.Bounds.Y+scroll.Bounds.H > 844.5 {
		t.Fatalf("report extends past actual parent: %+v", scroll.Bounds)
	}
	d.usage.ReportScroll.Y = 100000
	tt.Frame()
	year, ok := tt.Access("年度活动 · 每格一天")
	if !ok || year.Bounds.Y >= 844 {
		t.Fatal("annual report cannot be reached")
	}
}

func TestSettingsPagesShortcutCaptureScope(t *testing.T) {
	d := NewSettingsPagesDemo()
	defer d.Close()
	if d.RecordingShortcut() {
		t.Fatal("unvisited capture")
	}
	d.Select(mila.SettingsTarget{Page: "N04"})
	d.mount("N04")
	d.shortcuts.Model.Recording = "send"
	if !d.RecordingShortcut() {
		t.Fatal("active capture not exposed")
	}
	d.Visible = false
	if d.RecordingShortcut() {
		t.Fatal("hidden host blocks original workbench keys")
	}
	d.Visible = true
	d.Select(mila.SettingsTarget{Page: "N01"})
	if d.RecordingShortcut() {
		t.Fatal("another page blocks keys")
	}
}

func TestSettingsPagesRecorderOwnsEscape(t *testing.T) {
	d := NewSettingsPagesDemo()
	defer d.Close()
	returned := false
	d.OnReturn = func() { returned = true }
	w := float32(1280)
	tt := pagesTester(d, &w, false)
	d.Select(mila.SettingsTarget{Page: "N04"})
	tt.Frame()
	button, ok := tt.AccessByRole(ui.RoleButton, "发送消息")
	if !ok {
		t.Fatal("missing record action")
	}
	tt.ClickAt(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
	tt.Scroll(1270, 700, 0, 2000)
	tt.Frame()
	if err := tt.Click("快捷键录入"); err != nil {
		t.Fatal(err)
	}
	if !d.RecordingShortcut() {
		t.Fatal("capture did not begin")
	}
	tt.Key(0, ui.KeyEscape)
	if returned || d.shortcuts.Model.Recording != "" {
		t.Fatal("layout intercepted native recorder Escape")
	}
}
