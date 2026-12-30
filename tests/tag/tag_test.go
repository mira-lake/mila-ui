package tag_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func tagTone(v tag.Tone) func() tag.Tone { return func() tag.Tone { return v } }

func tagColor(v s.Color) func() s.Color {
	if !v.IsSet() {
		return nil
	}
	return func() s.Color { return v }
}

func tagIcon(v *ui.SVG) func() *ui.SVG {
	if v == nil {
		return nil
	}
	return func() *ui.SVG { return v }
}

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
	showTag2 := ui.NewSignal(true)
	showTag3 := ui.NewSignal(true)
	prevented := 0
	disabledClose := ui.NewSignal(false)
	disabledFired := 0

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Padding(16), s.Gap(8), s.Wrap(true)).Children(func() {
			tag.Tag("Tag 1", tag.Options{})

			tag.Tag("Prevent Default", tag.Options{
				OnClose: func() { prevented++ },
			})

			ui.Show(showTag2, func() {
				tag.Tag("Tag 2", tag.Options{
					CloseIcon: icons.CircleX,
					OnClose:   func() { showTag2.Set(false) },
				})
			})

			ui.Show(showTag3, func() {
				tag.Tag("Tag 3", tag.Options{
					CloseIcon:  icons.Trash2,
					CloseLabel: prop.Str("Delete Tag 3"),
					OnClose:    func() { showTag3.Set(false) },
				})
			})

			tag.Tag("Locked", tag.Options{
				OnClose: func() { disabledFired++ },
			}).Disabled(disabledClose)
		})
	}, testkit.WithSize(640, 160), testkit.WithMode(theme.AppearanceDark))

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
	tt.MustClick("Remove Prevent Default")
	if prevented != 1 {
		t.Fatalf("prevented=%d, want 1", prevented)
	}
	if _, ok := tt.Find("Prevent Default"); !ok {
		t.Fatal("Prevent Default tag disappeared without host removal")
	}

	// Custom close icon + keyboard Delete removes Tag 2.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Remove Tag 2") && tt.Focused("Remove Prevent Default") {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("Remove Tag 2") {
		t.Fatal("expected focus on Remove Tag 2")
	}
	tt.Key(0, ui.KeyDelete)
	if showTag2.Peek() {
		t.Fatal("Delete shortcut did not trigger OnClose on Tag 2")
	}
	if _, ok := tt.Find("Tag 2"); ok {
		t.Fatal("removed Tag 2 still rendered")
	}

	// Custom CloseLabel + pointer click removes Tag 3.
	tt.MustClick("Delete Tag 3")
	if showTag3.Peek() {
		t.Fatal("click on custom CloseLabel did not close Tag 3")
	}

	// Disabled closable tag blocks activation and skips Tab focus.
	disabledClose.Set(true)
	tt.Frame()
	info := tt.MustAccessByRole(ui.RoleButton, "Remove Locked")
	if !info.Disabled {
		t.Fatalf("expected disabled close button, got %+v", info)
	}
	_ = tt.Click("Remove Locked")
	if disabledFired != 0 {
		t.Fatalf("disabled close button fired %d times", disabledFired)
	}
}

func TestTagLabelsFollowCurrentSource(t *testing.T) {
	first, second := ui.NewSignal("One"), ui.NewSignal("Two")
	source := ui.NewSignal(first)
	checked := ui.NewSignal(false)
	var reads [3]int
	label := func(i int, prefix string) func() string {
		return func() string {
			reads[i]++
			return prefix + source.Get().Get()
		}
	}
	tt := testkit.New(t, func() {
		ui.Column().Children(func() {
			tag.Tag(label(0, "Item "), tag.Options{OnClose: func() {}})
			tag.LinkTag(label(1, "Link "), "/docs", tag.LinkTagOptions{})
			tag.CheckableTag(checked, label(2, "Filter "), tag.Options{})
		})
	})
	tt.SetLocale("en")
	assertLabels := func(suffix string, samples int) {
		t.Helper()
		tt.MustFind("Item " + suffix)
		tt.MustAccessByRole(ui.RoleButton, "Remove Item "+suffix)
		tt.MustAccessByRole(ui.RoleLink, "Link "+suffix)
		tt.MustAccessByRole(ui.RoleCheckBox, "Filter "+suffix)
		if reads != [3]int{samples, samples, samples} {
			t.Fatalf("label reads = %v, want %d per tag", reads, samples)
		}
	}
	assertLabels("One", 1)
	source.Set(second)
	tt.Frame()
	assertLabels("Two", 2)
	first.Set("Stale")
	tt.Frame()
	assertLabels("Two", 2)
	second.Set("Current")
	tt.Frame()
	assertLabels("Current", 3)
}

