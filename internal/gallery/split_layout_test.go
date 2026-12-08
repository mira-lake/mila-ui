package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestResizableNativeInteraction(t *testing.T) {
	for index, id := range resizableIDs {
		t.Run(id, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			route := fmt.Sprintf("#components/Resizable-%02d", index+1)
			s.RestoreBrowserLocation(route)
			tt := ui.NewTester(s.View, 1440, 1000)
			if got := s.BrowserLocation(); got != route {
				t.Fatalf("unexpected form route %q, want %q", got, route)
			}
			d := &s.Layouts.Splits[index]
			before := d.First
			divider, ok := tt.AccessByRole(ui.RoleSplitter, "")
			r := divider.Bounds
			if !ok || divider.Offscreen {
				t.Fatal("visible native divider missing")
			}
			x, y := r.X+r.W/2, r.Y+r.H/2
			dx, dy, back := float32(20), float32(0), ui.KeyLeft
			if index == 1 {
				dx, dy, back = 0, 20, ui.KeyUp
			}
			if index == 5 {
				dx, back = -20, ui.KeyRight
			}
			tt.Press(x, y)
			tt.Move(x+dx, y+dy)
			tt.Release(x+dx, y+dy)
			if d.First <= before {
				t.Fatalf("native pointer did not resize: %v -> %v", before, d.First)
			}
			dragged := d.First
			tt.Key(0, back)
			if d.First >= dragged {
				t.Fatalf("native keyboard did not resize: %v -> %v", dragged, d.First)
			}
			if index == 3 || index == 4 {
				first, second := d.First, d.Second
				tt.Key(0, ui.KeyTab)
				key := ui.KeyRight
				if index == 4 {
					key = ui.KeyDown
				}
				tt.Key(0, key)
				if d.Second <= second || d.First != first {
					t.Fatalf("inner divider did not resize independently: first %v -> %v, second %v -> %v", first, d.First, second, d.Second)
				}
			}
			divider, ok = tt.AccessByRole(ui.RoleSplitter, "")
			if !ok {
				t.Fatal("native divider disappeared after resizing")
			}
			wide := divider.Bounds
			saved := d.First
			tt.SetSize(390, 1000)
			tt.SetSize(1440, 1000)
			if d.First != saved {
				t.Fatal("container resize overwrote user dimension")
			}
			if divider, ok := tt.AccessByRole(ui.RoleSplitter, ""); !ok || divider.Bounds != wide {
				t.Fatalf("restored divider bounds = %+v, want %+v", divider.Bounds, wide)
			}
		})
	}
}

func TestResizableGalleryReopenDuringDrag(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Resizable-06")
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		s.View(c)
	}, 1440, 1000)
	d := &s.Layouts.Splits[5]
	divider, ok := tt.AccessByRole(ui.RoleSplitter, "")
	if !ok || divider.Offscreen {
		t.Fatal("visible native divider missing")
	}
	x, y := divider.Bounds.X+.5, divider.Bounds.Y+divider.Bounds.H/2
	tt.Press(x, y)
	tt.Move(x-20, y)
	if d.First != 200 {
		t.Fatalf("visible drag set B width to %v, want 200", d.First)
	}
	// Model a host presentation change while the pointer is still held.
	d.Mode = split.SplitMain
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSplitter, ""); ok {
		t.Fatal("single-pane form exposed the divider")
	}
	if d.First != 180 {
		t.Fatalf("hiding divider mid-drag did not restore drag-start width: B width=%v, want 180", d.First)
	}
	d.Mode = split.SplitBoth
	tt.Frame()
	if divider, ok := tt.AccessByRole(ui.RoleSplitter, ""); !ok || divider.Focused {
		t.Fatalf("reopened divider present=%v, focused=%v", ok, divider.Focused)
	}
	tt.Move(x-40, y)
	tt.Release(x-50, y)
	if d.First != 180 {
		t.Fatalf("restored form resumed the old drag: B width=%v, want 180", d.First)
	}

	// Commit a fresh drag to 200, verify single-pane toggles keep it, then Reset restores 180.
	divider, _ = tt.AccessByRole(ui.RoleSplitter, "")
	x, y = divider.Bounds.X+.5, divider.Bounds.Y+divider.Bounds.H/2
	tt.Advance(time.Second)
	tt.Press(x, y)
	tt.Move(x-20, y)
	tt.Release(x-20, y)
	if d.First != 200 {
		t.Fatalf("fresh drag did not commit B width 200: got %v", d.First)
	}

	for _, tc := range []struct {
		key  string
		mode split.SplitMode
	}{
		{"OnlyA", split.SplitMain},
		{"OnlyB", split.SplitSide},
		{"Both", split.SplitBoth},
	} {
		mustClick(t, tt, layoutCopy(s.locale, tc.key))
		if _, ok := tt.AccessByRole(ui.RoleSplitter, ""); ok != (tc.mode == split.SplitBoth) || d.Mode != tc.mode || d.First != 200 {
			t.Fatalf("%s: mode=%v, divider present=%v, saved B width=%v", tc.key, d.Mode, ok, d.First)
		}
	}
	mustClick(t, tt, layoutCopy(s.locale, "Reset"))
	if d.First != 180 || d.Mode != split.SplitBoth {
		t.Fatalf("reset left width=%v and mode=%v", d.First, d.Mode)
	}
	tt.Advance(time.Second)
	before := builds
	tt.Advance(2 * time.Second)
	if builds != before || tt.FramePending() {
		t.Fatalf("settled form rebuilt: %d -> %d, pending=%v", before, builds, tt.FramePending())
	}
}

