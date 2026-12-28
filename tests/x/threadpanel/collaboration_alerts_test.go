package threadpanel_test

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestCollaborationFoldedAlertsAndStopTarget(t *testing.T) {
	var state threadpanel.CollaborationState
	members := []threadpanel.CollabMember{
		{ID: "root", Title: "Runner", Relation: session.CollabRelationChildSession, Subscription: session.CollabSubscriptionSubscribed, Tone: session.Running, Summary: "Build assets", CanStop: true},
		{ID: "wait", ParentID: "root", Title: "Approval", Relation: session.CollabRelationSubagent, Tone: session.Waiting},
		{ID: "test", ParentID: "root", Title: "Checks", Relation: session.CollabRelationChildSession, Subscription: session.CollabSubscriptionSubscribed, Tone: session.Idle, QueuePaused: true},
		{ID: "done", ParentID: "test", Title: "Finished", Relation: session.CollabRelationChildSession, Subscription: session.CollabSubscriptionSubscribed, Completed: true, Tone: session.Error},
		{ID: "deep", ParentID: "done", Title: "Validation", Relation: session.CollabRelationSubagent, Tone: session.Error},
		{ID: "skip", ParentID: "root", Title: "Unwatched", Relation: session.CollabRelationChildSession, Subscription: session.CollabSubscriptionUnwatched, Tone: session.Error},
	}
	data := ui.NewSignal(&threadpanel.CollaborationData{Members: members})
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Style(s.Grow(1))
			ui.Box().Style(s.Width(320), s.Height(s.Fill)).Children(func() {
				threadpanel.CollaborationPanel(&state, data, threadpanel.CollaborationOptions{
					OnStop:               func(string) { t.Error("unexpected stop") },
					OnOpenInTab:          func(string) {},
					OnToggleSubscription: func(string, bool) {},
				})
			})
		})
	}, 820, 650, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Runner")
	if !ok {
		t.Fatal("missing runner")
	}
	const status = "A question or approval needs attention; execution may continue · Queue paused"
	reserved, ok := tt.Find(status)
	if !ok || reserved.X < row.Bounds.X+row.Bounds.W-40 {
		t.Fatalf("missing aggregate status near row end: %v", reserved)
	}
	dot := reserved.Center()
	tt.MoveTo(dot)
	tt.Frame()
	if after, ok := tt.Find(status); !ok || after != reserved {
		t.Errorf("aggregate status moved on hover: %v -> %v", reserved, after)
	}
	tt.MoveTo(row.Bounds.Center())
	tt.Advance(hovercard.SlowOpenDelay + 100*time.Millisecond)
	stop, ok := tt.Find("Hold to stop: Runner")
	if !ok || stop.X+stop.W > reserved.X {
		t.Errorf("stop %v overlaps reserved status at %v", stop, dot)
	}
	check := func(want, absent []string) {
		t.Helper()
		for _, s := range want {
			if !tt.HasText(s) {
				t.Errorf("missing %q in %v", s, tt.Texts())
			}
		}
		for _, s := range absent {
			if tt.HasText(s) {
				t.Errorf("unexpected %q in %v", s, tt.Texts())
			}
		}
	}
	check([]string{"Running", "Approval", "Checks", "Validation", "Build assets", "Queue paused", "Known execution error"}, []string{"Finished", "Unwatched"})
	next := append([]threadpanel.CollabMember(nil), members...)
	next[4].Title = "Updated check"
	data.Set(&threadpanel.CollaborationData{Members: next})
	tt.Frame()
	check([]string{"Updated check"}, []string{"Validation"})
	next = append([]threadpanel.CollabMember(nil), next...)
	next[4].Tone = session.Idle
	next[2].QueuePaused = false
	data.Set(&threadpanel.CollaborationData{Members: next})
	tt.Frame()
	check([]string{"Approval"}, []string{"Updated check", "Checks", "Known execution error"})
	before := countTextsEqual(tt, "Hold to stop: Runner")
	tt.MoveTo(stop.Center())
	tt.Advance(time.Second)
	if countTextsEqual(tt, "Hold to stop: Runner") != before+1 {
		t.Error("missing named stop tooltip")
	}
	tt.MoveTo(dot)
	tt.Press(dot, 0)
	tt.Advance(650 * time.Millisecond)
	tt.Release(dot)
}

