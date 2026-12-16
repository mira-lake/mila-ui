package threadpanel_test

import (
	"fmt"
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestCollaborationSessionListLayoutProviderIconAndRightStatusDot(t *testing.T) {
	now := sampleCollabNow()
	var state threadpanel.CollaborationState
	prefs := threadpanel.CollaborationPrefs{Filter: threadpanel.CollabFilterAll}
	openCompleted := true
	state.CompletedOpen = &openCompleted
	data := threadpanel.CollaborationData{
		CurrentID: "cur",
		Now:       now,
		Members: []threadpanel.CollabMember{
			{
				ID:           "par",
				Title:        "Parent coordinator",
				ProviderIcon: brands.OpenAI(),
				Relation:     threadpanel.CollabRelationParent,
				Runtime:      session.RuntimeAgent,
				Tone:         session.Idle,
			},
			{
				ID:           "cur",
				ParentID:     "par",
				Title:        "Focal thread",
				ProviderIcon: brands.OpenAI(),
				Relation:     threadpanel.CollabRelationCurrent,
				Runtime:      session.RuntimeAgent,
				Tone:         session.Running,
				StartedAt:    now.Add(-5 * time.Minute),
			},
			{
				ID:           "sib-unread",
				ParentID:     "par",
				Title:        "Sanitized sibling",
				ProviderIcon: brands.OpenAI(),
				Relation:     threadpanel.CollabRelationSibling,
				Runtime:      session.RuntimeAgent,
				Tone:         session.Unread, // must normalize to SessionIdle with zero green tint
			},
			{
				ID:           "child-paused",
				ParentID:     "cur",
				Title:        "Paused worker",
				ProviderIcon: brands.Gemini(),
				Relation:     threadpanel.CollabRelationChildSession,
				Runtime:      session.RuntimeCLI,
				Tone:         session.Waiting,
				QueuePaused:  true,
				StartedAt:    now.Add(-3 * time.Minute),
			},
			{
				ID:         "done-ok",
				ParentID:   "cur",
				Title:      "Settled worker",
				Relation:   threadpanel.CollabRelationSubagent,
				Tone:       session.Idle,
				FinishedAt: now.Add(-6 * time.Minute),
				Completed:  true,
			},
			{
				ID:         "done-err",
				ParentID:   "cur",
				Title:      "Failed worker",
				Relation:   threadpanel.CollabRelationSubagent,
				Tone:       session.Error,
				FinishedAt: now.Add(-4 * time.Minute),
				Completed:  true,
			},
		},
	}

	var idleLabel, unreadLabel, waitLabel, errLabel string
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		idleLabel = session.StatusText(session.Idle)
		unreadLabel = session.StatusText(session.Unread)
		waitLabel = session.StatusText(session.Waiting)
		errLabel = session.StatusText(session.Error)
		threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{Prefs: &prefs})
	}, 440, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	parRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Parent coordinator")
	if !ok {
		t.Fatal("missing parent row")
	}
	sibRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Sanitized sibling")
	if !ok {
		t.Fatal("missing sanitized sibling row")
	}
	pausedRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Paused worker")
	if !ok {
		t.Fatal("missing paused worker row")
	}

	img := tt.Image()
	rowBg := func(row ui.AccessInfo) color.RGBA {
		return img.RGBAAt(int(row.Bounds.X)+2, int(row.Bounds.Y)+2)
	}
	firstInk := func(row ui.AccessInfo, minX, maxX int) (int, color.RGBA) {
		bg := rowBg(row)
		y0 := int(row.Bounds.Y) + int(row.Bounds.H)/2 - 5
		y1 := int(row.Bounds.Y) + int(row.Bounds.H)/2 + 5
		for x := minX; x <= maxX; x++ {
			for y := y0; y <= y1; y++ {
				if px := img.RGBAAt(x, y); px != bg {
					return x, px
				}
			}
		}
		return -1, color.RGBA{}
	}
	rowLeft := int(parRow.Bounds.X)
	// Parent and Sibling both start their ProviderIcon on the exact same left axis,
	// and SessionUnread sibling renders identical neutral ink (zero green unread tint).
	parIconX, parInk := firstInk(parRow, rowLeft+5, rowLeft+24)
	sibIconX, sibInk := firstInk(sibRow, rowLeft+5, rowLeft+24)
	if parIconX < 0 || parIconX != sibIconX {
		t.Fatalf("expected aligned ProviderIcon X on parent (%d) and sibling (%d)", parIconX, sibIconX)
	}
	if parInk != sibInk {
		t.Fatalf("expected SessionUnread sibling to have zero green unread tint (same ink as idle parent): parent=%v sib=%v", parInk, sibInk)
	}

	// Zero unread status dots exist; SessionUnread sibling renders as SessionIdle.
	if _, foundUnread := tt.Find(unreadLabel); foundUnread {
		t.Fatalf("SessionUnread must be sanitized to SessionIdle, found %q", unreadLabel)
	}
	if !strings.Contains(sibRow.Description, idleLabel) {
		t.Fatalf("expected sanitized sibling Description to contain %q, got %q", idleLabel, sibRow.Description)
	}

	// Status slots (active dots, quiet completed CircleCheck, and completed error dot)
	// align on the exact same rightmost 28-DIP axis.
	idleDot, ok := tt.Find(idleLabel)
	if !ok {
		t.Fatalf("missing idle status dot %q", idleLabel)
	}
	pausedLabel := waitLabel + " · Queue paused"
	pausedDot, ok := tt.Find(pausedLabel)
	if !ok {
		t.Fatalf("missing paused waiting status dot %q", pausedLabel)
	}
	completedMark, ok := tt.Find("Completed")
	if !ok {
		t.Fatal("missing quiet Completed CircleCheck status slot for settled non-error row")
	}
	errDot, ok := tt.Find(errLabel)
	if !ok {
		t.Fatalf("missing error status dot %q for failed completed row", errLabel)
	}
	titleRect, ok := tt.Find("Paused worker")
	if !ok {
		t.Fatal("missing Paused worker title")
	}
	for name, dot := range map[string]ui.Rect{"idle": idleDot, "paused": pausedDot, "completed": completedMark, "error": errDot} {
		if dot.W != 28 {
			t.Fatalf("%s status slot width=%.1f, want fixed 28 DIP", name, dot.W)
		}
		if dot.X <= titleRect.X {
			t.Fatalf("%s status slot (X=%.1f) must sit right of title (X=%.1f)", name, dot.X, titleRect.X)
		}
		if dot.X != idleDot.X {
			t.Fatalf("%s status slot misaligned: X=%.1f want %.1f", name, dot.X, idleDot.X)
		}
	}
	wantRight := pausedRow.Bounds.X + pausedRow.Bounds.W - 8
	if pausedDot.X+pausedDot.W != wantRight {
		t.Fatalf("status slot right edge=%.1f, want %.1f", pausedDot.X+pausedDot.W, wantRight)
	}
}

