package hovercard_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestSlowInteractiveHoverCardDwellClickWarmHandoffAndEscape(t *testing.T) {
	if hovercard.SlowOpenDelay != 380*time.Millisecond || hovercard.SlowWarmDelay != 80*time.Millisecond {
		t.Fatalf("unexpected slow hover timing constants: open=%v warm=%v", hovercard.SlowOpenDelay, hovercard.SlowWarmDelay)
	}

	var scope hovercard.Scope
	clicks := 0
	h := testkit.New(t, func() {
		ui.Column().Style(
			s.Width(s.Percent(100)),
			s.Height(s.Percent(100)),
			s.Padding(24),
			s.Gap(10),
		).Children(func() {
			for _, id := range []string{"row-1", "row-2"} {
				row := ui.Button(id).Key(id)
				hovercard.HoverCard(row, hovercard.Options{
					ID:          id,
					Scope:       &scope,
					Placement:   hovercard.EndStart,
					OpenDelay:   hovercard.SlowOpenDelay,
					WarmDelay:   hovercard.SlowWarmDelay,
					Interactive: true,
					Label:       prop.Str("Card " + id),
				}, func() {
					ui.Column().Style(s.Gap(8)).Children(func() {
						ui.Text("Details for " + id)
						ui.Button("Open family " + id).Key("action").OnClick(func() {
							clicks++
							scope.Dismiss()
						})
					})
				})
			}
		})
	}, testkit.WithSize(720, 320), testkit.WithReduceMotion(true))

	// 1. Slow cold dwell (380ms): rapid sweep at 300ms must not open.
	moveToHoverTrigger(t, h, "row-1")
	h.Advance(300 * time.Millisecond)
	if scope.Open() {
		t.Fatal("slow hover card opened before SlowOpenDelay elapsed")
	}
	h.Advance(90 * time.Millisecond)
	if !scope.Open() || scope.ActiveID() != "row-1" {
		t.Fatalf("slow hover card did not open after SlowOpenDelay: open=%v active=%q", scope.Open(), scope.ActiveID())
	}

	// Interactive card exposes RoleDialog (not RoleTooltip).
	if _, ok := h.AccessByRole(ui.RoleDialog, "Card row-1"); !ok {
		t.Fatal("interactive hover card did not expose RoleDialog")
	}

	// 2. Calm warm handoff (80ms): moving to sibling waits SlowWarmDelay before swapping.
	moveToHoverTrigger(t, h, "row-2")
	h.Advance(45 * time.Millisecond)
	if scope.ActiveID() != "row-1" {
		t.Fatalf("warm handoff swapped early at 45ms: active=%q", scope.ActiveID())
	}
	h.Advance(50 * time.Millisecond)
	if scope.ActiveID() != "row-2" {
		t.Fatalf("warm handoff did not switch to row-2 after SlowWarmDelay: active=%q", scope.ActiveID())
	}

	// 3. Pointer enters interactive card and clicks its action button; Scope.Close inside OnClick settles cleanly.
	actBounds, ok := h.Find("Open family row-2")
	if !ok {
		t.Fatal("missing interactive action button inside open card")
	}
	actPt := ui.Point{X: actBounds.X + actBounds.W/2, Y: actBounds.Y + actBounds.H/2}
	h.MoveTo(actPt)
	h.Frame()
	if !scope.Open() {
		t.Fatal("interactive card closed while pointer moved onto its button")
	}
	h.ClickAt(actPt)
	h.Frame()
	if clicks != 1 || scope.Open() {
		t.Fatalf("in-card button click failed or failed to close scope: clicks=%d open=%v", clicks, scope.Open())
	}
	h.Advance(time.Second)
	if h.FrameRequested() {
		t.Fatal("closed interactive hover card kept requesting frames")
	}
}