func TestTagStatusVariantsColorsAndPaintDrivenSpin(t *testing.T) {
	reduceOpt := ui.NewSignal(false)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Gap(10), s.Width(600)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
				tag.Tag("success", tag.Options{Tone: tagTone(tag.Success), Icon: icons.CircleCheck})
				theme.WithReducedMotion(reduceOpt, func() {
					tag.Tag("processing", tag.Options{Tone: tagTone(tag.Processing), Icon: icons.RefreshCw, Spin: prop.True})
				})
				tag.Tag("warning", tag.Options{Tone: tagTone(tag.Warning), Icon: icons.CircleAlert})
				tag.Tag("error", tag.Options{Tone: tagTone(tag.Danger), Icon: icons.CircleX})
				tag.Tag("default", tag.Options{Tone: tagTone(tag.Neutral), Icon: icons.Clock})
			})
			ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
				for _, v := range []tag.Variant{tag.Solid, tag.Outline, tag.Subtle} {
					tag.Tag("brand", tag.Options{Tone: tagTone(tag.Brand), Variant: v})
					tag.Tag("violet", tag.Options{Color: tagColor(s.Hex("#7c3aed")), Variant: v})
					tag.Tag("amber", tag.Options{Color: tagColor(s.Hex("#fde047")), Variant: v, Borderless: v == tag.Subtle})
				}
			})
			ui.Box().Style(s.Width(110)).Children(func() {
				tag.Tag("Long classification label that truncates cleanly", tag.Options{Icon: icons.Tag})
			})
		})
	}, testkit.WithSize(620, 260), testkit.WithMode(theme.AppearanceDark))

	// Let the first paint publish inherited availability.
	tt.SettleFrames(2)
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("spinning status tag left FrameRequested/Animating true at rest")
	}

	procText := tt.MustFind("processing")
	iconRegion := ui.Rect{X: max(0, procText.X-24), Y: procText.Y - 4, W: 24, H: procText.H + 8}
	snap0 := encodeSubImage(t, tt.Image(), iconRegion)

	tt.AssertBudget("paint-driven spin 150ms", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		tt.Advance(150 * time.Millisecond)
	})
	snap1 := encodeSubImage(t, tt.Image(), iconRegion)
	if bytes.Equal(snap0, snap1) {
		t.Fatal("processing icon pixels did not rotate across 150ms")
	}

	// Explicit ReduceMotion option freezes icon rotation and clears timers.
	reduceOpt.Set(true)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatalf("ReduceMotion option left %d active timers", tt.Timers())
	}
	frozen0 := encodeSubImage(t, tt.Image(), iconRegion)
	tt.Advance(150 * time.Millisecond)
	frozen1 := encodeSubImage(t, tt.Image(), iconRegion)
	if !bytes.Equal(frozen0, frozen1) {
		t.Fatal("ReduceMotion option still rotated status icon")
	}

	// System ReduceMotion preference also freezes rotation in light mode.
	reduceOpt.Set(false)
	tt.SetMode(theme.AppearanceLight)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatalf("system ReduceMotion preference left %d active timers", tt.Timers())
	}
	sys0 := encodeSubImage(t, tt.Image(), iconRegion)
	tt.Advance(150 * time.Millisecond)
	sys1 := encodeSubImage(t, tt.Image(), iconRegion)
	if !bytes.Equal(sys0, sys1) {
		t.Fatal("system ReduceMotion preference still rotated status icon")
	}
}

func TestLinkTagNavigationHeightAndRTL(t *testing.T) {
	router := ui.NewRouter("/home")
	disabled := ui.NewSignal(false)
	extURL := "https://example.com/docs"

	tt := testkit.New(t, func() {
		router.View(func(route *ui.Route) {
			ui.Row().Style(s.Padding(16), s.Gap(8), s.Align(s.Center)).Children(func() {
				tag.Tag("Tag 1", tag.Options{})
				tag.LinkTag("Changelog", "/changelog", tag.LinkTagOptions{Tone: tagTone(tag.Brand), Icon: icons.BookOpen}).Disabled(disabled)
				tag.LinkTag("Docs", extURL, tag.LinkTagOptions{External: true}).Disabled(disabled)
				if route.Path() == "/changelog" {
					ui.Text("Reached changelog")
				}
				ui.Button("After")
			})
		})
	}, testkit.WithSize(480, 120), testkit.WithMode(theme.AppearanceDark))

	plainRect := tt.MustFind("Tag 1")
	linkInfo := tt.MustAccessByRole(ui.RoleLink, "Changelog")
	if linkInfo.Disabled {
		t.Fatalf("unexpected disabled state on LinkTag: %+v", linkInfo)
	}
	if math.Abs(float64(linkInfo.Bounds.H-24)) > 1 || math.Abs(float64(plainRect.Y-linkInfo.Bounds.Y)) > 5 {
		t.Fatalf("LinkTag height/alignment mismatch: link=%+v plainText=%+v", linkInfo.Bounds, plainRect)
	}

	extInfo := tt.MustAccessByRole(ui.RoleLink, "Docs")
	if extInfo.Description == "" {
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
	tt.MustClick("Docs")
	if got := tt.OpenedURLs(); len(got) != 1 || got[0] != extURL {
		t.Fatalf("OpenedURLs=%v, want [%q]", got, extURL)
	}

	// Disabled LinkTag does not open URL.
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Docs")
	if len(tt.OpenedURLs()) != 1 {
		t.Fatal("disabled LinkTag opened URL")
	}

	// RTL layout stays within viewport bounds.
	disabled.Set(false)
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	rtlLink := tt.MustAccessByRole(ui.RoleLink, "Changelog")
	if rtlLink.Bounds.X < 0 || rtlLink.Bounds.X+rtlLink.Bounds.W > 480 {
		t.Fatalf("RTL LinkTag out of bounds: %+v", rtlLink.Bounds)
	}
}

func TestCheckableTagToggleKeyboardReadOnlyAndReleaseGuard(t *testing.T) {
	movies := ui.NewSignal(false)
	books := ui.NewSignal(true)
	roSource := ui.NewSignal(true)
	disabled := ui.NewSignal(false)
	ancestorDis := ui.NewSignal(false)
	changes := 0

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Padding(16), s.Gap(8)).Children(func() {
			tag.CheckableTag(movies, "Movies", tag.Options{Icon: icons.Sparkles}).OnChange(func() {
				changes++
			})
			ui.Box().Disabled(ancestorDis).Children(func() {
				tag.CheckableTag(books, "Books", tag.Options{Tone: tagTone(tag.Success), Variant: tag.Solid}).Disabled(disabled)
			})
			tag.CheckableTag(nil, "NilSafe", tag.Options{})
			tag.CheckableTag(roSource, "ReadOnly", tag.Options{}).Disabled(true)
			ui.Button("Next")
		})
	}, testkit.WithSize(560, 120), testkit.WithMode(theme.AppearanceDark))

	mInfo := tt.MustAccessByRole(ui.RoleCheckBox, "Movies")
	if mInfo.Checked {
		t.Fatalf("Movies initial checkbox info=%+v", mInfo)
	}
	bInfo := tt.MustAccessByRole(ui.RoleCheckBox, "Books")
	if !bInfo.Checked {
		t.Fatalf("Books initial checkbox info=%+v", bInfo)
	}
	nInfo := tt.MustAccessByRole(ui.RoleCheckBox, "NilSafe")
	if !nInfo.Disabled {
		t.Fatalf("nil-backed CheckableTag must be disabled: %+v", nInfo)
	}
	roInfo := tt.MustAccessByRole(ui.RoleCheckBox, "ReadOnly")
	if !roInfo.Disabled || !roInfo.Checked {
		t.Fatalf("read-only Memo CheckableTag must render checked+disabled: %+v", roInfo)
	}

	// Pointer click toggles Movies on.
	mCenter := ui.Point{X: mInfo.Bounds.X + mInfo.Bounds.W/2, Y: mInfo.Bounds.Y + mInfo.Bounds.H/2}
	tt.ClickAt(mCenter)
	if !movies.Peek() || changes != 1 {
		t.Fatalf("click toggle movies=%v changes=%d", movies.Peek(), changes)
	}
	mChecked := tt.MustAccessByRole(ui.RoleCheckBox, "Movies")
	bAfter := tt.MustAccessByRole(ui.RoleCheckBox, "Books")
	if mChecked.Bounds != mInfo.Bounds || bAfter.Bounds != bInfo.Bounds {
		t.Fatalf("checking changed filter layout: %v -> %v, %v -> %v",
			mInfo.Bounds, mChecked.Bounds, bInfo.Bounds, bAfter.Bounds)
	}

	// Aborted off-element release must not swallow the next keyboard Space toggle.
	tt.Press(mCenter, 0)
	tt.Release(ui.Point{X: 2, Y: 2})
	tt.Key(0, ui.KeySpace)
	if movies.Peek() || changes != 2 {
		t.Fatalf("Space toggle after off-element release failed: movies=%v changes=%d", movies.Peek(), changes)
	}

	// Ancestor disabling during press->release blocks mutation.
	bCenter := ui.Point{X: bInfo.Bounds.X + bInfo.Bounds.W/2, Y: bInfo.Bounds.Y + bInfo.Bounds.H/2}
	tt.Press(bCenter, 0)
	ancestorDis.Set(true)
	tt.Release(bCenter)
	if !books.Peek() {
		t.Fatal("ancestor-disabled CheckableTag mutated on release")
	}
	ancestorDis.Set(false)
	tt.Frame()

	// Explicit option disabling during press->release blocks mutation.
	tt.Press(bCenter, 0)
	disabled.Set(true)
	tt.Release(bCenter)
	bInfo = tt.MustAccessByRole(ui.RoleCheckBox, "Books")
	if !bInfo.Disabled {
		t.Fatal("disabled CheckableTag missing Disabled access state")
	}
	tt.ClickAt(bCenter)
	if !books.Peek() {
		t.Fatal("disabled CheckableTag mutated value")
	}

	// Focus Movies, then Tab must skip disabled Books, nil NilSafe, and read-only ReadOnly straight to Next.
	tt.ClickAt(mCenter)
	if !tt.Focused("Movies") {
		t.Fatal("expected focus on Movies")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next") {
		t.Fatal("disabled, nil, and read-only CheckableTags did not skip Tab focus to Next")
	}
}