func TestCollaborationStopAcrossReorderAndSearch(t *testing.T) {
	var state threadpanel.CollaborationState
	a := threadpanel.CollabMember{ID: "a", Title: "First", Relation: session.CollabRelationSubagent, Tone: session.Running, CanStop: true}
	b := a
	b.ID, b.Title = "b", "Second"
	data := ui.NewSignal(&threadpanel.CollaborationData{Members: []threadpanel.CollabMember{a, b}})
	var stopped []string
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.CollaborationPanel(&state, data, threadpanel.CollaborationOptions{
			OnStop: func(id string) {
				stopped = append(stopped, id)
				data.Set(&threadpanel.CollaborationData{Members: []threadpanel.CollabMember{b}})
			},
		})
	}, 320, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Hover("First"); err != nil {
		t.Fatal(err)
	}
	stop, ok := tt.Find("Hold to stop: First")
	if !ok {
		t.Fatal("missing stop")
	}
	tt.Press(stop.Center(), 0)
	tt.Advance(300 * time.Millisecond)
	data.Set(&threadpanel.CollaborationData{Members: []threadpanel.CollabMember{b, a}})
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if len(stopped) != 1 || stopped[0] != "a" {
		t.Fatalf("first confirmation: %v", stopped)
	}
	second, ok := tt.AccessByRole(ui.RoleTreeItem, "Second")
	if !ok || second.Bounds.Center().Y != stop.Center().Y {
		t.Fatalf("second did not move into held row: %v", second.Bounds)
	}
	tt.Advance(time.Second)
	tt.Release(stop.Center())
	tt.Frame()
	if len(stopped) != 1 || stopped[0] != "a" {
		t.Fatalf("stopped after reordering and removing first: %v", stopped)
	}
	if err := tt.Hover("Second"); err != nil {
		t.Fatal(err)
	}
	stop, ok = tt.Find("Hold to stop: Second")
	if !ok {
		t.Fatal("missing second stop")
	}
	tt.Press(stop.Center(), 0)
	tt.Advance(300 * time.Millisecond)
	state.SearchOpen = true
	state.Query = "First"
	data.Set(&threadpanel.CollaborationData{Members: []threadpanel.CollabMember{a, b}})
	state.Refresh()
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Release(stop.Center())
	tt.Frame()
	if tt.HasExactText("Second") || !tt.HasExactText("First") || len(stopped) != 1 {
		t.Fatalf("filtered hold: stopped %v, texts %v", stopped, tt.Texts())
	}
}

