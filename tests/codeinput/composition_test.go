package codeinput_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeinput"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type compositionTest struct {
	*testkit.Harness
	markOnKey  bool
	markOnText string
}

func newCompositionTest(t *testing.T, label string, view func()) *compositionTest {
	t.Helper()
	f := &compositionTest{}
	f.Harness = testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputKeyDown && f.markOnKey {
				f.markOnKey = false
				f.Compose("3", 1)
			}
		}).Children(view)
	}, testkit.WithSize(360, 120))
	f.SetLocale("en")
	if err := f.Click(label); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *compositionTest) keyDuringPreedit(t *testing.T, mods ui.Modifiers, key ui.Key, beforeKey ...func()) {
	t.Helper()
	for _, before := range beforeKey {
		before()
	}
	f.markOnKey = true
	f.Key(mods, key)
	if f.markOnKey {
		t.Fatal("key did not reach the mounted field")
	}
}

func newCodeCompositionTest(t *testing.T) (*compositionTest, *codeinput.State) {
	t.Helper()
	st := codeinput.NewState(3)
	st.SetCells([]string{"2", "", "9"})
	var f *compositionTest
	f = newCompositionTest(t, "Code, digit 2", func() {
		codeinput.Input(st, codeinput.Options{Label: prop.Str("Code"), Uppercase: true})
		ui.Watch(func() string { return st.Cell(1) }, func(v, _ string) {
			if f != nil && v != "" && f.markOnText != "" {
				m := f.markOnText
				f.markOnText = ""
				f.Compose(m, len([]rune(m)))
			}
		})
	})
	return f, st
}

func TestCodeInputCompositionBetweenTurns(t *testing.T) {
	for _, tc := range []struct {
		name                string
		key                 ui.Key
		wantFocus, previous string
	}{
		{"left", ui.KeyLeft, "Code, digit 1", "2"},
		{"right", ui.KeyRight, "Code, digit 3", "2"},
		{"backspace", ui.KeyBackspace, "Code, digit 1", ""},
	} {
		for _, chord := range []struct {
			name string
			mods ui.Modifiers
		}{{"plain", 0}, {"ctrl", ui.Ctrl}} {
			t.Run(tc.name+"/start/"+chord.name, func(t *testing.T) {
				f, st := newCodeCompositionTest(t)
				f.keyDuringPreedit(t, chord.mods, tc.key)
				f.Key(0, ui.KeyRight)
				if !slices.Equal(st.Cells(), []string{"2", "", "9"}) || !f.Focused("Code, digit 2") {
					t.Fatalf("preedit key changed cells or focus: cells=%q", st.Cells())
				}
				f.Type("b")
				if !slices.Equal(st.Cells(), []string{"2", "B", "9"}) || !f.Focused("Code, digit 3") {
					t.Fatalf("commit did not normalize and advance: cells=%q", st.Cells())
				}
			})
		}
		t.Run(tc.name+"/end", func(t *testing.T) {
			f, st := newCodeCompositionTest(t)
			f.Compose("x", 1)
			f.Compose("", 0)
			f.Key(0, tc.key)
			if !slices.Equal(st.Cells(), []string{tc.previous, "", "9"}) || !f.Focused(tc.wantFocus) {
				t.Fatalf("after preedit: cells=%q, want previous cell %q and focus on %q", st.Cells(), tc.previous, tc.wantFocus)
			}
		})
	}
}

func TestCodeInputCommitWhileNextCandidateIsMarked(t *testing.T) {
	f, st := newCodeCompositionTest(t)
	f.markOnText = "x"
	f.Type("b")
	if !f.Focused("Code, digit 2") {
		t.Fatal("earlier commit moved focus during the next composition")
	}
	f.Compose("", 0)
	if !slices.Equal(st.Cells(), []string{"2", "B", "9"}) || !f.Focused("Code, digit 3") {
		t.Fatalf("committed cell did not finish after cancellation: cells=%q", st.Cells())
	}
}

func TestCodeInputDeferredCommitStaysWithBinding(t *testing.T) {
	stateA := codeinput.NewState(3)
	stateSig := ui.NewSignal(stateA)
	var f *compositionTest
	f = newCompositionTest(t, "Code, digit 2", func() {
		ui.DynamicOn(stateSig.Get, func(st *codeinput.State) {
			codeinput.Input(st, codeinput.Options{
				Label:     prop.Str("Code"),
				Uppercase: true,
			})
		})
		ui.Watch(func() string { return stateA.Cell(1) }, func(v, _ string) {
			if f != nil && v != "" && f.markOnText != "" {
				m := f.markOnText
				f.markOnText = ""
				f.Compose(m, len([]rune(m)))
			}
		})
	})
	f.markOnText = "x"
	f.Type("b")
	replacement := codeinput.NewState(3)
	replacement.SetCell(1, "b")
	stateSig.Set(replacement)
	f.Frame()
	f.Compose("", 0)
	if replacement.Cell(1) != "b" {
		t.Fatalf("deferred commit reached the replacement field: cells=%q", replacement.Cells())
	}
}

