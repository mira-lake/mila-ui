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
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func sampleCollabNow() time.Time {
	return time.Date(2026, 11, 14, 18, 30, 0, 0, time.UTC)
}

func sampleCollabData() threadpanel.CollaborationData {
	now := sampleCollabNow()
	return threadpanel.CollaborationData{
		CurrentID: "cur",
		Now:       now,
		Members: []threadpanel.CollabMember{
			{
				ID:       "par",
				Title:    "Release coordinator",
				Relation: threadpanel.CollabRelationParent,
				Runtime:  status.RuntimeAgent,
				Tone:     status.SessionAgents,
			},
			{
				ID:       "cur",
				ParentID: "par",
				Title:    "Refactor session layout",
				Relation: threadpanel.CollabRelationCurrent,
				Runtime:  status.RuntimeAgent,
				Tone:     status.SessionRunning,
				Worktree: "feature/session-layout",
			},
			{
				ID:       "sib",
				ParentID: "par",
				Title:    "Docs cleanup peer",
				Relation: threadpanel.CollabRelationSibling,
				Runtime:  status.RuntimeCLI,
				Tone:     status.SessionIdle,
			},
			{
				ID:       "sib-hidden-child",
				ParentID: "sib",
				Title:    "Hidden sibling child",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     status.SessionError,
			},
			{
				ID:       "par-hidden-child",
				ParentID: "par",
				Title:    "Hidden parent branch",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     status.SessionWaiting,
			},
			{
				ID:           "child-sub",
				ParentID:     "cur",
				Title:        "API contract worker",
				Relation:     threadpanel.CollabRelationChildSession,
				Subscription: threadpanel.CollabSubscriptionSubscribed,
				Runtime:      status.RuntimeAgent,
				Tone:         status.SessionRunning,
				Worktree:     "wt/api-contract",
				Summary:      "Checking request schema invariants",
				StartedAt:    now.Add(-4 * time.Minute),
				CanStop:      true,
				DefaultOpen:  true,
			},
			{
				ID:        "sub-leaf",
				ParentID:  "child-sub",
				Title:     "Schema diff subagent",
				Relation:  threadpanel.CollabRelationSubagent,
				Tone:      status.SessionRunning,
				StartedAt: now.Add(-12 * time.Second),
				CanStop:   true,
			},
			{
				ID:        "deep-l4",
				ParentID:  "sub-leaf",
				Title:     "Layer four hidden worker",
				Relation:  threadpanel.CollabRelationChildSession,
				Tone:      status.SessionIdle,
				StartedAt: now.Add(-2 * time.Minute),
			},
			{
				ID:        "deep-l5",
				ParentID:  "deep-l4",
				Title:     "Layer five hidden worker",
				Relation:  threadpanel.CollabRelationSubagent,
				Tone:      status.SessionIdle,
				StartedAt: now.Add(-1 * time.Minute),
			},
			{
				ID:           "child-fork",
				ParentID:     "cur",
				Title:        "Release notes fork",
				Relation:     threadpanel.CollabRelationChildSession,
				Subscription: threadpanel.CollabSubscriptionUnwatched,
				Origin:       threadpanel.CollabOriginFork,
				Runtime:      status.RuntimeAgent,
				Tone:         status.SessionIdle,
				Summary:      "Forked into release queue",
				CanStop:      true,
			},
			{
				ID:       "fork-hidden",
				ParentID: "child-fork",
				Title:    "Hidden fork descendant",
				Relation: threadpanel.CollabRelationSubagent,
				Tone:     status.SessionWaiting,
			},
			{
				ID:           "child-unwatched",
				ParentID:     "cur",
				Title:        "Benchmark watcher",
				Relation:     threadpanel.CollabRelationChildSession,
				Subscription: threadpanel.CollabSubscriptionUnwatched,
				Origin:       threadpanel.CollabOriginCrossModelFork,
				Runtime:      status.RuntimeCLI,
				Tone:         status.SessionIdle,
				CanStop:      true,
			},
			{
				ID:       "unwatched-hidden",
				ParentID: "child-unwatched",
				Title:    "Hidden unwatched descendant",
				Relation: threadpanel.CollabRelationSubagent,
				Tone:     status.SessionError,
			},
			{
				ID:        "l2-subagent",
				ParentID:  "cur",
				Title:     "Quick lint check",
				Relation:  threadpanel.CollabRelationSubagent,
				Tone:      status.SessionRunning,
				StartedAt: now.Add(-(time.Hour + 12*time.Minute)),
				CanStop:   false,
			},
			{
				ID:       "l2-subagent-hidden",
				ParentID: "l2-subagent",
				Title:    "Hidden subagent child",
				Relation: threadpanel.CollabRelationSubagent,
				Tone:     status.SessionWaiting,
			},
			{
				ID:         "done-1",
				ParentID:   "cur",
				Title:      "Finished unit sweep",
				Relation:   threadpanel.CollabRelationChildSession,
				Runtime:    status.RuntimeExec,
				Tone:       status.SessionIdle,
				StartedAt:  now.Add(-10*time.Minute - 18*time.Second),
				FinishedAt: now.Add(-9 * time.Minute),
				Duration:   time.Minute + 18*time.Second,
				Completed:  true,
				CanStop:    true,
				Summary:    "All 42 assertions passed",
			},
		},
	}
}

func TestCollaborationNilStatePanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected CollaborationPanel to panic when state is nil")
		}
	}()
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		threadpanel.CollaborationPanel(nil, threadpanel.CollaborationData{}, threadpanel.CollaborationOptions{})
	}, 360, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
}

func TestCollaborationDefaultFilterAndCompletedSection(t *testing.T) {
	var state threadpanel.CollaborationState
	var prefs threadpanel.CollaborationPrefs
	data := sampleCollabData()
	var opened []string
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.CollaborationPanel(&state, data, threadpanel.CollaborationOptions{
			Prefs:        &prefs,
			ReduceMotion: true,
			OnOpen:       func(id string) { opened = append(opened, id) },
		})
	}, 380, 720, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	if prefs.EffectiveFilter() != threadpanel.CollabFilterActive {
		t.Fatalf("expected zero-value Filter to normalize to Active, got %q", prefs.EffectiveFilter())
	}
	// sampleCollabData has 3 Context + 4 Child Sessions + 1 Subagent = 8 active rows,
	// plus 1 Completed row = 9 total rows.
	activeRadio, ok := tt.AccessByRole(ui.RoleRadio, "Active 8")
	if !ok {
		t.Fatalf("missing Active 8 filter segment, texts=%v", tt.Texts())
	}
	allRadio, ok := tt.AccessByRole(ui.RoleRadio, "All 9")
	if !ok {
		t.Fatalf("missing All 9 filter segment, texts=%v", tt.Texts())
	}
	if tt.HasText("5") {
		t.Fatal("standalone orphan active-count '5' must not render outside segmented control")
	}
	if activeRadio.Bounds.X >= allRadio.Bounds.X {
		t.Fatalf("expected Active segment first (left of All), got active.X=%.1f all.X=%.1f",
			activeRadio.Bounds.X, allRadio.Bounds.X)
	}

	// Context rows remain visible in Active mode while Completed section is hidden.
	for _, want := range []string{"Release coordinator", "Refactor session layout", "Docs cleanup peer", "API contract worker"} {
		if !tt.HasText(want) {
			t.Fatalf("expected %q visible in Active filter", want)
		}
	}
	if tt.HasText("Completed · 1") || tt.HasText("Finished unit sweep") {
		t.Fatal("completed section and item must be hidden in Active filter")
	}

	// Switch to All: Completed section appears collapsed by default.
	tt.ClickAt(ui.Point{X: allRadio.Bounds.X + allRadio.Bounds.W/2, Y: allRadio.Bounds.Y + allRadio.Bounds.H/2})
	tt.Frame()
	if prefs.Filter != threadpanel.CollabFilterAll {
		t.Fatalf("expected Filter to switch to All, got %q", prefs.Filter)
	}
	if state.CompletedOpen == nil || *state.CompletedOpen {
		t.Fatal("expected CompletedOpen initialized to false (collapsed)")
	}
	toggle, ok := tt.AccessByRole(ui.RoleButton, "Completed · 1")
	if !ok {
		t.Fatal("expected collapsed Completed · 1 header in All mode")
	}
	if tt.HasText("Finished unit sweep") {
		t.Fatal("completed item should remain hidden while Completed section is collapsed")
	}

	// Expand Completed section and click settled item.
	tt.ClickAt(ui.Point{X: toggle.Bounds.X + toggle.Bounds.W/2, Y: toggle.Bounds.Y + toggle.Bounds.H/2})
	tt.Frame()
	if !*state.CompletedOpen {
		t.Fatal("expected CompletedOpen true after clicking header")
	}
	doneRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Finished unit sweep")
	if !ok {
		t.Fatal("expected Finished unit sweep row after expanding Completed")
	}
	tt.ClickAt(ui.Point{X: doneRow.Bounds.X + doneRow.Bounds.W/2, Y: doneRow.Bounds.Y + doneRow.Bounds.H/2})
	tt.Frame()
	if fmt.Sprint(opened) != "[done-1]" {
		t.Fatalf("expected OnOpen(done-1), got %v", opened)
	}
}