func TestCollaborationHeaderCountsSiblingWatchAndRuntimeTagToggle(t *testing.T) {
	now := sampleCollabNow()
	var state threadpanel.CollaborationState
	var prefs threadpanel.CollaborationPrefs
	var toggled []string
	data := threadpanel.CollaborationData{
		CurrentID: "cur",
		Now:       now,
		Members: []threadpanel.CollabMember{
			{ID: "par", Title: "Parent", Relation: threadpanel.CollabRelationParent, Tone: session.Idle},
			{ID: "cur", ParentID: "par", Title: "Current", Relation: threadpanel.CollabRelationCurrent, Tone: session.Running},
			{
				ID:           "sib-fork",
				ParentID:     "par",
				Title:        "Forked peer",
				Relation:     threadpanel.CollabRelationSibling,
				Subscription: threadpanel.CollabSubscriptionSubscribed,
				Origin:       threadpanel.CollabOriginFork,
				Runtime:      session.RuntimeAgent,
				Tone:         session.Running,
			},
			{
				ID:           "sib-plain",
				ParentID:     "par",
				Title:        "Quiet peer",
				Relation:     threadpanel.CollabRelationSibling,
				Subscription: threadpanel.CollabSubscriptionUnwatched,
				Runtime:      session.RuntimeCLI,
				Tone:         session.Idle,
			},
			{
				ID:           "child-watched",
				ParentID:     "cur",
				Title:        "Schema worker",
				Relation:     threadpanel.CollabRelationChildSession,
				Subscription: threadpanel.CollabSubscriptionSubscribed,
				Runtime:      session.RuntimeExec,
				Tone:         session.Running,
			},
			{
				ID:        "done-item",
				ParentID:  "cur",
				Title:     "Done worker",
				Relation:  threadpanel.CollabRelationSubagent,
				Runtime:   session.RuntimeExec,
				Tone:      session.Idle,
				Completed: true,
			},
		},
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{
			Prefs: &prefs,
			OnToggleSubscription: func(id string, sub bool) {
				toggled = append(toggled, fmt.Sprintf("%s=%t", id, sub))
			},
		})
	}, 460, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	// Exact counts: 4 Context + 1 ChildSession = 5 Active, + 1 Completed = 6 All.
	if _, ok := tt.AccessByRole(ui.RoleRadio, "Active 5"); !ok {
		t.Fatalf("expected Active 5 segment, texts=%v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleRadio, "All 6"); !ok {
		t.Fatalf("expected All 6 segment, texts=%v", tt.Texts())
	}
	// Main rows omit inline Origin, Subscription, and Runtime badges by default.
	visibleTexts := tt.Texts()
	for _, hidden := range []string{"Fork", "Watched", "Unwatched", "Agent", "CLI", "Exec"} {
		if slices.Contains(visibleTexts, hidden) {
			t.Fatalf("expected %q hidden from main rows by default, texts=%v", hidden, visibleTexts)
		}
	}

	// Header runtime-tags toggle starts OFF (unchecked) and reveals/hides Agent/CLI/Exec cleanly.
	tagBtn, ok := tt.AccessByRole(ui.RoleButton, "Show runtime tags")
	if !ok {
		t.Fatal("missing header runtime-tags toggle button")
	}
	if tagBtn.Checked || prefs.ShowRuntimeTags {
		t.Fatal("expected ShowRuntimeTags default false and toggle button unchecked")
	}
	tagBgOff := tt.Image().RGBAAt(int(tagBtn.Bounds.X)+2, int(tagBtn.Bounds.Y)+2)
	tt.ClickAt(ui.Point{X: tagBtn.Bounds.X + tagBtn.Bounds.W/2, Y: tagBtn.Bounds.Y + tagBtn.Bounds.H/2})
	tt.Frame()
	if !prefs.ShowRuntimeTags {
		t.Fatal("expected ShowRuntimeTags=true after clicking header tag toggle")
	}
	tagBtn, _ = tt.AccessByRole(ui.RoleButton, "Show runtime tags")
	if !tagBtn.Checked {
		t.Fatal("expected header tag toggle button checked when ShowRuntimeTags is true")
	}
	// Move pointer away so hover background doesn't mask selected-vs-resting face comparison.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	tagBgOn := tt.Image().RGBAAt(int(tagBtn.Bounds.X)+2, int(tagBtn.Bounds.Y)+2)
	if tagBgOn == tagBgOff {
		t.Fatalf("expected header tag toggle button to visually light up when ON: on=%v off=%v", tagBgOn, tagBgOff)
	}
	for _, want := range []string{"Agent", "CLI", "Exec"} {
		if !tt.HasText(want) {
			t.Fatalf("expected runtime tag %q visible when ShowRuntimeTags=true, texts=%v", want, tt.Texts())
		}
	}
	// Accessibility description preserves Fork/Watched/Queued context even when inline pills are absent.
	forkPeer, _ := tt.AccessByRole(ui.RoleTreeItem, "Forked peer")
	if !strings.Contains(forkPeer.Description, "Watched · Queued") || !strings.Contains(forkPeer.Description, "Fork") {
		t.Fatalf("expected sibling Description to keep Fork and Watched · Queued metadata, got %q", forkPeer.Description)
	}
	// Click tag button again to hide runtime tags.
	tt.ClickAt(ui.Point{X: tagBtn.Bounds.X + tagBtn.Bounds.W/2, Y: tagBtn.Bounds.Y + tagBtn.Bounds.H/2})
	tt.Frame()
	if prefs.ShowRuntimeTags || tt.HasText("Agent") || tt.HasText("CLI") || tt.HasText("Exec") {
		t.Fatalf("expected runtime tags hidden after second toggle click, texts=%v", tt.Texts())
	}

	// Hovering siblings exposes Subscribe / Unsubscribe callbacks.
	tt.MoveTo(ui.Point{X: forkPeer.Bounds.X + 28, Y: forkPeer.Bounds.Y + forkPeer.Bounds.H/2})
	tt.Frame()
	unsubRect, ok := tt.Find("Unsubscribe: Forked peer")
	if !ok {
		t.Fatal("missing Unsubscribe action on subscribed sibling")
	}
	tt.ClickAt(ui.Point{X: unsubRect.X + unsubRect.W/2, Y: unsubRect.Y + unsubRect.H/2})
	tt.Frame()

	quietPeer, _ := tt.AccessByRole(ui.RoleTreeItem, "Quiet peer")
	tt.MoveTo(ui.Point{X: quietPeer.Bounds.X + 28, Y: quietPeer.Bounds.Y + quietPeer.Bounds.H/2})
	tt.Frame()
	subRect, ok := tt.Find("Subscribe: Quiet peer")
	if !ok {
		t.Fatal("missing Subscribe action on unwatched sibling")
	}
	tt.ClickAt(ui.Point{X: subRect.X + subRect.W/2, Y: subRect.Y + subRect.H/2})
	tt.Frame()
	if fmt.Sprint(toggled) != "[sib-fork=false sib-plain=true]" {
		t.Fatalf("unexpected sibling subscription callbacks: %v", toggled)
	}

	// Moving an active item to Completed decrements Active count while keeping All count stable.
	data.Members[4].Completed = true
	state.Refresh()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleRadio, "Active 4"); !ok {
		t.Fatalf("expected Active 4 after completing child, texts=%v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleRadio, "All 6"); !ok {
		t.Fatalf("expected All 6 preserved after completing child, texts=%v", tt.Texts())
	}
}

