package filetree_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFileTreeMultiSelectClearSearchKeepsBaselineArrowStart(t *testing.T) {
	st := outlineTestTree()
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:    prop.Str("Files"),
			Search:   true,
			Multiple: true,
			Height:   240,
		})
	}, testkit.WithSize(360, 300), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	clickControl(t, h, "two.go")
	h.Frame()
	if st.Selected != "two" {
		t.Fatalf("selected = %q, want two", st.Selected)
	}

	clickControl(t, h, "Search loaded names or paths")
	h.Type("zzz")
	h.Frame()
	h.Key(0, ui.KeyEscape)
	h.Frame()
	h.Frame()

	// Clearing an empty search in multi-select keeps the independent selection set
	// without forcing cursor restoration onto two.go; Tab + Down starts at src.
	h.Key(0, ui.KeyTab)
	h.Frame()
	h.Key(0, ui.KeyDown)
	h.Frame()
	if st.Selected != "src" {
		t.Fatalf("multi-select Down after clearing empty search = %q, want src", st.Selected)
	}
}

func TestFileTreeLegacyOnOpenDoubleClickPreselectedFiresOnce(t *testing.T) {
	t.Run("legacy-on-open", func(t *testing.T) {
		st := outlineTestTree()
		st.Selected = "two"
		var opened []string
		h := testkit.New(t, func() {
			filetree.FileTree(&st, filetree.Options{
				Label:      prop.Str("Files"),
				HideHeader: true,
				Height:     220,
				OnOpen:     func(ref filetree.FileRef) { opened = append(opened, ref.Path) },
			})
		}, testkit.WithSize(360, 260), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		twoRow := h.MustAccessByRole(ui.RoleTreeItem, "two.go")
		p := twoRow.Bounds.Center()
		h.ClickCount(p, 1)
		h.ClickCount(p, 2)
		h.Frame()
		if len(opened) != 1 || opened[0] != "/src/two.go" {
			t.Fatalf("legacy OnOpen double-click on preselected file = %q, want [/src/two.go]", opened)
		}
	})

	t.Run("on-activate-preview-and-commit", func(t *testing.T) {
		st := outlineTestTree()
		st.Selected = "two"
		type act struct {
			id        string
			permanent bool
		}
		var got []act
		h := testkit.New(t, func() {
			filetree.FileTree(&st, filetree.Options{
				Label:      prop.Str("Files"),
				HideHeader: true,
				Height:     220,
				OnActivate: func(item filetree.Item, permanent bool) {
					got = append(got, act{item.ID, permanent})
				},
			})
		}, testkit.WithSize(360, 260), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		oneRow := h.MustAccessByRole(ui.RoleTreeItem, "one.go")
		p := oneRow.Bounds.Center()
		h.ClickCount(p, 1)
		h.ClickCount(p, 2)
		h.Frame()
		if len(got) != 2 || got[0] != (act{"one", false}) || got[1] != (act{"one", true}) {
			t.Fatalf("OnActivate preview+commit sequence = %+v, want [{one false} {one true}]", got)
		}
	})
}
