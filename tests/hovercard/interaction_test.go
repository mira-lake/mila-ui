package hovercard_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func moveToHoverTrigger(t *testing.T, h *testkit.Harness, label string) {
	t.Helper()
	b, ok := h.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("missing %q trigger", label)
	}
	h.MoveTo(ui.Point{X: b.Bounds.X + b.Bounds.W/2, Y: b.Bounds.Y + b.Bounds.H/2})
}

func TestPendingHoverRestartsAfterUnavailable(t *testing.T) {
	for _, mode := range []string{"disabled", "nil content", "hidden window"} {
		t.Run(mode, func(t *testing.T) {
			var scope hovercard.Scope
			unavailable := ui.NewSignal(false)
			h := testkit.New(t, func() {
				b := ui.Button("reference").Key("trigger")
				if mode == "nil content" {
					ui.DynamicOn(unavailable.Get, func(unavail bool) {
						var content func()
						if !unavail {
							content = func() { ui.Text("Preview") }
						}
						hovercard.HoverCard(b, hovercard.Options{
							Scope: &scope,
						}, content)
					})
					return
				}
				var dis prop.Bool
				if mode == "disabled" {
					dis = unavailable.Get
				}
				hovercard.HoverCard(b, hovercard.Options{
					Scope: &scope, Disabled: dis,
				}, func() { ui.Text("Preview") })
			}, testkit.WithSize(440, 260), testkit.WithReduceMotion(true))

			moveToHoverTrigger(t, h, "reference")
			h.Advance(hovercard.DefaultOpenDelay / 2)
			unavailable.Set(true)
			if mode == "hidden window" {
				h.SetWindowHidden(true)
			}
			h.Frame()
			h.Advance(time.Second)
			if scope.Open() || h.FrameRequested() {
				t.Fatal("unavailable trigger left an open preview or scheduled frames")
			}

			unavailable.Set(false)
			if mode == "hidden window" {
				h.SetWindowHidden(false)
			}
			h.MoveTo(ui.Point{X: 420, Y: 240})
			moveToHoverTrigger(t, h, "reference")
			h.Advance(hovercard.DefaultOpenDelay - 40*time.Millisecond)
			if scope.Open() {
				t.Fatal("restored trigger reused hover time from before it was unavailable")
			}
			h.Advance(50 * time.Millisecond)
			if !scope.Open() {
				t.Fatal("restored trigger did not open after a fresh hover delay")
			}
		})
	}
}

func TestKeyboardPreviewSurvivesCancelledWarmHandoff(t *testing.T) {
	for _, names := range [][]string{{"focused", "successor"}, {"successor", "focused"}} {
		t.Run(names[0]+" first", func(t *testing.T) {
			var scope hovercard.Scope
			var events []bool
			cancel := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Row().Style(s.Padding(24), s.Gap(20)).Children(func() {
					for _, name := range names {
						b := ui.Button(name).Key(name)
						if name == "successor" {
							hovercard.HoverCard(b, hovercard.Options{
								ID:        name,
								Scope:     &scope,
								WarmDelay: 60 * time.Millisecond,
								Disabled:  cancel.Get,
							}, func() { ui.Text(name + " preview") })
						} else {
							hovercard.HoverCard(b, hovercard.Options{
								ID:           name,
								Scope:        &scope,
								WarmDelay:    60 * time.Millisecond,
								OnOpenChange: func(open bool) { events = append(events, open) },
							}, func() { ui.Text(name + " preview") })
						}
					}
				})
			}, testkit.WithSize(550, 320), testkit.WithReduceMotion(true))
			h.Key(0, ui.KeyTab)
			if names[0] == "successor" {
				h.Key(0, ui.KeyTab)
			}
			if scope.ActiveID() != "focused" {
				t.Fatalf("setup: active preview = %q, want focused", scope.ActiveID())
			}
			moveToHoverTrigger(t, h, "successor")
			cancel.Set(true)
			h.Advance(65 * time.Millisecond)
			if scope.ActiveID() != "focused" || !h.HasText("focused preview") || !slices.Equal(events, []bool{true}) {
				t.Fatalf("cancelled successor displaced focused preview: active=%q events=%v", scope.ActiveID(), events)
			}
		})
	}
}

