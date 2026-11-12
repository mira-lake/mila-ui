package gallery

import (
	"fmt"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func TestCatalogStableAndUsable(t *testing.T) {
	entries := Catalog()
	if len(entries) < 85 {
		t.Fatalf("lost stable mapping: %d", len(entries))
	}
	for i, e := range entries {
		if e.Name != pageNames[e.Index] || i > 0 && e.Index <= entries[i-1].Index {
			t.Fatalf("changed index %d", i)
		}
		if _, err := os.Stat("../../" + e.Doc); err != nil {
			t.Errorf("page %d: %s: %v", i, e.Doc, err)
		}
		if len(SearchCatalog(e.Name, "")) == 0 {
			t.Errorf("missing name %q", e.Name)
		}
	}
	if len(SearchCatalog("保存", "交互")) == 0 || len(SearchCatalog("Markdown", "阅读")) == 0 {
		t.Fatal("uses not searchable")
	}
	entries[0].Name = "changed"
	if Catalog()[0].Name == "changed" {
		t.Fatal("metadata escaped")
	}
}

func TestShowcaseSearchAndRetainedHost(t *testing.T) {
	for _, dark := range []bool{true, false} {
		for _, w := range []int{1280, 390} {
			t.Run(fmt.Sprintf("%v-%d", dark, w), func(t *testing.T) {
				s := New()
				defer s.Close()
				mode := mila.AppearanceLight
				if dark {
					mode = mila.AppearanceDark
				}
				s.AdoptAppearance(mila.NewAppearance(mila.AppearanceOptions{Mode: mode}))
				s.ConfigureHost(nil, func(fn func()) { fn() })
				s.Mode = "catalog"
				tt := ui.NewTester(s.View, w, 844)
				shot(t, tt, fmt.Sprintf("catalog-%v-%d", dark, w))
				if err := tt.Click("搜索名称或用途"); err != nil {
					t.Fatal(err)
				}
				tt.Type("按钮")
				if err := tt.Click(catalogLabel(catalogEntry(1), catalogEntry(1).Name)); err != nil {
					t.Fatal(err)
				}
				if s.Page != 1 || s.Mode != "" {
					t.Fatal("search route lost")
				}
				if err := tt.Click("主要动作"); err != nil {
					t.Fatal(err)
				}
				if s.Count != 1 {
					t.Fatal("real component action failed")
				}
				s.Mode = "workbench"
				tt.Frame()
				wb := s.Workbench
				wb.Sessions[0].FormDraft = "retained original"
				wb.Tool = "files"
				s.Mode = "settings"
				tt.Frame()
				if s.FullSettings.Select(mila.SettingsTarget{Page: "N04"}) != true {
					t.Fatal("N04 unavailable")
				}
				tt.Frame()
				shot(t, tt, fmt.Sprintf("settings-%v-%d", dark, w))
				s.FullSettings.OnReturn()
				tt.Frame()
				if s.Workbench != wb || wb.Sessions[0].FormDraft != "retained original" || wb.Tool != "files" {
					t.Fatal("full page navigation replaced state")
				}
				if wb.Height != 780 {
					t.Fatalf("wrong remaining height: %v", wb.Height)
				}
			})
		}
	}
}

func TestHostCloseRejectsQueuedCallbacks(t *testing.T) {
	s := New()
	var queue []func()
	s.ConfigureHost(nil, func(fn func()) { queue = append(queue, fn) })
	ran := false
	s.SettingsGeneral.Host.Update(func() { ran = true })
	field := &s.SettingsGeneral.Model.Language
	field.Edit("other")
	request := field.Begin("set")
	s.Close()
	s.Close()
	for _, fn := range queue {
		fn()
	}
	if ran {
		t.Fatal("late window callback ran")
	}
	// Field closure must reject its own original pending receipt too.
	if field.Receive(request.PreferenceRequest, mila.Confirmed, "late", "") {
		t.Fatal("closed field accepted late receipt")
	}
}

func TestShowcaseRecorderAndAppearance(t *testing.T) {
	s := New()
	defer s.Close()
	s.ConfigureHost(nil, func(fn func()) { fn() })
	s.Mode = "settings"
	tt := ui.NewTester(s.View, 1280, 900)
	d := s.FullSettings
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
		t.Fatal("not recording")
	}
	tt.Key(0, ui.KeyEscape)
	if s.Mode != "settings" || d.RecordingShortcut() {
		t.Fatal("ancestor intercepted recorder")
	}
	d.Select(mila.SettingsTarget{Page: "N02"})
	tt.Frame()
	x := d.appearancePage
	x.Model.Theme.Edit("浅色")
	change := x.Model.Theme.Begin("set")
	x.Model.Theme.Receive(change.PreferenceRequest, mila.Confirmed, "confirmed", "")
	x.Host.Adopt(change)
	tt.Frame()
	if s.Appearance != x.Style || s.Workbench.Appearance != s.Appearance || s.Dark {
		t.Fatal("appearance did not adopt across original window")
	}
}

