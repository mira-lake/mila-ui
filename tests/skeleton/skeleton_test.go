package skeleton_test

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/skeleton"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestGroupNamesFocusAndHostReplacement(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		loaded := false
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Width(280).Children(func() {
				ui.Button(c, "Before")
				if loaded {
					ui.Row(c).FillWidth().Height(84).Role(ui.RoleGroup).Label("Report").Children(func() { ui.Text(c, "Accepted content") })
				} else {
					skeleton.Group(c, "", func() {
						ui.Row(c).FillWidth().Height(84).Gap(12).Children(func() {
							skeleton.Circle(c, 40, skeleton.Style{})
							skeleton.Paragraph(c, skeleton.ParagraphOptions{})
						})
					})
				}
				ui.Button(c, "After")
			})
		}, 300, 250)
		tt.SetLocale(locale)
		name := "正在加载内容"
		if locale == "en" {
			name = "Loading content"
		}
		status, ok := tt.AccessByRole(ui.RoleStatus, name)
		if !ok || status.Focusable || status.Bounds.W != 280 || status.Bounds.H != 84 {
			t.Fatalf("invalid loading semantics or slot: %+v", status)
		}
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Before") {
			t.Fatal("missing first focus stop")
		}
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("After") {
			t.Fatal("placeholder inserted a Tab stop")
		}
		tt.Advance(4 * time.Second)
		if loaded || tt.HasText("Accepted content") {
			t.Fatal("animation completed host work")
		}
		loaded = true
		tt.Frame()
		real, ok := tt.AccessByRole(ui.RoleGroup, "Report")
		if !ok || real.Bounds != status.Bounds || !tt.Focused("After") {
			t.Fatalf("replacement moved slot or focus: %+v -> %+v", status.Bounds, real.Bounds)
		}
		if _, ok := tt.AccessByRole(ui.RoleStatus, name); ok {
			t.Fatal("stale loading status after replacement")
		}
		tt.Advance(time.Second)
		if tt.FramePending() {
			t.Fatal("removed skeleton kept rebuilding")
		}
		loaded = false
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleStatus, name); !ok {
			t.Fatal("remounted loading status disappeared")
		}
	}
}

func TestMotionOnlyPaintsAndReducedMotionFreezes(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, animation := range []skeleton.Animation{skeleton.Pulse, skeleton.Shimmer} {
			t.Run(fmt.Sprintf("dark=%t/animation=%d", dark, animation), func(t *testing.T) {
				style, builds := skeleton.Style{Animation: animation}, 0
				hidden, removed := false, false
				tt := ui.NewTester(func(c *ui.Context) {
					builds++
					c.SetTheme(theme.Theme(dark))
					ui.Column(c).Width(240).Hidden(hidden).Children(func() {
						if !removed {
							skeleton.Group(c, "Loading report", func() {
								skeleton.Block(c, skeleton.BlockOptions{Style: style, Height: 18, Radius: 4})
								skeleton.Paragraph(c, skeleton.ParagraphOptions{Style: style})
							})
						}
					})
				}, 260, 140)
				initial, before := bytes.Clone(tt.Image().Pix), builds
				changed := false
				for range 5 {
					tt.Advance(100 * time.Millisecond)
					changed = changed || !bytes.Equal(initial, tt.Image().Pix)
				}
				if !changed || builds != before {
					t.Fatalf("motion must change pixels without rebuilding: %d -> %d", before, builds)
				}
				style.ReduceMotion = true
				tt.Frame()
				assertStill(t, tt, &builds)
				style.ReduceMotion = false
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				assertStill(t, tt, &builds)
				tt.SetPreferences(ui.Preferences{})
				hidden = true
				tt.Frame()
				assertStill(t, tt, &builds)
				hidden, removed = false, true
				tt.Frame()
				assertStill(t, tt, &builds)
			})
		}
	}
}

func assertStill(t *testing.T, tt *ui.Tester, builds *int) {
	t.Helper()
	initial, before := bytes.Clone(tt.Image().Pix), *builds
	tt.Advance(time.Second)
	if !bytes.Equal(initial, tt.Image().Pix) || *builds != before || tt.FramePending() {
		t.Fatal("still/hidden/removed placeholder kept changing or rebuilding")
	}
}

