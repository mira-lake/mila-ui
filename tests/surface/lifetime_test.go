package surface_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestModalFollowsHiddenAndDisabledOwner(t *testing.T) {
	for _, kind := range []string{"surface", "dialog", "alert", "drawer"} {
		for _, name := range []string{"hidden", "disabled", "late-disabled"} {
			t.Run(kind+"/"+name, func(t *testing.T) {
				hidden := ui.NewSignal(false)
				disabled := ui.NewSignal(false)
				open := ui.NewSignal(false)
				draft := ui.NewSignal("")
				clicks, escapes := 0, 0
				tt := testkit.New(t, func() {
					ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
					ui.Button("Background").OnClick(func() { clicks++ })
					route := ui.Column().Hidden(hidden)
					if name == "disabled" {
						route.Disabled(disabled)
					}
					route.Children(func() {
						ui.Button("Open").OnClick(func() { open.Set(true) })
						body := func() { ui.TextInput(draft).Label("Inside").AutoFocus() }
						switch kind {
						case "surface":
							surface.Surface(open, surface.Options{Label: prop.Str("Settings")}, nil, body, nil, nil)
						case "dialog":
							surface.Dialog(open, surface.DialogOptions{Title: prop.Str("Settings")}, body, nil, nil)
						case "alert":
							surface.AlertDialog(open, surface.DialogOptions{Title: prop.Str("Settings")}, body, nil, nil)
						case "drawer":
							surface.Drawer(open, surface.DrawerOptions{Title: prop.Str("Settings")}, body, nil, nil)
						}
					})
					if name == "late-disabled" {
						route.Disabled(disabled)
					}
				}, testkit.WithSize(900, 500), testkit.WithReduceMotion(true))

				if err := tt.Click("Open"); err != nil || !tt.Focused("Inside") {
					t.Fatalf("modal did not open and focus its body: %v", err)
				}
				tt.Type("draft")
				tt.Compose("候補", 1)
				hidden.Set(name == "hidden")
				disabled.Set(name != "hidden")
				tt.SettleFrames(2)
				if tt.HasText("Inside") {
					t.Fatal("modal escaped its unavailable owner")
				}
				if active, _ := tt.TextInputActive(); active {
					t.Fatal("unavailable modal still owned text input")
				}
				tt.Key(0, ui.KeyEscape)
				tt.Type("outside")
				if err := tt.Click("Background"); err != nil || clicks != 1 || escapes != 1 || !open.Peek() || draft.Peek() != "draft" {
					t.Fatalf("inactive overlay intercepted input or changed host state: clicks=%d, escapes=%d, open=%v, draft=%q, err=%v",
						clicks, escapes, open.Peek(), draft.Peek(), err)
				}
				hidden.Set(false)
				disabled.Set(false)
				tt.SettleFrames(2)
				if !tt.HasText("Inside") {
					t.Fatal("owner restoration did not restore the host-controlled modal")
				}
			})
		}
	}
}

