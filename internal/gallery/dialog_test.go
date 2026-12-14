package gallery

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDialogFormsAndLayout(t *testing.T) {
	for index := range dialogIDs {
		e, ok := LookupCatalogCode(fmt.Sprintf("Dialog-%02d", index+1))
		if !ok || e.ID != dialogIDs[index] || e.NavigationModule != "对话框" {
			t.Fatal("missing dialog identity")
		}
		for _, lang := range []string{"zh-Hans", "en"} {
			for _, dark := range []bool{false, true} {
				for _, width := range []int{390, 1280} {
					d := &dialogDemo{}
					tt := newGalleryTester(t, func() {
						c := ui.Current()
						c.SetTheme(theme.Theme(dark))
						ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Children(func() { renderDialog(index, d, false) })
					}, float32(width), 680)
					tt.SetLocale(lang)
					mustClick(t, tt, dialogCopy(lang, "Open"))
					role := ui.RoleDialog
					if index == 4 {
						role = ui.RoleAlertDialog
					}
					panel, ok := tt.AccessByRole(role, prop.ReadText(dialogOptions(index, lang, 0).Title))
					if !ok || panel.Bounds.X < 11 || panel.Bounds.Y < 11 || panel.Bounds.X+panel.Bounds.W > float32(width)-11 || panel.Bounds.Y+panel.Bounds.H > 669 {
						t.Fatalf("form %d %s %d unbounded: %+v", index, lang, width, panel)
					}
					shot(t, tt, fmt.Sprintf("Dialog-%02d-%s-%d-dark-%t", index+1, lang, width, dark))
					if index == 2 {
						if !tt.Focused(dialogCopy(lang, "Field")) {
							t.Fatal("form input not focused")
						}
						tt.Key(0, ui.KeyEnter)
						if !d.Open.Peek() || !tt.HasText(dialogCopy(lang, "Required")) {
							t.Fatal("blank submission not validated")
						}
						tt.Type("你好 · example")
						d.Busy.Set(true)
						tt.Frame()
						tt.Key(0, ui.KeyEnter)
						if !d.Open.Peek() || d.Confirmed.Peek() {
							t.Fatal("busy form submitted")
						}
						d.Busy.Set(false)
						tt.Frame()
						tt.Key(0, ui.KeyEnter)
						if d.Open.Peek() || !d.Confirmed.Peek() || d.Value.Peek() != "你好 · example" {
							t.Fatal("form failed to submit original value")
						}
					} else {
						tt.Key(0, ui.KeyEscape)
						if d.Open.Peek() || d.Confirmed.Peek() {
							t.Fatal("dismissal confirmed an action")
						}
					}
				}
			}
		}
	}
}

func TestDialogNestedAndIndependentInstances(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Dialog-06")
	tt := newGalleryTester(t, s.View, 1280, 900)
	mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
	mustClick(t, tt, dialogCopy("zh-Hans", "OpenChild"))
	tt.Key(0, ui.KeyEscape)
	d := &s.Dialogs.Forms[5]
	if !d.Open.Peek() || d.Child.Peek() || !tt.Focused(dialogCopy("zh-Hans", "OpenChild")) {
		t.Fatalf("child dismissal: parent=%t child=%t focused=%t", d.Open.Peek(), d.Child.Peek(), tt.Focused(dialogCopy("zh-Hans", "OpenChild")))
	}
	tt.Key(0, ui.KeyEscape)
	if d.Open.Peek() || !tt.Focused(dialogCopy("zh-Hans", "Open")) {
		t.Fatal("parent dismissal lost trigger")
	}
	mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
	mustClick(t, tt, dialogCopy("zh-Hans", "OpenChild"))
	tt.ClickAt(ui.Point{X: 2, Y: 2})
	if !d.Open.Peek() || d.Child.Peek() || !tt.Focused(dialogCopy("zh-Hans", "OpenChild")) {
		t.Fatal("child backdrop did not dismiss only the child and restore its trigger")
	}
	tt.Key(0, ui.KeyEscape)
	s.RestoreBrowserLocation("#components/module/dialog")
	tt.Frame()
	for i := range s.Dialogs.Modules {
		if s.Dialogs.Modules[i].code.ready {
			t.Fatalf("module %d generated unused source", i)
		}
	}
	mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
	s.Dialogs.Forms[0].init()
	s.Dialogs.Previews[0].init()
	if !s.Dialogs.Modules[0].Open.Peek() || s.Dialogs.Forms[0].Open.Peek() || s.Dialogs.Previews[0].Open.Peek() {
		t.Fatal("module shares another instance")
	}
	tt.Key(0, ui.KeyEscape)
	s.RestoreBrowserLocation("#components/Dialog-01")
	tt.Frame()
	mustClick(t, tt, dialogCopy("zh-Hans", "Footerless"))
	mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
	if _, ok := tt.Find(dialogCopy("zh-Hans", "Continue")); ok {
		t.Fatal("footerless dialog kept actions")
	}
	if !strings.Contains(s.Dialogs.Forms[0].source(0, "en"), "}, nil, m.Scroll)") {
		t.Fatal("source omitted footer setting")
	}
}