func TestWarmWindowCanDisableWarmHandoff(t *testing.T) {
	var scope hovercard.Scope
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(24), s.Gap(20)).Children(func() {
			for _, name := range []string{"first", "second"} {
				b := ui.Button(name).Key(name)
				hovercard.HoverCard(b, hovercard.Options{
					ID: name, Scope: &scope, WarmWindow: -1,
				}, func() { ui.Text(name + " preview") })
			}
		})
	}, testkit.WithSize(550, 320), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	moveToHoverTrigger(t, h, "second")
	h.Advance(hovercard.DefaultWarmDelay + 5*time.Millisecond)
	if scope.ActiveID() != "first" {
		t.Fatalf("warm timing used with warm handoff disabled: active=%q", scope.ActiveID())
	}
	h.Advance(hovercard.DefaultOpenDelay)
	if scope.ActiveID() != "second" {
		t.Fatalf("cold hover did not hand off at its deadline: active=%q", scope.ActiveID())
	}
}

func TestIndependentScopesCanReusePreviewID(t *testing.T) {
	var scopes [2]hovercard.Scope
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(24), s.Gap(220)).Children(func() {
			for i, name := range []string{"first", "second"} {
				b := ui.Button(name).Key(name)
				hovercard.HoverCard(b, hovercard.Options{
					ID: "reference", Scope: &scopes[i], Width: 130,
				}, func() { ui.Text(name + " preview") })
			}
		})
	}, testkit.WithSize(550, 320), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	moveToHoverTrigger(t, h, "second")
	h.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
	if !scopes[0].Open() || !scopes[1].Open() ||
		!h.HasText("first preview") || !h.HasText("second preview") {
		t.Fatal("independent scopes did not render both previews with the same public ID")
	}
	h.Key(0, ui.KeyEscape)
	if !scopes[0].Open() || scopes[1].Open() ||
		!h.HasText("first preview") || h.HasText("second preview") {
		t.Fatal("Escape did not dismiss only the top preview")
	}
}

func TestClippedKeyboardTriggerDoesNotReopen(t *testing.T) {
	var scope hovercard.Scope
	scroll := ui.NewScrollState()
	var events []bool
	h := testkit.New(t, func() {
		ui.ScrollView().Style(
			s.Width(s.Percent(100)),
			s.Height(s.Percent(100)),
			s.Padding(20),
		).TrackScroll(scroll).Children(func() {
			b := ui.Button("reference").Key("trigger")
			hovercard.HoverCard(b, hovercard.Options{
				Scope: &scope, OnOpenChange: func(open bool) { events = append(events, open) },
			}, func() { ui.Text("Preview") })
			ui.Box().Style(s.Width(100), s.Height(800))
		})
	}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	if !scope.Open() {
		t.Fatal("setup: keyboard focus did not open preview")
	}
	scroll.ScrollTo(0, 200)
	for range 5 {
		h.Frame()
	}
	if scope.Open() || !slices.Equal(events, []bool{true, false}) {
		t.Fatalf("clipped trigger retained or reopened its preview: open=%v events=%v", scope.Open(), events)
	}
}

func TestOpenCallbackCanUnmountTrigger(t *testing.T) {
	var scope hovercard.Scope
	var events []bool
	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			anchor := ui.Button("reference").Key("ref")
			hovercard.HoverCard(anchor, hovercard.Options{
				Scope: &scope, OnOpenChange: func(open bool) {
					events = append(events, open)
					if open {
						mounted.Set(false)
					}
				},
			}, func() { ui.Text("Preview") })
		})
		ui.Show(func() bool { return !mounted.Get() }, func() {
			ui.Text("Closed reference")
		})
	}, testkit.WithSize(440, 260), testkit.WithReduceMotion(true))
	moveToHoverTrigger(t, h, "reference")
	h.Advance(time.Second)
	if scope.Open() || !h.HasText("Closed reference") || !slices.Equal(events, []bool{true, false}) {
		t.Fatalf("callback unmount left stale view: open=%v events=%v texts=%v", scope.Open(), events, h.Texts())
	}
}