func TestClosedDialogPreservesFollowingSiblingIdentity(t *testing.T) {
	open := ui.NewSignal(false)
	draft := ui.NewSignal("")
	var draftEl ui.Element
	tt := testkit.New(t, func() {
		surface.Dialog(open, surface.DialogOptions{}, nil, nil, nil)
		draftEl = ui.TextInput(draft).Label("Draft")
	}, testkit.WithSize(600, 400))

	tt.MustClick("Draft")
	tt.Type("abc")
	open.Set(true)
	tt.Frame()
	if !draftEl.Valid() {
		t.Fatal("dialog opening invalidated the next control")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || !tt.Focused("Draft") || draft.Peek() != "abc" {
		t.Fatal("opening the dialog disrupted the following control or lost return focus")
	}
}

func TestPopoverWithUnavailableAnchor(t *testing.T) {
	for _, name := range []string{"disabled", "removed", "hidden"} {
		t.Run(name, func(t *testing.T) {
			open := ui.NewSignal(false)
			unavailable := ui.NewSignal(false)
			draft := ui.NewSignal("")
			anchorSig := ui.NewSignal(ui.Element{}).OwnedWrite()

			tt := testkit.New(t, func() {
				showAnchor := ui.NewMemo(func() bool {
					return name != "removed" || !unavailable.Get()
				})
				ui.Show(showAnchor, func() {
					anchor := ui.Button("Open").
						Disabled(func() bool { return name == "disabled" && unavailable.Get() }).
						Hidden(func() bool { return name == "hidden" && unavailable.Get() }).
						OnClick(func() { open.Set(true) })
					anchorSig.Set(anchor)
					ui.OnCleanup(func() {
						if anchorSig.Peek() == anchor {
							anchorSig.Set(ui.Element{})
						}
					})
				})
				surface.PopoverWith(ui.Element{}, open, surface.PopoverOptions{
					AnchorReader: anchorSig,
				}, func() {
					ui.TextInput(draft).Label("Popup draft").AutoFocus()
				})
				ui.Button("Continue")
			}, testkit.WithSize(600, 400))

			if err := tt.Click("Open"); err != nil || !tt.Focused("Popup draft") {
				t.Fatalf("popover did not take focus: %v", err)
			}
			unavailable.Set(true)
			tt.SettleFrames(2)
			if tt.HasText("Popup draft") || tt.Focused("Popup draft") {
				t.Fatal("popover remained interactive after its anchor became unavailable")
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Continue") {
				t.Fatal("keyboard did not reach the remaining control")
			}
			tt.Key(0, ui.KeyEscape)
			if !open.Peek() {
				t.Fatal("unavailable popover still owned Escape")
			}
			unavailable.Set(false)
			tt.SettleFrames(2)
			if !open.Peek() || !tt.HasText("Popup draft") {
				t.Fatal("restoring the anchor did not restore the host-controlled popover")
			}
		})
	}
}

func TestDrawerSettlesExitWhenWindowHides(t *testing.T) {
	open := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		surface.Drawer(open, surface.DrawerOptions{Title: prop.Str("Settings")}, nil, nil, nil)
	}, testkit.WithSize(900, 500))

	tt.SettleMotion(2 * time.Second)
	open.Set(false)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Settings"); !ok {
		t.Fatal("visible exit did not start")
	}
	tt.SetWindowHidden(true)
	tt.SetWindowHidden(false)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Settings"); ok {
		t.Fatal("an interrupted exit was still modal after the window returned")
	}
	// Opening and closing before the clock advances must retire that enter
	// transition as well, so the next open gets its own motion.
	open.Set(true)
	open.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	open.Set(true)
	tt.Frame()
	tt.Advance(30 * time.Millisecond)
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Settings")
	if !ok || panel.Bounds.X <= 440 {
		t.Fatalf("reopening skipped its enter motion: %+v", panel.Bounds)
	}
}

func TestModalRejectsNaNWidth(t *testing.T) {
	for _, kind := range []string{"dialog", "drawer"} {
		t.Run(kind, func(t *testing.T) {
			open := ui.NewSignal(true)
			width := float32(math.NaN())
			tt := testkit.New(t, func() {
				if kind == "drawer" {
					surface.Drawer(open, surface.DrawerOptions{Title: prop.Str("Settings"), Width: width}, nil, nil, nil)
				} else {
					surface.Dialog(open, surface.DialogOptions{Title: prop.Str("Settings"), Width: width}, nil, nil, nil)
				}
			}, testkit.WithSize(900, 500), testkit.WithReduceMotion(true))

			panel, ok := tt.AccessByRole(ui.RoleDialog, "Settings")
			want := float32(440)
			if kind == "drawer" {
				want = 460
			}
			if !ok || panel.Bounds.W != want {
				t.Fatalf("NaN width produced %+v, want width %v", panel.Bounds, want)
			}
		})
	}
}

