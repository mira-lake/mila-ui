package editabletext_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type fixture struct {
	adopt                         bool
	state                         [2]editabletext.State
	source                        [2]editabletext.Source
	changes                       []editabletext.Change
	multiline, readonly, disabled bool
	reject                        bool
	afterView                     func(*ui.Context)
}

func setup() (*fixture, *ui.Tester) {
	f := &fixture{source: [2]editabletext.Source{{ID: "thread-1/title", Revision: 7, Value: "First title"}, {ID: "thread-2/title", Revision: 3, Value: "Second title"}}}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(280).Gap(12).Children(func() {
			for i := range 2 {
				c.Key(i)
				editabletext.Text(c, &f.state[i], f.source[i], editabletext.Options{Label: []string{"First", "Second"}[i], Multiline: f.multiline, ReadOnly: f.readonly, Disabled: f.disabled, OnConfirm: func(q editabletext.Change) error {
					if f.reject || strings.TrimSpace(q.Value) == "" {
						return errors.New("Enter a name")
					}
					f.changes = append(f.changes, q)
					if f.adopt {
						f.source[i].Value = q.Value
						f.source[i].Revision++
					}
					return nil // Deliberately do not adopt: the host owns the displayed value.
				}})
			}
			ui.Button(c, "Outside")
		})
		if f.afterView != nil {
			f.afterView(c)
		}
	}, 340, 400)
	tt.SetLocale("en")
	return f, tt
}

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

