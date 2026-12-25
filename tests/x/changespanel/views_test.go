package changespanel_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestStandaloneDiffView(t *testing.T) {
	t.Run("DiffView split vs unified equal-length refresh and missing", func(t *testing.T) {
		var st changespanel.DiffViewState
		file := &changespanel.File{
			Path:     "pkg/app.go",
			Revision: "",
			Added:    1,
			Deleted:  1,
			Language: "go",
			OldText:  "package pkg\nconst v = \"alpha\"\n",
			NewText:  "package pkg\nconst v = \"bravo\"\n",
		}
		fileSig := ui.NewSignal(file)
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			changespanel.DiffView(&st, fileSig, changespanel.DiffViewOptions{
				ScopeKey:    "uncommitted",
				MissingPath: prop.Str("pkg/app.go"),
			}).Key("dv")
		}, 900, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		if !tt.HasText("pkg/app.go") {
			t.Fatal("missing DiffView path header")
		}
		if st.Diff.Layout != editor.DiffSplit {
			t.Fatalf("wide DiffView Layout = %v, want DiffSplit", st.Diff.Layout)
		}

		// Resize below default SplitThreshold (720 DIP) -> switches to Unified.
		tt.Resize(640, 520)
		tt.Frame()
		tt.Frame()
		if st.Diff.Layout != editor.DiffUnified {
			t.Fatalf("narrow DiffView Layout = %v, want DiffUnified", st.Diff.Layout)
		}

		// Equal-length replacement with empty Revision must rebuild Diff.New buffer.
		fileSig.Set(&changespanel.File{
			Path:     "pkg/app.go",
			Revision: "",
			Added:    1,
			Deleted:  1,
			Language: "go",
			OldText:  "package pkg\nconst v = \"alpha\"\n",
			NewText:  "package pkg\nconst v = \"omega\"\n",
		})
		tt.Frame()
		if st.Diff.New == nil || !strings.Contains(st.Diff.New.String(), "omega") {
			t.Fatalf("equal-length replacement with empty Revision left stale Diff.New = %q", st.Diff.New.String())
		}

		fileSig.Set(nil)
		tt.Frame()
		if !tt.HasText("No diff available for this file") {
			t.Fatal("nil file should show No diff available state")
		}
	})

	t.Run("DiffView ReduceMotion suppresses separator button animations", func(t *testing.T) {
		var oldLines, newLines []string
		for i := range 30 {
			line := fmt.Sprintf("const line%02d = %d", i, i)
			oldLines = append(oldLines, line)
			if i == 0 {
				newLines = append(newLines, "const line00 = 100")
			} else if i == 29 {
				newLines = append(newLines, "const line29 = 290")
			} else {
				newLines = append(newLines, line)
			}
		}
		file := &changespanel.File{
			Path:     "pkg/long.go",
			Added:    2,
			Deleted:  2,
			Language: "go",
			OldText:  strings.Join(oldLines, "\n") + "\n",
			NewText:  strings.Join(newLines, "\n") + "\n",
		}

		pressSeparator := func(reduceMotion bool) bool {
			var st changespanel.DiffViewState
			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				motion.Adopt(motion.Policy{ReduceMotion: reduceMotion})
				changespanel.DiffView(&st, ui.NewSignal(file), changespanel.DiffViewOptions{
					ScopeKey: "rm",
				}).Key("dv-rm")
			}, 900, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: false}})
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()
			node, ok := tt.AccessByRole(ui.RoleButton, "Expand down")
			if !ok {
				node, ok = tt.AccessByRole(ui.RoleButton, "Expand all")
			}
			if !ok {
				t.Fatalf("missing separator expand button (reduceMotion=%t)", reduceMotion)
			}
			cx, cy := node.Bounds.X+node.Bounds.W/2, node.Bounds.Y+node.Bounds.H/2
			tt.MoveTo(ui.Point{X: cx, Y: cy})
			tt.Press(ui.Point{X: cx, Y: cy}, 0)
			pending := tt.FrameRequested()
			tt.Release(ui.Point{X: cx, Y: cy})
			return pending
		}

		if !pressSeparator(false) {
			t.Fatal("expected separator button press to animate when ReduceMotion is false")
		}
		if pressSeparator(true) {
			t.Fatal("DiffViewOptions.ReduceMotion=true must suppress separator button press animation")
		}
	})
}