func TestCodeLayoutSwitchesAndNarrowRecovery(t *testing.T) {
	d := newLayoutFamily().Code
	width := float32(1200)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		renderCodeLayout(c, &d, width)
	}, 1200, 600)
	for _, label := range []string{layoutCopy("zh-Hans", "ToggleA"), layoutCopy("zh-Hans", "ToggleC"), layoutCopy("zh-Hans", "ToggleCards")} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if !d.NavigationClosed || !d.ToolClosed || !d.CardsClosed {
		t.Fatal("layout toggles did not close regions")
	}
	if err := tt.Click("02"); err != nil {
		t.Fatal(err)
	}
	if d.ToolID != 1 || d.ToolClosed {
		t.Fatal("C2 did not select and reopen C1")
	}
	width = 338
	tt.SetSize(338, 600)
	tt.Frame()
	if err := tt.Click(layoutCopy("zh-Hans", "ToggleA")); err != nil {
		t.Fatal(err)
	}
	if d.NarrowPane != split.WorkbenchNavigation {
		t.Fatal("narrow A2 not reachable")
	}
	if err := tt.Click("01"); err != nil {
		t.Fatal(err)
	}
	if d.NarrowPane != split.WorkbenchTool {
		t.Fatal("narrow C1 not reachable")
	}
	if err := tt.Click(layoutCopy("zh-Hans", "ToggleCards")); err != nil {
		t.Fatal(err)
	}
	if d.NarrowPane != split.WorkbenchConversation || !d.CompactCards {
		t.Fatal("B2 control did not reveal its conversation owner")
	}
	if err := tt.Click(layoutCopy("zh-Hans", "ShowB")); err != nil {
		t.Fatal(err)
	}
	if d.NarrowPane != split.WorkbenchConversation || d.Navigation != 260 || d.Tool != 340 {
		t.Fatal("narrow return lost saved widths")
	}
}

func TestLayoutGalleryRoutes(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	for _, code := range []string{"Resizable-01", "Resizable-02", "Resizable-03", "Resizable-04", "Resizable-05", "Resizable-06", "shell-layout"} {
		s.RestoreBrowserLocation("#components/" + code)
		tt := ui.NewTester(s.View, 1440, 900)
		tt.Frame()
		if e := catalogEntry(s.Page); e.Legacy || e.sections == nil {
			t.Fatalf("route missing structured form: %s", code)
		}
	}
}

func TestResizableUsageTracksPresentation(t *testing.T) {
	d := newLayoutFamily().Splits[5]
	for mode, name := range []string{"SplitBoth", "SplitMain", "SplitSide"} {
		d.Mode = split.SplitMode(mode)
		code := resizableCode(5, &d)
		if !strings.Contains(code, "Mode: split."+name) {
			t.Fatalf("usage does not match presentation: %s", name)
		}
		d.First += 10
		if resizableCode(5, &d) != code {
			t.Fatal("pointer sizing rewrote unchanged model-bound usage")
		}
	}
}

func BenchmarkShellLayoutSoftware(b *testing.B) {
	d := newLayoutFamily().Code
	tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(theme.Theme(false)); renderCodeLayout(c, &d, 1400) }, 1400, 600)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}

// Rebuildable software-rendered layout evidence and static directory excerpts.
func TestLayoutEvidence(t *testing.T) {
	dir := os.Getenv("MILA_LAYOUT_EVIDENCE")
	if dir == "" {
		t.Skip("explicit layout capture only")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	save := func(tt *ui.Tester, path string) {
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(file, tt.Image()); err != nil {
			file.Close()
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
	}
	for _, dark := range []bool{false, true} {
		mode := "light"
		if dark {
			mode = "dark"
		}
		for index := range resizableIDs {
			d := newLayoutFamily().Splits[index]
			tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(theme.Theme(dark)); renderResizable(c, index, &d, 720) }, 720, 300)
			save(tt, filepath.Join(dir, fmt.Sprintf("%s-resizable-%d.png", mode, index+1)))
			if os.Getenv("MILA_LAYOUT_PREVIEWS") != "" {
				save(tt, fmt.Sprintf("preview-assets/%s-%02d.png", mode, 264+index))
			}
		}
		for _, width := range []int{1400, 900, 390} {
			d := newLayoutFamily().Code
			tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(theme.Theme(dark)); renderCodeLayout(c, &d, float32(width)) }, width, 600)
			save(tt, filepath.Join(dir, fmt.Sprintf("%s-shell-layout-%d.png", mode, width)))
			if width == 1400 && os.Getenv("MILA_LAYOUT_PREVIEWS") != "" {
				save(tt, fmt.Sprintf("preview-assets/%s-270.png", mode))
			}
		}
		for _, width := range []int{1440, 390} {
			s := New()
			s.ComponentsOnly, s.Dark = true, dark
			s.RestoreBrowserLocation("#components/shell-layout")
			tt := ui.NewTester(s.View, width, 900)
			save(tt, filepath.Join(dir, fmt.Sprintf("%s-gallery-%d.png", mode, width)))
			s.Close()
		}
	}
}