func TestCopiedDialogUsage(t *testing.T) {
	dir := t.TempDir()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	replacements := map[string]string{}
	for index := range dialogIDs {
		for _, language := range []string{"zh-Hans", "en"} {
			configurations := []*dialogDemo{{}}
			if index == 0 || index == 2 {
				extra := &dialogDemo{}
				extra.init()
				if index == 0 {
					extra.Width.Set("360")
					extra.Footerless.Set(true)
				} else {
					extra.Width.Set("640")
					extra.Busy.Set(true)
				}
				configurations = append(configurations, extra)
			}
			for _, demo := range configurations {
				demo.init()
				number := len(replacements)
				name := fmt.Sprintf("DialogExample%d", number)
				init := "New" + name + "()"
				source := "package surface_test\n" + strings.Replace(demo.source(index, language), "import (", "import (\n\"testing\"", 1)
				source = strings.ReplaceAll(source, "DialogExample", name)
				if index == 2 {
					source += fmt.Sprintf(`
func TestDialogCopyForm%d(t *testing.T) {
 m := %s
 ui.TakeTurn(t)
 tt := ui.NewTester(m.View, 820, 680)
 defer tt.Close()
 tt.SetLocale(%q)
 if err := tt.Click(%q); err != nil { t.Fatal(err) }
 checkBusy := func(want bool) {
    t.Helper()
    submit, ok := tt.AccessByRole(ui.RoleButton, %q)
    if !ok || submit.Busy != want || submit.Disabled != want {
        t.Fatalf("submit busy=%%t disabled=%%t found=%%t, want busy and disabled=%%t", submit.Busy, submit.Disabled, ok, want)
    }
 }
 checkBusy(%t)
 m.Busy.Set(!m.Busy.Peek())
 tt.Frame()
 checkBusy(%t)
}
`, number, init, language, dialogCopy(language, "Open"), dialogCopy(language, "Submit"), demo.Busy.Peek(), !demo.Busy.Peek())
				}
				source += fmt.Sprintf(`
func TestDialogCopy%d(t *testing.T) {
 m := %s
 ui.TakeTurn(t)
 tt := ui.NewTester(m.View, 820, 680)
 defer tt.Close()
 tt.SetLocale(%q)
 if err := tt.Click(%q); err != nil { t.Fatal(err) }
 if !m.Open.Peek() { t.Fatal("did not open") }
 tt.Key(0, ui.KeyEscape)
 if m.Open.Peek() || m.Confirmed.Peek() { t.Fatal("dismissal submitted an action") }
}
`, number, init, language, dialogCopy(language, "Open"))
				file := filepath.Join(dir, fmt.Sprintf("dialog_%d_test.go", number))
				if err := os.WriteFile(file, []byte(source), 0600); err != nil {
					t.Fatal(err)
				}
				// Imports stay with each consumer so missing/unused imports cannot be
				// supplied or hidden by another form, while one compiler runs the batch.
				replacements[filepath.Join(root, "tests", "surface", filepath.Base(file))] = file
			}
		}
	}
	overlay, err := json.Marshal(map[string]any{"Replace": replacements})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(path, overlay, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-overlay="+path, "./tests/surface", "-run", "^TestDialogCopy", "-count=1")
	cmd.Dir = root
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("independent dialog consumers: %v\n%s", err, output)
	}
}