func TestParagraphGeometryReadingDirectionAndNeutralTheme(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, rtl := range []bool{false, true} {
			for _, width := range []int{140, 320} {
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					direction := ui.LeftToRight
					if rtl {
						direction = ui.RightToLeft
					}
					ui.Column(c).Width(float32(width)).Direction(direction).Children(func() {
						skeleton.Group(c, "Text", func() {
							skeleton.Paragraph(c, skeleton.ParagraphOptions{Style: skeleton.Style{Animation: skeleton.Static}, Lines: 3, LineHeight: 14, Gap: 10, LastLineWidth: .5})
						})
					})
				}, width, 100)
				status, ok := tt.AccessByRole(ui.RoleStatus, "Text")
				if !ok || status.Bounds.W != float32(width) || status.Bounds.H != 62 {
					t.Fatalf("paragraph geometry: %+v", status.Bounds)
				}
				img := tt.Image()
				background := img.RGBAAt(width/2, 90)
				if img.RGBAAt(width/2, 7) == background || img.RGBAAt(width/2, 19) != background {
					t.Fatal("text line or gap did not paint in its reserved slot")
				}
				left, right := img.RGBAAt(width/4, 55), img.RGBAAt(width*3/4, 55)
				if rtl {
					left, right = right, left
				}
				if left == background || right != background {
					t.Fatal("short final line ignored reading direction")
				}
				if dark && left.R > 100 || !dark && left.R < 180 {
					t.Fatalf("placeholder is too strong for its theme: %v", left)
				}
			}
		}
	}
}

func TestStaticShapesDefaultsAndOffscreenLifetime(t *testing.T) {
	for _, animation := range []skeleton.Animation{skeleton.Static, 255} {
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			ui.Column(c).Width(160).Gap(4).Children(func() {
				skeleton.Circle(c, 0, skeleton.Style{Animation: animation})
				skeleton.Block(c, skeleton.BlockOptions{Style: skeleton.Style{Animation: animation}, Radius: 1000})
			})
		}, 180, 140)
		assertStill(t, tt, &builds)
		img := tt.Image()
		if img.RGBAAt(20, 20) == (color.RGBA{}) || img.RGBAAt(0, 0) == img.RGBAAt(20, 20) {
			t.Fatal("circle lost rounded geometry")
		}
	}
	builds, paints := 0, 0
	offscreen := true
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Width(200).Children(func() {
			if offscreen {
				ui.Box(c).Height(300).Shrink(0)
			}
			skeleton.Block(c, skeleton.BlockOptions{Height: 30}).Shrink(0).DrawOver(func(*ui.Painter, ui.Rect) { paints++ })
		})
	}, 220, 100)
	assertStill(t, tt, &builds)
	if paints != 0 {
		t.Fatal("offscreen skeleton was painted")
	}
	offscreen = false
	tt.Frame()
	initial := bytes.Clone(tt.Image().Pix)
	changed := false
	for range 5 {
		tt.Advance(100 * time.Millisecond)
		changed = changed || !bytes.Equal(initial, tt.Image().Pix)
	}
	if !changed {
		t.Fatal("visible skeleton failed to resume animation")
	}
	// Invalid dimensions fall back before reaching native layout or paint.
	ui.NewTester(func(c *ui.Context) {
		skeleton.Group(c, "Invalid dimensions", func() {
			skeleton.Block(c, skeleton.BlockOptions{Width: float32(math.Inf(1)), Height: float32(math.NaN()), Radius: float32(math.Inf(1)), Style: skeleton.Style{Animation: skeleton.Static}})
			skeleton.Paragraph(c, skeleton.ParagraphOptions{Lines: -1, LastLineWidth: float32(math.NaN()), Style: skeleton.Style{Animation: skeleton.Static}})
		})
	}, 220, 200)
}

func TestZeroWidthPlaceholdersStayIdle(t *testing.T) {
	for _, animation := range []skeleton.Animation{skeleton.Pulse, skeleton.Shimmer} {
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			ui.Column(c).Width(0).MinWidth(0).Children(func() {
				skeleton.Group(c, "Collapsed content", func() {
					style := skeleton.Style{Animation: animation}
					skeleton.Block(c, skeleton.BlockOptions{Style: style})
					skeleton.Paragraph(c, skeleton.ParagraphOptions{Style: style, Lines: 64})
				})
			})
		}, 220, 1700)
		status, ok := tt.AccessByRole(ui.RoleStatus, "Collapsed content")
		if !ok || status.Bounds.W != 0 {
			t.Fatalf("fixture did not collapse placeholder width: %+v", status.Bounds)
		}
		assertStill(t, tt, &builds)
	}
}
