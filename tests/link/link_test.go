package link_test

import (
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/link"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestLinkNativeActivationDisabledAndFocus(t *testing.T) {
	disabled := ui.NewSignal(false)
	target := ui.NewSignal("https://example.com/original")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			ui.DynamicOn(target.Get, func(url string) {
				link.Link("Project", url, link.Options{
					Underline: true,
					Icon:      icons.BookOpen,
					External:  true,
				}).Disabled(disabled)
			})
			ui.Button("Next")
		})
	}, testkit.WithSize(400, 280), testkit.WithMode(theme.AppearanceDark))

	a := h.MustAccessByRole(ui.RoleLink, "Project")
	if a.Disabled || a.Description == "" {
		t.Fatalf("native link semantics: %+v", a)
	}
	if len(h.OpenedURLs()) != 0 {
		t.Fatal("render opened destination")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Project") {
		t.Fatal("Tab entry")
	}
	h.Key(0, ui.KeySpace)
	if len(h.OpenedURLs()) != 0 {
		t.Fatal("Space activated a link")
	}
	h.Key(0, ui.KeyEnter)
	if got := h.OpenedURLs(); len(got) != 1 || got[0] != "https://example.com/original" {
		t.Fatalf("Enter changed original target: %q", got)
	}
	h.MustClick("Project")
	if len(h.OpenedURLs()) != 2 {
		t.Fatal("icon link opened twice or not at all")
	}
	disabled.Set(true)
	h.Frame()
	a = h.MustAccessByRole(ui.RoleLink, "Project")
	if !a.Disabled {
		t.Fatal("disabled metadata")
	}
	h.MustClick("Project")
	h.Key(0, ui.KeyEnter)
	if len(h.OpenedURLs()) != 2 {
		t.Fatal("disabled link navigated")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Next") {
		t.Fatal("disabled link retained a Tab stop")
	}
	disabled.Set(false)
	target.Set("")
	h.Frame()
	a = h.MustAccessByRole(ui.RoleLink, "Project")
	if !a.Disabled {
		t.Fatal("missing destination masquerades as navigation")
	}
	target.Set("https://example.com/replaced")
	h.Frame()
	h.MustClick("Project")
	if got := h.OpenedURLs(); len(got) != 3 || got[2] != "https://example.com/replaced" {
		t.Fatalf("updated URL used stale target: %q", got)
	}
	h.AssertBudget("idle link zero work", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(time.Second)
	})
	if h.Animating() || h.FrameRequested() || h.Timers() > 0 {
		t.Fatal("idle link kept scheduling work")
	}
}

func TestLinkDisabledContract(t *testing.T) {
	t.Run("Link", func(t *testing.T) {
		var opened int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return link.Link("Docs", "https://example.com/docs", link.Options{Underline: true})
			},
			Trigger: func(h *testkit.Harness) {
				before := len(h.OpenedURLs())
				h.MustClick("Docs")
				if len(h.OpenedURLs()) > before {
					opened++
				}
			},
			Fires: func() int { return opened },
		})
	})

	t.Run("NavigationDecorated", func(t *testing.T) {
		var opened int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return link.Navigation("External docs", "https://example.com/ext", link.Options{
					Icon:     icons.BookOpen,
					External: true,
				}, true)
			},
			Trigger: func(h *testkit.Harness) {
				before := len(h.OpenedURLs())
				h.MustClick("External docs")
				if len(h.OpenedURLs()) > before {
					opened++
				}
			},
			Fires: func() int { return opened },
		})
	})
}

func TestLinkTypedNilAndNamedStringLabelSafety(t *testing.T) {
	type customLabel string
	var nilSig *ui.Signal[string]
	var nilFn func() string
	labelSig := ui.NewSignal("Live label")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			link.Link(nilSig, "https://example.com/nil-sig", link.Options{})
			link.Link(nilFn, "https://example.com/nil-fn", link.Options{})
			link.Link(customLabel("Named label"), "https://example.com/named", link.Options{})
			link.Link(labelSig, "https://example.com/live", link.Options{})
		})
	}, testkit.WithSize(300, 180))

	h.MustAccessByRole(ui.RoleLink, "Named label")
	h.MustAccessByRole(ui.RoleLink, "Live label")
	labelSig.Set("Renamed label")
	h.Frame()
	h.MustAccessByRole(ui.RoleLink, "Renamed label")
}

