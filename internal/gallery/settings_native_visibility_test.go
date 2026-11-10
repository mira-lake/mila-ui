package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestSettingsPagesHiddenNativeSectionKeepsLocation(t *testing.T) {
	d := NewSettingsPagesDemo()
	defer d.Close()
	w := float32(1280)
	tt := pagesTester(d, &w, false)
	d.Select(mila.SettingsTarget{Page: "N18"})
	tt.Frame()
	r, ok := d.config.Model.Operation.Begin("save-raw")
	if !ok {
		t.Fatal("begin")
	}
	target := mila.SettingsTarget{Page: "N18", Field: "model"}
	d.Select(target)
	tt.Frame()
	if !d.Location.Pending {
		t.Fatal("busy target should wait")
	}
	d.config.Section = "模型与默认"
	tt.Frame()
	if !d.Location.Pending {
		t.Fatal("hidden target consumed before reply")
	}
	if !d.config.Model.Operation.Receive(r, mila.Confirmed, 2, "synthetic reply") {
		t.Fatal("reply")
	}
	tt.Frame()
	t.Logf("section=%s pending=%v focus=%v", d.config.Section, d.Location.Pending, tt.Focused("原生型号"))
	if !d.Location.Pending {
		t.Fatal("hidden structured field consumed pending location")
	}
}

func TestSettingsPagesHiddenNativeFocusLeftDoesNotSave(t *testing.T) {
	d := NewSettingsPagesDemo()
	defer d.Close()
	w := float32(1280)
	tt := pagesTester(d, &w, false)
	d.Select(mila.SettingsTarget{Page: "N18", Field: "tool_path"})
	tt.Frame()
	if err := tt.Click("工具路径"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("synthetic-path-draft")
	before := len(d.config.Host.Pending)
	d.Select(mila.SettingsTarget{Page: "N15"})
	tt.Frame()
	tt.Frame()
	t.Logf("before=%d after=%d op=%s", before, len(d.config.Host.Pending), d.config.Model.Operation.Pending().Operation)
	if len(d.config.Host.Pending) != before {
		t.Fatal("hidden native FocusLeft dispatched a write")
	}
}

func TestSettingsPagesNativeAlternativesRetainDraftWithoutAutoSave(t *testing.T) {
	for _, mode := range []string{"page", "tab", "section", "raw"} {
		t.Run(mode, func(t *testing.T) {
			d := NewSettingsPagesDemo()
			defer d.Close()
			w := float32(1280)
			tt := pagesTester(d, &w, false)
			d.Select(mila.SettingsTarget{Page: "N18", Field: "tool_path"})
			tt.Frame()
			if err := tt.Click("工具路径"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("original-unsaved-path")
			switch mode {
			case "page":
				d.Select(mila.SettingsTarget{Page: "N15"})
			case "tab":
				d.nativeTab = "账号"
			case "section":
				d.config.Section = "模型与默认"
			case "raw":
				d.config.Model.FullText = true
			}
			tt.Frame()
			tt.Frame()
			if len(d.config.Host.Pending) != 0 || d.config.Model.Operation.Pending().Operation != "" {
				t.Fatal("hiding started a write", mode)
			}
			f := &d.config.Model.Fields["tool_path"].Text
			if f.Value != "original-unsaved-path" {
				t.Fatal("hidden draft lost")
			}
			d.Select(mila.SettingsTarget{Page: "N18", Field: "tool_path"})
			tt.Frame()
			tt.Key(ui.Ctrl, ui.KeyZ)
			if f.Value == "original-unsaved-path" {
				t.Fatal("native undo did not survive hiding")
			}
			tt.Type("next-explicit-path")
			tt.Key(0, ui.KeyEnter)
			if len(d.config.Host.Pending) != 1 {
				t.Fatal("visible explicit submit not emitted", len(d.config.Host.Pending))
			}
			sent := f.Value
			d.Select(mila.SettingsTarget{Page: "N15"})
			tt.Frame()
			d.config.Host.Pending[0](mila.Confirmed)
			if f.Stored != sent || f.State != mila.Confirmed {
				t.Fatal("hiding prevented original receipt from settling", f.State, f.Stored)
			}
		})
	}
}

func TestSettingsPagesRawModeDefersStructuredLocationUntilReturn(t *testing.T) {
	d := NewSettingsPagesDemo()
	defer d.Close()
	w := float32(1280)
	tt := pagesTester(d, &w, false)
	d.Select(mila.SettingsTarget{Page: "N18"})
	tt.Frame()
	r, ok := d.config.Model.Operation.Begin("save-raw")
	if !ok {
		t.Fatal("begin")
	}
	d.Select(mila.SettingsTarget{Page: "N18", Field: "effort"})
	tt.Frame()
	if err := tt.Click("编辑原文全文"); err != nil {
		t.Fatal(err)
	}
	if !d.config.Model.Operation.Receive(r, mila.Confirmed, 2, "") {
		t.Fatal("receipt")
	}
	tt.Frame()
	if !d.Location.Pending || tt.Focused("思考力度") {
		t.Fatal("hidden structured target arrived")
	}
	if err := tt.Click("编辑原文全文"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if d.Location.Pending || !tt.Focused("思考力度") {
		t.Fatal("visible target did not arrive on return")
	}
}
