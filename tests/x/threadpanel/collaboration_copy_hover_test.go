package threadpanel_test

import (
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

func TestCollaborationTerminologyChineseAndEnglish(t *testing.T) {
	now := sampleCollabNow()
	for _, tc := range []struct {
		locale            string
		wantSubagentsSec  string
		wantSubagentRole  string
		wantRuntimeToggle string
		wantRuntimeField  string
	}{
		{
			locale:            "zh-Hans",
			wantSubagentsSec:  "子助手",
			wantSubagentRole:  "子助手",
			wantRuntimeToggle: "显示运行类型标签",
			wantRuntimeField:  "运行类型",
		},
		{
			locale:            "en",
			wantSubagentsSec:  "Subagents",
			wantSubagentRole:  "Subagent",
			wantRuntimeToggle: "Show runtime tags",
			wantRuntimeField:  "Runtime type",
		},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			var state threadpanel.CollaborationState
			prefs := threadpanel.CollaborationPrefs{Filter: threadpanel.CollabFilterAll}
			data := threadpanel.CollaborationData{
				CurrentID: "cur",
				Now:       now,
				Members: []threadpanel.CollabMember{
					{
						ID:           "cur",
						Title:        "Focal session",
						Relation:     threadpanel.CollabRelationCurrent,
						Runtime:      session.RuntimeAgent,
						Tone:         session.Running,
						ProviderIcon: brands.OpenAI(),
					},
					{
						ID:           "child-cli",
						ParentID:     "cur",
						Title:        "CLI worker",
						Relation:     threadpanel.CollabRelationChildSession,
						Subscription: threadpanel.CollabSubscriptionSubscribed,
						Runtime:      session.RuntimeCLI,
						Tone:         session.Running,
						StartedAt:    now.Add(-2 * time.Minute),
					},
					{
						ID:        "sub-1",
						ParentID:  "cur",
						Title:     "Lint helper",
						Relation:  threadpanel.CollabRelationSubagent,
						Tone:      session.Running,
						StartedAt: now.Add(-40 * time.Second),
					},
				},
			}

			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Box().Style(s.Grow(1), s.Height(s.Fill))
					ui.Box().Style(s.Width(380), s.Height(s.Fill)).Children(func() {
						threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{Prefs: &prefs})
					})
				})
			}, 860, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Frame()

			if !tt.HasExactText(tc.wantSubagentsSec) {
				t.Fatalf("locale %s: missing subagents section %q; texts=%v", tc.locale, tc.wantSubagentsSec, tt.Texts())
			}
			toggleBtn, ok := tt.AccessByRole(ui.RoleButton, tc.wantRuntimeToggle)
			if !ok {
				t.Fatalf("locale %s: missing runtime toggle button %q", tc.locale, tc.wantRuntimeToggle)
			}
			// Toggle runtime tags ON and verify real Agent/CLI tags stay verbatim.
			tt.ClickAt(toggleBtn.Bounds.Center())
			tt.Frame()
			if !tt.HasExactText("Agent") || !tt.HasExactText("CLI") {
				t.Fatalf("locale %s: real runtime tags Agent/CLI missing after toggle; texts=%v", tc.locale, tt.Texts())
			}

			// Hover child session to check Runtime field label.
			childRow, ok := tt.AccessByRole(ui.RoleTreeItem, "CLI worker")
			if !ok {
				t.Fatal("missing CLI worker row")
			}
			tt.MoveTo(ui.Point{X: childRow.Bounds.X + 40, Y: childRow.Bounds.Y + childRow.Bounds.H/2})
			tt.Advance(hovercard.SlowOpenDelay + 40*time.Millisecond)
			if !tt.HasExactText(tc.wantRuntimeField) {
				t.Fatalf("locale %s: hover card missing runtime field %q; texts=%v", tc.locale, tc.wantRuntimeField, tt.Texts())
			}

			// Hover subagent to check Role field label.
			subRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Lint helper")
			if !ok {
				t.Fatal("missing Lint helper row")
			}
			roles := countTextsEqual(tt, tc.wantSubagentRole)
			tt.MoveTo(ui.Point{X: subRow.Bounds.X + 40, Y: subRow.Bounds.Y + subRow.Bounds.H/2})
			tt.Advance(hovercard.SlowWarmDelay + 40*time.Millisecond)
			if countTextsEqual(tt, tc.wantSubagentRole) != roles+1 {
				t.Fatalf("locale %s: hover card missing subagent role %q; texts=%v", tc.locale, tc.wantSubagentRole, tt.Texts())
			}
		})
	}
}

