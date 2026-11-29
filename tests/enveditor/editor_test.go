package enveditor_test

import (
	"errors"
	"fmt"
	"image/color"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/enveditor"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type fixture struct {
	state       enveditor.State
	values      []enveditor.Variable
	env, adopt  bool
	changes     int
	transform   func([]enveditor.Variable) []enveditor.Variable
	onChange    func([]enveditor.Variable)
	afterEditor func()
}

func setup() (*fixture, *ui.Tester) {
	f := &fixture{values: []enveditor.Variable{{ID: "a", Key: "APP", Value: "first"}, {ID: "b", Key: "REGION", Value: "west"}}, env: true, adopt: true}
	f.onChange = func(next []enveditor.Variable) {
		f.changes++
		if f.adopt {
			if f.transform != nil {
				next = f.transform(next)
			}
			f.values = next
		}
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		c.Key("editor")
		enveditor.Editor(c, &f.state, f.values, enveditor.Options{Title: "Environment variables", Environment: f.env, OnChange: f.onChange})
		if update := f.afterEditor; update != nil {
			f.afterEditor = nil
			update()
		}
	}, 680, 700)
	tt.SetLocale("en")
	return f, tt
}
func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}
func TestStableRowsFocusAndAdoption(t *testing.T) {
	f, tt := setup()
	click(t, tt, "Variable value 1")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("edited")
	if f.values[0].Value != "edited" {
		t.Fatalf("host missed edit: %+v", f.values)
	}

	click(t, tt, "Add variable")
	if len(f.values) != 3 || !tt.Focused("Variable name 3") {
		t.Fatalf("add focus: %+v", f.values)
	}

	tt.Type("APP")
	if _, ok := tt.Access("Duplicate name. Use a unique name."); !ok {
		t.Fatal("duplicate not reported")
	}
	click(t, tt, "Remove: Variable name 3")
	if !tt.Focused("Variable name 2") {
		t.Fatal("remove did not focus previous row")
	}
	click(t, tt, "Variable value 1")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if f.values[0].Value != "first" {
		t.Fatalf("unrelated changes lost undo: %+v", f.values)
	}
	f.values[1].Value = "east"
	tt.Frame()
	if !tt.Focused("Variable value 1") {
		t.Fatal("external update remounted/stole focus")
	}
	f.adopt = false
	tt.Type("rejected")
	tt.Frame()
	if f.values[0].Value != "first" {
		t.Fatal("unadopted edit changed host")
	}
	got, _ := tt.Access("Variable value 1")
	if got.Value != "first" {
		t.Fatalf("unadopted edit persisted: %+v", got)
	}
}
func TestImportCancelErrorsAndAtomicAppend(t *testing.T) {
	f, tt := setup()
	click(t, tt, "Paste .env")
	if !tt.Focused("Paste a .env file") {
		t.Fatal("paste not focused")
	}
	tt.Type("NEW=one\nBROKEN")
	click(t, tt, "Import variables")
	if len(f.values) != 2 {
		t.Fatal("partial import")
	}
	pasted, _ := tt.AccessByRole(ui.RoleTextField, "Paste a .env file")
	if pasted.Value != "NEW=one\nBROKEN" {
		t.Fatalf("failure discarded text: %+v", pasted)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("APP=collision")
	click(t, tt, "Import variables")
	if len(f.values) != 2 {
		t.Fatal("conflict appended")
	}
	click(t, tt, "Cancel")
	if len(f.values) != 2 || !tt.Focused("Paste .env") {
		t.Fatal("cancel changed data/focus")
	}
	click(t, tt, "Paste .env")
	tt.Type("NEW=\"a=b #c\\nsecond\"\nEMPTY=\n")
	click(t, tt, "Import variables")
	if len(f.values) != 4 || f.values[2].Value != "a=b #c\nsecond" || f.values[3].Key != "EMPTY" {
		t.Fatalf("wrong import: %+v", f.values)
	}
	click(t, tt, "Add variable")
	tt.Type("draft")
	id := f.values[4].ID
	click(t, tt, "Paste .env")
	tt.Type("ANOTHER=yes")
	click(t, tt, "Import variables")
	if len(f.values) != 6 || f.values[4].ID != id || f.values[4].Key != "draft" {
		t.Fatal("import overwrote draft")
	}
}
func TestOrdinaryPairsDoNotImposeEnvRules(t *testing.T) {
	f, tt := setup()
	f.env = false
	f.values[0].Key = "content-type"
	f.values[1].Key = "content-type"
	tt.Frame()
	if _, ok := tt.Access("Copy .env"); ok {
		t.Fatal("generic editor has env action")
	}
	if _, ok := tt.Access("Duplicate name. Use a unique name."); ok {
		t.Fatal("generic editor imposed env rules")
	}
	if field, ok := tt.AccessByRole(ui.RoleTextField, "Variable name 1"); !ok || field.Invalid || field.ReadOnly {
		t.Fatalf("ordinary key should remain editable: %+v", field)
	}
	f.env = true
	tt.Frame()
	checkCopyBlocked(t, tt)
	for _, label := range []string{"Variable name 1", "Variable name 2"} {
		if field, ok := tt.AccessByRole(ui.RoleTextField, label); !ok || !field.Invalid {
			t.Fatalf("environment mode did not validate %s", label)
		}
	}
}

func TestSelectionCompositionAndReorder(t *testing.T) {
	f, tt := setup()
	click(t, tt, "Variable value 1")
	tt.Key(ui.Ctrl, ui.KeyA)
	f.values = append([]enveditor.Variable{{ID: "before", Key: "BEFORE", Value: "new"}}, f.values...)
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyC)
	if tt.Clipboard() != "first" || !tt.Focused("Variable value 2") {
		t.Fatal("insert before lost selection/identity")
	}
	tt.Key(0, ui.KeyRight)
	tt.Compose("中文", 2)
	f.values[2].Value = "changed elsewhere"
	tt.Frame()
	tt.Compose("", 0)
	tt.Type("中文")
	if f.values[1].Value != "first中文" {
		t.Fatalf("composition moved to wrong row: %+v", f.values)
	}
	f.values[0], f.values[1] = f.values[1], f.values[0]
	tt.Frame()
	if !tt.Focused("Variable value 1") {
		t.Fatal("reorder lost focus")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if f.values[0].Value != "first" {
		t.Fatal("reorder lost native undo")
	}
}
func checkCopy(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	tt.SetClipboard("previous clipboard")
	click(t, tt, "Copy .env")
	if got := tt.Clipboard(); got != want || !tt.HasText("Copied") {
		t.Fatalf("copy = %q, want %q with success feedback", got, want)
	}
}

func checkCopyBlocked(t *testing.T, tt *ui.Tester) {
	t.Helper()
	b, ok := tt.AccessByRole(ui.RoleButton, "Copy .env")
	if !ok || !b.Disabled {
		t.Fatal("copy should be present and disabled")
	}
	tt.SetClipboard("previous clipboard")
	tt.ClickAt(b.Bounds.X+b.Bounds.W/2, b.Bounds.Y+b.Bounds.H/2)
	if tt.Clipboard() != "previous clipboard" {
		t.Fatalf("disabled copy wrote %q", tt.Clipboard())
	}
}

func replaceField(t *testing.T, tt *ui.Tester, label, value string) {
	t.Helper()
	click(t, tt, label)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type(value)
}

func TestCopyCurrentDataAndDraftBlocking(t *testing.T) {
	f, tt := setup()
	replaceField(t, tt, "Variable value 1", "a=b #c\nquoted \"x\"")
	const edited = "APP=\"a=b #c\\nquoted \\\"x\\\"\"\nREGION=\"west\"\n"
	checkCopy(t, tt, edited)
	click(t, tt, "Add variable")
	checkCopyBlocked(t, tt)
	replaceField(t, tt, "Variable name 3", "REGION")
	checkCopyBlocked(t, tt)
	for _, label := range []string{"Variable name 2", "Variable name 3"} {
		if field, _ := tt.AccessByRole(ui.RoleTextField, label); !field.Invalid || field.ReadOnly {
			t.Fatalf("duplicate should remain editable: %+v", field)
		}
	}
	replaceField(t, tt, "Variable name 3", "ZONE")
	checkCopy(t, tt, edited+"ZONE=\"\"\n")
	if f.changes != 4 {
		t.Fatalf("got %d host changes for a value edit, add and two names", f.changes)
	}
}

func TestCopyFollowsRejectionAndInPlaceHostChanges(t *testing.T) {
	f, tt := setup()
	f.adopt = false
	replaceField(t, tt, "Variable name 1", "3BAD")
	if field, _ := tt.AccessByRole(ui.RoleTextField, "Variable name 1"); field.Value != "APP" || field.Invalid {
		t.Fatalf("rejected rename persisted: %+v", field)
	}
	checkCopy(t, tt, "APP=\"first\"\nREGION=\"west\"\n")

	f.adopt = true
	f.transform = func(next []enveditor.Variable) []enveditor.Variable {
		copy(f.values, next)
		f.values[0].Value += "-accepted"
		return f.values
	}
	replaceField(t, tt, "Variable value 1", "new")
	checkCopy(t, tt, "APP=\"new-accepted\"\nREGION=\"west\"\n")
	f.values[0], f.values[1] = f.values[1], f.values[0]
	f.values[0].Key = "AREA"
	f.values[0].Value = "east"
	tt.Frame()
	if tt.HasText("Copied") {
		t.Fatal("previous copy feedback followed the changed source")
	}
	tt.FailClipboard(errors.New("write refused"))
	tt.SetClipboard("previous clipboard")
	click(t, tt, "Copy .env")
	if tt.Clipboard() != "previous clipboard" || !tt.HasText("Copy failed") {
		t.Fatalf("refused copy: %q, %q", tt.Clipboard(), tt.Texts())
	}
	tt.FailClipboard(nil)
	checkCopy(t, tt, "AREA=\"east\"\nAPP=\"new-accepted\"\n")
	if f.changes != 2 {
		t.Fatalf("copies or external updates emitted extra changes: %d", f.changes)
	}
}

func TestCopyAfterReturningToRetainedRoute(t *testing.T) {
	router := ui.NewRouter("/settings")
	router.Transition = ui.TransitionNone
	var state enveditor.State
	values := []enveditor.Variable{{ID: "region", Key: "REGION", Value: "west"}}
	tt := ui.NewTester(func(c *ui.Context) {
		router.View(c, func(*ui.Route) {
			enveditor.Editor(c.Key("editor"), &state, values, enveditor.Options{Environment: true})
		})
	}, 500, 300)
	tt.SetLocale("en")
	checkCopy(t, tt, "REGION=\"west\"\n")
	router.Push("/details")
	values[0].Value = "east"
	tt.Frame()
	checkCopy(t, tt, "REGION=\"east\"\n")
	router.Back()
	tt.Frame()
	checkCopy(t, tt, "REGION=\"east\"\n")
}

func TestEmptyExportReceiptEndsAtInvalidDraft(t *testing.T) {
	for _, tc := range []struct {
		feedback, clipboard string
		writeErr            error
	}{
		{feedback: "Copied", clipboard: ""},
		{feedback: "Copy failed", clipboard: "previous", writeErr: errors.New("write refused")},
	} {
		t.Run(tc.feedback, func(t *testing.T) {
			f, tt := setup()
			f.values = nil
			tt.Frame()
			tt.SetClipboard("previous")
			tt.FailClipboard(tc.writeErr)
			click(t, tt, "Copy .env")
			if !tt.HasText(tc.feedback) || tt.Clipboard() != tc.clipboard {
				t.Fatalf("empty export: %q, clipboard %q", tt.Texts(), tt.Clipboard())
			}
			click(t, tt, "Add variable")
			checkCopyBlocked(t, tt)
			if tt.HasText(tc.feedback) {
				t.Fatalf("blank row retained %q", tc.feedback)
			}
			click(t, tt, "Remove: Variable name 1")
			b, ok := tt.AccessByRole(ui.RoleButton, "Copy .env")
			if !ok || b.Disabled || b.Description != "Copy .env" || f.changes != 2 {
				t.Fatalf("back to empty: button %+v, host changes %d", b, f.changes)
			}
		})
	}
}

func TestInvalidIdentityAndReadOnly(t *testing.T) {
	f, tt := setup()
	f.values[1].ID = f.values[0].ID
	tt.Frame()
	if _, ok := tt.Access("Variable name 1"); ok {
		t.Fatal("ambiguous editor mounted")
	}
	if b, _ := tt.Access("Add variable"); !b.Disabled {
		t.Fatal("ambiguous add enabled")
	}
	checkCopyBlocked(t, tt)
	var state enveditor.State
	values := []enveditor.Variable{{ID: "a", Key: "A", Value: "unchanged"}}
	disabled := false
	ro := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Disabled(disabled).Children(func() {
			enveditor.Editor(c, &state, values, enveditor.Options{Environment: true})
		})
	}, 500, 300)
	ro.SetLocale("en")
	if field, _ := ro.AccessByRole(ui.RoleTextField, "Variable value 1"); !field.ReadOnly || field.Password {
		t.Fatal("nil callback must retain plaintext read-only editor")
	}
	checkCopy(t, ro, "A=\"unchanged\"\n")
	disabled = true
	ro.Frame()
	checkCopyBlocked(t, ro)
}

