package session_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/x/session"
)

func TestCollabHoverCardTypedToneAndFields(t *testing.T) {
	dataSig := ui.NewSignal(session.CollabHoverData{
		Locale:       "en",
		Icon:         icons.Bot(),
		Title:        "Review Worker",
		StatusText:   "Running",
		Tone:         session.Running,
		QueuePaused:  true,
		Summary:      "Running", // synonymous with status -> suppressed
		Relation:     session.CollabRelationChildSession,
		Subscription: "Subscribed · Queued",
		Origin:       session.CollabOriginFork,
		RuntimeText:  "Agent",
		Worktree:     "feat/review",
		Duration:     "1m 12s",
		Footer:       "Updated · 2m ago",
	})

	h := testkit.New(t, func() {
		session.CollabHoverCard(dataSig.Get)
	}, testkit.WithSize(320, 320), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()

	for _, want := range []string{"Review Worker", "Subscribed · Queued", "feat/review", "1m 12s", "Updated · 2m ago"} {
		if !tt.HasText(want) {
			t.Fatalf("expected hover card text %q; got %v", want, tt.Texts())
		}
	}
	// With non-empty subtitle, the live status dot is hidden from accessibility.
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleStatus && a.Name != "" {
			t.Fatalf("expected hidden status dot when subtitle is present, got %+v", a)
		}
	}

	// Clearing StatusText exposes the typed StatusDot accessible name directly.
	next := dataSig.Peek()
	next.StatusText = ""
	next.Summary = "Inspecting save pipeline"
	dataSig.Set(next)
	tt.Frame()
	if !tt.HasText("Inspecting save pipeline") {
		t.Fatalf("expected non-synonymous summary rendered; got %v", tt.Texts())
	}
	foundStatus := false
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleStatus && a.Name != "" {
			foundStatus = true
			break
		}
	}
	if !foundStatus {
		t.Fatalf("expected visible typed StatusDot when subtitle is empty; access=%v", tt.AccessAll())
	}

	// Completed card switches from live StatusDot to quiet check glyph.
	done := dataSig.Peek()
	done.Completed = true
	done.StatusText = "Completed"
	done.QueuePaused = false
	dataSig.Set(done)
	tt.Frame()
	if !tt.HasText("Completed") {
		t.Fatalf("expected Completed subtitle; got %v", tt.Texts())
	}
}

func TestCollabCompletionWithoutSubtitle(t *testing.T) {
	data := ui.NewSignal(session.CollabHoverData{Title: "Worker", Locale: "en", StatusText: "Running"})
	h := testkit.New(t, func() { session.CollabHoverCard(data.Get) }, testkit.WithSize(320, 200))
	for _, tc := range []struct{ locale, status, summary, want string }{
		{"en", "", "Completed", "Completed"},
		{"en", "Finished", "", "Finished"},
		{"en", "   ", "", "Completed"},
		{"zh-Hans", "", "已完成", "已完成"},
	} {
		data.Set(session.CollabHoverData{Title: "Worker", Locale: tc.locale, Completed: true, StatusText: tc.status, Summary: tc.summary})
		h.Frame()
		visible, accessible := 0, 0
		for _, text := range h.Texts() {
			if text == tc.want {
				visible++
			}
		}
		for _, node := range h.AccessAll() {
			if node.Name == tc.want {
				accessible++
			}
		}
		if visible != 1 || accessible != 1 {
			t.Errorf("%+v: visible=%d accessible=%d", tc, visible, accessible)
		}
	}
}