func TestPopoverTracksTransformWithoutMovingItsLeadingEdge(t *testing.T) {
	open := ui.NewSignal(true)
	scale := ui.NewSignal(float32(1))
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(24)).Children(func() {
			anchor := ui.Button("Trigger").Style(
				s.Width(90),
				s.Dynamic(func() s.Attr {
					return s.Pose(s.Transform{ScaleX: scale.Get(), ScaleY: 1, OriginX: s.Frac(0), OriginY: s.Frac(0)})
				}),
			)
			surface.PopoverWith(anchor, open, surface.PopoverOptions{
				Placement: surface.PlacementBelowStart, MatchAnchorWidth: true,
			}, func() { ui.Button("Action") })
		})
	}, testkit.WithSize(600, 400))

	tt.SettleFrames(2)
	before := tt.MustAccessByRole(ui.RolePopup, "")
	if before.Bounds.W != 90 {
		t.Fatalf("initial popover width: %+v", before.Bounds)
	}
	scale.Set(2)
	tt.SettleFrames(2)
	after := tt.MustAccessByRole(ui.RolePopup, "")
	if after.Bounds.W != 180 || after.Bounds.X != before.Bounds.X {
		t.Fatalf("popover did not match the scaled trigger: before=%+v after=%+v", before.Bounds, after.Bounds)
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("stationary scaled anchor kept scheduling frames")
	}
}

func TestPopoverPaddingFitsAvailableWidth(t *testing.T) {
	for _, padding := range []float32{0, 1000, float32(math.Inf(1))} {
		open := ui.NewSignal(true)
		tt := testkit.New(t, func() {
			anchor := ui.Button("Open").Style(s.Width(25))
			surface.PopoverWith(anchor, open, surface.PopoverOptions{Padding: padding}, func() {
				ui.Text("Item")
			})
		}, testkit.WithSize(50, 160))

		panel := tt.MustAccessByRole(ui.RolePopup, "")
		r := panel.Bounds
		if !(r.W > 0 && r.X >= 0 && r.X+r.W <= 50) {
			t.Errorf("padding %v escaped the viewport: %+v", padding, r)
		}
	}
}

func TestDialogCloseFitsNarrowViewport(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		open := ui.NewSignal(true)
		tt := testkit.New(t, func() {
			surface.Dialog(open, surface.DialogOptions{Title: prop.Str("Settings")}, nil, nil, nil)
		}, testkit.WithSize(40, 160))

		tt.SetLocale("en")
		tt.SetDirection(direction)
		r := tt.MustFind("Close dialog")
		if r.W != 28 || r.X < 0 || r.X+r.W > 40 {
			t.Fatalf("direction %v: close control outside the narrow dialog: %+v", direction, r)
		}
		tt.MustClick("Close dialog")
		if open.Peek() {
			t.Fatalf("direction %v: close did not work", direction)
		}
	}
}

func TestDrawerFooterFitsShortViewport(t *testing.T) {
	open := ui.NewSignal(true)
	applied := false
	tt := testkit.New(t, func() {
		surface.Drawer(open, surface.DrawerOptions{
			Title: prop.Str("Workspace preferences"), Description: prop.Str("Configure navigation, shortcuts and workspace preferences."),
		}, func() { ui.Text("Workspace") }, func() {
			ui.Button("Apply").Style(s.Height(28)).OnClick(func() { applied = true })
		}, nil)
	}, testkit.WithSize(170, 110), testkit.WithReduceMotion(true))

	action := tt.MustAccessByRole(ui.RoleButton, "Apply")
	r := action.Bounds
	if r.H != 28 || r.Y < 0 || r.Y+r.H > 110 {
		t.Fatalf("footer action outside the drawer: %+v", r)
	}
	tt.MustClick("Apply")
	if !applied {
		t.Fatal("footer action could not be activated")
	}
}

func TestDrawerExitDoesNotFollowReplacementOpenState(t *testing.T) {
	first := ui.NewSignal(true)
	second := ui.NewSignal(false)
	active := ui.NewSignal(first)
	tt := testkit.New(t, func() {
		ui.DynamicOn(active.Get, func(sig *ui.Signal[bool]) {
			surface.Drawer(sig, surface.DrawerOptions{
				Title: prop.Str("Settings"),
			}, nil, nil, nil)
		})
	}, testkit.WithSize(900, 500))

	tt.SettleMotion(2 * time.Second)
	if !tt.HasText("Settings") {
		t.Fatal("initial drawer did not open")
	}
	active.Set(second)
	tt.Frame()
	if tt.HasText("Settings") || !first.Peek() || second.Peek() {
		t.Fatal("replacing the model kept the outgoing drawer active or changed host state")
	}
}
