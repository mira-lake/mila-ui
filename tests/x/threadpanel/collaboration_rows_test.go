package threadpanel_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestCollaborationGranularStopAndOpenCallbacks(t *testing.T) {
	var state threadpanel.CollaborationState
	prefs := threadpanel.CollaborationPrefs{Filter: threadpanel.CollabFilterAll}
	openCompleted := true
	state.CompletedOpen = &openCompleted
	data := sampleCollabData()
	// Also test Sibling with CanStop: true and explicit Subscribed (still forbidden!).
	data.Members[2].CanStop = true
	data.Members[2].Subscription = session.CollabSubscriptionSubscribed

	var opened, openedTab, stopped []string
	var toggled []string
	withStop := ui.NewSignal(true)
	dataSig := ui.NewSignal(&data)
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		opts := threadpanel.CollaborationOptions{
			Prefs:       &prefs,
			OnOpen:      func(id string) { opened = append(opened, id) },
			OnOpenInTab: func(id string) { openedTab = append(openedTab, id) },
			OnToggleSubscription: func(id string, sub bool) {
				toggled = append(toggled, fmt.Sprintf("%s=%t", id, sub))
			},
		}
		ui.DynamicOn(withStop.Get, func(on bool) {
			live := opts
			if on {
				live.OnStop = func(id string) { stopped = append(stopped, id) }
			}
			threadpanel.CollaborationPanel(&state, dataSig, live)
		})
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
	// Switch from pointer to keyboard after the hover actions have receded.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	if !tt.Focused("API contract worker") {
		t.Fatal("row lost focus before Tab")
	}
	for _, action := range []string{"Open in tab: API contract worker", "Unsubscribe: API contract worker", "Hold to stop: API contract worker"} {
		if err := tt.Click(action); err == nil {
			t.Fatalf("hidden action took pointer input: %s", action)
		}
	}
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
				Relation: session.CollabRelationParent,
				Runtime:  session.RuntimeAgent,
				Tone:     session.Idle,
			},
			{
				ID:           "cur",
				ParentID:     "par",
				Title:        "Current running",
				Relation:     session.CollabRelationCurrent,
				Runtime:      session.RuntimeShell,
				RuntimeLabel: "zsh",
				Tone:         session.Running,
				StartedAt:    now.Add(-22 * time.Minute),
			},
			{
				ID:           "unwatched-running",
				ParentID:     "cur",
				Title:        "Relay benchmark",
				Relation:     session.CollabRelationChildSession,
				Subscription: session.CollabSubscriptionUnwatched,
				Origin:       session.CollabOriginCrossModelFork,
				Runtime:      session.RuntimeCLI,
				Tone:         session.Running,
				StartedAt:    now.Add(-8 * time.Minute),
			},
			{
				ID:           "child-exec",
				ParentID:     "cur",
				Title:        "Headless contract check",
				Relation:     session.CollabRelationChildSession,
				Subscription: session.CollabSubscriptionSubscribed,
				Runtime:      session.RuntimeExec,
				Tone:         session.Running,
				StartedAt:    now.Add(-3 * time.Minute),
			},
			{
				ID:           "unwatched-idle",
				ParentID:     "cur",
				Title:        "Idle fork",
				Relation:     session.CollabRelationChildSession,
				Subscription: session.CollabSubscriptionUnwatched,
				Origin:       session.CollabOriginFork,
				Tone:         session.Idle,
				StartedAt:    now.Add(-5 * time.Minute),
			},
			{
				ID:        "sub-exec",
				ParentID:  "cur",
				Title:     "Doc sync",
				Relation:  session.CollabRelationSubagent,
				Runtime:   session.RuntimeExec, // must be sanitized away for native subagents
				Tone:      session.Waiting,
				StartedAt: now.Add(-2 * time.Minute),
			},
			{
				ID:         "done-exec",
				ParentID:   "cur",
				Title:      "Done sweep",
				Relation:   session.CollabRelationChildSession,
				Runtime:    session.RuntimeExec,
				Tone:       session.Idle,
				StartedAt:  now.Add(-15 * time.Minute),
				FinishedAt: now.Add(-13 * time.Minute),
				Completed:  true,
			},
		},
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{Prefs: &prefs})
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
		threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{})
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
			{ID: "par", Title: "Parent", Relation: session.CollabRelationParent, Tone: ""},
			{ID: "cur", ParentID: "par", Title: "Current", Relation: session.CollabRelationCurrent, Tone: session.Idle},
			{ID: "sib", ParentID: "par", Title: "Sibling", Relation: session.CollabRelationSibling, Tone: session.Hibernated},
			{ID: "w1", ParentID: "cur", Title: "Waiting worker", Relation: session.CollabRelationChildSession, Runtime: session.RuntimeAgent, Tone: session.Waiting, StartedAt: now.Add(-12 * time.Second)},
			{ID: "w2", ParentID: "cur", Title: "Error worker", Relation: session.CollabRelationChildSession, Runtime: session.RuntimeCLI, Tone: session.Error},
			{ID: "w3", ParentID: "cur", Title: "Agents worker", Relation: session.CollabRelationChildSession, Runtime: session.RuntimeExec, Tone: session.Agents, StartedAt: now.Add(-4 * time.Minute)},
			{ID: "w4", ParentID: "cur", Title: "Long worker", Relation: session.CollabRelationSubagent, Tone: session.Waiting, StartedAt: now.Add(-(time.Hour + 12*time.Minute))},
			{ID: "w5", ParentID: "cur", Title: "Unread worker", Relation: session.CollabRelationSubagent, Tone: session.Unread},
			{ID: "w6", ParentID: "cur", Title: "Offline worker", Relation: session.CollabRelationSubagent, Tone: session.Offline},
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
					threadpanel.CollaborationPanel(&state, ui.NewSignal(&staticData), threadpanel.CollaborationOptions{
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
		threadpanel.CollaborationPanel(&emptyState, ui.NewSignal(&threadpanel.CollaborationData{}), threadpanel.CollaborationOptions{})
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
	nilState.Reset()
	directPrefs := threadpanel.CollaborationPrefs{
		Filter:          threadpanel.CollabFilterAll,
		ShowRuntimeTags: true,
	}
	directState := threadpanel.CollaborationState{
		SearchOpen: true,
		Query:      "error",
	}
	directState.Reset()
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
	mounted := ui.NewSignal(true)
	staticSig := ui.NewSignal(&staticData)
	mountTT := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.DynamicOn(mounted.Get, func(on bool) {
			if on {
				threadpanel.CollaborationPanel(&mountState, staticSig, threadpanel.CollaborationOptions{Prefs: &mountPrefs}).Key("panel")
			} else {
				ui.Box().Key("placeholder").Style(s.Width(s.Fill), s.Height(s.Fill))
			}
		})
	}, 360, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	mountTT.SetLocale("en")
	mountTT.Frame()

	mounted.Set(false)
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
			{ID: "cur-a", Title: "Focal A", Relation: session.CollabRelationCurrent, Tone: session.Running},
			{ID: "w1", ParentID: "cur-a", Title: "Shared worker", Relation: session.CollabRelationChildSession, Tone: session.Running, CanStop: true},
		},
	}

	dataSig := ui.NewSignal(&data)
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.CollaborationPanel(&state, dataSig, threadpanel.CollaborationOptions{
			OnStop: func(id string) { stopped = append(stopped, id) },
		})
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
			{ID: "cur-b", Title: "Focal B", Relation: session.CollabRelationCurrent, Tone: session.Running},
			{ID: "w1", ParentID: "cur-b", Title: "Shared worker", Relation: session.CollabRelationChildSession, Tone: session.Running, CanStop: true},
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
			{ID: "cur", Title: "Current", Relation: session.CollabRelationCurrent, Tone: session.Idle},
			{ID: "real", ParentID: "cur", Title: "Real worker", Relation: session.CollabRelationChildSession, Tone: session.Running, CanStop: true},
			{ID: "", ParentID: "cur", Title: "Anon session", Relation: session.CollabRelationChildSession, Tone: session.Running, CanStop: true},
			{ID: "", ParentID: "cur", Title: "Anon subagent", Relation: session.CollabRelationSubagent, Tone: session.Running, CanStop: true},
		},
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{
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

func TestCollaborationStopAfterMountedReset(t *testing.T) {
	var state threadpanel.CollaborationState
	data := sampleCollabData()
	calls := 0
	tt := panelTester(t, func() {
		threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{OnStop: func(string) { calls++ }})
	}, 420, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	state.Reset()
	tt.Frame()
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "API contract worker")
	if !ok {
		t.Fatal("missing worker")
	}
	tt.MoveTo(row.Bounds.Center())
	tt.Frame()
	stop, ok := tt.Find("Hold to stop: API contract worker")
	if !ok {
		t.Fatal("missing stop action")
	}
	tt.Press(stop.Center(), 0)
	tt.Advance(time.Second)
	tt.Release(stop.Center())
	if calls != 1 {
		t.Fatalf("stop calls after reset = %d", calls)
	}
}

