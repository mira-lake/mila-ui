package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func choiceValues(values [5]*ui.Signal[bool]) (result [5]bool) {
	for i, v := range values {
		result[i] = v.Peek()
	}
	return result
}

func TestCheckboxCatalogIndependentExamplesAndMatchingCode(t *testing.T) {
	for index, id := range checkboxIDs {
		entry, ok := LookupCatalogID(id)
		if !ok || entry.Legacy {
			t.Fatalf("missing %s", id)
		}
		group := "选择与日期"

		if navigationGroup(entry) != group {
			t.Fatal("classification")
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + id)
			tt := newGalleryTester(t, s.View, float32(width), 844)
			if !tt.HasText(galleryText("zh-Hans", "checkUsage")) {
				t.Fatalf("%s not visible", id)
			}
			d := &s.Checkboxes.Forms[index]
			before := choiceValues(d.Values)
			if err := tt.Click(galleryText("zh-Hans", "checkDisable")); err != nil {
				t.Fatal(err)
			}
			if !d.Disabled.Peek() || choiceValues(d.Values) != before || s.Checkboxes.Forms[(index+1)%6].Disabled.Peek() {
				t.Fatal("disabled setting reset/leaked")
			}
			code := checkboxCode(index, d, "zh-Hans")
			if !strings.Contains(code, ".Disabled(true)") {
				t.Fatal("code missed disabled")
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(){\n"+code+"\n}", 0); err != nil {
				t.Fatal(err)
			}
			tt.SetLocale("en")
			if choiceValues(d.Values) != before {
				t.Fatal("locale reset choices")
			}
			tt.Close()
			s.Close()
		}
	}
}

func TestCheckboxDirectoryPreviewsFitTheirSlots(t *testing.T) {
	s := New()
	defer s.Close()
	for _, width := range []int{208, 310} {
		for _, id := range checkboxIDs {
			e, _ := LookupCatalogID(id)
			tt := newGalleryTester(t, func() {
				ui.Column().Style(style.Width(float32(width)), style.Height(152), style.Overflow(style.Clip)).Children(func() { s.browserPreview(e) })
			}, float32(width), 152)
			for _, label := range []string{"checkLabel", "checkDescriptionLabel", "checkFavorite", "checkBookmark", "checkColor0", "checkColor1", "checkColor2", "checkColor3", "checkColor4", "checkAllLabel", "checkParentLabel", "checkDelivery", "checkMail", "checkDesktop"} {
				if a, ok := tt.AccessByRole(ui.RoleCheckBox, galleryText("zh-Hans", label)); ok {
					if a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width)+.1 || a.Bounds.Y+a.Bounds.H > 152.1 {
						t.Fatalf("%s at%d clipped %s %+v", id, width, label, a.Bounds)
					}
				}
			}
			tt.Close()
		}
	}
}

func TestCheckboxNestedReorderKeepsLockedLeafAndIndependentModels(t *testing.T) {
	family := newCheckboxFamily()
	d := &family.Forms[5]
	tt := newGalleryTester(t, func() { renderCheckbox(5, d) }, 480, 360)
	d.Reversed.Set(true)
	tt.Frame()
	parent := galleryText("zh-Hans", "checkParentLabel")
	for _, want := range []bool{true, false} {
		mustClick(t, tt, parent)
		if got := choiceValues(d.Values); got != [5]bool{want, want, want, true, false} {
			t.Fatalf("parent changed a locked leaf or missed a child: %v", got)
		}
		if a, ok := tt.AccessByRole(ui.RoleCheckBox, galleryText("zh-Hans", "checkLocked")); !ok || !a.Checked || !a.Disabled {
			t.Fatalf("locked leaf lost its semantics: %+v", a)
		}
	}
	if choiceValues(family.Modules[5].Values) != checkboxDefaults(5) || choiceValues(family.Previews[5].Values) != checkboxDefaults(5) {
		t.Fatal("nested changes crossed presentation boundaries")
	}
}