func TestTagSpinStopsWhenDisabledByAncestor(t *testing.T) {
	for _, checkable := range []bool{false, true} {
		name := "status"
		if checkable {
			name = "checkable"
		}
		t.Run(name, func(t *testing.T) {
			disabled := ui.NewSignal(false)
			checked := ui.NewSignal(true)
			opts := tag.Options{Tone: tagTone(tag.Processing), Icon: icons.RefreshCw, Spin: prop.True}
			tt := testkit.New(t, func() {
				ui.Row().Style(s.Padding(16)).Disabled(disabled).Children(func() {
					if checkable {
						tag.CheckableTag(checked, "Processing", opts)
					} else {
						tag.Tag("Processing", opts)
					}
				})
			}, testkit.WithSize(150, 60))

			before := bytes.Clone(tt.Image().Pix)
			tt.Advance(200 * time.Millisecond)
			if bytes.Equal(before, tt.Image().Pix) {
				t.Fatal("enabled tag did not animate")
			}
			disabled.Set(true)
			tt.SettleFrames(2)
			if tt.Timers() != 0 {
				t.Fatalf("disabled ancestor left %d active timers", tt.Timers())
			}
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
		seed s.Color
	}{
		{name: "Neutral", tone: tag.Neutral},
		{name: "Brand", tone: tag.Brand},
		{name: "Processing", tone: tag.Processing},
		{name: "Success", tone: tag.Success},
		{name: "Warning", tone: tag.Warning},
		{name: "Danger", tone: tag.Danger},
		{name: "Custom gray", seed: s.Hex("#777777")},
		{name: "Custom lime", seed: s.Hex("#bef264").Alpha(.5)},
	}
	variants := []tag.Variant{tag.Subtle, tag.Solid, tag.Outline}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/high-contrast=%t", mode, hc), func(t *testing.T) {
				appOpts := theme.AppearanceOptions{Mode: mode, HighContrast: hc}
				tok := theme.ResolveOptions(appOpts, false)
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(8), s.Gap(4), s.Background(tok.Surface.Inset)).Children(func() {
						for _, tc := range cases {
							ui.Row().Style(s.Gap(4)).Children(func() {
								for _, variant := range variants {
									name := fmt.Sprintf("%s %d", tc.name, variant)
									link := func() {
										tag.LinkTag(name, "/status", tag.LinkTagOptions{
											Icon: tagIcon(glyph), Variant: variant, Tone: tagTone(tc.tone), Color: tagColor(tc.seed),
										})
									}
									if mode == theme.AppearanceBlack && variant == tag.Subtle {
										ui.Box().Style(s.Background(tok.Surface.Pressed)).Children(link)
									} else {
										link()
									}
								}
							})
						}
					})
				}, testkit.WithSize(450, 240), testkit.WithAppearanceOptions(appOpts), testkit.WithReduceMotion(true))

				for _, tc := range cases {
					for _, variant := range variants {
						name := fmt.Sprintf("%s %d", tc.name, variant)
						link := tt.MustAccessByRole(ui.RoleLink, name)
						x, y := int(link.Bounds.X), int(link.Bounds.Y+link.Bounds.H/2)
						assertContrast := func(state string) color.RGBA {
							t.Helper()
							img := tt.Image()
							ink, fill := img.RGBAAt(x+12, y), img.RGBAAt(x+21, y)
							ratio := theme.ContrastRatio(s.RGB(ink.R, ink.G, ink.B), s.RGB(fill.R, fill.G, fill.B))
							if ratio < theme.ContrastNormalText {
								t.Errorf("%s %s contrast = %.2f, want AA (ink=%v fill=%v)", name, state, ratio, ink, fill)
							}
							return fill
						}
						tt.MoveTo(ui.Point{X: 0, Y: 0})
						rest := assertContrast("resting")
						if mode == theme.AppearanceBlack && variant == tag.Subtle && rest != (color.RGBA{A: 255}) {
							t.Errorf("%s rest = %v, want pure black", name, rest)
						}
						if tc.seed.A > 0 && variant == tag.Solid {
							want := tok.ToneFromSeed(tc.seed).Fill
							if rest != (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
								t.Errorf("%s rest = %v, want custom fill %v", name, rest, want)
							}
						}
						pt := ui.Point{X: float32(x + 12), Y: float32(y)}
						tt.MoveTo(pt)
						hover := assertContrast("hovered")
						tt.Press(pt, 0)
						pressed := assertContrast("pressed")
						tt.Release(ui.Point{X: 0, Y: 0})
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
				appOpts := theme.AppearanceOptions{Mode: mode, HighContrast: hc}
				tok := theme.ResolveOptions(appOpts, false)
				parentSig := ui.NewSignal(tok.Surface.Canvas)
				checked := ui.NewSignal(true)
				cases := []struct {
					name string
					seed s.Color
				}{
					{"Gray seed", s.Hex("#777777")},
					{"Bright seed", s.Hex("#d0d0d0")},
					{"Processing", s.Transparent},
				}
				tt := testkit.New(t, func() {
					ui.Column().Style(
						s.Size(s.Fill, s.Fill),
						s.Padding(12),
						s.Gap(8),
						s.Dynamic(func() s.Attr { return s.Background(parentSig.Get()) }),
					).Children(func() {
						for _, tc := range cases {
							o := tag.Options{Variant: tag.Outline, Tone: tagTone(tag.Processing), Color: tagColor(tc.seed), Icon: tagIcon(glyph)}
							ui.Row().Style(s.Gap(8)).Children(func() {
								tag.Tag("Status", o).Label(tc.name + " status")
								tag.LinkTag(tc.name+" link", "/status", tag.LinkTagOptions{
									Variant: o.Variant, Tone: o.Tone, Color: o.Color, Icon: tagIcon(glyph),
								})
								tag.CheckableTag(checked, tc.name+" filter", o)
							})
						}
					})
				}, testkit.WithSize(560, 140), testkit.WithAppearanceOptions(appOpts), testkit.WithReduceMotion(true))

				for _, backdrop := range []struct {
					name string
					ink  s.Color
				}{{"resting parent", tok.Surface.Canvas}, {"pressed parent", tok.Surface.Pressed}} {
					parentSig.Set(backdrop.ink)
					tt.Frame()
					for _, tc := range cases {
						for _, kind := range []string{"status", "link", "filter"} {
							label := tc.name + " " + kind
							b := tt.MustFind(label)
							x, y := int(b.X), int(b.Y+b.H/2)
							assertContrast := func(state string) {
								t.Helper()
								img := tt.Image()
								ink, fill := img.RGBAAt(x+12, y), img.RGBAAt(x+21, y)
								if ratio := theme.ContrastRatio(s.RGB(ink.R, ink.G, ink.B), s.RGB(fill.R, fill.G, fill.B)); ratio < theme.ContrastNormalText {
									t.Errorf("%s on %s in %s state: %.2f:1 (ink %v, fill %v)", label, backdrop.name, state, ratio, ink, fill)
								}
								if state == "rest" && fill != (color.RGBA{R: backdrop.ink.R, G: backdrop.ink.G, B: backdrop.ink.B, A: 255}) {
									t.Errorf("%s outline rest fill = %v, want parent %v", label, fill, backdrop.ink)
								}
							}
							assertContrast("rest")
							if kind != "status" {
								pt := ui.Point{X: float32(x + 12), Y: float32(y)}
								tt.MoveTo(pt)
								assertContrast("hover")
								tt.Press(pt, 0)
								assertContrast("press")
								tt.Release(ui.Point{X: 0, Y: 0})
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
				checked := ui.NewSignal(true)
				tt := testkit.New(t, func() {
					ui.Row().Style(s.Padding(16)).Children(func() {
						options := tag.Options{Icon: tagIcon(glyph), Tone: tagTone(tag.Danger), Variant: tag.Solid}
						switch form {
						case "static":
							tag.Tag("Repository", options).Disabled(true).Label("Tag under test")
						case "link":
							tag.LinkTag("Repository", "/docs", tag.LinkTagOptions{
								Icon: tagIcon(glyph), Tone: tagTone(tag.Processing),
							}).Disabled(true).Label("Tag under test")
						case "checkable":
							tag.CheckableTag(checked, "Repository", options).Disabled(true).Label("Tag under test")
						}
					})
				}, testkit.WithSize(170, 60), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: mode, HighContrast: hc}))

				bounds := tt.MustFind("Tag under test")
				x, y := int(bounds.X), int(bounds.Y+bounds.H/2)
				img := tt.Image()
				ink, fill := img.RGBAAt(x+12, y), img.RGBAAt(x+21, y)
				a := theme.RelativeLuminance(s.RGB(ink.R, ink.G, ink.B))
				b := theme.RelativeLuminance(s.RGB(fill.R, fill.G, fill.B))
				if ratio := (max(a, b) + .05) / (min(a, b) + .05); ratio < 4.5 {
					t.Errorf("%s %s high-contrast=%t disabled ink contrast = %.2f, want >= 4.5 (ink=%v fill=%v)", form, mode, hc, ratio, ink, fill)
				}
			}
		}
	}
}

