package tag_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func encodeSubImage(t *testing.T, img image.Image, r ui.Rect) []byte {
	t.Helper()
	bounds := image.Rect(int(r.X), int(r.Y), int(math.Ceil(float64(r.X+r.W))), int(math.Ceil(float64(r.Y+r.H))))
	rgba := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			rgba.Set(x-bounds.Min.X, y-bounds.Min.Y, img.At(x, y))
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, rgba); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestTagBasicClosablePreventDefaultAndCustomIcons(t *testing.T) {
	showTag2 := true
	showTag3 := true
	prevented := 0
	disabledClose := false
	disabledFired := 0

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Row(c).Padding(16).Gap(8).Wrap().Children(func() {
			c.Key("t1")
			tag.Tag(c, "Tag 1", tag.Options{})

			c.Key("prevent")
			tag.Tag(c, "Prevent Default", tag.Options{
				OnClose: func() { prevented++ },
			})

			if showTag2 {
				c.Key("t2")
				tag.Tag(c, "Tag 2", tag.Options{
					CloseIcon: icons.CircleX(),
					OnClose:   func() { showTag2 = false },
				})
			}

			if showTag3 {
				c.Key("t3")
				tag.Tag(c, "Tag 3", tag.Options{
					CloseIcon:  icons.Trash2(),
					CloseLabel: "Delete Tag 3",
					OnClose:    func() { showTag3 = false },
				})
			}

			c.Key("disabled")
			tag.Tag(c, "Locked", tag.Options{
				Disabled: disabledClose,
				OnClose:  func() { disabledFired++ },
			})
		})
	}, 640, 160)

	if _, ok := tt.Find("Tag 1"); !ok {
		t.Fatal("missing basic Tag 1")
	}

	// Localized default close label in zh-Hans, switching cleanly to English.
	if _, ok := tt.AccessByRole(ui.RoleButton, "移除Prevent Default"); !ok {
		t.Fatal("missing zh-Hans localized close button")
	}
	tt.SetLocale("en")
	if _, ok := tt.AccessByRole(ui.RoleButton, "Remove Prevent Default"); !ok {
		t.Fatal("missing English localized close button")
	}

	// Prevent Default: OnClose runs, host keeps tag mounted.
	if err := tt.Click("Remove Prevent Default"); err != nil {
		t.Fatal(err)
	}
	if prevented != 1 {
		t.Fatalf("prevented=%d, want 1", prevented)
	}
	if _, ok := tt.Find("Prevent Default"); !ok {
		t.Fatal("Prevent Default tag disappeared without host removal")
	}

	// Custom close icon + keyboard Delete removes Tag 2.
	tt.Key(0, ui.KeyTab) // Focuses Remove Prevent Default -> Tab to Remove Tag 2
	if !tt.Focused("Remove Tag 2") {
		// Depending on initial focus after Click, move once if still on Prevent Default.
		if tt.Focused("Remove Prevent Default") {
			tt.Key(0, ui.KeyTab)
		}
	}
	if !tt.Focused("Remove Tag 2") {
		t.Fatal("expected focus on Remove Tag 2")
	}
	tt.Key(0, ui.KeyDelete)
	if showTag2 {
		t.Fatal("Delete shortcut did not trigger OnClose on Tag 2")
	}
	if _, ok := tt.Find("Tag 2"); ok {
		t.Fatal("removed Tag 2 still rendered")
	}

	// Custom CloseLabel + pointer click removes Tag 3.
	if err := tt.Click("Delete Tag 3"); err != nil {
		t.Fatal(err)
	}
	if showTag3 {
		t.Fatal("click on custom CloseLabel did not close Tag 3")
	}

	// Disabled closable tag blocks activation and skips Tab focus.
	disabledClose = true
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "Remove Locked")
	if !ok || !info.Disabled {
		t.Fatalf("expected disabled close button, got %+v (ok=%v)", info, ok)
	}
	_ = tt.Click("Remove Locked")
	if disabledFired != 0 {
		t.Fatalf("disabled close button fired %d times", disabledFired)
	}
}

