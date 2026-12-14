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
