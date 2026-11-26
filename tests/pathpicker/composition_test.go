package pathpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func TestEnterAfterCandidateConfirmationBeforeRebuild(t *testing.T) {
	testEnterAfterCandidateConfirmation(t, false)
}

func TestEnterAfterCandidateConfirmationWithRebuild(t *testing.T) {
	testEnterAfterCandidateConfirmation(t, true)
}

func testEnterAfterCandidateConfirmation(t *testing.T, rebuildBeforeEnter bool) {
	t.Helper()
	for _, field := range []string{"browser", "input", "new folder"} {
		t.Run(field, func(t *testing.T) {
			state := pathpicker.NewState("~/workspaces")
			defer state.Close()
			value := "~/workspaces/"
			var actions []string
			options := pathpicker.Options{
				HomePath:        "~",
				CreatePolicy:    pathpicker.CreateExplicit,
				OnLoadDirectory: newFakeFS().load(state),
				OnConfirm:       func(e pathpicker.ConfirmEvent) { actions = append(actions, "confirm "+e.Path) },
				OnCreateDirectory: func(r pathpicker.CreateRequest) {
					actions = append(actions, "create "+r.FullPath)
				},
			}
			batch := false
			builds := 0
			var tt *ui.Tester
			tt = newEnTester(func(c *ui.Context) {
				builds++
				if field == "input" {
					pathpicker.PathInput(c, &value, state, pathpicker.InputOptions{Options: options, Label: "Directory"})
				} else {
					pathpicker.Browser(c, state, options)
				}
				if batch {
					batch = false
					frame := builds
					c.WriteClipboardThen("", func(error) { tt.Compose("e", 1) })
					c.WriteClipboardThen("", func(error) { tt.Key(ui.Ctrl, ui.KeyEnter) })
					c.WriteClipboardThen("", func(error) { tt.Type("e") })
					c.WriteClipboardThen("", func(error) {
						if frame != builds {
							t.Fatal("unexpected build during candidate confirmation")
						}
						if len(actions) != 0 {
							t.Fatalf("candidate confirmation reached the host: %q", actions)
						}
						if !rebuildBeforeEnter {
							tt.Key(0, ui.KeyEnter)
						}
					})
				}
			}, 780, 540)
			want := "confirm ~/workspaces/backend-api"
			if field == "new folder" {
				if err := tt.Click("New Folder"); err != nil {
					t.Fatal(err)
				}
				tt.Type("archiv")
				want = "create ~/workspaces/archive"
			} else {
				focusOmnibar(t, tt)
				tt.Key(0, ui.KeyEnd)
				tt.Type("back")
			}
			batch = true
			tt.Frame()
			if rebuildBeforeEnter {
				if len(actions) != 0 {
					t.Fatalf("candidate commit reached the host: %q", actions)
				}
				tt.Key(0, ui.KeyEnter)
			}
			if len(actions) != 1 || actions[0] != want {
				t.Fatalf("Enter after candidate commit: actions=%q, want [%q]", actions, want)
			}
			if field == "input" && value != "~/workspaces/backend-api" {
				t.Errorf("bound path after confirmation = %q", value)
			}
		})
	}
}