func TestCollaborationRelationAndSubscriptionBoundaries(t *testing.T) {
	for _, tc := range []struct {
		locale        string
		secContext    string
		secChildren   string
		secSubagents  string
		forkOrigin    string
		crossOrigin   string
		unwatched     string
		watched       string
		redundantText string
	}{
		{
			locale: "en", secContext: "Context", secChildren: "Child Sessions", secSubagents: "Subagents",
			forkOrigin: "Fork", crossOrigin: "Relay", unwatched: "Unwatched", watched: "Watched",
			redundantText: "Child",
		},
		{
			locale: "zh-Hans", secContext: "上级与兄弟", secChildren: "子会话", secSubagents: "子 Agent",
			forkOrigin: "Fork", crossOrigin: "接续", unwatched: "未订阅", watched: "已订阅",
			redundantText: "子会话",
		},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			var state threadpanel.CollaborationState
			prefs := threadpanel.CollaborationPrefs{Filter: threadpanel.CollabFilterAll}
			open := true
			state.CompletedOpen = &open
			data := sampleCollabData()
			// Explicitly subscribe the sibling in Section 1 and try marking a subagent unwatched
			// (subagent must remain forced Subscribed).
			data.Members[2].Subscription = threadpanel.CollabSubscriptionSubscribed
			data.Members[13].Subscription = threadpanel.CollabSubscriptionUnwatched
			// Add duplicate ID and cycle to verify deduplication and cycle safety.
			data.Members = append(data.Members,
				threadpanel.CollabMember{ID: "child-sub", ParentID: "cur", Title: "Duplicate should be skipped"},
				threadpanel.CollabMember{ID: "cyc-a", ParentID: "cyc-b", Title: "Cycle A"},
				threadpanel.CollabMember{ID: "cyc-b", ParentID: "cyc-a", Title: "Cycle B"},
			)

			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
				threadpanel.CollaborationPanel(&state, threadpanel.CollaborationData{}, threadpanel.CollaborationOptions{Snapshot: func() (threadpanel.CollaborationData, threadpanel.CollaborationOptions) {
					return data, threadpanel.CollaborationOptions{Prefs: &prefs, ReduceMotion: true}
				}})
			}, 440, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Frame()

			// All three active section headings and (+2) pill render.
			for _, label := range []string{tc.secContext, tc.secChildren, tc.secSubagents, "(+2)"} {
				if !tt.HasText(label) {
					t.Fatalf("locale %s: expected label %q to render", tc.locale, label)
				}
			}
			// Main rows stay slim: inline Origin (Fork/Relay) and Subscription (Watched/Unwatched) pills
			// must NOT appear visibly on main rows (they live in HoverCard and Description).
			for _, inlineForbidden := range []string{tc.forkOrigin, tc.crossOrigin, tc.unwatched, tc.watched} {
				if tt.HasText(inlineForbidden) {
					t.Fatalf("locale %s: inline pill %q must not clutter main row", tc.locale, inlineForbidden)
				}
			}

			// Descendants under Sibling, Parent, Unwatched (including Fork/CrossModelFork),
			// Layer-2 Subagent, Layer-3 ceiling (Layer 4 & 5), duplicates, and cycles must NOT render.
			forbidden := []string{
				"Hidden sibling child",
				"Hidden parent branch",
				"Hidden fork descendant",
				"Hidden unwatched descendant",
				"Hidden subagent child",
				"Layer four hidden worker",
				"Layer five hidden worker",
				"Duplicate should be skipped",
				"Cycle A",
				"Cycle B",
			}
			for _, text := range forbidden {
				if tt.HasText(text) {
					t.Fatalf("locale %s: forbidden hidden item %q rendered", tc.locale, text)
				}
			}

			// Hard pixel geometry check on rendered image: every Layer-2 row in Child Sessions
			// aligns its provider/fallback icon on the exact same vertical X axis (parent chevron
			// stays inside the 16-DIP leading slot), Layer-3 child's icon sits strictly to the right
			// of its parent's icon (aligned with parent's title column at +20 DIP), and the vertical
			// tree guide stops at the last child without bleeding into the next Layer-2 sibling.
			l2Row, ok := tt.AccessByRole(ui.RoleTreeItem, "API contract worker")
			if !ok {
				t.Fatal("missing Layer-2 tree item")
			}
			l3Row, ok := tt.AccessByRole(ui.RoleTreeItem, "Schema diff subagent")
			if !ok {
				t.Fatal("missing Layer-3 tree item")
			}
			forkRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Release notes fork")
			if !ok {
				t.Fatal("missing Layer-2 fork leaf tree item")
			}
			unwatchedRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Benchmark watcher")
			if !ok {
				t.Fatal("missing Layer-2 unwatched leaf tree item")
			}
			if l3Row.Bounds.Y <= l2Row.Bounds.Y || forkRow.Bounds.Y <= l3Row.Bounds.Y {
				t.Fatalf("unexpected vertical tree order: l2.Y=%.1f l3.Y=%.1f nextL2.Y=%.1f",
					l2Row.Bounds.Y, l3Row.Bounds.Y, forkRow.Bounds.Y)
			}
			img := tt.Image()
			canvas := img.RGBAAt(int(forkRow.Bounds.X)+2, int(forkRow.Bounds.Y)+2)
			firstInkX := func(row ui.AccessInfo, minX, maxX int) int {
				t.Helper()
				y0 := int(row.Bounds.Y) + int(row.Bounds.H)/2 - 4
				y1 := int(row.Bounds.Y) + int(row.Bounds.H)/2 + 4
				for x := minX; x <= maxX; x++ {
					for y := y0; y <= y1; y++ {
						if img.RGBAAt(x, y) != canvas {
							return x
						}
					}
				}
				return -1
			}
			rowLeft := int(l2Row.Bounds.X)
			// Layer-2 expandable parent has a chevron inside [rowLeft+6, rowLeft+22],
			// while leaf siblings have an empty 16-DIP spacer in that slot.
			if chX := firstInkX(l2Row, rowLeft+6, rowLeft+22); chX < 0 {
				t.Fatalf("expected disclosure chevron inside parent 16-DIP slot [%d..%d]", rowLeft+6, rowLeft+22)
			}
			if spX := firstInkX(forkRow, rowLeft+6, rowLeft+24); spX >= 0 {
				t.Fatalf("leaf Layer-2 sibling should keep leading 16-DIP spacer empty, found ink at X=%d", spX)
			}
			// All Layer-2 leading icons occupy the same slot [rowLeft+28..rowLeft+42];
			// identical fallback glyphs (RuntimeAgent on parent & fork) start at the exact same X.
			parentIconX := firstInkX(l2Row, rowLeft+26, rowLeft+43)
			forkIconX := firstInkX(forkRow, rowLeft+26, rowLeft+43)
			unwatchedIconX := firstInkX(unwatchedRow, rowLeft+26, rowLeft+43)
			if parentIconX < 0 || forkIconX < 0 || unwatchedIconX < 0 {
				t.Fatalf("missing Layer-2 leading icons: parent=%d fork=%d unwatched=%d", parentIconX, forkIconX, unwatchedIconX)
			}
			if parentIconX != forkIconX {
				t.Fatalf("Layer-2 identical icons misaligned: parent=%d fork=%d", parentIconX, forkIconX)
			}
			if unwatchedIconX < rowLeft+28 || unwatchedIconX > rowLeft+33 {
				t.Fatalf("Layer-2 leaf icon outside leading icon slot: got %d want [%d..%d]", unwatchedIconX, rowLeft+28, rowLeft+33)
			}
			// Layer-3 child's leading icon starts clearly to the right of its parent's icon (+18 DIP min),
			// aligned with parent's title column (rowLeft+48), after the tree guide tick (rowLeft+45).
			childIconX := firstInkX(l3Row, rowLeft+47, rowLeft+64)
			if childIconX < parentIconX+18 {
				t.Fatalf("Layer-3 child icon must sit strictly right of parent icon (+18 DIP min): parentIconX=%d childIconX=%d",
					parentIconX, childIconX)
			}
			// Tree guide rail (center X = rowLeft+35) must NOT bleed below the last child's midline.
			gapY := int(l3Row.Bounds.Y + l3Row.Bounds.H - 3)
			for _, guideX := range []int{rowLeft + 34, rowLeft + 35} {
				if px := img.RGBAAt(guideX, gapY); px != (color.RGBA{}) && px != canvas {
					t.Fatalf("tree guide bled below last child midline at (%d,%d): got %v want canvas %v", guideX, gapY, px, canvas)
				}
			}

			// Redundant current/sibling bloodline text tags must NOT render visibly,
			// while Parent renders a subtle inline badge right after its title and
			// accessibility descriptions retain relation metadata.
			forbiddenTags := []string{"Current", "Sibling"}
			wantParentTag := "Parent"
			wantParentDesc := "Parent"
			if tc.locale == "zh-Hans" {
				forbiddenTags = []string{"当前", "兄弟"}
				wantParentTag = "父"
				wantParentDesc = "父"
			}
			sawParentTag := false
			for _, visible := range tt.Texts() {
				if visible == wantParentTag {
					sawParentTag = true
				}
				for _, tag := range forbiddenTags {
					if visible == tag {
						t.Fatalf("locale %s: redundant bloodline tail tag %q rendered visibly", tc.locale, tag)
					}
				}
			}
			if !sawParentTag {
				t.Fatalf("locale %s: expected inline Parent badge %q beside parent title", tc.locale, wantParentTag)
			}
			parRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Release coordinator")
			if !ok || !strings.Contains(parRow.Description, wantParentDesc) {
				t.Fatalf("locale %s: expected parent relation %q preserved in Description, ok=%v desc=%q", tc.locale, wantParentDesc, ok, parRow.Description)
			}

			// Redundant Layer-2 relation tags are omitted in dedicated Child Sessions / Subagents sections.
			if strings.Contains(l2Row.Description, "· "+tc.redundantText+" ·") {
				t.Fatalf("unexpected redundant Layer-2 tag %q in %q", tc.redundantText, l2Row.Description)
			}
			// Subagents stay forced Subscribed even when caller passes Unwatched, and expose Immediate delivery.
			subRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Quick lint check")
			if !ok {
				t.Fatal("missing Subagents tree item")
			}
			wantImmediate := "Immediate"
			if tc.locale == "zh-Hans" {
				wantImmediate = "立刻"
			}
			if !strings.Contains(subRow.Description, tc.watched) || !strings.Contains(subRow.Description, wantImmediate) || strings.Contains(subRow.Description, tc.unwatched) {
				t.Fatalf("subagent row must normalize to %s · %s in Description, got %q", tc.watched, wantImmediate, subRow.Description)
			}

			// Sibling, Unwatched/Fork, Subagent, and Layer-3 rows must not be expandable.
			for _, leafName := range []string{"Docs cleanup peer", "Release notes fork", "Benchmark watcher", "Quick lint check", "Schema diff subagent"} {
				item, ok := tt.AccessByRole(ui.RoleTreeItem, leafName)
				if !ok {
					t.Fatalf("missing tree item %q", leafName)
				}
				if item.Expanded {
					t.Fatalf("leaf item %q unexpectedly marked expanded", leafName)
				}
			}
			if l3Row.Level != 2 {
				t.Fatalf("expected Layer-3 tree item level=2 inside child-sessions tree, got %d", l3Row.Level)
			}
			// Collapse Layer-2 via keyboard Left arrow and verify Layer-3 hides.
			tt.ClickAt(ui.Point{X: l2Row.Bounds.X + l2Row.Bounds.W/2, Y: l2Row.Bounds.Y + l2Row.Bounds.H/2})
			tt.Frame()
			tt.Key(0, ui.KeyLeft)
			tt.Frame()
			if tt.HasText("Schema diff subagent") {
				t.Fatal("expected Layer-3 child hidden after collapsing Layer-2 parent")
			}
		})
	}

	// Empty sections render 0 px and are omitted cleanly.
	var emptySecState threadpanel.CollaborationState
	onlyContext := threadpanel.CollaborationData{
		CurrentID: "cur",
		Members: []threadpanel.CollabMember{
			{ID: "cur", Title: "Solo session", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionIdle},
		},
	}
	emptySecTT := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		threadpanel.CollaborationPanel(&emptySecState, threadpanel.CollaborationData{}, threadpanel.CollaborationOptions{Snapshot: func() (threadpanel.CollaborationData, threadpanel.CollaborationOptions) {
			return onlyContext, threadpanel.CollaborationOptions{ReduceMotion: true}
		}})
	}, 360, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	emptySecTT.SetLocale("en")
	emptySecTT.Frame()
	if !emptySecTT.HasText("Context") || emptySecTT.HasText("Child Sessions") || emptySecTT.HasText("Subagents") {
		t.Fatalf("empty Child Sessions / Subagents sections must be omitted cleanly, texts=%v", emptySecTT.Texts())
	}
}