func TestCollaborationHoverCardDeduplicatesSynonymousStatusOnly(t *testing.T) {
	now := sampleCollabNow()
	countExactText := func(texts []string, want string) int {
		n := 0
		for _, txt := range texts {
			if txt == want {
				n++
			}
		}
		return n
	}

	for _, tc := range []struct {
		locale       string
		dupDone      string
		dupRun       string
		headerDone   string
		headerRun    string
		distinctWait string
		distinctFail string
		richSummary  string
		userLiteral  string
	}{
		{
			locale:       "zh-Hans",
			dupDone:      "已完成",
			dupRun:       "执行中",
			headerDone:   "已完成",
			headerRun:    "正在执行",
			distinctWait: "待启动",
			distinctFail: "已中止",
			richSummary:  "执行中 · Explore · neon\nChecking files",
			userLiteral:  "已完成\nNo cycles found",
		},
		{
			locale:       "en",
			dupDone:      "Completed",
			dupRun:       "Running",
			headerDone:   "Completed",
			headerRun:    "Running",
			distinctWait: "Pending",
			distinctFail: "Interrupted",
			richSummary:  "Running · Explore · neon\nChecking files",
			userLiteral:  "Completed\nNo cycles found",
		},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			var state threadpanel.CollaborationState
			openCompleted := true
			state.CompletedOpen = &openCompleted
			prefs := threadpanel.CollaborationPrefs{Filter: threadpanel.CollabFilterAll}
			data := threadpanel.CollaborationData{
				CurrentID: "cur",
				Now:       now,
				Members: []threadpanel.CollabMember{
					{ID: "cur", Title: "Focal", Relation: threadpanel.CollabRelationCurrent, Tone: session.Running},
					{
						ID:        "run-dup",
						ParentID:  "cur",
						Title:     "Run bare dup",
						Relation:  threadpanel.CollabRelationSubagent,
						Tone:      session.Running,
						Summary:   tc.dupRun,
						StartedAt: now.Add(-30 * time.Second),
					},
					{
						ID:         "done-dup",
						ParentID:   "cur",
						Title:      "Done bare dup",
						Relation:   threadpanel.CollabRelationSubagent,
						Tone:       session.Idle,
						Completed:  true,
						Summary:    tc.dupDone,
						FinishedAt: now.Add(-2 * time.Minute),
					},
					{
						ID:       "wait-distinct",
						ParentID: "cur",
						Title:    "Wait pending",
						Relation: threadpanel.CollabRelationSubagent,
						Tone:     session.Waiting,
						Summary:  tc.distinctWait,
					},
					{
						ID:        "fail-distinct",
						ParentID:  "cur",
						Title:     "Err interrupted",
						Relation:  threadpanel.CollabRelationSubagent,
						Tone:      session.Error,
						Completed: true,
						Summary:   tc.distinctFail,
					},
					{
						ID:        "rich-keep",
						ParentID:  "cur",
						Title:     "Rich summary",
						Relation:  threadpanel.CollabRelationSubagent,
						Tone:      session.Running,
						Summary:   tc.richSummary,
						StartedAt: now.Add(-1 * time.Minute),
					},
					{
						ID:        "user-keep",
						ParentID:  "cur",
						Title:     "User multiline",
						Relation:  threadpanel.CollabRelationSubagent,
						Tone:      session.Idle,
						Completed: true,
						Summary:   tc.userLiteral,
					},
				},
			}

			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Box().Style(s.Grow(1), s.Height(s.Fill))
					ui.Box().Style(s.Width(380), s.Height(s.Fill)).Children(func() {
						threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{Prefs: &prefs})
					})
				})
			}, 860, 720, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Frame()

			hoverRow := func(title string, first bool) {
				t.Helper()
				row, ok := tt.AccessByRole(ui.RoleTreeItem, title)
				if !ok {
					t.Fatalf("missing row %q", title)
				}
				tt.MoveTo(ui.Point{X: row.Bounds.X + 40, Y: row.Bounds.Y + row.Bounds.H/2})
				if first {
					tt.Advance(hovercard.SlowOpenDelay + 40*time.Millisecond)
				} else {
					tt.Advance(hovercard.SlowWarmDelay + 40*time.Millisecond)
				}
			}

			baseRunCount := countExactText(tt.Texts(), tc.headerRun)
			baseDoneCount := countExactText(tt.Texts(), tc.headerDone)

			// 1. Bare synonymous Running summary is merged with header subtitle.
			hoverRow("Run bare dup", true)
			texts := tt.Texts()
			if added := countExactText(texts, tc.headerRun) - baseRunCount; added != 1 {
				t.Fatalf("locale %s: expected hover card to add 1 header running status %q, added=%d texts=%v", tc.locale, tc.headerRun, added, texts)
			}
			if tc.dupRun != tc.headerRun && countExactText(texts, tc.dupRun) != 0 {
				t.Fatalf("locale %s: synonymous running body %q was not merged; texts=%v", tc.locale, tc.dupRun, texts)
			}

			// 2. Bare synonymous Completed summary is merged with header subtitle.
			hoverRow("Done bare dup", false)
			texts = tt.Texts()
			if added := countExactText(texts, tc.headerDone) - baseDoneCount; added != 1 {
				t.Fatalf("locale %s: expected hover card to add 1 header completed status %q (not duplicated in body), added=%d texts=%v", tc.locale, tc.headerDone, added, texts)
			}

			// 3. Distinct statuses ("Pending"/"待启动", "Interrupted"/"已中止") stay preserved.
			hoverRow("Wait pending", false)
			if !tt.HasText(tc.distinctWait) {
				t.Fatalf("locale %s: distinct waiting status %q was dropped; texts=%v", tc.locale, tc.distinctWait, tt.Texts())
			}
			hoverRow("Err interrupted", false)
			if !tt.HasText(tc.distinctFail) {
				t.Fatalf("locale %s: distinct error status %q was dropped; texts=%v", tc.locale, tc.distinctFail, tt.Texts())
			}

			// 4. Multi-part / user content is NEVER stripped literally.
			hoverRow("Rich summary", false)
			if !tt.HasText(tc.richSummary) {
				t.Fatalf("locale %s: rich role/progress summary %q was mutated or dropped; texts=%v", tc.locale, tc.richSummary, tt.Texts())
			}
			hoverRow("User multiline", false)
			if !tt.HasText(tc.userLiteral) {
				t.Fatalf("locale %s: user multiline summary %q was mutated or dropped; texts=%v", tc.locale, tc.userLiteral, tt.Texts())
			}
			// Verify subscription & role remain present on the card.
			wantSub := "Watched · Immediate"
			if tc.locale == "zh-Hans" {
				wantSub = "已订阅 · 立刻"
			}
			if !tt.HasText(wantSub) {
				t.Fatalf("locale %s: subscription metadata %q missing from hover card", tc.locale, wantSub)
			}
			if strings.Contains(tc.userLiteral, "No cycles found") && !tt.HasText("No cycles found") {
				t.Fatal("user summary content missing")
			}

			// Reset dismisses hover card cleanly without leaving stale status text.
			state.Reset()
			tt.Frame()
			if tt.HasText("No cycles found") {
				t.Fatalf("locale %s: Reset did not dismiss open hover card", tc.locale)
			}
		})
	}
}