func TestTagNarrowWrappingCloseTarget(t *testing.T) {
	const label = "A long classification label that has to truncate"
	for _, width := range []float32{110, 40} {
		for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			closed := 0
			tt := testkit.New(t, func() {
				ui.Row().Style(s.Width(width), s.Wrap(true)).Children(func() {
					tag.Tag(label, tag.Options{Icon: icons.Tag, CloseLabel: prop.Str("Remove item"), OnClose: func() { closed++ }})
				})
			}, testkit.WithSize(width, 70))
			tt.SetDirection(dir)
			info, ok := tt.AccessByRole(ui.RoleButton, "Remove item")
			if !ok || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > width {
				t.Errorf("width=%v direction=%v close bounds=%+v found=%v", width, dir, info.Bounds, ok)
				continue
			}
			if err := tt.Click("Remove item"); err != nil || closed != 1 {
				t.Errorf("width=%v direction=%v close count=%d err=%v", width, dir, closed, err)
			}
		}
	}
}

func TestTagSpinnerDoesNotRepaintOutsideClip(t *testing.T) {
	clipWidth := ui.NewSignal(float32(5))
	tt := testkit.New(t, func() {
		ui.Box().Style(
			s.Dynamic(func() s.Attr { return s.Size(s.Px(clipWidth.Get()), 30) }),
			s.Overflow(s.Clip),
		).Children(func() {
			ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(120)).Children(func() {
				tag.Tag("Processing", tag.Options{Tone: tagTone(tag.Processing), Icon: icons.RefreshCw, Spin: prop.True})
			})
		})
	}, testkit.WithSize(180, 80))

	// The icon starts at least 6 DIP from the left; with clipWidth=5 none of it shows.
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatalf("off-clip spinner left %d active timers", tt.Timers())
	}
	before := tt.Stats().Painted
	tt.Advance(150 * time.Millisecond)
	if got := tt.Stats().Painted - before; got != 0 {
		t.Fatalf("off-clip spinner repainted %d nodes", got)
	}

	clipWidth.Set(10)
	tt.Frame()
	before = tt.Stats().Painted
	tt.Advance(150 * time.Millisecond)
	if tt.Stats().Painted == before {
		t.Fatal("partially visible spinner failed to repaint")
	}
}