func TestCollaborationCollapsedStatusPriorityBubbling(t *testing.T) {
	now := sampleCollabNow()
	cases := []struct {
		name       string
		parentTone status.SessionTone
		childSub   threadpanel.CollabSubscription
		children   []threadpanel.CollabMember
		wantTone   status.SessionTone
	}{
		{
			name:       "waiting over idle",
			parentTone: status.SessionIdle,
			children: []threadpanel.CollabMember{
				{ID: "c1", ParentID: "p", Title: "c1", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionWaiting},
			},
			wantTone: status.SessionWaiting,
		},
		{
			name:       "waiting over error",
			parentTone: status.SessionError,
			children: []threadpanel.CollabMember{
				{ID: "c1", ParentID: "p", Title: "c1", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionWaiting},
			},
			wantTone: status.SessionWaiting,
		},
		{
			name:       "error over running and sanitized unread",
			parentTone: status.SessionRunning,
			children: []threadpanel.CollabMember{
				{ID: "c1", ParentID: "p", Title: "c1", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionUnread},
				{ID: "c2", ParentID: "p", Title: "c2", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionError},
			},
			wantTone: status.SessionError,
		},
		{
			name:       "unread sanitized to idle so running wins",
			parentTone: status.SessionRunning,
			children: []threadpanel.CollabMember{
				{ID: "c1", ParentID: "p", Title: "c1", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionUnread},
			},
			wantTone: status.SessionRunning,
		},
		{
			name:       "standalone unread child sanitizes to idle",
			parentTone: status.SessionIdle,
			children: []threadpanel.CollabMember{
				{ID: "c1", ParentID: "p", Title: "c1", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionUnread},
			},
			wantTone: status.SessionIdle,
		},
		{
			name:       "running over idle",
			parentTone: status.SessionIdle,
			children: []threadpanel.CollabMember{
				{ID: "c1", ParentID: "p", Title: "c1", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionRunning},
			},
			wantTone: status.SessionRunning,
		},
		{
			name:       "deep layer4 waiting bubbles through layer3 to collapsed layer2",
			parentTone: status.SessionIdle,
			children: []threadpanel.CollabMember{
				{ID: "c1", ParentID: "p", Title: "L3 child", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionIdle},
				{ID: "c2", ParentID: "c1", Title: "L4 waiting", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionWaiting},
			},
			wantTone: status.SessionWaiting,
		},
		{
			name:       "unwatched fork parent never bubbles child waiting",
			parentTone: status.SessionIdle,
			childSub:   threadpanel.CollabSubscriptionUnwatched,
			children: []threadpanel.CollabMember{
				{ID: "c1", ParentID: "p", Title: "c1", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionWaiting},
			},
			wantTone: status.SessionIdle,
		},
		{
			name:       "unwatched parent never bubbles child error",
			parentTone: status.SessionIdle,
			childSub:   threadpanel.CollabSubscriptionUnwatched,
			children: []threadpanel.CollabMember{
				{ID: "c1", ParentID: "p", Title: "c1", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionError},
			},
			wantTone: status.SessionIdle,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var state threadpanel.CollaborationState
			var wantStatusText string
			members := []threadpanel.CollabMember{
				{ID: "cur", Title: "Current", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionIdle},
				{
					ID:           "p",
					ParentID:     "cur",
					Title:        "Parent worker",
					Relation:     threadpanel.CollabRelationChildSession,
					Subscription: tc.childSub,
					Tone:         tc.parentTone,
					DefaultOpen:  false,
				},
			}
			members = append(members, tc.children...)
			data := threadpanel.CollaborationData{CurrentID: "cur", Now: now, Members: members}

			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				wantStatusText = status.SessionStatusText(tc.wantTone)
				threadpanel.CollaborationPanel(&state, data, threadpanel.CollaborationOptions{ReduceMotion: true})
			}, 380, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()

			row, ok := tt.AccessByRole(ui.RoleTreeItem, "Parent worker")
			if !ok {
				t.Fatal("missing Parent worker row")
			}
			if !strings.Contains(row.Description, wantStatusText) {
				t.Fatalf("expected collapsed row description to contain %q, got %q", wantStatusText, row.Description)
			}
		})
	}

	// Expanding a Layer-2 parent restores its own status while its Layer-3 node keeps bubbling Layer-4.
	var state threadpanel.CollaborationState
	var idleText, waitText string
	open := true
	state.Expanded = map[string]*bool{"p": &open}
	data := threadpanel.CollaborationData{
		CurrentID: "cur",
		Now:       now,
		Members: []threadpanel.CollabMember{
			{ID: "cur", Title: "Current", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionIdle},
			{ID: "p", ParentID: "cur", Title: "Parent worker", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionIdle},
			{ID: "l3", ParentID: "p", Title: "L3 child", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionIdle},
			{ID: "l4", ParentID: "l3", Title: "L4 waiting", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionWaiting},
		},
	}
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		idleText = status.SessionStatusText(status.SessionIdle)
		waitText = status.SessionStatusText(status.SessionWaiting)
		threadpanel.CollaborationPanel(&state, data, threadpanel.CollaborationOptions{ReduceMotion: true})
	}, 380, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	pRow, _ := tt.AccessByRole(ui.RoleTreeItem, "Parent worker")
	l3Row, _ := tt.AccessByRole(ui.RoleTreeItem, "L3 child")
	if !strings.Contains(pRow.Description, idleText) {
		t.Fatalf("expanded parent should show its own %q status, got %q", idleText, pRow.Description)
	}
	if !strings.Contains(l3Row.Description, waitText) {
		t.Fatalf("Layer-3 node with hidden (+1) descendant should bubble %q, got %q", waitText, l3Row.Description)
	}
}