func TestTagStatusVariantsColorsAndPaintDrivenSpin(t *testing.T) {
	dark := true
	reduceOpt := false
	builds := 0

	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(dark))
		ui.Column(c).Padding(16).Gap(10).Width(600).Children(func() {
			ui.Row(c).Gap(8).Wrap().Children(func() {
				tag.Tag(c, "success", tag.Options{Tone: tag.TagSuccess, Icon: icons.CircleCheck()})
				c.Key("proc")
				tag.Tag(c, "processing", tag.Options{Tone: tag.TagProcessing, Icon: icons.RefreshCw(), Spin: true, ReduceMotion: reduceOpt})
				tag.Tag(c, "warning", tag.Options{Tone: tag.TagWarning, Icon: icons.CircleAlert()})
				tag.Tag(c, "error", tag.Options{Tone: tag.TagDanger, Icon: icons.CircleX()})
				tag.Tag(c, "default", tag.Options{Tone: tag.TagNeutral, Icon: icons.Clock()})
			})
			ui.Row(c).Gap(8).Wrap().Children(func() {
				for _, v := range []tag.Variant{tag.Solid, tag.Outline, tag.Subtle} {
					tag.Tag(c, "brand", tag.Options{Tone: tag.TagBrand, Variant: v})
					tag.Tag(c, "violet", tag.Options{Color: ui.Hex("#7c3aed"), Variant: v})
					tag.Tag(c, "amber", tag.Options{Color: ui.Hex("#fde047"), Variant: v, Borderless: v == tag.Subtle})
				}
			})
			ui.Box(c).Width(110).Children(func() {
				tag.Tag(c, "Long classification label that truncates cleanly", tag.Options{Icon: icons.Tag()})
			})
		})
	}, 620, 260)

	// Paint-driven rotation must not leave layout/rebuild frames pending.
	if tt.FramePending() {
		t.Fatal("spinning status tag left FramePending true at rest")
	}

	procText, ok := tt.Find("processing")
	if !ok {
		t.Fatal("missing processing tag")
	}
	iconRegion := ui.Rect{X: max(0, procText.X-24), Y: procText.Y - 4, W: 24, H: procText.H + 8}
	buildsBefore := builds
	snap0 := encodeSubImage(t, tt.Image(), iconRegion)

	tt.Advance(150 * time.Millisecond)
	snap1 := encodeSubImage(t, tt.Image(), iconRegion)
	if builds != buildsBefore {
		t.Fatalf("paint-driven spin triggered %d view rebuilds, want 0", builds-buildsBefore)
	}
	if bytes.Equal(snap0, snap1) {
		t.Fatal("processing icon pixels did not rotate across 150ms")
	}

	// Explicit ReduceMotion option freezes icon rotation.
	reduceOpt = true
	tt.Frame()
	frozen0 := encodeSubImage(t, tt.Image(), iconRegion)
	tt.Advance(150 * time.Millisecond)
	frozen1 := encodeSubImage(t, tt.Image(), iconRegion)
	if !bytes.Equal(frozen0, frozen1) {
		t.Fatal("ReduceMotion option still rotated status icon")
	}

	// System ReduceMotion preference also freezes rotation in light mode.
	reduceOpt = false
	dark = false
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	sys0 := encodeSubImage(t, tt.Image(), iconRegion)
	tt.Advance(150 * time.Millisecond)
	sys1 := encodeSubImage(t, tt.Image(), iconRegion)
	if !bytes.Equal(sys0, sys1) {
		t.Fatal("system ReduceMotion preference still rotated status icon")
	}
}

func TestLinkTagNavigationHeightAndRTL(t *testing.T) {
	router := ui.NewRouter("/home")
	disabled := false
	extURL := "https://example.com/docs"

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		router.View(c, func(route *ui.Route) {
			ui.Row(c).Padding(16).Gap(8).AlignItems(ui.Center).Children(func() {
				c.Key("plain")
				tag.Tag(c, "Tag 1", tag.Options{})
				c.Key("route")
				tag.LinkTag(c, "Changelog", "/changelog", tag.LinkTagOptions{Tone: tag.TagBrand, Icon: icons.BookOpen(), Disabled: disabled})
				c.Key("ext")
				tag.LinkTag(c, "Docs", extURL, tag.LinkTagOptions{External: true, Disabled: disabled})
				if route.Path() == "/changelog" {
					ui.Text(c, "Reached changelog")
				}
				ui.Button(c, "After")
			})
		})
	}, 480, 120)

	plainRect, ok := tt.Find("Tag 1")
	if !ok {
		t.Fatal("missing Tag 1")
	}
	linkInfo, ok := tt.AccessByRole(ui.RoleLink, "Changelog")
	if !ok || linkInfo.Disabled {
		t.Fatalf("missing native link role on LinkTag: %+v", linkInfo)
	}
	// Tag and LinkTag share the same 24 DIP pill height.
	if math.Abs(float64(linkInfo.Bounds.H-24)) > 1 || math.Abs(float64(plainRect.Y-linkInfo.Bounds.Y)) > 5 {
		t.Fatalf("LinkTag height/alignment mismatch: link=%+v plainText=%+v", linkInfo.Bounds, plainRect)
	}

	extInfo, ok := tt.AccessByRole(ui.RoleLink, "Docs")
	if !ok || extInfo.Description == "" {
		t.Fatalf("expected external link description, got %+v", extInfo)
	}

	// Space does not activate LinkTag; Enter navigates Router.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Changelog") {
		t.Fatal("Tab did not focus Changelog LinkTag")
	}
	tt.Key(0, ui.KeySpace)
	if tt.HasText("Reached changelog") {
		t.Fatal("Space navigated router")
	}
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Reached changelog") {
		t.Fatal("Enter did not navigate router")
	}

	// External LinkTag opens via host URL service.
	if err := tt.Click("Docs"); err != nil {
		t.Fatal(err)
	}
	if got := tt.OpenedURLs(); len(got) != 1 || got[0] != extURL {
		t.Fatalf("OpenedURLs=%v, want [%q]", got, extURL)
	}

	// Disabled and empty URL disable LinkTag and skip Tab stop.
	disabled = true
	tt.Frame()
	if err := tt.Click("Docs"); err != nil {
		t.Fatal(err)
	}
	if len(tt.OpenedURLs()) != 1 {
		t.Fatal("disabled LinkTag opened URL")
	}

	// RTL layout stays within viewport bounds.
	disabled = false
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	rtlLink, ok := tt.AccessByRole(ui.RoleLink, "Changelog")
	if !ok || rtlLink.Bounds.X < 0 || rtlLink.Bounds.X+rtlLink.Bounds.W > 480 {
		t.Fatalf("RTL LinkTag out of bounds: %+v", rtlLink.Bounds)
	}
}

