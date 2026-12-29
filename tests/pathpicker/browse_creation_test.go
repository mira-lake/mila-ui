package pathpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func TestBrowseCreationSupersedesInitialRead(t *testing.T) {
	s := pathpicker.NewState("/work")
	defer s.Close()
	v := ui.NewSignal("/work/archive")
	var first pathpicker.LoadRequest
	var r pathpicker.CreateRequest
	var got pathpicker.ConfirmEvent
	var entries []pathpicker.Entry

	h := newEnTester(t, func() {
		pathpicker.PathInput(v, s, pathpicker.InputOptions{Options: pathpicker.Options{
			CreatePolicy: pathpicker.CreateAuto,
			OnLoadDirectory: func(l pathpicker.LoadRequest) {
				if l.Inline && first.RequestID == 0 {
					first = l
					return
				}
				s.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: l.RequestID,
					Status:    pathpicker.LoadReady, Entries: entries,
				})
			},
			OnCreateDirectory: func(c pathpicker.CreateRequest) { r = c },
			OnConfirm:         func(e pathpicker.ConfirmEvent) { got = e },
		}})
	}, 840, 620)

	h.Click("Browse")
	h.Click("New Folder")
	h.Type("archive")
	h.Key(0, ui.KeyEnter)

	entries = []pathpicker.Entry{{Name: "archive", IsDir: true}}
	if first.RequestID == 0 || r.FullPath != v.Peek() ||
		!s.ApplyCreateResult(pathpicker.CreateResult{
			RequestID: r.RequestID, CreatedPath: r.FullPath,
		}) {
		t.Fatal(first, r)
	}

	h.Frame()
	if err := h.Click("Cancel"); err != nil {
		t.Fatal(err)
	}

	old := s.ApplyDirectoryResult(pathpicker.DirectoryResult{
		RequestID: first.RequestID, Status: pathpicker.LoadReady,
	})
	h.Frame()
	focusOmnibar(t, h)
	h.Key(0, ui.KeyEnter)

	if old || got.Path != r.FullPath || got.WillCreate {
		t.Fatalf("accepted=%t confirmed=%+v", old, got)
	}
}

func TestBrowseCreationReconcilesField(t *testing.T) {
	for _, mode := range []string{"no loader", "child read", "status card", "loaded parent"} {
		t.Run(mode, func(t *testing.T) {
			st := pathpicker.NewState("/work")
			defer st.Close()
			const child = "/work/archive"
			text := child
			if mode == "child read" {
				text += "/"
			}
			v := ui.NewSignal(text)
			var first pathpicker.LoadRequest
			var got pathpicker.ConfirmEvent
			created := false
			load := func(r pathpicker.LoadRequest) {
				if r.Inline && mode != "loaded parent" && first.RequestID == 0 {
					first = r
					return
				}
				result := pathpicker.DirectoryResult{RequestID: r.RequestID, Status: pathpicker.LoadReady}
				if !created && r.Path == child {
					result.Status = pathpicker.LoadNotFound
				}
				if created && r.Path == "/work" {
					result.Entries = []pathpicker.Entry{{Name: "archive", IsDir: true}}
				}
				st.ApplyDirectoryResult(result)
			}
			if mode == "no loader" {
				load = nil
			}
			h := newEnTester(t, func() {
				pathpicker.PathInput(v, st, pathpicker.InputOptions{Options: pathpicker.Options{
					OnLoadDirectory: load,
					OnCreateDirectory: func(r pathpicker.CreateRequest) {
						created = st.ApplyCreateResult(pathpicker.CreateResult{RequestID: r.RequestID, CreatedPath: r.FullPath})
					},
					OnConfirm: func(e pathpicker.ConfirmEvent) { got = e },
				}})
			}, 840, 620)
			click := func(name string) {
				t.Helper()
				if err := h.Click(name); err != nil {
					t.Fatal(err)
				}
			}
			if mode == "no loader" {
				st.Refresh(func(r pathpicker.LoadRequest) { first = r })
				h.Frame()
			}
			click("Browse")
			if mode == "no loader" {
				if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "/work", Status: pathpicker.LoadReady}) {
					t.Fatal("draft preload rejected")
				}
				h.Frame()
			}
			if mode == "status card" || mode == "loaded parent" {
				focusOmnibar(t, h)
				h.Key(ui.Cmd, ui.KeyA)
				h.Type(child + "/")
				h.Frame()
				click(`Create folder "archive"`)
			} else {
				if mode == "child read" {
					click("Up to parent directory")
				}
				click("New Folder")
				h.Type("archive")
				h.Key(0, ui.KeyEnter)
			}
			if !created {
				t.Fatal("creation did not complete")
			}
			click("Cancel")
			if mode != "loaded parent" {
				if first.RequestID == 0 {
					t.Fatal("no initial read")
				}
				status := pathpicker.LoadReady
				if mode == "child read" {
					status = pathpicker.LoadNotFound
				}
				if st.ApplyDirectoryResult(pathpicker.DirectoryResult{RequestID: first.RequestID, Status: status}) {
					t.Error("accepted pre-creation read")
				}
			}
			h.Frame()
			focusOmnibar(t, h)
			h.Key(0, ui.KeyEnter)
			if got.Path != child || got.WillCreate {
				t.Fatalf("confirmed %+v, field %q, dir %q", got, v.Peek(), st.CurrentPath())
			}
		})
	}
}