func TestCollaborationHoverOrderHold(t *testing.T) {
	now := sampleCollabNow()
	var state threadpanel.CollaborationState
	data := threadpanel.CollaborationData{
		CurrentID: "cur",
		Now:       now,
		Members: []threadpanel.CollabMember{
			{ID: "cur", Title: "Current", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionIdle},
			{ID: "w1", ParentID: "cur", Title: "Worker Alpha", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionRunning, StartedAt: now.Add(-10 * time.Second), DefaultOpen: true},
			{ID: "s1", ParentID: "w1", Title: "Sub One", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionIdle},
			{ID: "s2", ParentID: "w1", Title: "Sub Two", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionIdle},
			{ID: "w2", ParentID: "cur", Title: "Worker Beta", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionRunning, StartedAt: now.Add(-20 * time.Second)},
			{ID: "w3", ParentID: "cur", Title: "Worker Gamma", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionIdle},
		},
	}

	var waitText string
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		waitText = status.SessionStatusText(status.SessionWaiting)
		threadpanel.CollaborationPanel(&state, threadpanel.CollaborationData{}, threadpanel.CollaborationOptions{Snapshot: func() (threadpanel.CollaborationData, threadpanel.CollaborationOptions) {
			return data, threadpanel.CollaborationOptions{ReduceMotion: true}
		}})
	}, 380, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	rowY := func(label string) float32 {
		t.Helper()
		item, ok := tt.AccessByRole(ui.RoleTreeItem, label)
		if !ok {
			t.Fatalf("missing row %q", label)
		}
		return item.Bounds.Y
	}
	assertOrder := func(labels ...string) {
		t.Helper()
		for i := 1; i < len(labels); i++ {
			prev, curr := rowY(labels[i-1]), rowY(labels[i])
			if prev >= curr {
				t.Fatalf("expected %q (Y=%.1f) above %q (Y=%.1f)", labels[i-1], prev, labels[i], curr)
			}
		}
	}

	assertOrder("Worker Alpha", "Sub One", "Sub Two", "Worker Beta", "Worker Gamma")

	// Hover inside list area over Worker Beta.
	beta, _ := tt.AccessByRole(ui.RoleTreeItem, "Worker Beta")
	tt.MoveTo(ui.Point{X: beta.Bounds.X + beta.Bounds.W/2, Y: beta.Bounds.Y + beta.Bounds.H/2})
	tt.Frame()

	// Reorder roots & Layer-3 children and update Worker Beta status/elapsed in place.
	data.Now = now.Add(45 * time.Second)
	data.Members = []threadpanel.CollabMember{
		{ID: "cur", Title: "Current", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionIdle},
		{ID: "w3", ParentID: "cur", Title: "Worker Gamma", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionIdle},
		{ID: "w2", ParentID: "cur", Title: "Worker Beta", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionWaiting, StartedAt: now.Add(-20 * time.Second)},
		{ID: "w1", ParentID: "cur", Title: "Worker Alpha", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionRunning, StartedAt: now.Add(-10 * time.Second), DefaultOpen: true},
		{ID: "s2", ParentID: "w1", Title: "Sub Two", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionIdle},
		{ID: "s1", ParentID: "w1", Title: "Sub One", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionIdle},
	}
	state.Refresh()
	tt.Frame()

	assertOrder("Worker Alpha", "Sub One", "Sub Two", "Worker Beta", "Worker Gamma")
	betaUpdated, _ := tt.AccessByRole(ui.RoleTreeItem, "Worker Beta")
	if !strings.Contains(betaUpdated.Description, waitText) || !strings.Contains(betaUpdated.Description, "1m") {
		t.Fatalf("expected Worker Beta live status/duration to update in place while order held, got %q", betaUpdated.Description)
	}

	// Remove Worker Beta (mark completed) and prepend Worker Delta while still hovered:
	// Beta drops cleanly, Alpha/Gamma stay ordered, and Delta appends at the tail.
	data.Members = []threadpanel.CollabMember{
		{ID: "cur", Title: "Current", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionIdle},
		{ID: "w4", ParentID: "cur", Title: "Worker Delta", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionRunning},
		{ID: "w3", ParentID: "cur", Title: "Worker Gamma", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionIdle},
		{ID: "w2", ParentID: "cur", Title: "Worker Beta", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionIdle, Completed: true},
		{ID: "w1", ParentID: "cur", Title: "Worker Alpha", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionRunning, DefaultOpen: true},
		{ID: "s2", ParentID: "w1", Title: "Sub Two", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionIdle},
		{ID: "s1", ParentID: "w1", Title: "Sub One", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionIdle},
	}
	state.Refresh()
	tt.Frame()

	if tt.HasText("Worker Beta") {
		t.Fatal("completed Worker Beta should drop from active list even while hovered")
	}
	assertOrder("Worker Alpha", "Sub One", "Sub Two", "Worker Gamma", "Worker Delta")

	// Move pointer out of list area (to header top corner): natural order resumes immediately.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	tt.Frame()
	assertOrder("Worker Delta", "Worker Gamma", "Worker Alpha", "Sub Two", "Sub One")
}

func TestCollaborationGranularStopAndOpenCallbacks(t *testing.T) {
	var state threadpanel.CollaborationState
	prefs := threadpanel.CollaborationPrefs{Filter: threadpanel.CollabFilterAll}
	openCompleted := true
	state.CompletedOpen = &openCompleted
	data := sampleCollabData()
	// Also test Sibling with CanStop: true and explicit Subscribed (still forbidden!).
	data.Members[2].CanStop = true
	data.Members[2].Subscription = threadpanel.CollabSubscriptionSubscribed

	var opened, openedTab, stopped []string
	var toggled []string
	withStop := ui.NewSignal(true)
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		opts := threadpanel.CollaborationOptions{
			Prefs:        &prefs,
			ReduceMotion: true,
			OnOpen:       func(id string) { opened = append(opened, id) },
			OnOpenInTab:  func(id string) { openedTab = append(openedTab, id) },
			OnToggleSubscription: func(id string, sub bool) {
				toggled = append(toggled, fmt.Sprintf("%s=%t", id, sub))
			},
		}
		threadpanel.CollaborationPanel(&state, threadpanel.CollaborationData{}, threadpanel.CollaborationOptions{Snapshot: func() (threadpanel.CollaborationData, threadpanel.CollaborationOptions) {
			live := opts
			if withStop.Get() {
				live.OnStop = func(id string) { stopped = append(stopped, id) }
			}
			return data, live
		}})
	}, 420, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	// Hover every row to reveal trailing actions: Stop button must ONLY appear on
	// active, subscribed dispatched rows with CanStop == true. (RoleTreeItem is a
	// leaf in the platform accessibility tree, so tt.Find locates native buttons
	// rendered inside the row.)
	for _, allowed := range []struct {
		rowLabel string
		stopName string
	}{
		{"API contract worker", "Hold to stop: API contract worker"},
		{"Schema diff subagent", "Hold to stop: Schema diff subagent"},
	} {
		row, ok := tt.AccessByRole(ui.RoleTreeItem, allowed.rowLabel)
		if !ok {
			t.Fatalf("missing allowed row %q", allowed.rowLabel)
		}
		tt.MoveTo(ui.Point{X: row.Bounds.X + 24, Y: row.Bounds.Y + row.Bounds.H/2})
		tt.Frame()
		if _, ok := tt.Find(allowed.stopName); !ok {
			t.Fatalf("expected Stop button %q while hovering %q", allowed.stopName, allowed.rowLabel)
		}
	}
	for _, disallowed := range []struct {
		rowLabel string
		stopName string
	}{
		{"Release coordinator", "Hold to stop: Release coordinator"},
		{"Refactor session layout", "Hold to stop: Refactor session layout"},
		{"Docs cleanup peer", "Hold to stop: Docs cleanup peer"},
		{"Release notes fork", "Hold to stop: Release notes fork"},
		{"Benchmark watcher", "Hold to stop: Benchmark watcher"},
		{"Quick lint check", "Hold to stop: Quick lint check"},
		{"Finished unit sweep", "Hold to stop: Finished unit sweep"},
	} {
		row, ok := tt.AccessByRole(ui.RoleTreeItem, disallowed.rowLabel)
		if !ok {
			t.Fatalf("missing disallowed row %q", disallowed.rowLabel)
		}
		tt.MoveTo(ui.Point{X: row.Bounds.X + 24, Y: row.Bounds.Y + row.Bounds.H/2})
		tt.Frame()
		if _, ok := tt.Find(disallowed.stopName); ok {
			t.Fatalf("Stop button %q must NOT be rendered even while hovering %q", disallowed.stopName, disallowed.rowLabel)
		}
	}
	// Move away so the subsequent title-stability check enters hover from rest.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()

	// Hovering API contract worker reveals Stop & Open-in-tab without shifting the title X position.
	titleBefore, _ := tt.Find("API contract worker")
	row, _ := tt.AccessByRole(ui.RoleTreeItem, "API contract worker")
	tt.MoveTo(ui.Point{X: row.Bounds.X + 24, Y: row.Bounds.Y + row.Bounds.H/2})
	tt.Frame()
	titleAfter, _ := tt.Find("API contract worker")
	if titleBefore.X != titleAfter.X {
		t.Fatalf("row title shifted horizontally on hover: before=%.1f after=%.1f", titleBefore.X, titleAfter.X)
	}

	stopRect, ok := tt.Find("Hold to stop: API contract worker")
	if !ok {
		t.Fatal("missing hovered Hold to stop button")
	}
	stopX, stopY := stopRect.X+stopRect.W/2, stopRect.Y+stopRect.H/2
	// A quick click or early release must NOT trigger OnStop.
	tt.ClickAt(ui.Point{X: stopX, Y: stopY})
	tt.Frame()
	tt.Press(ui.Point{X: stopX, Y: stopY}, 0)
	tt.Advance(300 * time.Millisecond)
	tt.Release(ui.Point{X: stopX, Y: stopY})
	tt.Frame()
	if len(stopped) != 0 {
		t.Fatalf("quick click or partial hold must not fire OnStop, got %v", stopped)
	}
	// A continuous 600ms hold confirms and fires OnStop exactly once.
	tt.Press(ui.Point{X: stopX, Y: stopY}, 0)
	tt.Advance(600 * time.Millisecond)
	tt.Release(ui.Point{X: stopX, Y: stopY})
	tt.Frame()
	if fmt.Sprint(stopped) != "[child-sub]" {
		t.Fatalf("expected OnStop only for child-sub after 600ms hold, got %v", stopped)
	}

	tabRect, ok := tt.Find("Open in tab: API contract worker")
	if !ok {
		t.Fatal("missing Open in tab button")
	}
	tt.ClickAt(ui.Point{X: tabRect.X + tabRect.W/2, Y: tabRect.Y + tabRect.H/2})
	tt.Frame()
	if fmt.Sprint(openedTab) != "[child-sub]" {
		t.Fatalf("expected OnOpenInTab only for child-sub, got %v", openedTab)
	}

	// Keyboard focus traverses Row -> Open in tab -> Unsubscribe -> Hold to stop -> Shift+Tab back to Row.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.ClickAt(ui.Point{X: row.Bounds.X + 48, Y: row.Bounds.Y + row.Bounds.H/2})
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Open in tab: API contract worker") {
		t.Fatal("expected Tab from focused row to enter Open in tab action")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Unsubscribe: API contract worker") {
		t.Fatal("expected Tab from Open in tab to enter Unsubscribe action")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if fmt.Sprint(toggled) != "[child-sub=false]" {
		t.Fatalf("expected OnToggleSubscription(child-sub, false), got %v", toggled)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Hold to stop: API contract worker") {
		t.Fatal("expected Tab from Unsubscribe to enter Hold to stop action")
	}
	// Keyboard Space hold confirms Stop after 600ms without firing on quick tap.
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if fmt.Sprint(stopped) != "[child-sub]" {
		t.Fatalf("quick Space tap must not trigger Stop, got %v", stopped)
	}
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(600 * time.Millisecond)
	tt.KeyRelease(0, ui.KeySpace)
	tt.Frame()
	if fmt.Sprint(stopped) != "[child-sub child-sub]" {
		t.Fatalf("expected 600ms keyboard Space hold to confirm Stop, got %v", stopped)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Unsubscribe: API contract worker") {
		t.Fatal("expected Shift+Tab from Hold to stop to return to Unsubscribe")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Open in tab: API contract worker") {
		t.Fatal("expected Shift+Tab from Unsubscribe to return to Open in tab")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("API contract worker") {
		t.Fatal("expected Shift+Tab from Open in tab to return to row")
	}
	opened = nil

	// Unwatched fork child shows Subscribe action; Subagent and Current omit subscription toggle.
	forkRow, _ := tt.AccessByRole(ui.RoleTreeItem, "Release notes fork")
	tt.MoveTo(ui.Point{X: forkRow.Bounds.X + 24, Y: forkRow.Bounds.Y + forkRow.Bounds.H/2})
	tt.Frame()
	subRect, ok := tt.Find("Subscribe: Release notes fork")
	if !ok {
		t.Fatal("expected Subscribe button on unwatched child session")
	}
	tt.ClickAt(ui.Point{X: subRect.X + subRect.W/2, Y: subRect.Y + subRect.H/2})
	tt.Frame()
	if fmt.Sprint(toggled) != "[child-sub=false child-fork=true]" {
		t.Fatalf("expected OnToggleSubscription(child-fork, true), got %v", toggled)
	}
	lintRow, _ := tt.AccessByRole(ui.RoleTreeItem, "Quick lint check")
	tt.MoveTo(ui.Point{X: lintRow.Bounds.X + 24, Y: lintRow.Bounds.Y + lintRow.Bounds.H/2})
	tt.Frame()
	if _, ok := tt.Find("Unsubscribe: Quick lint check"); ok {
		t.Fatal("subagent row must not render subscription toggle")
	}
	if _, ok := tt.Find("Subscribe: Quick lint check"); ok {
		t.Fatal("subagent row must not render subscribe toggle")
	}
	curRow, _ := tt.AccessByRole(ui.RoleTreeItem, "Refactor session layout")
	tt.MoveTo(ui.Point{X: curRow.Bounds.X + 24, Y: curRow.Bounds.Y + curRow.Bounds.H/2})
	tt.Frame()
	if _, ok := tt.Find("Subscribe: Refactor session layout"); ok {
		t.Fatal("current session row must not render subscription toggle")
	}
	parRow, _ := tt.AccessByRole(ui.RoleTreeItem, "Release coordinator")
	tt.MoveTo(ui.Point{X: parRow.Bounds.X + 24, Y: parRow.Bounds.Y + parRow.Bounds.H/2})
	tt.Frame()
	if _, ok := tt.Find("Subscribe: Release coordinator"); ok {
		t.Fatal("parent row must not render subscription toggle")
	}
	if _, ok := tt.Find("Unsubscribe: Release coordinator"); ok {
		t.Fatal("parent row must not render unsubscribe toggle")
	}
	doneRow, _ := tt.AccessByRole(ui.RoleTreeItem, "Finished unit sweep")
	tt.MoveTo(ui.Point{X: doneRow.Bounds.X + 24, Y: doneRow.Bounds.Y + doneRow.Bounds.H/2})
	tt.Frame()
	if _, ok := tt.Find("Unsubscribe: Finished unit sweep"); ok {
		t.Fatal("completed row must not render subscription toggle")
	}

	// Row click and Enter trigger OnOpen and update SelectedID.
	sibRow, _ := tt.AccessByRole(ui.RoleTreeItem, "Docs cleanup peer")
	tt.ClickAt(ui.Point{X: sibRow.Bounds.X + 24, Y: sibRow.Bounds.Y + sibRow.Bounds.H/2})
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if state.SelectedID != "sib" || fmt.Sprint(opened) != "[sib sib]" {
		t.Fatalf("expected SelectedID=sib and OnOpen twice, got selected=%q opened=%v", state.SelectedID, opened)
	}

	// When OnStop is nil, zero Stop buttons render even while hovered.
	withStop.Set(false)
	tt.MoveTo(ui.Point{X: row.Bounds.X + 24, Y: row.Bounds.Y + row.Bounds.H/2})
	tt.Frame()
	if _, ok := tt.Find("Hold to stop: API contract worker"); ok {
		t.Fatal("Hold to stop button must not render when OnStop is nil")
	}
}

