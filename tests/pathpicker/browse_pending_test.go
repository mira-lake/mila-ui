package pathpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func TestBrowsePending(t *testing.T) {
	for _, exit := range []string{"success", "failure", "cancel", "remount"} {
		t.Run(exit, func(t *testing.T) {
			const action = `Create folder "nope"`
			st := pathpicker.NewState("/work/nope")
			defer st.Close()
			v := ui.NewSignal("/work/nope/")
			shown := ui.NewSignal(true)
			var req []pathpicker.CreateRequest
			h := testkit.NewDeferred(t, func() {
				ui.Show(shown, func() {
					pathpicker.PathInput(v, st, pathpicker.InputOptions{Options: pathpicker.Options{
						CreatePolicy: pathpicker.CreateExplicit,
						OnLoadDirectory: func(r pathpicker.LoadRequest) {
							st.ApplyDirectoryResult(pathpicker.DirectoryResult{RequestID: r.RequestID, Path: r.Path, Status: pathpicker.LoadNotFound})
						},
						OnCreateDirectory: func(r pathpicker.CreateRequest) { req = append(req, r) },
					}})
				})
			}, 900, 680)
			h.MustClickRole(ui.RoleComboBox, "")
			h.Frame()
			h.MustClickRole(ui.RoleButton, action)
			h.Frame()
			if len(req) != 1 || !req[0].Inline || req[0].FullPath != "/work/nope" {
				t.Fatalf("first request: %+v", req)
			}
			if !h.MustAccessByRole(ui.RoleButton, "Browse").Disabled {
				t.Error("browse enabled while creation pending")
			}
			h.MustClickRole(ui.RoleButton, "Browse")
			st.OpenDialog()
			h.Frame()
			if _, open := h.AccessByRole(ui.RoleDialog, ""); open {
				t.Fatal("opened another creation surface while pending")
			}
			r := req[0]
			switch exit {
			case "cancel":
				st.CancelCreateFolder()
			case "remount":
				shown.Set(false)
				h.Frame()
				shown.Set(true)
			default:
				result := pathpicker.CreateResult{RequestID: r.RequestID, ParentPath: r.ParentPath, CreatedPath: r.FullPath}
				if exit == "failure" {
					result.ErrorMessage = "failed"
				}
				if !st.ApplyCreateResult(result) {
					t.Error("creation result rejected")
				}
			}
			h.Frame()
			if h.MustAccessByRole(ui.RoleButton, "Browse").Disabled {
				t.Fatal("browse stayed disabled")
			}
			h.MustClickRole(ui.RoleButton, "Browse")
			h.Frame()
			if _, open := h.AccessByRole(ui.RoleDialog, ""); !open {
				t.Error("browse did not resume")
			}
		})
	}
}