func TestEditorIsQuietAtRestAndHidden(t *testing.T) {
	var state enveditor.State
	builds := 0
	hidden := false
	values := []enveditor.Variable{{ID: "a", Key: "A", Value: "value"}}
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Hidden(hidden).Children(func() {
			enveditor.Editor(c, &state, values, enveditor.Options{Environment: true, OnChange: func(next []enveditor.Variable) { values = next }})
		})
	}, 500, 400)
	tt.Advance(1000000000)
	before := builds
	tt.Advance(1000000000)
	if builds != before || tt.FramePending() {
		t.Fatal("idle editor rebuilds")
	}
	hidden = true
	tt.Frame()
	before = builds
	tt.Advance(1000000000)
	if builds != before || tt.FramePending() {
		t.Fatal("hidden editor rebuilds")
	}
}

func TestImportRequiresHostAdoptionAndCanRetry(t *testing.T) {
	f, tt := setup()
	f.adopt = false
	click(t, tt, "Paste .env")
	tt.Type("NEW=value\nEMPTY=")
	click(t, tt, "Import variables")
	tt.Frame()
	pasted, open := tt.AccessByRole(ui.RoleTextField, "Paste a .env file")
	if !open || pasted.Value != "NEW=value\nEMPTY=" || !pasted.Focused || len(f.values) != 2 || f.changes != 1 {
		t.Fatalf("rejection lost draft or changed source: field=%+v open=%v values=%+v changes=%d", pasted, open, f.values, f.changes)
	}
	if _, ok := tt.Access("Import was not accepted. Your pasted text is unchanged."); !ok {
		t.Fatal("non-adoption not explained")
	}
	f.adopt = true
	click(t, tt, "Import variables")
	if len(f.values) != 4 || f.values[2].Key != "NEW" || f.values[3].Key != "EMPTY" || f.changes != 2 {
		t.Fatalf("retry duplicated or lost data: %+v", f.values)
	}
	if _, open := tt.AccessByRole(ui.RoleTextField, "Paste a .env file"); open || !tt.Focused("Paste .env") {
		t.Fatal("adopted import did not close and return focus")
	}
	click(t, tt, "Paste .env")
	pasted, _ = tt.AccessByRole(ui.RoleTextField, "Paste a .env file")
	if pasted.Value != "" {
		t.Fatal("accepted text not cleared")
	}
}

