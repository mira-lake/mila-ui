package hovercard_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
)

func TestPendingHoverRestartsAfterUnavailable(t *testing.T) {
	for _, mode := range []string{"disabled", "nil content", "hidden window"} {
		t.Run(mode, func(t *testing.T) {
			var scope hovercard.Scope
			unavailable := false
			tt := ui.NewTester(func(c *ui.Context) {
				c.Key("trigger")
				b := button.Button(c, "reference", button.Options{})
				content := func() { ui.Text(c, "Preview") }
				if mode == "nil content" && unavailable {
					content = nil
				}
				hovercard.HoverCard(c, b, hovercard.Options{
					Scope: &scope, Disabled: mode == "disabled" && unavailable, ReduceMotion: true,
				}, content)
			}, 440, 260)

			moveToHoverTrigger(t, tt, "reference")
			tt.Advance(hovercard.DefaultOpenDelay / 2)
			unavailable = true
			if mode == "hidden window" {
				tt.SetWindowHidden(true)
			}
			tt.Frame()
			tt.Advance(time.Second)
			if scope.IsOpen() || tt.FramePending() {
				t.Fatal("unavailable trigger left an open preview or scheduled frames")
			}

			unavailable = false
			if mode == "hidden window" {
				tt.SetWindowHidden(false)
			}
			moveToHoverTrigger(t, tt, "reference")
			tt.Frame()
			tt.Advance(hovercard.DefaultOpenDelay - 20*time.Millisecond)
			if scope.IsOpen() {
				t.Fatal("restored trigger reused hover time from before it was unavailable")
			}
			tt.Advance(25 * time.Millisecond)
			if !scope.IsOpen() {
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
			cancel := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Row(c).Padding(24).Gap(20).Children(func() {
					for _, name := range names {
						c.Key(name)
						b := button.Button(c, name, button.Options{})
						o := hovercard.Options{ID: name, Scope: &scope, WarmDelay: 60 * time.Millisecond, ReduceMotion: true}
						if name == "successor" {
							o.Disabled = cancel
						} else {
							o.OnOpenChange = func(open bool) { events = append(events, open) }
						}
						hovercard.HoverCard(c, b, o, func() { ui.Text(c, name+" preview") })
					}
				})
			}, 550, 320)
			tt.Key(0, ui.KeyTab)
			if names[0] == "successor" {
				tt.Key(0, ui.KeyTab)
			}
			if scope.ActiveID() != "focused" {
				t.Fatalf("setup: active preview = %q, want focused", scope.ActiveID())
			}
			moveToHoverTrigger(t, tt, "successor")
			cancel = true
			tt.Advance(65 * time.Millisecond)
			if scope.ActiveID() != "focused" || !tt.HasText("focused preview") || !slices.Equal(events, []bool{true}) {
				t.Fatalf("cancelled successor displaced focused preview: active=%q events=%v", scope.ActiveID(), events)
			}
		})
	}
}

func moveToHoverTrigger(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	b, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("missing %q trigger", label)
	}
	tt.Move(b.Bounds.X+b.Bounds.W/2, b.Bounds.Y+b.Bounds.H/2)
}

func TestWarmWindowCanDisableWarmHandoff(t *testing.T) {
	var scope hovercard.Scope
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Padding(24).Gap(20).Children(func() {
			for _, name := range []string{"first", "second"} {
				c.Key(name)
				b := button.Button(c, name, button.Options{})
				hovercard.HoverCard(c, b, hovercard.Options{
					ID: name, Scope: &scope, WarmWindow: -1, ReduceMotion: true,
				}, func() { ui.Text(c, name+" preview") })
			}
		})
	}, 550, 320)
	tt.Key(0, ui.KeyTab)
	moveToHoverTrigger(t, tt, "second")
	tt.Advance(hovercard.DefaultWarmDelay + 5*time.Millisecond)
	if scope.ActiveID() != "first" {
		t.Fatalf("warm timing used with warm handoff disabled: active=%q", scope.ActiveID())
	}
	tt.Advance(hovercard.DefaultOpenDelay)
	if scope.ActiveID() != "second" {
		t.Fatalf("cold hover did not hand off at its deadline: active=%q", scope.ActiveID())
	}
}

