package filepanel_test

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestFilesPanelMultiFileTabsCloseOverflowAndEmptyAutoTree(t *testing.T) {
	state := &filepanel.State{}
	defer state.Reset()
	docs := map[string]*filepanel.Document{
		"README.md":          {Path: "README.md", Revision: "r1", Content: "# Read\n"},
		"docs/guide.md":      {Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
		"src/main.go":        {Path: "src/main.go", Revision: "r1", Content: "package main\n"},
		"src/handler_one.go": {Path: "src/handler_one.go", Revision: "r1", Content: "package main\n"},
		"src/handler_two.go": {Path: "src/handler_two.go", Revision: "r1", Content: "package main\n"},
	}
	openFiles := []string{"README.md", "docs/guide.md", "src/main.go"}
	active := "README.md"
	data := filepanel.Data{
		Tree:      sampleFilesTree(),
		RootPath:  "/workspace/atlas",
		OpenFiles: openFiles,
		Document:  docs[active],
	}
	syncData := func() {
		data.OpenFiles = append([]string(nil), openFiles...)
		data.Document = docs[active]
	}
	closeOne := func(p string) {
		var next []string
		idx := -1
		for i, cur := range openFiles {
			if cur == p {
				idx = i
				continue
			}
			next = append(next, cur)
		}
		openFiles = next
		if active == p {
			if len(openFiles) == 0 {
				active = ""
			} else if idx >= len(openFiles) {
				active = openFiles[len(openFiles)-1]
			} else {
				active = openFiles[idx]
			}
		}
		syncData()
	}
	var promoted []string
	var copied []string
	var emptyEvents []filepanel.Prefs
	prefs := &filepanel.Prefs{}
	opts := filepanel.Options{
		Prefs: prefs,
		OnSelectFile: func(p string) {
			active = p
			syncData()
		},
		OnCloseFile: closeOne,
		OnOpenInTab: func(p string) { promoted = append(promoted, p) },
		OnCopyPath:  func(v string) { copied = append(copied, v) },
		OnPrefsChange: func(next filepanel.Prefs) {
			emptyEvents = append(emptyEvents, next)
		},
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")

	guideTab, ok := tt.AccessByRole(ui.RoleTab, "guide.md")
	if !ok {
		t.Fatal("missing guide.md tab in Row 1")
	}
	tt.ClickAt(ui.Point{X: guideTab.Bounds.X + guideTab.Bounds.W/2, Y: guideTab.Bounds.Y + guideTab.Bounds.H/2})
	tt.Frame()
	if active != "docs/guide.md" || !tt.HasText("docs/guide.md") {
		t.Fatalf("expected docs/guide.md active with full path in Row 2, active=%q", active)
	}

	// Middle-click (button 2) closes main.go tab.
	mainTab, ok := tt.AccessByRole(ui.RoleTab, "main.go")
	if !ok {
		t.Fatal("missing main.go tab")
	}
	mx, my := mainTab.Bounds.X+mainTab.Bounds.W/2, mainTab.Bounds.Y+mainTab.Bounds.H/2
	tt.PressButton(ui.Point{X: mx, Y: my}, 2, 1)
	tt.ReleaseButton(ui.Point{X: mx, Y: my}, 2)
	tt.Frame()
	if len(openFiles) != 2 {
		t.Fatalf("expected middle-click to close main.go, openFiles=%v", openFiles)
	}

	// Tab right-click context menu: Copy > File Name + Close to Right.
	openFiles = []string{"README.md", "docs/guide.md", "src/main.go"}
	syncData()
	state.Refresh()
	tt.Frame()
	guideTab, _ = tt.AccessByRole(ui.RoleTab, "guide.md")
	tt.RightClickAt(ui.Point{X: guideTab.Bounds.X + guideTab.Bounds.W/2, Y: guideTab.Bounds.Y + guideTab.Bounds.H/2})
	tt.Frame()
	if err := tt.Click("Copy"); err != nil {
		t.Fatalf("open tab Copy submenu: %v", err)
	}
	tt.Frame()
	if err := tt.Click("File Name"); err != nil {
		t.Fatalf("click File Name: %v", err)
	}
	tt.Frame()
	if tt.Clipboard() != "guide.md" || len(copied) == 0 || copied[len(copied)-1] != "guide.md" {
		t.Fatalf("clipboard=%q copied=%v, want guide.md", tt.Clipboard(), copied)
	}

	readmeTab, _ := tt.AccessByRole(ui.RoleTab, "README.md")
	tt.RightClickAt(ui.Point{X: readmeTab.Bounds.X + readmeTab.Bounds.W/2, Y: readmeTab.Bounds.Y + readmeTab.Bounds.H/2})
	tt.Frame()
	if err := tt.Click("Close to Right"); err != nil {
		t.Fatalf("click Close to Right: %v", err)
	}
	tt.Frame()
	if len(openFiles) != 1 || openFiles[0] != "README.md" {
		t.Fatalf("Close to Right left openFiles=%v, want [README.md]", openFiles)
	}

	// Tab overflow dropdown when tabs exceed available width.
	openFiles = []string{"README.md", "docs/guide.md", "src/main.go", "src/handler_one.go", "src/handler_two.go"}
	active = "README.md"
	syncData()
	state.Refresh()
	tt.Resize(380, 520)
	tt.Frame()
	tt.Frame()
	ovBtn, ok := tt.AccessByRole(ui.RoleButton, "All open files")
	if !ok {
		t.Fatal("expected overflow dropdown button when tabs exceed strip width")
	}
	tt.ClickAt(ui.Point{X: ovBtn.Bounds.X + ovBtn.Bounds.W/2, Y: ovBtn.Bounds.Y + ovBtn.Bounds.H/2})
	tt.Frame()
	if err := tt.Click("src/handler_two.go"); err != nil {
		t.Fatalf("pick hidden tab from overflow popover: %v", err)
	}
	tt.Frame()
	if active != "src/handler_two.go" {
		t.Fatalf("overflow selection did not activate handler_two.go, active=%q", active)
	}

	// Switch wide, close tree, then close last tab via Cmd+W -> auto-opens docked tree, notifies OnPrefsChange once, & focuses search.
	tt.Resize(760, 520)
	openFiles = []string{"README.md"}
	active = "README.md"
	syncData()
	state.Refresh()
	tt.Frame()
	if err := tt.Click("Show or hide file tree"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !prefs.TreeClosed {
		t.Fatal("expected wide tree closed before closing last tab")
	}
	emptyEvents = nil
	openBtn, _ := tt.AccessByRole(ui.RoleButton, "Open in Tab")
	tt.ClickAt(ui.Point{X: openBtn.Bounds.X + openBtn.Bounds.W/2, Y: openBtn.Bounds.Y + openBtn.Bounds.H/2})
	tt.Frame()
	if len(promoted) != 1 || promoted[0] != "README.md" {
		t.Fatalf("expected Open in Tab callback, got %v", promoted)
	}
	readmeTab, _ = tt.AccessByRole(ui.RoleTab, "README.md")
	tt.ClickAt(ui.Point{X: readmeTab.Bounds.X + readmeTab.Bounds.W/2, Y: readmeTab.Bounds.Y + readmeTab.Bounds.H/2})
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyW)
	tt.Frame()
	tt.Frame()
	if active != "" || data.Document != nil {
		t.Fatalf("Cmd+W did not close last open tab: active=%q", active)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Open in Tab"); ok {
		t.Fatal("Row 2 must be hidden (0 px) in empty state")
	}
	if !tt.HasText("Open files appear here") {
		t.Fatal("missing empty state title after closing last tab")
	}
	if prefs.TreeClosed {
		t.Fatal("entering empty state must auto-open docked tree in wide mode")
	}
	if len(emptyEvents) != 1 || emptyEvents[0].TreeClosed {
		t.Fatalf("empty-state auto-open OnPrefsChange events = %+v, want 1 event with TreeClosed=false", emptyEvents)
	}
	if search, ok := tt.AccessByRole(ui.RoleTextField, "Search files"); !ok || !search.Focused {
		t.Fatalf("entering empty state must focus search input, got ok=%v focused=%v", ok, search.Focused)
	}

	// Reopen a tab while the tree is ALREADY open, then close it -> zero OnPrefsChange events.
	emptyEvents = nil
	openFiles = []string{"README.md"}
	active = "README.md"
	syncData()
	state.Refresh()
	tt.Frame()
	readmeTab, _ = tt.AccessByRole(ui.RoleTab, "README.md")
	tt.ClickAt(ui.Point{X: readmeTab.Bounds.X + readmeTab.Bounds.W/2, Y: readmeTab.Bounds.Y + readmeTab.Bounds.H/2})
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyW)
	tt.Frame()
	tt.Frame()
	if active != "" || data.Document != nil {
		t.Fatalf("second Cmd+W did not close last open tab: active=%q", active)
	}
	if len(emptyEvents) != 0 {
		t.Fatalf("closing last tab with tree already open must emit 0 OnPrefsChange events, got %+v", emptyEvents)
	}
}

func TestFilesPanelReopenLastClosedFile(t *testing.T) {
	for _, width := range []int{340, 760} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			state := &filepanel.State{}
			defer state.Reset()
			data := filepanel.Data{Tree: sampleFilesTree(), RootPath: "/workspace/atlas"}
			const name = "README.md"
			opens := 0
			opts := filepanel.Options{
				OnSelectFile: func(path string) {
					opens++
					data.OpenFiles = []string{path}
					data.Document = &filepanel.Document{Path: path, Revision: "r1", Content: "# Title\n"}
					state.Refresh()
				},
				OnCloseFile: func(path string) {
					if path != name {
						t.Fatalf("closed %q", path)
					}
					data.OpenFiles = nil
					data.Document = nil
					state.Refresh()
				},
			}
			tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, width, 520, "en")
			for attempt := 1; attempt <= 2; attempt++ {
				item, ok := tt.AccessByRole(ui.RoleTreeItem, name)
				if !ok {
					t.Fatal("missing file row")
				}
				tt.ClickAt(ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: item.Bounds.Y + item.Bounds.H/2})
				tt.Frame()
				if opens != attempt || data.Document == nil || data.Document.Path != name {
					t.Fatalf("single click %d opened the file %d times", attempt, opens)
				}
				if attempt == 1 {
					if err := tt.Click("Close: " + name); err != nil {
						t.Fatal(err)
					}
					tt.Frame()
					tt.Advance(time.Second)
					if data.Document != nil {
						t.Fatal("last file still open")
					}
				}
			}
		})
	}
}