func TestCollaborationSubscriptionKeepsActionPosition(t *testing.T) {
	var state threadpanel.CollaborationState
	data := sampleCollabData()
	source := ui.NewSignal(&data)
	prefs := threadpanel.CollaborationPrefs{Filter: threadpanel.CollabFilterAll}
	tt := panelTester(t, func() {
		threadpanel.CollaborationPanel(&state, source, threadpanel.CollaborationOptions{
			Prefs:       &prefs,
			OnOpenInTab: func(string) {},
			OnStop:      func(string) {},
			OnToggleSubscription: func(id string, sub bool) {
				next := sampleCollabData()
				for i := range next.Members {
					if next.Members[i].ID == id {
						next.Members[i].Subscription = session.CollabSubscriptionUnwatched
					}
				}
				source.Set(&next)
			},
		})
	}, 580, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "API contract worker")
	if !ok {
		t.Fatal("missing worker")
	}
	tt.MoveTo(row.Bounds.Center())
	before, ok := tt.Find("Unsubscribe: API contract worker")
	if !ok {
		t.Fatal("missing unsubscribe action")
	}
	tt.ClickAt(before.Center())
	tt.Advance(time.Second)
	after, ok := tt.Find("Subscribe: API contract worker")
	if !ok || before.Center() != after.Center() {
		t.Fatalf("subscription action moved from %v to %v", before, after)
	}
}