func TestCheckableTagPressSettlesOnReducedMotion(t *testing.T) {
	selected := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		tag.CheckableTag(selected, "Choice", tag.Options{})
	}, testkit.WithSize(140, 60))
	bounds := tt.MustFind("Choice")
	tt.Press(ui.Point{X: bounds.X + bounds.W/2, Y: bounds.Y + bounds.H/2}, 0)
	if !tt.Animating() && !tt.FrameRequested() {
		t.Fatal("press did not animate")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("press continued after reduced motion")
	}
}

func TestOLEDCheckableTagSelectedCrisperThanResting(t *testing.T) {
	selected := ui.NewSignal(true)
	resting := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		tokens := theme.TokensOf()
		ui.Row().Style(
			s.Size(s.Fill, s.Fill),
			s.Padding(16),
			s.Gap(12),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
		).Children(func() {
			tag.CheckableTag(selected, "Selected", tag.Options{Tone: tagTone(tag.Processing)})
			tag.CheckableTag(resting, "Resting", tag.Options{Tone: tagTone(tag.Processing)})
		})
	}, testkit.WithSize(260, 64), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))

	selNode := tt.MustAccessByRole(ui.RoleCheckBox, "Selected")
	restNode := tt.MustAccessByRole(ui.RoleCheckBox, "Resting")
	img := tt.Image()
	selBg := img.RGBAAt(int(selNode.Bounds.X+3), int(selNode.Bounds.Y+selNode.Bounds.H/2))
	restBg := img.RGBAAt(int(restNode.Bounds.X+3), int(restNode.Bounds.Y+restNode.Bounds.H/2))
	if int(selBg.R)+int(selBg.G)+int(selBg.B) <= int(restBg.R)+int(restBg.G)+int(restBg.B) {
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
			tt := testkit.New(t, func() {
				tokens := theme.TokensOf()
				ui.Box().Style(
					s.Size(s.Fill, s.Fill),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
				).Children(func() {
					tag.Tag("Warning", tag.Options{Tone: tagTone(tag.Warning), Variant: tag.Solid, Icon: tagIcon(glyph)})
				})
			}, testkit.WithSize(160, 64), testkit.WithMode(mode))
			bounds := tt.MustFind("Warning")
			img := tt.Image()
			fill := img.RGBAAt(int(bounds.X-2), int(bounds.Y+bounds.H/2))
			ink := img.RGBAAt(int(bounds.X-10), int(bounds.Y+bounds.H/2))
			ratio := theme.ContrastRatio(s.RGB(ink.R, ink.G, ink.B), s.RGB(fill.R, fill.G, fill.B))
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
		checked := ui.NewSignal(true)
		closed := 0
		tok := theme.Resolve(theme.AppearanceLight, false)
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(8), s.Background(tok.Surface.Canvas)).Children(func() {
				tag.Tag("Plain", tag.Options{Tone: tagTone(tag.Success)}).Label("Plain tag")
				tag.Tag("Live", tag.Options{Tone: tagTone(tag.Success), Pill: true, Dot: true, CloseLabel: prop.Str("Close Live"), OnClose: func() { closed++ }}).Label("Pill dot tag")
				tag.Tag("IconWins", tag.Options{Tone: tagTone(tag.Success), Dot: true, Icon: icons.Check}).Label("Icon wins tag")
				tag.Tag("SpinWins", tag.Options{Tone: tagTone(tag.Success), Dot: true, Spin: prop.True}).Label("Spin wins tag")
				tag.CheckableTag(checked, "Filter", tag.Options{Tone: tagTone(tag.Success), Pill: true, Dot: true})
			})
		}, testkit.WithSize(320, 220), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		pillRect := tt.MustFind("Pill dot tag")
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

		dotText := tt.MustFind("Live")
		spinText := tt.MustFind("SpinWins")
		spinTag := tt.MustFind("Spin wins tag")
		if (spinText.X - spinTag.X) >= (dotText.X - pillRect.X) {
			t.Fatalf("Spin did not suppress Dot: spinText offset=%.1f dotText offset=%.1f", spinText.X-spinTag.X, dotText.X-pillRect.X)
		}

		tt.MustClick("Close Live")
		if closed != 1 {
			t.Fatalf("pill dot tag close count = %d, want 1", closed)
		}

		cb := tt.MustAccessByRole(ui.RoleCheckBox, "Filter")
		if !cb.Checked {
			t.Fatalf("checkable pill+dot tag initial state: checked=%v", cb.Checked)
		}
		tt.MustClick("Filter")
		if checked.Peek() {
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
				tok := theme.Resolve(mode, false)
				tt := testkit.New(t, func() {
					ui.Row().Style(s.Size(s.Fill, s.Fill), s.Padding(12), s.Gap(8), s.Background(tok.Surface.Canvas)).Children(func() {
						for i, tone := range []tag.Tone{tag.Neutral, tag.Brand, tag.Processing, tag.Success, tag.Warning, tag.Danger} {
							tag.Tag("A", tag.Options{
								Tone:    tagTone(tone),
								Variant: tag.Outline,
								Icon:    tagIcon(glyph),
							}).Disabled(disabled).Label(fmt.Sprintf("outline-%d", i))
						}
					})
				}, testkit.WithSize(480, 60), testkit.WithMode(mode))
				img := tt.Image()
				for i := range 6 {
					b := tt.MustFind(fmt.Sprintf("outline-%d", i))
					x, y := int(b.X), int(b.Y+b.H/2)
					ink, fill := img.RGBAAt(x+12, y), img.RGBAAt(x+21, y)
					ratio := theme.ContrastRatio(s.RGB(ink.R, ink.G, ink.B), s.RGB(fill.R, fill.G, fill.B))
					if ratio < theme.ContrastNormalText {
						t.Errorf("mode=%s disabled=%t tone=%d outline contrast=%.2f < %.1f (ink=%v fill=%v)", mode, disabled, i, ratio, theme.ContrastNormalText, ink, fill)
					}
				}
			}
		}
	})
}

