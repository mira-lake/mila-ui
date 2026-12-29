package pathpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func keyboardBrowser(t *testing.T, confirm func(pathpicker.ConfirmEvent)) (*ui.Tester, func(), *int) {
	t.Helper()
	st := pathpicker.NewState("/")
	t.Cleanup(st.Close)
	var req pathpicker.LoadRequest
	saves := 0
	h := newEnTester(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() { saves++ })
		ui.Column().Children(func() {
			ui.Button("before").AutoFocus()
			pathpicker.Browser(st, pathpicker.Options{OnLoadDirectory: func(r pathpicker.LoadRequest) { req = r }, OnConfirm: confirm})
		})
	}, 800, 600)
	ready := func() {
		if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{RequestID: req.RequestID, Status: pathpicker.LoadReady, Entries: []pathpicker.Entry{{Name: "work", IsDir: true}}}) {
			t.Fatal(req)
		}
		h.Frame()
	}
	ready()
	h.Key(0, ui.KeyTab)
	return h, ready, &saves
}

func TestHeldEnterConfirmsOnce(t *testing.T) {
	var got []string
	h, _, _ := keyboardBrowser(t, func(e pathpicker.ConfirmEvent) { got = append(got, e.Path) })
	h.Key(0, ui.KeyEnd)
	h.Type("w")
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if len(got) != 1 || got[0] != "/work" {
		t.Fatalf("confirmed %q", got)
	}
	h.Key(0, ui.KeyEnter)
	if len(got) != 2 || got[1] != "/" {
		t.Fatalf("fresh Enter confirmed %q", got)
	}
}