func TestDialogNestedClosePaths(t *testing.T) {
	for _, closeBy := range []string{"cancel", "submit", "escape", "header", "backdrop", "host"} {
		t.Run(closeBy, func(t *testing.T) {
			d := &dialogDemo{}
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(false))
				renderDialog(5, d, false)
			}, 820, 680)
			mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
			mustClick(t, tt, dialogCopy("zh-Hans", "OpenChild"))
			if closeBy == "host" {
				// Hosts may intentionally discard the parent while the child is open.
				d.Open.Set(false)
				tt.Frame()
			} else {
				mustClick(t, tt, dialogCopy("zh-Hans", "Back"))
				if !d.Open.Peek() || d.Child.Peek() || !tt.Focused(dialogCopy("zh-Hans", "OpenChild")) {
					t.Fatal("child did not return focus")
				}
				switch closeBy {
				case "cancel":
					mustClick(t, tt, dialogCopy("zh-Hans", "Cancel"))
				case "submit":
					mustClick(t, tt, dialogCopy("zh-Hans", "Continue"))
				case "escape":
					tt.Key(0, ui.KeyEscape)
				case "header":
					mustClick(t, tt, "关闭对话框")
				case "backdrop":
					tt.ClickAt(ui.Point{X: 2, Y: 2})
				}
			}
			if d.Open.Peek() || d.Child.Peek() || d.Confirmed.Peek() != (closeBy == "submit") {
				t.Fatal("close changed intent or retained child")
			}
			mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
			if d.Child.Peek() {
				t.Fatal("reopening parent resurrected child")
			}
			if _, ok := tt.AccessByRole(ui.RoleDialog, dialogCopy("zh-Hans", "ChildTitle")); ok {
				t.Fatal("child remains mounted")
			}
			mustClick(t, tt, dialogCopy("zh-Hans", "OpenChild"))
			tt.Key(0, ui.KeyEscape)
			if !d.Open.Peek() || !tt.Focused(dialogCopy("zh-Hans", "OpenChild")) {
				t.Fatal("second child cycle lost focus")
			}
		})
	}
}

func TestDialogSettingsUpdateSourceAndPreview(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Dialog-01")
	tt := newGalleryTester(t, s.View, 1280, 900)
	mustClick(t, tt, "360")
	mustClick(t, tt, dialogCopy("zh-Hans", "Footerless"))
	d := &s.Dialogs.Forms[0]
	if !strings.Contains(d.source(0, "zh-Hans"), "Width: 360") {
		t.Fatal("source ignored selected width")
	}
	mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
	panel, ok := tt.AccessByRole(ui.RoleDialog, prop.ReadText(dialogOptions(0, "zh-Hans", 0).Title))
	if !ok || panel.Bounds.W != 360 {
		t.Fatalf("width not applied: %+v", panel)
	}
	tt.Key(0, ui.KeyEscape)
	s.RestoreBrowserLocation("#components/Dialog-03")
	tt.Frame()
	mustClick(t, tt, "640")
	mustClick(t, tt, dialogCopy("zh-Hans", "Busy"))
	d = &s.Dialogs.Forms[2]
	source := d.source(2, "en")
	if !strings.Contains(source, "Width: 640") || !strings.Contains(source, "Busy: ui.NewSignal(true)") {
		t.Fatal("source ignored form settings")
	}
	mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
	panel, _ = tt.AccessByRole(ui.RoleDialog, prop.ReadText(dialogOptions(2, "zh-Hans", 0).Title))
	submit, ok := tt.AccessByRole(ui.RoleButton, dialogCopy("zh-Hans", "Submit"))
	if panel.Bounds.W != 640 || !ok || !submit.Busy || !submit.Disabled {
		t.Fatal("form preview ignored settings")
	}
}

