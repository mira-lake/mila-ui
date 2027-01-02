package enveditor_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/enveditor"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestOnChangeHostFocusPreserved(t *testing.T) {
	paths := []string{"add-row", "import-adopted", "import-rejected"}
	modes := []string{
		"external-dest",
		"modal-dialog",
		"embedded-in-dialog-sibling",
		"no-redirect-main",
		"no-redirect-in-dialog",
	}

	for _, mode := range modes {
		for _, path := range paths {
			t.Run(mode+"/"+path, func(t *testing.T) {
				var st enveditor.State
				rows := ui.NewSignalFunc([]enveditor.Variable{
					{ID: "a", Key: "APP", Value: "first"},
					{ID: "b", Key: "REGION", Value: "west"},
				}, nil)
				dialogOpen := ui.NewSignal(mode == "embedded-in-dialog-sibling" || mode == "no-redirect-in-dialog")
				var dest, dialogBtn, siblingBtn ui.Element
				var ctx *ui.Context

				mountEditor := func() {
					enveditor.Editor(&st, rows, enveditor.Options{
						Title:       prop.Str("Environment variables"),
						Environment: true,
						OnChange: func(next []enveditor.Variable) {
							if path != "import-rejected" {
								rows.Set(next)
							}
							switch mode {
							case "external-dest":
								dest.Focus()
							case "modal-dialog":
								dialogOpen.Set(true)
								ui.Flush()
								if dialogBtn.Valid() {
									dialogBtn.Focus()
								}
							case "embedded-in-dialog-sibling":
								siblingBtn.Focus()
							}
						},
					})
				}

				tt := testkit.New(t, func() {
					ctx = ui.Current()
					ui.Column().Style(s.Size(s.Fill), s.Gap(8)).Children(func() {
						dest = ui.Button("ExternalDest")
						if mode == "embedded-in-dialog-sibling" || mode == "no-redirect-in-dialog" {
							ui.DialogBase(dialogOpen, func(_, _ ui.Element) {
								ui.Column().Style(s.Width(600), s.Gap(8)).Children(func() {
									siblingBtn = ui.Button("DialogSibling")
									mountEditor()
								})
							})
						} else {
							mountEditor()
							ui.DialogBase(dialogOpen, func(_, _ ui.Element) {
								dialogBtn = ui.Button("DialogConfirm")
							})
						}
					})
				}, testkit.WithSize(720, 720)).Tester
				tt.SetLocale("en")
				tt.Frame()

				switch path {
				case "add-row":
					click(t, tt, "Add variable")
				case "import-adopted", "import-rejected":
					click(t, tt, "Paste .env")
					tt.Type("EXTRA=1")
					click(t, tt, "Import variables")
				}
				tt.Frame()

				switch mode {
				case "external-dest":
					if !dest.Focused() {
						t.Fatalf("emit stole focus from ExternalDest during %s", path)
					}
				case "modal-dialog":
					if !dialogBtn.Valid() || !dialogBtn.Focused() || !ctx.FocusInOverlay() {
						t.Fatalf("emit stole focus from modal dialog during %s: btnFocused=%v inOverlay=%v",
							path, dialogBtn.Valid() && dialogBtn.Focused(), ctx.FocusInOverlay())
					}
					dialogOpen.Set(false)
					tt.Frame()
				case "embedded-in-dialog-sibling":
					if !siblingBtn.Focused() {
						t.Fatalf("emit stole focus from DialogSibling during %s", path)
					}
				case "no-redirect-main", "no-redirect-in-dialog":
					switch path {
					case "add-row":
						if !tt.Focused("Variable name 3") {
							t.Fatalf("normal add-row did not focus new row in %s", mode)
						}
					case "import-adopted":
						if !tt.Focused("Paste .env") {
							t.Fatalf("normal import-adopted did not return focus to Paste .env in %s", mode)
						}
					case "import-rejected":
						if !tt.Focused("Paste a .env file") {
							t.Fatalf("normal import-rejected did not return focus to import textarea in %s", mode)
						}
					}
				}

				switch path {
				case "add-row":
					if len(rows.Peek()) != 3 {
						t.Fatalf("expected 3 rows after add, got %d", len(rows.Peek()))
					}
				case "import-adopted":
					if _, open := tt.AccessByRole(ui.RoleTextField, "Paste a .env file"); open {
						t.Fatal("import panel stayed open after adoption")
					}
				case "import-rejected":
					if _, open := tt.AccessByRole(ui.RoleTextField, "Paste a .env file"); !open {
						t.Fatal("import panel closed after rejection")
					}
				}
			})
		}
	}
}