func TestInteractiveHoverCardKeepsFocusAndRestoresOnEscape(t *testing.T) {
	var scope hovercard.Scope
	h := testkit.New(t, func() {
		ui.Box().Style(
			s.Width(s.Percent(100)),
			s.Height(s.Percent(100)),
			s.Padding(24),
		).Children(func() {
			anchor := ui.Button("Session row").Key("anchor")
			hovercard.HoverCard(anchor, hovercard.Options{
				ID:          "session-row",
				Scope:       &scope,
				Placement:   hovercard.EndStart,
				OpenDelay:   hovercard.SlowOpenDelay,
				Interactive: true,
				Label:       prop.Str("Session details"),
			}, func() {
				ui.Button("Inspect family").Key("panel-btn")
			})
		})
	}, testkit.WithSize(720, 260), testkit.WithReduceMotion(true))

	moveToHoverTrigger(t, h, "Session row")
	h.Advance(hovercard.SlowOpenDelay + 20*time.Millisecond)
	if !scope.Open() {
		t.Fatal("interactive hover card failed to open")
	}
	// Click inside card button without closing Scope, focusing it, then move pointer away.
	btn, ok := h.Find("Inspect family")
	if !ok {
		t.Fatal("missing Inspect family button")
	}
	h.ClickAt(ui.Point{X: btn.X + btn.W/2, Y: btn.Y + btn.H/2})
	h.MoveTo(ui.Point{X: 680, Y: 220})
	h.Advance(hovercard.DefaultCloseDelay + 100*time.Millisecond)
	if !scope.Open() {
		t.Fatal("interactive hover card dismissed while keyboard focus remained inside panel")
	}

	// Pressing Escape dismisses, settles with zero pending frames, and returns focus to anchor.
	h.Key(0, ui.KeyEscape)
	h.Frame()
	h.Advance(time.Second)
	if scope.Open() || h.FrameRequested() {
		t.Fatalf("Escape did not settle interactive hover card: open=%v pending=%v", scope.Open(), h.FrameRequested())
	}
	anchorInfo, ok := h.AccessByRole(ui.RoleButton, "Session row")
	if !ok || !anchorInfo.Focused {
		t.Fatalf("Escape did not restore focus to anchor trigger: found=%v focused=%v", ok, anchorInfo.Focused)
	}

	// Re-open via hover and verify clicking outside dismisses cleanly.
	h.MoveTo(ui.Point{X: 680, Y: 220})
	h.Frame()
	moveToHoverTrigger(t, h, "Session row")
	h.Advance(hovercard.SlowOpenDelay + 20*time.Millisecond)
	if !scope.Open() {
		t.Fatal("interactive hover card failed to re-open after Escape")
	}
	card := h.MustAccessByRole(ui.RoleDialog, "Session details")
	bounds := ui.Rect{
		X: min(anchorInfo.Bounds.X, card.Bounds.X),
		Y: min(anchorInfo.Bounds.Y, card.Bounds.Y),
		W: max(anchorInfo.Bounds.X+anchorInfo.Bounds.W, card.Bounds.X+card.Bounds.W) - min(anchorInfo.Bounds.X, card.Bounds.X),
		H: max(anchorInfo.Bounds.Y+anchorInfo.Bounds.H, card.Bounds.Y+card.Bounds.H) - min(anchorInfo.Bounds.Y, card.Bounds.Y),
	}
	h.ClickOutside(bounds)
	h.Frame()
	h.Advance(time.Second)
	if scope.Open() || h.FrameRequested() {
		t.Fatalf("clicking outside did not dismiss and settle interactive card: open=%v pending=%v", scope.Open(), h.FrameRequested())
	}
}

func TestInteractiveScopePanelFocus(t *testing.T) {
	for _, dismiss := range []bool{false, true} {
		var scope hovercard.Scope
		var changes []bool
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(24), s.Gap(24)).Children(func() {
				for _, id := range []string{"first", "second"} {
					anchor := ui.Button(id)
					hovercard.HoverCard(anchor, hovercard.Options{
						ID: id, Scope: &scope, Placement: hovercard.EndStart,
						Interactive: true, Label: prop.Str("Details"),
						OnOpenChange: func(on bool) { changes = append(changes, on) },
					}, func() { ui.Button("Inspect") })
				}
			})
		}, testkit.WithSize(720, 300), testkit.WithReduceMotion(true))
		h.Key(0, ui.KeyTab)
		h.SettleFrames(2)
		h.MustFocus("Inspect")
		h.Frame()
		if dismiss {
			scope.Dismiss()
			h.SettleFrames(3)
			if scope.Open() || len(changes) != 2 || changes[1] {
				t.Errorf("dismiss: %q %v", scope.ActiveID(), changes)
			}
		} else {
			moveToHoverTrigger(t, h, "second")
			h.Advance(time.Second)
			if scope.ActiveID() != "first" || !h.Focused("Inspect") || len(changes) != 1 {
				t.Errorf("hover: %q %v", scope.ActiveID(), changes)
			}
		}
	}
}

