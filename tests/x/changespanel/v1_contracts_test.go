package changespanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestV1DisabledContracts(t *testing.T) {
	t.Run("Panel", func(t *testing.T) {
		data := ui.NewSignal(&changespanel.Data{
			Scope: changespanel.ScopeUncommitted,
			Files: []changespanel.File{
				{
					Path:    "main.go",
					Kind:    changespanel.FileModified,
					OldText: "a\n",
					NewText: "b\n",
					Added:   1,
					Deleted: 1,
				},
			},
		})
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st changespanel.State
				return changespanel.Panel(&st, data, changespanel.Options{})
			},
		})
	})

	t.Run("DiffView", func(t *testing.T) {
		file := ui.NewSignal(&changespanel.File{
			Path:    "main.go",
			Kind:    changespanel.FileModified,
			OldText: "line1\nline2\n",
			NewText: "line1\nline2_changed\n",
			Added:   1,
			Deleted: 1,
		})
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st changespanel.DiffViewState
				return changespanel.DiffView(&st, file, changespanel.DiffViewOptions{})
			},
		})
	})
}

func TestV1WholePanelRebuildElimination(t *testing.T) {
	var st changespanel.State
	data := ui.NewSignal(&changespanel.Data{
		Scope: changespanel.ScopeUncommitted,
		Files: []changespanel.File{
			{Path: "pkg/alpha.go", Kind: changespanel.FileModified, OldText: "a\n", NewText: "b\n", Added: 1, Deleted: 1},
			{Path: "pkg/beta.go", Kind: changespanel.FileModified, OldText: "c\n", NewText: "d\n", Added: 1, Deleted: 1},
		},
	})
	h := testkit.New(t, func() {
		changespanel.Panel(&st, data, changespanel.Options{
			Width: 760,
		})
	}, testkit.WithSize(800, 520), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	inp := firstAccessByRole(t, h, ui.RoleTextField)
	h.ClickAt(testkit.AccessCenter(inp))
	h.Type("alp")
	h.SettleFrames(2)

	h.SetMode(theme.AppearanceDark)
	data.Set(&changespanel.Data{
		Scope: changespanel.ScopeUncommitted,
		Files: []changespanel.File{
			{Path: "pkg/alpha.go", Kind: changespanel.FileModified, OldText: "a\n", NewText: "bb\n", Added: 1, Deleted: 1},
			{Path: "pkg/beta.go", Kind: changespanel.FileModified, OldText: "c\n", NewText: "d\n", Added: 1, Deleted: 1},
			{Path: "pkg/alpha_test.go", Kind: changespanel.FileAdded, NewText: "t\n", Added: 1},
		},
	})
	h.SettleFrames(2)

	after := firstAccessByRole(t, h, ui.RoleTextField)
	if !after.Focused {
		t.Fatalf("Panel filter input lost focus on theme/data update (remounted)")
	}
	h.Type("ha")
	h.SettleFrames(2)
	if st.FilterQuery != "alpha" {
		t.Fatalf("State.FilterQuery = %q, want %q", st.FilterQuery, "alpha")
	}
	h.AssertClean()
}
