package inlineedit_test

import (
	"math"
	"strings"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/inlineedit"
)

func TestReadProposalInContext(t *testing.T) {
	const doc = "前文旧词。\n\n下一段。"
	for _, tc := range []struct {
		name, replacement, want string
		embedded                bool
	}{
		{"fragment", "新句", "前文新句。\n\n下一段。", false},
		{"embedded", "新句", "前文新句。\n\n下一段。", true},
		{"delete", "", "前文。\n\n下一段。", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s inlineedit.State
			selectText(t, &s, doc, 2, 4)
			resolve(t, &s, begin(t, &s), tc.replacement)
			proposal := s.Proposal()
			source := ui.NewSignal(doc)
			var accepted []inlineedit.Change
			h := testkit.New(t, func() {
				inlineedit.View(&s, source, inlineedit.Options{
					Embedded:  tc.embedded,
					OnRequest: func(inlineedit.Request) {},
					OnAccept:  func(c inlineedit.Change) { accepted = append(accepted, c) },
				})
			}, testkit.WithSize(620, 500), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.MustClick("Read revision")
			if !h.HasText(tc.want) || s.Proposal() != proposal || source.Peek() != doc || len(accepted) != 0 {
				t.Fatal("reading changed the proposal or lost its exact context")
			}
			if _, ok := h.AccessByRole(ui.RoleDeletion, "旧词"); ok {
				t.Fatal("hidden deletion is still announced")
			}
			h.MustClick("Show edits")
			if _, ok := h.AccessByRole(ui.RoleDeletion, "旧词"); !ok {
				t.Fatal("missing restored deletion")
			}
			h.MustClick("Read revision")
			h.MustClick("Try again")
			h.Key(0, ui.KeyEscape)
			if s.Phase() != inlineedit.Review || !h.HasText(tc.want) || s.Proposal() != proposal {
				t.Fatal("stopping retry lost reading position")
			}
			if tc.embedded {
				h.Key(0, ui.KeyEnter)
				if len(accepted) != 1 || accepted[0].After != tc.want {
					t.Fatalf("accepted %+v", accepted)
				}
				return
			}
			h.ClickOutside(h.MustAccessByRole(ui.RoleButton, "Show edits").Bounds)
			h.Frame()
			if s.Phase() != inlineedit.Idle || s.Proposal() != nil || len(accepted) != 0 || !h.HasText(doc) {
				t.Fatal("outside click did not discard the revision")
			}
		})
	}
}

func TestReviewClearsFollowingTextAndPreviousActions(t *testing.T) {
	for _, tc := range []struct {
		name, replacement, caption string
		width                      float32
	}{
		{"rewrite", "New", "", 520},
		{"delete", "", "", 520},
		{"wrapped presets", "", "", 340},
		{"narrow", "", "", 260},
		{"custom action", "New", "Apply this suggestion to the document", 340},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkActionPlacement(t, tc.width, tc.replacement, tc.caption)
		})
	}
}