func TestCollaborationElapsedConsistencyAndRuntimeColumnAlignment(t *testing.T) {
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
				ID:       "par",
				Title:    "Parent idle",
				Relation: threadpanel.CollabRelationParent,
				Runtime:  status.RuntimeAgent,
				Tone:     status.SessionIdle,
			},
			{
				ID:           "cur",
				ParentID:     "par",
				Title:        "Current running",
				Relation:     threadpanel.CollabRelationCurrent,
				Runtime:      status.RuntimeShell,
				RuntimeLabel: "zsh",
				Tone:         status.SessionRunning,
				StartedAt:    now.Add(-22 * time.Minute),
			},
			{
				ID:           "unwatched-running",
				ParentID:     "cur",
				Title:        "Relay benchmark",
				Relation:     threadpanel.CollabRelationChildSession,
				Subscription: threadpanel.CollabSubscriptionUnwatched,
				Origin:       threadpanel.CollabOriginCrossModelFork,
				Runtime:      status.RuntimeCLI,
				Tone:         status.SessionRunning,
				StartedAt:    now.Add(-8 * time.Minute),
			},
			{
				ID:           "child-exec",
				ParentID:     "cur",
				Title:        "Headless contract check",
				Relation:     threadpanel.CollabRelationChildSession,
				Subscription: threadpanel.CollabSubscriptionSubscribed,
				Runtime:      status.RuntimeExec,
				Tone:         status.SessionRunning,
				StartedAt:    now.Add(-3 * time.Minute),
			},
			{
				ID:           "unwatched-idle",
				ParentID:     "cur",
				Title:        "Idle fork",
				Relation:     threadpanel.CollabRelationChildSession,
				Subscription: threadpanel.CollabSubscriptionUnwatched,
				Origin:       threadpanel.CollabOriginFork,
				Tone:         status.SessionIdle,
				StartedAt:    now.Add(-5 * time.Minute),
			},
			{
				ID:        "sub-exec",
				ParentID:  "cur",
				Title:     "Doc sync",
				Relation:  threadpanel.CollabRelationSubagent,
				Runtime:   status.RuntimeExec, // must be sanitized away for native subagents
				Tone:      status.SessionWaiting,
				StartedAt: now.Add(-2 * time.Minute),
			},
			{
				ID:         "done-exec",
				ParentID:   "cur",
				Title:      "Done sweep",
				Relation:   threadpanel.CollabRelationChildSession,
				Runtime:    status.RuntimeExec,
				Tone:       status.SessionIdle,
				StartedAt:  now.Add(-15 * time.Minute),
				FinishedAt: now.Add(-13 * time.Minute),
				Completed:  true,
			},
		},
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		threadpanel.CollaborationPanel(&state, data, threadpanel.CollaborationOptions{Prefs: &prefs, ReduceMotion: true})
	}, 420, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	// Active running rows show elapsed regardless of subscription; idle and completed rows never show elapsed.
	curRow, _ := tt.AccessByRole(ui.RoleTreeItem, "Current running")
	relayRow, _ := tt.AccessByRole(ui.RoleTreeItem, "Relay benchmark")
	idleRow, _ := tt.AccessByRole(ui.RoleTreeItem, "Idle fork")
	subRow, _ := tt.AccessByRole(ui.RoleTreeItem, "Doc sync")
	doneRow, _ := tt.AccessByRole(ui.RoleTreeItem, "Done sweep")
	if !strings.Contains(curRow.Description, "22m") {
		t.Fatalf("active current row missing 22m elapsed: %q", curRow.Description)
	}
	if !strings.Contains(relayRow.Description, "8m") {
		t.Fatalf("active unwatched row must still show 8m elapsed: %q", relayRow.Description)
	}
	if strings.Contains(idleRow.Description, "5m") {
		t.Fatalf("idle row must omit elapsed duration: %q", idleRow.Description)
	}
	if !strings.Contains(subRow.Description, "2m") {
		t.Fatalf("active waiting subagent missing 2m elapsed: %q", subRow.Description)
	}
	if strings.Contains(doneRow.Description, "15m") || strings.Contains(doneRow.Description, "2m") {
		t.Fatalf("completed row must omit main-row elapsed duration: %q", doneRow.Description)
	}
	if strings.Contains(subRow.Description, "Exec") {
		t.Fatalf("native subagent must never report Exec runtime in Description: %q", subRow.Description)
	}
	if strings.Contains(curRow.Description, "zsh") {
		t.Fatalf("RuntimeShell must be excluded from CollaborationPanel Description: %q", curRow.Description)
	}

	// Default ShowRuntimeTags=false hides all runtime tags and reserves zero 48-DIP column space.
	for _, hidden := range []string{"Runtime: Agent", "Runtime: CLI", "Runtime: Exec", "Runtime: zsh"} {
		if _, found := tt.Find(hidden); found {
			t.Fatalf("runtime tag %q must stay hidden when ShowRuntimeTags is false", hidden)
		}
	}
	elapsedOff, ok := tt.Find("8m")
	if !ok {
		t.Fatal("missing 8m elapsed text while ShowRuntimeTags=false")
	}

	// Enable ShowRuntimeTags via header toggle: Agent, CLI, Exec align in one column,
	// while RuntimeShell (zsh) and native Subagent (Exec) remain excluded.
	tagBtn, ok := tt.AccessByRole(ui.RoleButton, "Show runtime tags")
	if !ok {
		t.Fatal("missing Show runtime tags header toggle")
	}
	tt.ClickAt(ui.Point{X: tagBtn.Bounds.X + tagBtn.Bounds.W/2, Y: tagBtn.Bounds.Y + tagBtn.Bounds.H/2})
	tt.Frame()
	if !prefs.ShowRuntimeTags {
		t.Fatal("expected ShowRuntimeTags=true after clicking header toggle")
	}

	agentRect, ok := tt.Find("Runtime: Agent")
	if !ok {
		t.Fatal("missing Runtime: Agent badge when ShowRuntimeTags=true")
	}
	for _, label := range []string{"Runtime: CLI", "Runtime: Exec"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %q badge when ShowRuntimeTags=true", label)
		}
		if r.X != agentRect.X || r.W != agentRect.W {
			t.Fatalf("runtime column misaligned for %s: got X=%.1f W=%.1f want X=%.1f W=%.1f",
				label, r.X, r.W, agentRect.X, agentRect.W)
		}
	}
	if _, found := tt.Find("Runtime: zsh"); found {
		t.Fatal("RuntimeShell (zsh) must never render in CollaborationPanel")
	}
	// Verify the subagent row ("Doc sync") has NO Runtime: Exec badge at its Y band.
	for _, n := range tt.AccessAll() {
		if n.Name == "Runtime: Exec" && n.Bounds.Y >= subRow.Bounds.Y-1 && n.Bounds.Y <= subRow.Bounds.Y+subRow.Bounds.H {
			t.Fatalf("native subagent row unexpectedly rendered Runtime: Exec badge at %+v", n.Bounds)
		}
	}
	// Elapsed column keeps its right edge pinned while runtime column expands to the left of elapsed.
	elapsedOn, ok := tt.Find("8m")
	if !ok {
		t.Fatal("missing 8m elapsed text while ShowRuntimeTags=true")
	}
	if elapsedOn.X != elapsedOff.X {
		t.Fatalf("elapsed X shifted unexpectedly when toggling runtime tags: off=%.1f on=%.1f", elapsedOff.X, elapsedOn.X)
	}
}