func TestDialogNestedEscapeFocusRing(t *testing.T) {
	hasFocusRing := func(t *testing.T, tt *ui.Tester, label string) (focused, ring bool) {
		t.Helper()
		b, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing button %q", label)
		}
		img := tt.Image()
		bg := img.RGBAAt(int(b.Bounds.X)-10, int(b.Bounds.Y)-10)
		p3 := img.RGBAAt(int(b.Bounds.X+b.Bounds.W/2), int(b.Bounds.Y)-3)
		p4 := img.RGBAAt(int(b.Bounds.X+b.Bounds.W/2), int(b.Bounds.Y)-4)
		return b.Focused, p3 != bg || p4 != bg
	}

	newNested := func(t *testing.T) (*State, *ui.Tester) {
		t.Helper()
		s := New()
		t.Cleanup(s.Close)
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Dialog-06")
		tt := newGalleryTester(t, s.View, 1280, 900)
		tt.SetLocale("en")
		tt.Frame()
		return s, tt
	}

	t.Run("keyboard_nested_escape_keeps_native_focus_ring", func(t *testing.T) {
		s, tt := newNested(t)
		openLabel := dialogCopy("en", "Open")
		childLabel := dialogCopy("en", "OpenChild")
		for range 40 {
			if tt.Focused(openLabel) {
				break
			}
			tt.Key(0, ui.KeyTab)
		}
		if !tt.Focused(openLabel) {
			t.Fatal("could not Tab to Open button")
		}
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeyEscape)
		if focused, ring := hasFocusRing(t, tt, childLabel); !focused || !ring {
			t.Fatalf("keyboard child Escape lost focus ring: focused=%v ring=%v", focused, ring)
		}
		tt.Key(0, ui.KeyEscape)
		if focused, ring := hasFocusRing(t, tt, openLabel); !focused || !ring {
			t.Fatalf("keyboard outer Escape lost focus ring: focused=%v ring=%v", focused, ring)
		}
		if d := &s.Dialogs.Forms[5]; d.Open.Peek() || d.Child.Peek() {
			t.Fatalf("dialogs stayed open after Escape: open=%v child=%v", d.Open.Peek(), d.Child.Peek())
		}
	})

	t.Run("pointer_opened_escape_shows_focus_ring_fallback_and_clears_cleanly", func(t *testing.T) {
		s, tt := newNested(t)
		openLabel := dialogCopy("en", "Open")
		childLabel := dialogCopy("en", "OpenChild")
		d := &s.Dialogs.Forms[5]

		// Pointer-opened single dialog dismissed by Escape.
		mustClick(t, tt, openLabel)
		tt.Key(0, ui.KeyEscape)
		if d.Open.Peek() {
			t.Fatal("Escape did not dismiss outer dialog")
		}
		if focused, ring := hasFocusRing(t, tt, openLabel); !focused || !ring {
			t.Fatalf("pointer-opened Escape did not paint focus ring on outer trigger: focused=%v ring=%v", focused, ring)
		}
		tt.Advance(time.Second)
		if galleryPending(tt) {
			t.Fatal("focus ring fallback kept scheduling work at rest")
		}
		if focused, ring := hasFocusRing(t, tt, openLabel); !focused || !ring {
			t.Fatalf("focus ring disappeared after animations settled: focused=%v ring=%v", focused, ring)
		}

		// Blur clears the fallback ring immediately.
		tt.ClickAt(ui.Point{X: 10, Y: 10})
		if focused, ring := hasFocusRing(t, tt, openLabel); focused || ring {
			t.Fatalf("blur did not clear focus ring fallback: focused=%v ring=%v", focused, ring)
		}

		// Pointer-opened nested dialogs dismissed by Escape -> Escape show focus ring at both levels.
		mustClick(t, tt, openLabel)
		mustClick(t, tt, childLabel)
		tt.Key(0, ui.KeyEscape)
		if !d.Open.Peek() || d.Child.Peek() {
			t.Fatalf("first Escape did not close only child dialog: open=%v child=%v", d.Open.Peek(), d.Child.Peek())
		}
		if focused, ring := hasFocusRing(t, tt, childLabel); !focused || !ring {
			t.Fatalf("pointer-opened child Escape did not paint focus ring on nested trigger: focused=%v ring=%v", focused, ring)
		}
		tt.Key(0, ui.KeyEscape)
		if d.Open.Peek() || d.Child.Peek() {
			t.Fatalf("second Escape did not close outer dialog: open=%v child=%v", d.Open.Peek(), d.Child.Peek())
		}
		if focused, ring := hasFocusRing(t, tt, openLabel); !focused || !ring {
			t.Fatalf("pointer-opened outer Escape did not paint focus ring on outer trigger: focused=%v ring=%v", focused, ring)
		}
		// Pressing Enter reopens immediately from the returned trigger.
		tt.Key(0, ui.KeyEnter)
		if !d.Open.Peek() {
			t.Fatal("Enter after Escape focus return did not reopen parent dialog")
		}
		tt.Key(0, ui.KeyEscape)
	})

	for _, keyboard := range []bool{false, true} {
		name := "invalid_submit_then_backdrop"
		if keyboard {
			name = "panel_click_then_escape"
		}
		t.Run(name, func(t *testing.T) {
			s, tt := newNested(t)
			s.RestoreBrowserLocation("#components/Dialog-03")
			tt.Frame()
			open := dialogCopy("en", "Open")
			mustClick(t, tt, open)
			if keyboard {
				panel, ok := tt.AccessByRole(ui.RoleDialog, prop.ReadText(dialogOptions(2, "en", 0).Title))
				if !ok {
					t.Fatal("missing form dialog")
				}
				tt.ClickAt(ui.Point{X: panel.Bounds.X + 10, Y: panel.Bounds.Y + 18})
				if tt.Focused(dialogCopy("en", "Field")) || !s.Dialogs.Forms[2].Open.Peek() {
					t.Fatal("panel click did not clear focus inside the open dialog")
				}
				tt.Key(0, ui.KeyEscape)
			} else {
				tt.Key(0, ui.KeyEnter)
				if !tt.HasText(dialogCopy("en", "Required")) {
					t.Fatal("empty submission did not show the validation message")
				}
				tt.ClickAt(ui.Point{X: 4, Y: 4})
			}
			if focused, ring := hasFocusRing(t, tt, open); !focused || ring != keyboard {
				t.Fatalf("keyboard dismissal=%v focused=%v ring=%v", keyboard, focused, ring)
			}
		})
	}

	t.Run("pointer_only_open_and_close_never_shows_focus_ring", func(t *testing.T) {
		_, tt := newNested(t)
		openLabel := dialogCopy("en", "Open")
		cancelLabel := dialogCopy("en", "Cancel")

		mustClick(t, tt, openLabel)
		mustClick(t, tt, cancelLabel)
		if focused, ring := hasFocusRing(t, tt, openLabel); !focused || ring {
			t.Fatalf("pointer Cancel unexpectedly showed focus ring: focused=%v ring=%v", focused, ring)
		}

		mustClick(t, tt, openLabel)
		tt.ClickAt(ui.Point{X: 4, Y: 4})
		if focused, ring := hasFocusRing(t, tt, openLabel); !focused || ring {
			t.Fatalf("pointer backdrop dismissal unexpectedly showed focus ring: focused=%v ring=%v", focused, ring)
		}
	})
}