func TestCheckableTagToggleKeyboardAndDisabled(t *testing.T) {
	movies := false
	books := true
	disabled := false
	changes := 0

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Row(c).Padding(16).Gap(8).Children(func() {
			c.Key("movies")
			tag.CheckableTag(c, &movies, "Movies", tag.Options{Icon: icons.Sparkles()}).OnChange(func() {
				changes++
			})
			c.Key("books")
			tag.CheckableTag(c, &books, "Books", tag.Options{Tone: tag.TagSuccess, Variant: tag.Solid, Disabled: disabled})
			c.Key("nil")
			tag.CheckableTag(c, nil, "NilSafe", tag.Options{})
			ui.Button(c, "Next")
		})
	}, 460, 120)

	mInfo, ok := tt.AccessByRole(ui.RoleCheckBox, "Movies")
	if !ok || mInfo.Checked {
		t.Fatalf("Movies initial checkbox info=%+v", mInfo)
	}
	bInfo, ok := tt.AccessByRole(ui.RoleCheckBox, "Books")
	if !ok || !bInfo.Checked {
		t.Fatalf("Books initial checkbox info=%+v", bInfo)
	}
	nInfo, ok := tt.AccessByRole(ui.RoleCheckBox, "NilSafe")
	if !ok || !nInfo.Disabled {
		t.Fatalf("nil-backed CheckableTag must be disabled: %+v", nInfo)
	}

	// Pointer click toggles Movies on.
	tt.ClickAt(mInfo.Bounds.X+mInfo.Bounds.W/2, mInfo.Bounds.Y+mInfo.Bounds.H/2)
	if !movies || changes != 1 {
		t.Fatalf("click toggle movies=%v changes=%d", movies, changes)
	}
	mChecked, _ := tt.AccessByRole(ui.RoleCheckBox, "Movies")
	bAfter, _ := tt.AccessByRole(ui.RoleCheckBox, "Books")
	if mChecked.Bounds != mInfo.Bounds || bAfter.Bounds != bInfo.Bounds {
		t.Fatalf("checking changed filter layout: %v -> %v, %v -> %v",
			mInfo.Bounds, mChecked.Bounds, bInfo.Bounds, bAfter.Bounds)
	}
	// Space key toggles Movies off.
	tt.Key(0, ui.KeySpace)
	if movies || changes != 2 {
		t.Fatalf("Space toggle movies=%v changes=%d", movies, changes)
	}

	// Disable the pressed tag in the build that receives its release.
	x, y := bInfo.Bounds.X+bInfo.Bounds.W/2, bInfo.Bounds.Y+bInfo.Bounds.H/2
	tt.Press(x, y)
	disabled = true
	tt.Release(x, y)
	bInfo, _ = tt.AccessByRole(ui.RoleCheckBox, "Books")
	if !bInfo.Disabled {
		t.Fatal("disabled CheckableTag missing Disabled access state")
	}
	tt.ClickAt(bInfo.Bounds.X+bInfo.Bounds.W/2, bInfo.Bounds.Y+bInfo.Bounds.H/2)
	if !books {
		t.Fatal("disabled CheckableTag mutated value")
	}
	// Focus Movies, then Tab must skip disabled Books and nil NilSafe straight to Next.
	tt.ClickAt(mInfo.Bounds.X+mInfo.Bounds.W/2, mInfo.Bounds.Y+mInfo.Bounds.H/2)
	if !tt.Focused("Movies") {
		t.Fatal("expected focus on Movies")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next") {
		t.Fatal("disabled and nil CheckableTags did not skip Tab focus to Next")
	}
}