func TestCodeInputSameValueCandidateCommit(t *testing.T) {
	for _, commit := range []bool{false, true} {
		name := "cancel"
		if commit {
			name = "commit"
		}
		t.Run(name, func(t *testing.T) {
			f, st := newCodeCompositionTest(t)
			if err := f.Click("Code, digit 1"); err != nil {
				t.Fatal(err)
			}
			if commit {
				f.Compose("x", 1)
				f.Compose("", 0)
				f.Type("2")
				f.Frame()
				if !slices.Equal(st.Cells(), []string{"2", "", "9"}) || !f.Focused("Code, digit 2") {
					t.Fatalf("same-value replacement did not advance: cells=%q", st.Cells())
				}
			} else {
				f.Key(0, ui.KeyEnd)
				f.Compose("x", 1)
				f.Compose("", 0)
				f.Frame()
				if !slices.Equal(st.Cells(), []string{"2", "", "9"}) || !f.Focused("Code, digit 1") {
					t.Fatalf("pure preedit advanced or edited a neighbor: cells=%q", st.Cells())
				}
			}
		})
	}
}

func TestCompositionOnSubmit(t *testing.T) {
	for _, tc := range []struct {
		label       string
		key         ui.Key
		digit, want string
	}{
		{"Code, digit 2", ui.KeyHome, "9", "1935"},
		{"Code, digit 2", ui.KeyEnd, "9", "1935"},
		{"Code, digit 2", ui.KeyHome, "987", "1987"},
		{"Code, digit 2", ui.KeyEnd, "987", "1987"},
		{"Code, digit 4", 0, "4", "1234"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			st := codeinput.NewState(4)
			st.SetCells([]string{"1", "2", "3", "5"})
			var submitted string
			visible := ui.NewSignal(true)
			h := newCompositionTest(t, tc.label, func() {
				ui.Show(visible.Get, func() { codeinput.Input(st, codeinput.Options{Label: prop.Str("Code")}) })
				ui.Button("Submit").OnClick(func() {
					submitted = st.Value()
					visible.Set(false)
				})
			})
			if tc.key != 0 {
				h.Key(0, tc.key)
			}
			h.Compose(tc.digit, len(tc.digit))
			h.MustClick("Submit")
			if submitted != tc.want || st.Value() != tc.want {
				t.Fatalf("submitted %q, kept %q, want %q", submitted, st.Value(), tc.want)
			}
		})
	}
}

func TestCompositionBlurKeepsNeighborDigits(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyHome, ui.KeyEnd} {
		st := codeinput.NewState(4)
		st.SetCells([]string{"1", "2", "3", "4"})
		h := newCompositionTest(t, "Code, digit 2", func() {
			codeinput.Input(st, codeinput.Options{Label: prop.Str("Code")})
			ui.TextInput(ui.NewSignal("")).Label("Other")
		})
		h.Key(0, key)
		h.Compose("9", 1)
		h.MustClick("Other")
		h.SettleFrames(2)
		if st.Value() != "1934" || !h.Focused("Other") {
			t.Errorf("blur after %v: %q", key, st.Value())
		}
	}
}

func TestPasteAfterCompositionBackspace(t *testing.T) {
	st := codeinput.NewState(6)
	h := newCompositionTest(t, "Code, digit 1", func() {
		codeinput.Input(st, codeinput.Options{Label: prop.Str("Code")})
	})
	h.Type("4")
	h.Compose("a", 1)
	h.Key(0, ui.KeyBackspace)
	if st.Value() != "4" || !h.Focused("Code, digit 2") {
		t.Fatalf("composition backspace changed cells or focus: %q", st.Cells())
	}
	h.SetClipboard("12-34 56")
	h.Key(ui.Ctrl, ui.KeyV)
	if st.Value() != "123456" || !st.Complete() || !h.Focused("Code, digit 6") {
		t.Fatalf("paste after composition: %q", st.Cells())
	}
}

func TestPasteReplacesNumericPreedit(t *testing.T) {
	for _, tc := range []struct{ label, text, want, focus string }{
		{"Code, digit 2", "8", "1834", "Code, digit 3"},
		{"Code, digit 2", "1234", "1234", "Code, digit 4"},
		{"Code, digit 4", "5678", "5678", "Code, digit 4"},
	} {
		t.Run(tc.label+"/"+tc.text, func(t *testing.T) {
			st := codeinput.NewState(4)
			st.SetCells([]string{"1", "2", "3", "4"})
			h := newCompositionTest(t, tc.label, func() { codeinput.Input(st, codeinput.Options{Label: prop.Str("Code")}) })
			h.Compose("9", 1)
			h.SetClipboard(tc.text)
			h.Key(ui.Ctrl, ui.KeyV)
			if st.Value() != tc.want || !h.Focused(tc.focus) {
				t.Fatalf("after paste: %q, want %q with focus on %s", st.Cells(), tc.want, tc.focus)
			}
		})
	}
}

