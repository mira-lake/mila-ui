package spoiler_test

import (
	"bytes"
	"fmt"
	"image/color"
	"image/png"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/spoiler"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func snapshot(t *testing.T, tt *ui.Tester) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, tt.Image()); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestEyeHoverLeavesClearanceAtTrailingEdge(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		var state spoiler.State
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(16).Background(c.Theme().Background).Children(func() {
				spoiler.Text(c, &state, "Record", spoiler.Options{Label: "Field", ReduceMotion: true})
			})
		}, 320, 140)
		tt.SetLocale("en")
		tt.SetDirection(direction)
		r, ok := tt.Find("Show Field")
		if !ok {
			t.Fatal("missing disclosure")
		}
		edge, eye := int(r.X+r.W)-3, int(r.X+r.W)-20
		if direction == ui.RightToLeft {
			edge, eye = int(r.X)+2, int(r.X)+19
		}
		y := int(r.Y) + 14
		beforeEdge, beforeEye := tt.Image().RGBAAt(edge, y), tt.Image().RGBAAt(eye, y-8)
		tt.Move(float32(eye), float32(y))
		tt.Frame()
		after := tt.Image()
		if beforeEye == after.RGBAAt(eye, y-8) {
			t.Fatalf("direction %v: eye hover did not paint at (%d,%d), bounds=%+v, before=%v, after=%v", direction, eye, y-8, r, beforeEye, after.RGBAAt(eye, y-8))
		}
		if beforeEdge != after.RGBAAt(edge, y) {
			t.Fatalf("direction %v: eye hover face reaches the disclosure edge", direction)
		}
	}
}

func TestDisclosureKeyboardPointerAndImmediateConcealment(t *testing.T) {
	var state spoiler.State
	value := "reader@example.com"
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Children(func() {
			c.Key("account")
			spoiler.Text(c, &state, value, spoiler.Options{Label: "Account"})
		})
	}, 360, 160)
	tt.SetLocale("en")
	info, ok := tt.AccessByRole(ui.RoleButton, "Show Account")
	if !ok || info.Expanded || strings.Contains(info.Description, value) || tt.HasText(value) {
		t.Fatalf("concealed value leaked or lost its native button: %+v", info)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !state.Revealed || !tt.Focused("Hide Account") || !tt.HasText(value) {
		t.Fatal("Enter did not reveal in place with focus retained")
	}
	tt.Advance(time.Second)
	info, _ = tt.AccessByRole(ui.RoleButton, "Hide Account")
	if !info.Expanded || info.Description != value {
		t.Fatalf("revealed text missing from accessibility: %+v", info)
	}
	before := builds
	tt.Advance(time.Second)
	if tt.FramePending() || builds != before {
		t.Fatal("revealed control failed to settle")
	}
	tt.Key(0, ui.KeyEscape)
	if state.Revealed || tt.HasText(value) {
		t.Fatal("Escape left the value visible during the closing animation")
	}
	tt.Advance(time.Second)
	tt.Key(0, ui.KeySpace)
	if !state.Revealed {
		t.Fatal("Space did not reveal")
	}
	if err := tt.Click("Hide Account"); err != nil {
		t.Fatal(err)
	}
	if state.Revealed || tt.HasText(value) {
		t.Fatal("pointer activation did not conceal immediately")
	}
	if err := tt.Click("Show Account"); err != nil {
		t.Fatal(err)
	}
	value = "other@example.com"
	tt.Frame()
	if state.Revealed || tt.HasText(value) || tt.HasText("reader@example.com") {
		t.Fatal("replacing the original value did not conceal it")
	}
	state.Revealed = true
	tt.Frame()
	state.Reset()
	tt.Frame()
	if tt.HasText(value) || state.Revealed {
		t.Fatal("host Reset did not conceal")
	}
}