func TestTagSpinStopsWhenDisabledByAncestor(t *testing.T) {
	for _, checkable := range []bool{false, true} {
		name := "status"
		if checkable {
			name = "checkable"
		}
		t.Run(name, func(t *testing.T) {
			disabled := false
			checked := true
			opts := tag.Options{Tone: tag.TagProcessing, Icon: icons.RefreshCw(), Spin: true}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Row(c).Padding(16).Disabled(disabled).Children(func() {
					if checkable {
						tag.CheckableTag(c, &checked, "Processing", opts)
					} else {
						tag.Tag(c, "Processing", opts)
					}
				})
			}, 150, 60)
			before := bytes.Clone(tt.Image().Pix)
			tt.Advance(200 * time.Millisecond)
			if bytes.Equal(before, tt.Image().Pix) {
				t.Fatal("enabled tag did not animate")
			}
			disabled = true
			tt.Frame()
			before = bytes.Clone(tt.Image().Pix)
			tt.Advance(200 * time.Millisecond)
			if !bytes.Equal(before, tt.Image().Pix) {
				t.Fatal("tag animated inside a disabled ancestor")
			}
		})
	}
}

func TestTagInkContrastAcrossAppearances(t *testing.T) {
	glyph, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path fill="currentColor" d="M0 0H16V16H0Z"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		tone tag.Tone
		seed ui.Color
	}{
		{name: "Neutral", tone: tag.TagNeutral},
		{name: "Brand", tone: tag.TagBrand},
		{name: "Processing", tone: tag.TagProcessing},
		{name: "Success", tone: tag.TagSuccess},
		{name: "Warning", tone: tag.TagWarning},
		{name: "Danger", tone: tag.TagDanger},
		{name: "Custom gray", seed: ui.Hex("#777777")},
		{name: "Custom lime", seed: ui.Hex("#bef264").Alpha(.5)},
	}
	variants := []tag.Variant{tag.Subtle, tag.Solid, tag.Outline}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/high-contrast=%t", mode, hc), func(t *testing.T) {
				appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
				tok := appearance.Tokens()
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(appearance.Theme)
					ui.Column(c).Fill().Padding(8).Gap(4).Background(tok.Surface.Inset).Children(func() {
						for _, tc := range cases {
							ui.Row(c).Gap(4).Children(func() {
								for _, variant := range variants {
									name := fmt.Sprintf("%s %d", tc.name, variant)
									link := func() {
										tag.LinkTag(c, name, "/status", tag.LinkTagOptions{
											Icon: glyph, Variant: variant, Tone: tc.tone, Color: tc.seed, ReduceMotion: true,
										})
									}
									if mode == theme.AppearanceBlack && variant == tag.Subtle {
										ui.Box(c).Background(tok.Surface.Pressed).Children(link)
									} else {
										link()
									}
								}
							})
						}
					})
				}, 450, 240)

				for _, tc := range cases {
					for _, variant := range variants {
						name := fmt.Sprintf("%s %d", tc.name, variant)
						link, ok := tt.AccessByRole(ui.RoleLink, name)
						if !ok {
							t.Fatalf("missing %s link", name)
						}
						x, y := int(link.Bounds.X), int(link.Bounds.Y+link.Bounds.H/2)
						assertContrast := func(state string) color.RGBA {
							t.Helper()
							img := tt.Image()
							// Sample the opaque glyph and the gap before the label.
							ink, fill := img.RGBAAt(x+12, y), img.RGBAAt(x+21, y)
							ratio := theme.ContrastRatio(ui.RGB(ink.R, ink.G, ink.B), ui.RGB(fill.R, fill.G, fill.B))
							if ratio < theme.ContrastNormalText {
								t.Errorf("%s %s contrast = %.2f, want AA (ink=%v fill=%v)", name, state, ratio, ink, fill)
							}
							return fill
						}
						tt.Move(0, 0)
						rest := assertContrast("resting")
						if mode == theme.AppearanceBlack && variant == tag.Subtle && rest != (color.RGBA{A: 255}) {
							t.Errorf("%s rest = %v, want pure black", name, rest)
						}
						if tc.seed.A > 0 && variant == tag.Solid {
							want := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc}).Tokens().ToneFromSeed(tc.seed).Fill
							if rest != (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
								t.Errorf("%s rest = %v, want custom fill %v", name, rest, want)
							}
						}
						tt.Move(float32(x+12), float32(y))
						hover := assertContrast("hovered")
						tt.Press(float32(x+12), float32(y))
						pressed := assertContrast("pressed")
						tt.Release(0, 0)
						if rest == hover || hover == pressed {
							t.Errorf("%s interaction lost its distinct faces: rest %v, hover %v, pressed %v", name, rest, hover, pressed)
						}
					}
				}
			})
		}
	}
}

