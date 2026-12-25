package changespanel_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestChangesPanelCommitScopeOmitsAndBlocksRevert(t *testing.T) {
	var state changespanel.State
	var reverted []string
	scopeData := func(scope changespanel.Scope) *changespanel.Data {
		return &changespanel.Data{
			Scope:        scope,
			AllowStaging: scope == changespanel.ScopeUncommitted,
			Files: []changespanel.File{
				{
					Path:     "internal/review/view.go",
					Revision: "rev-1",
					Added:    2,
					Deleted:  1,
					OldText:  "package review\nvar v = 1\n",
					NewText:  "package review\nvar v = 2\n",
				},
			},
		}
	}
	data := ui.NewSignal(scopeData(changespanel.ScopeCommit))
	tt := panelTester(t, func() {
		changespanel.Panel(&state, data, changespanel.Options{
			Width: 720,
			OnRevertFile: func(path string) {
				reverted = append(reverted, path)
			},
		})
	}, 720, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	hdr, ok := tt.AccessByRole(ui.RoleButton, "internal/review/view.go")
	if !ok {
		t.Fatal("missing commit-scope file header")
	}
	tt.MoveTo(hdr.Bounds.Center())
	tt.Frame()
	menuBtn, ok := tt.AccessByRole(ui.RoleMenuButton, "File actions: internal/review/view.go")
	if !ok {
		t.Fatalf("missing file actions button in commit scope; access=%v", formatAccess(tt))
	}
	tt.ClickAt(menuBtn.Bounds.Center())
	tt.Frame()
	if _, ok := tt.Find("Revert file"); ok {
		t.Fatal("commit-scope file menu must not render Revert file")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	data.Set(scopeData(changespanel.ScopeUncommitted))
	tt.Frame()
	tt.Frame()
	hdr, ok = tt.AccessByRole(ui.RoleButton, "internal/review/view.go")
	if !ok {
		t.Fatal("missing uncommitted-scope file header")
	}
	tt.MoveTo(hdr.Bounds.Center())
	tt.Frame()
	menuBtn, ok = tt.AccessByRole(ui.RoleMenuButton, "File actions: internal/review/view.go")
	if !ok {
		t.Fatal("missing file actions button in uncommitted scope")
	}
	tt.ClickAt(menuBtn.Bounds.Center())
	tt.Frame()
	if err := tt.Click("Revert file"); err != nil {
		t.Fatalf("uncommitted-scope file menu missing Revert file: %v", err)
	}
	tt.Frame()
	if len(reverted) != 1 || reverted[0] != "internal/review/view.go" {
		t.Fatalf("uncommitted revert calls = %v, want [internal/review/view.go]", reverted)
	}
}

func TestChangesPanelLeafButtonNoLayoutDoubleFlushAndSecondaryHijack(t *testing.T) {
	var state changespanel.State
	disabled := ui.NewSignal(false)
	data := ui.NewSignal(&changespanel.Data{
		Scope: changespanel.ScopeUncommitted,
		Files: []changespanel.File{
			{Path: "a.go", Revision: "1", OldText: "a\n", NewText: "b\n"},
			{Path: "b.go", Revision: "1", OldText: "c\n", NewText: "d\n"},
		},
	})
	tt := panelTester(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
			changespanel.Panel(&state, data, changespanel.Options{Width: 680})
		})
	}, 680, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	btnA, ok := tt.AccessByRole(ui.RoleButton, "a.go")
	if !ok {
		t.Fatal("missing a.go header button")
	}
	btnB, ok := tt.AccessByRole(ui.RoleButton, "b.go")
	if !ok {
		t.Fatal("missing b.go header button")
	}

	tt.Press(btnA.Bounds.Center(), 0)
	disabled.Set(true)
	ui.Flush()
	disabled.Set(false)
	ui.Flush()
	tt.Release(btnA.Bounds.Center())
	tt.Frame()
	if state.IsExpanded("a.go") {
		t.Fatal("no-layout double-Flush disable leaked header toggle click")
	}

	tt.Press(btnA.Bounds.Center(), 0)
	tt.PressButton(btnB.Bounds.Center(), 1, 1)
	tt.Release(btnB.Bounds.Center())
	tt.ReleaseButton(btnB.Bounds.Center(), 1)
	tt.Frame()
	if state.IsExpanded("a.go") || state.IsExpanded("b.go") {
		t.Fatal("secondary hijack leaked header toggle click")
	}
}
