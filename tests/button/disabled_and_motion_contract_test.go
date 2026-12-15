package button_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestButtonDisabledContractAllConstructors(t *testing.T) {
	t.Run("Button", func(t *testing.T) {
		busy := ui.NewSignal(false)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return button.Button("Save", button.Options{
					Style: button.Style{Busy: busy.Get},
				}).OnClick(func() { fires++ })
			},
			ChurnInternal: func(h *testkit.Harness) {
				busy.Set(true)
				h.Frame()
				busy.Set(false)
			},
			Trigger: func(h *testkit.Harness) { h.MustClick("Save") },
			Fires:   func() int { return fires },
		})
	})

	t.Run("IconButton", func(t *testing.T) {
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return button.IconButton("Pin", icons.Pin(), button.Style{}).OnClick(func() { fires++ })
			},
			Trigger: func(h *testkit.Harness) { h.MustClick("Pin") },
			Fires:   func() int { return fires },
		})
	})

	t.Run("LoadingButton", func(t *testing.T) {
		busy := ui.NewSignal(false)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return button.LoadingButton("Upload", button.Options{
					Style: button.Style{Busy: busy.Get},
				}).OnClick(func() { fires++ })
			},
			ChurnInternal: func(h *testkit.Harness) {
				busy.Set(true)
				h.Frame()
				busy.Set(false)
			},
			Trigger: func(h *testkit.Harness) { h.MustClick("Upload") },
			Fires:   func() int { return fires },
		})
	})

	t.Run("StyleButton", func(t *testing.T) {
		busy := ui.NewSignal(false)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return button.StyleButton(ui.Button("Apply"), button.Style{
					Variant: button.Primary,
					Busy:    busy.Get,
				}).OnClick(func() { fires++ })
			},
			ChurnInternal: func(h *testkit.Harness) {
				busy.Set(true)
				h.Frame()
				busy.Set(false)
			},
			Trigger: func(h *testkit.Harness) { h.MustClick("Apply") },
			Fires:   func() int { return fires },
		})
	})

	t.Run("StyleFace", func(t *testing.T) {
		busy := ui.NewSignal(false)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return button.StyleFace(ui.Button("Face"), button.Style{
					Busy: busy.Get,
				}).OnClick(func() { fires++ })
			},
			ChurnInternal: func(h *testkit.Harness) {
				busy.Set(true)
				h.Frame()
				busy.Set(false)
			},
			Trigger: func(h *testkit.Harness) { h.MustClick("Face") },
			Fires:   func() int { return fires },
		})
	})

	t.Run("ToggleButton", func(t *testing.T) {
		on := ui.NewSignal(false)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return button.ToggleButton(on, "Flag", button.Options{}).OnChange(func() { fires++ })
			},
			Trigger: func(h *testkit.Harness) { h.MustClick("Flag") },
			Fires:   func() int { return fires },
		})
	})

	t.Run("ModeButton", func(t *testing.T) {
		second := ui.NewSignal(false)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return button.ModeButton(second, [2]button.ButtonMode{
					{Label: prop.Str("Plan"), Icon: icons.Eye},
					{Label: prop.Str("Build"), Icon: icons.Wrench},
				}, button.Style{}).OnChange(func() { fires++ })
			},
			Trigger: func(h *testkit.Harness) {
				if info, ok := h.AccessByRole(ui.RoleToggleButton, ""); ok {
					h.ClickAt(testkit.AccessCenter(info))
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("CopyButton", func(t *testing.T) {
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return button.CopyButton("Copy", "payload", button.CopyButtonOptions{
					OnCopied: func(string) { fires++ },
				})
			},
			Trigger: func(h *testkit.Harness) { h.MustClick("Copy") },
			Fires:   func() int { return fires },
		})
	})

	t.Run("ExpandingIconButton", func(t *testing.T) {
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return button.ExpandingIconButton("Fork", icons.GitFork(), button.Style{}).OnClick(func() { fires++ })
			},
			Trigger: func(h *testkit.Harness) { h.MustClick("Fork") },
			Fires:   func() int { return fires },
		})
	})

	t.Run("ToggleGroup", func(t *testing.T) {
		a := ui.NewSignal(false)
		b := ui.NewSignal(false)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return button.ToggleGroup([]button.ToggleItem{
					{ID: "a", Label: "Bold", On: a},
					{ID: "b", Label: "Italic", On: b},
				}, button.ToggleGroupOptions{
					Label:    prop.Str("Format"),
					OnChange: func(string, bool) { fires++ },
				})
			},
			Trigger: func(h *testkit.Harness) { h.MustClick("Bold") },
			Fires:   func() int { return fires },
		})
	})

	t.Run("MenuButton", func(t *testing.T) {
		open := ui.NewSignal(false)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				m := button.MenuButton(open, "Actions", button.Options{})
				m.Popup(func(ui.Element) {
					m.Item().Label("Item").Children(func() { ui.Text("Item") })
				})
				return m.Trigger
			},
			Trigger: func(h *testkit.Harness) {
				h.MustClick("Actions")
				if open.Peek() {
					fires++
					open.Set(false)
					h.Frame()
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("SplitButton", func(t *testing.T) {
		open := ui.NewSignal(false)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				action, menu := button.SplitButton(open, "Export", button.SplitOptions{
					MenuLabel: prop.Str("Export options"),
				})
				action.OnClick(func() { fires++ })
				menu.Popup(func(ui.Element) {
					menu.Item().Label("JSON").Children(func() { ui.Text("JSON") })
				})
				return action
			},
			Trigger: func(h *testkit.Harness) { h.MustClick("Export") },
			Fires:   func() int { return fires },
		})
	})

	t.Run("SendButton", func(t *testing.T) {
		status := ui.NewSignal(button.SendIdle)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return button.SendButton(button.SendButtonOptions{
					Status: status.Get,
					Labels: sendLabels(),
					OnSend: func() { fires++ },
					OnStop: func() { fires++ },
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				status.Set(button.SendSubmitting)
				h.Frame()
				status.Set(button.SendIdle)
			},
			Trigger: func(h *testkit.Harness) { h.MustClick("Send message") },
			Fires:   func() int { return fires },
		})
	})
}