func TestIndependentScopesCanReusePreviewID(t *testing.T) {
	var scopes [2]hovercard.Scope
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Padding(24).Gap(220).Children(func() {
			for i, name := range []string{"first", "second"} {
				c.Key(name)
				b := button.Button(c, name, button.Options{})
				hovercard.HoverCard(c, b, hovercard.Options{
					ID: "reference", Scope: &scopes[i], Width: 130, ReduceMotion: true,
				}, func() { ui.Text(c, name+" preview") })
			}
		})
	}, 550, 320)
	tt.Key(0, ui.KeyTab)
	moveToHoverTrigger(t, tt, "second")
	tt.Advance(hovercard.DefaultOpenDelay + 5*time.Millisecond)
	if !scopes[0].IsOpen() || !scopes[1].IsOpen() ||
		!tt.HasText("first preview") || !tt.HasText("second preview") {
		t.Fatal("independent scopes did not render both previews with the same public ID")
	}
	tt.Key(0, ui.KeyEscape)
	if !scopes[0].IsOpen() || scopes[1].IsOpen() ||
		!tt.HasText("first preview") || tt.HasText("second preview") {
		t.Fatal("Escape did not dismiss only the top preview")
	}
}

func TestClippedKeyboardTriggerDoesNotReopen(t *testing.T) {
	var scope hovercard.Scope
	var scroll ui.ScrollState
	var events []bool
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Fill().TrackScroll(&scroll).Padding(20).Children(func() {
			c.Key("trigger")
			b := button.Button(c, "reference", button.Options{})
			hovercard.HoverCard(c, b, hovercard.Options{
				Scope: &scope, ReduceMotion: true, OnOpenChange: func(open bool) { events = append(events, open) },
			}, func() { ui.Text(c, "Preview") })
			ui.Box(c).Size(100, 800)
		})
	}, 480, 320)
	tt.Key(0, ui.KeyTab)
	if !scope.IsOpen() {
		t.Fatal("setup: keyboard focus did not open preview")
	}
	scroll.Y = 200
	for range 5 {
		tt.Frame()
	}
	if scope.IsOpen() || !slices.Equal(events, []bool{true, false}) {
		t.Fatalf("clipped trigger retained or reopened its preview: open=%v events=%v", scope.IsOpen(), events)
	}
}

func TestOpenCallbackCanUnmountTrigger(t *testing.T) {
	var scope hovercard.Scope
	var events []bool
	mounted := true
	tt := ui.NewTester(func(c *ui.Context) {
		if !mounted {
			ui.Text(c, "Closed reference")
			return
		}
		anchor := ui.Button(c.Key("ref"), "reference")
		hovercard.HoverCard(c, anchor, hovercard.Options{
			Scope: &scope, ReduceMotion: true, OnOpenChange: func(open bool) {
				events = append(events, open)
				if open {
					mounted = false
				}
			},
		}, func() { ui.Text(c, "Preview") })
	}, 440, 260)
	moveToHoverTrigger(t, tt, "reference")
	tt.Advance(time.Second)
	if scope.IsOpen() || !tt.HasText("Closed reference") || !slices.Equal(events, []bool{true, false}) {
		t.Fatalf("callback unmount left stale view: open=%v events=%v texts=%v", scope.IsOpen(), events, tt.Texts())
	}
}

