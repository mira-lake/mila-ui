package changespanel_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestChangesScrollAndAnnotationIMEAcrossUpdates(t *testing.T) {
	var state changespanel.State
	mode := ui.NewSignal(theme.AppearanceLight)
	makeData := func(extraFile bool) *changespanel.Data {
		files := []changespanel.File{
			{
				Path:     "internal/core/engine.go",
				Revision: "rev-1",
				Added:    2,
				Deleted:  1,
				OldText:  "package core\n\nfunc Run() int {\n\treturn 1\n}\n",
				NewText:  "package core\n\nfunc Run() int {\n\treturn 2\n}\n",
				Language: "go",
			},
		}
		if extraFile {
			files = append(files, changespanel.File{
				Path:     "internal/core/extra.go",
				Revision: "rev-extra",
				Added:    1,
				OldText:  "package core\n",
				NewText:  "package core\nvar x = 1\n",
				Language: "go",
			})
		}
		return &changespanel.Data{
			Scope: changespanel.ScopeUncommitted,
			Files: files,
		}
	}
	var panelRoot ui.Element
	data := ui.NewSignal(makeData(false))
	state.SetExpanded("internal/core/engine.go", true)
	tt := panelTester(t, func() {
		theme.Adopt(mode)
		panelRoot = changespanel.Panel(&state, data, changespanel.Options{
			Width:     860,
			OnAddNote: func(changespanel.ReviewNote) {},
		})
	}, 860, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Open inline draft annotation input on line 4.
	var lineY, textX float32
	for _, a := range tt.AccessAll() {
		if a.Name == "\treturn 1" && a.Bounds.H > 0 {
			textX, lineY = a.Bounds.X, a.Bounds.Y+a.Bounds.H/2
			break
		}
	}
	if lineY == 0 {
		t.Fatal("missing diff line to open annotation")
	}
	tt.MoveTo(ui.Point{X: textX + 40, Y: lineY})
	tt.Frame()
	tt.ClickAt(ui.Point{X: max(float32(4), textX-12), Y: lineY})
	tt.Frame()
	if err := tt.Click("Add note"); err != nil {
		t.Fatalf("open annotation draft: %v", err)
	}
	tt.Frame()

	noteField, ok := tt.AccessByRole(ui.RoleTextField, "Add note")
	if !ok {
		t.Fatal("missing inline annotation input")
	}
	tt.ClickAt(noteField.Bounds.Center())
	tt.Compose("zhu", 3)
	tt.Frame()
	rootBefore := panelRoot
	clientBefore := tt.TextInputState().Client
	streamScrollBefore := state.Scroll
	if clientBefore == nil || streamScrollBefore == nil {
		t.Fatal("missing annotation client or stream scroll state")
	}

	// Trigger data and theme updates while composing: annotation TextArea & IME preedit survive.
	data.Set(makeData(true))
	tt.Frame()
	if tt.TextInputState().Client != clientBefore {
		t.Fatal("Panel annotation input remounted on data update")
	}
	mode.Set(theme.AppearanceDark)
	tt.Frame()
	if tt.TextInputState().Client != clientBefore {
		t.Fatal("Panel annotation input remounted on theme update")
	}
	tt.Type("批注")
	tt.Frame()
	afterCommit, ok := tt.AccessByRole(ui.RoleTextField, "Add note")
	if !ok || !strings.Contains(afterCommit.Value, "批注") {
		t.Fatalf("annotation IME commit lost across data/theme updates; ok=%v value=%q", ok, afterCommit.Value)
	}

	// Locale update preserves Panel root, scroll container, and draft text.
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if panelRoot != rootBefore {
		t.Fatal("Panel root remounted on locale update")
	}
	if state.Scroll != streamScrollBefore {
		t.Fatal("Panel stream scroll state was replaced on locale update")
	}
	afterLocale, ok := tt.AccessByRole(ui.RoleTextField, "添加批注")
	if !ok || !strings.Contains(afterLocale.Value, "批注") {
		t.Fatalf("annotation draft text lost on locale update; ok=%v value=%q", ok, afterLocale.Value)
	}
}