func TestEscapeDuringCompositionPreservesPasteDraft(t *testing.T) {
	f, tt := setup()
	click(t, tt, "Paste .env")
	tt.Type("NEW=value")
	tt.Compose("中文", 2)
	tt.Key(0, ui.KeyEscape)
	pasted, open := tt.AccessByRole(ui.RoleTextField, "Paste a .env file")
	if !open || pasted.Value != "NEW=value" || !pasted.Focused || f.changes != 0 {
		t.Fatalf("IME Escape canceled paste: %+v open=%v", pasted, open)
	}
	tt.Compose("", 0)
	tt.Key(0, ui.KeyEscape)
	if _, open := tt.AccessByRole(ui.RoleTextField, "Paste a .env file"); open || !tt.Focused("Paste .env") || len(f.values) != 2 {
		t.Fatal("ordinary Escape did not cancel without changing rows")
	}
}

func TestValueErrorBelongsToValueEditor(t *testing.T) {
	f, tt := setup()
	f.values[0].Value = "bad\x00"
	tt.Frame()
	key, _ := tt.AccessByRole(ui.RoleTextField, "Variable name 1")
	value, _ := tt.AccessByRole(ui.RoleTextField, "Variable value 1")
	if key.Invalid || key.Description != "" || !value.Invalid || value.Description != "Unsupported control character or invalid text." {
		t.Fatalf("wrong error owner: key=%+v value=%+v", key, value)
	}
	f.values[0].Value = "fixed"
	f.values[0].Key = "3BAD"
	tt.Frame()
	key, _ = tt.AccessByRole(ui.RoleTextField, "Variable name 1")
	value, _ = tt.AccessByRole(ui.RoleTextField, "Variable value 1")
	if !key.Invalid || key.Description == "" || value.Invalid || value.Description != "" {
		t.Fatalf("error did not move/clear: key=%+v value=%+v", key, value)
	}
}