func TestCompositionCompletionFocusOrder(t *testing.T) {
	st := codeinput.NewState(4)
	st.SetCells([]string{"1", "", "3", "4"})
	var log []bool
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			codeinput.Input(st, codeinput.Options{Label: prop.Str("Code")})
			ui.Button("Other").OnFocus(func(in bool) {
				log = append(log, in)
			})
			submit := ui.Button("Submit")
			ui.Watch(st.Complete, func(full, _ bool) {
				if full {
					submit.Focus()
				}
			})
		})
	})
	h.SetLocale("en")
	h.MustClick("Code, digit 2")
	h.Compose("8", 1)
	h.MustClick("Other")
	h.SettleFrames(2)
	if st.Value() != "1834" || !h.Focused("Submit") || !slices.Equal(log, []bool{true, false}) {
		t.Fatalf("value=%q submit=%v Other.OnFocus=%v",
			st.Value(), h.Focused("Submit"), log)
	}
}

func TestPasteOverPreeditUndo(t *testing.T) {
	st := codeinput.NewState(4)
	st.SetCells([]string{"1", "2", "3", "4"})
	h := testkit.New(t, func() {
		codeinput.Input(st, codeinput.Options{Label: prop.Str("Code")})
	})
	h.SetLocale("en")
	h.MustClick("Code, digit 2")
	h.Compose("8", 1)
	h.SetClipboard("8")
	h.Key(ui.Ctrl, ui.KeyV)
	h.SettleFrames(2)
	if st.Value() != "1834" {
		t.Fatal(st.Cells())
	}
	h.MustClick("Code, digit 2")
	h.Key(ui.Ctrl, ui.KeyZ)
	if st.Value() != "1234" {
		t.Fatalf("undo = %q", st.Value())
	}
	h.Command("redo")
	if st.Value() != "1834" {
		t.Fatalf("redo = %q", st.Value())
	}
}

func TestPasteOverLastPreeditKeepsSelection(t *testing.T) {
	for _, paste := range []string{"8", "5678"} {
		t.Run(paste, func(t *testing.T) {
			st := codeinput.NewState(4)
			st.SetCells([]string{"1", "2", "3", "4"})
			h := newCompositionTest(t, "Code, digit 4", func() { codeinput.Input(st, codeinput.Options{Label: prop.Str("Code")}) })
			h.Compose("9", 1)
			h.SetClipboard(paste)
			h.Key(ui.Ctrl, ui.KeyV)
			if state := h.TextInputState(); state.Start != 0 || state.End != 1 {
				t.Errorf("selection = %d..%d", state.Start, state.End)
			}
			if !h.TextInputState().NoInputMethod {
				t.Error("input method did not pause")
			}
			if st.Cell(3) != "8" || !h.Focused("Code, digit 4") {
				t.Fatal(st.Cells())
			}
			h.Key(0, ui.KeyBackspace)
			if st.Cell(3) != "" {
				t.Fatalf("Backspace left %q", st.Cell(3))
			}
			h.Command("undo")
			if st.Cell(3) != "8" {
				t.Fatal(st.Cells())
			}
			h.Command("undo")
			if st.Cell(3) != "4" {
				t.Fatal(st.Cells())
			}
			h.Command("redo")
			if st.Cell(3) != "8" {
				t.Fatal(st.Cells())
			}
			h.SettleFrames(3)
			if h.TextInputState().NoInputMethod {
				t.Fatal("input method did not resume")
			}
		})
	}
}

func TestTouchSubmitIncludesPreedit(t *testing.T) {
	st := codeinput.NewState(4)
	st.SetCells([]string{"1", "", "3", "4"})
	visible := ui.NewSignal(true)
	var submitted string
	h := newCompositionTest(t, "Code, digit 2", func() {
		ui.Show(visible.Get, func() { codeinput.Input(st, codeinput.Options{Label: prop.Str("Code")}) })
		ui.Button("Submit").OnClick(func() { submitted = st.Value(); visible.Set(false) })
	})
	h.Compose("8", 1)
	r := h.MustAccessByRole(ui.RoleButton, "Submit").Bounds
	p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	h.FingerDown(p)
	h.FingerUp(p)
	if visible.Peek() || submitted != "1834" {
		t.Fatalf("visible=%v submitted=%q", visible.Peek(), submitted)
	}
}
