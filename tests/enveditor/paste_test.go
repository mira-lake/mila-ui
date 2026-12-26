package enveditor_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/enveditor"
)

func TestPastePreeditEscape(t *testing.T) {
	var state enveditor.State
	var tt *ui.Tester

	var mark bool
	tt = testkit.New(t, func() {
		enveditor.Editor(&state, []enveditor.Variable(nil), enveditor.Options{Environment: true, OnChange: func([]enveditor.Variable) { t.Fatal("Escape changed the host variables") }}).ObserveInput(func(ev ui.InputEvent) {
			if mark && ev.Kind == ui.InputKeyDown {
				mark = false
				tt.Compose("ni", 2)
			}
		})
	}, testkit.WithSize(640, 480)).Tester
	tt.SetLocale("en")
	click(t, tt, "Paste .env")
	tt.Type("NEW=")
	mark = true
	tt.Key(0, ui.KeyEscape)
	tt.Type("你")
	tt.Frame()
	field, open := tt.AccessByRole(ui.RoleTextField, "Paste a .env file")
	if mark || !open || !field.Focused || field.Value != "NEW=你" {
		t.Fatalf("candidate Escape lost the draft: %+v", field)
	}
	tt.Key(ui.Ctrl, ui.KeyEscape)
	field, open = tt.AccessByRole(ui.RoleTextField, "Paste a .env file")
	if !open || !field.Focused || field.Value != "NEW=你" {
		t.Fatalf("modified Escape lost the draft: %+v", field)
	}
	tt.Compose("x", 1)
	tt.Compose("", 0)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Paste a .env file"); ok || !tt.Focused("Paste .env") {
		t.Fatal("ordinary Escape did not close and restore focus")
	}
}

