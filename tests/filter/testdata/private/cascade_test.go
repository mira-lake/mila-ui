package filter

import (
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func cascadeTester(t *testing.T) (*ui.Tester, *State, ui.Point) {
	t.Helper()
	var st State
	fs := []Field{{ID: "field", Label: "Field", Kind: Choice, Operators: []Operator{{ID: "eq"}}, Options: []Option{{ID: "one", Label: "One"}}}}
	app := theme.NewAppearance(theme.AppearanceOptions{ReduceMotion: true})
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		Editor(&st, []Condition(nil), fs, Options{MenuStyle: CascadingMenu, OnChange: func([]Condition) {}})
	}, 1000, 600)
	t.Cleanup(func() {
		if st.env != nil {
			tt.Close()
		}
	})
	tt.Frame()
	return tt, &st, st.env.addSlot.Peek().Bounds().Center()
}

func TestCascadeTouchReleaseDoesNotBlockNextOpen(t *testing.T) {
	ui.TakeTurn(t)
	for _, which := range []string{"unpaired", "consumed"} {
		t.Run(which, func(t *testing.T) {
			tt, st, add := cascadeTester(t)
			if which == "unpaired" {
				tt.FingerDown(ui.Point{X: 10, Y: 500})
			} else {
				tt.FingerDown(add)
				tt.Advance(150 * time.Millisecond)
				st.Dismiss()
			}
			// Queue the next open before FingerUp posts its end-of-turn cleanup.
			env := st.env
			env.c.Post(func() {
				if env.addOpen.Peek() {
					t.Error("release opened the menu")
				}
				env.addOpen.Set(true)
			})
			tt.FingerUp(add)
			if !st.Open() {
				t.Error("release blocked the next independent open")
			}
		})
	}
}

func TestCascadeReleasesPanelHandles(t *testing.T) {
	ui.TakeTurn(t)
	for _, which := range []string{"dismiss", "unmount"} {
		t.Run(which, func(t *testing.T) {
			tt, st, add := cascadeTester(t)
			tt.ClickAt(add)
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)
			env := st.env
			if !env.cascadeChild.Valid() {
				t.Fatal("submenu was not mounted")
			}
			if which == "dismiss" {
				st.Dismiss()
				tt.Frame()
			} else {
				tt.Close()
			}
			if env.cascadePanel != (ui.Element{}) || env.cascadeChild != (ui.Element{}) {
				t.Error("retained a closed menu handle")
			}
		})
	}
}

func TestCascadeUnchangedOptionsAllocation(t *testing.T) {
	ui.TakeTurn(t)
	tt, st, add := cascadeTester(t)
	tt.ClickAt(add)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	env := st.env
	measure := func() float64 {
		if !env.cascadeChild.Valid() {
			t.Fatal("submenu was not mounted")
		}
		return testing.AllocsPerRun(20, func() { env.bumpData(); ui.Flush() })
	}
	small := measure()
	opts := make([]Option, 800)
	for i := range opts {
		id := strconv.Itoa(i)
		opts[i] = Option{ID: id, Label: id}
	}
	env.fieldsSnap[0].Options = opts
	env.bumpData()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenuItemRadio, "0"); !ok {
		t.Fatal("new options not projected")
	}
	// Increasing the list past the scratch limit must not allocate a row
	// slice and duplicate-ID index on each unrelated invalidation.
	if large := measure(); large > small+2 {
		t.Errorf("unchanged submenu allocations: one option %.0f, 800 options %.0f", small, large)
	}
}
