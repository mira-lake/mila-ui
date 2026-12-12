package threadpanel_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func TestGitViewportFollowsMessageHeight(t *testing.T) {
	var state threadpanel.GitState
	data := sampleGitData()
	for i := 1; i <= 40; i++ {
		data.Commits = append(data.Commits, threadpanel.GitCommit{
			SHA: fmt.Sprintf("%040x", i), Subject: fmt.Sprintf("Change %d", i), Timestamp: data.Now,
		})
	}
	tt := newGitPanelTester(t, theme.AppearanceLight, "en", 420, 740, func() {
		threadpanel.GitPanel(&state, data, threadpanel.GitOptions{
			Width: 420, FitViewport: true, ReduceMotion: true,
			ValidateCommitMessage: func(text string) string {
				if text == "" {
					return ""
				}
				return "Add a summary\nExplain the change\nInclude verification"
			},
		})
	})
	tt.Frame()
	tt.Frame()
	field, ok := tt.AccessByRole(ui.RoleTextField, "Commit message")
	if !ok {
		t.Fatal("missing message field")
	}
	tt.ClickAt(field.Bounds.Center())
	check := func() int {
		t.Helper()
		tt.Frame()
		tt.Frame()
		limit := state.GitAutoCommitLimit()
		if limit <= 0 || !tt.HasText(fmt.Sprintf("Show %d more", len(data.Commits)-limit)) || state.Scroll.MaxY() > 1 || !tt.Focused("Commit message") {
			t.Errorf("limit=%d overflow=%v focused=%v", limit, state.Scroll.MaxY(), tt.Focused("Commit message"))
		}
		return limit
	}
	short := check()
	tt.Type("first")
	invalid := check()
	if invalid >= short {
		t.Errorf("adding validation left limit at %d, initially %d", invalid, short)
	}
	tt.Type("\nsecond\nthird\nfourth")
	if long := check(); long >= invalid {
		t.Errorf("multiline input left limit at %d, previously %d", long, invalid)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	if restored := check(); restored != short {
		t.Fatalf("cleared message restored limit %d, want %d", restored, short)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if state.CommitMessage != "first\nsecond\nthird\nfourth" {
		t.Fatalf("quota changes reset message history: %q", state.CommitMessage)
	}
}