func TestCollaborationSlowHoverCardAndCloseDismissal(t *testing.T) {
	now := sampleCollabNow()
	for _, tc := range []struct {
		locale        string
		wantChildSub  string
		wantSubSub    string
		wantOrigin    string
		wantCompleted string
		wantFinished  string
		wantStarted   string
	}{
		{
			locale:        "en",
			wantChildSub:  "Watched · Queued",
			wantSubSub:    "Watched · Immediate",
			wantOrigin:    "Fork",
			wantCompleted: "Completed",
			wantFinished:  "Finished · 9m",
			wantStarted:   "Started · 4m",
		},
		{
			locale:        "zh-Hans",
			wantChildSub:  "已订阅 · 排队",
			wantSubSub:    "已订阅 · 立刻",
			wantOrigin:    "Fork",
			wantCompleted: "已完成",
			wantFinished:  "完成 · 9m",
			wantStarted:   "开始 · 4m",
		},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			var state threadpanel.CollaborationState
			prefs := threadpanel.CollaborationPrefs{Filter: threadpanel.CollabFilterAll}
			openCompleted := true
			state.CompletedOpen = &openCompleted
			data := threadpanel.CollaborationData{
				CurrentID: "cur",
				Now:       now,
				Members: []threadpanel.CollabMember{
					{
						ID:       "cur",
						Title:    "Focal session",
						Relation: threadpanel.CollabRelationCurrent,
						Runtime:  session.RuntimeAgent,
						Tone:     session.Running,
					},
					{
						ID:           "child-fork",
						ParentID:     "cur",
						Title:        "API contract worker",
						ProviderIcon: brands.OpenAI(),
						Relation:     threadpanel.CollabRelationChildSession,
						Subscription: threadpanel.CollabSubscriptionSubscribed,
						DeliveryMode: threadpanel.CollabDeliveryQueued,
						Origin:       threadpanel.CollabOriginFork,
						Runtime:      session.RuntimeAgent,
						Worktree:     "wt/api-contract",
						Tone:         session.Running,
						StartedAt:    now.Add(-4 * time.Minute),
						Summary:      "Checking request schema invariants",
					},
					{
						ID:           "sub-forced",
						ParentID:     "cur",
						Title:        "Native lint subagent",
						Relation:     threadpanel.CollabRelationSubagent,
						Subscription: threadpanel.CollabSubscriptionUnwatched, // forced Subscribed
						Runtime:      session.RuntimeExec,                     // stripped for Subagent
						Tone:         session.Running,
						StartedAt:    now.Add(-90 * time.Second),
						Summary:      "Inspecting static rules",
					},
					{
						ID:           "done-exec",
						ParentID:     "cur",
						Title:        "Headless vet sweep",
						ProviderIcon: brands.Claude(),
						Relation:     threadpanel.CollabRelationChildSession,
						Subscription: threadpanel.CollabSubscriptionUnwatched,
						Origin:       threadpanel.CollabOriginCrossModelFork,
						Runtime:      session.RuntimeExec,
						Tone:         session.Idle,
						StartedAt:    now.Add(-10*time.Minute - 18*time.Second),
						FinishedAt:   now.Add(-9 * time.Minute),
						Duration:     time.Minute + 18*time.Second,
						Completed:    true,
						Summary:      "All 42 assertions passed",
					},
				},
			}

			// Mount panel on the right side of an 860-DIP window so StartStart opens cleanly to the left.
			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Box().Key("left-space").Style(s.Grow(1), s.Height(s.Fill))
					ui.Box().Key("panel-slot").Style(s.Width(380), s.Height(s.Fill)).Children(func() {
						threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{
							Prefs: &prefs,
						})
					})
				})
			}, 860, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Frame()

			// 1. Slow dwell check on child-fork: closed right before SlowOpenDelay, opens to the LEFT after SlowOpenDelay.
			childRow, ok := tt.AccessByRole(ui.RoleTreeItem, "API contract worker")
			if !ok {
				t.Fatal("missing API contract worker row")
			}
			tt.MoveTo(ui.Point{X: childRow.Bounds.X + 40, Y: childRow.Bounds.Y + childRow.Bounds.H/2})
			tt.Advance(hovercard.SlowOpenDelay - 50*time.Millisecond)
			if tt.HasText("Checking request schema invariants") {
				t.Fatal("slow HoverCard opened before SlowOpenDelay elapsed")
			}
			tt.Advance(80 * time.Millisecond)
			for _, want := range []string{
				"Checking request schema invariants",
				tc.wantChildSub,
				tc.wantOrigin,
				"Agent",
				"wt/api-contract",
				tc.wantStarted,
			} {
				if !tt.HasText(want) {
					t.Fatalf("locale %s: child HoverCard missing %q, texts=%v", tc.locale, want, tt.Texts())
				}
			}
			summaryRect, ok := tt.Find("Checking request schema invariants")
			if !ok || summaryRect.X+summaryRect.W > childRow.Bounds.X {
				t.Fatalf("expected StartStart HoverCard strictly left of row (row.X=%.1f), got summary=%+v", childRow.Bounds.X, summaryRect)
			}

			// 2. Native subagent HoverCard shows forced Subscribed · Immediate and NEVER shows Exec.
			subRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Native lint subagent")
			if !ok {
				t.Fatal("missing Native lint subagent row")
			}
			tt.MoveTo(ui.Point{X: subRow.Bounds.X + 40, Y: subRow.Bounds.Y + subRow.Bounds.H/2})
			tt.Advance(hovercard.SlowWarmDelay + 40*time.Millisecond)
			for _, want := range []string{"Inspecting static rules", tc.wantSubSub, "1m 30s"} {
				if !tt.HasText(want) {
					t.Fatalf("locale %s: subagent HoverCard missing %q, texts=%v", tc.locale, want, tt.Texts())
				}
			}
			if tt.HasText("Exec") {
				t.Fatalf("locale %s: native subagent HoverCard must never display Exec, texts=%v", tc.locale, tt.Texts())
			}

			// 3. Completed headless child HoverCard shows Completed, Exec, total duration 1m 18s, and Finished · 9m.
			doneRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Headless vet sweep")
			if !ok {
				t.Fatal("missing Headless vet sweep row")
			}
			tt.MoveTo(ui.Point{X: doneRow.Bounds.X + 40, Y: doneRow.Bounds.Y + doneRow.Bounds.H/2})
			tt.Advance(hovercard.SlowWarmDelay + 40*time.Millisecond)
			for _, want := range []string{
				"All 42 assertions passed",
				tc.wantCompleted,
				"Exec",
				"1m 18s",
				tc.wantFinished,
			} {
				if !tt.HasText(want) {
					t.Fatalf("locale %s: completed HoverCard missing %q, texts=%v", tc.locale, want, tt.Texts())
				}
			}

			// 4. CollaborationState.Close() dismisses active HoverCard immediately while preserving preferences.
			prefs.ShowRuntimeTags = true
			state.Reset()
			tt.Frame()
			if tt.HasText("All 42 assertions passed") {
				t.Fatal("CollaborationState.Close() did not dismiss active HoverCard")
			}
			if !prefs.ShowRuntimeTags || prefs.Filter != threadpanel.CollabFilterAll {
				t.Fatalf("Close() must preserve ShowRuntimeTags and Filter: %+v", prefs)
			}
		})
	}
}