func TestPasteIntoOrdinaryValueIsOneEdit(t *testing.T) {
	f, tt := setup(t)
	f.env = false
	f.publish()
	tt.Frame()
	click(t, tt, "Variable value 1")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.SetClipboard("A=中文\r\nB=🙂")
	tt.Key(ui.Ctrl, ui.KeyV)
	if len(f.values) != 2 || f.values[0].Value != "A=中文\nB=🙂" || f.changes != 1 || !tt.Focused("Variable value 1") {
		t.Fatalf("ordinary paste changed rows, focus, or edit count: %+v, %d changes", f.values, f.changes)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if f.values[0].Value != "first" || f.changes != 2 {
		t.Fatalf("one undo did not restore the pre-paste value: %+v, %d changes", f.values, f.changes)
	}
}

func TestReorderedImportProposalKeepsDraft(t *testing.T) {
	f, tt := setup(t)
	f.transform = func(next []enveditor.Variable) []enveditor.Variable {
		next[2], next[3] = next[3], next[2]
		return next
	}
	click(t, tt, "Paste .env")
	tt.SetClipboard("FIRST=甲\r\nSECOND=乙")
	tt.Key(ui.Ctrl, ui.KeyV)
	if f.changes != 0 {
		t.Fatal("clipboard paste submitted before confirmation")
	}
	click(t, tt, "Import variables")
	field, ok := tt.AccessByRole(ui.RoleTextField, "Paste a .env file")
	if !ok || field.Value != "FIRST=甲\nSECOND=乙" || !field.Focused ||
		len(f.values) != 4 || f.values[2].Key != "SECOND" || f.changes != 1 {
		t.Fatalf("transformed adoption lost draft or focus: %+v, %+v", field, f.values)
	}
	click(t, tt, "Import variables")
	if f.changes != 1 || !tt.Focused("Paste a .env file") {
		t.Fatal("retry did not reject names already present in the transformed host list")
	}
}

func TestInvalidHostIDsSuspendPendingPaste(t *testing.T) {
	f, tt := setup(t)
	click(t, tt, "Paste .env")
	tt.SetClipboard("EXTRA=示例")
	tt.Key(ui.Ctrl, ui.KeyV)
	f.values[1].ID = f.values[0].ID
	f.publish()
	tt.Frame()
	if b, ok := tt.AccessNamed("Import variables"); ok && !b.Disabled {
		click(t, tt, "Import variables")
	}
	if f.changes != 0 || len(f.values) != 2 {
		t.Fatalf("invalid identities submitted a proposal: %+v", f.values)
	}
	f.values[1].ID = "b"
	f.publish()
	tt.Frame()
	field, ok := tt.AccessByRole(ui.RoleTextField, "Paste a .env file")
	if !ok || field.Value != "EXTRA=示例" {
		t.Fatalf("invalid identities discarded the draft: %+v", field)
	}
	click(t, tt, "Import variables")
	if f.changes != 1 || len(f.values) != 3 || f.values[2].Value != "示例" || !tt.Focused("Paste .env") {
		t.Fatalf("restored draft did not import exactly once: %+v", f.values)
	}
}

func TestCommentsOnlyImportReturnsToDraft(t *testing.T) {
	f, tt := setup(t)
	click(t, tt, "Paste .env")
	tt.SetClipboard("# 注释\r\n")
	tt.Command("paste")
	click(t, tt, "Import variables")
	draft, ok := tt.AccessByRole(ui.RoleTextField, "Paste a .env file")
	if !ok || !draft.Focused || !draft.Invalid || draft.Value != "# 注释\n" || f.changes != 0 {
		t.Fatalf("empty import did not retain the draft and return focus: %+v, %d changes", draft, f.changes)
	}
}

func TestBatchImportPreservesExistingIDsAndOrder(t *testing.T) {
	f, tt := setup(t)
	f.values[0].ID, f.values[1].ID = "variable-1", "variable-37"
	original := append([]enveditor.Variable(nil), f.values...)
	var proposed []enveditor.Variable
	f.onChange = func(next []enveditor.Variable) { f.changes++; proposed = next }
	f.publish()
	tt.Frame()
	click(t, tt, "Paste .env")
	var draft strings.Builder
	const count = 128
	for i := range count {
		fmt.Fprintf(&draft, "ENTRY_%d=%d\n", i, i)
	}
	tt.Type(draft.String())
	click(t, tt, "Import variables")
	if len(proposed) != len(original)+count || f.changes != 1 {
		t.Fatalf("got %d rows and %d proposals", len(proposed), f.changes)
	}
	ids := make(map[string]bool, len(proposed))
	for i, row := range proposed {
		if row.ID == "" || ids[row.ID] {
			t.Fatalf("ambiguous ID %q at row %d", row.ID, i)
		}
		ids[row.ID] = true
		if i < len(original) {
			if row != original[i] {
				t.Fatalf("existing row %d became %+v", i, row)
			}
		} else if index := i - len(original); row.Key != fmt.Sprintf("ENTRY_%d", index) || row.Value != fmt.Sprint(index) {
			t.Fatalf("appended row %d: %+v", i, row)
		}
	}
}

func TestImportPreservesLeadingHashValue(t *testing.T) {
	f, tt := setup(t)
	click(t, tt, "Paste .env")
	tt.Type("COLOR=#ff0088\nCOMMENT= # ignored\nINLINE=a#b # trailing")
	click(t, tt, "Import variables")
	if f.changes != 1 || len(f.values) != 5 {
		t.Fatalf("expected 5 rows after import, got %+v (%d changes)", f.values, f.changes)
	}
	if f.values[2].Key != "COLOR" || f.values[2].Value != "#ff0088" {
		t.Fatalf("leading hash value corrupted: %+v", f.values[2])
	}
	if f.values[3].Key != "COMMENT" || f.values[3].Value != "" {
		t.Fatalf("space-preceded comment not stripped: %+v", f.values[3])
	}
	if f.values[4].Key != "INLINE" || f.values[4].Value != "a#b" {
		t.Fatalf("inline hash/comment parsed incorrectly: %+v", f.values[4])
	}
}

func TestImportDiagnosticClearsOnUndoRedo(t *testing.T) {
	f, tt := setup(t)
	click(t, tt, "Paste .env")
	tt.Type("KEY=good")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("bad")
	click(t, tt, "Import variables")

	draft, ok := tt.AccessByRole(ui.RoleTextField, "Paste a .env file")
	if !ok || !draft.Invalid || f.changes != 0 {
		t.Fatalf("expected invalid paste draft after parse failure: %+v, changes=%d", draft, f.changes)
	}
	if _, hasAlert := tt.AccessByRole(ui.RoleAlert, ""); !hasAlert {
		t.Fatal("missing import error alert")
	}

	// Undo restores valid draft text and must clear the stale diagnostic.
	tt.Key(ui.Ctrl, ui.KeyZ)
	tt.Frame()
	draft, ok = tt.AccessByRole(ui.RoleTextField, "Paste a .env file")
	if !ok || draft.Value != "KEY=good" || draft.Invalid || f.changes != 0 {
		t.Fatalf("undo did not clear import error: %+v, changes=%d", draft, f.changes)
	}
	if _, hasAlert := tt.AccessByRole(ui.RoleAlert, ""); hasAlert {
		t.Fatal("stale import error alert remained after undo")
	}

	// Redo restores "bad" without resurrecting stale error until re-submitted.
	tt.Key(ui.Ctrl, ui.KeyY)
	tt.Frame()
	draft, ok = tt.AccessByRole(ui.RoleTextField, "Paste a .env file")
	if !ok || draft.Value != "bad" || draft.Invalid || f.changes != 0 {
		t.Fatalf("redo state mismatch: %+v, changes=%d", draft, f.changes)
	}
}

func TestImportConflictClearsWhenHostRemovesConflictingKey(t *testing.T) {
	f, tt := setup(t)
	click(t, tt, "Paste .env")
	tt.Type("APP=new")
	click(t, tt, "Import variables")

	draft, ok := tt.AccessByRole(ui.RoleTextField, "Paste a .env file")
	if !ok || !draft.Invalid || f.changes != 0 {
		t.Fatalf("expected conflict error: %+v, changes=%d", draft, f.changes)
	}
	if !tt.HasText("Assignment 1 · APP: Name already exists. Nothing was imported.") {
		t.Fatalf("missing conflict message: %v", tt.Texts())
	}

	// Unrelated host value change must keep the conflict diagnostic intact.
	f.values[1].Value = "east"
	f.publish()
	tt.Frame()
	draft, _ = tt.AccessByRole(ui.RoleTextField, "Paste a .env file")
	if !draft.Invalid || !tt.HasText("Assignment 1 · APP: Name already exists. Nothing was imported.") {
		t.Fatalf("unrelated host update cleared conflict error: %+v, texts=%v", draft, tt.Texts())
	}

	// Renaming the conflicting host key must clear the stale conflict diagnostic.
	f.values[0].Key = "APP2"
	f.publish()
	tt.Frame()
	draft, _ = tt.AccessByRole(ui.RoleTextField, "Paste a .env file")
	if draft.Invalid || draft.Value != "APP=new" || f.changes != 0 {
		t.Fatalf("renaming conflicting key did not clear diagnostic: %+v, changes=%d", draft, f.changes)
	}
	if _, hasAlert := tt.AccessByRole(ui.RoleAlert, ""); hasAlert {
		t.Fatal("stale conflict alert remained after host renamed key")
	}

	// Re-submitting now succeeds cleanly with a single host commit.
	click(t, tt, "Import variables")
	if f.changes != 1 || len(f.values) != 3 || f.values[2].Key != "APP" || f.values[2].Value != "new" {
		t.Fatalf("import after conflict resolution failed: %+v (%d changes)", f.values, f.changes)
	}
}

func TestImportDiagnosticTranslatesOnLocaleSwitch(t *testing.T) {
	f, tt := setup(t)
	click(t, tt, "Paste .env")
	tt.Type("APP=new")
	click(t, tt, "Import variables")

	if !tt.Focused("Paste a .env file") || !tt.HasText("Assignment 1 · APP: Name already exists. Nothing was imported.") {
		t.Fatalf("initial English conflict error missing or unfocused: %v", tt.Texts())
	}

	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.Focused("粘贴 .env 文件") {
		t.Fatal("locale switch lost focus on paste input")
	}
	if !tt.HasText("赋值 1 · APP: 已有同名变量，未导入任何内容。") {
		t.Fatalf("conflict error did not translate to zh-Hans: %v", tt.Texts())
	}
	if tt.HasText("Assignment 1 · APP: Name already exists. Nothing was imported.") {
		t.Fatal("English conflict error remained after switching to zh-Hans")
	}

	tt.SetLocale("en")
	tt.Frame()
	if !tt.Focused("Paste a .env file") || !tt.HasText("Assignment 1 · APP: Name already exists. Nothing was imported.") || f.changes != 0 {
		t.Fatalf("switching back to English failed: texts=%v changes=%d", tt.Texts(), f.changes)
	}
}

func TestImportDiagnosticSurvivesTemporaryDisable(t *testing.T) {
	var state enveditor.State
	rows := []enveditor.Variable{{ID: "a", Key: "APP", Value: "1"}}
	source := ui.NewSignalFunc(rows, nil)
	disabled := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Disabled(disabled).Children(func() {
			enveditor.Editor(&state, source, enveditor.Options{
				Environment: true,
				OnChange:    func(next []enveditor.Variable) { rows = next; source.Set(next) },
			})
		})
	}, testkit.WithSize(640, 480)).Tester
	tt.SetLocale("en")
	click(t, tt, "Paste .env")
	tt.Type("APP=dup")
	click(t, tt, "Import variables")
	if !tt.HasText("Assignment 1 · APP: Name already exists. Nothing was imported.") {
		t.Fatal("missing initial conflict error")
	}
	disabled.Set(true)
	tt.Frame()
	tt.Frame()
	disabled.Set(false)
	tt.Frame()
	tt.Frame()
	draft, ok := tt.AccessByRole(ui.RoleTextField, "Paste a .env file")
	if !ok || !draft.Invalid || draft.Value != "APP=dup" {
		t.Fatalf("diagnostic lost after temporary disable: %+v", draft)
	}
	if !tt.HasText("Assignment 1 · APP: Name already exists. Nothing was imported.") {
		t.Fatalf("conflict error text lost after temporary disable: %v", tt.Texts())
	}
}
