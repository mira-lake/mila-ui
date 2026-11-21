package link_test

import (
	"fmt"
	"image"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/link"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
)

func TestLinkInlineTypographyMatchesNativeAfterReplacement(t *testing.T) {
	fontSize := float32(16)
	label := strings.Repeat("the complete project guide ", 3)
	newTester := func(native bool) *ui.Tester {
		return ui.NewTester(func(c *ui.Context) {
			ui.RichText(c).Width(250).Margin(12).FontSize(fontSize).LineHeight(1.7).Children(func() {
				ui.Text(c, "Read ")
				c.Key("guide")
				if native {
					ui.Link(c, label, "archive:guide")
				} else {
					link.Link(c, label, "archive:guide", link.LinkOptions{})
				}
				ui.Text(c, " before continuing.")
			})
		}, 280, 500)
	}
	native, styled := newTester(true), newTester(false)
	var smallHeight float32
	for _, size := range []float32{16, 28, 16} {
		fontSize = size
		native.Frame()
		styled.Frame()
		want, nativeOK := native.AccessByRole(ui.RoleLink, label)
		got, ok := styled.AccessByRole(ui.RoleLink, label)
		if !nativeOK || !ok || got.Bounds != want.Bounds {
			t.Fatalf("font=%v: native=%+v library=%+v", size, want, got)
		}
		if size == 16 {
			if smallHeight != 0 && got.Bounds.H != smallHeight {
				t.Fatal("paragraph typography did not return to its original layout")
			}
			smallHeight = got.Bounds.H
		} else if got.Bounds.H <= smallHeight {
			t.Fatal("link did not inherit the larger paragraph font")
		}
		if !styled.HasText("Read " + label + " before continuing.") {
			t.Fatal("link stopped participating in its paragraph")
		}
	}
	if len(styled.OpenedURLs()) != 0 {
		t.Fatal("typography rebuild navigated")
	}
}

func TestLinkDecorationSlotsShareNativeFocusAndActivation(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, decoration := range []struct {
			name     string
			icon     *ui.SVG
			external bool
		}{
			{"icon", icons.BookOpen(), false},
			{"external", nil, true},
			{"both", icons.BookOpen(), true},
		} {
			t.Run(fmt.Sprintf("%v/%s", direction, decoration.name), func(t *testing.T) {
				tt := ui.NewTester(func(c *ui.Context) {
					ui.Column(c).Fill().Padding(20).Gap(16).Children(func() {
						c.Key("guide")
						link.Link(c, "Project guide", "archive:guide", link.LinkOptions{
							Icon: decoration.icon, External: decoration.external,
						})
						ui.Button(c, "Continue")
					})
				}, 400, 160)
				tt.SetDirection(direction)
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Project guide") {
					t.Fatal("native link did not receive keyboard focus")
				}
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Continue") {
					t.Fatal("decoration introduced an extra tab stop")
				}
				a, ok := tt.AccessByRole(ui.RoleLink, "Project guide")
				if !ok {
					t.Fatal("decorated link lost native role")
				}
				for i, x := range []float32{a.Bounds.X + 4, a.Bounds.X + a.Bounds.W - 4} {
					tt.ClickAt(x, a.Bounds.Y+a.Bounds.H/2)
					if got := tt.OpenedURLs(); len(got) != i+1 || got[i] != "archive:guide" {
						t.Fatalf("slot %d did not activate exactly once: %q", i, got)
					}
				}
			})
		}
	}
}

func TestNavigationUsesCurrentThemeAfterRebuild(t *testing.T) {
	for _, muted := range []bool{false, true} {
		t.Run(fmt.Sprintf("muted=%t", muted), func(t *testing.T) {
			current := themeui.Theme(false)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(current)
				ui.Column(c).Fill().Padding(20).Children(func() {
					c.Key("guide")
					link.Navigation(c, "Project guide", "archive:guide", link.LinkOptions{
						Icon: icons.BookOpen(), External: true, Underline: true,
					}, muted).FontSize(28).Bold()
					ui.Button(c, "Continue")
				})
			}, 400, 180)
			tt.Key(0, ui.KeyTab)
			for _, mode := range []themeui.AppearanceMode{themeui.AppearanceLight, themeui.AppearanceDark, themeui.AppearanceBlack, themeui.AppearanceLight} {
				for _, highContrast := range []bool{false, true} {
					a := themeui.NewAppearance(themeui.AppearanceOptions{Mode: mode, HighContrast: highContrast})
					tok := themeui.TokensForAppearance(a)
					current = a.Theme
					tt.Frame()
					want := tok.Action.InlineText
					if muted {
						want = tok.Text.Muted
					}
					link, ok := tt.AccessByRole(ui.RoleLink, "Project guide")
					if !ok || !link.Focused {
						t.Fatalf("theme replacement lost native focus: %+v", link)
					}
					if !containsLinkInk(tt.Image(), link.Bounds, want) {
						t.Fatalf("%s highContrast=%t muted=%t: missing foreground %v", mode, highContrast, muted, want)
					}
					ringArea := ui.Rect{X: link.Bounds.X, Y: link.Bounds.Y - 8, W: link.Bounds.W, H: 8}
					if !containsLinkInk(tt.Image(), ringArea, tok.Focus.Ring) {
						t.Fatalf("%s highContrast=%t: missing native focus ring %v", mode, highContrast, tok.Focus.Ring)
					}
				}
			}
			r, _ := tt.Find("Project guide")
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			tok := themeui.TokensFor(current)
			want := tok.Action.InlineHover
			if muted {
				want = tok.Text.Primary
			}
			if !containsLinkInk(tt.Image(), r, want) {
				t.Fatalf("muted=%t: missing hover foreground %v", muted, want)
			}
			if len(tt.OpenedURLs()) != 0 {
				t.Fatal("theme/focus rebuild navigated")
			}
		})
	}
}

func containsLinkInk(img *image.RGBA, bounds ui.Rect, ink ui.Color) bool {
	for y := int(bounds.Y); y < int(bounds.Y+bounds.H); y++ {
		for x := int(bounds.X); x < int(bounds.X+bounds.W); x++ {
			p := img.RGBAAt(x, y)
			if p.R == ink.R && p.G == ink.G && p.B == ink.B && p.A == ink.A {
				return true
			}
		}
	}
	return false
}

// BenchmarkLinkForcedBuild measures one settled software Tester build/paint,
// not an idle frame, platform rendering, GPU time or browser launch latency.
func BenchmarkLinkForcedBuild(b *testing.B) {
	for _, kind := range []string{"native", "plain", "decorated", "muted"} {
		b.Run(kind, func(b *testing.B) {
			current := themeui.Theme(false)
			icon := icons.BookOpen()
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(current)
				ui.Column(c).Fill().Padding(12).Children(func() {
					c.Key("guide")
					switch kind {
					case "native":
						ui.Link(c, "Project guide", "archive:guide")
					case "plain":
						link.Link(c, "Project guide", "archive:guide", link.LinkOptions{})
					default:
						link.Navigation(c, "Project guide", "archive:guide", link.LinkOptions{
							Icon: icon, External: true,
						}, kind == "muted")
					}
				})
			}, 400, 180)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}