func TestCollaborationAndOverviewCollapseTransitions(t *testing.T) {
	now := sampleCollabNow()
	var collabState threadpanel.CollaborationState
	collabPrefs := threadpanel.CollaborationPrefs{Filter: threadpanel.CollabFilterAll}
	collabData := threadpanel.CollaborationData{
		CurrentID: "cur",
		Now:       now,
		Members: []threadpanel.CollabMember{
			{ID: "cur", Title: "Current", Relation: threadpanel.CollabRelationCurrent, Tone: session.Idle},
			{ID: "parent-w", ParentID: "cur", Title: "Parent worker", Relation: threadpanel.CollabRelationChildSession, Tone: session.Idle, DefaultOpen: true},
			{ID: "kid-1", ParentID: "parent-w", Title: "Child one", Relation: threadpanel.CollabRelationSubagent, Tone: session.Idle},
			{ID: "kid-2", ParentID: "parent-w", Title: "Child two", Relation: threadpanel.CollabRelationSubagent, Tone: session.Idle},
			{ID: "done-1", ParentID: "cur", Title: "Done one", Relation: threadpanel.CollabRelationSubagent, Tone: session.Idle, Completed: true},
		},
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		threadpanel.CollaborationPanel(&collabState, ui.NewSignal(&collabData), threadpanel.CollaborationOptions{Prefs: &collabPrefs})
	}, 400, 520, ui.TesterOptions{})
	tt.SetLocale("en")
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("CollaborationPanel with static tones must settle idle before toggle")
	}

	// Collapsing Layer-2 ChildSession group starts a smooth Collapse transition and settles cleanly.
	pRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Parent worker")
	if !ok {
		t.Fatal("missing Parent worker row")
	}
	tt.ClickAt(ui.Point{X: pRow.Bounds.X + 14, Y: pRow.Bounds.Y + pRow.Bounds.H/2})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("expected pending transition frame when collapsing Layer-2 group")
	}
	// Leave the row before the dwell delay so its hover card does not cover the next target.
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("Layer-2 collapse transition did not settle cleanly")
	}

	// Expanding Completed section starts a smooth Collapse transition and settles cleanly.
	doneToggle, ok := tt.AccessByRole(ui.RoleButton, "Completed · 1")
	if !ok {
		t.Fatal("missing Completed · 1 toggle")
	}
	tt.ClickAt(ui.Point{X: doneToggle.Bounds.X + doneToggle.Bounds.W/2, Y: doneToggle.Bounds.Y + doneToggle.Bounds.H/2})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatalf("expected pending transition frame when expanding Completed section, open=%v, done=%v bounds=%v", *collabState.CompletedOpen, tt.HasText("Done one"), doneToggle.Bounds)
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("Completed expand transition did not settle cleanly")
	}

	// FitViewport balances Context, Child Sessions, and Subagents evenly within one screen.
	var fitState threadpanel.CollaborationState
	fitMembers := []threadpanel.CollabMember{
		{ID: "p", Title: "Root parent", Relation: threadpanel.CollabRelationParent, Tone: session.Idle},
		{ID: "cur", ParentID: "p", Title: "Current focal", Relation: threadpanel.CollabRelationCurrent, Tone: session.Running},
	}
	for i := 1; i <= 6; i++ {
		fitMembers = append(fitMembers, threadpanel.CollabMember{
			ID:       fmt.Sprintf("sib-%d", i),
			ParentID: "p",
			Title:    fmt.Sprintf("Sibling %d", i),
			Relation: threadpanel.CollabRelationSibling,
			Tone:     session.Idle,
		})
	}
	for i := 1; i <= 10; i++ {
		fitMembers = append(fitMembers, threadpanel.CollabMember{
			ID:       fmt.Sprintf("child-%d", i),
			ParentID: "cur",
			Title:    fmt.Sprintf("Child session %d", i),
			Relation: threadpanel.CollabRelationChildSession,
			Tone:     session.Running,
		})
	}
	for i := 1; i <= 8; i++ {
		fitMembers = append(fitMembers, threadpanel.CollabMember{
			ID:       fmt.Sprintf("sub-%d", i),
			ParentID: "cur",
			Title:    fmt.Sprintf("Subagent %d", i),
			Relation: threadpanel.CollabRelationSubagent,
			Tone:     session.Idle,
		})
	}
	fitData := threadpanel.CollaborationData{Members: fitMembers, CurrentID: "cur", Now: now}
	fitTT := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		threadpanel.CollaborationPanel(&fitState, ui.NewSignal(&fitData), threadpanel.CollaborationOptions{
			FitViewport: true,
		})
	}, 360, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	fitTT.SetLocale("en")
	fitTT.Frame()
	fitTT.Frame()

	ctxLim, childLim, subLim := fitState.CollaborationAutoLimits()
	if ctxLim < 2 || childLim < 2 || subLim < 2 || ctxLim != childLim || childLim != subLim {
		t.Fatalf("expected synchronized balanced FitViewport quotas >=2 at 620 DIP: context=%d child=%d sub=%d", ctxLim, childLim, subLim)
	}
	if !fitTT.HasText("Context") || !fitTT.HasText("Child Sessions") || !fitTT.HasText("Subagents") {
		t.Fatal("all three active sections must remain visible under FitViewport balanced folding")
	}
	if fitTT.HasText("Child session 10") {
		t.Fatal("truncated child sessions should be folded behind Show more trigger")
	}
	moreLabel := fmt.Sprintf("Show %d more", 10-childLim)
	if err := fitTT.Click(moreLabel); err != nil {
		t.Fatalf("click %q to expand child sessions: %v", moreLabel, err)
	}
	fitTT.Frame()
	if !fitTT.HasText("Child session 10") || !fitTT.HasText("Show less") {
		t.Fatal("expanding truncated section should reveal all items and show Show less control")
	}
	ctxLimAfter, _, subLimAfter := fitState.CollaborationAutoLimits()
	if ctxLimAfter != ctxLim || subLimAfter != subLim || !fitTT.HasText("Current focal") {
		t.Fatalf("expanding one section must not shrink sibling sections or hide current session: before=(%d,%d) after=(%d,%d)", ctxLim, subLim, ctxLimAfter, subLimAfter)
	}
}