func TestDeleteLastDoesNotConfuseHostIDWithAdd(t *testing.T) {
	f, tt := setup()
	f.values = f.values[:1]
	// The host removes the requested row and inserts a different row.
	f.transform = func(next []enveditor.Variable) []enveditor.Variable {
		return append(next, enveditor.Variable{ID: "@add", Key: "NEW"})
	}
	tt.Frame()
	click(t, tt, "Remove: Variable name 1")
	if len(f.values) != 1 || f.values[0].ID != "@add" || !tt.Focused("Add variable") {
		t.Fatal("deleting last row did not focus Add variable")
	}
}

func TestRejectedRemovalKeepsActionFocus(t *testing.T) {
	f, tt := setup()
	f.adopt = false
	click(t, tt, "Remove: Variable name 2")
	if len(f.values) != 2 || !tt.Focused("Remove: Variable name 2") {
		t.Fatal("a rejected removal moved focus away from its action")
	}
}

func windowHandleCount(t *testing.T, c *ui.Context) int {
	t.Helper()
	rt := reflect.ValueOf(c).Elem().FieldByName("rt")
	if rt.Kind() != reflect.Pointer || rt.IsNil() || rt.Elem().Kind() != reflect.Struct {
		t.Fatal("window runtime is unavailable for handle accounting")
	}
	refs := rt.Elem().FieldByName("refs")
	if refs.Kind() != reflect.Slice {
		t.Fatal("window handle registry is unavailable for handle accounting")
	}
	return refs.Len()
}

