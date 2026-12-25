package filepanel_test

import (
	"image/color"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestFilesPassThroughUnhandledShortcuts(t *testing.T) {
	t.Run("files-wide-escape-and-empty-close", func(t *testing.T) {
		state := &filepanel.State{}
		defer state.Reset()
		data := filepanel.Data{
			Tree:     sampleFilesTree(),
			RootPath: "/workspace/atlas",
		}
		dataSig := ui.NewSignal(&data)
		var parentEsc, parentCmdW, parentCopy int

		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			host := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
			host.OnKey(func(ev ui.KeyEvent) bool {
				switch {
				case ev.Mods == 0 && ev.Key == ui.KeyEscape:
					parentEsc++
					return true
				case (ev.Mods == ui.Cmd || ev.Mods == ui.Ctrl) && ev.Key == ui.KeyW:
					parentCmdW++
					return true
				case (ev.Mods == ui.Cmd|ui.Alt || ev.Mods == ui.Ctrl|ui.Alt) && ev.Key == ui.KeyC:
					parentCopy++
					return true
				}
				return false
			})
			host.Children(func() {
				filepanel.Panel(state, dataSig, filepanel.Options{
					Width:        760,
					OnSelectFile: func(string) {},
					OnCloseFile:  func(string) {},
				})
			})
		}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		btn, ok := tt.AccessByRole(ui.RoleButton, "Show or hide file tree")
		if !ok {
			t.Fatal("missing tree toggle button")
		}
		tt.ClickAt(btn.Bounds.Center())
		tt.Frame()

		tt.Key(0, ui.KeyEscape)
		tt.Key(ui.Cmd, ui.KeyW)
		tt.Key(ui.Cmd|ui.Alt, ui.KeyC)
		tt.Frame()
		if parentEsc != 1 || parentCmdW != 1 || parentCopy != 1 {
			t.Fatalf("unhandled Panel shortcuts did not bubble: esc=%d cmdW=%d copy=%d", parentEsc, parentCmdW, parentCopy)
		}
	})

	t.Run("files-narrow-empty-tree-shortcuts-bubble", func(t *testing.T) {
		state := &filepanel.State{}
		defer state.Reset()
		data := filepanel.Data{
			RootPath: "/workspace/atlas",
		}
		dataSig := ui.NewSignal(&data)
		var parentCmdP, parentCmdShiftY int

		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			host := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
			host.OnKey(func(ev ui.KeyEvent) bool {
				switch {
				case (ev.Mods == ui.Cmd || ev.Mods == ui.Ctrl) && ev.Key == ui.KeyP:
					parentCmdP++
					return true
				case (ev.Mods == ui.Cmd|ui.Shift || ev.Mods == ui.Ctrl|ui.Shift) && ev.Key == ui.KeyY:
					parentCmdShiftY++
					return true
				}
				return false
			})
			host.Children(func() {
				filepanel.Panel(state, dataSig, filepanel.Options{
					Width:        360,
					OnSelectFile: func(string) {},
				})
			})
		}, 360, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		var focusBtn ui.AccessInfo
		found := false
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleButton && !n.Disabled && n.Name != "" {
				focusBtn, found = n, true
				break
			}
		}
		if !found {
			t.Fatalf("missing focusable button in empty narrow Panel; access=%+v", tt.AccessAll())
		}
		if err := tt.Focus(focusBtn.Name); err != nil {
			t.Fatal(err)
		}
		tt.Frame()

		tt.Key(ui.Cmd, ui.KeyP)
		tt.Key(ui.Cmd|ui.Shift, ui.KeyY)
		tt.Frame()
		if parentCmdP != 1 || parentCmdShiftY != 1 {
			t.Fatalf("narrow empty Panel swallowed shortcuts: cmdP=%d cmdShiftY=%d", parentCmdP, parentCmdShiftY)
		}

		// Loading a document later must show the document rather than an empty narrow tree overlay.
		next := data
		next.OpenFiles = []string{"README.md"}
		next.Document = &filepanel.Document{
			Path:     "README.md",
			Revision: "r1",
			Content:  "# Loaded doc\n\nVisible content\n",
		}
		dataSig.Set(&next)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "Format"); !ok {
			t.Fatalf("narrow empty shortcuts left stale tree flag blocking loaded document; texts=%v", tt.Texts())
		}
		if tt.HasText("Filter files") {
			t.Fatalf("narrow empty shortcuts opened tree overlay over loaded document; texts=%v", tt.Texts())
		}
	})
}

