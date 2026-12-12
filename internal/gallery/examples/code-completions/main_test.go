package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func newCompletionView(t *testing.T) (*model, *ui.Tester) {
	t.Helper()
	ui.TakeTurn(t)
	m := newModel()
	tt := ui.NewTester(m.view, 600, 420)
	t.Cleanup(func() {
		tt.Close()
		for name, issues := range map[string][]string{
			"untracked reads": tt.Untracked(),
			"owned writes":    tt.OwnedWrites(),
			"static effects":  tt.StaticEffects(),
			"store writes":    tt.StoreWrites(),
		} {
			if len(issues) > 0 {
				t.Errorf("%s: %v", name, issues)
			}
		}
	})
	tt.SetLocale("en")
	return m, tt
}

func requestCompletions(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Click("Request completions"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Println") || !tt.HasText("Printf") {
		t.Fatal("the host did not provide visible completion candidates")
	}
}

func TestCompleteCallInOriginalBuffer(t *testing.T) {
	m, tt := newCompletionView(t)
	buffer := m.editor.Buffer
	requestCompletions(t, tt)
	if err := tt.Click("Println"); err != nil {
		t.Fatal(err)
	}
	if m.editor.Buffer != buffer || buffer.String() != beforeCaret+"intln"+afterCaret {
		t.Fatalf("the original buffer did not retain the completed call: %q", buffer.String())
	}
	tt.Command("undo")
	if buffer.String() != beforeCaret+afterCaret {
		t.Fatalf("undo lost the original prefix: %q", buffer.String())
	}
}

func TestDismissAndRequestAgain(t *testing.T) {
	m, tt := newCompletionView(t)
	requestCompletions(t, tt)
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Println") || m.editor.Buffer.String() != beforeCaret+afterCaret {
		t.Fatal("canceling completion changed the draft or left the menu open")
	}
	requestCompletions(t, tt)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if got := m.editor.Buffer.String(); got != beforeCaret+"intf"+afterCaret {
		t.Fatalf("keyboard completion did not replace the prefix: %q", got)
	}
}
