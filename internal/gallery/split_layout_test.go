package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestResizableNativeInteraction(t *testing.T) {
	for index := range resizableIDs {
		t.Run(resizableIDs[index], func(t *testing.T) {
			d := newLayoutFamily().Splits[index]
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				renderResizable(c, index, &d, 720)
			}, 720, 360)
			before := d.First
			divider, ok := tt.AccessByRole(ui.RoleSplitter, "")
			r := divider.Bounds
			if !ok {
				t.Fatal("native divider missing")
			}
			tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
			key := ui.KeyRight
			if index == 1 {
				key = ui.KeyDown
			}
			if index == 5 {
				key = ui.KeyLeft
			}
			tt.Key(0, key)
			if d.First <= before {
				t.Fatalf("native keyboard did not resize: %v -> %v", before, d.First)
			}
			saved := d.First
			tt.SetSize(390, 360)
			tt.Frame()
			tt.SetSize(720, 360)
			tt.Frame()
			if d.First != saved {
				t.Fatal("container resize overwrote user dimension")
			}
		})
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
	if d.NarrowPane != split.WorkbenchConversation || d.Navigation != 220 || d.Tool != 320 {
		t.Fatal("narrow return lost saved widths")
	}
}

func TestLayoutGalleryRoutes(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	for _, code := range []string{"Resizable-01", "Resizable-02", "Resizable-03", "Resizable-04", "Resizable-05", "Resizable-06", "mila-code-03"} {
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
			save(tt, filepath.Join(dir, fmt.Sprintf("%s-mila-code-03-%d.png", mode, width)))
			if width == 1400 && os.Getenv("MILA_LAYOUT_PREVIEWS") != "" {
				save(tt, fmt.Sprintf("preview-assets/%s-270.png", mode))
			}
		}
		for _, width := range []int{1440, 390} {
			s := New()
			s.ComponentsOnly, s.Dark = true, dark
			s.RestoreBrowserLocation("#components/mila-code-03")
			tt := ui.NewTester(s.View, width, 900)
			save(tt, filepath.Join(dir, fmt.Sprintf("%s-gallery-%d.png", mode, width)))
			s.Close()
		}
	}
}
