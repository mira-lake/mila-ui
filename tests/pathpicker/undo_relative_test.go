package pathpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func TestUndoRelativeCompletion(t *testing.T) {
	for _, gesture := range []string{"Tab", "/", ">"} {
		t.Run(gesture, func(t *testing.T) {
			s := pathpicker.NewState("/work")
			defer s.Close()
			v := ui.NewSignal("app")
			var child pathpicker.LoadRequest
			var got string

			reply := func(r pathpicker.LoadRequest) bool {
				return s.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: r.RequestID, Status: pathpicker.LoadReady,
					Entries: []pathpicker.Entry{{Name: "app", IsDir: true}},
				})
			}

			h := newEnTester(t, func() {
				pathpicker.PathInput(v, s, pathpicker.InputOptions{Options: pathpicker.Options{
					OnLoadDirectory: func(r pathpicker.LoadRequest) {
						if r.Path == "/work" {
							reply(r)
						} else {
							child = r
						}
					},
					OnConfirm: func(e pathpicker.ConfirmEvent) { got = e.Path },
				}})
			}, 840, 620)

			focusOmnibar(t, h)
			h.Key(0, ui.KeyEnd)
			if gesture == "Tab" {
				h.Key(0, ui.KeyTab)
			} else {
				h.Type(gesture)
			}
			r := child
			if r.Path != "/work/app" || v.Peek() != "/work/app/" {
				t.Fatal(r, v.Peek())
			}

			h.Key(ui.Cmd, ui.KeyZ)
			if v.Peek() != "app" {
				t.Fatal(v.Peek())
			}

			accepted := reply(r)
			h.Frame()
			dir := s.CurrentPath()
			h.Key(0, ui.KeyEnter)

			if accepted || dir != "/work" || got != "/work/app" {
				t.Fatalf("accepted=%t dir=%q confirmed=%q",
					accepted, dir, got)
			}
		})
	}
}

func TestUndoRelativeEditAfterCompletion(t *testing.T) {
	st := loadedWork(t, pathpicker.Entry{Name: "app", IsDir: true})
	v := ui.NewSignal("app")
	h := newEnTester(t, func() {
		pathpicker.PathInput(v, st, pathpicker.InputOptions{})
	}, 840, 620)
	focusOmnibar(t, h)
	h.Key(0, ui.KeyTab)
	if v.Peek() != "/work/app/" {
		t.Fatal(v.Peek())
	}
	for _, text := range []string{"app", "other"} {
		h.Key(ui.Cmd, ui.KeyA)
		h.Type(text)
	}
	h.Command("undo")
	if v.Peek() != "app" || st.CurrentPath() != "/work/app" {
		t.Fatalf("text=%q dir=%q", v.Peek(), st.CurrentPath())
	}
}

func TestUndoAfterBaseChange(t *testing.T) {
	st := loadedWork(t, pathpicker.Entry{Name: "app", IsDir: true})
	v := ui.NewSignal("app")
	h := newEnTester(t, func() { pathpicker.PathInput(v, st, pathpicker.InputOptions{}) }, 800, 600)
	focusOmnibar(t, h)
	h.Key(0, ui.KeyTab)
	if v.Peek() != "/work/app/" {
		t.Fatal(v.Peek())
	}
	v.Set("/other/")
	h.Frame()
	for _, text := range []string{"app", "/work/app/"} {
		h.Key(ui.Cmd, ui.KeyA)
		h.Type(text)
	}
	h.Command("undo")
	if v.Peek() != "app" || st.CurrentPath() != "/other" {
		t.Fatalf("text=%q dir=%q", v.Peek(), st.CurrentPath())
	}
}