func checkActionPlacement(t *testing.T, width float32, replacement, caption string) {
	const rest = ".\n\nRead this next.\n\nAnd this."
	const doc = "Old" + rest
	action := caption
	if action == "" {
		action = "Accept"
		if replacement == "" {
			action = "Delete selection"
		}
	}
	for _, placement := range []inlineedit.BarPlacement{inlineedit.PlacementAbove, inlineedit.PlacementBelow, inlineedit.PlacementAuto} {
		var s inlineedit.State
		selectText(t, &s, doc, 0, 3)
		var request inlineedit.Request
		h := testkit.New(t, func() {
			ui.Column().Style(st.Width(width), st.PaddingTop(240)).Children(func() {
				inlineedit.View(&s, doc, inlineedit.Options{
					Placement: placement,
					Labels:    inlineedit.Labels{Accept: caption},
					OnRequest: func(r inlineedit.Request) { request = r },
					OnAccept:  func(inlineedit.Change) { t.Fatal("unexpected acceptance") },
				})
			})
		}, testkit.WithSize(620, 680), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		button := func(label string) ui.Rect { return h.MustAccessByRole(ui.RoleButton, label).Bounds }
		preset := button("Make shorter")
		grammar := button("Fix grammar")
		formal := button("More formal")
		h.MustClick("Make shorter")
		stop := button("Stop")
		original, ok := h.Find(doc)
		if !ok || !original.Intersect(h.MustAccessByRole(ui.RolePopup, "").Bounds).Empty() {
			t.Errorf("placement %v: generation obscures the following text", placement)
		}
		resolve(t, &s, request, replacement)
		h.SettleFrames(2)
		accept := button(action)
		if accept.Empty() {
			t.Fatalf("placement %v: %q has no target", placement, action)
		}
		for _, prev := range []ui.Rect{preset, grammar, formal, stop, button("Try again")} {
			if prev.W < prev.H {
				t.Errorf("placement %v: previous action collapsed to %+v", placement, prev)
			}
			if !accept.Intersect(prev).Empty() {
				t.Errorf("placement %v: %q %+v overlaps earlier action %+v", placement, action, accept, prev)
			}
		}
		body, ok := h.Find("Old" + replacement + rest)
		panel := h.MustAccessByRole(ui.RolePopup, "").Bounds
		if !ok || (placement == inlineedit.PlacementAbove && panel.Y+panel.H > body.Y) || (placement != inlineedit.PlacementAbove && panel.Y < body.Y+body.H) {
			t.Errorf("placement %v: panel %+v obscures prose %+v", placement, panel, body)
		}
		h.MoveTo(accept.Center())
		h.Advance(time.Second)
		_, hint := h.AccessByRole(ui.RoleTooltip, action)
		if width == 520 && hint || caption != "" && !hint {
			t.Errorf("placement %v: unexpected tooltip visibility for %q at width %v: %v", placement, action, width, hint)
		}
	}
}

func TestReadingModeEndsWithSelection(t *testing.T) {
	var f actionFixture
	selectText(t, &f.state, actionDocument, 0, 5)
	resolve(t, &f.state, begin(t, &f.state), "Short")
	tt := f.tester(t, false)
	if err := tt.Click("Read revision"); err != nil {
		t.Fatal(err)
	}
	selectText(t, &f.state, actionDocument, 6, 12)
	resolve(t, &f.state, begin(t, &f.state), "last")
	tt.Frame()
	if !tt.HasText("Read revision") || !tt.HasText("First secondlast") {
		t.Fatal("new selection inherited the previous reading mode")
	}
	if err := tt.Click("Read revision"); err != nil {
		t.Fatal(err)
	}
	f.source.Set("Updated")
	tt.Frame()
	if f.state.Phase() != inlineedit.Idle || !tt.HasText("Updated") || len(f.changes) != 0 {
		t.Fatal("source replacement retained the review")
	}
}

func TestReadWholeDocumentDeletion(t *testing.T) {
	var f actionFixture
	selectText(t, &f.state, actionDocument, 0, len(actionDocument))
	resolve(t, &f.state, begin(t, &f.state), "")
	tt := f.tester(t, false)
	if err := tt.Click("Read revision"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasText(actionDocument) || len(f.changes) != 0 {
		t.Fatal("deletion preview did not clear only the displayed text")
	}
	if err := tt.Click("Delete selection"); err != nil {
		t.Fatal(err)
	}
	if len(f.changes) != 1 || f.changes[0].After != "" {
		t.Fatalf("accepted %+v", f.changes)
	}
}

func TestResolvedRetryStartsWithChanges(t *testing.T) {
	for _, intermediate := range []string{"changed", "unchanged", "failed"} {
		t.Run(intermediate, func(t *testing.T) {
			var f actionFixture
			selectText(t, &f.state, actionDocument, 0, 5)
			resolve(t, &f.state, begin(t, &f.state), "One")
			tt := f.tester(t, false)
			click := func(label string) {
				t.Helper()
				if err := tt.Click(label); err != nil {
					t.Fatal(err)
				}
			}
			click("Read revision")
			click("Try again")
			switch intermediate {
			case "unchanged":
				resolve(t, &f.state, f.requests[0], "First")
				tt.Frame()
				if !tt.Focused("Try again") || tt.HasText("Show edits") {
					t.Fatal("unchanged result did not promote retry")
				}
				click("Try again")
			case "failed":
				if !f.state.Fail(f.requests[0], "Failed") {
					t.Fatal("failed reply rejected")
				}
				tt.Frame()
				if !tt.HasText("One second") || !tt.HasText("Show edits") {
					t.Fatal("failure lost the previous revision")
				}
				click("Try again")
			}
			resolve(t, &f.state, f.requests[len(f.requests)-1], "Next")
			tt.Frame()
			_, del := tt.AccessByRole(ui.RoleDeletion, "First")
			_, ins := tt.AccessByRole(ui.RoleInsertion, "Next")
			if !del || !ins || !tt.HasText("Read revision") || len(f.changes) != 0 {
				t.Fatal("new proposal inherited the previous reading mode")
			}
		})
	}
}

func TestEditingDeletionKeepsContextWhileWaiting(t *testing.T) {
	var f actionFixture
	selectText(t, &f.state, actionDocument, 0, len(actionDocument))
	resolve(t, &f.state, begin(t, &f.state), "")
	tt := f.tester(t, false)
	for _, action := range []string{"Read revision", "Edit instruction", "Make shorter"} {
		if err := tt.Click(action); err != nil {
			t.Fatal(err)
		}
	}
	if !tt.Focused("Stop") || !tt.HasText(actionDocument) {
		t.Fatal("waiting for a rewrite hid the entire selection")
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.HasText("Show edits") || !tt.HasText("Delete selection") || tt.HasText(actionDocument) {
		t.Fatal("stopping did not restore the deletion preview")
	}
}

func TestLargeProseLeavesRoomForActions(t *testing.T) {
	const doc = "First.\nOld.\nThird.\nFourth.\nFifth.\nSixth.\nMore.\nEnd."
	for _, size := range []float32{28, 36} {
		var s inlineedit.State
		selectText(t, &s, doc, 7, 10)
		h := testkit.New(t, func() {
			ui.ScrollView().Style(st.Width(st.Fill), st.Height(st.Fill)).Children(func() {
				inlineedit.View(&s, doc, inlineedit.Options{FontSize: size, OnRequest: func(inlineedit.Request) {}, OnAccept: func(inlineedit.Change) {}}).Style(st.Shrink(0))
			})
		}, testkit.WithSize(620, 500), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		check := func(labels ...string) {
			t.Helper()
			h.SettleFrames(3)
			panel := h.MustAccessByRole(ui.RolePopup, "").Bounds
			for _, label := range labels {
				b := h.MustAccessNamed(label)
				if b.Offscreen || b.Bounds.Y < panel.Y || b.Bounds.Y+b.Bounds.H > panel.Y+panel.H || b.Bounds.Empty() {
					t.Errorf("size %g: %s %+v clipped by panel %+v", size, label, b.Bounds, panel)
				}
			}
		}
		check("Rewrite instruction", "Make shorter", "More formal")
		h.Resize(620, 420)
		check("Rewrite instruction", "Make shorter", "More formal")
		resolve(t, &s, begin(t, &s), "New")
		check("Edit instruction", "Accept", "Read revision")
	}
}

func TestLongActionLabelsFitPanel(t *testing.T) {
	const suffix = " with an unusually long caption that cannot fit the entire row"
	var s inlineedit.State
	var req inlineedit.Request
	selectText(t, &s, actionDocument, 0, 5)
	labels := inlineedit.Labels{Edit: "Edit" + suffix, Stop: "Stop" + suffix, Generating: "Generating" + suffix, Retry: "Retry" + suffix, Discard: "Discard" + suffix, Accept: "Accept" + suffix}
	h := testkit.New(t, func() {
		ui.Column().Style(st.Width(260)).Children(func() {
			inlineedit.View(&s, actionDocument, inlineedit.Options{Labels: labels, Presets: []inlineedit.Preset{{Label: "Preset" + suffix, Instruction: "Rewrite"}}, OnRequest: func(r inlineedit.Request) { req = r }, OnAccept: func(inlineedit.Change) {}})
		})
	}, testkit.WithSize(360, 720), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	check := func(label string) {
		t.Helper()
		panel := h.MustAccessByRole(ui.RolePopup, "").Bounds
		b := h.MustAccessByRole(ui.RoleButton, label)
		if b.Bounds.Empty() || b.Bounds.X < panel.X || b.Bounds.X+b.Bounds.W > panel.X+panel.W || b.Description != "" {
			t.Errorf("%q bounds %+v in panel %+v, description %q", label, b.Bounds, panel, b.Description)
		}
		h.MoveTo(b.Bounds.Center())
		h.Advance(time.Second)
		if _, ok := h.AccessByRole(ui.RoleTooltip, label); !ok {
			t.Errorf("missing tooltip for %q", label)
		}
	}
	check("Preset" + suffix)
	h.MustClick("Preset" + suffix)
	check(labels.Stop)
	status := h.MustAccessByRole(ui.RoleStatus, labels.Generating)
	if status.Bounds.Empty() || !status.Bounds.Intersect(h.MustAccessNamed(labels.Stop).Bounds).Empty() {
		t.Fatalf("status and stop target overlap or collapse: %+v", status.Bounds)
	}
	h.MoveTo(status.Bounds.Center())
	h.Advance(time.Second)
	h.MustAccessByRole(ui.RoleTooltip, labels.Generating)
	resolve(t, &s, req, "New")
	h.SettleFrames(2)
	for _, label := range []string{labels.Edit, labels.Retry, labels.Discard, labels.Accept} {
		check(label)
	}
	h.MustClick("Read revision")
	h.MustClick("Show edits")
	h.MustClick(labels.Discard)
	if s.Phase() != inlineedit.Idle {
		t.Fatal("clipped discard did not close the review")
	}
}

func TestDeletionPreviewScrollTracksCaret(t *testing.T) {
	doc := "Remove\n" + strings.Repeat("Next\n", 40)
	var s inlineedit.State
	selectText(t, &s, doc, 0, 7)
	resolve(t, &s, begin(t, &s), "")
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().Style(st.Width(st.Fill), st.Height(st.Fill)).TrackScroll(scroll).Children(func() {
			inlineedit.View(&s, doc, inlineedit.Options{OnAccept: func(inlineedit.Change) { t.Fatal("unexpected acceptance") }}).Style(st.Shrink(0))
		})
	}, testkit.WithSize(620, 500), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Read revision")
	scroll.ScrollTo(0, 50)
	h.Frame()
	if _, shown := h.AccessByRole(ui.RolePopup, ""); shown || s.Phase() != inlineedit.Review {
		t.Fatal("scrolling past deletion did not suspend just the panel")
	}
	scroll.ScrollTo(0, 0)
	h.Frame()
	h.MustAccessNamed("Show edits")
}

func TestRTLDeletionPreviewTracksCaret(t *testing.T) {
	const doc = "مرحبا بكم جميعا"
	var s inlineedit.State
	selectText(t, &s, doc, 6, 9)
	h := testkit.New(t, func() {
		inlineedit.View(&s, doc, inlineedit.Options{OnAccept: func(inlineedit.Change) {}})
	}, testkit.WithSize(820, 500), testkit.WithReduceMotion(true))
	h.SetDirection(ui.RightToLeft)
	h.SetLocale("en")
	right := func() float32 {
		h.SettleFrames(2)
		b := h.MustAccessByRole(ui.RolePopup, "").Bounds
		return b.X + b.W
	}
	// Compare unpadded text at the same offset. The inline diff adds padding.
	before := right()
	resolve(t, &s, begin(t, &s), "")
	h.SettleFrames(2)
	h.MustClick("Read revision")
	if after := right(); math.Abs(float64(after-before)) > .5 {
		t.Fatalf("RTL deletion moved caret edge from %g to %g", before, after)
	}
}

func TestEmbeddedPresetRepeatCannotAccept(t *testing.T) {
	var s inlineedit.State
	selectText(t, &s, "Old", 0, 3)
	h := testkit.New(t, func() {
		ui.Column().Style(st.Width(380)).Children(func() {
			inlineedit.View(&s, "Old", inlineedit.Options{
				Embedded:  true,
				OnRequest: func(r inlineedit.Request) { resolve(t, &s, r, "") },
				OnAccept:  func(inlineedit.Change) { t.Error("repeat click accepted deletion") },
			})
		})
	}, testkit.WithSize(620, 680), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	preset := h.MustAccessNamed("More formal").Bounds
	h.ClickAt(preset.Center())
	h.SettleFrames(2)
	if b := h.MustAccessNamed("Delete selection").Bounds; !b.Intersect(preset).Empty() {
		t.Errorf("delete %v overlaps preset %v", b, preset)
	}
	h.ClickAt(preset.Center())
}

func TestStopRespectsHostFocus(t *testing.T) {
	for _, how := range []string{"host", "cancel", "request", "request stop", "posted stop", "posted resolve"} {
		t.Run(how, func(t *testing.T) {
			var s inlineedit.State
			selectText(t, &s, "Old", 0, 3)
			resolve(t, &s, begin(t, &s), "")
			var host ui.Element
			var c *ui.Context
			var request inlineedit.Request
			h := testkit.New(t, func() {
				c = ui.Current()
				host = ui.TextInput(ui.NewSignal("")).Label("Host")
				inlineedit.View(&s, "Old", inlineedit.Options{
					Embedded: true,
					OnRequest: func(r inlineedit.Request) {
						request = r
						switch how {
						case "request stop":
							s.Stop()
							host.Focus()
						case "request":
							resolve(t, &s, r, "")
							host.Focus()
						}
					},
					OnCancel: func(inlineedit.Request) { host.Focus() },
					OnAccept: func(inlineedit.Change) { t.Error("host key accepted deletion") },
				})
			}, testkit.WithSize(620, 680), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.MustClick("Try again")
			switch how {
			case "host":
				host.Focus()
				h.Frame()
				s.Stop()
			case "cancel":
				h.MustClick("Stop")
			case "posted stop", "posted resolve":
				c.Post(func() {
					if how == "posted stop" {
						s.Stop()
					} else {
						resolve(t, &s, request, "")
					}
					host.Focus()
				})
			}
			h.SettleFrames(2)
			if !h.Focused("Host") {
				t.Error("host lost focus")
			}
			h.Key(0, ui.KeyEnter)
		})
	}
}

func TestTallSelectionKeepsReviewVisible(t *testing.T) {
	doc := strings.Repeat("Line\n", 40)
	var s inlineedit.State
	selectText(t, &s, doc, 0, len(doc))
	resolve(t, &s, begin(t, &s), "New")
	h := testkit.New(t, func() {
		ui.ScrollView().Style(st.Size(st.Fill)).Children(func() {
			inlineedit.View(&s, doc, inlineedit.Options{OnAccept: func(inlineedit.Change) {}}).Style(st.Shrink(0))
		})
	}, testkit.WithSize(600, 440), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)
	b := h.MustAccessNamed("Accept")
	if b.Bounds.Empty() || b.Offscreen || h.MustAccessByRole(ui.RolePopup, "").Bounds.Empty() {
		t.Fatalf("invisible review action %v, focused %v", b.Bounds, b.Focused)
	}
}

func TestReviewFollowsScrolledTailSelection(t *testing.T) {
	prefix := strings.Repeat("Before\n", 12)
	doc := prefix + strings.Repeat("Line\n", 39) + "Last"
	var s inlineedit.State
	selectText(t, &s, doc, len(prefix), len(doc))
	resolve(t, &s, begin(t, &s), "New")
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().Style(st.Size(st.Fill)).TrackScroll(scroll).Children(func() {
			inlineedit.View(&s, doc, inlineedit.Options{OnAccept: func(inlineedit.Change) {}}).Style(st.Shrink(0))
		})
	}, testkit.WithSize(600, 440), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	for _, offset := range []float32{0, 360, 600, 0} {
		scroll.ScrollTo(0, offset)
		h.SettleFrames(3)
		b := h.MustAccessNamed("Accept")
		panel := h.MustAccessByRole(ui.RolePopup, "").Bounds
		if b.Bounds.Empty() || b.Offscreen || panel.Empty() {
			t.Errorf("offset %v: action %v, panel %v", offset, b.Bounds, panel)
		}
	}
}

func TestReviewClearsShortMultilineSelection(t *testing.T) {
	const doc = "One\nTwo\nThree"
	var s inlineedit.State
	selectText(t, &s, doc, 0, len(doc))
	resolve(t, &s, begin(t, &s), "New")
	h := testkit.New(t, func() {
		ui.Column().Style(st.PaddingTop(180), st.Width(550)).Children(func() {
			inlineedit.View(&s, doc, inlineedit.Options{OnAccept: func(inlineedit.Change) {}})
		})
	}, testkit.WithSize(600, 440), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)
	body, ok := h.Find(doc + "New")
	panel := h.MustAccessByRole(ui.RolePopup, "").Bounds
	if !ok || body.Empty() {
		t.Fatal("missing review passage")
	}
	if !panel.Intersect(body).Empty() {
		t.Errorf("panel %v covers passage %v", panel, body)
	}
}

func TestReviewPointerTargets(t *testing.T) {
	const doc = "First line\nSecond line\nThird line\nFourth line\nKeep this."
	for _, target := range []string{"deletion", "preview"} {
		t.Run(target, func(t *testing.T) {
			var s inlineedit.State
			selectText(t, &s, doc, 0, strings.Index(doc, "Keep"))
			resolve(t, &s, begin(t, &s), "")
			h := testkit.New(t, func() {
				inlineedit.View(&s, doc, inlineedit.Options{OnAccept: func(inlineedit.Change) { t.Fatal("unexpected acceptance") }})
			}, testkit.WithSize(620, 500), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(4)
			if target == "preview" {
				at := h.MustAccessNamed("Read revision").Bounds.Center()
				h.ClickAt(at)
				h.SettleFrames(4)
				h.MustAccessNamed("Show edits")
				h.ClickAt(at)
			} else {
				body, ok := h.Find(doc)
				if !ok {
					t.Fatal("missing deletion passage")
				}
				h.ClickAt(body.Center())
			}
			h.SettleFrames(4)
			if s.Phase() != inlineedit.Review || !h.HasText("Read revision") {
				t.Fatalf("lost review after clicking %s", target)
			}
		})
	}
}

func TestRevisionKeepsActionsOnScreen(t *testing.T) {
	var s inlineedit.State
	doc := strings.Repeat("Original line.\n", 30)
	selectText(t, &s, doc, 0, len(doc))
	resolve(t, &s, begin(t, &s), strings.Repeat("New line.\n", 26))
	h := testkit.New(t, func() {
		ui.ScrollView().Style(st.Width(st.Fill), st.Height(st.Fill)).Children(func() {
			inlineedit.View(&s, doc, inlineedit.Options{OnAccept: func(inlineedit.Change) {}}).Style(st.Shrink(0))
		})
	}, testkit.WithSize(620, 320), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Read revision")
	h.Wheel(ui.Point{X: 500, Y: 220}, 0, 260, true, 0)
	h.SettleFrames(5)
	h.Resize(620, 380)
	h.SettleFrames(3)
	h.MustClick("Show edits")
}

func TestDeletionReviewKeepsActionRow(t *testing.T) {
	const doc = "First line\nSecond line\nThird line\nFourth line\nKeep this."
	for _, mode := range []string{"floating", "embedded"} {
		t.Run(mode, func(t *testing.T) {
			var s inlineedit.State
			selectText(t, &s, doc, 0, strings.Index(doc, "Keep"))
			resolve(t, &s, begin(t, &s), "")
			source := ui.NewSignal(doc)
			h := testkit.New(t, func() {
				inlineedit.View(&s, source, inlineedit.Options{
					Embedded:  mode == "embedded",
					Labels:    inlineedit.Labels{Hint: "Ready"},
					OnRequest: func(inlineedit.Request) {},
					OnAccept:  func(c inlineedit.Change) { source.Set(c.After) },
				})
			}, testkit.WithSize(620, 520), testkit.WithReduceMotion(true), testkit.WithAppearanceOptions(theme.AppearanceOptions{}))
			h.SetLocale("en")
			h.SettleFrames(4)
			y := h.MustAccessNamed("Read revision").Bounds.Y
			h.MustClick("Read revision")
			check := func() {
				h.SettleFrames(4)
				if got := h.MustAccessNamed("Show edits").Bounds.Y; math.Abs(float64(got-y)) > 1 {
					t.Fatalf("action row moved from %v to %v", y, got)
				}
			}
			check()
			h.MustClick("Try again")
			h.Key(0, ui.KeyEscape)
			check()
			h.SetAppearanceOptions(theme.AppearanceOptions{Typography: theme.TypographyOptions{ReadingSize: 20}})
			h.SettleFrames(4)
			larger := h.MustAccessNamed("Show edits").Bounds.Y
			h.MustClick("Show edits")
			h.SettleFrames(4)
			if got := h.MustAccessNamed("Read revision").Bounds.Y; larger <= y || math.Abs(float64(got-larger)) > 1 {
				t.Fatalf("larger type moved actions from %v to %v, initial %v", larger, got, y)
			}
			h.MustClick("Read revision")
			h.MustClick("Delete selection")
			h.SettleFrames(4)
			body, hint := h.MustFind("Keep this."), h.MustFind("Ready")
			if gap := hint.Y - body.Y - body.H; gap >= body.H {
				t.Fatalf("review left a gap of %v below the revised text", gap)
			}
		})
	}
}

func TestFailedRetryKeepsProposalOnProseClick(t *testing.T) {
	var f actionFixture
	selectText(t, &f.state, actionDocument, 0, 5)
	resolve(t, &f.state, begin(t, &f.state), "Changed")
	tt := f.tester(t, false)
	f.state.SetInstruction("Shorten")
	if err := tt.Click("Try again"); err != nil {
		t.Fatal(err)
	}
	if !f.state.Fail(f.requests[0], "Failed") {
		t.Fatal("retry failed to start")
	}
	tt.Frame()
	deletion, ok := tt.AccessByRole(ui.RoleDeletion, "First")
	if !ok {
		t.Fatal("missing original text")
	}
	tt.ClickAt(deletion.Bounds.Center())
	if f.state.Phase() != inlineedit.Failed || f.state.Proposal() == nil || f.state.Instruction() != "Shorten" {
		t.Fatal("clicking the original text discarded the retry")
	}
}