func TestFilesPreviewTabDoubleClickGuard(t *testing.T) {
	state := &filepanel.State{PreviewTab: true, PreviewPath: "README.md"}
	defer state.Reset()
	data := filepanel.Data{
		Tree:      sampleFilesTree(),
		RootPath:  "/workspace/atlas",
		OpenFiles: []string{"README.md"},
		Document:  &filepanel.Document{Path: "README.md", Revision: "r1", Content: "# Hi\n"},
	}
	dataSig := ui.NewSignal(&data)
	disabled := ui.NewSignal(false)
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		ui.Box().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
			filepanel.Panel(state, dataSig, filepanel.Options{Width: 760})
		})
	}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	if state.PreviewPath != "README.md" {
		t.Fatalf("precondition failed: PreviewPath=%q", state.PreviewPath)
	}
	tab, ok := tt.AccessByRole(ui.RoleTab, "README.md")
	if !ok {
		t.Fatal("missing README.md tab")
	}
	pt := tab.Bounds.Center()
	// 1) Hidden window must not pin preview tab on double-click.
	tt.SetWindowHidden(true)
	tt.ClickCount(pt, 1)
	tt.ClickCount(pt, 2)
	if state.PreviewPath != "README.md" {
		t.Fatalf("hidden preview tab was pinned on double-click: PreviewPath=%q", state.PreviewPath)
	}
	tt.SetWindowHidden(false)
	tt.Frame()
	// 2) Disabled panel must not pin preview tab on double-click.
	disabled.Set(true)
	tt.Frame()
	tt.ClickCount(pt, 1)
	tt.ClickCount(pt, 2)
	if state.PreviewPath != "README.md" {
		t.Fatalf("disabled preview tab was pinned on double-click: PreviewPath=%q", state.PreviewPath)
	}
	// 3) Re-enable and verify double-click still pins normally.
	disabled.Set(false)
	tt.Frame()
	tt.Frame()
	tab, _ = tt.AccessByRole(ui.RoleTab, "README.md")
	pt = tab.Bounds.Center()
	tt.ClickCount(pt, 1)
	tt.ClickCount(pt, 2)
	tt.Frame()
	if state.PreviewPath != "" {
		t.Fatalf("enabled preview tab did not pin on double-click: PreviewPath=%q bounds=%+v", state.PreviewPath, tab.Bounds)
	}
}

func TestFilesImageLightboxSurvivesResize(t *testing.T) {
	var state filepanel.State
	defer state.Reset()
	bmp := solidTestBitmap(400, 240, color.RGBA{R: 60, G: 140, B: 220, A: 255})
	data := ui.NewSignal(&filepanel.Data{
		RootPath:  "/ws",
		OpenFiles: []string{"banner.png"},
		Document: &filepanel.Document{
			Path:  "banner.png",
			Kind:  filepanel.KindImage,
			Image: bmp,
		},
	})
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		filepanel.Panel(&state, data, filepanel.Options{})
	}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Click the image thumbnail (below the Row 1/Row 2 headers) to open the lightbox.
	var thumb ui.AccessInfo
	found := false
	for _, n := range tt.AccessAll() {
		if n.Bounds.Y > 90 && n.Bounds.W > 80 && n.Bounds.H > 80 {
			thumb, found = n, true
			break
		}
	}
	if !found {
		t.Fatalf("missing image thumbnail trigger; access=%+v", tt.AccessAll())
	}
	tt.ClickAt(thumb.Bounds.Center())
	tt.Frame()
	if !state.ImageViewer.IsOpen() {
		t.Fatal("precondition failed: image lightbox did not open")
	}
	var dialogBtn ui.AccessInfo
	foundBtn := false
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleButton && (strings.Contains(strings.ToLower(n.Name), "zoom") || strings.Contains(strings.ToLower(n.Name), "close")) {
			dialogBtn, foundBtn = n, true
			break
		}
	}
	if !foundBtn {
		t.Fatalf("precondition failed: missing lightbox control button; access=%v", tt.Texts())
	}
	if err := tt.Focus(dialogBtn.Name); err != nil {
		t.Fatalf("focus lightbox button %q: %v", dialogBtn.Name, err)
	}
	tt.Frame()
	if !tt.Focused(dialogBtn.Name) {
		t.Fatalf("precondition failed: lightbox button %q not focused", dialogBtn.Name)
	}
	tt.Resize(700, 480)
	tt.Frame()
	tt.Frame()
	if !state.ImageViewer.IsOpen() {
		t.Fatal("resizing window closed open image lightbox")
	}
	if !tt.Focused(dialogBtn.Name) {
		t.Fatalf("resizing window remounted image lightbox and dropped focus from %q", dialogBtn.Name)
	}
}