func TestConfirmCancelAndHostAdoption(t *testing.T) {
	f, tt := setup()
	before, _ := tt.Access("First")
	click(t, tt, "First")
	if !f.state[0].Editing() {
		t.Fatal("click did not activate")
	}
	after, _ := tt.Access("First")
	if before.Bounds != after.Bounds {
		t.Fatalf("activation moved text: %v -> %v", before.Bounds, after.Bounds)
	}
	tt.Type("中文名称")
	tt.Key(0, ui.KeyEnter)
	if len(f.changes) != 1 || f.changes[0] != (editabletext.Change{ID: "thread-1/title", Revision: 7, Value: "中文名称"}) {
		t.Fatalf("wrong request: %+v", f.changes)
	}
	if f.state[0].Editing() || f.state[0].Draft() != "First title" || !tt.Focused("First") {
		t.Fatal("confirmation did not return to host text with focus")
	}
	tt.Key(0, ui.KeyF2)
	tt.Key(0, ui.KeyEnter)
	if len(f.changes) != 1 {
		t.Fatal("unchanged confirmation emitted a request")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Type("discard")
	tt.Key(0, ui.KeyEscape)
	if f.state[0].Editing() || f.state[0].Draft() != "First title" || !tt.Focused("First") {
		t.Fatal("Escape failed")
	}
	tt.Key(0, ui.KeyF2)
	tt.Type("last character尾")
	click(t, tt, "Confirm text: First")
	if len(f.changes) != 2 || f.changes[1].Value != "last character尾" {
		t.Fatalf("button lost input or duplicate: %+v", f.changes)
	}
	f.source[0].Value = "Adopted by host"
	f.source[0].Revision++
	tt.Frame()
	if f.state[0].Draft() != "Adopted by host" {
		t.Fatal("host adoption missing")
	}
}

func TestBlurAndActionFocus(t *testing.T) {
	f, tt := setup()
	click(t, tt, "First")
	tt.Type("unconfirmed")
	// Tab enters the first action, not outside the control.
	tt.Key(0, ui.KeyTab)
	if !f.state[0].Editing() {
		t.Fatal("focus on confirmation canceled editing")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if f.state[0].Editing() || len(f.changes) != 0 || !tt.Focused("First") {
		t.Fatal("keyboard cancel failed")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Type("discard on blur")
	click(t, tt, "Outside")
	if f.state[0].Editing() || len(f.changes) != 0 || f.state[0].Draft() != "First title" || !tt.Focused("Outside") {
		t.Fatal("blur did not cancel without stealing focus")
	}
}

func TestRevisionReplacementAndMultipleInstances(t *testing.T) {
	f, tt := setup()
	click(t, tt, "First")
	tt.Type("old draft")
	f.source[0].Value = "External"
	f.source[0].Revision++
	tt.Frame()
	if f.state[0].Draft() != "External" || !f.state[0].Editing() {
		t.Fatalf("external revision: draft=%q editing=%v focused=%v", f.state[0].Draft(), f.state[0].Editing(), tt.Focused("First"))
	}
	if f.state[0].ReplaceDraft("thread-2/title", "wrong") {
		t.Fatal("cross-object replacement accepted")
	}
	if !f.state[0].ReplaceDraft(f.source[0].ID, "") {
		t.Fatal("clear failed")
	}
	tt.Frame()
	if f.state[0].Draft() != "" {
		t.Fatal("clear preserved hidden text")
	}
	if !f.state[0].ReplaceDraft(f.source[0].ID, "Replacement") {
		t.Fatal("replacement failed")
	}
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyZ)
	if f.state[0].Draft() != "Replacement" {
		t.Fatal("replacement retained an undo copy")
	}
	f.source[0] = editabletext.Source{ID: "thread-3/title", Revision: 1, Value: "New object"}
	tt.Frame()
	if f.state[0].Editing() || f.state[0].Draft() != "New object" {
		t.Fatal("switch preserved old object's draft")
	}
	click(t, tt, "Second")
	tt.Type("Second changed")
	tt.Key(0, ui.KeyEnter)
	if len(f.changes) != 1 || f.changes[0].ID != "thread-2/title" || f.changes[0].Value != "Second changed" || f.state[0].Draft() != "New object" {
		t.Fatalf("instances crossed: %+v", f.changes)
	}
}

func TestValidationReadOnlyAndDisabled(t *testing.T) {
	f, tt := setup()
	click(t, tt, "First")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyEnter)
	if !f.state[0].Editing() || f.state[0].Error() != "Enter a name" || len(f.changes) != 0 {
		t.Fatal("error was hidden or treated as success")
	}
	tt.Type("valid")
	if f.state[0].Error() != "" {
		t.Fatal("typing did not clear stale error")
	}
	f.reject = true
	tt.Key(0, ui.KeyEnter)
	if !f.state[0].Editing() || f.state[0].Draft() != "valid" {
		t.Fatal("host rejection erased current draft")
	}
	f.readonly = true
	tt.Frame()
	click(t, tt, "First")
	tt.Type("blocked")
	tt.Key(0, ui.KeyEnter)
	if f.state[0].Editing() || f.state[0].Draft() != "First title" {
		t.Fatal("read-only text mutated")
	}
	f.readonly = false
	f.disabled = true
	tt.Frame()
	tt.Key(0, ui.KeyF2)
	if f.state[0].Editing() {
		t.Fatal("disabled editing activated")
	}
}

func TestIMEAndMultiline(t *testing.T) {
	f, tt := setup()
	click(t, tt, "First")
	tt.Compose("zhong", 5)
	tt.Key(0, ui.KeyEnter)
	if !f.state[0].Editing() || len(f.changes) != 0 {
		t.Fatal("IME Enter submitted")
	}
	tt.Type("中文")
	tt.Compose("", 0)
	tt.Key(0, ui.KeyEnter)
	if len(f.changes) != 1 || f.changes[0].Value != "中文" {
		t.Fatalf("Chinese commit: %+v", f.changes)
	}
	f.multiline = true
	tt.Frame()
	click(t, tt, "First")
	tt.Type("Line one")
	tt.Key(0, ui.KeyEnter)
	tt.Type("第二行")
	if !f.state[0].Editing() || len(f.changes) != 1 {
		t.Fatal("multiline Enter submitted")
	}
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(f.changes) != 2 || f.changes[1].Value != "Line one\n第二行" {
		t.Fatalf("multiline confirmation: %+v", f.changes)
	}
}

func TestNarrowWrappingGeometryAndCancelUndo(t *testing.T) {
	f, tt := setup()
	f.multiline = true
	f.source[0].Value = strings.Repeat("长文字 description ", 20)
	tt.Frame()
	before, _ := tt.Access("First")
	click(t, tt, "First")
	after, _ := tt.Access("First")
	if before.Bounds != after.Bounds {
		t.Fatal("wrapped reader changed geometry on activation")
	}
	tt.Type("canceled")
	click(t, tt, "Cancel editing: First")
	click(t, tt, "First")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if strings.Contains(f.state[0].Draft(), "canceled") {
		t.Fatal("canceled draft survived in undo")
	}
}

func TestAdoptedConfirmationReturnsFocusAndCanEditAgain(t *testing.T) {
	f, tt := setup()
	f.adopt = true
	click(t, tt, "First")
	tt.Type("Adopted")
	tt.Key(0, ui.KeyEnter)
	if !tt.Focused("First") || f.state[0].Draft() != "Adopted" {
		t.Fatal("adoption dropped requested return focus")
	}
	tt.Key(0, ui.KeyF2)
	tt.Type("Again")
	tt.Key(0, ui.KeyEnter)
	if len(f.changes) != 2 || f.source[0].Value != "Again" || !tt.Focused("First") {
		t.Fatal("repeat editing after adoption failed")
	}
}

func TestReplacementFromReaderIsUnconfirmedAndCompositionEscape(t *testing.T) {
	f, tt := setup()
	f.state[0].ReplaceDraft(f.source[0].ID, "new current draft")
	tt.Frame()
	if !f.state[0].Editing() || !tt.Focused("First") || f.source[0].Value != "First title" {
		t.Fatal("replacement bypassed editing/adoption boundary")
	}
	tt.Compose("ni", 2)
	tt.Key(0, ui.KeyEscape)
	if !f.state[0].Editing() {
		t.Fatal("IME Escape canceled field")
	}
	tt.Compose("", 0)
	tt.Key(0, ui.KeyEscape)
	if f.state[0].Editing() || f.state[0].Draft() != "First title" {
		t.Fatal("Escape after composition did not cancel")
	}
}

func TestReadOnlyCopiesAndMissingHandlerCannotActivate(t *testing.T) {
	var state editabletext.State
	source := editabletext.Source{ID: "project/title", Value: "Copy this title"}
	tt := ui.NewTester(func(c *ui.Context) { editabletext.Text(c, &state, source, editabletext.Options{Label: "Title"}) }, 300, 120)
	click(t, tt, "Title")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyC)
	if tt.Clipboard() != source.Value {
		t.Fatal("reader lost native copy")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Type("blocked")
	if state.Editing() || state.Draft() != source.Value {
		t.Fatal("missing handler allowed editing")
	}
}

func TestLongNameReaderCopiesFullValueAndPreservesEditGeometry(t *testing.T) {
	f, tt := setup()
	f.source[0].Value = strings.Repeat("Quarterly release review ", 8)
	tt.Frame()
	before, ok := tt.Access("First")
	if !ok || before.Description != f.source[0].Value {
		t.Fatalf("reader description = %q, want one complete copy of the name", before.Description)
	}
	click(t, tt, "First")
	tt.Key(0, ui.KeyEnter)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyC)
	if tt.Clipboard() != f.source[0].Value {
		t.Fatal("ellipsized reader copied a truncated business value")
	}
	tt.Key(0, ui.KeyF2)
	after, _ := tt.Access("First")
	if before.Bounds != after.Bounds {
		t.Fatalf("name reader/editor geometry changed: %v -> %v", before.Bounds, after.Bounds)
	}
	tt.Type("Renamed without a hidden suffix")
	tt.Key(0, ui.KeyEnter)
	if len(f.changes) != 1 || f.changes[0].Value != "Renamed without a hidden suffix" {
		t.Fatal("activation did not select the complete long value")
	}
}