func TestCollaborationAnonymousKeyNamespacesAndDuplicateTitles(t *testing.T) {
	now := sampleCollabNow()
	var state threadpanel.CollaborationState
	var opened []string
	includeLeading := true

	makeData := func() threadpanel.CollaborationData {
		members := []threadpanel.CollabMember{
			{ID: "cur", Title: "Focal session", Relation: threadpanel.CollabRelationCurrent, Tone: session.Running},
		}
		if includeLeading {
			members = append(members, threadpanel.CollabMember{
				ID:       "lead-dispatched",
				ParentID: "cur",
				Title:    "Leading child",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     session.Running,
				Summary:  "Leading child summary",
			})
		}
		members = append(members,
			threadpanel.CollabMember{
				ID:       "",
				ParentID: "cur",
				Title:    "Anon child",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     session.Running,
				Summary:  "Anonymous child summary",
			},
			threadpanel.CollabMember{
				ID:       "anon-0",
				ParentID: "cur",
				Title:    "Real anon-0",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     session.Running,
				Summary:  "Real anon-0 summary",
			},
			threadpanel.CollabMember{
				ID:       "idx-0",
				ParentID: "cur",
				Title:    "Real idx-0",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     session.Running,
				Summary:  "Real idx-0 summary",
			},
			threadpanel.CollabMember{
				ID:       "dup-a",
				ParentID: "cur",
				Title:    "Shared title",
				Relation: threadpanel.CollabRelationSubagent,
				Tone:     session.Running,
				Summary:  "Shared title A summary",
			},
			threadpanel.CollabMember{
				ID:       "dup-b",
				ParentID: "cur",
				Title:    "Shared title",
				Relation: threadpanel.CollabRelationSubagent,
				Tone:     session.Waiting,
				Summary:  "Shared title B summary",
			},
		)
		return threadpanel.CollaborationData{
			CurrentID: "cur",
			Now:       now,
			Members:   members,
		}
	}

	// Also verify index-0 anonymous entry alongside real "anon-0" in the same snapshot.
	t.Run("index-zero-anon-and-real-anon-0-coexist", func(t *testing.T) {
		var zeroState threadpanel.CollaborationState
		var zeroOpened []string
		zeroData := threadpanel.CollaborationData{
			CurrentID: "cur",
			Now:       now,
			Members: []threadpanel.CollabMember{
				{ID: "", ParentID: "cur", Title: "Anon zero", Relation: threadpanel.CollabRelationChildSession, Tone: session.Running},
				{ID: "anon-0", ParentID: "cur", Title: "Real anon-0", Relation: threadpanel.CollabRelationChildSession, Tone: session.Running},
				{ID: "cur", Title: "Focal session", Relation: threadpanel.CollabRelationCurrent, Tone: session.Idle},
			},
		}
		ztt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.CollaborationPanel(&zeroState, ui.NewSignal(&zeroData), threadpanel.CollaborationOptions{
				OnOpen: func(id string) { zeroOpened = append(zeroOpened, id) },
			})
		}, 380, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		ztt.SetLocale("en")
		ztt.Frame()

		if _, ok := ztt.AccessByRole(ui.RoleTreeItem, "Anon zero"); !ok {
			t.Fatal("expected index-0 anonymous row to mount without being merged with real anon-0")
		}
		if _, ok := ztt.AccessByRole(ui.RoleTreeItem, "Real anon-0"); !ok {
			t.Fatal("expected real anon-0 row to mount alongside index-0 anonymous row")
		}
		if err := ztt.Click("Anon zero"); err != nil {
			t.Fatal(err)
		}
		ztt.Frame()
		if len(zeroOpened) != 0 {
			t.Fatalf("clicking anonymous row must not invoke OnOpen with empty ID, got %v", zeroOpened)
		}
		if err := ztt.Click("Real anon-0"); err != nil {
			t.Fatal(err)
		}
		ztt.Frame()
		if !slices.Equal(zeroOpened, []string{"anon-0"}) {
			t.Fatalf("expected clicking Real anon-0 to dispatch \"anon-0\", got %v", zeroOpened)
		}
	})

	initData := makeData()
	dataSig := ui.NewSignal(&initData)
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Key("left").Style(s.Grow(1), s.Height(s.Fill))
			ui.Box().Key("panel").Style(s.Width(380), s.Height(s.Fill)).Children(func() {
				threadpanel.CollaborationPanel(&state, dataSig, threadpanel.CollaborationOptions{
					OnOpen: func(id string) { opened = append(opened, id) },
				})
			})
		})
	}, 860, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	// Duplicate titles with distinct IDs both mount and report their own IDs.
	var dupRows []ui.AccessInfo
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleTreeItem && node.Name == "Shared title" {
			dupRows = append(dupRows, node)
		}
	}
	if len(dupRows) != 2 {
		t.Fatalf("expected 2 tree items with duplicate title and distinct IDs, got %d", len(dupRows))
	}
	for _, row := range dupRows {
		tt.ClickAt(ui.Point{X: row.Bounds.X + 40, Y: row.Bounds.Y + row.Bounds.H/2})
		tt.Frame()
	}
	if !slices.Equal(opened, []string{"dup-a", "dup-b"}) {
		t.Fatalf("duplicate title OnOpen IDs = %v, want [dup-a dup-b]", opened)
	}

	// Hover anonymous row, open HoverCard, then delete preceding item before anonymous row.
	anonRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Anon child")
	if !ok {
		t.Fatal("missing Anon child row")
	}
	tt.MoveTo(ui.Point{X: anonRow.Bounds.X + 40, Y: anonRow.Bounds.Y + anonRow.Bounds.H/2})
	tt.Advance(hovercard.SlowOpenDelay + 40*time.Millisecond)
	if !tt.HasText("Anonymous child summary") {
		t.Fatalf("expected Anon child HoverCard open before deletion, texts=%v", tt.Texts())
	}

	includeLeading = false
	nextData := makeData()
	dataSig.Set(&nextData)
	tt.Frame()
	tt.Frame()
	// Deleting leading item shifts anonymous index without colliding with real anon-0 or idx-0.
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Anon child"); !ok {
		t.Fatal("missing Anon child after deleting preceding item")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Real anon-0"); !ok {
		t.Fatal("missing Real anon-0 after deleting preceding item")
	}
	if err := tt.Click("Real anon-0"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Real idx-0"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !slices.Equal(opened[len(opened)-2:], []string{"anon-0", "idx-0"}) {
		t.Fatalf("expected real anon-0 and idx-0 callbacks after shift, got %v", opened)
	}
}

