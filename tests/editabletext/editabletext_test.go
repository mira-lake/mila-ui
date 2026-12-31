package editabletext_test

import (
	"errors"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type fixture struct {
	adopt     bool
	state     [2]editabletext.State
	source    [2]*ui.Signal[editabletext.Source]
	changes   []editabletext.Change
	multiline *ui.Signal[bool]
	readonly  *ui.Signal[bool]
	disabled  *ui.Signal[bool]
	reject    bool
	root      ui.Element
}

func setup(t *testing.T) (*fixture, *testkit.Harness) {
	t.Helper()
	f := &fixture{
		source: [2]*ui.Signal[editabletext.Source]{
			ui.NewSignal(editabletext.Source{ID: "thread-1/title", Revision: 7, Value: "First title"}),
			ui.NewSignal(editabletext.Source{ID: "thread-2/title", Revision: 3, Value: "Second title"}),
		},
		multiline: ui.NewSignal(false),
		readonly:  ui.NewSignal(false),
		disabled:  ui.NewSignal(false),
	}
	h := testkit.New(t, func() {
		f.root = ui.Column().Style(s.Width(280), s.Gap(12))
		f.root.Children(func() {
			labels := [2]string{"First", "Second"}
			for i := range 2 {
				idx := i
				ui.DynamicOn(f.multiline.Get, func(multi bool) {
					editabletext.Text(&f.state[idx], f.source[idx].Get, editabletext.Options{
						Label:     prop.Str(labels[idx]),
						Multiline: multi,
						ReadOnly:  f.readonly.Get,
						OnConfirm: func(q editabletext.Change) error {
							if f.reject || strings.TrimSpace(q.Value) == "" {
								return errors.New("Enter a name")
							}
							f.changes = append(f.changes, q)
							if f.adopt {
								cur := f.source[idx].Peek()
								cur.Value = q.Value
								cur.Revision++
								f.source[idx].Set(cur)
							}
							return nil // Deliberately do not adopt unless f.adopt: the host owns the displayed value.
						},
					}).Disabled(f.disabled)
				})
			}
			ui.Button("Outside")
		})
	}, testkit.WithSize(340, 400))
	h.SetLocale("en")
	return f, h
}

func TestConfirmCancelAndHostAdoption(t *testing.T) {
	f, h := setup(t)
	before := h.MustAccessNamed("First")
	h.MustClick("First")
	if !f.state[0].Editing() {
		t.Fatal("click did not activate")
	}
	after := h.MustAccessNamed("First")
	if before.Bounds != after.Bounds {
		t.Fatalf("activation moved text: %v -> %v", before.Bounds, after.Bounds)
	}
	h.Type("中文名称")
	h.Key(0, ui.KeyEnter)
	if len(f.changes) != 1 || f.changes[0] != (editabletext.Change{ID: "thread-1/title", Revision: 7, Value: "中文名称"}) {
		t.Fatalf("wrong request: %+v", f.changes)
	}
	if f.state[0].Editing() || f.state[0].Draft() != "First title" || !h.Focused("First") {
		t.Fatal("confirmation did not return to host text with focus")
	}
	h.Key(0, ui.KeyF2)
	h.Key(0, ui.KeyEnter)
	if len(f.changes) != 1 {
		t.Fatal("unchanged confirmation emitted a request")
	}
	h.Key(0, ui.KeyEnter)
	h.Type("discard")
	h.Key(0, ui.KeyEscape)
	if f.state[0].Editing() || f.state[0].Draft() != "First title" || !h.Focused("First") {
		t.Fatal("Escape failed")
	}
	h.Key(0, ui.KeyF2)
	h.Type("last character尾")
	h.MustClick("Confirm text: First")
	if len(f.changes) != 2 || f.changes[1].Value != "last character尾" {
		t.Fatalf("button lost input or duplicate: %+v", f.changes)
	}
	cur := f.source[0].Peek()
	cur.Value = "Adopted by host"
	cur.Revision++
	f.source[0].Set(cur)
	h.Frame()
	if f.state[0].Draft() != "Adopted by host" {
		t.Fatal("host adoption missing")
	}
}

func TestBlurAndActionFocus(t *testing.T) {
	f, h := setup(t)
	h.MustClick("First")
	h.Type("unconfirmed")
	testkit.AssertButtonOrder(t, ui.LeftToRight, h.MustFind("Cancel editing: First"), h.MustFind("Confirm text: First"))
	// Tab enters the first action, not outside the control.
	h.Key(0, ui.KeyTab)
	if !f.state[0].Editing() || !h.Focused("Cancel editing: First") {
		t.Fatal("Tab did not keep the draft active on Cancel")
	}
	h.Key(0, ui.KeyEnter)
	if f.state[0].Editing() || len(f.changes) != 0 || !h.Focused("First") {
		t.Fatal("keyboard cancel failed")
	}
	h.Key(0, ui.KeyEnter)
	h.Type("discard on blur")
	h.MustClick("Outside")
	if f.state[0].Editing() || len(f.changes) != 0 || f.state[0].Draft() != "First title" || !h.Focused("Outside") {
		t.Fatal("blur did not cancel without stealing focus")
	}
}

func TestRevisionReplacementAndMultipleInstances(t *testing.T) {
	f, h := setup(t)
	h.MustClick("First")
	h.Type("old draft")
	cur := f.source[0].Peek()
	cur.Value = "External"
	cur.Revision++
	f.source[0].Set(cur)
	h.Frame()
	if f.state[0].Draft() != "External" || !f.state[0].Editing() {
		t.Fatalf("external revision: draft=%q editing=%v focused=%v", f.state[0].Draft(), f.state[0].Editing(), h.Focused("First"))
	}
	if f.state[0].ReplaceDraft("thread-2/title", "wrong") {
		t.Fatal("cross-object replacement accepted")
	}
	if !f.state[0].ReplaceDraft(f.source[0].Peek().ID, "") {
		t.Fatal("clear failed")
	}
	h.Frame()
	if f.state[0].Draft() != "" {
		t.Fatal("clear preserved hidden text")
	}
	if !f.state[0].ReplaceDraft(f.source[0].Peek().ID, "Replacement") {
		t.Fatal("replacement failed")
	}
	h.Frame()
	h.Key(ui.Cmd, ui.KeyZ)
	if f.state[0].Draft() != "Replacement" {
		t.Fatal("replacement retained an undo copy")
	}
	f.source[0].Set(editabletext.Source{ID: "thread-3/title", Revision: 1, Value: "New object"})
	h.Frame()
	if f.state[0].Editing() || f.state[0].Draft() != "New object" {
		t.Fatal("switch preserved old object's draft")
	}
	h.MustClick("Second")
	h.Type("Second changed")
	h.Key(0, ui.KeyEnter)
	if len(f.changes) != 1 || f.changes[0].ID != "thread-2/title" || f.changes[0].Value != "Second changed" || f.state[0].Draft() != "New object" {
		t.Fatalf("instances crossed: %+v", f.changes)
	}
}

func TestValidationReadOnlyAndDisabled(t *testing.T) {
	f, h := setup(t)
	h.MustClick("First")
	h.Key(ui.Cmd, ui.KeyA)
	h.Key(0, ui.KeyBackspace)
	h.Key(0, ui.KeyEnter)
	if !f.state[0].Editing() || f.state[0].Error() != "Enter a name" || len(f.changes) != 0 {
		t.Fatal("error was hidden or treated as success")
	}
	h.Type("valid")
	if f.state[0].Error() != "" {
		t.Fatal("typing did not clear stale error")
	}
	f.reject = true
	h.Key(0, ui.KeyEnter)
	if !f.state[0].Editing() || f.state[0].Draft() != "valid" {
		t.Fatal("host rejection erased current draft")
	}
	f.readonly.Set(true)
	h.Frame()
	h.MustClick("First")
	h.Type("blocked")
	h.Key(0, ui.KeyEnter)
	if f.state[0].Editing() || f.state[0].Draft() != "First title" {
		t.Fatal("read-only text mutated")
	}
	f.readonly.Set(false)
	f.disabled.Set(true)
	h.Frame()
	h.Key(0, ui.KeyF2)
	if f.state[0].Editing() {
		t.Fatal("disabled editing activated")
	}
}

func TestIMEAndMultiline(t *testing.T) {
	f, h := setup(t)
	h.MustClick("First")
	h.Compose("zhong", 5)
	h.Key(0, ui.KeyEnter)
	if !f.state[0].Editing() || len(f.changes) != 0 {
		t.Fatal("IME Enter submitted")
	}
	h.Type("中文")
	h.Compose("", 0)
	h.Key(0, ui.KeyEnter)
	if len(f.changes) != 1 || f.changes[0].Value != "中文" {
		t.Fatalf("Chinese commit: %+v", f.changes)
	}
	f.multiline.Set(true)
	h.Frame()
	h.MustClick("First")
	h.Type("Line one")
	h.Key(0, ui.KeyEnter)
	h.Type("第二行")
	if !f.state[0].Editing() || len(f.changes) != 1 {
		t.Fatal("multiline Enter submitted")
	}
	h.Key(ui.Ctrl, ui.KeyEnter)
	if len(f.changes) != 2 || f.changes[1].Value != "Line one\n第二行" {
		t.Fatalf("multiline confirmation: %+v", f.changes)
	}
}

func TestNarrowWrappingGeometryAndCancelUndo(t *testing.T) {
	f, h := setup(t)
	f.multiline.Set(true)
	cur := f.source[0].Peek()
	cur.Value = strings.Repeat("长文字 description ", 20)
	f.source[0].Set(cur)
	h.Frame()
	before := h.MustAccessNamed("First")
	h.MustClick("First")
	after := h.MustAccessNamed("First")
	if before.Bounds != after.Bounds {
		t.Fatalf("wrapped reader changed geometry on activation: %v -> %v", before.Bounds, after.Bounds)
	}
	h.Type("canceled")
	h.MustClick("Cancel editing: First")
	h.MustClick("First")
	h.Key(ui.Cmd, ui.KeyZ)
	if strings.Contains(f.state[0].Draft(), "canceled") {
		t.Fatal("canceled draft survived in undo")
	}
}

func TestAdoptedConfirmationReturnsFocusAndCanEditAgain(t *testing.T) {
	f, h := setup(t)
	f.adopt = true
	h.MustClick("First")
	h.Type("Adopted")
	h.Key(0, ui.KeyEnter)
	if !h.Focused("First") || f.state[0].Draft() != "Adopted" {
		t.Fatalf("adoption dropped requested return focus: focused=%v draft=%q", h.Focused("First"), f.state[0].Draft())
	}
	h.Key(0, ui.KeyF2)
	h.Type("Again")
	h.Key(0, ui.KeyEnter)
	if len(f.changes) != 2 || f.source[0].Peek().Value != "Again" || !h.Focused("First") {
		t.Fatalf("repeat editing after adoption failed: changes=%+v source=%q focused=%v", f.changes, f.source[0].Peek().Value, h.Focused("First"))
	}
}

func TestReplacementFromReaderIsUnconfirmedAndCompositionEscape(t *testing.T) {
	f, h := setup(t)
	f.state[0].ReplaceDraft(f.source[0].Peek().ID, "new current draft")
	h.Frame()
	if !f.state[0].Editing() || !h.Focused("First") || f.source[0].Peek().Value != "First title" {
		t.Fatal("replacement bypassed editing/adoption boundary")
	}
	h.Compose("ni", 2)
	h.Key(0, ui.KeyEscape)
	if !f.state[0].Editing() {
		t.Fatal("IME Escape canceled field")
	}
	h.Compose("", 0)
	h.Key(0, ui.KeyEscape)
	if f.state[0].Editing() || f.state[0].Draft() != "First title" {
		t.Fatal("Escape after composition did not cancel")
	}
}

func TestReadOnlyCopiesAndMissingHandlerCannotActivate(t *testing.T) {
	var state editabletext.State
	source := editabletext.Source{ID: "project/title", Value: "Copy this title"}
	h := testkit.New(t, func() {
		editabletext.Text(&state, source, editabletext.Options{Label: prop.Str("Title")})
	}, testkit.WithSize(300, 120))
	h.MustClick("Title")
	h.Key(ui.Cmd, ui.KeyA)
	h.Key(ui.Cmd, ui.KeyC)
	if h.Clipboard() != source.Value {
		t.Fatalf("reader lost native copy: got %q want %q", h.Clipboard(), source.Value)
	}
	h.Key(0, ui.KeyEnter)
	h.Type("blocked")
	if state.Editing() || state.Draft() != source.Value {
		t.Fatal("missing handler allowed editing")
	}
}

func TestLongNameReaderCopiesFullValueAndPreservesEditGeometry(t *testing.T) {
	f, h := setup(t)
	cur := f.source[0].Peek()
	cur.Value = strings.Repeat("Quarterly release review ", 8)
	f.source[0].Set(cur)
	h.Frame()
	before, ok := h.AccessNamed("First")
	if !ok || before.Description != cur.Value {
		t.Fatalf("reader description = %q, want one complete copy of the name", before.Description)
	}
	h.MustClick("First")
	h.Key(0, ui.KeyEnter)
	h.Key(ui.Cmd, ui.KeyA)
	h.Key(ui.Cmd, ui.KeyC)
	if h.Clipboard() != cur.Value {
		t.Fatalf("ellipsized reader copied a truncated business value: got %q want %q", h.Clipboard(), cur.Value)
	}
	h.Key(0, ui.KeyF2)
	after := h.MustAccessNamed("First")
	if before.Bounds != after.Bounds {
		t.Fatalf("name reader/editor geometry changed: %v -> %v", before.Bounds, after.Bounds)
	}
	h.Type("Renamed without a hidden suffix")
	h.Key(0, ui.KeyEnter)
	if len(f.changes) != 1 || f.changes[0].Value != "Renamed without a hidden suffix" {
		t.Fatal("activation did not select the complete long value")
	}
}

func TestDescriptionReadingReturnsToBeginningAfterConfirmation(t *testing.T) {
	f, h := setup(t)
	f.multiline.Set(true)
	cur := f.source[0].Peek()
	cur.Value = strings.Repeat("Beginning and middle of a long description. ", 12)
	f.source[0].Set(cur)
	h.Frame()
	h.MoveTo(ui.Point{X: 330, Y: 390})
	before := h.Image()
	bounds := h.MustAccessNamed("First")
	h.MustClick("First")
	f.adopt = true
	h.Type(cur.Value + " A new ending.")
	h.Key(ui.Ctrl, ui.KeyEnter)
	if len(f.changes) != 1 {
		t.Fatal("host adoption was not exercised")
	}
	h.MoveTo(ui.Point{X: 330, Y: 390})
	after := h.Image()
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
	h := testkit.New(t, func() {
		editabletext.Text(&state, editabletext.Source{ID: "project/title"}, editabletext.Options{Label: prop.Str("Title"), Placeholder: prop.Str("Add text")})
	}, testkit.WithSize(300, 120))
	h.SetClipboard("existing clipboard")
	h.MustClick("Title")
	h.Key(ui.Cmd, ui.KeyA)
	h.Key(ui.Cmd, ui.KeyC)
	if h.Clipboard() != "existing clipboard" || state.Draft() != "" {
		t.Fatal("placeholder became field content")
	}
}

func TestEscapeFromFocusedActionsCancelsDraft(t *testing.T) {
	for _, tabs := range []int{1, 2} {
		f, h := setup(t)
		h.MustClick("First")
		h.Type("unconfirmed")
		for i := 0; i < tabs; i++ {
			h.Key(0, ui.KeyTab)
		}
		action := "Confirm text: First"
		if tabs == 1 {
			action = "Cancel editing: First"
		}
		if !h.Focused(action) {
			t.Fatalf("action was not focused: %s", action)
		}
		h.Key(0, ui.KeyEscape)
		if f.state[0].Editing() || f.state[0].Draft() != f.source[0].Peek().Value || len(f.changes) != 0 || !h.Focused("First") {
			t.Fatalf("Escape from %s did not discard and return focus", action)
		}
	}
}

func TestEditingSurfaceUsesSemanticFocusAndLiveThemeSwitch(t *testing.T) {
	modes := []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	}
	var state editabletext.State
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Padding(12)).Children(func() {
			editabletext.Text(&state, editabletext.Source{ID: "title", Value: "Project"}, editabletext.Options{
				Label:     prop.Str("Title"),
				OnConfirm: func(editabletext.Change) error { return nil },
			})
		})
	}, testkit.WithSize(340, 120), testkit.WithAppearanceOptions(modes[0]))
	h.MustClick("Title")
	if !state.Editing() {
		t.Fatal("editor did not open")
	}
	for _, options := range modes {
		h.SetAppearanceOptions(options)
		tok := h.Tokens().Peek()
		editor := h.MustAccessNamed("Title")
		r := editor.Bounds
		x, y := int(r.X+r.W/2), int(r.Y)
		img := h.Image()
		if got, want := img.RGBAAt(x, y), tok.Focus.Ring; got.R != want.R || got.G != want.G || got.B != want.B {
			t.Errorf("mode %v, high contrast %t: focus border = %v, want %v", options.Mode, options.HighContrast, got, want)
		}
		wantFace := tok.Surface.Inset
		if options.Mode == theme.AppearanceLight {
			wantFace = s.RGB(255, 255, 255)
		} else if options.Mode == theme.AppearanceBlack {
			wantFace = tok.Surface.Canvas
		}
		if got := img.RGBAAt(x, y+3); got.R != wantFace.R || got.G != wantFace.G || got.B != wantFace.B {
			t.Errorf("mode %v, high contrast %t: editor face = %v, want %v", options.Mode, options.HighContrast, got, wantFace)
		}
		if got := img.RGBAAt(int(r.X+2), int(r.Y+r.H/2)); got.R != wantFace.R || got.G != wantFace.G || got.B != wantFace.B {
			t.Errorf("mode %v, high contrast %t: left inner gutter mask = %v, want %v", options.Mode, options.HighContrast, got, wantFace)
		}
	}
}

