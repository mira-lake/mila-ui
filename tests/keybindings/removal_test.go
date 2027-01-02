package keybindings_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

func TestRowActionReturnsToIdleRecorder(t *testing.T) {
	for _, label := range []string{"Clear shortcut", "Reset shortcut"} {
		for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
			t.Run(label+" "+shortcut.KeySpoken(key), func(t *testing.T) {
				host := newTestHost()
				host.items[0].Chord = shortcut.NewChord(ui.Cmd, ui.KeyU)
				host.sync()
				host.state.SetQuery("Command Palette")
				h := panelHarness(t, host)
				rec, ok := findRolePrefix(h, ui.RoleButton, "Command Palette:")
				if !ok {
					t.Fatal("missing recorder")
				}
				h.MoveTo(testkit.AccessCenter(rec))
				h.SettleFrames(2)
				h.MustFocus(label)
				h.KeyPress(0, key)
				if key == ui.KeySpace {
					if label == "Clear shortcut" {
						host.items[0].Chord = shortcut.Chord{}
					} else {
						host.items[0].Chord = host.items[0].Default
					}
					host.sync()
				}
				h.SettleFrames(3)
				if _, ok := h.AccessByRole(ui.RoleButton, label); ok {
					t.Fatalf("%s remained mounted before repeat", label)
				}
				h.KeyRepeat(0, key)
				h.KeyRelease(0, key)
				h.SettleFrames(4)
				st := host.state.Recorder(host.items[0].ID)
				rec, ok = findRolePrefix(h, ui.RoleButton, "Command Palette:")
				if !ok || !rec.Focused || st.Recording() {
					t.Fatalf("expected idle recorder, focused=%v recording=%v", rec.Focused, st.Recording())
				}
				h.Key(0, key)
				if !st.Recording() {
					t.Fatal("fresh press did not start recording")
				}
			})
		}
	}
}

func TestClearShortcutClickRespectsHostFocus(t *testing.T) {
	for _, mode := range []string{"recorder", "host"} {
		t.Run(mode, func(t *testing.T) {
			host := newTestHost()
			host.state.SetQuery("Command Palette")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill)).Children(func() {
					other := ui.Button("Other")
					options := host.options()
					change := options.OnChordChange
					options.OnChordChange = func(id string, detail shortcut.ChangeDetail) {
						change(id, detail)
						if mode == "host" {
							other.Focus()
						}
					}
					keybindings.Panel(&host.state, host.dataSig, options)
				})
			}, testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(3)
			rec, ok := findRolePrefix(h, ui.RoleButton, "Command Palette:")
			if !ok {
				t.Fatal("missing recorder")
			}
			h.MoveTo(testkit.AccessCenter(rec))
			h.SettleFrames(2)
			clickControl(t, h, ui.RoleButton, "Clear shortcut")
			h.SettleFrames(4)
			if !host.items[0].Chord.IsZero() {
				t.Fatal("shortcut not cleared")
			}
			rec, ok = findRolePrefix(h, ui.RoleButton, "Command Palette:")
			if mode == "host" {
				if !h.Focused("Other") {
					t.Fatal("clear overrode host focus")
				}
			} else if !ok || !rec.Focused {
				t.Fatal("expected focus on recorder")
			}
		})
	}
}

func TestExternalResetReturnsToRecorder(t *testing.T) {
	host := newTestHost()
	host.items[0].Chord = shortcut.NewChord(ui.Cmd, ui.KeyU)
	host.sync()
	h := panelHarness(t, host)
	h.MustFocus("Reset shortcut")
	host.items[0].Chord = host.items[0].Default
	host.sync()
	h.SettleFrames(4)
	rec, ok := findRolePrefix(h, ui.RoleButton, "Command Palette:")
	if !ok || !rec.Focused {
		t.Fatal("external reset lost recorder focus")
	}
}