func TestTagProcessingFollowsRawLiveThemeAccentSeed(t *testing.T) {
	rawSeed := s.Hex("#f5d742")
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

			checked := ui.NewSignal(true)
			selected := ui.NewSignalFunc([]string{"go"}, slices.Equal)
			items := []tag.AnimatedItem{{ID: "go", Label: "Go"}}
			tt := testkit.New(t, func() {
				theme.AdoptAppearance(ui.NewSignal(app))
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12), s.Gap(8), s.Background(tok.Surface.Canvas)).Children(func() {
					ui.Row().Style(s.Gap(8)).Children(func() {
						tag.Tag("Proc", tag.Options{
							Tone:    tagTone(tag.Processing),
							Variant: tag.Solid,
						}).Label("ProcTag")
						tag.LinkTag("Link", "https://example.com", tag.LinkTagOptions{
							Tone:    tagTone(tag.Processing),
							Variant: tag.Solid,
						}).Label("ProcLink")
						tag.CheckableTag(checked, "Check", tag.Options{
							Tone:    tagTone(tag.Processing),
							Variant: tag.Solid,
						}).Label("ProcCheck")
					})
					tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{
						Tone:    tagTone(tag.Processing),
						Variant: tag.Solid,
					})
				})
			}, testkit.WithSize(360, 160), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			img := tt.Image()
			for _, label := range []string{"ProcTag", "ProcLink", "ProcCheck"} {
				bounds := tt.MustFind(label)
				got := img.RGBAAt(int(bounds.X+bounds.W/2), int(bounds.Y)+2)
				if got != wantFill {
					t.Fatalf("mode=%s %s fill = %v, want ToneFromSeed(rawSeed) %v (Action.Primary=%v)", mode, label, got, wantFill, tok.Action.Primary)
				}
			}
			animRect := tt.MustAccessByRole(ui.RoleButton, "Remove Go").Bounds
			if got := img.RGBAAt(int(animRect.X+animRect.W/2), int(animRect.Y)+2); got != wantFill {
				t.Fatalf("mode=%s AnimatedTags selected pill fill = %v, want ToneFromSeed(rawSeed) %v (Action.Primary=%v)", mode, got, wantFill, tok.Action.Primary)
			}
		})
	}
}