func TestCollaborationHoverCardStatusDotPreservesTooltipForLongSubtitle(t *testing.T) {
	now := sampleCollabNow()
	var state threadpanel.CollaborationState
	prefs := threadpanel.CollaborationPrefs{Filter: threadpanel.CollabFilterAll}
	data := threadpanel.CollaborationData{
		CurrentID: "cur",
		Now:       now,
		Members: []threadpanel.CollabMember{
			{ID: "cur", Title: "Focal", Relation: threadpanel.CollabRelationCurrent, Tone: session.Running},
			{
				ID:          "wait-paused",
				ParentID:    "cur",
				Title:       "Long status worker",
				Relation:    threadpanel.CollabRelationSubagent,
				Tone:        session.Waiting,
				QueuePaused: true,
				StartedAt:   now.Add(-45 * time.Second),
			},
		},
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Style(s.Grow(1), s.Height(s.Fill))
			ui.Box().Style(s.Width(380), s.Height(s.Fill)).Children(func() {
				threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{Prefs: &prefs})
			})
		})
	}, 860, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Long status worker")
	if !ok {
		t.Fatal("missing Long status worker row")
	}
	tt.MoveTo(ui.Point{X: row.Bounds.X + 40, Y: row.Bounds.Y + row.Bounds.H/2})
	tt.Advance(hovercard.SlowOpenDelay + 40*time.Millisecond)

	wantFull := "A question or approval needs attention; execution may continue · Queue paused"
	// Subtitle renders once without StatusDot duplicating accessible text.
	subNodes := 0
	var subRect ui.Rect
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleText && node.Name == wantFull {
			subNodes++
			subRect = node.Bounds
		}
	}
	if subNodes != 1 {
		t.Fatalf("expected exactly 1 accessible subtitle node %q, got %d", wantFull, subNodes)
	}

	// Hover the StatusDot sitting to the right of the truncated single-line subtitle inside the hover card.
	beforeCount := countTextsEqual(tt, wantFull)
	dotPt := ui.Point{X: subRect.X + subRect.W + 16, Y: subRect.Y + subRect.H/2}
	tt.MoveTo(dotPt)
	tt.Advance(800 * time.Millisecond)

	if afterCount := countTextsEqual(tt, wantFull); afterCount != beforeCount+1 {
		t.Fatalf("hovering StatusDot inside hover card did not show full status tooltip %q (count before=%d after=%d, texts=%v)", wantFull, beforeCount, afterCount, tt.Texts())
	}
}
