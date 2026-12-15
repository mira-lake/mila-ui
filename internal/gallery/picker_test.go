package gallery

import (
	"go/parser"
	"go/token"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSelectCatalogFormsAndCode(t *testing.T) {
	for i, id := range selectIDs {
		e, ok := LookupCatalogID(id)
		if !ok || e.Legacy || e.Index != selectPage(i) {
			t.Fatal(id)
		}
		want := compiledExample(selectCodes[i])
		if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(){\n"+want+"\n}", 0); err != nil {
			t.Fatal(err)
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + id)
			tt := newGalleryTester(t, s.View, float32(width), 844)
			if !tt.HasText(galleryText("zh-Hans", "selectUsage")) {
				t.Fatal("missing actual view")
			}
			if err := tt.Click(galleryText("zh-Hans", "selectDisabled")); err != nil {
				t.Fatal(err)
			}
			d := &s.Selects.Forms[i]
			if !d.Disabled.Peek() || s.Selects.Previews[i].Disabled.Peek() || s.Selects.Forms[(i+1)%len(selectIDs)].Disabled.Peek() {
				t.Fatal("settings leaked")
			}
			for _, lang := range []string{"zh-Hans", "en"} {
				s.locale = lang
				detail := s.selectDetail(i)
				if detail.BuildCode != nil || detail.resolveCode() != want {
					t.Fatalf("%s (%s): expected static compiled example", selectCodes[i], lang)
				}
			}
			tt.Close()
			s.Close()
		}
	}
}

func selectPage(index int) int {
	if index >= 9 {
		return 425 + index - 9
	}
	if index == 8 {
		return 424
	}
	return 131 + index
}

func TestSelectRetainedQueryAndPopup(t *testing.T) {
	for _, i := range []int{1, 6, 7} {
		t.Run(selectIDs[i], func(t *testing.T) {
			d := newSelectDemo(i, false)
			tt := newGalleryTester(t, func() { renderSelect(i, &d) }, 460, 640)
			tt.SetLocale("en")
			trigger, ok := tt.AccessByRole(ui.RoleComboBox, "Service provider")
			if !ok {
				t.Fatal("missing search field")
			}
			tt.ClickAt(trigger.Bounds.Center())
			tt.Type("Qwen")
			tt.Compose("候", 1)
			tt.Key(ui.Ctrl, ui.KeyEnter)
			if d.Single.Peek() != "claude" || !slices.Equal(d.Multiple.Peek(), []string{"claude", "openai"}) || d.Query.Peek() != "Qwen" {
				t.Fatal("composition changed the committed choice or search draft")
			}
			tt.Compose("", 0)
			tt.Key(0, ui.KeyEnter)
			if i == 1 {
				if d.Single.Peek() != "qwen" {
					t.Fatal("single selection did not commit")
				}
			} else {
				if !slices.Equal(d.Multiple.Peek(), []string{"claude", "openai", "qwen"}) {
					t.Fatal("multi selection lost ordering")
				}
				if a, _ := tt.AccessByRole(ui.RoleComboBox, "Service provider"); !a.Expanded {
					t.Fatal("multi selection dismissed the popup")
				}
			}
			d.Disabled.Set(true)
			tt.Frame()
			if a, ok := tt.AccessByRole(ui.RoleComboBox, "Service provider"); !ok || !a.Disabled || a.Expanded {
				t.Fatal("disabled search still active")
			}
		})
	}
}

func TestTreeSelectRetainedExpansionAndCascade(t *testing.T) {
	d := newSelectDemo(10, false)
	tt := newGalleryTester(t, func() { renderSelect(10, &d) }, 480, 720)
	tt.SetLocale("en")
	open := func() {
		t.Helper()
		a, ok := tt.AccessByRole(ui.RolePopUpButton, "Resource")
		if !ok {
			t.Fatal("missing tree trigger")
		}
		tt.ClickAt(a.Bounds.Center())
	}
	open()
	branch, ok := tt.AccessByRole(ui.RoleTreeItem, "Design")
	if !ok || !branch.Expanded {
		t.Fatal("missing expanded branch")
	}
	tt.ClickAt(ui.Point{X: branch.Bounds.X + 12 + 16*float32(branch.Level-1) + 20 + 14, Y: branch.Bounds.Center().Y})
	if !slices.Equal(d.Multiple.Peek(), []string{"platform", "shared"}) {
		t.Fatalf("cascade selection = %v", d.Multiple.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	open()
	if a, ok := tt.AccessByRole(ui.RoleTreeItem, "Design"); !ok || !a.Expanded || a.Checked || a.Mixed {
		t.Fatalf("branch after reopen = %+v", a)
	}
}