func TestOutlineTagInkOnRestingAndPressedParents(t *testing.T) {
	glyph, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path fill="currentColor" d="M0 0H16V16H0Z"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/high-contrast=%t", mode, hc), func(t *testing.T) {
				a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
				tok := a.Tokens()
				parent := tok.Surface.Canvas
				checked := true
				cases := []struct {
					name string
					seed ui.Color
				}{
					{"Gray seed", ui.Hex("#777777")},
					{"Bright seed", ui.Hex("#d0d0d0")},
					{"Processing", ui.Transparent},
				}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(a.Theme)
					ui.Column(c).Fill().Padding(12).Gap(8).Background(parent).Children(func() {
						for _, tc := range cases {
							o := tag.Options{Variant: tag.Outline, Tone: tag.TagProcessing, Color: tc.seed, Icon: glyph, ReduceMotion: true}
							ui.Row(c).Gap(8).Children(func() {
								tag.Tag(c, "Status", o).Label(tc.name + " status")
								tag.LinkTag(c, tc.name+" link", "/status", tag.LinkTagOptions{
									Variant: o.Variant, Tone: o.Tone, Color: o.Color, Icon: glyph, ReduceMotion: true,
								})
								tag.CheckableTag(c, &checked, tc.name+" filter", o)
							})
						}
					})
				}, 560, 140)
				for _, backdrop := range []struct {
					name string
					ink  ui.Color
				}{{"resting parent", tok.Surface.Canvas}, {"pressed parent", tok.Surface.Pressed}} {
					parent = backdrop.ink
					tt.Frame()
					for _, tc := range cases {
						for _, kind := range []string{"status", "link", "filter"} {
							label := tc.name + " " + kind
							b, ok := tt.Find(label)
							if !ok {
								t.Fatalf("missing %s", label)
							}
							x, y := int(b.X), int(b.Y+b.H/2)
							assertContrast := func(state string) {
								t.Helper()
								img := tt.Image()
								ink, fill := img.RGBAAt(x+12, y), img.RGBAAt(x+21, y)
								if ratio := theme.ContrastRatio(ui.RGB(ink.R, ink.G, ink.B), ui.RGB(fill.R, fill.G, fill.B)); ratio < theme.ContrastNormalText {
									t.Errorf("%s on %s in %s state: %.2f:1 (ink %v, fill %v)", label, backdrop.name, state, ratio, ink, fill)
								}
								if state == "rest" && fill != (color.RGBA{R: parent.R, G: parent.G, B: parent.B, A: 255}) {
									t.Errorf("%s outline rest fill = %v, want parent %v", label, fill, parent)
								}
							}
							assertContrast("rest")
							if kind != "status" {
								tt.Move(float32(x+12), float32(y))
								assertContrast("hover")
								tt.Press(float32(x+12), float32(y))
								assertContrast("press")
								tt.Release(0, 0)
							}
						}
					}
				}
			})
		}
	}
}

func TestDisabledTagInkContrast(t *testing.T) {
	glyph, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path fill="currentColor" d="M0 0H16V16H0Z"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			for _, form := range []string{"static", "link", "checkable"} {
				checked := true
				skin := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc}).Theme
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(skin)
					ui.Row(c).Padding(16).Children(func() {
						options := tag.Options{Icon: glyph, Tone: tag.TagDanger, Variant: tag.Solid, Disabled: true}
						switch form {
						case "static":
							tag.Tag(c, "Repository", options).Label("Tag under test")
						case "link":
							tag.LinkTag(c, "Repository", "/docs", tag.LinkTagOptions{
								Icon: glyph, Tone: tag.TagProcessing, Disabled: true,
							}).Label("Tag under test")
						case "checkable":
							tag.CheckableTag(c, &checked, "Repository", options).Label("Tag under test")
						}
					})
				}, 170, 60)
				bounds, ok := tt.Find("Tag under test")
				if !ok {
					t.Fatalf("%s: missing disabled tag", form)
				}
				x, y := int(bounds.X), int(bounds.Y+bounds.H/2)
				img := tt.Image()
				ink, fill := img.RGBAAt(x+12, y), img.RGBAAt(x+21, y)
				a := theme.RelativeLuminance(ui.RGB(ink.R, ink.G, ink.B))
				b := theme.RelativeLuminance(ui.RGB(fill.R, fill.G, fill.B))
				if ratio := (max(a, b) + .05) / (min(a, b) + .05); ratio < 4.5 {
					t.Errorf("%s %s high-contrast=%t disabled ink contrast = %.2f, want >= 4.5 (ink=%v fill=%v)", form, mode, hc, ratio, ink, fill)
				}
			}
		}
	}
}