func TestAnimatedPreviewReleasesHiddenAndUnmountedOwners(t *testing.T) {
	for _, mode := range []string{"window hidden", "disabled", "unmount", "animated trigger exit"} {
		t.Run(mode, func(t *testing.T) {
			var scope hovercard.Scope
			mounted := ui.NewSignal(true)
			disabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.Text(func() string { return "Active: " + scope.ActiveID() })
					ui.Show(mounted, func() {
						anchor := ui.Button("reference").Key("ref")
						if mode == "animated trigger exit" {
							anchor.Style(
								ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: time.Second}, Opacity: true}),
								s.Exit(s.Opacity(0)),
							)
						}
						hovercard.HoverCard(anchor, hovercard.Options{
							ID: "ref", Scope: &scope, OpenDelay: -1, Disabled: disabled.Get,
						}, func() { ui.Text("Preview") })
					})
				})
			}, testkit.WithSize(440, 260))
			moveToHoverTrigger(t, h, "reference")
			h.Advance(30 * time.Millisecond)
			if !h.HasText("Active: ref") {
				t.Fatal("host did not render the active preview")
			}
			switch mode {
			case "window hidden":
				h.SetWindowHidden(true)
			case "disabled":
				disabled.Set(true)
				h.Frame()
			default:
				mounted.Set(false)
			}
			h.Frame()
			if scope.Open() || h.HasText("Active: ref") {
				t.Fatal("host still shows the released preview as active")
			}
			if mode == "animated trigger exit" {
				h.Advance(time.Second + 40*time.Millisecond)
			}
			h.Advance(time.Second)
			if h.FrameRequested() {
				t.Fatal("closed preview kept requesting frames")
			}
		})
	}
}

func TestPointerCanReadChildPreviewOutsideParent(t *testing.T) {
	var outer, inner hovercard.Scope
	h := testkit.New(t, func() {
		anchor := ui.Button("reference").Key("ref")
		hovercard.HoverCard(anchor, hovercard.Options{
			ID: "outer", Label: prop.Str("Outer preview"), Scope: &outer, OpenDelay: -1,
		}, func() {
			file := ui.Text("schema.json").Key("file").Selectable()
			hovercard.HoverCard(file, hovercard.Options{
				ID: "inner", Label: prop.Str("File metadata"), Scope: &inner, OpenDelay: -1,
			}, func() { ui.Text("UTF-8") })
		})
	}, testkit.WithSize(700, 460), testkit.WithReduceMotion(true))
	moveToHoverTrigger(t, h, "reference")
	file, ok := h.Find("schema.json")
	if !ok {
		t.Fatal("missing file reference")
	}
	h.MoveTo(ui.Point{X: file.X + file.W/2, Y: file.Y + file.H/2})
	child, ok := h.AccessByRole(ui.RoleTooltip, "File metadata")
	if !ok {
		t.Fatal("missing child preview")
	}
	h.MoveTo(ui.Point{X: child.Bounds.X + child.Bounds.W/2, Y: child.Bounds.Y + child.Bounds.H/2})
	h.Advance(time.Second)
	if !outer.Open() || !inner.Open() || !h.HasText("UTF-8") {
		t.Fatal("entering the child preview closed its parent")
	}
	h.MoveTo(ui.Point{X: 690, Y: 450})
	h.Advance(time.Second)
	if outer.Open() || inner.Open() || h.FrameRequested() {
		t.Fatal("leaving both previews did not settle")
	}
}