func TestAnimatedPreviewReleasesHiddenAndUnmountedOwners(t *testing.T) {
	for _, mode := range []string{"window hidden", "disabled", "unmount", "animated trigger exit"} {
		t.Run(mode, func(t *testing.T) {
			var scope hovercard.Scope
			mounted := true
			disabled := false
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				ui.Text(c, "Active: "+scope.ActiveID())
				if !mounted {
					return
				}
				anchor := ui.Button(c.Key("ref"), "reference")
				if mode == "animated trigger exit" {
					anchor.Transition(ui.ElementTransition{ExitDuration: time.Second, Exit: &ui.Motion{Opacity: 0}})
				}
				hovercard.HoverCard(c, anchor, hovercard.Options{ID: "ref", Scope: &scope, OpenDelay: -1, Disabled: disabled},
					func() { ui.Text(c, "Preview") })
			}, 440, 260)
			moveToHoverTrigger(t, tt, "reference")
			tt.Advance(30 * time.Millisecond)
			if !tt.HasText("Active: ref") {
				t.Fatal("host did not render the active preview")
			}
			if mode == "window hidden" {
				tt.SetWindowHidden(true)
			} else if mode == "disabled" {
				disabled = true
				tt.Frame()
			} else {
				mounted = false
			}
			tt.Frame()
			if scope.IsOpen() || tt.HasText("Active: ref") {
				t.Fatal("host still shows the released preview as active")
			}
			if mode == "animated trigger exit" {
				tt.Advance(time.Second + 20*time.Millisecond)
			}
			settled := builds
			tt.Advance(time.Second)
			if tt.FramePending() || builds != settled {
				t.Fatalf("closed preview requested %d more builds", builds-settled)
			}
		})
	}
}

func TestPointerCanReadChildPreviewOutsideParent(t *testing.T) {
	var outer, inner hovercard.Scope
	tt := ui.NewTester(func(c *ui.Context) {
		anchor := ui.Button(c.Key("ref"), "reference")
		hovercard.HoverCard(c, anchor, hovercard.Options{
			ID: "outer", Label: "Outer preview", Scope: &outer, OpenDelay: -1, ReduceMotion: true,
		}, func() {
			file := ui.Text(c.Key("file"), "schema.json").Selectable()
			hovercard.HoverCard(c, file, hovercard.Options{
				ID: "inner", Label: "File metadata", Scope: &inner, OpenDelay: -1, ReduceMotion: true,
			}, func() { ui.Text(c, "UTF-8") })
		})
	}, 700, 460)
	moveToHoverTrigger(t, tt, "reference")
	file, ok := tt.Find("schema.json")
	if !ok {
		t.Fatal("missing file reference")
	}
	tt.Move(file.X+file.W/2, file.Y+file.H/2)
	child, ok := tt.AccessByRole(ui.RoleTooltip, "File metadata")
	if !ok {
		t.Fatal("missing child preview")
	}
	tt.Move(child.Bounds.X+child.Bounds.W/2, child.Bounds.Y+child.Bounds.H/2)
	tt.Advance(time.Second)
	if !outer.IsOpen() || !inner.IsOpen() || !tt.HasText("UTF-8") {
		t.Fatal("entering the child preview closed its parent")
	}
	tt.Move(690, 450)
	tt.Advance(time.Second)
	if outer.IsOpen() || inner.IsOpen() || tt.FramePending() {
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
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Row(c).Padding(20).Gap(24).Children(func() {
					if withActiveCard {
						anchor := ui.Button(c.Key("active"), "Active")
						hovercard.HoverCard(c, anchor, hovercard.Options{ID: "active", Scope: &scope, ReduceMotion: true},
							func() { ui.Text(c, "Active preview") })
					}
					anchor := ui.Button(c.Key("pending"), "Pending")
					hovercard.HoverCard(c, anchor, hovercard.Options{
						ID: "pending", Scope: &scope, WarmDelay: warmDelay, ReduceMotion: true,
						OnOpenChange: func(open bool) { events = append(events, open) },
					}, func() { ui.Text(c, "Pending preview") })
				})
			}, 480, 300)
			if withActiveCard {
				tt.Key(0, ui.KeyTab)
				if scope.ActiveID() != "active" {
					t.Fatal("setup: keyboard did not open the active card")
				}
			}
			moveToHoverTrigger(t, tt, "Pending")
			tt.Advance(delay / 2)
			scope.Close()
			tt.Frame()
			tt.Advance(time.Second)
			if scope.IsOpen() || len(events) != 0 || tt.FramePending() {
				t.Fatalf("cancelled pending intent reopened the scope: active=%q events=%v", scope.ActiveID(), events)
			}
			tt.Move(460, 280)
			moveToHoverTrigger(t, tt, "Pending")
			tt.Advance(hovercard.DefaultOpenDelay + time.Millisecond)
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
	mountFirst := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Padding(20).Gap(100).Children(func() {
			for _, name := range []string{"First", "Second"} {
				if name == "First" && !mountFirst {
					continue
				}
				anchor := ui.Button(c.Key(name), name)
				hovercard.HoverCard(c, anchor, hovercard.Options{
					ID: name, Scope: &scope, ReduceMotion: true, CloseDelay: -1,
				}, func() { ui.Text(c, name+" preview") })
			}
		})
	}, 480, 300)
	moveToHoverTrigger(t, tt, "First")
	tt.Advance(hovercard.DefaultOpenDelay + time.Millisecond)
	if scope.ActiveID() != "First" {
		t.Fatal("setup: first preview did not open")
	}
	if unmount {
		mountFirst = false
	} else {
		tt.Move(460, 280)
		if scope.IsOpen() {
			t.Fatal("setup: leaving the preview should close it")
		}
	}
	tt.SetWindowHidden(true)
	if scope.IsOpen() {
		t.Fatal("hiding the window did not release the preview")
	}
	tt.SetWindowHidden(false)
	moveToHoverTrigger(t, tt, "Second")
	tt.Advance(hovercard.DefaultWarmDelay + time.Millisecond)
	if scope.IsOpen() {
		t.Fatalf("hidden window retained a previous interaction's warm delay: %q", scope.ActiveID())
	}
	tt.Advance(hovercard.DefaultOpenDelay)
	if scope.ActiveID() != "Second" {
		t.Fatalf("fresh hover did not open after the cold delay: %q", scope.ActiveID())
	}
}

