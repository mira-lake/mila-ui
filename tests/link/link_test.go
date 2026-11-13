package link_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/link"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"strings"
	"testing"
	"time"
)

func TestLinkNativeActivationDisabledAndFocus(t *testing.T) {
	disabled := false
	target := "https://example.com/original"
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(themeui.Theme(true))
		ui.Column(c).Fill().Padding(20).Children(func() {
			c.Key("link")
			link.Link(c, "Project", target, link.LinkOptions{Underline: true, Disabled: disabled, Icon: icons.BookOpen(), External: true})
			ui.Button(c, "Next")
		})
	}, 400, 280)
	a, ok := tt.AccessByRole(ui.RoleLink, "Project")
	if !ok || a.Disabled || a.Description == "" {
		t.Fatalf("native link semantics: %+v", a)
	}
	if len(tt.OpenedURLs()) != 0 {
		t.Fatal("render opened destination")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Project") {
		t.Fatal("Tab entry")
	}
	tt.Key(0, ui.KeySpace)
	if len(tt.OpenedURLs()) != 0 {
		t.Fatal("Space activated a link")
	}
	tt.Key(0, ui.KeyEnter)
	if got := tt.OpenedURLs(); len(got) != 1 || got[0] != target {
		t.Fatal("Enter changed original target")
	}
	if err := tt.Click("Project"); err != nil {
		t.Fatal(err)
	}
	if len(tt.OpenedURLs()) != 2 {
		t.Fatal("icon link opened twice or not at all")
	}
	disabled = true
	tt.Frame()
	a, _ = tt.AccessByRole(ui.RoleLink, "Project")
	if !a.Disabled {
		t.Fatal("disabled metadata")
	}
	if err := tt.Click("Project"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if len(tt.OpenedURLs()) != 2 {
		t.Fatal("disabled link navigated")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next") {
		t.Fatal("disabled link retained a Tab stop")
	}
	disabled = false
	target = ""
	tt.Frame()
	a, _ = tt.AccessByRole(ui.RoleLink, "Project")
	if !a.Disabled {
		t.Fatal("missing destination masquerades as navigation")
	}
	target = "https://example.com/replaced"
	tt.Frame()
	if err := tt.Click("Project"); err != nil {
		t.Fatal(err)
	}
	if got := tt.OpenedURLs(); len(got) != 3 || got[2] != target {
		t.Fatal("updated URL used stale target")
	}
	tt.Advance(time.Second)
	before := builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("idle link continually rebuilds")
	}
}

func TestLinkInlineWrapAndRouterOriginalTarget(t *testing.T) {
	// Repeat the text so both system CJK fonts and CI fallback fonts wrap at 390 DIP.
	label := strings.Repeat("阅读项目文档中的完整使用说明与交互约定", 2)
	for _, width := range []int{180, 390} {
		tt := ui.NewTester(func(c *ui.Context) {
			ui.RichText(c).Width(float32(width) - 24).Margin(12).FontSize(16).Children(func() {
				ui.Text(c, "请先 ")
				link.Link(c, label, "https://example.com/guide", link.LinkOptions{Underline: true})
				ui.Text(c, " 再继续。")
			})
		}, width, 240)
		if !tt.HasText("请先 " + label + " 再继续。") {
			t.Fatal("link split the native paragraph")
		}
		a, ok := tt.AccessByRole(ui.RoleLink, label)
		if !ok || a.Bounds.H <= 20 || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width) {
			t.Fatalf("inline wrapping: %+v", a)
		}
		// The wrapped fragment at the last visible line must activate too.
		tt.ClickAt(a.Bounds.X+6, a.Bounds.Y+a.Bounds.H-5)
		if len(tt.OpenedURLs()) != 1 {
			t.Fatal("wrapped fragment is not interactive")
		}
	}
	router := ui.NewRouter("/")
	tt := ui.NewTester(func(c *ui.Context) {
		router.View(c, func(route *ui.Route) {
			switch route.Path() {
			case "/":
				link.Link(c, "Notes", "/notes/42", link.LinkOptions{})
			case "/notes/42":
				ui.Text(c, "Original note")
			}
		})
	}, 400, 240)
	if err := tt.Click("Notes"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Original note") || len(tt.OpenedURLs()) != 0 {
		t.Fatal("relative URL bypassed native router")
	}
}

func TestLinkDecoratedGeometryDirectionAndLocale(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(12).Children(func() {
				link.Link(c, "Long project destination", "https://example.com", link.LinkOptions{Icon: icons.BookOpen(), External: true})
			})
		}, 390, 200)
		if rtl {
			tt.SetDirection(ui.RightToLeft)
		}
		a, _ := tt.AccessByRole(ui.RoleLink, "Long project destination")
		if a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > 390 {
			t.Fatal("decorated link overflow")
		}
		tt.SetLocale("en")
		a, _ = tt.AccessByRole(ui.RoleLink, "Long project destination")
		if !strings.Contains(a.Description, "External") {
			t.Fatalf("external description not localized: %q", a.Description)
		}
		tt.ClickAt(a.Bounds.X+5, a.Bounds.Y+a.Bounds.H/2)
		if len(tt.OpenedURLs()) != 1 {
			t.Fatal("decorative slot not part of the native link")
		}
	}
}

func TestLinkSpaceScrollsNativeContainer(t *testing.T) {
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Fill().TrackScroll(&scroll).Children(func() { link.Link(c, "Docs", "https://example.com", link.LinkOptions{}); ui.Box(c).Height(1000) })
	}, 400, 180)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	tt.Advance(time.Second)
	if scroll.Y == 0 || len(tt.OpenedURLs()) != 0 {
		t.Fatal("Space lost native scroll behavior")
	}
}

func TestLinkForegroundContrastOnSharedSurfaces(t *testing.T) {
	luminance := func(r, g, b uint8) float64 {
		channel := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= .04045 {
				return x / 12.92
			}
			return math.Pow((x+.055)/1.055, 2.4)
		}
		return .2126*channel(r) + .7152*channel(g) + .0722*channel(b)
	}
	for _, dark := range []bool{false, true} {
		theme := themeui.Theme(dark)
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme)
			ui.Column(c).Fill().Padding(20).Background(theme.Surface).Children(func() { link.Link(c, "Project", "https://example.com", link.LinkOptions{Underline: true}) })
		}, 300, 120)
		a, _ := tt.AccessByRole(ui.RoleLink, "Project")
		bg := luminance(theme.Surface.R, theme.Surface.G, theme.Surface.B)
		maximum := float64(0)
		img := tt.Image()
		for y := int(a.Bounds.Y); y < int(a.Bounds.Y+a.Bounds.H); y++ {
			for x := int(a.Bounds.X); x < int(a.Bounds.X+a.Bounds.W); x++ {
				pixel := img.RGBAAt(x, y)
				fg := luminance(pixel.R, pixel.G, pixel.B)
				ratio := (math.Max(fg, bg) + .05) / (math.Min(fg, bg) + .05)
				maximum = math.Max(maximum, ratio)
			}
		}
		if maximum < 4.5 {
			t.Fatalf("normal link foreground has insufficient contrast: dark=%t ratio=%.2f", dark, maximum)
		}
	}
}