func TestInteractiveDismissRespectsHostFocus(t *testing.T) {
	var scope hovercard.Scope
	var detail ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(24)).Children(func() {
			hovercard.HoverCard(ui.Button("Anchor"), hovercard.Options{
				Scope: &scope, Interactive: true, Placement: hovercard.EndStart,
			}, func() {
				ui.Button("Inspect").OnClick(func() {
					detail.Focus()
					scope.Dismiss()
				})
			})
			detail = ui.Button("Detail")
		})
	}, testkit.WithSize(620, 300), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.MustFocus("Inspect")
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(3)
	if !detail.Focused() || scope.Open() {
		t.Fatal("dismissal displaced the host focus")
	}
}

func TestInteractiveCardChildFocus(t *testing.T) {
	for _, mode := range []string{"select", "tip", "keep", "dismiss"} {
		t.Run(mode, func(t *testing.T) {
			var scope hovercard.Scope
			value := ui.NewSignal("")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(24), s.Align(s.Start)).Children(func() {
					anchor := ui.Button("Details")
					hovercard.HoverCard(anchor, hovercard.Options{Scope: &scope, Interactive: true, Label: prop.Str("Preview")}, func() {
						if mode == "tip" || mode == "keep" {
							helptip.HelpTip(helptip.Options{KeepFocus: mode == "keep", Label: prop.Str("Help"), Markdown: prop.Str("Information"), Footer: &helptip.Action{Label: "Inside", OnClick: func() {}}})
							return
						}
						picker.Select(value, []picker.SelectOption{{ID: "a", Label: "Alpha"}}, picker.SelectOptions{Label: prop.Str("Model"), PopupSearch: true, Query: ui.NewSignal(""), SearchPlaceholder: prop.Str("Find")})
					})
				})
			}, testkit.WithSize(800, 600))
			moveToHoverTrigger(t, h, "Details")
			h.Advance(time.Second)
			h.Advance(time.Second)
			if mode == "tip" || mode == "keep" {
				if err := h.Click("Help"); err != nil {
					t.Fatal(err)
				}
				if err := h.Focus("Inside"); err != nil {
					t.Fatal(err)
				}
			} else {
				h.ClickAt(h.MustAccessByRole(ui.RolePopUpButton, "Model").Bounds.Center())
				h.Frame()
				if !h.Focused("Find") {
					t.Fatalf("missing search focus %v", h.Texts())
				}
			}
			h.MoveTo(ui.Point{X: 780, Y: 570})
			if mode == "dismiss" {
				scope.Dismiss()
				h.Frame()
				h.Key(0, ui.KeyEnter)
				if value.Peek() != "" {
					t.Fatal("submitted during exit")
				}
				return
			}
			h.Advance(180 * time.Millisecond)
			if !scope.Open() {
				h.Key(0, ui.KeyEnter)
				t.Fatalf("closed with child focused, committed %q", value.Peek())
			}
			h.Key(0, ui.KeyEscape)
			if h.HasText("Inside") || h.HasText("Alpha") {
				t.Fatal("child did not close")
			}
			h.ClickAt(h.MustFind("Details").Center())
			h.Advance(time.Second)
			if scope.Open() {
				t.Fatal("parent no longer dismisses")
			}
		})
	}
}