func TestTagNarrowWrappingCloseTarget(t *testing.T) {
	const label = "A long classification label that has to truncate"
	for _, width := range []int{110, 40} {
		for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			closed := 0
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Row(c).Width(float32(width)).Wrap().Children(func() {
					tag.Tag(c, label, tag.Options{Icon: icons.Tag(), CloseLabel: "Remove item", OnClose: func() { closed++ }})
				})
			}, width, 70)
			tt.SetDirection(dir)
			info, ok := tt.AccessByRole(ui.RoleButton, "Remove item")
			if !ok || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > float32(width) {
				t.Errorf("width=%d direction=%v close bounds=%+v found=%v", width, dir, info.Bounds, ok)
				continue
			}
			if err := tt.Click("Remove item"); err != nil || closed != 1 {
				t.Errorf("width=%d direction=%v close count=%d err=%v", width, dir, closed, err)
			}
		}
	}
}

func TestTagSpinnerDoesNotRepaintOutsideClip(t *testing.T) {
	clipWidth := float32(5)
	paints := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(20, 20).Draw(func(p *ui.Painter, _ ui.Rect) {
			paints++
			// Keep this callback in MyGo's partial-paint list without
			// scheduling a repaint during the assertion interval.
			p.After(time.Hour)
		})
		ui.Box(c).Size(clipWidth, 30).Clip().Children(func() {
			ui.Box(c).Absolute().Left(0).Top(0).Width(120).Children(func() {
				tag.Tag(c, "Processing", tag.Options{Tone: tag.TagProcessing, Icon: icons.RefreshCw(), Spin: true})
			})
		})
	}, 180, 80)
	// The icon starts at least 6 DIP from the left. Leave a one-DIP gap
	// before it so MyGo can call Draw for overflow but none of the icon shows.
	before := paints
	tt.Advance(150 * time.Millisecond)
	if paints != before {
		t.Fatalf("off-clip spinner requested %d extra paints", paints-before)
	}
	clipWidth = 10
	tt.Frame()
	before = paints
	tt.Advance(150 * time.Millisecond)
	if paints == before {
		t.Fatal("partially visible spinner failed to repaint")
	}
}

func TestCheckableTagPressSettlesOnReducedMotion(t *testing.T) {
	selected := false
	tt := ui.NewTester(func(c *ui.Context) { tag.CheckableTag(c, &selected, "Choice", tag.Options{}) }, 140, 60)
	bounds, ok := tt.Find("Choice")
	if !ok {
		t.Fatal("missing choice")
	}
	tt.Press(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	if !tt.FramePending() {
		t.Fatal("press did not animate")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if tt.FramePending() {
		t.Fatal("press continued after reduced motion")
	}
}

func TestOLEDCheckableTagSelectedCrisperThanResting(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	selected, resting := true, false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Row(c).Fill().Padding(16).Gap(12).AlignItems(ui.Center).Background(tok.Surface.Canvas).Children(func() {
			c.Key("selected")
			tag.CheckableTag(c, &selected, "Selected", tag.Options{Tone: tag.TagProcessing, ReduceMotion: true})
			c.Key("resting")
			tag.CheckableTag(c, &resting, "Resting", tag.Options{Tone: tag.TagProcessing, ReduceMotion: true})
		})
	}, 260, 64)

	selNode, ok := tt.AccessByRole(ui.RoleCheckBox, "Selected")
	if !ok {
		t.Fatal("missing Selected checkable tag")
	}
	restNode, ok := tt.AccessByRole(ui.RoleCheckBox, "Resting")
	if !ok {
		t.Fatal("missing Resting checkable tag")
	}
	img := tt.Image()
	selBg := img.RGBAAt(int(selNode.Bounds.X+3), int(selNode.Bounds.Y+selNode.Bounds.H/2))
	restBg := img.RGBAAt(int(restNode.Bounds.X+3), int(restNode.Bounds.Y+restNode.Bounds.H/2))
	selLum := int(selBg.R) + int(selBg.G) + int(selBg.B)
	restLum := int(restBg.R) + int(restBg.G) + int(restBg.B)
	if selLum <= restLum {
		t.Fatalf("OLED selected CheckableTag fill (%v) must be elevated above resting (%v)", selBg, restBg)
	}
	selEdge := img.RGBAAt(int(selNode.Bounds.X+selNode.Bounds.W/2), int(selNode.Bounds.Y))
	restEdge := img.RGBAAt(int(restNode.Bounds.X+restNode.Bounds.W/2), int(restNode.Bounds.Y))
	if int(selEdge.R)+int(selEdge.G)+int(selEdge.B) <= int(restEdge.R)+int(restEdge.G)+int(restEdge.B) {
		t.Fatalf("OLED selected CheckableTag border (%v) must be crisper/brighter than resting (%v)", selEdge, restEdge)
	}
}

