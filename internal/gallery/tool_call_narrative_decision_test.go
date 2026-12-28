package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolCallStoryVisitDecision(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, tc := range []struct {
		locale            string
		width             float32
		reduced, atBottom bool
	}{
		{"en", 780, false, false}, {"zh-Hans", 480, true, false},
		{"en", 780, false, true}, {"zh-Hans", 480, true, true},
	} {
		t.Run(tc.locale+ternaryStr(tc.atBottom, "/bottom", "/offscreen"), func(t *testing.T) {
			const height = 520
			var story toolCallStoryDemo
			var view ui.Element
			scroll := ui.NewScrollState()
			tt := newGalleryTester(t, func() {
				ui.Current().SetTheme(theme.Theme(true))
				ui.ScrollView().Ref(&view).TrackScroll(scroll).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { renderToolCallStory(&story, nil, true) })
			}, tc.width, height, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: tc.reduced}})
			tt.SetLocale(tc.locale)
			script := narrativePlayback()
			text := func(k string) string { return galleryText(tc.locale, k) }
			settle := func() {
				t.Helper()
				for range 90 {
					if !tt.FrameRequested() && !tt.Animating() {
						return
					}
					tt.Advance(time.Second / 60)
				}
				t.Fatal("decision did not settle")
			}
			visit := func(action string, keyboard bool) {
				t.Helper()
				settle()
				if scroll.Y() != 0 || scroll.MaxY() <= 0 {
					t.Fatalf("unexpected scroll at gate: %v of %v", scroll.Y(), scroll.MaxY())
				}
				wait := text("callStoryAwaitingInput")
				trigger, ok := tt.AccessByRole(ui.RoleButton, wait)
				if !ok || trigger.Disabled {
					t.Fatalf("missing action %q", wait)
				}
				if keyboard {
					if err := tt.Focus(wait); err != nil {
						t.Fatal(err)
					}
					if action == "callApprovalOnce" && tc.atBottom {
						// Wheel to the folded header without transferring keyboard focus.
						tt.Scroll(view.Bounds().Center(), 0, scroll.MaxY())
						settle()
						name := text("callGroupName") + " " + galleryText(tc.locale, "callGroupRequests", map[string]any{"count": 1}) + " " + text("callWaiting")
						head, ok := tt.AccessByRole(ui.RoleDisclosure, name)
						if !ok || head.Expanded || head.Offscreen || head.Bounds.Y+head.Bounds.H < height-2 || !tt.Focused(wait) {
							t.Fatalf("expected a folded header at the bottom and focus on the jump, got %v", head.Bounds)
						}
					}
					tt.Key(0, ui.KeyEnter)
				} else {
					tt.ClickAt(trigger.Bounds.Center())
				}
				settle()
				if action == "callApprovalOnce" {
					deny, ok := tt.AccessByRole(ui.RoleButton, text("callDeny"))
					if !ok || deny.Offscreen || deny.Bounds.H == 0 || deny.Bounds != deny.UnclippedBounds {
						t.Errorf("deny clipped: %v of %v", deny.Bounds, deny.UnclippedBounds)
					}
				}
				control, ok := tt.AccessByRole(ui.RoleButton, text(action))
				r := control.Bounds
				if !ok || control.Offscreen || r.H == 0 || r != control.UnclippedBounds || r.Y < 0 || r.Y+r.H > height || scroll.Y() == 0 || story.playing || story.decision != "" {
					t.Fatalf("decision %q not revealed safely at %v, scroll %v, decision %q", action, r, scroll.Y(), story.decision)
				}
				tt.Key(0, ui.KeyTab)
				if action == "callApprovalOnce" {
					m := inventoryMaterials[script.events[script.approval].Supplement]
					name := text("callHeadPermissionName") + " " + m.headerSummary(tc.locale) + " " + text("callWaiting")
					request, ok := tt.AccessByRole(ui.RoleDisclosure, name)
					if !ok || !request.Focused {
						t.Fatalf("Tab missed the approval disclosure %q", name)
					}
				}
				for _, item := range tt.AccessAll() {
					if item.Focused && item.Role == ui.RoleDisclosure && !item.Offscreen && item.Expanded && item.Bounds.Y < r.Y {
						return
					}
				}
				t.Fatal("Tab did not reach the expanded decision card")
			}
			advanceStory(t, tt, &story, script.events[script.question].At)
			// A locale change remounts the transcript before the queued jump.
			mustClick(t, tt, text("callStoryAwaitingInput"))
			tt.SetLocale(ternaryStr(tc.locale == "en", "zh-Hans", "en"))
			settle()
			if scroll.Y() != 0 {
				t.Fatal("a retired jump moved the new transcript")
			}
			tt.SetLocale(tc.locale)
			if tc.atBottom {
				if err := tt.Focus(text("callStoryAwaitingInput")); err != nil {
					t.Fatal(err)
				}
				tt.Key(0, ui.KeyEnter)
				tt.Key(0, ui.KeyTab)
				settle()
				if scroll.Y() != 0 || !tt.Focused(text("callStorySkipToEnd")) {
					t.Error("delayed jump overrode an explicit focus change")
				}
				view.ScrollTo(0, 0)
			}
			story.question.open.Set(false)
			tt.Frame()
			visit("callAskSend", true)
			if story.answered || ui.Untrack(func() bool {
				return story.question.answer(script.questionMaterial(tc.locale).question.steps()[0]).valid()
			}) {
				t.Fatal("navigation answered the question")
			}
			mustClick(t, tt, script.questionMaterial(tc.locale).question.Options[0].Label)
			mustClick(t, tt, text("callAskSend"))
			view.ScrollTo(0, 0)
			advanceStory(t, tt, &story, script.events[script.approval].At)
			group := story.group(script.approvalGroup)
			if tc.atBottom {
				// Folding again before the scheduled layout cancels the jump.
				mustClick(t, tt, text("callStoryAwaitingInput"))
				group.SetOpen(false)
				tt.Frame()
				settle()
				if scroll.Y() != 0 || group.IsOpen() {
					t.Fatal("a cancelled jump reopened or scrolled the group")
				}
			}
			story.approval.request.open.Set(false)
			group.SetOpen(false)
			tt.Frame()
			visit("callApprovalOnce", tc.atBottom)
			mustClick(t, tt, text("callDeny"))
			advanceToEnd(t, tt, &story)
			settle()
			if story.decision != "denied" || !tt.HasExactText(text("callDenied")) {
				t.Fatal("folded request lost its denial")
			}
		})
	}
}