func TestCollaborationPreviewBoundsAndSummaryMatch(t *testing.T) {
	var state threadpanel.CollaborationState
	members := []threadpanel.CollabMember{{ID: "group", Title: "Batch", Relation: session.CollabRelationChildSession, Summary: strings.Repeat("前", 150) + "Needle" + strings.Repeat("後", 150)}}
	for _, id := range []string{"shared-prefix-alpha-shared-suffix", "shared-prefix-beta-shared-suffix", "task-gamma", "task-delta"} {
		members = append(members, threadpanel.CollabMember{ID: id, ParentID: "group", Title: strings.Repeat("Name", 60), Relation: session.CollabRelationSubagent, Tone: session.Waiting})
	}
	data := ui.NewSignal(&threadpanel.CollaborationData{Members: members})
	tt := collabPreviewTester(t, &state, data)
	state.SearchOpen = true
	state.Query = "needle"
	state.Refresh()
	tt.Frame()
	if err := tt.Hover("Batch"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(hovercard.SlowOpenDelay + 50*time.Millisecond)
	if !tt.HasText("alpha") || !tt.HasText("beta") || !tt.HasText("(+2)") || !tt.HasText("Needle") || tt.HasText(strings.Repeat("Name", 10)) || tt.HasText(strings.Repeat("前", 100)) {
		t.Errorf("missing bounded details: %v", tt.Texts())
	}
	before := tt.Stats()
	state.Query = "  NEEDLE  "
	state.Refresh()
	tt.Frame()
	if tt.Stats().Made != before.Made || !tt.HasText("Needle") || tt.HasText(strings.Repeat("前", 100)) {
		t.Fatalf("equivalent query disrupted open preview: %v", tt.Texts())
	}
	state.Query = ""
	state.Refresh()
	tt.Frame()
	if err := tt.Hover("Batch"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(hovercard.SlowOpenDelay + 50*time.Millisecond)
	if !tt.HasText(members[0].Summary) {
		t.Errorf("missing full summary after search: %v", tt.Texts())
	}
}

func TestCollaborationLongHoldStableAndRemounted(t *testing.T) {
	for _, mode := range []string{"pointer", "keyboard", "remount"} {
		t.Run(mode, func(t *testing.T) {
			var state threadpanel.CollaborationState
			a := threadpanel.CollabMember{ID: "a", Title: "First", Relation: session.CollabRelationSubagent, Tone: session.Running, CanStop: true}
			b := a
			b.ID, b.Title = "b", "Second"
			data := ui.NewSignal(&threadpanel.CollaborationData{Members: []threadpanel.CollabMember{a, b}})
			var stopped []string
			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				threadpanel.CollaborationPanel(&state, data, threadpanel.CollaborationOptions{OnStop: func(id string) { stopped = append(stopped, id) }})
			}, 320, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()
			if mode == "pointer" {
				if err := tt.Hover("First"); err != nil {
					t.Fatal(err)
				}
				stop, ok := tt.Find("Hold to stop: First")
				if !ok {
					t.Fatal("missing stop")
				}
				tt.Press(stop.Center(), 0)
				tt.Advance(700 * time.Millisecond)
				tt.Advance(time.Second)
				tt.Release(stop.Center())
			} else {
				tt.MoveTo(ui.Point{X: 1, Y: 1})
				if err := tt.Focus("First"); err != nil {
					t.Fatal(err)
				}
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Hold to stop: First") {
					t.Fatal("focus did not enter stop")
				}
				before, _ := tt.AccessByRole(ui.RoleTreeItem, "First")
				tt.KeyPress(0, ui.KeySpace)
				tt.Advance(300 * time.Millisecond)
				if mode == "remount" {
					data.Set(&threadpanel.CollaborationData{Members: []threadpanel.CollabMember{b, a}})
				} else {
					a.Summary = "Updated"
					data.Set(&threadpanel.CollaborationData{Members: []threadpanel.CollabMember{a, b}})
				}
				tt.Frame()
				after, ok := tt.AccessByRole(ui.RoleTreeItem, "First")
				if !ok || (after.Bounds.Y > before.Bounds.Y) != (mode == "remount") {
					t.Fatalf("row movement: %v to %v", before.Bounds, after.Bounds)
				}
				tt.KeyRepeat(0, ui.KeySpace)
				tt.Advance(400 * time.Millisecond)
				tt.KeyRepeat(0, ui.KeySpace)
				tt.Advance(time.Second)
				tt.KeyRelease(0, ui.KeySpace)
			}
			tt.Frame()
			if mode == "remount" {
				if len(stopped) != 0 {
					t.Fatalf("remounted row kept the hold: %v", stopped)
				}
			} else if len(stopped) != 1 || stopped[0] != "a" {
				t.Fatalf("expected exactly one confirmation for first: %v", stopped)
			}
		})
	}
}

func collabPreviewTester(t *testing.T, state *threadpanel.CollaborationState, data *ui.Signal[*threadpanel.CollaborationData]) *ui.Tester {
	t.Helper()
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Style(s.Grow(1))
			ui.Box().Style(s.Width(360), s.Height(s.Fill)).Children(func() { threadpanel.CollaborationPanel(state, data, threadpanel.CollaborationOptions{}) })
		})
	}, 900, 630, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	return tt
}

