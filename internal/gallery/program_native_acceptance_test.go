package gallery

import (
	"encoding/json"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestNativeRawRejectedReceiptCannotAdoptSnapshot(t *testing.T) {
	for _, wrongSource := range []bool{false, true} {
		d := NewSettingsNativeConfigDemo()
		d.Model.FullText = true
		var values map[string]json.RawMessage
		if err := json.Unmarshal([]byte(d.Model.Raw), &values); err != nil {
			t.Fatal(err)
		}
		values["model"] = json.RawMessage(`"sent-original"`)
		raw, _ := json.Marshal(values)
		d.Model.Raw = string(raw)
		d.Model.Operation.Edited()
		tt := ui.NewTester(d.View, 1280, 1700)
		if err := tt.Click("保存原文"); err != nil {
			t.Fatal(err)
		}
		if len(d.Host.Pending) != 1 {
			t.Fatal("not dispatched")
		}
		reply := d.Host.Pending[0]
		if !wrongSource {
			reply(mila.Confirmed)
		} else {
			d.Model.Operation.Ref.Source = "replacement"
		}
		d.Model.Fields["model"].Text.Value = "newer-current"
		d.Model.Fields["model"].Text.Stored = "newer-current"
		reply(mila.Confirmed)
		if d.Model.Fields["model"].Text.Value != "newer-current" {
			t.Fatal("rejected raw receipt adopted old fields", wrongSource)
		}
	}
}

func TestProgramNativeGalleryActualParent(t *testing.T) {
	for page := 78; page <= 82; page++ {
		for _, width := range []int{1280, 900, 390} {
			s := New()
			s.Page = page
			tt := ui.NewTester(s.View, width, 844)
			tt.Frame()
			var w float32
			switch page {
			case 78:
				w = s.SettingsPrograms.Host.Width
			case 79:
				w = s.SettingsAccounts.Host.Width
			case 80:
				w = s.SettingsNativeConfig.Host.Width
			case 81:
				w = s.SettingsNativeResources.Host.Width
			case 82:
				w = s.SettingsPluginsSync.Host.Width
			}
			if w <= 0 || w >= float32(width) {
				t.Fatal("not actual parent", page, width, w)
			}
			if page == 78 && width == 900 {
				if w >= 640 {
					t.Fatal("medium parent treated as whole window")
				}
				a, ok := tt.AccessByRole(ui.RoleCheckBox, "管理")
				if !ok || a.Bounds.W <= 0 {
					t.Fatal("medium parent did not choose readable list")
				}
			}
		}
	}
}