func TestDescriptionReadingReturnsToBeginningAfterConfirmation(t *testing.T) {
	f, tt := setup()
	f.multiline = true
	f.source[0].Value = strings.Repeat("Beginning and middle of a long description. ", 12)
	tt.Frame()
	tt.Move(330, 390)
	before := tt.Image()
	bounds, _ := tt.Access("First")
	click(t, tt, "First")
	f.adopt = true
	tt.Type(f.source[0].Value + " A new ending.")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(f.changes) != 1 {
		t.Fatal("host adoption was not exercised")
	}
	tt.Move(330, 390)
	after := tt.Image()
	// Compare actual rendered text, excluding focus borders and neighboring actions.
	r := bounds.Bounds
	for y := int(r.Y) + 4; y < int(r.Y+r.H)-4; y++ {
		for x := int(r.X) + 4; x < int(r.X+r.W)-4; x++ {
			if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
				t.Fatalf("reading retained an editing viewport at (%d,%d)", x, y)
			}
		}
	}
}

func TestEmptyReaderDoesNotCopyPlaceholderAsValue(t *testing.T) {
	var state editabletext.State
	tt := ui.NewTester(func(c *ui.Context) {
		editabletext.Text(c, &state, editabletext.Source{ID: "project/title"}, editabletext.Options{Label: "Title", Placeholder: "Add text"})
	}, 300, 120)
	tt.SetClipboard("existing clipboard")
	click(t, tt, "Title")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyC)
	if tt.Clipboard() != "existing clipboard" || state.Draft() != "" {
		t.Fatal("placeholder became field content")
	}
}