func TestTagConstantClosuresCallerDisabledAndDynamicThemedSubtree(t *testing.T) {
	var typedNilBool *ui.Signal[bool]
	var typedNilStr *ui.Signal[string]
	checked := ui.NewSignal(false)
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	subTheme := ui.NewSignal(dark.Theme)

	tt := testkit.New(t, func() {
		ui.Themed(subTheme).Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
			ui.Row().Style(s.Gap(8)).Children(func() {
				// Constant closures + typed-nil inputs must produce zero StaticEffects and never panic.
				tag.Tag(typedNilStr, tag.Options{
					Tone:    tagTone(tag.Brand),
					Variant: tag.Subtle,
				})
				tag.CheckableTag(typedNilBool, func() string { return "TypedNil" }, tag.Options{})
				// Caller-owned .Disabled(true) must stay disabled.
				tag.CheckableTag(checked, "CallerDis", tag.Options{}).Disabled(true)
				tag.Tag("ThemedTag", tag.Options{Tone: tagTone(tag.Neutral), Variant: tag.Subtle}).Label("ThemedTag")
			})
		})
	}, testkit.WithSize(420, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	tt.SettleFrames(2)
	if info := tt.MustAccessByRole(ui.RoleCheckBox, "CallerDis"); !info.Disabled {
		t.Fatalf("caller-chained Disabled(true) was cleared on CheckableTag: %+v", info)
	}
	_ = tt.Click("CallerDis")
	if checked.Peek() {
		t.Fatal("caller-disabled CheckableTag toggled")
	}

	tagR := tt.MustFind("ThemedTag")
	darkPx := tt.Image().RGBAAt(int(tagR.X+4), int(tagR.Y+4))
	subTheme.Set(black.Theme)
	tt.SettleFrames(2)
	blackPx := tt.Image().RGBAAt(int(tagR.X+4), int(tagR.Y+4))
	if blackPx != (color.RGBA{A: 255}) || darkPx == blackPx {
		t.Fatalf("dynamic ui.Themed(signal) switch did not update Tag face: dark=%v black=%v", darkPx, blackPx)
	}
}

func TestTagDisabledContracts(t *testing.T) {
	t.Run("closable Tag", func(t *testing.T) {
		closed := 0
		tone := ui.NewSignal(tag.Brand)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return tag.Tag("Removable", tag.Options{
					Tone:       tone.Get,
					CloseLabel: prop.Str("Remove Removable"),
					OnClose:    func() { closed++ },
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				tone.Set(tag.Success)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				h.MustClickAccess("Remove Removable")
			},
			Fires: func() int { return closed },
		})
	})

	t.Run("LinkTag", func(t *testing.T) {
		tone := ui.NewSignal(tag.Brand)
		opened := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return tag.LinkTag("Docs", "https://example.com/docs", tag.LinkTagOptions{
					Tone:     tone.Get,
					External: true,
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				tone.Set(tag.Success)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				before := len(h.OpenedURLs())
				h.MustClickAccess("Docs")
				if len(h.OpenedURLs()) > before {
					opened++
				}
			},
			Fires: func() int { return opened },
		})
	})

	t.Run("CheckableTag", func(t *testing.T) {
		checked := ui.NewSignal(false)
		changes := 0
		tone := ui.NewSignal(tag.Brand)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return tag.CheckableTag(checked, "Filter", tag.Options{Tone: tone.Get}).OnChange(func() {
					changes++
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				tone.Set(tag.Success)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				h.MustClickAccess("Filter")
			},
			Fires: func() int { return changes },
		})
	})

	t.Run("AnimatedTags", func(t *testing.T) {
		selected := ui.NewSignalFunc([]string{"go"}, slices.Equal)
		items := []tag.AnimatedItem{
			{ID: "go", Label: "Go"},
			{ID: "rust", Label: "Rust"},
		}
		changes := 0
		tone := ui.NewSignal(tag.Brand)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{
					Tone:      tone.Get,
					ShowClear: true,
					OnChange:  func([]string) { changes++ },
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				tone.Set(tag.Success)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				if slices.Contains(selected.Peek(), "rust") {
					h.MustClickAccess("移除 Rust")
					return
				}
				h.MustClickAccess("添加 Rust")
			},
			Fires: func() int { return changes },
		})
	})
}

func TestTagSingleWordLabelTruncatesWithoutOverlappingTrailingChild(t *testing.T) {
	renderNarrow := func(model string) []byte {
		var suffixRect ui.Rect
		tt := testkit.New(t, func() {
			ui.Row().Style(s.Width(108), s.MinWidth(0), s.Align(s.Center)).Children(func() {
				tag.Tag(model, tag.Options{
					Icon:       icons.CircleDot,
					Borderless: true,
				}).Children(func() {
					ui.Text("· low").Style(s.SingleLine(true), s.NoShrink(true))
				})
			})
		}, testkit.WithSize(160, 48), testkit.WithMode(theme.AppearanceDark))
		lbl, ok := tt.Find(model)
		if !ok {
			t.Fatalf("missing tag label %q", model)
		}
		suffix, ok := tt.Find("· low")
		if !ok {
			t.Fatal("missing trailing child text")
		}
		if lbl.X+lbl.W > suffix.X+0.5 {
			t.Fatalf("label box overlaps trailing child: label=%+v suffix=%+v", lbl, suffix)
		}
		suffixRect = suffix
		return encodeSubImage(t, tt.Image(), suffixRect)
	}

	// Changing the primary label from a short model to a long single-word model
	// must ellipsize inside its shrunk box and never paint glyphs into "· low".
	// Keep both tags wide enough to fill the 108px row so suffix sits at the same X.
	longA := renderNarrow("GPT-6.3-Astra-Alpha")
	longB := renderNarrow("WWWWW-9.9-Omega-ZZZZ")
	if !bytes.Equal(longA, longB) {
		t.Fatal("long single-word tag label painted outside its bounds into the trailing child")
	}
}