func TestRowTurnoverKeepsWindowHandlesBounded(t *testing.T) {
	var state enveditor.State
	var rows []enveditor.Variable
	setRow := func(id string) { rows = []enveditor.Variable{{ID: id, Key: id, Value: "value"}} }
	setRow("Initial row")
	var registered int
	tt := ui.NewTester(func(c *ui.Context) {
		enveditor.Editor(c, &state, rows, enveditor.Options{})
		registered = windowHandleCount(t, c)
	}, 640, 480)
	tt.SetLocale("en")
	want := registered
	for i := range 10 {
		id := fmt.Sprintf("Replacement %d", i)
		setRow(id)
		tt.Frame()
		field, ok := tt.AccessByRole(ui.RoleTextField, "Variable name 1")
		if !ok || field.Value != id {
			t.Fatalf("replacement %q did not render", id)
		}
		if registered != want {
			t.Fatalf("replacement %d registered %d handles, want %d", i, registered, want)
		}
	}
}

func TestEnvEditorValidationUsesSemanticDangerTokens(t *testing.T) {
	appearances := []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	}
	for _, ao := range appearances {
		name := string(ao.Mode)
		if ao.HighContrast {
			name += "-hc"
		}
		t.Run(name, func(t *testing.T) {
			app := theme.NewAppearance(ao)
			tok := theme.TokensForAppearance(app)
			var state enveditor.State
			values := []enveditor.Variable{{ID: "a", Key: "APP", Value: "bad\x00"}}
			refVal := "bad"
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				ui.Column(c).Fill().Padding(16).Gap(12).Background(tok.Surface.Canvas).Children(func() {
					c.Key("ref-input")
					input.Input(c, &refVal, input.Options{Label: "Reference invalid", Invalid: true})
					c.Key("env")
					enveditor.Editor(c, &state, values, enveditor.Options{
						Title:       "Environment variables",
						Environment: true,
						OnChange:    func(next []enveditor.Variable) { values = next },
					})
				})
			}, 640, 560)
			tt.SetLocale("en")

			refBox, ok := tt.AccessByRole(ui.RoleTextField, "Reference invalid")
			if !ok {
				t.Fatal("missing reference invalid input")
			}
			valBox, ok := tt.AccessByRole(ui.RoleTextField, "Variable value 1")
			if !ok {
				t.Fatal("missing env value editor")
			}
			img := tt.Image()
			// input.Input returns its inner TextInputBase inside a 1-DIP bordered frame.
			refBorder := img.RGBAAt(int(refBox.Bounds.X+refBox.Bounds.W/2), int(refBox.Bounds.Y)-1)
			valBorder := img.RGBAAt(int(valBox.Bounds.X+valBox.Bounds.W/2), int(valBox.Bounds.Y))
			wantMark := color.RGBA{R: tok.Status.Danger.Mark.R, G: tok.Status.Danger.Mark.G, B: tok.Status.Danger.Mark.B, A: tok.Status.Danger.Mark.A}
			if valBorder != refBorder || valBorder != wantMark {
				t.Fatalf("invalid value border = %v, reference input = %v, want Status.Danger.Mark %v", valBorder, refBorder, wantMark)
			}

			// Verify alert message text uses semantic Status.Danger.Text.
			checkDangerText := func(label string, bounds ui.Rect) {
				t.Helper()
				frame := tt.Image()
				wantText := tok.Status.Danger.Text
				bestDist := 1 << 30
				for y := int(bounds.Y); y < int(bounds.Y+bounds.H); y++ {
					for x := int(bounds.X); x < int(bounds.X+bounds.W); x++ {
						p := frame.RGBAAt(x, y)
						dr := int(p.R) - int(wantText.R)
						dg := int(p.G) - int(wantText.G)
						db := int(p.B) - int(wantText.B)
						if d := dr*dr + dg*dg + db*db; d < bestDist {
							bestDist = d
						}
					}
				}
				if bestDist > 120 {
					t.Errorf("%s did not render with Status.Danger.Text %v (min RGB^2 dist=%d)", label, wantText, bestDist)
				}
			}

			alert, ok := tt.Find("Unsupported control character or invalid text.")
			if !ok {
				t.Fatal("missing row problem alert")
			}
			checkDangerText("row problem alert", alert)

			// Trigger import error text and verify it also uses Status.Danger.Text.
			click(t, tt, "Paste .env")
			tt.Type("BROKEN")
			click(t, tt, "Import variables")
			errNode, ok := tt.AccessByRole(ui.RoleAlert, "")
			if !ok {
				t.Fatal("missing import error alert")
			}
			checkDangerText("import error alert", errNode.Bounds)

			// Trigger duplicate ID banner and verify semantic danger text.
			click(t, tt, "Cancel")
			values = []enveditor.Variable{{ID: "dup", Key: "A", Value: "1"}, {ID: "dup", Key: "B", Value: "2"}}
			tt.Frame()
			idErr, ok := tt.AccessByRole(ui.RoleAlert, "")
			if !ok {
				t.Fatal("missing duplicate ID alert")
			}
			checkDangerText("duplicate ID alert", idErr.Bounds)
		})
	}
}

