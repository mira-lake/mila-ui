package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSelectFailureTracksActiveSelection(t *testing.T) {
	for _, tc := range []struct {
		index int
		multi bool
	}{
		{0, false}, {1, false}, {2, true}, {3, false}, {4, false}, {5, true},
		{6, true}, {7, true}, {8, false}, {9, true}, {10, true},
	} {
		t.Run(selectIDs[tc.index], func(t *testing.T) {
			d := newSelectDemo(tc.index, false)
			d.Failed.Set(true)
			d.Single.Set("one")
			d.Multiple.Set([]string{"a", "b"})
			want := "Options are unavailable. 1 item remains selected."
			if tc.multi {
				want = "Options are unavailable. 2 items remain selected."
			}
			if got := d.failure("en"); got != want {
				t.Fatalf("failure = %q, want %q", got, want)
			}
			if tc.multi {
				d.Multiple.Set(nil)
			} else {
				d.Single.Set("")
			}
			if got := d.failure("en"); got != "Options are unavailable." {
				t.Fatalf("failure with no selection = %q", got)
			}
		})
	}
}

func TestSelectFailureClearOrder(t *testing.T) {
	for _, order := range []string{"clear first", "fail first"} {
		t.Run(order, func(t *testing.T) {
			const index = 7
			d := newSelectDemo(index, false)
			tt := newGalleryTester(t, func() { renderSelect(index, &d) }, 480, 460)
			tt.SetLocale("en")
			click := func(role ui.AccessRole, name string) {
				t.Helper()
				a, ok := tt.AccessByRole(role, name)
				if !ok {
					t.Fatalf("missing %q", name)
				}
				tt.ClickAt(a.Bounds.Center())
			}
			open := func() {
				t.Helper()
				if a, _ := tt.AccessByRole(ui.RoleComboBox, "Service provider"); !a.Expanded {
					click(ui.RoleComboBox, "Service provider")
				}
			}
			if order == "fail first" {
				d.Failed.Set(true)
				tt.Frame()
				open()
				if !tt.HasText("Options are unavailable. 2 items remain selected.") || len(d.Multiple.Peek()) != 2 {
					t.Fatal(tt.Texts())
				}
				d.Multiple.Set([]string{"claude"})
				tt.SetLocale("zh-Hans")
				tt.Frame()
				if !tt.HasExactText("选项目录读取失败，已保留 1 项选择。") {
					t.Fatal(tt.Texts())
				}
				tt.SetLocale("en")
				d.Loading.Set(true)
				tt.Frame()
				if a, ok := tt.AccessByRole(ui.RoleButton, "Clear selection"); !ok || !a.Disabled || !tt.HasText("Loading options") || tt.HasText("unavailable") {
					t.Fatalf("loading: clear=%+v texts=%v", a, tt.Texts())
				}
				click(ui.RoleButton, "Clear selection")
				if len(d.Multiple.Peek()) != 1 {
					t.Fatal("cleared while loading")
				}
				d.Loading.Set(false)
				tt.Frame()
			}
			click(ui.RoleButton, "Clear selection")
			d.Failed.Set(true)
			tt.Frame()
			open()
			if len(d.Multiple.Peek()) != 0 || !tt.HasExactText("Options are unavailable.") {
				t.Fatalf("empty: ids=%v texts=%v", d.Multiple.Peek(), tt.Texts())
			}
			d.Failed.Set(false)
			tt.Frame()
			tt.Type("qw")
			tt.Key(0, ui.KeyEnter)
			tt.Type("ki")
			tt.Key(0, ui.KeyEnter)
			if got := d.Multiple.Peek(); len(got) != 2 || got[0] != "qwen" || got[1] != "kimi" || d.Query.Peek() != "" {
				t.Fatalf("recovered: ids=%v query=%q", got, d.Query.Peek())
			}
		})
	}
}
