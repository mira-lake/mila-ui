package messagenav_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/x/messagenav"
)

func navigatorKeyboard(t *testing.T, body func()) *ui.Tester {
	t.Helper()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			ui.Button("before").AutoFocus()
			ui.Box().Style(s.Width(s.Fill), s.Height(540)).Children(body)
			ui.Button("after")
		})
	}, testkit.WithSize(800, 650), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Key(0, ui.KeyTab)
	return h.Tester
}

func holdKey(h *ui.Tester, k ui.Key) {
	h.KeyPress(0, k)
	h.KeyRepeat(0, k)
	h.KeyRelease(0, k)
}

func TestHeldEnterNavigatesOnce(t *testing.T) {
	for _, pinned := range []bool{false, true} {
		name := "Unpinned"
		if pinned {
			name = "Pinned"
		}
		t.Run(name, func(t *testing.T) {
			var st messagenav.NavigatorState
			n := 0
			h := navigatorKeyboard(t, func() {
				messagenav.Navigator(&st, []messagenav.Entry{{ID: "b", Label: "Two"}},
					messagenav.NavigatorOptions{
						Prefs: ui.NewSignal(messagenav.NavigatorPrefs{Pinned: pinned}),
						Options: messagenav.Options{
							OnNavigate: func(string) { n++ },
						},
					})
			})
			h.Key(0, ui.KeyEnter)
			h.Type("Tw")
			holdKey(h, ui.KeyEnter)

			if st.Open() != pinned || n != 1 {
				t.Fatalf("open=%v navigations=%d", st.Open(), n)
			}

			if !pinned {
				h.Key(0, ui.KeyEnter)
				if !st.Open() {
					t.Fatal("fresh Enter did not reopen directory")
				}
			}
			h.Key(0, ui.KeyEnter)
			if n != 2 {
				t.Fatalf("fresh Enter: navigations=%d", n)
			}
		})
	}
}

func TestHeldEscapeClosesDirectoryOnly(t *testing.T) {
	open := ui.NewSignal(true)
	var st messagenav.NavigatorState
	h := navigatorKeyboard(t, func() {
		surface.Dialog(open, surface.DialogOptions{}, func() {
			ui.Button("inside").AutoFocus()
			messagenav.Navigator(&st, []messagenav.Entry{{ID: "a", Label: "One"}},
				messagenav.NavigatorOptions{})
		}, nil, nil)
	})
	h.Key(0, ui.KeyEnter)
	if !st.Open() {
		t.Fatal("setup")
	}
	holdKey(h, ui.KeyEscape)
	if !open.Peek() {
		t.Fatal("outer closed")
	}

	if st.Open() {
		t.Fatal("directory stayed open")
	}
	h.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("fresh Escape did not dismiss dialog")
	}
}

func TestDirectorySpacePagesWhileEnterActivatesOnce(t *testing.T) {
	var state messagenav.State
	n := 0
	h := testkit.New(t, func() {
		messagenav.Directory(&state, railTurns(40), messagenav.DirectoryOptions{
			Options: messagenav.Options{OnNavigate: func(string) { n++ }},
		})
	}, testkit.WithSize(400, 240), testkit.WithReduceMotion(true))
	h.MustClick("Turn 0")
	n = 0
	holdKey(h.Tester, ui.KeyEnter)
	if n != 1 {
		t.Fatalf("held Enter navigated %d times", n)
	}
	h.KeyPress(0, ui.KeySpace)
	for range 3 {
		first := h.MustAccessByRole(ui.RoleListItem, "")
		h.KeyRepeat(0, ui.KeySpace)
		next := h.MustAccessByRole(ui.RoleListItem, "")
		if first.Name == next.Name && next.UnclippedBounds.Y >= first.UnclippedBounds.Y {
			t.Fatalf("Space did not page past %q", first.Name)
		}
	}
	h.KeyRelease(0, ui.KeySpace)
	if n != 1 {
		t.Fatal("Space activated a row")
	}
}

func TestPinnedDirectoryLeavesNarrowReadingAreaVisible(t *testing.T) {
	var st messagenav.NavigatorState
	st.SetOpen(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(380, 50, 0, 50)).Children(func() {
			messagenav.Navigator(&st, []messagenav.Entry{{ID: "one", Label: "One"}}, messagenav.NavigatorOptions{
				Prefs: ui.NewSignal(messagenav.NavigatorPrefs{Pinned: true}),
			})
		})
	}, testkit.WithSize(512, 820), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	popup := h.MustAccessByRole(ui.RolePopup, "")
	anchor := h.MustAccessByRole(ui.RoleButton, "Open turn directory")
	if popup.Bounds.Y+popup.Bounds.H > anchor.Bounds.Y {
		t.Fatalf("pinned directory %v covers text beside the rail starting at %v", popup.Bounds, anchor.Bounds)
	}
}