func TestFilesPanelPreviewTabOffByDefaultAndPinning(t *testing.T) {
	state := &filepanel.State{}
	defer state.Reset()
	if state.PreviewTab {
		t.Fatal("PreviewTab must default to false (OFF)")
	}
	docs := map[string]*filepanel.Document{
		"README.md":     {Path: "README.md", Revision: "r1", Content: "# Read\n"},
		"docs/guide.md": {Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
		"docs/notes.md": {Path: "docs/notes.md", Revision: "r1", Content: "# Notes\n"},
	}
	openFiles := []string{"README.md"}
	active := "README.md"
	data := filepanel.Data{
		Tree:      sampleFilesTree(),
		RootPath:  "/workspace/atlas",
		OpenFiles: openFiles,
		Document:  docs[active],
	}
	syncData := func() {
		data.OpenFiles = append([]string(nil), openFiles...)
		data.Document = docs[active]
	}
	opts := filepanel.Options{
		Width: 760,
		OnSelectFile: func(p string) {
			found := false
			for _, cur := range openFiles {
				if cur == p {
					found = true
					break
				}
			}
			if !found {
				openFiles = append(openFiles, p)
			}
			active = p
			syncData()
		},
		OnCloseFile: func(p string) {
			var next []string
			for _, cur := range openFiles {
				if cur != p {
					next = append(next, cur)
				}
			}
			openFiles = next
			syncData()
		},
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")

	// Default (PreviewTab OFF): clicking guide.md then notes.md keeps all 3 normal tabs open.
	if err := tt.Click("guide.md"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("notes.md"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(openFiles) != 3 || state.PreviewPath != "" {
		t.Fatalf("with PreviewTab OFF expected 3 pinned tabs and empty PreviewPath, got open=%v preview=%q", openFiles, state.PreviewPath)
	}

	// Reset to [README.md], enable PreviewTab via options menu.
	openFiles = []string{"README.md"}
	active = "README.md"
	syncData()
	state.Refresh()
	tt.Frame()
	if err := tt.Click("File view options"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Preview tab"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !state.PreviewTab {
		t.Fatal("expected PreviewTab toggled ON via options menu")
	}

	// Single-clicking guide.md opens preview slot; single-clicking notes.md replaces guide.md.
	if err := tt.Click("guide.md"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if state.PreviewPath != "docs/guide.md" || len(openFiles) != 2 {
		t.Fatalf("expected docs/guide.md in preview slot, got open=%v preview=%q", openFiles, state.PreviewPath)
	}
	if err := tt.Click("notes.md"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if state.PreviewPath != "docs/notes.md" || len(openFiles) != 2 || openFiles[1] != "docs/notes.md" {
		t.Fatalf("expected notes.md to replace guide.md preview slot, got open=%v preview=%q", openFiles, state.PreviewPath)
	}

	// Editing the preview document pins it automatically.
	state.Markdown.Document().InsertText("pinned ")
	tt.Frame()
	if state.PreviewPath != "" {
		t.Fatalf("editing preview document should pin it, got PreviewPath=%q", state.PreviewPath)
	}
}

func TestFilesPanelCopyPathSubmenuAndShortcuts(t *testing.T) {
	state := &filepanel.State{}
	defer state.Reset()
	data := filepanel.Data{
		Tree:     sampleFilesTree(),
		RootPath: "/workspace/atlas",
		Document: &filepanel.Document{Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
	}
	var copied []string
	opts := filepanel.Options{
		Width:      760,
		OnCopyPath: func(v string) { copied = append(copied, v) },
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")

	tab, _ := tt.AccessByRole(ui.RoleTab, "guide.md")
	tt.ClickAt(ui.Point{X: tab.Bounds.X + tab.Bounds.W/2, Y: tab.Bounds.Y + tab.Bounds.H/2})
	tt.Frame()

	tt.Key(ui.Cmd|ui.Alt, ui.KeyC)
	tt.Frame()
	if tt.Clipboard() != "/workspace/atlas/docs/guide.md" {
		t.Fatalf("Cmd+Alt+C clipboard = %q, want /workspace/atlas/docs/guide.md", tt.Clipboard())
	}
	tt.Key(ui.Cmd|ui.Shift|ui.Alt, ui.KeyC)
	tt.Frame()
	if tt.Clipboard() != "docs/guide.md" {
		t.Fatalf("Cmd+Shift+Alt+C clipboard = %q, want docs/guide.md", tt.Clipboard())
	}

	// Row 2 displays the relative path visually while preserving the full absolute
	// path as accessible name, tooltip, and single-click copy payload.
	if !tt.HasExactText("docs/guide.md") || !tt.HasText("/workspace/atlas/docs/guide.md") {
		t.Fatalf("expected Row 2 to display relative path with full accessible path, got texts=%v", tt.Texts())
	}
	if err := tt.Click("/workspace/atlas/docs/guide.md"); err != nil {
		t.Fatalf("single-click Row 2 absolute path: %v", err)
	}
	tt.Frame()
	if tt.Clipboard() != "/workspace/atlas/docs/guide.md" {
		t.Fatalf("Row 2 click-to-copy = %q, want /workspace/atlas/docs/guide.md", tt.Clipboard())
	}

	// Row 2 full path right-click context menu: Copy > Absolute Path.
	if err := tt.RightClick("/workspace/atlas/docs/guide.md"); err != nil {
		t.Fatalf("right-click Row 2 path: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Copy"); err != nil {
		t.Fatalf("open Row 2 Copy submenu: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Absolute Path"); err != nil {
		t.Fatalf("click Row 2 Absolute Path: %v", err)
	}
	tt.Frame()
	if tt.Clipboard() != "/workspace/atlas/docs/guide.md" {
		t.Fatalf("Row 2 Copy > Absolute Path = %q", tt.Clipboard())
	}

	// Options menu Copy > File Name.
	if err := tt.Click("File view options"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Copy"); err != nil {
		t.Fatalf("open options Copy submenu: %v", err)
	}
	tt.Frame()
	if err := tt.Click("File Name"); err != nil {
		t.Fatalf("click options File Name: %v", err)
	}
	tt.Frame()
	if tt.Clipboard() != "guide.md" {
		t.Fatalf("options Copy > File Name = %q", tt.Clipboard())
	}

	// Empty RootPath falls back cleanly to relative path.
	data.RootPath = ""
	state.Refresh()
	tt.Frame()
	tt.ClickAt(ui.Point{X: tab.Bounds.X + tab.Bounds.W/2, Y: tab.Bounds.Y + tab.Bounds.H/2})
	tt.Frame()
	tt.Key(ui.Cmd|ui.Alt, ui.KeyC)
	tt.Frame()
	if tt.Clipboard() != "docs/guide.md" {
		t.Fatalf("empty RootPath fallback = %q, want docs/guide.md", tt.Clipboard())
	}
	if len(copied) != 6 {
		t.Fatalf("expected 6 OnCopyPath callbacks, got %d (%v)", len(copied), copied)
	}
}

func TestFilesPanelCmdWWithBatchCloseOnly(t *testing.T) {
	state := &filepanel.State{
		PreviewTab:  true,
		PreviewPath: "docs/guide.md",
	}
	defer state.Reset()

	openFiles := []string{"README.md", "docs/guide.md"}
	data := filepanel.Data{
		Tree:      sampleFilesTree(),
		OpenFiles: openFiles,
		Document:  &filepanel.Document{Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
	}
	var closed []string
	opts := filepanel.Options{
		Width: 760,
		// Only OnCloseFiles (batch) is wired; OnCloseFile is intentionally nil.
		OnCloseFiles: func(paths []string) {
			closed = append([]string(nil), paths...)
		},
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")

	tab, ok := tt.AccessByRole(ui.RoleTab, "guide.md")
	if !ok {
		t.Fatal("missing guide.md tab")
	}
	tt.ClickAt(ui.Point{X: tab.Bounds.X + tab.Bounds.W/2, Y: tab.Bounds.Y + tab.Bounds.H/2})
	tt.Frame()

	tt.Key(ui.Cmd, ui.KeyW)
	tt.Frame()

	if len(closed) != 1 || closed[0] != "docs/guide.md" {
		t.Fatalf("Cmd+W with OnCloseFiles-only closed = %v, want [docs/guide.md]", closed)
	}
	if state.PreviewPath != "" {
		t.Fatalf("Cmd+W did not clear PreviewPath, got %q", state.PreviewPath)
	}
}

func TestFilesPanelRTLSplitterStaysPhysicallyAligned(t *testing.T) {
	const panelW = float32(760)
	for _, tc := range []struct {
		name     string
		pos      filepanel.TreePosition
		wantSeam float32
		dragDX   float32 // physical drag delta that should widen the docked tree
		widenKey ui.Key
	}{
		{name: "left-docked", pos: filepanel.TreeLeft, wantSeam: 220, dragDX: 30, widenKey: ui.KeyRight},
		{name: "right-docked", pos: filepanel.TreeRight, wantSeam: panelW - 220, dragDX: -30, widenKey: ui.KeyLeft},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &filepanel.State{}
			defer state.Reset()
			prefs := filepanel.Prefs{
				TreePosition: tc.pos,
				TreeWidth:    220,
			}
			data := filepanel.Data{
				Tree:      sampleFilesTree(),
				OpenFiles: []string{"README.md"},
				Document:  &filepanel.Document{Path: "README.md", Revision: "r1", Content: "# Hello\n"},
			}
			opts := filepanel.Options{
				Width: panelW,
				Prefs: &prefs,
			}
			tt := newFilesTester(t, state, &data, &opts, theme.AppearanceDark, int(panelW), 600, "en")
			tt.SetDirection(ui.RightToLeft)
			tt.Frame()
			tt.Frame()

			splitter, ok := tt.AccessByRole(ui.RoleSplitter, "")
			if !ok {
				t.Fatal("missing docked files splitter in RTL")
			}
			cx := splitter.Bounds.X + splitter.Bounds.W/2
			cy := splitter.Bounds.Y + splitter.Bounds.H/2
			if math.Abs(float64(cx-tc.wantSeam)) > 1.5 {
				t.Fatalf("RTL %s splitter center=%.1f, want %.1f (bounds=%+v)", tc.name, cx, tc.wantSeam, splitter.Bounds)
			}

			// Dragging in the physical widening direction increases TreeWidth.
			tt.Press(ui.Point{X: cx, Y: cy}, 0)
			tt.MoveTo(ui.Point{X: cx + tc.dragDX, Y: cy})
			tt.Release(ui.Point{X: cx + tc.dragDX, Y: cy})
			tt.Frame()
			if math.Abs(float64(prefs.TreeWidth-250)) > 1 {
				t.Fatalf("RTL %s drag width=%.1f, want 250", tc.name, prefs.TreeWidth)
			}

			// Keyboard arrow in the physical widening direction increases TreeWidth further.
			splitter, _ = tt.AccessByRole(ui.RoleSplitter, "")
			beforeKey := prefs.TreeWidth
			tt.ClickAt(ui.Point{X: splitter.Bounds.X + splitter.Bounds.W/2, Y: splitter.Bounds.Y + splitter.Bounds.H/2})
			tt.Frame()
			tt.Key(0, tc.widenKey)
			tt.Frame()
			if prefs.TreeWidth <= beforeKey {
				t.Fatalf("RTL %s widen key did not increase TreeWidth: before=%.1f after=%.1f", tc.name, beforeKey, prefs.TreeWidth)
			}
		})
	}
}

func TestFilesPanelExplicitReduceMotionStopsLoadingTreeSpinner(t *testing.T) {
	makeTree := func() []*filetree.FileNode {
		return []*filetree.FileNode{
			{
				ID:        "dir-loading",
				Name:      "loading-dir",
				Path:      "loading-dir",
				Directory: true,
				Loading:   true,
			},
			{
				ID:   "readme",
				Name: "README.md",
				Path: "README.md",
			},
		}
	}

	// Control case: system ReduceMotion=false and host ReduceMotion=false spins.
	t.Run("animated-when-allowed", func(t *testing.T) {
		state := &filepanel.State{}
		defer state.Reset()
		data := filepanel.Data{
			RootPath: "/workspace/repo",
			Tree:     makeTree(),
			Document: &filepanel.Document{Path: "README.md", Revision: "r1", Content: "# Hello\n"},
		}
		opts := filepanel.Options{
			Width: 760,
		}
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			filepanel.Panel(state, ui.NewSignal(&data), opts)
		}, 760, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: false}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		if !tt.FrameRequested() && tt.Timers() == 0 {
			t.Fatal("expected the loading directory spinner to schedule a repaint")
		}
		before := slices.Clone(tt.Image().Pix)
		tt.Advance(250 * time.Millisecond)
		if slices.Equal(before, tt.Image().Pix) {
			t.Fatal("loading indicator did not animate")
		}
	})

	// Explicit override: system ReduceMotion=false, host ReduceMotion=true must not spin.
	t.Run("static-when-host-reduces-motion", func(t *testing.T) {
		state := &filepanel.State{}
		defer state.Reset()
		data := filepanel.Data{
			RootPath: "/workspace/repo",
			Tree:     makeTree(),
			Document: &filepanel.Document{Path: "README.md", Revision: "r1", Content: "# Hello\n"},
		}
		opts := filepanel.Options{
			Width: 760,
		}
		builds := 0
		tt := panelTester(t, func() {
			builds++
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			motion.Adopt(motion.Policy{ReduceMotion: true})
			filepanel.Panel(state, ui.NewSignal(&data), opts)
		}, 760, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: false}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		if tt.FrameRequested() {
			t.Fatal("expected zero pending animation frames when reduced motion is enabled")
		}
		before := builds
		tt.Advance(250 * time.Millisecond)
		if builds != before {
			t.Fatalf("unexpected animation rebuilds under explicit ReduceMotion: %d", builds-before)
		}
	})
}

func makeLargeFilesTree(dirCount, filesPerDir int) ([]*filetree.FileNode, *filetree.FileNode) {
	dirs := make([]*filetree.FileNode, 0, dirCount)
	var deepLeaf *filetree.FileNode
	for d := range dirCount {
		dirPath := fmt.Sprintf("pkg/mod_%03d", d)
		children := make([]*filetree.FileNode, 0, filesPerDir)
		for f := range filesPerDir {
			filePath := fmt.Sprintf("%s/file_%03d.go", dirPath, f)
			node := &filetree.FileNode{
				ID:     filePath,
				Name:   fmt.Sprintf("file_%03d.go", f),
				Path:   filePath,
				Loaded: true,
			}
			children = append(children, node)
			if d == dirCount-1 && f == filesPerDir-1 {
				deepLeaf = node
			}
		}
		dirs = append(dirs, &filetree.FileNode{
			ID:        dirPath,
			Name:      fmt.Sprintf("mod_%03d", d),
			Path:      dirPath,
			Directory: true,
			Loaded:    true,
			Expanded:  d == 0,
			Children:  children,
		})
	}
	root := &filetree.FileNode{
		ID:        "pkg",
		Name:      "pkg",
		Path:      "pkg",
		Directory: true,
		Loaded:    true,
		Expanded:  true,
		Children:  dirs,
	}
	return []*filetree.FileNode{root}, deepLeaf
}

func TestFilesPanelLargeTreeInPlaceMutationDetected(t *testing.T) {
	// 1 root + 99 directories + 9,900 files = 10,000 nodes.
	tree, deepLeaf := makeLargeFilesTree(99, 100)
	state := &filepanel.State{}
	defer state.Reset()
	prefs := filepanel.Prefs{}
	data := filepanel.Data{
		RootPath: "/workspace/large",
		Tree:     tree,
		Document: &filepanel.Document{Path: "pkg/mod_000/file_000.go", Revision: "r1", Content: "package mod000\n"},
	}
	opts := filepanel.Options{
		Prefs: &prefs,
		Width: 760,
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceDark, 760, 600, "en")
	// Warm hit frame.
	tt.Frame()

	// Mutate the deepest leaf in place without changing slice headers or pointers.
	deepLeaf.Modified = true
	deepLeaf.Status = "M"
	deepLeaf.Name = "mutated_leaf.go"
	state.Refresh()
	tt.Frame()

	// Assert the synced public tree updated immediately before toggling any filter.
	var findNode func([]*filetree.FileNode, string) *filetree.FileNode
	findNode = func(nodes []*filetree.FileNode, id string) *filetree.FileNode {
		for _, n := range nodes {
			if n == nil {
				continue
			}
			if n.ID == id {
				return n
			}
			if found := findNode(n.Children, id); found != nil {
				return found
			}
		}
		return nil
	}
	synced := findNode(state.Tree.Nodes, deepLeaf.ID)
	if synced == nil {
		t.Fatalf("missing mutated leaf %q in state.Tree.Nodes", deepLeaf.ID)
	}
	if synced.Name != "mutated_leaf.go" || !synced.Modified || synced.Status != "M" {
		t.Fatalf("in-place mutation not reflected after Frame(): name=%q modified=%v status=%q",
			synced.Name, synced.Modified, synced.Status)
	}

	// Separately verify the changed-only filter surfaces the updated leaf.
	prefs.FilterChangedOnly = true
	state.Refresh()
	tt.Frame()
	if !tt.HasText("mutated_leaf.go") {
		t.Fatal("changed-only filter did not display mutated leaf")
	}
}

func TestFilesPanelTreeSigDetectsEffectiveParentChange(t *testing.T) {
	cases := []struct {
		name         string
		initialChild func(a, b *filetree.FileNode) *filetree.FileNode
	}{
		{
			name:         "self-cycle-to-child",
			initialChild: func(a, _ *filetree.FileNode) *filetree.FileNode { return a },
		},
		{
			name:         "nil-child-to-child",
			initialChild: func(_, _ *filetree.FileNode) *filetree.FileNode { return nil },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			nodeA := &filetree.FileNode{
				ID:        "dir-a",
				Name:      "dir-a",
				Path:      "dir-a",
				Directory: true,
				Loaded:    true,
				Expanded:  true,
			}
			nodeB := &filetree.FileNode{
				ID:     "leaf-b",
				Name:   "leaf.go",
				Path:   "leaf.go",
				Loaded: true,
			}
			nodeA.Children = []*filetree.FileNode{tc.initialChild(nodeA, nodeB)}

			state := &filepanel.State{}
			defer state.Reset()
			prefs := filepanel.Prefs{}
			data := filepanel.Data{
				RootPath: "/workspace/repo",
				Tree:     []*filetree.FileNode{nodeA, nodeB},
				Document: &filepanel.Document{Path: "leaf.go", Revision: "r1", Content: "package main\n"},
			}
			opts := filepanel.Options{
				Prefs: &prefs,
				Width: 760,
			}
			tt := newFilesTester(t, state, &data, &opts, theme.AppearanceDark, 760, 560, "en")

			// Initial projection: nodeB is at root alongside nodeA (nodeA has 0 cloned children).
			if len(state.Tree.Nodes) != 2 || len(state.Tree.Nodes[0].Children) != 0 {
				t.Fatalf("unexpected initial projection: roots=%d dirA.children=%d",
					len(state.Tree.Nodes), len(state.Tree.Nodes[0].Children))
			}

			// Reparent nodeB under nodeA while keeping root slice [nodeA, nodeB]
			// and childCount [1, 0] unchanged.
			nodeA.Children[0] = nodeB
			state.Refresh()
			tt.Frame()

			if len(state.Tree.Nodes) != 1 || len(state.Tree.Nodes[0].Children) != 1 || state.Tree.Nodes[0].Children[0].ID != "leaf-b" {
				t.Fatalf("effective parent change was missed by warm-hit signature: roots=%d dirA.children=%d",
					len(state.Tree.Nodes), len(state.Tree.Nodes[0].Children))
			}
		})
	}
}

func TestFilesPanelHeaderPathMenuClosesOnSourceAndRootSwap(t *testing.T) {
	state := &filepanel.State{}
	defer state.Reset()

	data := filepanel.Data{
		RootPath: "/workspace/root-a",
		Tree:     sampleFilesTree(),
		Document: &filepanel.Document{Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
	}
	var copied []string
	opts := filepanel.Options{
		Width:       760,
		OnCopyPath:  func(v string) { copied = append(copied, v) },
		OnOpenInTab: func(string) {},
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceDark, 760, 560, "en")

	// 1. Open right-click path menu on doc A, then switch to doc B: menu must close cleanly.
	if err := tt.RightClick("/workspace/root-a/docs/guide.md"); err != nil {
		t.Fatalf("right-click doc A path: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Open in Tab"); !ok {
		t.Fatal("expected path context menu open for doc A")
	}
	data.Document = &filepanel.Document{Path: "README.md", Revision: "r1", Content: "# Readme\n"}
	state.Refresh()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Open in Tab"); ok {
		t.Fatal("switching document must dismiss open path context menu")
	}

	// 2. Open right-click path menu on README.md under root-a, then swap RootPath to root-b
	// while keeping identical relative Document.Path: menu must close cleanly.
	if err := tt.RightClick("/workspace/root-a/README.md"); err != nil {
		t.Fatalf("right-click README.md path: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Open in Tab"); !ok {
		t.Fatal("expected path context menu open for root-a README.md")
	}
	data.RootPath = "/workspace/root-b"
	state.Refresh()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Open in Tab"); ok {
		t.Fatal("swapping workspace RootPath with identical relative Document.Path must dismiss open path context menu")
	}
	if len(copied) != 0 {
		t.Fatalf("unexpected OnCopyPath calls: %v", copied)
	}
}

func TestFilesPanelHeaderPathClickCopyNotifiesOnlyOnSuccess(t *testing.T) {
	state := &filepanel.State{}
	defer state.Reset()

	data := filepanel.Data{
		RootPath: "/workspace/demo",
		Tree:     sampleFilesTree(),
		Document: &filepanel.Document{Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
	}
	var copied []string
	opts := filepanel.Options{
		Width:      760,
		OnCopyPath: func(v string) { copied = append(copied, v) },
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceDark, 760, 560, "en")

	// Refused clipboard write must not fire OnCopyPath.
	tt.FailClipboard(errors.New("clipboard refused"))
	if err := tt.Click("/workspace/demo/docs/guide.md"); err != nil {
		t.Fatalf("click header path with failing clipboard: %v", err)
	}
	tt.Frame()
	if len(copied) != 0 {
		t.Fatalf("OnCopyPath fired on refused clipboard write: %v", copied)
	}

	// Retry once clipboard succeeds fires OnCopyPath once with resolved absolute path.
	tt.FailClipboard(nil)
	if err := tt.Click("/workspace/demo/docs/guide.md"); err != nil {
		t.Fatalf("retry header path copy: %v", err)
	}
	tt.Frame()
	if len(copied) != 1 || copied[0] != "/workspace/demo/docs/guide.md" {
		t.Fatalf("OnCopyPath after retry = %v, want [/workspace/demo/docs/guide.md]", copied)
	}
	if got := tt.Clipboard(); got != "/workspace/demo/docs/guide.md" {
		t.Fatalf("clipboard = %q, want /workspace/demo/docs/guide.md", got)
	}
}

func TestFileSearchEnter(t *testing.T) {
	for _, down := range []bool{false, true} {
		var st filepanel.State
		selected := ""
		node := &filetree.FileNode{ID: "m", Name: "matrix.md", Path: "docs/matrix.md"}
		data := filepanel.Data{Tree: []*filetree.FileNode{{ID: "docs", Name: "docs", Path: "docs", Directory: true, Loaded: true, Expanded: true, Children: []*filetree.FileNode{node}}}}
		tt := newFilesTester(t, &st, &data, &filepanel.Options{OnSelectFile: func(p string) { selected = p }}, theme.AppearanceLight, 900, 540, "en")
		if err := tt.Click("Search files"); err != nil {
			t.Fatal(err)
		}
		tt.Type("matr")
		tt.Frame()
		if down {
			tt.Key(0, ui.KeyDown)
			tt.Frame()
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if selected != node.Path {
			t.Errorf("down %v: selected %q", down, selected)
		}
	}
}

func TestSearchRevisitsSelectedRow(t *testing.T) {
	var st filepanel.State
	var selected string
	data := filepanel.Data{}
	for i := range 80 {
		name := fmt.Sprintf("file%02d.go", i)
		data.Tree = append(data.Tree, &filetree.FileNode{ID: name, Name: name, Path: name})
	}
	tt := newFilesTester(t, &st, &data, &filepanel.Options{OnSelectFile: func(p string) { selected = p }}, theme.AppearanceLight, 900, 540, "en")
	if err := tt.Click("Search files"); err != nil {
		t.Fatal(err)
	}
	tt.Type("file")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if st.Tree.Selected != "file00.go" {
		t.Fatalf("initial selection %q", st.Tree.Selected)
	}
	if err := tt.Click("Search files"); err != nil {
		t.Fatal(err)
	}
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "file00.go")
	if !ok {
		t.Fatal("missing initial row")
	}
	visible := func() bool {
		row, ok := tt.AccessByRole(ui.RoleTreeItem, "file00.go")
		return ok && !row.Offscreen && !row.Bounds.Empty()
	}
	tt.Scroll(row.Bounds.Center(), 0, 1200)
	tt.Advance(time.Second)
	if visible() {
		t.Fatal("initial scroll did not move the outline")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !visible() || selected != "file01.go" {
		t.Errorf("first result visible %t, opened %q", visible(), selected)
	}
}