func TestEscapeFromFocusedActionsCancelsDraft(t *testing.T) {
	for _, tabs := range []int{1, 2} {
		f, tt := setup()
		click(t, tt, "First")
		tt.Type("unconfirmed")
		for i := 0; i < tabs; i++ {
			tt.Key(0, ui.KeyTab)
		}
		action := "Confirm text: First"
		if tabs == 2 {
			action = "Cancel editing: First"
		}
		if !tt.Focused(action) {
			t.Fatalf("action was not focused: %s", action)
		}
		tt.Key(0, ui.KeyEscape)
		if f.state[0].Editing() || f.state[0].Draft() != f.source[0].Value || len(f.changes) != 0 || !tt.Focused("First") {
			t.Fatalf("Escape from %s did not discard and return focus", action)
		}
	}
}

func TestEditingSurfaceUsesSemanticFocus(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		appearance := theme.NewAppearance(options)
		tok := theme.TokensForAppearance(appearance)
		var state editabletext.State
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(appearance.Theme)
			ui.Column(c).Width(300).Padding(12).Children(func() {
				editabletext.Text(c, &state, editabletext.Source{ID: "title", Value: "Project"},
					editabletext.Options{Label: "Title", OnConfirm: func(editabletext.Change) error { return nil }})
			})
		}, 340, 120)
		click(t, tt, "Title")
		editor, ok := tt.Access("Title")
		if !ok || !state.Editing() {
			t.Fatal("editor did not open")
		}
		r := editor.Bounds
		x, y := int(r.X+r.W/2), int(r.Y)
		img := tt.Image()
		if got, want := img.RGBAAt(x, y), tok.Focus.Ring; got.R != want.R || got.G != want.G || got.B != want.B {
			t.Errorf("mode %v, high contrast %t: focus border = %v, want %v", options.Mode, options.HighContrast, got, want)
		}
		if got, want := img.RGBAAt(x, y+3), tok.Surface.Inset; got.R != want.R || got.G != want.G || got.B != want.B {
			t.Errorf("mode %v, high contrast %t: editor face = %v, want %v", options.Mode, options.HighContrast, got, want)
		}
	}
}