func TestHiddenTextAbsentFromPixelsSelectionAndAccessibility(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%v/highContrast=%t", options.Mode, options.HighContrast), func(t *testing.T) {
			appearance := theme.NewAppearance(options)
			var images [][]byte
			for _, value := range []string{"alpha", "bravo"} {
				var state spoiler.State
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(appearance.Theme)
					ui.Column(c).Fill().Padding(16).Selectable().Children(func() {
						ui.Text(c, "Public heading")
						c.Key("hidden")
						spoiler.Text(c, &state, value, spoiler.Options{Label: "Account", ReduceMotion: true})
					})
				}, 360, 160)
				tt.SetLocale("en")
				if _, found := tt.Access(value); found || tt.HasText(value) {
					t.Fatal("concealed text remained exposed to accessibility or visible text queries")
				}
				tt.ClickAt(25, 24)
				tt.Key(ui.Cmd, ui.KeyA)
				tt.Key(ui.Cmd, ui.KeyC)
				if strings.Contains(tt.Clipboard(), value) {
					t.Fatal("parent text selection copied the concealed value")
				}
				tt.Move(0, 0)
				images = append(images, snapshot(t, tt))
			}
			if !bytes.Equal(images[0], images[1]) {
				t.Fatal("concealed pixels depended on the original text")
			}
		})
	}
}

func TestSpoilerGeometryStaysIdenticalAcrossDisclosure(t *testing.T) {
	values := []string{"reader@example.com", "https://example.com/subscription/demo-only", "中文与 English 长文本\n" + strings.Repeat("long-value-", 8)}
	var view func(*ui.Context)
	tt := ui.NewTester(func(c *ui.Context) {
		if view != nil {
			view(c)
		}
	}, 140, 1000)
	// These checks compare accessibility bounds in DIPs across animation frames.
	tt.SetScale(0.25)
	tt.SetLocale("en")
	caseID := 0
	for _, variant := range []spoiler.Variant{spoiler.Grain, spoiler.Veil, spoiler.Pixel} {
		for _, dark := range []bool{false, true} {
			for _, width := range []int{140, 390, 850} {
				tt.SetSize(width, 1000)
				for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
					tt.SetDirection(direction)
					for _, value := range values {
						var state spoiler.State
						caseID++
						view = func(c *ui.Context) {
							c.SetTheme(theme.Theme(dark))
							c.Key(caseID)
							ui.Column(c).FillWidth().Padding(12).Gap(12).Children(func() {
								ui.Row(c).FillWidth().MaxWidth(352).MinWidth(0).Gap(4).AlignItems(ui.Start).Children(func() {
									c.Key("value")
									spoiler.Text(c, &state, value, spoiler.Options{Label: "Field", Variant: variant, Width: 320})
									ui.Button(c, "Copy").Size(28, 28).Disabled(!state.Revealed)
								})
								ui.Button(c, "After").Height(28)
							})
						}
						tt.Frame()
						hidden, _ := tt.AccessByRole(ui.RoleButton, "Show Field")
						copyBefore, _ := tt.AccessByRole(ui.RoleButton, "Copy")
						afterBefore, _ := tt.AccessByRole(ui.RoleButton, "After")
						if err := tt.Click("Show Field"); err != nil {
							t.Fatal(err)
						}
						for _, advance := range []time.Duration{0, 80 * time.Millisecond, time.Second} {
							tt.Advance(advance)
							shown, _ := tt.AccessByRole(ui.RoleButton, "Hide Field")
							copyAfter, _ := tt.AccessByRole(ui.RoleButton, "Copy")
							afterAfter, _ := tt.AccessByRole(ui.RoleButton, "After")
							if hidden.Bounds != shown.Bounds || copyBefore.Bounds != copyAfter.Bounds || afterBefore.Bounds != afterAfter.Bounds {
								t.Fatalf("disclosure changed layout at width %d: hidden=%+v shown=%+v copy=%+v/%+v after=%+v/%+v", width, hidden.Bounds, shown.Bounds, copyBefore.Bounds, copyAfter.Bounds, afterBefore.Bounds, afterAfter.Bounds)
							}
							if copyAfter.Bounds.Y != shown.Bounds.Y || copyAfter.Bounds.H != 28 || shown.Bounds.X < 0 || shown.Bounds.X+shown.Bounds.W > float32(width) {
								t.Fatalf("action did not align to the first line: field=%+v copy=%+v", shown.Bounds, copyAfter.Bounds)
							}
						}
						if err := tt.Click("Hide Field"); err != nil {
							t.Fatal(err)
						}
						tt.Advance(time.Second)
						closed, _ := tt.AccessByRole(ui.RoleButton, "Show Field")
						if closed.Bounds != hidden.Bounds {
							t.Fatal("reconcealment changed the original bounds")
						}
						view = nil
						tt.Frame()
						tt.Move(-1, -1)
					}
				}
			}
		}
	}
}