func TestEditorUnmountReusesWindowHandles(t *testing.T) {
	var state *enveditor.State
	rows := []enveditor.Variable{{ID: "entry", Key: "ENTRY"}}
	registered := 0
	tt := ui.NewTester(func(c *ui.Context) {
		if state != nil {
			enveditor.Editor(c, state, rows, enveditor.Options{Environment: true, OnChange: func([]enveditor.Variable) {}})
		}
		registered = windowHandleCount(t, c)
	}, 640, 480)
	tt.SetLocale("en")
	mount := func() {
		state = new(enveditor.State)
		tt.Frame()
		click(t, tt, "Paste .env")
		tt.Type("NEW=value")
	}
	mount()
	warm := registered
	for range 4 {
		previous := state
		state = nil
		tt.Frame()
		mount()
		if registered != warm {
			t.Fatalf("fresh mount registered %d window handles, want %d", registered, warm)
		}
		state = previous
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleTextField, "Paste a .env file"); ok {
			t.Fatal("remounted owner retained a retired paste draft")
		}
	}
}

func TestAddedBlankRowDefersValidationUntilBlurOrCopyAttempt(t *testing.T) {
	_, tt := setup()

	// Initially valid: no blocked hint and Copy .env enabled.
	if tt.HasText("Fix 1 item to copy") {
		t.Fatal("valid editor showed copy blocked hint")
	}

	// Clicking Add variable creates a blank row focused on its key without immediate red error.
	click(t, tt, "Add variable")
	key3, ok := tt.AccessByRole(ui.RoleTextField, "Variable name 3")
	if !ok || !key3.Focused || key3.Invalid {
		t.Fatalf("newly added blank row should be focused and not yet invalid: %+v", key3)
	}
	if _, hasAlert := tt.AccessByRole(ui.RoleAlert, ""); hasAlert {
		t.Fatal("newly added blank row showed inline error alert before blur")
	}
	if !tt.HasText("Fix 1 item to copy") {
		t.Fatalf("disabled copy button did not explain remaining fix count: %v", tt.Texts())
	}
	copyBtn, ok := tt.AccessByRole(ui.RoleButton, "Copy .env")
	if !ok || !copyBtn.Disabled {
		t.Fatalf("Copy .env should be disabled while blank row exists: %+v", copyBtn)
	}

	// First blur (Tab away from empty key) reveals validation error.
	tt.Key(0, ui.KeyTab)
	key3, _ = tt.AccessByRole(ui.RoleTextField, "Variable name 3")
	if !key3.Invalid {
		t.Fatal("blank row did not validate after first blur")
	}
	if _, hasAlert := tt.AccessByRole(ui.RoleAlert, ""); !hasAlert {
		t.Fatal("expected inline error alert after blurring empty key")
	}

	// Add a second blank row: row 4 is untouched, hint reports 2 items to fix.
	click(t, tt, "Add variable")
	key4, ok := tt.AccessByRole(ui.RoleTextField, "Variable name 4")
	if !ok || !key4.Focused || key4.Invalid {
		t.Fatalf("second newly added blank row should defer validation: %+v", key4)
	}
	if !tt.HasText("Fix 2 items to copy") {
		t.Fatalf("expected 2-item copy blocked hint, got texts=%v", tt.Texts())
	}

	// Right-clicking disabled Copy .env must not trigger deferred validation or copy.
	copyBtn4, ok := tt.AccessByRole(ui.RoleButton, "Copy .env")
	if !ok || !copyBtn4.Disabled {
		t.Fatalf("Copy .env should stay disabled: %+v", copyBtn4)
	}
	tt.SetClipboard("previous clipboard")
	tt.RightClickAt(copyBtn4.Bounds.X+copyBtn4.Bounds.W/2, copyBtn4.Bounds.Y+copyBtn4.Bounds.H/2)
	key4, _ = tt.AccessByRole(ui.RoleTextField, "Variable name 4")
	if !key4.Focused || key4.Invalid || tt.Clipboard() != "previous clipboard" {
		t.Fatalf("secondary click on disabled Copy .env should not reveal or copy: field=%+v clip=%q", key4, tt.Clipboard())
	}

	// Primary-clicking disabled Copy .env keeps focus in row 4 (no blur) while
	// revealing deferred validation via ObserveInput without writing clipboard.
	tt.ClickAt(copyBtn4.Bounds.X+copyBtn4.Bounds.W/2, copyBtn4.Bounds.Y+copyBtn4.Bounds.H/2)
	key4, _ = tt.AccessByRole(ui.RoleTextField, "Variable name 4")
	if !key4.Focused || !key4.Invalid {
		t.Fatalf("primary click on disabled Copy .env did not reveal via ObserveInput while preserving focus: %+v", key4)
	}
	if tt.Clipboard() != "previous clipboard" {
		t.Fatalf("disabled Copy .env wrote clipboard: %q", tt.Clipboard())
	}

	// Localized Chinese hint works too.
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("待修正 2 项后可复制") {
		t.Fatalf("missing Chinese copy blocked hint: %v", tt.Texts())
	}
	tt.SetLocale("en")
	tt.Frame()

	// Fixing both blank rows clears the blocked hint and enables Copy .env.
	replaceField(t, tt, "Variable name 3", "THIRD")
	replaceField(t, tt, "Variable name 4", "FOURTH")
	if tt.HasText("Fix 1 item to copy") || tt.HasText("Fix 2 items to copy") {
		t.Fatal("copy blocked hint remained after fixing all rows")
	}
	checkCopy(t, tt, "APP=\"first\"\nREGION=\"west\"\nTHIRD=\"\"\nFOURTH=\"\"\n")
}
