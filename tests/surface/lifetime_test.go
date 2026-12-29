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
				// Hiding the route blurs the caller's native field before the
				// modal is muted. Disabling the owner unmounts it directly.
				wantDraft := "draft"
				if name == "hidden" {
					wantDraft += "候補"
				}
				if err := tt.Click("Background"); err != nil || clicks != 1 || escapes != 1 || !open.Peek() || draft.Peek() != wantDraft {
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
		for _, move := range []string{"stay", "tab"} {
			t.Run(name+"/"+move, func(t *testing.T) {
				dismiss := 0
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
						OnDismiss:    func() { dismiss++ },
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
				if move == "tab" {
					tt.Key(0, ui.KeyTab)
					if !tt.Focused("Continue") {
						t.Fatal("keyboard did not reach the remaining control")
					}
				}
				tt.Key(0, ui.KeyEscape)
				if !open.Peek() || dismiss != 0 {
					t.Fatal("unavailable popover still owned Escape")
				}
				unavailable.Set(false)
				tt.SettleFrames(2)
				if move == "tab" {
					if open.Peek() || dismiss != 1 || !tt.Focused("Continue") || tt.HasText("Popup draft") {
						t.Fatalf("after move: open=%v dismissed=%d continue=%v", open.Peek(), dismiss, tt.Focused("Continue"))
					}
				} else if !open.Peek() || !tt.Focused("Popup draft") || dismiss != 0 {
					t.Fatal("restoring the anchor did not restore the host-controlled popover")
				}
			})
		}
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
	for _, kind := range []string{"button", "text", "link"} {
		t.Run(kind, func(t *testing.T) {
			open := ui.NewSignal(true)
			scale := ui.NewSignal(float32(1))
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(24)).Children(func() {
					var anchor ui.Element
					switch kind {
					case "button":
						anchor = ui.Button("Trigger")
					case "text":
						anchor = ui.Text("Trigger")
					case "link":
						anchor = ui.Link("Trigger", "")
					}
					anchor.Style(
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
		})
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

func TestPopoverInputAfterAnchorLoss(t *testing.T) {
	for _, mode := range []string{"owner", "disabled", "hidden"} {
		for _, key := range []string{"press", "enter", "escape"} {
			t.Run(mode+"/"+key, func(t *testing.T) {
				open := ui.NewSignal(true)
				block := ui.NewSignal(false)
				clicks, dismiss := 0, 0
				tt := testkit.New(t, func() {
					owner := ui.Column()
					if mode == "owner" {
						owner.Disabled(block)
					}
					owner.Children(func() {
						a := ui.Button("Trigger")
						if mode == "disabled" {
							a.Disabled(block)
						}
						if mode == "hidden" {
							a.Hidden(block)
						}
						surface.PopoverWith(a, open, surface.PopoverOptions{NoScroll: key == "enter", OnDismiss: func() { dismiss++ }}, func() {
							ui.Button("Action").AutoFocus().OnClick(func() { clicks++ })
						})
					})
				}, testkit.WithSize(800, 500), testkit.WithReduceMotion(true))
				tt.SettleFrames(4)
				r := tt.MustFind("Action")
				p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
				if key == "press" {
					tt.Press(p, 0)
				}
				block.Set(true)
				switch key {
				case "press":
					tt.Release(p)
				case "enter":
					tt.Key(0, ui.KeyEnter)
				case "escape":
					tt.Key(0, ui.KeyEscape)
				}
				tt.SettleFrames(4)
				if clicks != 0 || dismiss != 0 || !open.Peek() || tt.HasText("Action") {
					t.Fatalf("clicks=%d dismiss=%d open=%v", clicks, dismiss, open.Peek())
				}
				block.Set(false)
				tt.SettleFrames(5)
				tt.MustClick("Action")
				if clicks != 1 {
					t.Fatal("did not recover")
				}
			})
		}
	}
}

func TestPopoverHiddenBeforeOpen(t *testing.T) {
	open, hide := ui.NewSignal(false), ui.NewSignal(true)
	builds := 0
	tt := testkit.New(t, func() {
		surface.Popover(ui.Button("Trigger").Hidden(hide), open, func() { builds++; ui.Button("Action").AutoFocus() })
	})
	tt.SettleFrames(6)
	open.Set(true)
	tt.Frame()
	if builds != 0 {
		t.Fatal("built on hidden anchor")
	}
	hide.Set(false)
	tt.SettleFrames(5)
	tt.MustFind("Action")
}

func TestPopoverExpandedFollowsAnchor(t *testing.T) {
	var a, b ui.Element
	src := ui.NewSignal(ui.Element{})
	tt := testkit.New(t, func() {
		a = ui.Button("A")
		b = ui.Button("B")
		surface.PopoverWith(ui.Element{}, ui.NewSignal(true), surface.PopoverOptions{AnchorReader: src}, func() { ui.Text("Body") })
	})
	for _, el := range []ui.Element{a, b, {}, a} {
		src.Set(el)
		tt.SettleFrames(5)
		if tt.MustAccessByRole(ui.RoleButton, "A").Expanded != (el == a) || tt.MustAccessByRole(ui.RoleButton, "B").Expanded != (el == b) {
			t.Fatalf("target %d A %v B %v body %v", el.ID(), tt.MustAccessByRole(ui.RoleButton, "A").Expanded, tt.MustAccessByRole(ui.RoleButton, "B").Expanded, tt.HasText("Body"))
		}
	}
}

func TestSurfaceShortFooter(t *testing.T) {
	tt := testkit.New(t, func() {
		surface.Surface(ui.NewSignal(true), surface.Options{}, func() { surface.PanelHeader(surface.PanelHeaderOptions{Title: prop.Str("Settings")}) }, func() { ui.Text("Body") }, func() { ui.Button("Confirm").Style(s.Height(32)).OnClick(func() {}) }, nil)
	}, testkit.WithSize(500, 120))
	tt.MustClick("Confirm")
	tt.Resize(500, 400)
	tt.MustClick("Confirm")
}

func TestBannerNarrowActions(t *testing.T) {
	const msg = "A longer message that wraps over multiple lines"
	for _, bare := range []bool{true, false} {
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(160)).Children(func() {
				surface.Banner(surface.BannerOptions{Borderless: bare, Wrap: true, Message: prop.Str(msg), Actions: func() {
					for _, name := range []string{"One", "Two"} {
						ui.Button(name).Style(s.Width(100), s.NoShrink(true)).OnClick(func() {})
					}
				}})
			})
		}, testkit.WithSize(500, 500))
		for _, name := range []string{msg, "One", "Two"} {
			r := tt.MustFind(name)
			if r.W <= 0 || r.X+r.W > 160 {
				t.Errorf("bare=%v %s %v", bare, name, r)
			}
		}
	}
}

func TestHeaderOmitsEmptyTitle(t *testing.T) {
	tt := testkit.New(t, func() { surface.PanelHeader(surface.PanelHeaderOptions{OnClose: func() {}}) })
	tt.SetLocale("en")
	tt.Frame()
	if _, ok := tt.Find("Show full title: "); ok {
		t.Fatal("empty title button")
	}
}

func TestPopoverWithSeparateHiddenOwner(t *testing.T) {
	hidden := ui.NewSignal(false)
	open := ui.NewSignal(true)
	h := testkit.New(t, func() {
		anchor := ui.Button("Trigger")
		ui.Column().Hidden(hidden).Children(func() {
			surface.Popover(anchor, open, func() { ui.Button("Action").OnClick(func() { t.Error("hidden owner action") }) })
		})
	})
	h.SettleFrames(4)
	h.MustFind("Action")
	hidden.Set(true)
	h.SettleFrames(4)
	if h.HasText("Action") || !open.Peek() {
		t.Fatal("popover escaped hidden owner")
	}
	hidden.Set(false)
	h.SettleFrames(4)
	h.MustFind("Action")
}

func TestDrawerAwayFromDeclaration(t *testing.T) {
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Position(s.Absolute), s.Top(-200), s.Height(600)).Children(func() {
			surface.Drawer(open, surface.DrawerOptions{Title: prop.Str("Sheet")}, nil, nil, nil)
		})
	}, testkit.WithSize(800, 500), testkit.WithReduceMotion(false))
	h.SettleFrames(4)
	open.Set(true)
	h.SettleMotion(time.Second)
	h.MustAccessByRole(ui.RoleDialog, "Sheet")
	open.Set(false)
	h.Advance(40 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleDialog, "Sheet"); !ok {
		t.Fatal("exit snapped offscreen")
	}
	h.SettleMotion(time.Second)
}