func TestResetAllFocusBehavior(t *testing.T) {
	cases := []struct {
		name     string
		inDialog bool
		action   string // "dest", "overlay", "declined", "accepted"
	}{
		{"toolbar-dest", false, "dest"},
		{"json-dialog-dest", true, "dest"},
		{"json-dialog-overlay", true, "overlay"},
		{"toolbar-declined", false, "declined"},
		{"json-dialog-declined", true, "declined"},
		{"toolbar-accepted", false, "accepted"},
		{"json-dialog-accepted", true, "accepted"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			host := newTestHost()
			defer host.state.Reset()
			host.items[0].Chord = shortcut.NewChord(ui.Cmd, ui.KeyU)
			host.sync()

			var dest, dlgBtn ui.Element
			confirmOpen := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill)).Children(func() {
					dest = ui.Button("ExternalDest")
					opts := host.options()
					baseReset := opts.OnResetAll
					opts.OnResetAll = func() {
						switch tc.action {
						case "dest":
							baseReset()
							dest.Focus()
						case "overlay":
							baseReset()
							confirmOpen.Set(true)
							ui.Flush()
							dlgBtn.Focus()
						case "declined":
							host.resetAllCalls++
						case "accepted":
							baseReset()
						}
					}
					keybindings.Panel(&host.state, host.dataSig, opts)
					ui.DialogBase(confirmOpen, func(_, panel ui.Element) {
						panel.Children(func() {
							dlgBtn = ui.Button("ConfirmReset")
						})
					})
				})
			}, testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(3)

			if tc.inDialog {
				host.state.OpenJSONDialog()
				h.SettleFrames(3)
			}
			h.MustFocus("Reset modified")
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(4)

			switch tc.action {
			case "dest":
				if !dest.Focused() {
					t.Fatalf("expected focus on ExternalDest, searchFocused=%v", h.Focused("Search keybindings"))
				}
			case "overlay":
				if !dlgBtn.Focused() {
					t.Fatalf("expected focus on ConfirmReset overlay button, closeFocused=%v", h.Focused("Close"))
				}
			case "declined":
				if host.resetAllCalls != 1 {
					t.Fatalf("declined OnResetAll expected 1 invocation, got %d", host.resetAllCalls)
				}
				if !h.Focused("Reset modified") {
					t.Fatalf("declined OnResetAll moved focus off Reset modified, searchFocused=%v closeFocused=%v", h.Focused("Search keybindings"), h.Focused("Close"))
				}
			case "accepted":
				if tc.inDialog {
					if !h.Focused("Close") {
						t.Fatal("accepted JSON dialog Reset modified did not hand off focus to Close")
					}
				} else {
					if search, ok := h.AccessByRole(ui.RoleTextField, "Search keybindings"); !ok || !search.Focused {
						t.Fatalf("accepted toolbar Reset modified did not hand off focus to Search keybindings: ok=%v focused=%v", ok, search.Focused)
					}
				}
			}
		})
	}
}

func TestAddDialogClearShortcutReturnsFocusToRecorder(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		t.Run(shortcut.KeySpoken(key), func(t *testing.T) {
			host := newTestHost()
			defer host.state.Reset()
			h := panelHarness(t, host)
			host.state.OpenAddDialog("nav", "Always")
			host.state.SetAddChord(shortcut.NewChord(ui.Cmd, ui.KeyB))
			h.SettleFrames(3)

			h.MustFocus("Clear shortcut")
			h.KeyPress(0, key)
			h.KeyRepeat(0, key)
			h.KeyRelease(0, key)
			h.SettleFrames(4)

			if !host.state.AddChord().IsZero() {
				t.Fatal("AddDialog Clear shortcut did not clear draft chord")
			}
			if _, ok := h.AccessByRole(ui.RoleButton, "Clear shortcut"); ok {
				t.Fatal("Clear shortcut button remained mounted after clearing")
			}
			rec, ok := findRolePrefix(h, ui.RoleButton, "Shortcut:")
			if !ok || !rec.Focused || host.state.AddRecorder.Recording() {
				t.Fatalf("expected idle AddDialog recorder trigger focused after Clear shortcut: ok=%v focused=%v recording=%v", ok, rec.Focused, host.state.AddRecorder.Recording())
			}
			h.Key(0, key)
			if !host.state.AddRecorder.Recording() {
				t.Fatal("fresh key press on AddDialog recorder trigger did not start recording")
			}
		})
	}
}

func TestRowResetRespectsRecorderAndHostFocus(t *testing.T) {
	for _, mode := range []string{"recorder", "host"} {
		t.Run(mode, func(t *testing.T) {
			host := newTestHost()
			host.items[0].Chord = shortcut.NewChord(ui.Cmd, ui.KeyU)
			host.sync()
			host.state.SetQuery("Command Palette")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill)).Children(func() {
					other := ui.Button("Other")
					options := host.options()
					change := options.OnChordChange
					options.OnChordChange = func(id string, detail shortcut.ChangeDetail) {
						change(id, detail)
						if mode == "host" {
							other.Focus()
						}
					}
					keybindings.Panel(&host.state, host.dataSig, options)
				})
			}, testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(3)

			h.MustFocus("Reset shortcut")
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(4)

			if !host.items[0].Chord.Equal(host.items[0].Default) {
				t.Fatalf("row reset did not restore default chord: got %v want %v", host.items[0].Chord, host.items[0].Default)
			}
			rec, ok := findRolePrefix(h, ui.RoleButton, "Command Palette:")
			if mode == "host" {
				if !h.Focused("Other") {
					t.Fatal("row reset reclaimed focus from Other")
				}
			} else if !ok || !rec.Focused {
				t.Fatalf("normal row reset did not move focus to recorder: ok=%v focused=%v", ok, rec.Focused)
			}
		})
	}
}