func TestInteractiveCardRetiredFocus(t *testing.T) {
	for _, mode := range []string{"button", "popup", "sibling", "other-focus"} {
		t.Run(mode, func(t *testing.T) {
			var scope hovercard.Scope
			var c *ui.Context
			var unrelated ui.Element
			show := ui.NewSignal(true)
			h := testkit.New(t, func() {
				c = ui.Current()
				ui.Column().Style(s.Padding(24), s.Gap(16), s.Align(s.Start)).Children(func() {
					o := hovercard.Options{Interactive: true, Scope: &scope, Placement: hovercard.EndStart}
					hovercard.HoverCard(ui.Button("Details"), o, func() {
						ui.Box().Style(s.Width(220), s.Height(100)).Children(func() {
							ui.Show(show, func() {
								if mode == "popup" {
									picker.Select(ui.NewSignal(""), []picker.SelectOption{{ID: "a", Label: "Alpha"}}, picker.SelectOptions{Label: prop.Str("Model"), PopupSearch: true, Query: ui.NewSignal(""), SearchPlaceholder: prop.Str("Find")})
								} else {
									ui.Button("Save").OnClick(func() {
										show.Set(false)
										if mode == "other-focus" {
											ui.Flush()
											unrelated.Focus()
										}
									})
								}
							})
						})
					})
					other := ui.Button("Other")
					hovercard.HoverCard(other, o, func() { ui.Text("Next") })
					if mode == "other-focus" {
						ui.AttachTo(other, ui.Placement{Side: ui.SideBottom}, func(panel ui.Element) { panel.Children(func() { unrelated = ui.Button("Outside") }) })
					}
				})
			}, testkit.WithSize(820, 620), testkit.WithReduceMotion(true))
			moveToHoverTrigger(t, h, "Details")
			h.Advance(time.Second)
			if mode == "popup" {
				h.ClickAt(h.MustAccessByRole(ui.RolePopUpButton, "Model").Bounds.Center())
				h.Frame()
				if !h.Focused("Find") {
					t.Fatal("missing popup focus")
				}
				h.MoveTo(ui.Point{X: 790, Y: 580})
				h.Advance(time.Second)
				if !scope.Open() {
					t.Fatal("lost attached focus")
				}
				show.Set(false)
			} else {
				h.MustFocus("Save")
				h.MustClick("Save")
			}
			h.SettleFrames(3)
			if mode == "other-focus" {
				if !h.Focused("Outside") {
					t.Fatal("missing unrelated focus")
				}
			} else if c.FocusInOverlay() || show.Peek() {
				t.Fatal("focus was not retired")
			}
			if mode != "popup" {
				h.Advance(time.Second)
				if !scope.Open() {
					t.Fatal("closed under pointer")
				}
				if mode == "sibling" {
					moveToHoverTrigger(t, h, "Other")
					h.Advance(time.Second)
					if !h.HasText("Next") {
						t.Fatal("sibling blocked")
					}
					return
				}
				h.MoveTo(ui.Point{X: 790, Y: 580})
			}
			h.Advance(time.Second)
			if scope.Open() {
				t.Fatal("retired focus blocked close")
			}
		})
	}
}

func TestInteractiveCardKeepFocusExit(t *testing.T) {
	var scope hovercard.Scope
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(24), s.Align(s.Start)).Children(func() {
			hovercard.HoverCard(ui.Button("Details"), hovercard.Options{Scope: &scope, Interactive: true}, func() {
				helptip.HelpTip(helptip.Options{KeepFocus: true, Label: prop.Str("Help"), Markdown: prop.Str("Information"), Footer: &helptip.Action{Label: "Inside", OnClick: func() { calls++ }}})
			})
		})
	}, testkit.WithSize(800, 600))
	moveToHoverTrigger(t, h, "Details")
	h.Advance(time.Second)
	h.Advance(time.Second)
	h.MustClick("Help")
	h.Advance(100 * time.Millisecond)
	b, ok := h.Find("Inside")
	if !ok || !scope.Open() {
		t.Fatal("missing child")
	}
	h.MoveTo(ui.Point{X: 780, Y: 570})
	h.Advance(hovercard.DefaultCloseDelay + 10*time.Millisecond)
	if scope.Open() {
		t.Fatal("parent did not start exit")
	}
	h.ClickAt(b.Center())
	if calls != 0 {
		t.Fatal("submitted during exit")
	}
}

func TestInteractiveCardAttachedTipRelease(t *testing.T) {
	for _, mode := range []string{"direct", "nested"} {
		t.Run(mode, func(t *testing.T) {
			var outer, inner hovercard.Scope
			var c *ui.Context
			open := ui.NewSignal(false)
			h := testkit.New(t, func() {
				c = ui.Current()
				ui.Column().Style(s.Padding(24), s.Align(s.Start)).Children(func() {
					tip := func() {
						helptip.HelpTip(helptip.Options{KeepFocus: true, Open: open, Label: prop.Str("Help"), Markdown: prop.Str("Information"), Footer: &helptip.Action{Label: "Inside", OnClick: func() {}}})
					}
					hovercard.HoverCard(ui.Button("Details"), hovercard.Options{Interactive: true, Scope: &outer, OpenDelay: -1, Placement: hovercard.EndStart}, func() {
						if mode == "nested" {
							hovercard.HoverCard(ui.Button("More"), hovercard.Options{Interactive: true, Scope: &inner, OpenDelay: -1, Placement: hovercard.EndStart}, tip)
						} else {
							tip()
						}
					})
					hovercard.HoverCard(ui.Button("Sibling"), hovercard.Options{Scope: &outer, OpenDelay: -1}, func() { ui.Text("Another") })
				})
			}, testkit.WithSize(1100, 670), testkit.WithReduceMotion(true))
			moveToHoverTrigger(t, h, "Details")
			if mode == "nested" {
				moveToHoverTrigger(t, h, "More")
			}
			if c.FocusInOverlay() {
				t.Fatal("unexpected initial focus")
			}
			h.MustClick("Help")
			h.MustFocus("Inside")
			moveToHoverTrigger(t, h, "Sibling")
			h.Advance(time.Second)
			h.MoveTo(ui.Point{X: 1080, Y: 640})
			h.Advance(time.Second)
			if !outer.Open() || mode == "nested" && !inner.Open() || !h.Focused("Inside") {
				t.Fatal("attached focus did not hold all cards")
			}
			open.Set(false)
			h.SettleFrames(3)
			if c.FocusInOverlay() || h.HasText("Inside") {
				t.Fatal("child did not release focus")
			}
			h.Advance(hovercard.DefaultCloseDelay / 2)
			if !outer.Open() || mode == "nested" && !inner.Open() {
				t.Fatal("lost close delay")
			}
			h.Advance(time.Second)
			h.Advance(time.Second)
			if outer.Open() || inner.Open() {
				t.Fatal("card held after retiring child")
			}
		})
	}
}