func TestFiniteRevealAndOriginalRecordIdentity(t *testing.T) {
	var states [2]spoiler.State
	order := []int{0, 1}
	visible := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(12).Gap(8).Children(func() {
			if !visible {
				return
			}
			for _, i := range order {
				c.Key(i)
				label := []string{"First", "Second"}[i]
				// Keep the other record static so pending frames measure this reveal.
				spoiler.Text(c, &states[i], "Shared value", spoiler.Options{Label: label, ReduceMotion: i == 1})
			}
		})
	}, 320, 160)
	tt.SetLocale("en")
	if err := tt.Click("Show First"); err != nil {
		t.Fatal(err)
	}
	tt.Move(0, 0)
	tt.Advance(80 * time.Millisecond)
	during := snapshot(t, tt)
	tt.Advance(time.Second)
	if bytes.Equal(during, snapshot(t, tt)) || tt.FramePending() {
		t.Fatal("reveal did not animate to a finite resting state")
	}
	if !states[0].Revealed || states[1].Revealed {
		t.Fatal("identical values shared disclosure state")
	}
	order = []int{1, 0}
	tt.Frame()
	if !tt.Focused("Hide First") {
		t.Fatal("reordering records lost original focus")
	}
	visible = false
	tt.Frame()
	tt.Frame()
	visible = true
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Hide First"); !ok {
		t.Fatal("remount discarded caller-owned visibility")
	}
}

func TestVariantsLayoutDisabledNilAndReducedMotion(t *testing.T) {
	for _, variant := range []spoiler.Variant{spoiler.Grain, spoiler.Veil, spoiler.Pixel} {
		for _, dark := range []bool{false, true} {
			for _, width := range []int{140, 420} {
				for _, systemReduced := range []bool{false, true} {
					var state spoiler.State
					disabled := false
					value := strings.Repeat("长账号 / very-long-value ", 5) + "\nSecond line"
					builds := 0
					tt := ui.NewTester(func(c *ui.Context) {
						builds++
						c.SetTheme(theme.Theme(dark))
						ui.Column(c).FillWidth().Padding(12).Children(func() {
							c.Key("value")
							spoiler.Text(c, &state, value, spoiler.Options{Label: "Account", Variant: variant, Width: float32(math.NaN()), Disabled: disabled, ReduceMotion: !systemReduced})
						})
					}, width, 900)
					tt.SetLocale("en")
					tt.SetPreferences(ui.Preferences{ReduceMotion: systemReduced})
					before := snapshot(t, tt)
					tt.Advance(time.Second)
					if !bytes.Equal(before, snapshot(t, tt)) || tt.FramePending() {
						t.Fatal("concealed cover did not rest")
					}
					disabled = true
					tt.Frame()
					info, _ := tt.AccessByRole(ui.RoleButton, "Show Account")
					tt.ClickAt(info.Bounds.X+4, info.Bounds.Y+4)
					if state.Revealed || !info.Disabled {
						t.Fatal("disabled value revealed")
					}
					disabled = false
					tt.SetDirection(ui.RightToLeft)
					tt.Frame()
					if err := tt.Click("Show Account"); err != nil {
						t.Fatal(err)
					}
					info, _ = tt.AccessByRole(ui.RoleButton, "Hide Account")
					if !state.Revealed || !tt.HasText(value) || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > float32(width)+1 || info.Bounds.H < 50 {
						t.Fatalf("revealed text failed to wrap within the parent: %+v", info.Bounds)
					}
					n := builds
					tt.Advance(time.Second)
					if tt.FramePending() || builds != n {
						t.Fatal("reduced motion still scheduled a transition")
					}
				}
			}
		}
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() {
			spoiler.Text(c, nil, "secret", spoiler.Options{Label: "Missing state"})
			c.Key("empty")
			spoiler.Text(c, &spoiler.State{}, "", spoiler.Options{Label: "Empty"})
		})
	}, 300, 100)
	tt.SetLocale("en")
	for _, name := range []string{"Show Missing state", "Show Empty"} {
		info, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok || !info.Disabled || info.Expanded {
			t.Fatalf("missing data must be disabled and concealed: %+v", info)
		}
	}
	tt.SetLocale("zh-Hans")
	if _, ok := tt.AccessByRole(ui.RoleButton, "显示Empty"); !ok {
		t.Fatal("default control chrome did not follow the locale")
	}
}