func TestDarkAndOLEDSolidWarningTagUsesCrispAmberWithDarkInk(t *testing.T) {
	glyph, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path fill="currentColor" d="M0 0H16V16H0Z"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Box(c).Fill().Center().Background(tok.Surface.Canvas).Children(func() {
					tag.Tag(c, "Warning", tag.Options{Tone: tag.TagWarning, Variant: tag.Solid, Icon: glyph})
				})
			}, 160, 64)
			bounds, ok := tt.Find("Warning")
			if !ok {
				t.Fatal("missing Warning text")
			}
			img := tt.Image()
			fill := img.RGBAAt(int(bounds.X-2), int(bounds.Y+bounds.H/2))
			ink := img.RGBAAt(int(bounds.X-10), int(bounds.Y+bounds.H/2))
			ratio := theme.ContrastRatio(ui.RGB(ink.R, ink.G, ink.B), ui.RGB(fill.R, fill.G, fill.B))
			if ratio < 7.0 {
				t.Fatalf("%s solid warning contrast = %.2f (ink=%v fill=%v), want >= 7.0", mode, ratio, ink, fill)
			}
			if fill.R < 180 {
				t.Fatalf("%s solid warning fill %v looks muddy brown, want warm amber", mode, fill)
			}
		})
	}
}