func TestDismissSearchSnapshot(t *testing.T) {
	for _, mode := range []string{"shortcut", "direct", "disabled", "restore"} {
		t.Run(mode, func(t *testing.T) {
			disabled := ui.NewSignal(false)
			var scope hovercard.Scope
			var next ui.Element
			query, value := ui.NewSignal(""), ui.NewSignal("")
			var saved []string
			var returns int
			h := testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyF4, scope.Dismiss)
				ui.Column().Style(s.Padding(24), s.Align(s.Start)).Children(func() {
					anchor := ui.Button("Show").OnFocus(func(on bool) {
						if on {
							returns++
						}
					})
					hovercard.HoverCard(anchor, hovercard.Options{
						Scope: &scope, Interactive: true, OpenDelay: -1, Disabled: disabled.Get,
						OnOpenChange: func(on bool) {
							if !on {
								saved = append(saved, query.Peek())
								switch mode {
								case "disabled":
									disabled.Set(true)
								case "shortcut", "direct":
									next.Focus()
								}
							}
						},
					}, func() {
						picker.Select(value, []picker.SelectOption{{ID: "a", Label: "Alpha"}}, picker.SelectOptions{
							Label: prop.Str("Model"), PopupSearch: true, Query: query, SearchPlaceholder: prop.Str("Find"),
						})
					})
					next = ui.Button("Next")
				})
			}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
			moveToHoverTrigger(t, h, "Show")
			h.Advance(time.Second)
			h.ClickAt(h.MustAccessByRole(ui.RolePopUpButton, "Model").Bounds.Center())
			h.SettleFrames(2)
			h.Type("Al")
			if query.Peek() != "Al" {
				t.Fatal("query not updated")
			}
			wantReturns := returns
			if mode == "direct" || mode == "restore" {
				scope.Dismiss()
			} else {
				h.Key(0, ui.KeyF4)
			}
			h.SettleFrames(2)
			if mode == "restore" {
				wantReturns++
			}
			if scope.Open() || next.Focused() != (mode == "shortcut" || mode == "direct") || h.Focused("Show") != (mode == "restore") || len(saved) != 1 || saved[0] != "Al" || returns != wantReturns {
				t.Fatalf("open=%v next=%v saved=%q returns=%d want=%d", scope.Open(), next.Focused(), saved, returns, wantReturns)
			}
		})
	}
}

func TestDismissWhileReturningToAnchor(t *testing.T) {
	for _, mode := range []string{"direct", "host"} {
		t.Run(mode, func(t *testing.T) {
			var scope hovercard.Scope
			h := testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyF4, scope.Dismiss)
				ui.Column().Style(s.Padding(24)).Children(func() {
					anchor := ui.Button("Show")
					hovercard.HoverCard(anchor, hovercard.Options{
						Scope: &scope, Interactive: true,
						OnOpenChange: func(on bool) {
							if !on && mode == "host" {
								anchor.Focus()
							}
						},
					}, func() { ui.Button("Inspect") })
				})
			}, testkit.WithSize(680, 420), testkit.WithReduceMotion(true))
			h.Key(0, ui.KeyTab)
			h.MustFocus("Inspect")
			if mode == "direct" {
				scope.Dismiss()
			} else {
				h.Key(0, ui.KeyF4)
			}
			h.SetWindowActive(false)
			h.SetWindowActive(true)
			h.SettleFrames(3)
			if scope.Open() || !h.Focused("Show") {
				t.Errorf("open=%t anchor focused=%t", scope.Open(), h.Focused("Show"))
			}
		})
	}
}
