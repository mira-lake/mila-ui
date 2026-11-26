package enveditor_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/enveditor"
)

func TestPasteEscapeAtCompositionChange(t *testing.T) {
	for _, tc := range []struct {
		name, preedit string
		mods          ui.Modifiers
		wantOpen      bool
	}{
		// Ctrl passes Escape through the input method to the paste editor.
		{"start", "ni", ui.Ctrl, true},
		{"end", "", 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state enveditor.State
			var tt *ui.Tester
			dispatch := false
			builds, keys := 0, 0
			escape := func() {
				keys++
				tt.Key(tc.mods, ui.KeyEscape)
			}
			tt = ui.NewTester(func(c *ui.Context) {
				builds++
				enveditor.Editor(c, &state, nil, enveditor.Options{
					Environment: true,
					OnChange:    func([]enveditor.Variable) { t.Error("Escape changed the host variables") },
				})
				if dispatch {
					dispatch = false
					frame := builds
					c.WriteClipboardThen("", func(error) { tt.Compose(tc.preedit, len(tc.preedit)) })
					c.WriteClipboardThen("", func(error) {
						if builds != frame {
							t.Fatal("unexpected build between composition and Escape")
						}
						escape()
					})
				}
			}, 640, 480)
			tt.SetLocale("en")
			click(t, tt, "Paste .env")
			tt.Type("NEW=value")
			if tc.preedit == "" {
				tt.Compose("ni", 2)
			}
			if _, live := any(ui.TextKey{}).(interface{ Composing() bool }); live {
				dispatch = true
				tt.Frame()
			} else {
				tt.Compose(tc.preedit, len(tc.preedit))
				escape()
			}
			field, open := tt.AccessByRole(ui.RoleTextField, "Paste a .env file")
			if keys != 1 || open != tc.wantOpen {
				t.Fatalf("Escape: keys=%d open=%v, want 1 and %v", keys, open, tc.wantOpen)
			}
			if open && (!field.Focused || field.Value != "NEW=value") {
				t.Errorf("Escape during composition lost the focused draft: %+v", field)
			}
			if !open && !tt.Focused("Paste .env") {
				t.Error("cancel did not return focus to Paste .env")
			}
		})
	}
}

func TestPasteIntoOrdinaryValueIsOneEdit(t *testing.T) {
	f, tt := setup()
	f.env = false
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
	f, tt := setup()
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
	f, tt := setup()
	click(t, tt, "Paste .env")
	tt.SetClipboard("EXTRA=示例")
	tt.Key(ui.Ctrl, ui.KeyV)
	f.values[1].ID = f.values[0].ID
	tt.Frame()
	if b, ok := tt.Access("Import variables"); ok && !b.Disabled {
		click(t, tt, "Import variables")
	}
	if f.changes != 0 || len(f.values) != 2 {
		t.Fatalf("invalid identities submitted a proposal: %+v", f.values)
	}
	f.values[1].ID = "b"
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
	f, tt := setup()
	click(t, tt, "Paste .env")
	tt.SetClipboard("# 注释\r\n")
	tt.Command("paste")
	click(t, tt, "Import variables")
	draft, ok := tt.AccessByRole(ui.RoleTextField, "Paste a .env file")
	if !ok || !draft.Focused || !draft.Invalid || draft.Value != "# 注释\n" || f.changes != 0 {
		t.Fatalf("empty import did not retain the draft and return focus: %+v, %d changes", draft, f.changes)
	}
}