func TestCollaborationCrossGroupSourceNames(t *testing.T) {
	for _, prefixes := range [][2]string{{"us-east", "eu-west"}, {"项目甲😀", "项目由😃"}, {"项目甲😀", "项目甲😃"}} {
		var state threadpanel.CollaborationState
		members := []threadpanel.CollabMember{{ID: "root", Title: "Batch", Relation: session.CollabRelationChildSession}}
		for i, region := range prefixes {
			tone := session.Waiting
			if i == 1 {
				tone = session.Error
			}
			for _, number := range []string{"001", "002", "003"} {
				members = append(members, threadpanel.CollabMember{ID: region + "-prod-worker-job-" + number, ParentID: "root", Title: "Worker", Relation: session.CollabRelationSubagent, Tone: tone})
			}
		}
		members = append(members, threadpanel.CollabMember{ID: "solo", ParentID: "root", Title: "Single", Relation: session.CollabRelationSubagent, Tone: session.Error, QueuePaused: true})
		tt := collabPreviewTester(t, &state, ui.NewSignal(&threadpanel.CollaborationData{Members: members}))
		if err := tt.Hover("Batch"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(hovercard.SlowOpenDelay + 50*time.Millisecond)
		var body string
		for _, s := range tt.Texts() {
			if strings.Contains(s, "Worker (") {
				body = s
				break
			}
		}
		ids := map[string]bool{}
		for _, part := range strings.Split(body, "Worker (")[1:] {
			id, _, _ := strings.Cut(part, ")")
			ids[id] = true
		}
		if len(ids) != 4 || !utf8.ValidString(body) || strings.Contains(body, "�") ||
			strings.Count(body, prefixes[0]) != 2 || strings.Count(body, prefixes[1]) != 2 ||
			strings.Count(body, "001") != 2 || strings.Count(body, "002") != 2 ||
			!strings.Contains(body, "(+1)") || !strings.Contains(body, "(+2)") || strings.Contains(body, "Single (") {
			t.Errorf("indistinct or invalid names for %v: %q", prefixes, body)
		}
	}
}

func TestCollaborationEquivalentQueriesKeepRowBindingsStable(t *testing.T) {
	var state threadpanel.CollaborationState
	var members []threadpanel.CollabMember
	for i := range 32 {
		members = append(members, threadpanel.CollabMember{Title: "Needle " + string(rune('A'+i)), Relation: session.CollabRelationSubagent})
	}
	tt := collabPreviewTester(t, &state, ui.NewSignal(&threadpanel.CollaborationData{Members: members}))
	state.SearchOpen = true
	state.Query = "needle"
	state.Refresh()
	tt.Frame()
	state.Refresh()
	tt.Frame()
	before := tt.Stats()
	state.Refresh()
	tt.Frame()
	steady := tt.Stats()
	state.Query = " NEEDLE  "
	state.Refresh()
	tt.Frame()
	updated := tt.Stats()
	t.Logf("binding runs after unchanged and equivalent queries: %d, %d", steady.Bindings-before.Bindings, updated.Bindings-steady.Bindings)
	if !tt.HasExactText("Needle A") || updated.Bindings-steady.Bindings >= steady.Bindings-before.Bindings+len(members) {
		t.Fatalf("equivalent query invalidated rows: steady %d, changed %d", steady.Bindings-before.Bindings, updated.Bindings-steady.Bindings)
	}
}

func TestCollaborationDisclosureAndPreviewLocale(t *testing.T) {
	var state threadpanel.CollaborationState
	members := []threadpanel.CollabMember{
		{ID: "group", Title: "Batch", Relation: session.CollabRelationChildSession, Tone: session.Running, Summary: "Running"},
		{ID: "checks", ParentID: "group", Title: "Checks", Relation: session.CollabRelationChildSession, Tone: session.Idle, Summary: "Inspect the results"},
		{ID: "deep", ParentID: "checks", Title: "Validation", Relation: session.CollabRelationSubagent, Tone: session.Waiting, QueuePaused: true},
	}
	data := ui.NewSignal(&threadpanel.CollaborationData{Members: members})
	tt := collabPreviewTester(t, &state, data)
	preview := func(name string) {
		t.Helper()
		tt.MoveTo(ui.Point{X: 1, Y: 1})
		row, ok := tt.AccessByRole(ui.RoleTreeItem, name)
		if !ok {
			t.Fatalf("missing %s", name)
		}
		tt.MoveTo(row.Bounds.Center())
		tt.Advance(hovercard.SlowOpenDelay + 50*time.Millisecond)
	}
	toggle := func() {
		t.Helper()
		row, _ := tt.AccessByRole(ui.RoleTreeItem, "Batch")
		tt.ClickAt(ui.Point{X: row.Bounds.X + 14, Y: row.Bounds.Center().Y})
		tt.Frame()
	}
	preview("Batch")
	if !tt.HasText("Validation · Needs attention") || !tt.HasText("Validation · Queue paused") || tt.HasText("Validation (") || tt.HasText("\nRunning") {
		t.Fatalf("unexpected folded preview: %v", tt.Texts())
	}
	toggle()
	preview("Batch")
	if tt.HasText("Validation") || !tt.HasExactText("Running") || !tt.HasExactText("Checks") {
		t.Fatalf("expanded preview: %v", tt.Texts())
	}
	preview("Checks")
	if !tt.HasExactText("Idle, round finished or interrupted") || !tt.HasText("Validation · Needs attention") || !tt.HasText("Inspect the results") {
		t.Fatalf("third layer preview: %v", tt.Texts())
	}
	toggle()
	preview("Batch")
	if !tt.HasText("Validation · Needs attention") || tt.HasExactText("Checks") {
		t.Fatal(tt.Texts())
	}
	tt.SetLocale("zh-Hans")
	next := append([]threadpanel.CollabMember(nil), members...)
	next[0].Summary = "正在执行"
	data.Set(&threadpanel.CollaborationData{Members: next})
	tt.Frame()
	preview("Batch")
	if !tt.HasExactText("正在执行") || !tt.HasText("Validation · 等待处理") || !tt.HasText("Validation · 队列已暂停") || tt.HasText("Needs attention") || tt.HasText("\n正在执行") {
		t.Fatalf("inconsistent translated preview: %v", tt.Texts())
	}
}

func TestCollaborationLeafStatusPreservesSearchPreview(t *testing.T) {
	var state threadpanel.CollaborationState
	leaf := threadpanel.CollabMember{ID: "leaf", Title: "Leaf", Relation: session.CollabRelationChildSession, Tone: session.Running, Summary: strings.Repeat("before ", 60) + "Needle"}
	data := ui.NewSignal(&threadpanel.CollaborationData{Members: []threadpanel.CollabMember{leaf}})
	tt := collabPreviewTester(t, &state, data)
	state.SearchOpen = true
	state.Query = "needle"
	state.Refresh()
	tt.Frame()
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Leaf")
	if !ok || row.Expandable {
		t.Fatalf("leaf has a disclosure: %+v", row)
	}
	tt.MoveTo(row.Bounds.Center())
	tt.Advance(hovercard.SlowOpenDelay + 50*time.Millisecond)
	if !tt.HasExactText("Running") || !tt.HasText("Needle") {
		t.Fatal(tt.Texts())
	}
	leaf.Tone = session.Idle
	data.Set(&threadpanel.CollaborationData{Members: []threadpanel.CollabMember{leaf}})
	tt.Frame()
	if !tt.HasExactText("Idle, round finished or interrupted") || !tt.HasText("Needle") || tt.HasText(leaf.Summary) {
		t.Fatal(tt.Texts())
	}
}