func TestTagPillDotCheckableAndOutlineInkEquivalence(t *testing.T) {
	t.Run("Pill and Dot precedence on Tag and CheckableTag", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tok := app.Tokens()
		checked := true
		closed := 0
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			ui.Column(c).Fill().Padding(16).Gap(8).Background(tok.Surface.Canvas).Children(func() {
				c.Key("plain")
				tag.Tag(c, "Plain", tag.Options{Tone: tag.TagSuccess}).Label("Plain tag")
				c.Key("pill-dot")
				tag.Tag(c, "Live", tag.Options{Tone: tag.TagSuccess, Pill: true, Dot: true, CloseLabel: "Close Live", OnClose: func() { closed++ }}).Label("Pill dot tag")
				c.Key("icon-over-dot")
				tag.Tag(c, "IconWins", tag.Options{Tone: tag.TagSuccess, Dot: true, Icon: icons.Check()}).Label("Icon wins tag")
				c.Key("spin-over-dot")
				tag.Tag(c, "SpinWins", tag.Options{Tone: tag.TagSuccess, Dot: true, Spin: true}).Label("Spin wins tag")
				c.Key("checkable")
				tag.CheckableTag(c, &checked, "Filter", tag.Options{Tone: tag.TagSuccess, Pill: true, Dot: true, ReduceMotion: true})
			})
		}, 320, 220)

		pillRect, ok := tt.Find("Pill dot tag")
		if !ok {
			t.Fatal("missing Pill dot tag")
		}
		img := tt.Image()
		canvasRGBA := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
		if corner := img.RGBAAt(int(pillRect.X), int(pillRect.Y)); corner != canvasRGBA {
			t.Fatalf("Pill tag top-left corner = %v, want rounded-away canvas %v", corner, canvasRGBA)
		}

		markRGBA := color.RGBA{R: tok.Status.Success.Mark.R, G: tok.Status.Success.Mark.G, B: tok.Status.Success.Mark.B, A: 255}
		foundDot := false
		for y := int(pillRect.Y); y < int(pillRect.Y+pillRect.H); y++ {
			for x := int(pillRect.X); x < int(pillRect.X+16); x++ {
				if img.RGBAAt(x, y) == markRGBA {
					foundDot = true
					break
				}
			}
		}
		if !foundDot {
			t.Fatalf("Pill dot tag did not render tone.Mark %v dot", markRGBA)
		}

		dotText, _ := tt.Find("Live")
		spinText, _ := tt.Find("SpinWins")
		spinTag, _ := tt.Find("Spin wins tag")
		if (spinText.X - spinTag.X) >= (dotText.X - pillRect.X) {
			t.Fatalf("Spin did not suppress Dot: spinText offset=%.1f dotText offset=%.1f", spinText.X-spinTag.X, dotText.X-pillRect.X)
		}

		if err := tt.Click("Close Live"); err != nil {
			t.Fatalf("close pill dot tag: %v", err)
		}
		if closed != 1 {
			t.Fatalf("pill dot tag close count = %d, want 1", closed)
		}

		cb, ok := tt.AccessByRole(ui.RoleCheckBox, "Filter")
		if !ok || !cb.Checked {
			t.Fatalf("checkable pill+dot tag initial state: found=%v checked=%v", ok, cb.Checked)
		}
		if err := tt.Click("Filter"); err != nil {
			t.Fatalf("toggle checkable pill+dot tag: %v", err)
		}
		if checked {
			t.Fatal("checkable pill+dot tag did not toggle off")
		}
	})

	t.Run("Outline tag ink preserves contrast across built-in tones and disabled states", func(t *testing.T) {
		glyph, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path fill="currentColor" d="M0 0H16V16H0Z"/></svg>`))
		if err != nil {
			t.Fatal(err)
		}
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			for _, disabled := range []bool{false, true} {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
				tok := app.Tokens()
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, app)
					ui.Row(c).Fill().Padding(12).Gap(8).Background(tok.Surface.Canvas).Children(func() {
						for i, tone := range []tag.Tone{tag.TagNeutral, tag.TagBrand, tag.TagProcessing, tag.TagSuccess, tag.TagWarning, tag.TagDanger} {
							c.Key(i)
							tag.Tag(c, "A", tag.Options{
								Tone:     tone,
								Variant:  tag.Outline,
								Icon:     glyph,
								Disabled: disabled,
							}).Label(fmt.Sprintf("outline-%d", i))
						}
					})
				}, 480, 60)
				img := tt.Image()
				for i := range 6 {
					b, ok := tt.Find(fmt.Sprintf("outline-%d", i))
					if !ok {
						t.Fatalf("mode=%s disabled=%t missing outline-%d", mode, disabled, i)
					}
					x, y := int(b.X), int(b.Y+b.H/2)
					ink, fill := img.RGBAAt(x+12, y), img.RGBAAt(x+21, y)
					ratio := theme.ContrastRatio(ui.RGB(ink.R, ink.G, ink.B), ui.RGB(fill.R, fill.G, fill.B))
					if ratio < theme.ContrastNormalText {
						t.Errorf("mode=%s disabled=%t tone=%d outline contrast=%.2f < %.1f (ink=%v fill=%v)", mode, disabled, i, ratio, theme.ContrastNormalText, ink, fill)
					}
				}
			}
		}
	})
}

func TestTagProcessingFollowsRawLiveThemeAccentSeed(t *testing.T) {
	rawSeed := ui.Hex("#f5d742")
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			app.Theme.Accent = rawSeed
			tok := app.Tokens()
			if tok.AccentSeed() != rawSeed {
				t.Fatalf("mode=%s AccentSeed = %v, want %v", mode, tok.AccentSeed(), rawSeed)
			}
			if mode == theme.AppearanceLight && tok.Action.Primary == rawSeed {
				t.Fatalf("expected Light Action.Primary to be contrast-fitted away from %v", rawSeed)
			}
			wantTone := tok.ToneFromSeed(rawSeed)
			wantFill := color.RGBA{R: wantTone.Fill.R, G: wantTone.Fill.G, B: wantTone.Fill.B, A: 255}

			checked := true
			selected := []string{"go"}
			items := []tag.AnimatedItem{{ID: "go", Label: "Go"}}
			var animRect ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(12).Gap(8).Background(tok.Surface.Canvas).Children(func() {
					ui.Row(c).Gap(8).Children(func() {
						tag.Tag(c, "Proc", tag.Options{
							Tone:         tag.TagProcessing,
							Variant:      tag.Solid,
							ReduceMotion: true,
						}).Label("ProcTag")
						tag.LinkTag(c, "Link", "https://example.com", tag.LinkTagOptions{
							Tone:         tag.TagProcessing,
							Variant:      tag.Solid,
							ReduceMotion: true,
						}).Label("ProcLink")
						tag.CheckableTag(c, &checked, "Check", tag.Options{
							Tone:         tag.TagProcessing,
							Variant:      tag.Solid,
							ReduceMotion: true,
						}).Label("ProcCheck")
					})
					tag.AnimatedTags(c, &selected, items, tag.AnimatedTagsOptions{
						Tone:         tag.TagProcessing,
						Variant:      tag.Solid,
						ReduceMotion: true,
					})
				})
			}, 360, 160)
			tt.SetLocale("en")
			tt.Frame()
			img := tt.Image()
			for _, label := range []string{"ProcTag", "ProcLink", "ProcCheck"} {
				bounds, ok := tt.Find(label)
				if !ok {
					t.Fatalf("mode=%s missing %s", mode, label)
				}
				got := img.RGBAAt(int(bounds.X+bounds.W/2), int(bounds.Y)+2)
				if got != wantFill {
					t.Fatalf("mode=%s %s fill = %v, want ToneFromSeed(rawSeed) %v (Action.Primary=%v)", mode, label, got, wantFill, tok.Action.Primary)
				}
			}
			animNode, ok := tt.AccessByRole(ui.RoleButton, "Remove Go")
			if !ok {
				t.Fatalf("mode=%s missing selected AnimatedTags pill", mode)
			}
			animRect = animNode.Bounds
			if got := img.RGBAAt(int(animRect.X+animRect.W/2), int(animRect.Y)+2); got != wantFill {
				t.Fatalf("mode=%s AnimatedTags selected pill fill = %v, want ToneFromSeed(rawSeed) %v (Action.Primary=%v)", mode, got, wantFill, tok.Action.Primary)
			}
		})
	}
}
