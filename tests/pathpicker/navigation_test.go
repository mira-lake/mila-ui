package pathpicker_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func TestAutoDrive(t *testing.T) {
	for _, method := range []string{"SetPath", "Navigate"} {
		t.Run(method, func(t *testing.T) {
			st := pathpicker.NewState("/work")
			defer st.Close()
			var loads []string
			var confirmed []pathpicker.ConfirmEvent
			load := func(r pathpicker.LoadRequest) {
				loads = append(loads, r.Path)
				st.ApplyDirectoryResult(pathpicker.DirectoryResult{RequestID: r.RequestID, Path: r.Path, Status: pathpicker.LoadNotFound})
			}
			h := testkit.NewDeferred(t, func() {
				pathpicker.Browser(st, pathpicker.Options{CreatePolicy: pathpicker.CreateAuto, OnLoadDirectory: load,
					OnConfirm: func(e pathpicker.ConfirmEvent) { confirmed = append(confirmed, e) },
				})
			}, 900, 680)
			for _, raw := range []string{"C:/temp", "/tmp/new", `D:\src`} {
				loads, confirmed = nil, nil
				if method == "SetPath" {
					st.SetPath(raw)
				} else {
					st.Navigate(raw, load)
				}
				h.Frame()
				h.MustClickRole(ui.RoleComboBox, "")
				h.Key(0, ui.KeyEnter)
				h.Frame()
				want := pathpicker.NormalizePath(raw, pathpicker.PathStyleAuto)
				if st.CurrentPath() != want || !slices.Equal(loads, []string{want}) || len(confirmed) != 1 || confirmed[0].Path != want || !confirmed[0].WillCreate {
					t.Errorf("want %q, directory=%q loads=%q confirmed=%+v", want, st.CurrentPath(), loads, confirmed)
				}
			}
		})
	}
}

func TestResetBase(t *testing.T) {
	for _, value := range []string{"", "/actual/"} {
		t.Run("reset to "+value, func(t *testing.T) {
			st := pathpicker.NewState("/old")
			defer st.Close()
			initial := "/old/"
			if value != "" {
				initial = ""
			}
			v := ui.NewSignal(initial)
			var got pathpicker.ConfirmEvent
			var loads []string
			load := func(r pathpicker.LoadRequest) {
				loads = append(loads, r.Path)
				st.ApplyDirectoryResult(pathpicker.DirectoryResult{RequestID: r.RequestID, Path: r.Path, Status: pathpicker.LoadReady})
			}
			h := testkit.NewDeferred(t, func() {
				ui.Column().Style(s.Size(s.Fill)).Children(func() {
					ui.Button("Reset").Style(s.Width(90), s.Height(32)).OnClick(func() {
						v.Set(value)
						if value == "" {
							st.SetPath("/new")
						} else {
							st.Navigate("/ignored", load)
						}
					})
					pathpicker.PathInput(v, st, pathpicker.InputOptions{Options: pathpicker.Options{
						CreatePolicy: pathpicker.CreateAuto, OnLoadDirectory: load, OnConfirm: func(e pathpicker.ConfirmEvent) { got = e },
					}})
				})
			}, 900, 680)
			loads = nil
			h.MustClickRole(ui.RoleButton, "Reset")
			h.Frame()
			base := "/new"
			if value != "" {
				base = "/actual"
			}
			if st.CurrentPath() != base || !slices.Equal(loads, []string{base}) {
				t.Errorf("directory=%q loads=%q", st.CurrentPath(), loads)
			}
			h.MustClickRole(ui.RoleComboBox, "")
			h.Key(0, ui.KeyEnd)
			h.Type("logs")
			h.Key(0, ui.KeyEnter)
			h.Frame()
			if got.Path != base+"/logs" || !got.WillCreate || v.Peek() != got.Path {
				t.Errorf("bound=%q confirm=%+v", v.Peek(), got)
			}
		})
	}
}

func TestPreloadedPOSIX(t *testing.T) {
	const raw = `/work/a\b`
	for _, status := range []pathpicker.LoadStatus{pathpicker.LoadReady, pathpicker.LoadPermissionDenied} {
		t.Run(map[pathpicker.LoadStatus]string{pathpicker.LoadReady: "ready", pathpicker.LoadPermissionDenied: "denied"}[status], func(t *testing.T) {
			st := pathpicker.NewState(raw)
			defer st.Close()
			entries := []pathpicker.Entry{{Name: "keep", IsDir: true}}
			if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: raw, Status: status, Entries: entries}) {
				t.Fatal("preload rejected")
			}
			entries[0].Name = "changed"
			var got []pathpicker.ConfirmEvent
			h := testkit.NewDeferred(t, func() {
				pathpicker.Browser(st, pathpicker.Options{PathStyle: pathpicker.PathStylePOSIX, CreatePolicy: pathpicker.CreateAuto,
					OnConfirm: func(e pathpicker.ConfirmEvent) { got = append(got, e) },
				})
			}, 900, 680)
			h.MustClickRole(ui.RoleComboBox, "")
			if status == pathpicker.LoadReady {
				h.Key(0, ui.KeyDown)
				if st.SelectedPath() != raw+"/keep" {
					t.Errorf("selected %q", st.SelectedPath())
				}
				h.Key(0, ui.KeyEnd)
				h.Type("keep")
			}
			h.Key(0, ui.KeyEnter)
			h.Frame()
			if status == pathpicker.LoadPermissionDenied {
				if len(got) != 0 {
					t.Errorf("denied directory confirmed: %+v", got)
				}
			} else if len(got) != 1 || got[0].Path != raw+"/keep" || got[0].WillCreate {
				t.Errorf("expected existing child, got %+v", got)
			}
		})
	}
}