func TestPopoverInactiveRetainsContents(t *testing.T) {
	for _, input := range []string{"key", "pointer"} {
		t.Run(input, func(t *testing.T) {
			builds := 0
			var draft *ui.Signal[string]
			h := testkit.New(t, func() {
				surface.Popover(ui.Button("Open"), ui.NewSignal(true), func() {
					builds++
					draft = ui.NewSignal("")
					ui.TextInput(draft).Label("Draft").AutoFocus()
				})
			})
			h.SettleFrames(4)
			h.Type("Retained notes")
			check := func() {
				t.Helper()
				h.MustFind("Draft")
				if builds != 1 || draft.Peek() != "Retained notes" {
					t.Fatalf("builds = %d, draft = %q", builds, draft.Peek())
				}
			}
			check()
			h.SetWindowActive(false)
			h.SettleFrames(3)
			check()
			if input == "key" {
				h.Key(0, ui.KeyLeft)
			} else {
				h.MustClick("Draft")
			}
			h.SettleFrames(3)
			check()
			h.SetWindowActive(true)
			h.SettleFrames(3)
			check()
		})
	}
}

func TestPopoverDeclarationUnmount(t *testing.T) {
	src := ui.NewSignal(ui.Element{})
	mode := ui.NewSignal(1)
	var anchor ui.Element
	h := testkit.New(t, func() {
		anchor = ui.Button("Open")
		ui.Show(func() bool { return mode.Get() == 1 }, func() {
			surface.PopoverWith(ui.Element{}, ui.NewSignal(true), surface.PopoverOptions{AnchorReader: src}, func() { ui.Text("Reader") })
		})
		ui.Show(func() bool { return mode.Get() == 2 }, func() { surface.Popover(anchor, ui.NewSignal(true), func() { ui.Text("Direct") }) })
	})
	src.Set(anchor)
	for _, next := range []int{1, 0, 2, 0} {
		mode.Set(next)
		h.SettleFrames(4)
		if h.MustAccessByRole(ui.RoleButton, "Open").Expanded != (next != 0) {
			t.Errorf("wrong expanded in mode %d", next)
		}
	}
}