func TestStaticClosuresRTLAndNonClobberingRoot(t *testing.T) {
	var state editabletext.State
	callerDraws := 0
	callerDisabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Padding(12)).Direction(ui.RightToLeft).Children(func() {
			editabletext.Text(&state, editabletext.Source{ID: "rtl/title", Value: "Project"}, editabletext.Options{
				Label:       prop.Str("Title"),
				Placeholder: prop.Str("Placeholder"),
				FontSize:    14,
				FontWeight:  s.Medium,
				Multiline:   false,
				MaxLines:    3,
				ReadOnly:    prop.False,
				OnConfirm:   func(editabletext.Change) error { return nil },
			}).Disabled(callerDisabled).Draw(func(*ui.Painter, ui.Rect) {
				callerDraws++
			})
		})
	}, testkit.WithSize(360, 140))
	h.SetLocale("zh-CN")
	if callerDraws == 0 {
		t.Fatal("caller Draw on root was clobbered")
	}
	h.MustClick("Title")
	if !state.Editing() {
		t.Fatal("RTL field failed to enter edit mode")
	}
	if _, ok := h.Find("确认文字: Title"); !ok {
		t.Fatal("zh-CN confirm label missing")
	}
	h.SetLocale("en")
	if _, ok := h.Find("Confirm text: Title"); !ok {
		t.Fatal("live locale switch to en did not update confirm label")
	}
	testkit.AssertButtonOrder(t, ui.RightToLeft, h.MustFind("Cancel editing: Title"), h.MustFind("Confirm text: Title"))
	h.Key(0, ui.KeyTab)
	if !h.Focused("Cancel editing: Title") {
		t.Fatal("RTL Tab missed Cancel")
	}
	callerDisabled.Set(true)
	h.SettleFrames(2)
	if state.Editing() {
		t.Fatal("caller-owned Disabled on root did not retire active draft")
	}
}