func TestCollaborationCurrentIDSwitchCancelsHoverCard(t *testing.T) {
	now := sampleCollabNow()
	var state threadpanel.CollaborationState
	prefs := threadpanel.CollaborationPrefs{
		Filter:          threadpanel.CollabFilterAll,
		ShowRuntimeTags: true,
	}
	completedOpen := true
	state.CompletedOpen = &completedOpen
	expOpen := true
	state.Expanded = map[string]*bool{"collab-wt-files": &expOpen}

	snapA := threadpanel.CollaborationData{
		CurrentID: "cur-a",
		Now:       now,
		Members: []threadpanel.CollabMember{
			{ID: "cur-a", Title: "Focal A", Relation: threadpanel.CollabRelationCurrent, Tone: session.Running},
			{
				ID:       "collab-wt-files",
				ParentID: "cur-a",
				Title:    "Files worker",
				Relation: threadpanel.CollabRelationChildSession,
				Runtime:  session.RuntimeAgent,
				Tone:     session.Running,
				Summary:  "Summary from session A",
			},
			{ID: "sub-a", ParentID: "collab-wt-files", Title: "Nested A", Relation: threadpanel.CollabRelationSubagent, Tone: session.Idle},
		},
	}
	snapB := threadpanel.CollaborationData{
		CurrentID: "cur-b",
		Now:       now,
		Members: []threadpanel.CollabMember{
			{ID: "cur-b", Title: "Focal B", Relation: threadpanel.CollabRelationCurrent, Tone: session.Running},
			{
				ID:       "collab-wt-files",
				ParentID: "cur-b",
				Title:    "Files worker",
				Relation: threadpanel.CollabRelationChildSession,
				Runtime:  session.RuntimeAgent,
				Tone:     session.Running,
				Summary:  "Summary from session B",
			},
			{ID: "sub-b", ParentID: "collab-wt-files", Title: "Nested B", Relation: threadpanel.CollabRelationSubagent, Tone: session.Idle},
		},
	}
	activeData := snapA
	activeSig := ui.NewSignal(&activeData)

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Key("left").Style(s.Grow(1), s.Height(s.Fill))
			ui.Box().Key("panel").Style(s.Width(380), s.Height(s.Fill)).Children(func() {
				threadpanel.CollaborationPanel(&state, activeSig, threadpanel.CollaborationOptions{
					Prefs: &prefs,
				})
			})
		})
	}, 860, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	// Case 1: Pending dwell cancels when CurrentID switches even though "collab-wt-files" is reused.
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Files worker")
	if !ok {
		t.Fatal("missing Files worker row in snapA")
	}
	tt.MoveTo(ui.Point{X: row.Bounds.X + 40, Y: row.Bounds.Y + row.Bounds.H/2})
	tt.Advance(hovercard.SlowOpenDelay - 100*time.Millisecond)
	if tt.HasText("Summary from session A") {
		t.Fatal("HoverCard opened before SlowOpenDelay elapsed")
	}

	activeData = snapB

	state.Refresh()
	tt.Frame()
	tt.Advance(160 * time.Millisecond)
	if tt.HasText("Summary from session A") || tt.HasText("Summary from session B") {
		t.Fatalf("pending dwell must cancel across CurrentID switch with shared member ID, texts=%v", tt.Texts())
	}

	// Case 2: Already-open HoverCard dismisses immediately when CurrentID switches.
	tt.MoveTo(ui.Point{X: 10, Y: 10})
	tt.Frame()
	rowB, ok := tt.AccessByRole(ui.RoleTreeItem, "Files worker")
	if !ok {
		t.Fatal("missing Files worker row in snapB")
	}
	tt.MoveTo(ui.Point{X: rowB.Bounds.X + 40, Y: rowB.Bounds.Y + rowB.Bounds.H/2})
	tt.Advance(hovercard.SlowOpenDelay + 40*time.Millisecond)
	if !tt.HasText("Summary from session B") {
		t.Fatalf("expected HoverCard to open on fresh dwell in snapB, texts=%v", tt.Texts())
	}

	activeData = snapA

	state.Refresh()
	tt.Frame()
	if tt.HasText("Summary from session B") || tt.HasText("Summary from session A") {
		t.Fatalf("already-open HoverCard must dismiss immediately on CurrentID switch, texts=%v", tt.Texts())
	}

	// Switching CurrentID preserves user preferences (Filter, ShowRuntimeTags, Expanded, CompletedOpen).
	if prefs.Filter != threadpanel.CollabFilterAll || !prefs.ShowRuntimeTags || state.CompletedOpen == nil || !*state.CompletedOpen {
		t.Fatalf("CurrentID switch must preserve Filter, ShowRuntimeTags, and CompletedOpen: prefs=%+v state=%+v", prefs, state)
	}
	if state.Expanded["collab-wt-files"] == nil || !*state.Expanded["collab-wt-files"] {
		t.Fatal("CurrentID switch must preserve caller Expanded disclosure map")
	}
}
