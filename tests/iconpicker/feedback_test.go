package iconpicker_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/iconpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestPickerSelectionFeedback(t *testing.T) {
	cat, err := iconpicker.NewCatalog([]iconpicker.Entry{{Name: "star"}, {Name: "heart"}, {Name: "folder"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, reduce := range []bool{false, true} {
		mounted := ui.NewSignal(true)
		value := ui.NewSignal("")
		st := iconpicker.NewState()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(260)).Children(func() {
				ui.Show(mounted, func() {
					iconpicker.Picker(value, st, iconpicker.Options{Label: prop.Str("Pick"), Catalog: func() *iconpicker.Catalog { return cat }})
				})
			})
		}, testkit.WithSize(400, 480), testkit.WithReduceMotion(reduce), testkit.WithAlwaysShowScrollbars())
		h.MustClickRole(ui.RolePopUpButton, "Pick")
		h.SettleFrames(30)
		h.Key(0, ui.KeyDown)
		h.SettleFrames(24)
		check := func(phase string) {
			t.Helper()
			h.SettleFrames(2)
			mid := h.Image()
			h.SettleFrames(24)
			if testkit.ImagesEqual(mid, h.Image()) != reduce {
				t.Fatalf("%s, reduced=%t", phase, reduce)
			}
		}
		h.Key(0, ui.KeyRight)
		check("keyboard highlight")
		value.Set("folder")
		check("mounted selection")
		h.AssertZeroIdleRepaints(100)
		value.Set("")
		h.Frame()
		h.Key(0, ui.KeyEnter)
		if st.Open.Peek() || value.Peek() == "" || !h.Focused("Pick") {
			t.Fatal("confirmation must close and focus synchronously")
		}
		check("trigger preview")
		h.AssertZeroIdleRepaints(100)
		h.MustClickRole(ui.RolePopUpButton, "Pick")
		h.SettleFrames(5)
		h.Press(h.MustAccessByRole(ui.RoleButton, "heart").Bounds.Center(), 0)
		h.Frame()
		h.AssertCleanUnmount(mounted)
	}
}

func TestKeyboardJumpAnimatesOnlyTheNewRow(t *testing.T) {
	st := iconpicker.NewState()
	h := testkit.New(t, func() {
		iconpicker.Picker(ui.NewSignal(""), st, iconpicker.Options{Label: prop.Str("Pick")})
	}, testkit.WithSize(420, 480), testkit.WithAlwaysShowScrollbars())
	h.MustClickRole(ui.RolePopUpButton, "Pick")
	h.Key(0, ui.KeyDown)
	h.SettleFrames(36)
	h.Key(0, ui.KeyEnd)
	h.SettleFrames(3)
	mid := h.Image()
	h.AssertBudget("active icon", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, h.Frame)
	h.SettleFrames(24)
	if testkit.ImagesEqual(mid, h.Image()) {
		t.Fatal("jumped to a virtual row without feedback")
	}
	h.AssertZeroIdleRepaints(100)
}