func TestToolCallStoryExpandedFailureCount(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	var story toolCallStoryDemo
	story.skipToEnd()
	tt := newStoryTester(t, &story, nil, "en", 780, 4000, true, true)
	count := galleryText("en", "callGroupFailures", map[string]any{"count": 2})
	if !tt.HasExactText(count) {
		t.Fatalf("collapsed count %q missing", count)
	}
	r, found := tt.Find(count)
	if !found {
		t.Fatalf("no visible count %q", count)
	}
	tt.ClickAt(r.Center())
	if !tt.HasExactText(count) || !tt.HasText("exit 2") || !tt.HasExactText(galleryText("en", "callStoryRecordedApproval")) {
		t.Fatal("expanded group must keep its failure count and failed command")
	}
}

// Exercise a request alongside two already-arrived categories without
// changing the recorded timeline.
func TestToolCallStoryJumpRespectsNextFilter(t *testing.T) {
	script := narrativePlayback()
	var d toolCallStoryDemo
	d.ensureInit()
	d.elapsed = script.events[script.approval].At
	d.answered = true
	d.advance(script)
	g := narrativeGroup{id: script.approvalGroup, events: []int{24, 25, script.approval}, following: -1}
	group := d.group(g.id)
	text := func(k string) string { return galleryText("zh-Hans", k) }
	tt := newGalleryTester(t, func() {
		prefs := &toolCallIconSettings{}
		prefs.ensureInit()
		links := &storyDecisions{story: &d, group: group, revealApproval: ui.NewSignal(false), jumping: ui.NewSignal(false)}
		pos := ui.NewSignal(&storyProgress{elapsed: d.elapsed, transport: storyTransport{waiting: true}})
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			renderStoryToggle(pos, nil, links)
			d.renderGroup("zh-Hans", script, &g, 84, prefs, pos, links)
		})
	}, 900, 750, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	mustClick(t, tt, text("callGroupFilter_command")+" 1")
	if group.Filter() != "command" || tt.HasText(text("callApprovalOnce")) {
		t.Fatal("command filter did not hide approval")
	}
	mustClick(t, tt, text("callStoryAwaitingInput"))
	tt.Frame()
	if group.Filter() != "command" || !tt.HasText(text("callApprovalOnce")) {
		t.Fatal("jump did not reveal approval under command filter")
	}
	mustClick(t, tt, text("callGroupFilter_read")+" 1")
	if group.Filter() != "read" || tt.HasText(text("callApprovalOnce")) {
		t.Fatal("jump overrode the next filter")
	}
}
