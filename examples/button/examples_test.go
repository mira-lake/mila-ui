package buttonexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	buttonexamples "github.com/mira-lake/mila-ui/examples/button"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/undobutton"
)

func TestStandardButtonsSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("Button-02", func(t *testing.T) {
		added, continued := 0, 0
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Gap(theme.SpaceControl)).Children(func() {
				buttonexamples.Button02(func() { added++ }, func() { continued++ })
			})
		}, 480, 120)
		defer tt.Close()
		if err := tt.Click("Add project"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("Continue"); err != nil {
			t.Fatal(err)
		}
		if added != 1 || continued != 1 {
			t.Fatalf("added=%d continued=%d", added, continued)
		}
	})

	t.Run("Button-03", func(t *testing.T) {
		last := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			buttonexamples.Button03(
				func() { last = "copy" },
				func() { last = "refresh" },
				func() { last = "undo" },
				func() { last = "redo" },
				func() { last = "remove" },
			)
		}, 480, 120)
		defer tt.Close()
		if err := tt.Click("Refresh"); err != nil {
			t.Fatal(err)
		}
		if last != "refresh" {
			t.Fatalf("last = %q, want refresh", last)
		}
	})

	t.Run("Button-04", func(t *testing.T) {
		fast, favorite := ui.NewSignal(false), ui.NewSignal(false)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Gap(theme.SpaceControl)).Children(func() {
				buttonexamples.Button04(fast, favorite)
			})
		}, 420, 120)
		defer tt.Close()
		if err := tt.Click("Fast"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("Favorite"); err != nil {
			t.Fatal(err)
		}
		if !fast.Peek() || !favorite.Peek() {
			t.Fatalf("fast=%v favorite=%v", fast.Peek(), favorite.Peek())
		}
	})

	t.Run("Button-05", func(t *testing.T) {
		buildMode := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			buttonexamples.Button05(buildMode)
		}, 320, 120)
		defer tt.Close()
		tt.SetLocale("en")
		if err := tt.Click("Plan, switch to Build"); err != nil {
			t.Fatal(err)
		}
		if !buildMode.Peek() {
			t.Fatal("buildMode did not switch to true")
		}
	})

	t.Run("Button-09", func(t *testing.T) {
		angle := ui.NewSignal(float32(0))
		expanded := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Gap(theme.SpaceControl)).Children(func() {
				buttonexamples.Button09(angle, expanded)
			})
		}, 480, 120)
		defer tt.Close()
		if err := tt.Click("Rotate icon"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("Details"); err != nil {
			t.Fatal(err)
		}
		if angle.Peek() != 360 || !expanded.Peek() {
			t.Fatalf("angle=%v expanded=%v", angle.Peek(), expanded.Peek())
		}
	})
}

func TestMenuAndSplitButtonsSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("Button-06", func(t *testing.T) {
		model := &buttonexamples.MenuModel{
			ActionsOpen: ui.NewSignal(false),
			MoreOpen:    ui.NewSignal(false),
		}
		last := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Gap(theme.SpaceControl), style.Padding(theme.SpaceGroup)).Children(func() {
				buttonexamples.Button06(model, func() { last = "copy" }, func() { last = "rename" }, func() { last = "archive" })
			})
		}, 480, 260)
		defer tt.Close()
		if err := tt.Click("Actions"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("Rename"); err != nil {
			t.Fatal(err)
		}
		if last != "rename" {
			t.Fatalf("last = %q, want rename", last)
		}
	})

	t.Run("Button-07", func(t *testing.T) {
		open := ui.NewSignal(false)
		last := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				buttonexamples.Button07(open, func() { last = "default" }, func() { last = "md" }, func() { last = "json" })
			})
		}, 480, 260)
		defer tt.Close()
		if err := tt.Click("Export"); err != nil {
			t.Fatal(err)
		}
		if last != "default" {
			t.Fatalf("last = %q, want default", last)
		}
		if err := tt.Click("More export options"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("Export JSON"); err != nil {
			t.Fatal(err)
		}
		if last != "json" {
			t.Fatalf("last = %q, want json", last)
		}
	})
}

func TestAsyncAndConfirmButtonsSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("Button-08", func(t *testing.T) {
		model := &buttonexamples.LoadingModel{
			TextDue:     ui.NewSignal(time.Time{}),
			TextDone:    ui.NewSignal(false),
			ReplaceDue:  ui.NewSignal(time.Time{}),
			ReplaceDone: ui.NewSignal(false),
			IconDue:     ui.NewSignal(time.Time{}),
			IconDone:    ui.NewSignal(false),
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Gap(theme.SpaceControl), style.Padding(theme.SpaceGroup)).Children(func() {
				buttonexamples.Button08(model)
			})
		}, 560, 140)
		defer tt.Close()
		// Each activation changes just one button's name, including the icon-only one.
		var bounds []ui.Rect
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleButton && node.Name == "Submit" {
				bounds = append(bounds, node.Bounds)
			}
		}
		if len(bounds) != 3 {
			t.Fatalf("got %d submit buttons, want 3", len(bounds))
		}
		check := func(name string, busy bool, count int) {
			t.Helper()
			i := 0
			for _, node := range tt.AccessAll() {
				if node.Role != ui.RoleButton || node.Name != name {
					continue
				}
				if i >= len(bounds) || node.Bounds != bounds[i] || node.Busy != busy || node.Disabled != busy {
					t.Fatalf("unexpected %s button at %d: %+v", name, i, node)
				}
				i++
			}
			if i != count {
				t.Fatalf("got %d %s buttons, want %d", i, name, count)
			}
		}
		for i, rect := range bounds {
			tt.ClickAt(rect.Center())
			tt.Frame()
			check("Submitting", true, i+1)
		}
		tt.Advance(1300 * time.Millisecond)
		check("Submitted", false, 3)
		if !model.TextDone.Peek() || !model.ReplaceDone.Peek() || !model.IconDone.Peek() {
			t.Fatal("loading button did not finish")
		}
	})

	t.Run("HoldButton-01..03", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			label string
			view  func(*ui.Signal[bool], func())
		}{
			{"HoldButton-01", "Hold to archive", buttonexamples.Button10},
			{"HoldButton-02", "Hold to delete", buttonexamples.Button11},
			{"HoldButton-03", "Hold to revoke access", buttonexamples.Button12},
		} {
			t.Run(tc.name, func(t *testing.T) {
				confirmed := ui.NewSignal(false)
				called := 0
				tt := ui.NewTester(func() {
					theme.AdoptAppearance(app)
					ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
						tc.view(confirmed, func() { called++ })
					})
				}, 420, 120)
				defer tt.Close()
				info, ok := tt.AccessByRole(ui.RoleButton, tc.label)
				if !ok {
					t.Fatalf("missing %q", tc.label)
				}
				pt := info.Bounds.Center()
				tt.Press(pt, 0)
				tt.Advance(1500 * time.Millisecond)
				tt.Release(pt)
				if !confirmed.Peek() || called != 1 {
					t.Fatalf("confirmed=%v called=%d", confirmed.Peek(), called)
				}
			})
		}
	})

	t.Run("Button-10..12", func(t *testing.T) {
		branched := 0
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Gap(theme.SpaceControl), style.Padding(theme.SpaceGroup)).Children(func() {
				buttonexamples.Button13()
				buttonexamples.Button14()
				buttonexamples.Button15(func() { branched++ })
			})
		}, 480, 220)
		defer tt.Close()
		if err := tt.Click("Branch from here"); err != nil {
			t.Fatal(err)
		}
		if branched != 1 {
			t.Fatalf("branched = %d, want 1", branched)
		}
	})

	t.Run("UndoButton-01..02", func(t *testing.T) {
		var u16, u17 undobutton.State
		defer u16.Reset()
		defer u17.Reset()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Gap(theme.SpaceControl), style.Padding(theme.SpaceGroup)).Children(func() {
				buttonexamples.Button16(&u16, func(ticket uint64) { u16.Complete(ticket, nil) })
				buttonexamples.Button17(&u17, func(ticket uint64) { u17.Complete(ticket, nil) })
			})
		}, 420, 120)
		defer tt.Close()
		if err := tt.Click("Archive"); err != nil {
			t.Fatal(err)
		}
		if u16.Phase() != undobutton.Pending {
			t.Fatalf("u16 phase = %v, want Pending", u16.Phase())
		}
	})

	t.Run("PixelButton-01", func(t *testing.T) {
		model := &buttonexamples.PixelModel{
			Done:        ui.NewSignal(false),
			Running:     ui.NewSignal(false),
			Unavailable: ui.NewSignal(false),
		}
		starts := 0
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Gap(theme.SpaceControl), style.Padding(theme.SpaceGroup)).Children(func() {
				buttonexamples.Button18(model, func() { starts++ })
			})
		}, 560, 140)
		defer tt.Close()
		if err := tt.Click("Generate summary"); err != nil {
			t.Fatal(err)
		}
		if starts != 1 {
			t.Fatalf("starts = %d, want 1", starts)
		}
		if err := tt.Click("Run thread"); err != nil {
			t.Fatal(err)
		}
		if starts != 2 {
			t.Fatalf("starts after idle Run thread = %d, want 2", starts)
		}
		model.Running.Set(true)
		tt.Frame()
		if btn, ok := tt.AccessByRole(ui.RoleButton, "Run thread"); !ok || !btn.Busy || !btn.Disabled {
			t.Fatalf("Run thread should be busy/disabled while Running: ok=%v node=%+v", ok, btn)
		} else {
			tt.ClickAt(btn.Bounds.Center())
			tt.Frame()
		}
		if starts != 2 {
			t.Fatalf("Run thread re-triggered while Running: starts = %d, want 2", starts)
		}
		model.Running.Set(false)
		model.Unavailable.Set(true)
		tt.Frame()
		if btn, ok := tt.AccessByRole(ui.RoleButton, "Run thread"); !ok || !btn.Disabled {
			t.Fatalf("Run thread should be disabled while Unavailable: ok=%v node=%+v", ok, btn)
		} else {
			tt.ClickAt(btn.Bounds.Center())
			tt.Frame()
		}
		if starts != 2 {
			t.Fatalf("Run thread triggered while Unavailable: starts = %d, want 2", starts)
		}
	})

	t.Run("SlideConfirm-01", func(t *testing.T) {
		model := &buttonexamples.SlideModel{
			Confirmed: ui.NewSignal(false),
			Running:   ui.NewSignal(false),
			Deployed:  ui.NewSignal(false),
			Sealed:    ui.NewSignal(false),
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(340), style.Gap(theme.SpaceControl), style.Padding(theme.SpaceGroup)).Children(func() {
				buttonexamples.Button19(model, func() {}, func() {}, func() {})
			})
		}, 420, 280)
		defer tt.Close()
		for _, label := range []string{
			"Slide to delete worktree",
			"Slide to deploy v2.4 to production",
			"Slide to seal audit snapshot",
		} {
			if _, ok := tt.AccessByRole(ui.RoleSlider, label); !ok {
				t.Fatalf("missing slide confirm %q", label)
			}
		}
	})
}