func TestBorderlessBannerGroupsIconWithText(t *testing.T) {
	const msg = "A very long description which will need far more width than the entire banner can provide"
	for _, wrap := range []bool{false, true} {
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280)).Children(func() {
				surface.Banner(surface.BannerOptions{Borderless: true, Wrap: wrap, Message: prop.Str(msg), Actions: func() { ui.Button("More").Style(s.Width(70)) }})
			})
		}, testkit.WithSize(500, 300))
		r := h.MustFind(msg)
		if r.X <= 0 || r.W <= 0 || r.X+r.W > 280 {
			t.Errorf("wrap=%t detached text %+v", wrap, r)
		}
		if !wrap && h.MustFind("More").Y >= r.Y+r.H {
			t.Error("single line actions wrapped despite available room")
		}
	}
}

func TestSurfaceReservesBody(t *testing.T) {
	var shown ui.Reader[bool]
	h := testkit.New(t, func() {
		tall := func() { ui.Text("Chrome").Style(s.Height(200)) }
		surface.Surface(ui.NewSignal(true), surface.Options{}, tall, func() { shown = ui.Text("Body").InView(ui.InViewOptions{}) }, tall, nil)
	}, testkit.WithSize(520, 150))
	h.SettleFrames(4)
	if !shown.Peek() {
		t.Fatal("no room for body")
	}
}

func TestPopoverKeyboardOpenWithObservedAnchor(t *testing.T) {
	anchor := ui.NewSignal(ui.Element{})
	open := ui.NewSignal(false)
	builds := 0
	h := testkit.New(t, func() {
		trigger := ui.Button("Open").AutoFocus()
		// The host already tracks visibility before it selects an anchor.
		trigger.InView(ui.InViewOptions{})
		trigger.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != ui.Ctrl || k.Key != ui.KeyK {
				return false
			}
			anchor.Set(trigger)
			open.Set(true)
			return true
		})
		surface.PopoverWith(ui.Element{}, open, surface.PopoverOptions{AnchorReader: anchor}, func() {
			builds++
			input := ui.TextInput(ui.NewSignal("")).Label("Comment")
			if builds == 1 {
				input.AutoFocus()
				input.Focus()
			}
		})
	})
	h.SettleFrames(3)
	h.Key(ui.Ctrl, ui.KeyK)
	if builds != 1 || !h.Focused("Comment") {
		t.Fatalf("builds=%d, comment focused=%v", builds, h.Focused("Comment"))
	}
	h.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("Escape did not close the popup")
	}
}

func TestPopoverRebindWaitsForVisibleAnchor(t *testing.T) {
	for _, kind := range []string{"hidden", "offscreen"} {
		t.Run(kind, func(t *testing.T) {
			var target ui.Element
			anchor := ui.NewSignal(ui.Element{})
			open := ui.NewSignal(false)
			hide := ui.NewSignal(false)
			builds := 0
			h := testkit.New(t, func() {
				ui.Button("Stay").AutoFocus()
				ui.ScrollView().Style(s.Height(80)).Children(func() {
					if kind == "offscreen" {
						ui.Box().Style(s.Height(360), s.NoShrink(true))
					}
					target = ui.Button("Target").Hidden(hide)
				})
				surface.PopoverWith(ui.Element{}, open, surface.PopoverOptions{AnchorReader: anchor}, func() {
					builds++
					ui.Button("Inside").AutoFocus().Focus()
				})
			}, testkit.WithSize(360, 240))
			h.SettleFrames(3)
			if kind == "hidden" {
				hide.Set(true)
				h.Frame()
			}
			if target.Bounds().H <= 0 || !h.Focused("Stay") {
				t.Fatal("expected a laid-out target and focus outside")
			}
			anchor.Set(target)
			open.Set(true)
			h.SettleFrames(3)
			if builds != 0 || !h.Focused("Stay") {
				t.Fatalf("invisible target mounted %d times, outside focused=%v", builds, h.Focused("Stay"))
			}
			hide.Set(false)
			target.ScrollIntoView(ui.ScrollIntoViewOptions{})
			h.SettleFrames(4)
			if builds != 1 || !h.Focused("Inside") {
				t.Fatalf("visible target mounted %d times, inside focused=%v", builds, h.Focused("Inside"))
			}
		})
	}
}