func TestLinkInlineWrapAndRouterOriginalTarget(t *testing.T) {
	label := strings.Repeat("阅读项目文档中的完整使用说明与交互约定", 2)
	for _, width := range []int{180, 390} {
		h := testkit.New(t, func() {
			ui.RichText(func() {
				ui.Text("请先 ")
				link.Link(label, "https://example.com/guide", link.Options{Underline: true})
				ui.Text(" 再继续。")
			}).Style(s.Width(float32(width)-24), s.Margin(12), s.FontSize(16))
		}, testkit.WithSize(float32(width), 240))
		if !h.HasText("请先 " + label + " 再继续。") {
			t.Fatal("link split the native paragraph")
		}
		a := h.MustAccessByRole(ui.RoleLink, label)
		if a.Bounds.H <= 20 || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width) {
			t.Fatalf("inline wrapping: %+v", a)
		}
		// The wrapped fragment at the last visible line must activate too.
		h.ClickAt(ui.Point{X: a.Bounds.X + 6, Y: a.Bounds.Y + a.Bounds.H - 5})
		if len(h.OpenedURLs()) != 1 {
			t.Fatal("wrapped fragment is not interactive")
		}
	}

	router := ui.NewRouter("/")
	router.Transition = ui.PageNone
	h := testkit.New(t, func() {
		router.View(func(route *ui.Route) {
			switch route.Path() {
			case "/":
				link.Link("Notes", "/notes/42", link.Options{})
			case "/notes/42":
				ui.Text("Original note")
			}
		})
	}, testkit.WithSize(400, 240))
	h.MustClick("Notes")
	if !h.HasText("Original note") || len(h.OpenedURLs()) != 0 {
		t.Fatal("relative URL bypassed native router")
	}
}

func TestLinkDecoratedGeometryDirectionAndLocale(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				link.Link("Long project destination", "https://example.com", link.Options{
					Icon: icons.BookOpen, External: true,
				})
			})
		}, testkit.WithSize(390, 200))
		if rtl {
			h.SetDirection(ui.RightToLeft)
		}
		a := h.MustAccessByRole(ui.RoleLink, "Long project destination")
		if a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > 390 {
			t.Fatal("decorated link overflow")
		}
		h.SetLocale("en")
		a = h.MustAccessByRole(ui.RoleLink, "Long project destination")
		if !strings.Contains(a.Description, "External") {
			t.Fatalf("external description not localized: %q", a.Description)
		}
		h.ClickAt(ui.Point{X: a.Bounds.X + 5, Y: a.Bounds.Y + a.Bounds.H/2})
		if len(h.OpenedURLs()) != 1 {
			t.Fatal("decorative slot not part of the native link")
		}
	}
}

func TestLinkSpaceScrollsNativeContainer(t *testing.T) {
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Children(func() {
			link.Link("Docs", "https://example.com", link.Options{})
			ui.Box().Style(s.Height(1000))
		})
	}, testkit.WithSize(400, 180))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeySpace)
	h.Advance(time.Second)
	if scroll.Y() == 0 || len(h.OpenedURLs()) != 0 {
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
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		tok := theme.Resolve(mode, false)
		h := testkit.New(t, func() {
			ui.Column().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Padding(20),
				s.Background(tok.Surface.Base),
			).Children(func() {
				link.Link("Project", "https://example.com", link.Options{Underline: true})
			})
		}, testkit.WithSize(300, 120), testkit.WithMode(mode))
		a := h.MustAccessByRole(ui.RoleLink, "Project")
		bg := luminance(tok.Surface.Base.R, tok.Surface.Base.G, tok.Surface.Base.B)
		maximum := float64(0)
		img := h.Image()
		for y := int(a.Bounds.Y); y < int(a.Bounds.Y+a.Bounds.H); y++ {
			for x := int(a.Bounds.X); x < int(a.Bounds.X+a.Bounds.W); x++ {
				pixel := img.RGBAAt(x, y)
				fg := luminance(pixel.R, pixel.G, pixel.B)
				ratio := (math.Max(fg, bg) + .05) / (math.Min(fg, bg) + .05)
				maximum = math.Max(maximum, ratio)
			}
		}
		if maximum < 4.5 {
			t.Fatalf("normal link foreground has insufficient contrast: mode=%s ratio=%.2f", mode, maximum)
		}
	}
}