func TestConcealedShortcutLeavesEscapeToHost(t *testing.T) {
	var state spoiler.State
	escapes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).OnShortcut(0, ui.KeyEscape, func() { escapes++ }).Children(func() {
			spoiler.Text(c, &state, "Original value", spoiler.Options{Label: "Field", ReduceMotion: true})
		})
	}, 320, 120)
	tt.SetLocale("en")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyEscape)
	if state.Revealed || escapes != 0 || !tt.Focused("Show Field") {
		t.Fatal("focused, revealed control failed to conceal and retain focus")
	}
	tt.Key(0, ui.KeyEscape)
	if escapes != 1 {
		t.Fatal("already concealed control consumed the host's Escape")
	}
}

func TestNarrowSpoilerClipsToItsWidth(t *testing.T) {
	var state spoiler.State
	mounted := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(12).Children(func() {
			ui.Column(c).Width(18).MinWidth(0).Children(func() {
				if mounted {
					spoiler.Text(c, &state, "Field", spoiler.Options{Label: "Field", ReduceMotion: true})
				}
			})
		})
	}, 150, 60)
	tt.SetLocale("en")
	info, ok := tt.AccessByRole(ui.RoleButton, "Show Field")
	if !ok || info.Bounds.W != 18 {
		t.Fatalf("unexpected disclosure bounds: %+v", info)
	}
	with := tt.Image()
	mounted = false
	tt.Frame()
	without := tt.Image()
	for y := range with.Bounds().Dy() {
		for x := 30; x < with.Bounds().Dx(); x++ {
			if with.RGBAAt(x, y) != without.RGBAAt(x, y) {
				t.Fatalf("disclosure painted past the layout boundary at (%d, %d)", x, y)
			}
		}
	}
}

func TestPointerGestureDoesNotCrossValueReplacement(t *testing.T) {
	var state spoiler.State
	value := "Original value"
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(12).Children(func() {
			c.Key("field")
			spoiler.Text(c, &state, value, spoiler.Options{Label: "Field", ReduceMotion: true})
		})
	}, 320, 120)
	tt.SetLocale("en")
	tt.Press(75, 30)
	value = "Replacement value"
	tt.Frame()
	tt.Release(75, 30)
	if state.Revealed || tt.HasText(value) {
		t.Fatal("release from the previous value disclosed the replacement")
	}
	tt.Press(75, 30)
	tt.CancelPress()
	if state.Revealed {
		t.Fatal("a canceled press disclosed the field")
	}
	tt.ClickAt(75, 30)
	if !state.Revealed || !tt.HasText(value) {
		t.Fatal("the replacement did not accept a fresh native click")
	}
}

func TestVeilSpoilerClipsBlurVerticallyToPillBounds(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := app.Tokens()
	bg := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
	var state spoiler.State
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Column(c).Fill().Padding(24).Background(tok.Surface.Canvas).Children(func() {
			c.Key("veil")
			spoiler.Text(c, &state, "Secret token value", spoiler.Options{
				Label:        "Token",
				Variant:      spoiler.Veil,
				Width:        240,
				ReduceMotion: true,
			})
		})
	}, 320, 120)
	tt.SetLocale("en")
	btn, ok := tt.AccessByRole(ui.RoleButton, "Show Token")
	if !ok {
		t.Fatal("missing spoiler button")
	}
	img := tt.Image()
	// Above and below the pill (top 2px and bottom 2px of the 28px box, where
	// coverBandTop=7 leaves 7px vertical padding) must remain clean canvas bg.
	for _, y := range []int{int(btn.Bounds.Y) + 1, int(btn.Bounds.Y+btn.Bounds.H) - 2} {
		for x := int(btn.Bounds.X) + 16; x < int(btn.Bounds.X)+120; x += 8 {
			if got := img.RGBAAt(x, y); got != bg {
				t.Fatalf("Veil blur bled outside pill bounds at (%d,%d): got %v, want %v", x, y, got, bg)
			}
		}
	}
}