func TestStyleBusyPreservesTabStopPolicyOnExit(t *testing.T) {
	t.Run("StyleFaceNonTabbable", func(t *testing.T) {
		busy := ui.NewSignal(false)
		var face, before ui.Element
		tt := testkit.New(t, func() {
			ui.Row().Style(s.Padding(12), s.Gap(8)).Children(func() {
				before = ui.Button("Before")
				face = button.StyleFace(
					ui.ButtonBase().Label("NonTab").Children(func() { ui.Text("NonTab") }),
					button.Style{Busy: busy.Get, NoTabStop: true},
				)
				ui.Button("After")
			})
		}, testkit.WithSize(360, 100), testkit.WithReduceMotion(true))

		checkTabSkipsFace := func(phase string) {
			t.Helper()
			before.Focus()
			tt.Frame()
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("After") || tt.Focused("NonTab") {
				t.Fatalf("%s: Tab landed on NonTab=%t After=%t, want After", phase, tt.Focused("NonTab"), tt.Focused("After"))
			}
		}

		checkTabSkipsFace("initial")
		busy.Set(true)
		tt.Frame()
		checkTabSkipsFace("busy")
		busy.Set(false)
		tt.Frame()
		checkTabSkipsFace("after-busy")

		face.Focus()
		tt.Frame()
		if !tt.Focused("NonTab") {
			t.Fatal("explicit Focus() failed after exiting busy on NoTabStop StyleFace")
		}
	})

	t.Run("StyleFaceTabbableRestoresTabStop", func(t *testing.T) {
		busy := ui.NewSignal(false)
		var before ui.Element
		tt := testkit.New(t, func() {
			ui.Row().Style(s.Padding(12), s.Gap(8)).Children(func() {
				before = ui.Button("Before")
				button.StyleFace(ui.Button("TabFace"), button.Style{Busy: busy.Get})
				ui.Button("After")
			})
		}, testkit.WithSize(360, 100), testkit.WithReduceMotion(true))

		before.Focus()
		tt.Frame()
		busy.Set(true)
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("After") {
			t.Fatal("Tab did not skip busy StyleFace")
		}

		busy.Set(false)
		tt.Frame()
		before.Focus()
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("TabFace") {
			t.Fatal("Tab did not return to tabbable StyleFace after busy cleared")
		}
	})

	t.Run("StyleButtonNoTabStopPreserved", func(t *testing.T) {
		busy := ui.NewSignal(false)
		var before ui.Element
		tt := testkit.New(t, func() {
			ui.Row().Style(s.Padding(12), s.Gap(8)).Children(func() {
				before = ui.Button("Before")
				button.StyleButton(ui.Button("NoTabBtn"), button.Style{Busy: busy.Get, NoTabStop: true})
				ui.Button("After")
			})
		}, testkit.WithSize(360, 100), testkit.WithReduceMotion(true))

		for _, phase := range []string{"initial", "busy", "after-busy"} {
			if phase == "busy" {
				busy.Set(true)
				tt.Frame()
			} else if phase == "after-busy" {
				busy.Set(false)
				tt.Frame()
			}
			before.Focus()
			tt.Frame()
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("After") || tt.Focused("NoTabBtn") {
				t.Fatalf("%s: Tab landed on NoTabBtn=%t After=%t, want After", phase, tt.Focused("NoTabBtn"), tt.Focused("After"))
			}
		}
	})

	t.Run("StyleButtonRestoresTabStop", func(t *testing.T) {
		busy := ui.NewSignal(false)
		var before ui.Element
		tt := testkit.New(t, func() {
			ui.Row().Style(s.Padding(12), s.Gap(8)).Children(func() {
				before = ui.Button("Before")
				button.StyleButton(ui.Button("Action"), button.Style{Busy: busy.Get})
				ui.Button("After")
			})
		}, testkit.WithSize(360, 100), testkit.WithReduceMotion(true))

		before.Focus()
		tt.Frame()
		busy.Set(true)
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("After") {
			t.Fatal("Tab did not skip busy StyleButton")
		}

		busy.Set(false)
		tt.Frame()
		before.Focus()
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Action") {
			t.Fatal("Tab did not return to StyleButton after busy cleared")
		}
	})
}