func TestScopeCloseRedrawsAnIdlePreview(t *testing.T) {
	var scope hovercard.Scope
	var events []bool
	tt := ui.NewTester(func(c *ui.Context) {
		anchor := ui.Button(c, "Reference")
		hovercard.HoverCard(c, anchor, hovercard.Options{
			Scope: &scope, ReduceMotion: true, OnOpenChange: func(open bool) { events = append(events, open) },
		}, func() { ui.Text(c, "Preview") })
	}, 480, 300)
	tt.Key(0, ui.KeyTab)
	tt.Advance(time.Second)
	if !tt.HasText("Preview") || tt.FramePending() {
		t.Fatal("setup: keyboard preview should be visible and idle")
	}
	scope.Close()
	tt.Advance(50 * time.Millisecond)
	if tt.HasText("Preview") || !slices.Equal(events, []bool{true, false}) || !tt.Focused("Reference") {
		t.Fatalf("Scope.Close left stale preview or focus: events=%v texts=%v", events, tt.Texts())
	}
}

func TestHoverCardReturnsZeroOnEscape(t *testing.T) {
	var scope hovercard.Scope
	returnedClosedPanel := false
	tt := ui.NewTester(func(c *ui.Context) {
		anchor := ui.Button(c, "Reference")
		panel := hovercard.HoverCard(c, anchor, hovercard.Options{Scope: &scope, ReduceMotion: true},
			func() { ui.Text(c, "Preview") })
		if !scope.IsOpen() && panel.Valid() {
			returnedClosedPanel = true
		}
	}, 480, 300)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEscape)
	if returnedClosedPanel {
		t.Fatal("HoverCard returned a panel during a build that dismissed it")
	}
}