func TestShowcaseHiddenWorkbenchDisablesOriginalUsageActions(t *testing.T) {
	s := New()
	defer s.Close()
	s.ConfigureHost(nil, func(fn func()) { fn() })
	s.Mode = "workbench"
	s.Workbench.openTool("usage")
	s.Workbench.Expanded = true
	tt := ui.NewTester(s.View, 1280, 900)
	if !s.Workbench.Visible || !s.Workbench.Usage.HostActive {
		t.Fatal("visible report inactive")
	}
	s.Mode = "settings"
	tt.Frame()
	if s.Workbench.Visible || s.Workbench.Usage.HostActive {
		t.Fatal("hidden report remained active")
	}
	s.Mode = "workbench"
	tt.Frame()
	if !s.Workbench.Visible || !s.Workbench.Usage.HostActive {
		t.Fatal("return did not reactivate original report")
	}
}

func TestShowcaseHiddenStandalonePreservesDraftWithoutSaving(t *testing.T) {
	s := New()
	defer s.Close()
	s.ConfigureHost(nil, func(fn func()) { fn() })
	s.Page = 65
	s.Mode = ""
	s.SettingsGeneral.Model.NamingOpen = true
	tt := ui.NewTester(s.View, 1280, 844)
	tt.Scroll(1100, 700, 0, 600)
	tt.Frame()
	if err := tt.Click("服务地址"); err != nil {
		t.Fatal(err)
	}
	tt.Type("x")
	field := &s.SettingsGeneral.Model.Address
	before := len(s.SettingsGeneral.Host.Pending)
	if before != 0 || field.State != mila.Unsaved {
		t.Fatal("editor was not unsaved")
	}
	draft := field.Value
	s.Mode = "settings"
	tt.Frame()
	tt.Frame()
	if len(s.SettingsGeneral.Host.Pending) != before || field.State != mila.Unsaved {
		t.Fatal("hidden standalone dispatched save")
	}
	s.Mode = ""
	tt.Frame()
	if field.Value != draft {
		t.Fatal("draft lost across retained mode")
	}
	if err := tt.Click("服务地址"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if field.Value == draft {
		t.Fatal("native undo was reset")
	}
	tt.Type("new explicit edit")
	tt.Key(0, ui.KeyEnter)
	if len(s.SettingsGeneral.Host.Pending) != before+1 {
		t.Fatal("visible explicit submit disabled")
	}
	request := s.SettingsGeneral.Host.Pending[before]
	s.Mode = "catalog"
	tt.Frame()
	if !field.Receive(request.PreferenceRequest, mila.Confirmed, "original receipt", "") {
		t.Fatal("hidden original receipt rejected")
	}
}

func TestComponentsOnlyOmitsArchivedAssemblyRoutes(t *testing.T) {
	for _, width := range []int{1280, 390} {
		s := New()
		s.ComponentsOnly = true
		s.PreviewVersion = "preview-check"
		s.Mode = "settings"
		tt := ui.NewTester(s.View, width, 844)
		tt.Frame()
		if s.Mode != "catalog" {
			t.Fatal("archived mode entered")
		}
		for _, label := range []string{"探索完整工作台", "浏览 N01—N20 设置", "返回工作台"} {
			if _, ok := tt.Find(label); ok {
				t.Fatalf("archived route visible: %s", label)
			}
		}
		if _, ok := tt.Find("preview-check"); !ok && width >= 900 {
			t.Fatal("preview version absent")
		}
		if width < 900 {
			mustClick(t, tt, "组件目录")
		}
		mustClick(t, tt, "搜索名称或用途")
		tt.Type("按钮与动作组")
		if width < 900 {
			tt.Key(0, ui.KeyEscape)
		}
		if err := tt.Click(browserName(catalogEntry(1))); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("主要动作"); err != nil {
			t.Fatal(err)
		}
		if s.Count != 1 {
			t.Fatal("component action unavailable")
		}
		s.Close()
	}
}
