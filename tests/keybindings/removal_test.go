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