func TestScopeCloseCancelsPendingHoverUntilPointerLeaves(t *testing.T) {
	for _, withActiveCard := range []bool{false, true} {
		name := "cold hover"
		delay := hovercard.DefaultOpenDelay
		var warmDelay time.Duration
		if withActiveCard {
			name = "warm successor"
			warmDelay = 60 * time.Millisecond
			delay = warmDelay
		}
		t.Run(name, func(t *testing.T) {
			var scope hovercard.Scope
			var events []bool
			h := testkit.New(t, func() {
				ui.Row().Style(s.Padding(20), s.Gap(24)).Children(func() {
					if withActiveCard {
						anchor := ui.Button("Active").Key("active")
						hovercard.HoverCard(anchor, hovercard.Options{ID: "active", Scope: &scope},
							func() { ui.Text("Active preview") })
					}
					anchor := ui.Button("Pending").Key("pending")
					hovercard.HoverCard(anchor, hovercard.Options{
						ID: "pending", Scope: &scope, WarmDelay: warmDelay,
						OnOpenChange: func(open bool) { events = append(events, open) },
					}, func() { ui.Text("Pending preview") })
				})
			}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))
			if withActiveCard {
				h.Key(0, ui.KeyTab)
				if scope.ActiveID() != "active" {
					t.Fatal("setup: keyboard did not open the active card")
				}
			}
			moveToHoverTrigger(t, h, "Pending")
			h.Advance(delay / 2)
			scope.Dismiss()
			h.Frame()
			h.Advance(time.Second)
			if scope.Open() || len(events) != 0 || h.FrameRequested() {
				t.Fatalf("cancelled pending intent reopened the scope: active=%q events=%v", scope.ActiveID(), events)
			}
			h.MoveTo(ui.Point{X: 460, Y: 280})
			moveToHoverTrigger(t, h, "Pending")
			h.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
			if scope.ActiveID() != "pending" || !slices.Equal(events, []bool{true}) {
				t.Fatalf("a fresh pointer interaction did not reopen the scope: active=%q events=%v", scope.ActiveID(), events)
			}
		})
	}
}

func TestWindowHideClearsResidualScopeWarmth(t *testing.T) {
	t.Run("recently closed", func(t *testing.T) { testWindowHideClearsScopeWarmth(t, false) })
	t.Run("unmount during hide", func(t *testing.T) { testWindowHideClearsScopeWarmth(t, true) })
}

func testWindowHideClearsScopeWarmth(t *testing.T, unmount bool) {
	t.Helper()
	var scope hovercard.Scope
	mountFirst := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(20), s.Gap(100)).Children(func() {
			ui.Show(mountFirst, func() {
				anchor := ui.Button("First").Key("First")
				hovercard.HoverCard(anchor, hovercard.Options{
					ID: "First", Scope: &scope, CloseDelay: -1,
				}, func() { ui.Text("First preview") })
			})
			anchor := ui.Button("Second").Key("Second")
			hovercard.HoverCard(anchor, hovercard.Options{
				ID: "Second", Scope: &scope, CloseDelay: -1,
			}, func() { ui.Text("Second preview") })
		})
	}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))
	moveToHoverTrigger(t, h, "First")
	h.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
	if scope.ActiveID() != "First" {
		t.Fatal("setup: first preview did not open")
	}
	if unmount {
		mountFirst.Set(false)
	} else {
		h.MoveTo(ui.Point{X: 460, Y: 280})
		if scope.Open() {
			t.Fatal("setup: leaving the preview should close it")
		}
	}
	h.SetWindowHidden(true)
	if scope.Open() {
		t.Fatal("hiding the window did not release the preview")
	}
	h.SetWindowHidden(false)
	moveToHoverTrigger(t, h, "Second")
	h.Advance(hovercard.DefaultWarmDelay + 5*time.Millisecond)
	if scope.Open() {
		t.Fatalf("hidden window retained a previous interaction's warm delay: %q", scope.ActiveID())
	}
	h.Advance(hovercard.DefaultOpenDelay)
	if scope.ActiveID() != "Second" {
		t.Fatalf("fresh hover did not open after the cold delay: %q", scope.ActiveID())
	}
}