func TestEditableTextDisabledContract(t *testing.T) {
	var opens int
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			var state editabletext.State
			return editabletext.Text(&state, editabletext.Source{ID: "item/1", Revision: 1, Value: "Alpha"}, editabletext.Options{
				Label: prop.Str("Contract title"),
				OnConfirm: func(editabletext.Change) error {
					opens++
					return nil
				},
			})
		},
		Trigger: func(h *testkit.Harness) {
			info, ok := h.AccessNamed("Contract title")
			if !ok {
				return
			}
			h.ClickAt(testkit.AccessCenter(info))
			h.Type("Beta")
			h.Key(0, ui.KeyEnter)
		},
		Fires: func() int { return opens },
	})
}

func TestEditableTextNativeUndoSyncsDraftAndClearsError(t *testing.T) {
	f, h := setup(t)
	h.MustClick("First")
	h.Type("Changed")
	if f.state[0].Draft() != "Changed" {
		t.Fatalf("draft after typing = %q, want Changed", f.state[0].Draft())
	}
	f.reject = true
	h.Key(0, ui.KeyEnter)
	if f.state[0].Error() == "" {
		t.Fatal("expected rejection error")
	}
	h.Key(ui.Cmd, ui.KeyZ)
	if f.state[0].Draft() != "First title" || f.state[0].Error() != "" {
		t.Fatalf("native undo did not sync draft or clear error: draft=%q err=%q", f.state[0].Draft(), f.state[0].Error())
	}
}

func TestCancelClickDoesNotReopen(t *testing.T) {
	f, h := setup(t)
	h.MustClick("First")
	h.Type("Draft")
	p := h.MustFind("Cancel editing: First").Center()
	h.ClickAt(p)
	h.ClickCount(p, 2)
	if f.state[0].Editing() || len(f.changes) != 0 {
		t.Fatal("second click reopened the canceled draft")
	}
	h.ClickAt(p)
	if !f.state[0].Editing() {
		t.Fatal("fresh click did not start a new edit")
	}
}