func TestScopedWithReducedMotionForButtons(t *testing.T) {
	reducedA := ui.NewSignal(true)
	reducedB := ui.NewSignal(false)

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Padding(12), s.Gap(24)).Children(func() {
			theme.WithReducedMotion(reducedA, func() {
				ui.Column().Style(s.Gap(8)).Children(func() {
					button.LoadingButton("LoadA", button.Options{Style: button.Style{Busy: prop.True}})
				})
			})
			theme.WithReducedMotion(reducedB, func() {
				ui.Column().Style(s.Gap(8)).Children(func() {
					button.LoadingButton("LoadB", button.Options{Style: button.Style{Busy: prop.True}})
				})
			})
		})
	}, testkit.WithSize(400, 120), testkit.WithMode(theme.AppearanceDark))

	scale := max(1, tt.Image().Bounds().Dx()/400)
	rLoadA := tt.MustFind("LoadA")
	rLoadB := tt.MustFind("LoadB")

	snap := func(r ui.Rect) []byte {
		return cropRGBA(tt.Image(), r, scale)
	}

	tt.Frame()
	aLoad0 := snap(rLoadA)
	bLoad0 := snap(rLoadB)

	tt.Advance(250 * time.Millisecond)

	if !bytes.Equal(aLoad0, snap(rLoadA)) {
		t.Fatal("reduced scope A animated while theme.WithReducedMotion(true) was active")
	}
	if bytes.Equal(bLoad0, snap(rLoadB)) {
		t.Fatal("animated sibling scope B froze when sibling scope A enabled WithReducedMotion")
	}

	reducedB.Set(true)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if motionPending(tt) {
		t.Fatalf("reducing both scopes left pending motion: frame=%t anim=%t timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
	}

	reducedA.Set(false)
	tt.Frame()
	aLoad1 := snap(rLoadA)
	bLoad1 := snap(rLoadB)
	tt.Advance(250 * time.Millisecond)
	if bytes.Equal(aLoad1, snap(rLoadA)) {
		t.Fatal("clearing WithReducedMotion on scope A did not resume animations")
	}
	if !bytes.Equal(bLoad1, snap(rLoadB)) {
		t.Fatal("scope B animated while still under WithReducedMotion(true)")
	}
}
