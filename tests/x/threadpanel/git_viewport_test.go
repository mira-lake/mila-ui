package threadpanel_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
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
		threadpanel.GitPanel(&state, ui.NewSignal(&data), threadpanel.GitOptions{
			Width: 420, FitViewport: true,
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

func TestGitViewportResizePreservesEditorHistory(t *testing.T) {
	var state threadpanel.GitState
	data := sampleGitData()
	builds := 0
	dataSig := ui.NewSignal(&data)
	tt := newGitPanelTester(t, theme.AppearanceLight, "en", 420, 740, func() {
		builds++
		threadpanel.GitPanel(&state, dataSig, threadpanel.GitOptions{Width: 420, FitViewport: true})
	})
	field, ok := tt.AccessByRole(ui.RoleTextField, "Commit message")
	if !ok {
		t.Fatal("missing message field")
	}
	tt.ClickAt(field.Bounds.Center())
	tt.Type("draft")
	tt.Frame()
	if state.CommitMessage != "draft" || !tt.Focused("Commit message") {
		t.Fatal("draft was not entered")
	}
	before := builds
	for _, h := range []float32{840, 740} {
		tt.Resize(420, h)
		tt.Frame()
		tt.Frame()
		if !tt.Focused("Commit message") || state.CommitMessage != "draft" {
			t.Fatalf("height %.0f lost the focused draft", h)
		}
	}
	if builds != before {
		t.Errorf("resize rebuilt the panel %d extra times", builds-before)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if state.CommitMessage != "" {
		t.Errorf("cannot undo the draft after resize: %q", state.CommitMessage)
	}
}

func TestGitViewportFollowsWorkingTreeControls(t *testing.T) {
	var state threadpanel.GitState
	data := sampleGitData()
	for i := range 40 {
		data.Commits = append(data.Commits, threadpanel.GitCommit{
			SHA: fmt.Sprintf("%040x", i), Subject: fmt.Sprintf("Change %d", i), Timestamp: data.Now,
		})
	}
	sig := ui.NewSignal(&data)
	tt := newGitPanelTester(t, theme.AppearanceLight, "en", 760, 740, func() {
		threadpanel.GitPanel(&state, sig, threadpanel.GitOptions{
			Width: 760, FitViewport: true, OnOpenChanges: func() {},
		})
	})
	limit := func() int {
		t.Helper()
		tt.Frame()
		tt.Frame()
		if state.Scroll.MaxY() > 1 {
			t.Fatalf("unexpected scroll overflow %v", state.Scroll.MaxY())
		}
		return state.GitAutoCommitLimit()
	}
	original := limit()
	clean := data
	clean.ChangedCount, clean.ShowCommitBox = 0, false
	clean.MenuActions, clean.PrimaryAction = nil, threadpanel.GitPrimaryAction{}
	sig.Set(&clean)
	if n := limit(); n <= original {
		t.Errorf("hiding the commit controls did not make room for more history: %d to %d", original, n)
	}
	sig.Set(&data)
	if n := limit(); n != original {
		t.Errorf("restoring the commit controls left a stale row limit: %d to %d", original, n)
	}
}