func TestDisabledTriggerClosesPreviewImmediately(t *testing.T) {
	var scope hovercard.Scope
	disabled := false
	var events []bool
	tt := ui.NewTester(func(c *ui.Context) {
		anchor := ui.Button(c, "Reference").Disabled(disabled)
		hovercard.HoverCard(c, anchor, hovercard.Options{
			Scope: &scope, OpenDelay: -1, ReduceMotion: true,
			OnOpenChange: func(open bool) { events = append(events, open) },
		}, func() { ui.Text(c, "Preview") })
	}, 480, 300)
	moveToHoverTrigger(t, tt, "Reference")
	if !scope.IsOpen() {
		t.Fatal("setup: pointer did not open preview")
	}
	disabled = true
	tt.Frame()
	if scope.IsOpen() || tt.HasText("Preview") || !slices.Equal(events, []bool{true, false}) {
		t.Fatalf("disabled trigger kept preview open: active=%q events=%v", scope.ActiveID(), events)
	}
}

func TestOutsidePressWithRetainedFocusDismissesPreview(t *testing.T) {
	var scope hovercard.Scope
	var events []bool
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().AlignItems(ui.Start).Children(func() {
			anchor := ui.Button(c, "Reference")
			hovercard.HoverCard(c, anchor, hovercard.Options{
				Scope: &scope, ReduceMotion: true, OnOpenChange: func(open bool) { events = append(events, open) },
			}, func() { ui.Text(c, "Preview") })
			ui.Button(c, "Auxiliary").Absolute().Left(350).Top(225).KeepFocus()
		})
	}, 480, 300)
	tt.Key(0, ui.KeyTab)
	if !scope.IsOpen() || !tt.Focused("Reference") {
		t.Fatal("setup: keyboard focus did not open the preview")
	}
	if err := tt.Click("Auxiliary"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if scope.IsOpen() || !slices.Equal(events, []bool{true, false}) {
		t.Fatalf("outside press kept reopening preview: open=%v events=%v", scope.IsOpen(), events)
	}
}

func TestHoverCardOpenCallbackCanCloseScopeBeforeBuildingContent(t *testing.T) {
	var scope hovercard.Scope
	var events []bool
	contentBuilds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		anchor := ui.Button(c, "Reference")
		hovercard.HoverCard(c, anchor, hovercard.Options{
			Scope: &scope, ReduceMotion: true, OnOpenChange: func(open bool) {
				events = append(events, open)
				if open {
					scope.Close()
				}
			},
		}, func() {
			contentBuilds++
			ui.Text(c, "Preview")
		})
	}, 480, 300)
	tt.Key(0, ui.KeyTab)
	tt.Advance(time.Second)
	if contentBuilds != 0 || scope.IsOpen() || !slices.Equal(events, []bool{true, false}) {
		t.Fatalf("preview was built after its open callback closed the scope: builds=%d open=%v events=%v", contentBuilds, scope.IsOpen(), events)
	}
}

func TestUnmountTimeStartsWarmHandoffToMountedSibling(t *testing.T) {
	var scope hovercard.Scope
	mounted := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Padding(20).Gap(40).Children(func() {
			if mounted {
				anchor := ui.Button(c.Key("first"), "First")
				hovercard.HoverCard(c, anchor, hovercard.Options{ID: "first", Scope: &scope, ReduceMotion: true},
					func() { ui.Text(c, "First preview") })
			}
			anchor := ui.Button(c.Key("second"), "Second")
			hovercard.HoverCard(c, anchor, hovercard.Options{ID: "second", Scope: &scope, ReduceMotion: true},
				func() { ui.Text(c, "Second preview") })
		})
	}, 480, 300)
	tt.Key(0, ui.KeyTab)
	tt.Advance(time.Second)
	if scope.ActiveID() != "first" {
		t.Fatal("setup: keyboard preview did not remain open while idle")
	}
	mounted = false
	tt.Frame()
	if scope.IsOpen() {
		t.Fatal("unmount should release the first preview")
	}
	moveToHoverTrigger(t, tt, "Second")
	tt.Advance(hovercard.DefaultWarmDelay + time.Millisecond)
	if scope.ActiveID() != "second" {
		t.Fatalf("recent unmount should leave its sibling warm: active=%q", scope.ActiveID())
	}
}