func TestScopeCloseRedrawsAnIdlePreview(t *testing.T) {
	var scope hovercard.Scope
	var events []bool
	h := testkit.New(t, func() {
		anchor := ui.Button("Reference")
		hovercard.HoverCard(anchor, hovercard.Options{
			Scope: &scope, OnOpenChange: func(open bool) { events = append(events, open) },
		}, func() { ui.Text("Preview") })
	}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Advance(time.Second)
	if !h.HasText("Preview") || h.FrameRequested() {
		t.Fatal("setup: keyboard preview should be visible and idle")
	}
	scope.Dismiss()
	h.Advance(50 * time.Millisecond)
	if h.HasText("Preview") || !slices.Equal(events, []bool{true, false}) || !h.Focused("Reference") {
		t.Fatalf("Scope.Close left stale preview or focus: events=%v texts=%v", events, h.Texts())
	}
}

func TestHoverCardReturnsZeroOnEscape(t *testing.T) {
	var scope hovercard.Scope
	var panel ui.Reader[ui.Element]
	h := testkit.New(t, func() {
		anchor := ui.Button("Reference")
		panel = hovercard.HoverCard(anchor, hovercard.Options{Scope: &scope},
			func() { ui.Text("Preview") })
	}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	if !panel.Peek().Valid() {
		t.Fatal("expected valid panel while open")
	}
	h.Key(0, ui.KeyEscape)
	if scope.Open() || panel.Peek().Valid() {
		t.Fatal("HoverCard returned a valid panel after Escape dismissed it")
	}
}

func TestDisabledTriggerClosesPreviewImmediately(t *testing.T) {
	var scope hovercard.Scope
	disabled := ui.NewSignal(false)
	var events []bool
	h := testkit.New(t, func() {
		anchor := ui.Button("Reference").Disabled(disabled)
		hovercard.HoverCard(anchor, hovercard.Options{
			Scope: &scope, OpenDelay: -1,
			OnOpenChange: func(open bool) { events = append(events, open) },
		}, func() { ui.Text("Preview") })
	}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))
	moveToHoverTrigger(t, h, "Reference")
	if !scope.Open() {
		t.Fatal("setup: pointer did not open preview")
	}
	disabled.Set(true)
	h.Frame()
	h.Frame()
	if scope.Open() || h.HasText("Preview") || !slices.Equal(events, []bool{true, false}) {
		t.Fatalf("disabled trigger kept preview open: active=%q events=%v", scope.ActiveID(), events)
	}
}

func TestOutsideKeepFocusClickDismissesKeyboardPreview(t *testing.T) {
	var scope hovercard.Scope
	var events []bool
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Percent(100)), s.Height(s.Percent(100))).Children(func() {
			anchor := ui.Button("Reference").Style(s.Position(s.Absolute), s.Left(24), s.Top(24))
			hovercard.HoverCard(anchor, hovercard.Options{
				Scope: &scope, OnOpenChange: func(open bool) { events = append(events, open) },
			}, func() { ui.Text("Preview") })
			ui.Button("Auxiliary").Style(s.Position(s.Absolute), s.Left(350), s.Top(225)).KeepFocus()
		})
	}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	if !scope.Open() || !h.Focused("Reference") {
		t.Fatal("setup: keyboard focus did not open the preview")
	}
	h.MustClick("Auxiliary")
	h.Advance(time.Second)
	if scope.Open() || h.HasText("Preview") || !h.Focused("Reference") || !slices.Equal(events, []bool{true, false}) {
		t.Fatalf("outside KeepFocus click did not dismiss keyboard preview: open=%v focused=%v events=%v",
			scope.Open(), h.Focused("Reference"), events)
	}
}