func TestCollaborationSearchFilterAndEscapeRestore(t *testing.T) {
	var state threadpanel.CollaborationState
	data := sampleCollabData()
	// Start Layer-2 subscribed child collapsed to verify search auto-expansion without mutating state.Expanded.
	data.Members[5].DefaultOpen = false

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		threadpanel.CollaborationPanel(&state, threadpanel.CollaborationData{}, threadpanel.CollaborationOptions{Snapshot: func() (threadpanel.CollaborationData, threadpanel.CollaborationOptions) {
			return data, threadpanel.CollaborationOptions{ReduceMotion: true}
		}})
	}, 400, 720, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	if tt.HasText("Schema diff subagent") {
		t.Fatal("Layer-3 child should start collapsed")
	}

	// Open search strip via toggle button.
	searchBtn, ok := tt.AccessByRole(ui.RoleButton, "Search collaboration")
	if !ok {
		t.Fatal("missing Search collaboration toggle button")
	}
	tt.ClickAt(ui.Point{X: searchBtn.Bounds.X + searchBtn.Bounds.W/2, Y: searchBtn.Bounds.Y + searchBtn.Bounds.H/2})
	tt.Frame()
	if !state.SearchOpen {
		t.Fatal("expected SearchOpen true")
	}
	if !tt.Focused("Search collaboration") {
		t.Fatal("expected search input focused when opened")
	}

	// Match Layer-3 child by title -> auto-expands parent without mutating state.Expanded["child-sub"].
	tt.Type("schema diff")
	tt.Frame()
	if !tt.HasText("Schema diff subagent") || !tt.HasText("API contract worker") {
		t.Fatal("expected matching Layer-3 child and its parent visible")
	}
	if state.Expanded["child-sub"] != nil && *state.Expanded["child-sub"] {
		t.Fatal("search auto-expansion must not mutate caller state.Expanded")
	}

	// Match by worktree.
	state.Query = "wt/api-contract"
	state.Refresh()
	tt.Frame()
	if !tt.HasText("API contract worker") || tt.HasText("Quick lint check") {
		t.Fatal("expected worktree query to isolate API contract worker")
	}

	// Match completed item by summary while Filter is still Active!
	state.Query = "42 assertions"
	state.Refresh()
	tt.Frame()
	if !tt.HasText("Finished unit sweep") {
		t.Fatal("expected completed item summary match visible even in Active filter")
	}
	if *state.CompletedOpen {
		t.Fatal("search auto-opening Completed must not mutate caller state.CompletedOpen")
	}

	// Descendants of Unwatched (including Fork/CrossModelFork) and Sibling must NEVER match search.
	for _, hiddenNeedle := range []string{"Hidden fork", "Hidden unwatched", "Hidden sibling"} {
		state.Query = hiddenNeedle
		state.Refresh()
		tt.Frame()
		if !tt.HasText("No matching sessions") {
			t.Fatalf("hidden descendant query %q must yield empty matches", hiddenNeedle)
		}
	}

	// First Escape clears non-empty query while keeping search open; second Escape closes & restores focus.
	searchField, ok := tt.AccessByRole(ui.RoleTextField, "Search collaboration")
	if !ok {
		t.Fatal("missing search text input")
	}
	tt.ClickAt(ui.Point{X: searchField.Bounds.X + searchField.Bounds.W/2, Y: searchField.Bounds.Y + searchField.Bounds.H/2})
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if state.Query != "" || !state.SearchOpen {
		t.Fatalf("first Escape should clear query and keep search open, got query=%q open=%v", state.Query, state.SearchOpen)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if state.SearchOpen {
		t.Fatal("second Escape on empty query should close search strip")
	}
	toggleBtn, ok := tt.AccessByRole(ui.RoleButton, "Search collaboration")
	if !ok || !toggleBtn.Focused {
		t.Fatalf("expected focus restored to search toggle button after Escape, ok=%v focused=%v", ok, toggleBtn.Focused)
	}
}

func TestCollaborationThemesStaticRestAndUnmountCleanup(t *testing.T) {
	now := sampleCollabNow()
	// Static tones (including zero-value empty tone) must settle with ZERO pending animation frames.
	staticData := threadpanel.CollaborationData{
		CurrentID: "cur",
		Now:       now,
		Members: []threadpanel.CollabMember{
			{ID: "par", Title: "Parent", Relation: threadpanel.CollabRelationParent, Tone: ""},
			{ID: "cur", ParentID: "par", Title: "Current", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionIdle},
			{ID: "sib", ParentID: "par", Title: "Sibling", Relation: threadpanel.CollabRelationSibling, Tone: status.SessionHibernated},
			{ID: "w1", ParentID: "cur", Title: "Waiting worker", Relation: threadpanel.CollabRelationChildSession, Runtime: status.RuntimeAgent, Tone: status.SessionWaiting, StartedAt: now.Add(-12 * time.Second)},
			{ID: "w2", ParentID: "cur", Title: "Error worker", Relation: threadpanel.CollabRelationChildSession, Runtime: status.RuntimeCLI, Tone: status.SessionError},
			{ID: "w3", ParentID: "cur", Title: "Agents worker", Relation: threadpanel.CollabRelationChildSession, Runtime: status.RuntimeExec, Tone: status.SessionAgents, StartedAt: now.Add(-4 * time.Minute)},
			{ID: "w4", ParentID: "cur", Title: "Long worker", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionWaiting, StartedAt: now.Add(-(time.Hour + 12*time.Minute))},
			{ID: "w5", ParentID: "cur", Title: "Unread worker", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionUnread},
			{ID: "w6", ParentID: "cur", Title: "Offline worker", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionOffline},
		},
	}

	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		for _, locale := range []string{"en", "zh-Hans"} {
			t.Run(fmt.Sprintf("mode-%v-%s", mode, locale), func(t *testing.T) {
				var state threadpanel.CollaborationState
				builds := 0
				tt := panelTester(t, func() {
					builds++
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
					threadpanel.CollaborationPanel(&state, staticData, threadpanel.CollaborationOptions{
						Actions: func() {
							button.Button("Refresh", button.Options{
								Style: button.Style{Variant: button.Quiet, Size: button.Compact},
							}).Key("extra")
						},
					})
				}, 400, 720, ui.TesterOptions{})
				tt.SetLocale(locale)
				// Let any one-shot Segmented thumb width transition from SetLocale settle.
				tt.Advance(time.Second)

				for _, want := range []string{"Waiting worker", "12s", "4m", "1h 12m", "Refresh"} {
					if !tt.HasText(want) {
						t.Fatalf("mode=%v locale=%s: missing %q", mode, locale, want)
					}
				}
				beforeIdle := builds
				if tt.FrameRequested() {
					t.Fatalf("mode=%v locale=%s: static tones must schedule zero idle animation frames", mode, locale)
				}
				tt.Advance(2 * time.Second)
				if builds != beforeIdle || tt.FrameRequested() {
					t.Fatalf("mode=%v locale=%s: unexpected idle rebuilds (%d -> %d) or pending frame (%v)",
						mode, locale, beforeIdle, builds, tt.FrameRequested())
				}
			})
		}
	}

	// Empty state renders cleanly.
	var emptyState threadpanel.CollaborationState
	emptyTT := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		threadpanel.CollaborationPanel(&emptyState, threadpanel.CollaborationData{}, threadpanel.CollaborationOptions{ReduceMotion: true})
	}, 360, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	emptyTT.SetLocale("en")
	emptyTT.Frame()
	if !emptyTT.HasText("No collaboration sessions") {
		t.Fatal("expected empty state message")
	}
	if _, ok := emptyTT.AccessByRole(ui.RoleRadio, "Active"); !ok {
		t.Fatal("empty panel should keep plain Active segment label without count")
	}
	if _, ok := emptyTT.AccessByRole(ui.RoleRadio, "All"); !ok {
		t.Fatal("empty panel should keep plain All segment label without count")
	}

	// Direct Close() is nil-safe and resets transient search state while preserving caller preferences.
	var nilState *threadpanel.CollaborationState
	nilState.Close()
	directPrefs := threadpanel.CollaborationPrefs{
		Filter:          threadpanel.CollabFilterAll,
		ShowRuntimeTags: true,
	}
	directState := threadpanel.CollaborationState{
		SearchOpen: true,
		Query:      "error",
	}
	directState.Close()
	if directState.SearchOpen || directState.Query != "" || directPrefs.Filter != threadpanel.CollabFilterAll || !directPrefs.ShowRuntimeTags {
		t.Fatalf("unexpected state after direct Close(): state=%+v prefs=%+v", directState, directPrefs)
	}

	// Unmounting the panel invokes Close() via mount.Bind, resetting transient search state
	// while preserving caller filter/disclosure.
	var mountState threadpanel.CollaborationState
	mountPrefs := threadpanel.CollaborationPrefs{Filter: threadpanel.CollabFilterAll}
	mountState.SearchOpen = true
	mountState.Query = "waiting"
	exp := true
	mountState.Expanded = map[string]*bool{"w1": &exp}
	mounted := true
	mountTT := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		if mounted {
			threadpanel.CollaborationPanel(&mountState, staticData, threadpanel.CollaborationOptions{Prefs: &mountPrefs, ReduceMotion: true}).Key("panel")
		} else {
			ui.Box().Key("placeholder").Style(s.Width(s.Fill), s.Height(s.Fill))
		}
	}, 360, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	mountTT.SetLocale("en")
	mountTT.Frame()

	mounted = false
	mountTT.Frame()
	if mountState.SearchOpen || mountState.Query != "" {
		t.Fatalf("expected unmount to reset transient search state, got SearchOpen=%v Query=%q",
			mountState.SearchOpen, mountState.Query)
	}
	if mountPrefs.Filter != threadpanel.CollabFilterAll || !*mountState.Expanded["w1"] {
		t.Fatal("unmount must preserve caller-owned Filter and Expanded preferences")
	}
}