func TestSubtleBorderlessTagPreservesBoundaryInPureBlack(t *testing.T) {
	for _, tc := range []struct {
		name string
		tone tag.Tone
	}{
		{"neutral", tag.Neutral},
		{"brand", tag.Brand},
		{"success", tag.Success},
		{"warning", tag.Warning},
		{"danger", tag.Danger},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var el ui.Element
			tt := testkit.New(t, func() {
				ui.Box().Style(s.Padding(16)).Children(func() {
					el = tag.Tag("Active", tag.Options{
						Tone:       tagTone(tc.tone),
						Variant:    tag.Subtle,
						Borderless: true,
					})
				})
			}, testkit.WithSize(160, 64), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
			tt.Frame()

			r := el.Bounds()
			img := tt.Image()
			canvas := img.RGBAAt(2, 2)
			// Top, bottom, left, and right midpoints of the tag frame must remain
			// visibly distinct from the pure-black canvas so borderless Subtle
			// tags keep a crisp pill boundary instead of degenerating to bare text.
			probes := [][2]int{
				{int(r.X + r.W/2), int(r.Y)},
				{int(r.X + r.W/2), int(r.Y + r.H - 1)},
				{int(r.X), int(r.Y + r.H/2)},
				{int(r.X + r.W - 1), int(r.Y + r.H/2)},
			}
			visible := 0
			for _, pt := range probes {
				px := img.RGBAAt(pt[0], pt[1])
				if px != canvas && px != (color.RGBA{}) {
					visible++
				}
			}
			if visible < 4 {
				t.Fatalf("%s borderless Subtle tag lost boundary in pure black mode: visible=%d/4 bounds=%+v canvas=%v",
					tc.name, visible, r, canvas)
			}
		})
	}
}

func TestClosableTagKeepsGeometryAcrossToneAndFocus(t *testing.T) {
	testkit.ForEachMode(t, func(t *testing.T, mode theme.AppearanceMode) {
		tone := ui.NewSignal(tag.Neutral)
		disabled := ui.NewSignal(false)
		var chip ui.Element
		h := testkit.New(t, func() {
			ui.Row().Style(s.Padding(12)).Children(func() {
				chip = tag.Tag("Draft", tag.Options{Tone: tone.Get, OnClose: func() {}}).Disabled(disabled.Get)
				ui.Button("Next")
			})
		}, testkit.WithSize(240, 72), testkit.WithMode(mode), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SetScale(3)
		h.Frame()
		tok := h.Tokens().Peek()
		initial := chip.Bounds()
		closeAction := h.MustAccessByRole(ui.RoleButton, "Remove Draft")
		check := func(want, edge s.Color, raised bool) {
			t.Helper()
			h.Frame()
			action := h.MustAccessByRole(ui.RoleButton, "Remove Draft")
			if chip.Bounds() != initial || initial.H != 24 || action.ID != closeAction.ID || action.Bounds != closeAction.Bounds {
				t.Fatalf("chip or remove target changed: %v, %v", chip.Bounds(), action.Bounds)
			}
			img := h.Image()
			x, y := int(initial.X*3), int(initial.Center().Y*3)
			if got := img.RGBAAt(x+1, y); !testkit.RGBANear(got, testkit.ColorFromStyle(theme.Composite(edge, want)), 2) {
				t.Errorf("tag edge = %v, want %v", got, edge)
			}
			bottom := int((initial.Y + initial.H) * 3)
			if shadow := img.RGBAAt(x+30, bottom+1) != img.RGBAAt(x+30, bottom+21); !h.Focused("Remove Draft") && shadow != (raised && mode != theme.AppearanceBlack) {
				t.Errorf("shadow=%v on %v", shadow, want)
			}
			if !h.AreaHasColor(ui.Rect{X: initial.X + 3, Y: initial.Center().Y, W: 2, H: 2}, want, 1) {
				t.Errorf("tag face = %v, want %v", img.RGBAAt(x+12, y), want)
			}
		}
		checkInk := func(want s.Color) {
			t.Helper()
			r := closeAction.Bounds
			if !h.AreaHasColor(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: 10, H: 10}, want, 2) {
				t.Errorf("missing remove icon ink %v", want)
			}
		}
		check(tok.Surface.Raised, tok.Border.Subtle, true)
		checkInk(tok.Text.Muted)
		h.MoveTo(closeAction.Bounds.Center())
		check(tok.Surface.Raised, tok.Border.Subtle, true)
		checkInk(tok.Text.Primary)
		if !h.AreaHasColor(closeAction.Bounds, tok.Surface.Hover, 1) {
			t.Error("missing local hover fill")
		}
		h.MoveTo(ui.Point{})
		h.Key(0, ui.KeyTab)
		if !h.Focused("Remove Draft") {
			t.Fatal("close action did not receive focus")
		}
		check(tok.Surface.Raised, tok.Border.Subtle, true)
		h.KeyPress(0, ui.KeySpace)
		checkInk(tok.Text.Primary)
		h.KeyRelease(0, ui.KeySpace)
		h.Key(0, ui.KeyTab)
		tone.Set(tag.Danger)
		check(theme.Composite(tok.Status.Danger.Surface, tok.Surface.Canvas), tok.Status.Danger.Border, false)
		tone.Set(tag.Neutral)
		disabled.Set(true)
		check(tok.Disabled.Surface, tok.Disabled.Border, false)
		checkInk(tok.Disabled.Icon)
	})
}

func TestStaticNeutralTagEdge(t *testing.T) {
	for _, hc := range []bool{false, true} {
		t.Run(fmt.Sprint(hc), func(t *testing.T) {
			var tags []ui.Element
			h := testkit.New(t, func() {
				ui.Row().Style(s.Padding(10), s.Gap(12)).Children(func() {
					for _, opts := range []tag.Options{{}, {Size: tag.Micro, Pill: true, Borderless: true}} {
						tags = append(tags, tag.Tag("Ready", opts))
					}
				})
			}, testkit.WithSize(240, 72), testkit.WithMode(theme.AppearanceBlack), testkit.WithHighContrast(hc))
			h.Frame()
			for _, el := range tags {
				r := el.Bounds()
				if got, want := h.Image().RGBAAt(int(r.X), int(r.Center().Y)), testkit.ColorFromStyle(h.Tokens().Peek().Border.Subtle); !testkit.RGBANear(got, want, 2) {
					t.Errorf("static tag edge %v, want %v", got, want)
				}
			}
		})
	}
}