func TestScopeCloseInsideOnOpenChange(t *testing.T) {
	var scope hovercard.Scope
	var events []bool
	contentBuilds := 0
	h := testkit.New(t, func() {
		anchor := ui.Button("Reference")
		hovercard.HoverCard(anchor, hovercard.Options{
			Scope: &scope,
			OnOpenChange: func(open bool) {
				events = append(events, open)
				if open {
					scope.Dismiss()
				}
			},
		}, func() {
			contentBuilds++
			ui.Text("Preview")
		})
	}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Advance(time.Second)
	if contentBuilds != 0 || scope.Open() || !slices.Equal(events, []bool{true, false}) {
		t.Fatalf("preview was built after its open callback closed the scope: builds=%d open=%v events=%v", contentBuilds, scope.Open(), events)
	}
}

func TestUnmountReleasesScopeAndDoesNotLeaveWarmOrPending(t *testing.T) {
	var scope hovercard.Scope
	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(20), s.Gap(24)).Children(func() {
			ui.Show(mounted, func() {
				anchor := ui.Button("First").Key("first")
				hovercard.HoverCard(anchor, hovercard.Options{ID: "first", Scope: &scope},
					func() { ui.Text("First preview") })
			})
			anchor := ui.Button("Second").Key("second")
			hovercard.HoverCard(anchor, hovercard.Options{ID: "second", Scope: &scope},
				func() { ui.Text("Second preview") })
		})
	}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Advance(time.Second)
	if scope.ActiveID() != "first" {
		t.Fatal("setup: keyboard preview did not remain open while idle")
	}
	mounted.Set(false)
	h.Frame()
	if scope.Open() || scope.ActiveID() != "" {
		t.Fatalf("unmounting idle open preview left Scope active: open=%v id=%q", scope.Open(), scope.ActiveID())
	}
	if h.HasText("First preview") {
		t.Fatal("unmounting idle open preview left text mounted")
	}
}

func TestKeyboardScrollPreview(t *testing.T) {
	outer := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(s.Fill)).TrackScroll(outer).Children(func() {
			hovercard.HoverCard(ui.Button("Log"), hovercard.Options{MaxHeight: 140}, func() {
				ui.Box().Style(s.Height(170), s.NoShrink(true))
				ui.Text("Last line")
			})
			ui.Box().Style(s.Height(800), s.NoShrink(true))
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.SettleFrames(2)
	before := h.MustFind("Last line")
	h.Key(0, ui.KeyPageDown)
	h.SettleFrames(2)
	if after, ok := h.Find("Last line"); !ok || after.Y >= before.Y || outer.Y() != 0 || !h.Focused("Log") {
		t.Fatalf("page down: last line %v -> %v, outer scroll %v", before, after, outer.Y())
	}
}

func TestPreviewLeavesNavigationToAnchor(t *testing.T) {
	for _, kind := range []string{"list", "toolbar", "row", "readonly"} {
		t.Run(kind, func(t *testing.T) {
			var handled bool
			h := testkit.New(t, func() {
				group := ui.Column().FocusGroup(ui.Vertical)
				if kind == "toolbar" {
					group.FocusGroup(ui.Horizontal)
				}
				group.Children(func() {
					var anchor ui.Element
					if kind == "readonly" {
						anchor = ui.TextInput(ui.NewSignal("Document")).ReadOnly(true).Element
					} else {
						anchor = ui.Button("Log")
					}
					if kind == "row" {
						anchor.OnKey(func(k ui.KeyEvent) bool {
							handled = k.Key == ui.KeyPageDown
							return handled
						})
					}
					hovercard.HoverCard(anchor, hovercard.Options{MaxHeight: 140}, func() {
						ui.Box().Style(s.Height(300), s.NoShrink(true))
						ui.Text("Last line")
					})
					ui.Button("Next")
				})
			}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
			h.Key(0, ui.KeyTab)
			h.SettleFrames(2)
			before := h.MustFind("Last line")
			switch kind {
			case "readonly":
				h.Key(0, ui.KeyEnd)
				if after := h.MustFind("Last line"); after.Y != before.Y {
					t.Fatal("End scrolled the preview in a read-only field")
				}
			case "row":
				h.Key(0, ui.KeyPageDown)
				if !handled {
					t.Fatal("row did not receive PageDown")
				}
			default:
				key := ui.KeyDown
				if kind == "toolbar" {
					key = ui.KeyEnd
				}
				h.Key(0, key)
				if !h.Focused("Next") {
					t.Fatal("focus group navigation blocked")
				}
			}
		})
	}
}