func TestCollaborationStopHoldCancelledOnCurrentIDSwitch(t *testing.T) {
	now := sampleCollabNow()
	var state threadpanel.CollaborationState
	var stopped []string

	data := threadpanel.CollaborationData{
		CurrentID: "cur-a",
		Now:       now,
		Members: []threadpanel.CollabMember{
			{ID: "cur-a", Title: "Focal A", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionRunning},
			{ID: "w1", ParentID: "cur-a", Title: "Shared worker", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionRunning, CanStop: true},
		},
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.CollaborationPanel(&state, threadpanel.CollaborationData{}, threadpanel.CollaborationOptions{Snapshot: func() (threadpanel.CollaborationData, threadpanel.CollaborationOptions) {
			return data, threadpanel.CollaborationOptions{
				ReduceMotion: true,
				OnStop:       func(id string) { stopped = append(stopped, id) },
			}
		}})
	}, 400, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Shared worker")
	if !ok {
		t.Fatal("missing Shared worker row under cur-a")
	}
	tt.MoveTo(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2})
	tt.Frame()
	stopRect, ok := tt.Find("Hold to stop: Shared worker")
	if !ok {
		t.Fatal("missing Hold to stop button for Shared worker")
	}
	sx, sy := stopRect.X+stopRect.W/2, stopRect.Y+stopRect.H/2

	// Hold halfway (300ms), then switch CurrentID to a different snapshot reusing member ID "w1".
	tt.Press(ui.Point{X: sx, Y: sy}, 0)
	tt.Advance(300 * time.Millisecond)

	data = threadpanel.CollaborationData{
		CurrentID: "cur-b",
		Now:       now,
		Members: []threadpanel.CollabMember{
			{ID: "cur-b", Title: "Focal B", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionRunning},
			{ID: "w1", ParentID: "cur-b", Title: "Shared worker", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionRunning, CanStop: true},
		},
	}
	state.Refresh()
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Release(ui.Point{X: sx, Y: sy})
	tt.Frame()

	if len(stopped) != 0 {
		t.Fatalf("switching CurrentID must cancel in-flight hold-to-stop, got OnStop calls %v", stopped)
	}

	// Starting a brand-new full hold under cur-b succeeds cleanly.
	tt.MoveTo(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2})
	tt.Frame()
	stopRect2, ok := tt.Find("Hold to stop: Shared worker")
	if !ok {
		t.Fatal("missing Hold to stop button under cur-b")
	}
	sx2, sy2 := stopRect2.X+stopRect2.W/2, stopRect2.Y+stopRect2.H/2
	tt.Press(ui.Point{X: sx2, Y: sy2}, 0)
	tt.Advance(650 * time.Millisecond)
	tt.Release(ui.Point{X: sx2, Y: sy2})
	tt.Frame()
	if len(stopped) != 1 || stopped[0] != "w1" {
		t.Fatalf("fresh hold under cur-b: stopped=%v, want [w1]", stopped)
	}
}

