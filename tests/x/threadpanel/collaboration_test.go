package threadpanel_test

import (
	"fmt"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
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
				Runtime:  session.RuntimeAgent,
				Tone:     session.Agents,
			},
			{
				ID:       "cur",
				ParentID: "par",
				Title:    "Refactor session layout",
				Relation: threadpanel.CollabRelationCurrent,
				Runtime:  session.RuntimeAgent,
				Tone:     session.Running,
				Worktree: "feature/session-layout",
			},
			{
				ID:       "sib",
				ParentID: "par",
				Title:    "Docs cleanup peer",
				Relation: threadpanel.CollabRelationSibling,
				Runtime:  session.RuntimeCLI,
				Tone:     session.Idle,
			},
			{
				ID:       "sib-hidden-child",
				ParentID: "sib",
				Title:    "Hidden sibling child",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     session.Error,
			},
			{
				ID:       "par-hidden-child",
				ParentID: "par",
				Title:    "Hidden parent branch",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     session.Waiting,
			},
			{
				ID:           "child-sub",
				ParentID:     "cur",
				Title:        "API contract worker",
				Relation:     threadpanel.CollabRelationChildSession,
				Subscription: threadpanel.CollabSubscriptionSubscribed,
				Runtime:      session.RuntimeAgent,
				Tone:         session.Running,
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
				Tone:      session.Running,
				StartedAt: now.Add(-12 * time.Second),
				CanStop:   true,
			},
			{
				ID:        "deep-l4",
				ParentID:  "sub-leaf",
				Title:     "Layer four hidden worker",
				Relation:  threadpanel.CollabRelationChildSession,
				Tone:      session.Idle,
				StartedAt: now.Add(-2 * time.Minute),
			},
			{
				ID:        "deep-l5",
				ParentID:  "deep-l4",
				Title:     "Layer five hidden worker",
				Relation:  threadpanel.CollabRelationSubagent,
				Tone:      session.Idle,
				StartedAt: now.Add(-1 * time.Minute),
			},
			{
				ID:           "child-fork",
				ParentID:     "cur",
				Title:        "Release notes fork",
				Relation:     threadpanel.CollabRelationChildSession,
				Subscription: threadpanel.CollabSubscriptionUnwatched,
				Origin:       threadpanel.CollabOriginFork,
				Runtime:      session.RuntimeAgent,
				Tone:         session.Idle,
				Summary:      "Forked into release queue",
				CanStop:      true,
			},
			{
				ID:       "fork-hidden",
				ParentID: "child-fork",
				Title:    "Hidden fork descendant",
				Relation: threadpanel.CollabRelationSubagent,
				Tone:     session.Waiting,
			},
			{
				ID:           "child-unwatched",
				ParentID:     "cur",
				Title:        "Benchmark watcher",
				Relation:     threadpanel.CollabRelationChildSession,
				Subscription: threadpanel.CollabSubscriptionUnwatched,
				Origin:       threadpanel.CollabOriginCrossModelFork,
				Runtime:      session.RuntimeCLI,
				Tone:         session.Idle,
				CanStop:      true,
			},
			{
				ID:       "unwatched-hidden",
				ParentID: "child-unwatched",
				Title:    "Hidden unwatched descendant",
				Relation: threadpanel.CollabRelationSubagent,
				Tone:     session.Error,
			},
			{
				ID:        "l2-subagent",
				ParentID:  "cur",
				Title:     "Quick lint check",
				Relation:  threadpanel.CollabRelationSubagent,
				Tone:      session.Running,
				StartedAt: now.Add(-(time.Hour + 12*time.Minute)),
				CanStop:   false,
			},
			{
				ID:       "l2-subagent-hidden",
				ParentID: "l2-subagent",
				Title:    "Hidden subagent child",
				Relation: threadpanel.CollabRelationSubagent,
				Tone:     session.Waiting,
			},
			{
				ID:         "done-1",
				ParentID:   "cur",
				Title:      "Finished unit sweep",
				Relation:   threadpanel.CollabRelationChildSession,
				Runtime:    session.RuntimeExec,
				Tone:       session.Idle,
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
		threadpanel.CollaborationPanel(nil, ui.NewSignal(&threadpanel.CollaborationData{}), threadpanel.CollaborationOptions{})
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
		threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{
			Prefs:  &prefs,
			OnOpen: func(id string) { opened = append(opened, id) },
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
				threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{Prefs: &prefs})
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
			{ID: "cur", Title: "Solo session", Relation: threadpanel.CollabRelationCurrent, Tone: session.Idle},
		},
	}
	emptySecTT := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		threadpanel.CollaborationPanel(&emptySecState, ui.NewSignal(&onlyContext), threadpanel.CollaborationOptions{})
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
		parentTone session.Tone
		childSub   threadpanel.CollabSubscription
		children   []threadpanel.CollabMember
		wantTone   session.Tone
	}{
		{
			name:       "waiting over idle",
			parentTone: session.Idle,
			children: []threadpanel.CollabMember{
				{ID: "c1", ParentID: "p", Title: "c1", Relation: threadpanel.CollabRelationSubagent, Tone: session.Waiting},
			},
			wantTone: session.Waiting,
		},
		{
			name:       "waiting over error",
			parentTone: session.Error,
			children: []threadpanel.CollabMember{
				{ID: "c1", ParentID: "p", Title: "c1", Relation: threadpanel.CollabRelationSubagent, Tone: session.Waiting},
			},
			wantTone: session.Waiting,
		},
		{
			name:       "error over running and sanitized unread",
			parentTone: session.Running,
			children: []threadpanel.CollabMember{
				{ID: "c1", ParentID: "p", Title: "c1", Relation: threadpanel.CollabRelationSubagent, Tone: session.Unread},
				{ID: "c2", ParentID: "p", Title: "c2", Relation: threadpanel.CollabRelationSubagent, Tone: session.Error},
			},
			wantTone: session.Error,
		},
		{
			name:       "unread sanitized to idle so running wins",
			parentTone: session.Running,
			children: []threadpanel.CollabMember{
				{ID: "c1", ParentID: "p", Title: "c1", Relation: threadpanel.CollabRelationSubagent, Tone: session.Unread},
			},
			wantTone: session.Running,
		},
		{
			name:       "standalone unread child sanitizes to idle",
			parentTone: session.Idle,
			children: []threadpanel.CollabMember{
				{ID: "c1", ParentID: "p", Title: "c1", Relation: threadpanel.CollabRelationSubagent, Tone: session.Unread},
			},
			wantTone: session.Idle,
		},
		{
			name:       "running over idle",
			parentTone: session.Idle,
			children: []threadpanel.CollabMember{
				{ID: "c1", ParentID: "p", Title: "c1", Relation: threadpanel.CollabRelationSubagent, Tone: session.Running},
			},
			wantTone: session.Running,
		},
		{
			name:       "deep layer4 waiting bubbles through layer3 to collapsed layer2",
			parentTone: session.Idle,
			children: []threadpanel.CollabMember{
				{ID: "c1", ParentID: "p", Title: "L3 child", Relation: threadpanel.CollabRelationChildSession, Tone: session.Idle},
				{ID: "c2", ParentID: "c1", Title: "L4 waiting", Relation: threadpanel.CollabRelationSubagent, Tone: session.Waiting},
			},
			wantTone: session.Waiting,
		},
		{
			name:       "unwatched fork parent never bubbles child waiting",
			parentTone: session.Idle,
			childSub:   threadpanel.CollabSubscriptionUnwatched,
			children: []threadpanel.CollabMember{
				{ID: "c1", ParentID: "p", Title: "c1", Relation: threadpanel.CollabRelationSubagent, Tone: session.Waiting},
			},
			wantTone: session.Idle,
		},
		{
			name:       "unwatched parent never bubbles child error",
			parentTone: session.Idle,
			childSub:   threadpanel.CollabSubscriptionUnwatched,
			children: []threadpanel.CollabMember{
				{ID: "c1", ParentID: "p", Title: "c1", Relation: threadpanel.CollabRelationSubagent, Tone: session.Error},
			},
			wantTone: session.Idle,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var state threadpanel.CollaborationState
			var wantStatusText string
			members := []threadpanel.CollabMember{
				{ID: "cur", Title: "Current", Relation: threadpanel.CollabRelationCurrent, Tone: session.Idle},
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
				wantStatusText = session.StatusText(tc.wantTone)
				threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{})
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
			{ID: "cur", Title: "Current", Relation: threadpanel.CollabRelationCurrent, Tone: session.Idle},
			{ID: "p", ParentID: "cur", Title: "Parent worker", Relation: threadpanel.CollabRelationChildSession, Tone: session.Idle},
			{ID: "l3", ParentID: "p", Title: "L3 child", Relation: threadpanel.CollabRelationChildSession, Tone: session.Idle},
			{ID: "l4", ParentID: "l3", Title: "L4 waiting", Relation: threadpanel.CollabRelationSubagent, Tone: session.Waiting},
		},
	}
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		idleText = session.StatusText(session.Idle)
		waitText = session.StatusText(session.Waiting)
		threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{})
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
			{ID: "cur", Title: "Current", Relation: threadpanel.CollabRelationCurrent, Tone: session.Idle},
			{ID: "w1", ParentID: "cur", Title: "Worker Alpha", Relation: threadpanel.CollabRelationChildSession, Tone: session.Running, StartedAt: now.Add(-10 * time.Second), DefaultOpen: true},
			{ID: "s1", ParentID: "w1", Title: "Sub One", Relation: threadpanel.CollabRelationSubagent, Tone: session.Idle},
			{ID: "s2", ParentID: "w1", Title: "Sub Two", Relation: threadpanel.CollabRelationSubagent, Tone: session.Idle},
			{ID: "w2", ParentID: "cur", Title: "Worker Beta", Relation: threadpanel.CollabRelationChildSession, Tone: session.Running, StartedAt: now.Add(-20 * time.Second)},
			{ID: "w3", ParentID: "cur", Title: "Worker Gamma", Relation: threadpanel.CollabRelationChildSession, Tone: session.Idle},
		},
	}

	var waitText string
	dataSig := ui.NewSignal(&data)
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		waitText = session.StatusText(session.Waiting)
		threadpanel.CollaborationPanel(&state, dataSig, threadpanel.CollaborationOptions{})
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
		{ID: "cur", Title: "Current", Relation: threadpanel.CollabRelationCurrent, Tone: session.Idle},
		{ID: "w3", ParentID: "cur", Title: "Worker Gamma", Relation: threadpanel.CollabRelationChildSession, Tone: session.Idle},
		{ID: "w2", ParentID: "cur", Title: "Worker Beta", Relation: threadpanel.CollabRelationChildSession, Tone: session.Waiting, StartedAt: now.Add(-20 * time.Second)},
		{ID: "w1", ParentID: "cur", Title: "Worker Alpha", Relation: threadpanel.CollabRelationChildSession, Tone: session.Running, StartedAt: now.Add(-10 * time.Second), DefaultOpen: true},
		{ID: "s2", ParentID: "w1", Title: "Sub Two", Relation: threadpanel.CollabRelationSubagent, Tone: session.Idle},
		{ID: "s1", ParentID: "w1", Title: "Sub One", Relation: threadpanel.CollabRelationSubagent, Tone: session.Idle},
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
		{ID: "cur", Title: "Current", Relation: threadpanel.CollabRelationCurrent, Tone: session.Idle},
		{ID: "w4", ParentID: "cur", Title: "Worker Delta", Relation: threadpanel.CollabRelationChildSession, Tone: session.Running},
		{ID: "w3", ParentID: "cur", Title: "Worker Gamma", Relation: threadpanel.CollabRelationChildSession, Tone: session.Idle},
		{ID: "w2", ParentID: "cur", Title: "Worker Beta", Relation: threadpanel.CollabRelationChildSession, Tone: session.Idle, Completed: true},
		{ID: "w1", ParentID: "cur", Title: "Worker Alpha", Relation: threadpanel.CollabRelationChildSession, Tone: session.Running, DefaultOpen: true},
		{ID: "s2", ParentID: "w1", Title: "Sub Two", Relation: threadpanel.CollabRelationSubagent, Tone: session.Idle},
		{ID: "s1", ParentID: "w1", Title: "Sub One", Relation: threadpanel.CollabRelationSubagent, Tone: session.Idle},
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