func TestCollaborationAnonymousRowsSuppressCallbacksAndActions(t *testing.T) {
	now := sampleCollabNow()
	var state threadpanel.CollaborationState
	var opened, openedTab, stopped []string
	var toggled []string

	data := threadpanel.CollaborationData{
		CurrentID: "cur",
		Now:       now,
		Members: []threadpanel.CollabMember{
			{ID: "cur", Title: "Current", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionIdle},
			{ID: "real", ParentID: "cur", Title: "Real worker", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionRunning, CanStop: true},
			{ID: "", ParentID: "cur", Title: "Anon session", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionRunning, CanStop: true},
			{ID: "", ParentID: "cur", Title: "Anon subagent", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionRunning, CanStop: true},
		},
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.CollaborationPanel(&state, data, threadpanel.CollaborationOptions{
			ReduceMotion:         true,
			OnOpen:               func(id string) { opened = append(opened, id) },
			OnOpenInTab:          func(id string) { openedTab = append(openedTab, id) },
			OnToggleSubscription: func(id string, sub bool) { toggled = append(toggled, fmt.Sprintf("%s:%v", id, sub)) },
			OnStop:               func(id string) { stopped = append(stopped, id) },
		})
	}, 400, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	// Select an identified row first so we also confirm anonymous rows do not overwrite SelectedID.
	if err := tt.Click("Real worker"); err != nil {
		t.Fatalf("click Real worker: %v", err)
	}
	tt.Frame()
	if state.SelectedID != "real" || len(opened) != 1 || opened[0] != "real" {
		t.Fatalf("baseline selection failed: SelectedID=%q opened=%v", state.SelectedID, opened)
	}
	opened = nil

	for _, title := range []string{"Anon session", "Anon subagent"} {
		row, ok := tt.AccessByRole(ui.RoleTreeItem, title)
		if !ok {
			t.Fatalf("missing anonymous row %q", title)
		}
		tt.MoveTo(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2})
		tt.Frame()

		for _, prefix := range []string{"Open in tab: ", "Subscribe: ", "Unsubscribe: ", "Hold to stop: "} {
			if _, found := tt.Find(prefix + title); found {
				t.Fatalf("anonymous row %q must not render action %q", title, prefix+title)
			}
		}

		tt.ClickAt(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2})
		tt.Frame()
	}

	if state.SelectedID != "real" {
		t.Fatalf("clicking anonymous rows overwrote SelectedID to %q, want real", state.SelectedID)
	}
	if len(opened) != 0 || len(openedTab) != 0 || len(toggled) != 0 || len(stopped) != 0 {
		t.Fatalf("anonymous rows emitted callbacks: open=%v tab=%v sub=%v stop=%v",
			opened, openedTab, toggled, stopped)
	}
}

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
				Runtime:      status.RuntimeAgent,
				Tone:         status.SessionIdle,
			},
			{
				ID:           "cur",
				ParentID:     "par",
				Title:        "Focal thread",
				ProviderIcon: brands.OpenAI(),
				Relation:     threadpanel.CollabRelationCurrent,
				Runtime:      status.RuntimeAgent,
				Tone:         status.SessionRunning,
				StartedAt:    now.Add(-5 * time.Minute),
			},
			{
				ID:           "sib-unread",
				ParentID:     "par",
				Title:        "Sanitized sibling",
				ProviderIcon: brands.OpenAI(),
				Relation:     threadpanel.CollabRelationSibling,
				Runtime:      status.RuntimeAgent,
				Tone:         status.SessionUnread, // must normalize to SessionIdle with zero green tint
			},
			{
				ID:           "child-paused",
				ParentID:     "cur",
				Title:        "Paused worker",
				ProviderIcon: brands.Gemini(),
				Relation:     threadpanel.CollabRelationChildSession,
				Runtime:      status.RuntimeCLI,
				Tone:         status.SessionWaiting,
				QueuePaused:  true,
				StartedAt:    now.Add(-3 * time.Minute),
			},
			{
				ID:         "done-ok",
				ParentID:   "cur",
				Title:      "Settled worker",
				Relation:   threadpanel.CollabRelationSubagent,
				Tone:       status.SessionIdle,
				FinishedAt: now.Add(-6 * time.Minute),
				Completed:  true,
			},
			{
				ID:         "done-err",
				ParentID:   "cur",
				Title:      "Failed worker",
				Relation:   threadpanel.CollabRelationSubagent,
				Tone:       status.SessionError,
				FinishedAt: now.Add(-4 * time.Minute),
				Completed:  true,
			},
		},
	}

	var idleLabel, unreadLabel, waitLabel, errLabel string
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		idleLabel = status.SessionStatusText(status.SessionIdle)
		unreadLabel = status.SessionStatusText(status.SessionUnread)
		waitLabel = status.SessionStatusText(status.SessionWaiting)
		errLabel = status.SessionStatusText(status.SessionError)
		threadpanel.CollaborationPanel(&state, data, threadpanel.CollaborationOptions{Prefs: &prefs, ReduceMotion: true})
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
			{ID: "par", Title: "Parent", Relation: threadpanel.CollabRelationParent, Tone: status.SessionIdle},
			{ID: "cur", ParentID: "par", Title: "Current", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionRunning},
			{
				ID:           "sib-fork",
				ParentID:     "par",
				Title:        "Forked peer",
				Relation:     threadpanel.CollabRelationSibling,
				Subscription: threadpanel.CollabSubscriptionSubscribed,
				Origin:       threadpanel.CollabOriginFork,
				Runtime:      status.RuntimeAgent,
				Tone:         status.SessionRunning,
			},
			{
				ID:           "sib-plain",
				ParentID:     "par",
				Title:        "Quiet peer",
				Relation:     threadpanel.CollabRelationSibling,
				Subscription: threadpanel.CollabSubscriptionUnwatched,
				Runtime:      status.RuntimeCLI,
				Tone:         status.SessionIdle,
			},
			{
				ID:           "child-watched",
				ParentID:     "cur",
				Title:        "Schema worker",
				Relation:     threadpanel.CollabRelationChildSession,
				Subscription: threadpanel.CollabSubscriptionSubscribed,
				Runtime:      status.RuntimeExec,
				Tone:         status.SessionRunning,
			},
			{
				ID:        "done-item",
				ParentID:  "cur",
				Title:     "Done worker",
				Relation:  threadpanel.CollabRelationSubagent,
				Runtime:   status.RuntimeExec,
				Tone:      status.SessionIdle,
				Completed: true,
			},
		},
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.CollaborationPanel(&state, threadpanel.CollaborationData{}, threadpanel.CollaborationOptions{Snapshot: func() (threadpanel.CollaborationData, threadpanel.CollaborationOptions) {
			return data, threadpanel.CollaborationOptions{
				Prefs:        &prefs,
				ReduceMotion: true,
				OnToggleSubscription: func(id string, sub bool) {
					toggled = append(toggled, fmt.Sprintf("%s=%t", id, sub))
				},
			}
		}})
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
						Runtime:  status.RuntimeAgent,
						Tone:     status.SessionRunning,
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
						Runtime:      status.RuntimeAgent,
						Worktree:     "wt/api-contract",
						Tone:         status.SessionRunning,
						StartedAt:    now.Add(-4 * time.Minute),
						Summary:      "Checking request schema invariants",
					},
					{
						ID:           "sub-forced",
						ParentID:     "cur",
						Title:        "Native lint subagent",
						Relation:     threadpanel.CollabRelationSubagent,
						Subscription: threadpanel.CollabSubscriptionUnwatched, // forced Subscribed
						Runtime:      status.RuntimeExec,                      // stripped for Subagent
						Tone:         status.SessionRunning,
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
						Runtime:      status.RuntimeExec,
						Tone:         status.SessionIdle,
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
						threadpanel.CollaborationPanel(&state, data, threadpanel.CollaborationOptions{
							Prefs:        &prefs,
							ReduceMotion: true,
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
			state.Close()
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
			{ID: "cur", Title: "Current", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionIdle},
			{ID: "parent-w", ParentID: "cur", Title: "Parent worker", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionIdle, DefaultOpen: true},
			{ID: "kid-1", ParentID: "parent-w", Title: "Child one", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionIdle},
			{ID: "kid-2", ParentID: "parent-w", Title: "Child two", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionIdle},
			{ID: "done-1", ParentID: "cur", Title: "Done one", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionIdle, Completed: true},
		},
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		threadpanel.CollaborationPanel(&collabState, collabData, threadpanel.CollaborationOptions{Prefs: &collabPrefs})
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
		{ID: "p", Title: "Root parent", Relation: threadpanel.CollabRelationParent, Tone: status.SessionIdle},
		{ID: "cur", ParentID: "p", Title: "Current focal", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionRunning},
	}
	for i := 1; i <= 6; i++ {
		fitMembers = append(fitMembers, threadpanel.CollabMember{
			ID:       fmt.Sprintf("sib-%d", i),
			ParentID: "p",
			Title:    fmt.Sprintf("Sibling %d", i),
			Relation: threadpanel.CollabRelationSibling,
			Tone:     status.SessionIdle,
		})
	}
	for i := 1; i <= 10; i++ {
		fitMembers = append(fitMembers, threadpanel.CollabMember{
			ID:       fmt.Sprintf("child-%d", i),
			ParentID: "cur",
			Title:    fmt.Sprintf("Child session %d", i),
			Relation: threadpanel.CollabRelationChildSession,
			Tone:     status.SessionRunning,
		})
	}
	for i := 1; i <= 8; i++ {
		fitMembers = append(fitMembers, threadpanel.CollabMember{
			ID:       fmt.Sprintf("sub-%d", i),
			ParentID: "cur",
			Title:    fmt.Sprintf("Subagent %d", i),
			Relation: threadpanel.CollabRelationSubagent,
			Tone:     status.SessionIdle,
		})
	}
	fitData := threadpanel.CollaborationData{Members: fitMembers, CurrentID: "cur", Now: now}
	fitTT := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		threadpanel.CollaborationPanel(&fitState, fitData, threadpanel.CollaborationOptions{
			FitViewport:  true,
			ReduceMotion: true,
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
			{ID: "cur", Title: "Focal session", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionRunning},
		}
		if includeLeading {
			members = append(members, threadpanel.CollabMember{
				ID:       "lead-dispatched",
				ParentID: "cur",
				Title:    "Leading child",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     status.SessionRunning,
				Summary:  "Leading child summary",
			})
		}
		members = append(members,
			threadpanel.CollabMember{
				ID:       "",
				ParentID: "cur",
				Title:    "Anon child",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     status.SessionRunning,
				Summary:  "Anonymous child summary",
			},
			threadpanel.CollabMember{
				ID:       "anon-0",
				ParentID: "cur",
				Title:    "Real anon-0",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     status.SessionRunning,
				Summary:  "Real anon-0 summary",
			},
			threadpanel.CollabMember{
				ID:       "idx-0",
				ParentID: "cur",
				Title:    "Real idx-0",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     status.SessionRunning,
				Summary:  "Real idx-0 summary",
			},
			threadpanel.CollabMember{
				ID:       "dup-a",
				ParentID: "cur",
				Title:    "Shared title",
				Relation: threadpanel.CollabRelationSubagent,
				Tone:     status.SessionRunning,
				Summary:  "Shared title A summary",
			},
			threadpanel.CollabMember{
				ID:       "dup-b",
				ParentID: "cur",
				Title:    "Shared title",
				Relation: threadpanel.CollabRelationSubagent,
				Tone:     status.SessionWaiting,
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
				{ID: "", ParentID: "cur", Title: "Anon zero", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionRunning},
				{ID: "anon-0", ParentID: "cur", Title: "Real anon-0", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionRunning},
				{ID: "cur", Title: "Focal session", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionIdle},
			},
		}
		ztt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.CollaborationPanel(&zeroState, zeroData, threadpanel.CollaborationOptions{
				OnOpen:       func(id string) { zeroOpened = append(zeroOpened, id) },
				ReduceMotion: true,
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

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Key("left").Style(s.Grow(1), s.Height(s.Fill))
			ui.Box().Key("panel").Style(s.Width(380), s.Height(s.Fill)).Children(func() {
				threadpanel.CollaborationPanel(&state, makeData(), threadpanel.CollaborationOptions{
					OnOpen:       func(id string) { opened = append(opened, id) },
					ReduceMotion: true,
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
			{ID: "cur-a", Title: "Focal A", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionRunning},
			{
				ID:       "collab-wt-files",
				ParentID: "cur-a",
				Title:    "Files worker",
				Relation: threadpanel.CollabRelationChildSession,
				Runtime:  status.RuntimeAgent,
				Tone:     status.SessionRunning,
				Summary:  "Summary from session A",
			},
			{ID: "sub-a", ParentID: "collab-wt-files", Title: "Nested A", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionIdle},
		},
	}
	snapB := threadpanel.CollaborationData{
		CurrentID: "cur-b",
		Now:       now,
		Members: []threadpanel.CollabMember{
			{ID: "cur-b", Title: "Focal B", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionRunning},
			{
				ID:       "collab-wt-files",
				ParentID: "cur-b",
				Title:    "Files worker",
				Relation: threadpanel.CollabRelationChildSession,
				Runtime:  status.RuntimeAgent,
				Tone:     status.SessionRunning,
				Summary:  "Summary from session B",
			},
			{ID: "sub-b", ParentID: "collab-wt-files", Title: "Nested B", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionIdle},
		},
	}
	activeData := snapA

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Key("left").Style(s.Grow(1), s.Height(s.Fill))
			ui.Box().Key("panel").Style(s.Width(380), s.Height(s.Fill)).Children(func() {
				threadpanel.CollaborationPanel(&state, threadpanel.CollaborationData{}, threadpanel.CollaborationOptions{Snapshot: func() (threadpanel.CollaborationData, threadpanel.CollaborationOptions) {
					return activeData, threadpanel.CollaborationOptions{
						Prefs:        &prefs,
						ReduceMotion: true,
					}
				}})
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
