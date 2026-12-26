package textdiff_test

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func countRGBAPixels(im interface {
	Bounds() image.Rectangle
	RGBAAt(x, y int) color.RGBA
}, region image.Rectangle, want color.RGBA) int {
	count := 0
	for y := region.Min.Y; y < region.Max.Y; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			if im.RGBAAt(x, y) == want {
				count++
			}
		}
	}
	return count
}

func diffSurfaceWashes(tok *theme.Tokens) (delWash, addWash s.Color) {
	delWash = tok.Diff.DeletedSurface
	addWash = tok.Diff.AddedSurface
	if tok.Traits.FlatRestingSurfaces {
		delWash = tok.Surface.Canvas.Mix(tok.Status.Danger.Mark, 0.30)
		addWash = tok.Surface.Canvas.Mix(tok.Status.Success.Mark, 0.28)
	}
	return delWash, addWash
}

func pixelBounds(im *image.RGBA, region image.Rectangle, want color.RGBA) image.Rectangle {
	b := image.Rectangle{Min: region.Max, Max: region.Min}
	for y := region.Min.Y; y < region.Max.Y; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			if im.RGBAAt(x, y) == want {
				b.Min.X = min(b.Min.X, x)
				b.Min.Y = min(b.Min.Y, y)
				b.Max.X = max(b.Max.X, x+1)
				b.Max.Y = max(b.Max.Y, y+1)
			}
		}
	}
	return b
}

func TestCombinedDiffPaintsSemanticWashesAcrossAppearancesAndLiveSwitch(t *testing.T) {
	cmp, err := textdiff.Compare("removed", "inserted", textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}

	modes := []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
		{Mode: theme.AppearanceLight, HighContrast: true},
	}

	mountWithSwatches := func(t *testing.T, opts theme.AppearanceOptions) (h *testkit.Harness, diffEl, delSwatch, addSwatch ui.Element) {
		t.Helper()
		h = testkit.New(t, func() {
			tokens := theme.TokensOf()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8)).Children(func() {
				diffEl = textdiff.View(cmp, textdiff.Options{})
				ui.Row().Style(s.Gap(8)).Children(func() {
					delSwatch = ui.Box().Style(s.Width(16), s.Height(16), s.Background(func() s.Color {
						del, _ := diffSurfaceWashes(tokens.Get())
						return del
					}))
					addSwatch = ui.Box().Style(s.Width(16), s.Height(16), s.Background(func() s.Color {
						_, add := diffSurfaceWashes(tokens.Get())
						return add
					}))
				})
			})
		}, testkit.WithSize(320, 120), testkit.WithAppearanceOptions(opts))
		return h, diffEl, delSwatch, addSwatch
	}

	assertDiffMatchesSwatches := func(t *testing.T, label string, opts theme.AppearanceOptions, h *testkit.Harness, diffEl, delSwatch, addSwatch ui.Element) {
		t.Helper()
		tok := theme.ResolveOptions(opts, false)
		rawDel, rawAdd := diffSurfaceWashes(tok)
		if opts.Mode == theme.AppearanceBlack && (rawDel.R < 50 || rawAdd.G < 45) {
			t.Fatalf("%s: OLED inline diff surfaces are too dim: del=%v add=%v", label, rawDel, rawAdd)
		}
		im := h.Image()
		db := diffEl.Bounds()
		region := image.Rect(int(db.X), int(db.Y), int(db.X+db.W), int(db.Y+db.H)).Intersect(im.Bounds())
		delB := delSwatch.Bounds()
		addB := addSwatch.Bounds()
		wantDel := im.RGBAAt(int(delB.X+delB.W/2), int(delB.Y+delB.H/2))
		wantAdd := im.RGBAAt(int(addB.X+addB.W/2), int(addB.Y+addB.H/2))
		if countRGBAPixels(im, region, wantDel) == 0 {
			t.Errorf("%s: deleted diff wash %v did not paint in %v", label, wantDel, region)
		}
		if countRGBAPixels(im, region, wantAdd) == 0 {
			t.Errorf("%s: added diff wash %v did not paint in %v", label, wantAdd, region)
		}
	}

	// Verify fresh mount in each appearance, including OLED wash lift check.
	for _, opts := range modes {
		name := fmt.Sprintf("%s/hc=%t", opts.Mode, opts.HighContrast)
		t.Run(name, func(t *testing.T) {
			h, diffEl, delSwatch, addSwatch := mountWithSwatches(t, opts)
			assertDiffMatchesSwatches(t, name, opts, h, diffEl, delSwatch, addSwatch)
		})
	}

	// Verify live theme switching across all modes on a single mounted View.
	h, diffEl, delSwatch, addSwatch := mountWithSwatches(t, modes[0])
	for _, opts := range modes {
		h.SetAppearanceOptions(opts)
		label := fmt.Sprintf("live/%s/hc=%t", opts.Mode, opts.HighContrast)
		assertDiffMatchesSwatches(t, label, opts, h, diffEl, delSwatch, addSwatch)
	}
}

func TestSnapshotAndDetachedRanges(t *testing.T) {
	c, err := textdiff.Compare("我们明天发布。", "我们下周发布。", textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	segs := c.Segments()
	if len(segs) != 4 || segs[0].Text != "我们" || segs[1].Kind != textdiff.Deleted || segs[2].Kind != textdiff.Inserted || segs[3].Text != "发布。" {
		t.Fatalf("unexpected diff: %+v", segs)
	}
	segs[0].Text = "mutated"
	if c.Segments()[0].Text != "我们" || c.Original() != "我们明天发布。" || c.Replacement() != "我们下周发布。" || c.Coarse() {
		t.Fatal("snapshot mutated")
	}
	if _, err := textdiff.Compare("a", "b", textdiff.Granularity(9)); err == nil {
		t.Fatal("invalid granularity accepted")
	}
}

func TestEmptySnapshotsKeepNilSegments(t *testing.T) {
	var zero textdiff.Comparison
	cmp, err := textdiff.Compare("", "", textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []*textdiff.Comparison{&zero, cmp} {
		if c.Segments() != nil || c.Original() != "" || c.Replacement() != "" || c.Coarse() {
			t.Fatal("empty snapshot contract changed")
		}
	}
}

func TestNativeWrappingSelectionAndDisplay(t *testing.T) {
	before := "我们明天发布新版。\nThe dashboard ships tomorrow. 👩‍💻"
	after := "我们下周发布新版。\nThe dashboard ships tonight. 👨‍💻"
	combined := "我们明天下周发布新版。\nThe dashboard ships tomorrowtonight. 👩‍💻👨‍💻"
	cmp, err := textdiff.Compare(before, after, textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	for _, initialMode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(fmt.Sprint(initialMode), func(t *testing.T) {
			displaySig := ui.NewSignal(textdiff.Combined)
			widthSig := ui.NewSignal(float32(600))
			mountedSig := ui.NewSignal(true)

			h := testkit.New(t, func() {
				ui.Column().Style(
					s.Width(func() s.Length { return s.Px(widthSig.Get()) }),
					s.Padding(20),
				).Children(func() {
					ui.Show(mountedSig, func() {
						ui.DynamicOn(displaySig.Get, func(mode textdiff.Display) {
							textdiff.View(cmp, textdiff.Options{
								Description: prop.Str("Text comparison"),
								Display:     mode,
							}).Key("diff")
						})
					})
				})
			}, testkit.WithSize(680, 480), testkit.WithMode(initialMode))

			if !h.HasText("明天") || !h.HasText("下周") {
				t.Fatal("missing visible changes")
			}
			h.MustAccessByRole(ui.RoleDeletion, "明天")
			h.MustAccessByRole(ui.RoleInsertion, "下周")

			wide := h.MustFind(combined)
			h.MustClick(combined)
			h.Key(ui.Cmd, ui.KeyA)

			widthSig.Set(260)
			altMode := theme.AppearanceDark
			if initialMode != theme.AppearanceLight {
				altMode = theme.AppearanceLight
			}
			h.SetMode(altMode)
			narrow := h.MustFind(combined)
			if narrow.H <= wide.H {
				t.Fatalf("no native wrapping: %v -> %v", wide, narrow)
			}
			h.Key(ui.Cmd, ui.KeyC)
			if got := h.Clipboard(); got != combined {
				t.Fatalf("resize and appearance change lost selection: %q", got)
			}

			h.SetMode(initialMode)
			for _, mode := range []textdiff.Display{textdiff.Combined, textdiff.OriginalOnly, textdiff.ReplacementOnly} {
				displaySig.Set(mode)
				h.Frame()
				want := combined
				if mode == textdiff.OriginalOnly {
					want = before
				}
				if mode == textdiff.ReplacementOnly {
					want = after
				}
				if mode != textdiff.Combined {
					if _, bad := h.AccessByRole(ui.RoleDeletion, "明天"); bad {
						t.Fatalf("display %v kept deletion accessibility role", mode)
					}
					if _, bad := h.AccessByRole(ui.RoleInsertion, "下周"); bad {
						t.Fatalf("display %v kept insertion accessibility role", mode)
					}
				}
				h.MustClick(want)
				h.Key(ui.Cmd, ui.KeyA)
				h.Key(ui.Cmd, ui.KeyC)
				if h.Clipboard() != want {
					t.Fatalf("display %v copied %q, want %q", mode, h.Clipboard(), want)
				}
			}

			mountedSig.Set(false)
			h.Frame()
			if h.HasText(combined) || h.HasText(after) {
				t.Fatal("unmounted diff remained in the text tree")
			}
			mountedSig.Set(true)
			displaySig.Set(textdiff.Combined)
			h.Frame()
			h.MustClick(combined)

			if dir := os.Getenv("MILA_EVIDENCE"); dir != "" && initialMode != theme.AppearanceBlack {
				name := "textdiff-light.png"
				if initialMode == theme.AppearanceDark {
					name = "textdiff-dark.png"
				}
				f, err := os.Create(filepath.Join(dir, name))
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(f, h.Image())
				closeErr := f.Close()
				if err != nil {
					t.Fatal(err)
				}
				if closeErr != nil {
					t.Fatal(closeErr)
				}
			}
		})
	}
}

func TestViewInvalidTypographyUsesDefaults(t *testing.T) {
	cmp, err := textdiff.Compare("old text", "new text", textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	sizeSig := ui.NewSignal(float32(0))
	h := testkit.New(t, func() {
		ui.DynamicOn(sizeSig.Get, func(sz float32) {
			textdiff.View(cmp, textdiff.Options{
				FontSize:   sz,
				LineHeight: sz,
			}).Label("Prose comparison")
		})
	}, testkit.WithSize(340, 140), testkit.WithMode(theme.AppearanceLight))

	baseline := h.MustFind("Prose comparison")
	for _, sz := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		sizeSig.Set(sz)
		h.Frame()
		got := h.MustFind("Prose comparison")
		if got != baseline {
			t.Fatalf("measurement %v produced %+v, default bounds %+v", sz, got, baseline)
		}
	}
}

func TestViewReactiveComparisonAndCompactTypography(t *testing.T) {
	cmpA, err := textdiff.Compare("old alpha", "new alpha", textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	cmpB, err := textdiff.Compare("old beta", "new beta", textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	cmpSig := ui.NewSignal(cmpA)
	descSig := ui.NewSignal("First review")

	var bodyEl, compactEl ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			bodyEl = textdiff.View(cmpSig.Get, textdiff.Options{
				Description: descSig.Get,
			})
			compactEl = textdiff.View(cmpA, textdiff.Options{
				Compact: true,
			})
		})
	}, testkit.WithSize(360, 160), testkit.WithMode(theme.AppearanceLight))

	h.MustAccessByRole(ui.RoleDeletion, "old")
	if info := h.MustAccessNamed("oldnew alpha"); info.Description != "First review" {
		t.Fatalf("description = %q, want First review", info.Description)
	}
	if compactEl.Bounds().H > bodyEl.Bounds().H {
		t.Fatalf("compact height %.1f exceeded body height %.1f", compactEl.Bounds().H, bodyEl.Bounds().H)
	}

	cmpSig.Set(cmpB)
	descSig.Set("Second review")
	h.Frame()
	if !h.HasText("oldnew beta") {
		t.Fatal("reactive comparison getter did not update View in place")
	}
	if info := h.MustAccessNamed("oldnew beta"); info.Description != "Second review" {
		t.Fatalf("updated description = %q, want Second review", info.Description)
	}
}

func TestDiffMarkersMatchRenderedPositionsInRTLAndSubtreeDirections(t *testing.T) {
	cmpDigits, err := textdiff.Compare("12", "34", textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	cmpArabic, err := textdiff.Compare("مرحبا 12", "مرحبا 34", textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}

	assertMarkersMatchPixels := func(t *testing.T, label string, h *testkit.Harness, diffEl, delSwatch, addSwatch ui.Element, delName, addName string, expectRightHalf bool) {
		t.Helper()
		im := h.Image()
		db := diffEl.Bounds()
		region := image.Rect(int(db.X), int(db.Y), int(db.X+db.W), int(db.Y+db.H)).Intersect(im.Bounds())
		delB := delSwatch.Bounds()
		addB := addSwatch.Bounds()
		delRGBA := im.RGBAAt(int(delB.X+delB.W/2), int(delB.Y+delB.H/2))
		addRGBA := im.RGBAAt(int(addB.X+addB.W/2), int(addB.Y+addB.H/2))

		del := pixelBounds(im, region, delRGBA)
		add := pixelBounds(im, region, addRGBA)
		if del.Empty() || add.Empty() {
			t.Fatalf("%s: diff wash pixels missing (del=%v add=%v)", label, del, add)
		}
		delMinX, delMaxX := del.Min.X, del.Max.X-1
		addMinX, addMaxX := add.Min.X, add.Max.X-1

		delNode := h.MustAccessByRole(ui.RoleDeletion, delName)
		addNode := h.MustAccessByRole(ui.RoleInsertion, addName)
		midX := db.X + db.W/2

		if expectRightHalf {
			if delNode.Bounds.X < midX || addNode.Bounds.X < midX {
				t.Fatalf("%s: expected markers on right half (>%.1f), got del=%+v add=%+v (pixels del=[%d..%d] add=[%d..%d])",
					label, midX, delNode.Bounds, addNode.Bounds, delMinX, delMaxX, addMinX, addMaxX)
			}
		} else {
			if delNode.Bounds.X+delNode.Bounds.W > midX || addNode.Bounds.X+addNode.Bounds.W > midX {
				t.Fatalf("%s: expected markers on left half (<%.1f), got del=%+v add=%+v (pixels del=[%d..%d] add=[%d..%d])",
					label, midX, delNode.Bounds, addNode.Bounds, delMinX, delMaxX, addMinX, addMaxX)
			}
		}

		// Marker X edges must closely match the actual painted wash pixels (allowing 2px span padding + rounding).
		const tol = 6.0
		if math.Abs(float64(delNode.Bounds.X)-float64(delMinX)) > tol ||
			math.Abs(float64(delNode.Bounds.X+delNode.Bounds.W)-float64(delMaxX)) > tol {
			t.Fatalf("%s: deletion marker X=[%.1f..%.1f] misaligned with painted wash [%d..%d]",
				label, delNode.Bounds.X, delNode.Bounds.X+delNode.Bounds.W, delMinX, delMaxX)
		}
		if math.Abs(float64(addNode.Bounds.X)-float64(addMinX)) > tol ||
			math.Abs(float64(addNode.Bounds.X+addNode.Bounds.W)-float64(addMaxX)) > tol {
			t.Fatalf("%s: insertion marker X=[%.1f..%.1f] misaligned with painted wash [%d..%d]",
				label, addNode.Bounds.X, addNode.Bounds.X+addNode.Bounds.W, addMinX, addMaxX)
		}
	}

	mountCase := func(t *testing.T, cmp *textdiff.Comparison, subtreeDir *ui.Direction) (*testkit.Harness, ui.Element, ui.Element, ui.Element) {
		t.Helper()
		var diffEl, delSwatch, addSwatch ui.Element
		h := testkit.New(t, func() {
			tokens := theme.TokensOf()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8)).Children(func() {
				wrap := ui.Box().Style(s.Width(s.Fill))
				if subtreeDir != nil {
					wrap.Direction(*subtreeDir)
				}
				wrap.Children(func() {
					diffEl = textdiff.View(cmp, textdiff.Options{})
				})
				ui.Row().Style(s.Gap(8)).Children(func() {
					delSwatch = ui.Box().Style(s.Width(16), s.Height(16), s.Background(func() s.Color {
						return tokens.Get().Diff.DeletedSurface
					}))
					addSwatch = ui.Box().Style(s.Width(16), s.Height(16), s.Background(func() s.Color {
						return tokens.Get().Diff.AddedSurface
					}))
				})
			})
		}, testkit.WithSize(480, 120), testkit.WithMode(theme.AppearanceLight))
		return h, diffEl, delSwatch, addSwatch
	}

	t.Run("window live SetDirection toggles on short numeric diff", func(t *testing.T) {
		h, diffEl, delSw, addSw := mountCase(t, cmpDigits, nil)
		assertMarkersMatchPixels(t, "initial-LTR", h, diffEl, delSw, addSw, "12", "34", false)

		h.SetDirection(ui.RightToLeft)
		assertMarkersMatchPixels(t, "window-RTL", h, diffEl, delSw, addSw, "12", "34", true)

		h.SetDirection(ui.LeftToRight)
		assertMarkersMatchPixels(t, "window-back-LTR", h, diffEl, delSw, addSw, "12", "34", false)

		h.SetDirection(ui.RightToLeft)
		assertMarkersMatchPixels(t, "window-RTL-again", h, diffEl, delSw, addSw, "12", "34", true)
	})

	t.Run("window RTL with Arabic text and digits", func(t *testing.T) {
		h, diffEl, delSw, addSw := mountCase(t, cmpArabic, nil)
		h.SetDirection(ui.RightToLeft)
		assertMarkersMatchPixels(t, "arabic-RTL", h, diffEl, delSw, addSw, "12", "34", true)
	})

	t.Run("explicit RTL subtree inside LTR window", func(t *testing.T) {
		dir := ui.RightToLeft
		h, diffEl, delSw, addSw := mountCase(t, cmpDigits, &dir)
		assertMarkersMatchPixels(t, "explicit-RTL-in-LTR", h, diffEl, delSw, addSw, "12", "34", true)
	})

	t.Run("explicit LTR subtree pinned across window RTL toggle", func(t *testing.T) {
		dir := ui.LeftToRight
		h, diffEl, delSw, addSw := mountCase(t, cmpDigits, &dir)
		assertMarkersMatchPixels(t, "explicit-LTR-initial", h, diffEl, delSw, addSw, "12", "34", false)

		h.SetDirection(ui.RightToLeft)
		assertMarkersMatchPixels(t, "explicit-LTR-in-RTL-window", h, diffEl, delSw, addSw, "12", "34", false)
	})

	t.Run("Direction set directly on View element", func(t *testing.T) {
		var diffEl, delSwatch, addSwatch ui.Element
		h := testkit.New(t, func() {
			tokens := theme.TokensOf()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8)).Children(func() {
				diffEl = textdiff.View(cmpDigits, textdiff.Options{}).Direction(ui.RightToLeft)
				ui.Row().Style(s.Gap(8)).Children(func() {
					delSwatch = ui.Box().Style(s.Width(16), s.Height(16), s.Background(func() s.Color {
						return tokens.Get().Diff.DeletedSurface
					}))
					addSwatch = ui.Box().Style(s.Width(16), s.Height(16), s.Background(func() s.Color {
						return tokens.Get().Diff.AddedSurface
					}))
				})
			})
		}, testkit.WithSize(480, 120), testkit.WithMode(theme.AppearanceLight))
		assertMarkersMatchPixels(t, "direct-RTL-on-View", h, diffEl, delSwatch, addSwatch, "12", "34", true)
	})
}

func TestInheritedParentTypographyAlignsWashesWithRenderedInk(t *testing.T) {
	plainCmp, err := textdiff.Compare(
		"The quick brown fox jumped OLD before breakfast",
		"The quick brown fox jumped NEW before breakfast",
		textdiff.Words,
	)
	if err != nil {
		t.Fatal(err)
	}
	emojiCmp, err := textdiff.Compare(
		"The quick brown fox jumped 👍🏽 before breakfast",
		"The quick brown fox jumped 👍🏻 before breakfast",
		textdiff.Words,
	)
	if err != nil {
		t.Fatal(err)
	}

	symbolCmp, err := textdiff.Compare("old ±", "old ×", textdiff.Characters)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name       string
		cmp        *textdiff.Comparison
		attr       s.Attr
		wrapNarrow bool
		plainPill  bool
	}{
		{"symbols", symbolCmp, s.Of(), false, false},
		{"plain/default", plainCmp, s.Of(), false, true},
		{"plain/letterspacing_bold", plainCmp, s.Of(s.LetterSpacing(3), s.FontWeight(s.Bold)), false, true},
		{"plain/align_end", plainCmp, s.Of(s.TextAlign(s.End)), false, true},
		{"plain/bold", plainCmp, s.Of(s.FontWeight(s.Bold)), false, true},
		{"plain/letterspacing_wrapped", plainCmp, s.Of(s.LetterSpacing(1.2)), true, true},
		{"emoji/letterspacing_bold", emojiCmp, s.Of(s.LetterSpacing(3), s.FontWeight(s.Bold)), false, false},
		{"emoji/align_end", emojiCmp, s.Of(s.TextAlign(s.End)), false, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			widthSig := ui.NewSignal(float32(566))
			var diffEl, delWashSw, addWashSw, delInkSw, addInkSw ui.Element
			h := testkit.New(t, func() {
				tokens := theme.TokensOf()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Justify(s.SpaceBetween)).Children(func() {
					ui.Column().Style(s.Width(func() s.Length { return s.Px(widthSig.Get()) }), tc.attr).Children(func() {
						diffEl = textdiff.View(tc.cmp, textdiff.Options{FontSize: 16})
					})
					ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
						delWashSw = ui.Box().Style(s.Width(12), s.Height(12), s.Background(func() s.Color {
							del, _ := diffSurfaceWashes(tokens.Get())
							return del
						}))
						addWashSw = ui.Box().Style(s.Width(12), s.Height(12), s.Background(func() s.Color {
							_, add := diffSurfaceWashes(tokens.Get())
							return add
						}))
						delInkSw = ui.Box().Style(s.Width(12), s.Height(12), s.Background(func() s.Color {
							return tokens.Get().Diff.DeletedText
						}))
						addInkSw = ui.Box().Style(s.Width(12), s.Height(12), s.Background(func() s.Color {
							return tokens.Get().Diff.AddedText
						}))
					})
				})
			}, testkit.WithSize(590, 220), testkit.WithMode(theme.AppearanceLight))

			lineH := diffEl.Bounds().H
			if tc.wrapNarrow {
				baseH := diffEl.Bounds().H
				for w := float32(460); w >= 220 && diffEl.Bounds().H <= baseH; w -= 30 {
					widthSig.Set(w)
					h.Frame()
				}
				if diffEl.Bounds().H <= baseH {
					t.Fatalf("failed to wrap text diff under narrow width: baseH=%.1f finalH=%.1f", baseH, diffEl.Bounds().H)
				}
			}

			im := h.Image()
			sample := func(el ui.Element) color.RGBA {
				b := el.Bounds()
				return im.RGBAAt(int(b.X+b.W/2), int(b.Y+b.H/2))
			}
			delWash := sample(delWashSw)
			addWash := sample(addWashSw)
			delInk := sample(delInkSw)
			addInk := sample(addInkSw)

			db := diffEl.Bounds()
			region := image.Rect(int(db.X), int(db.Y), int(db.X+db.W), int(db.Y+db.H)).Intersect(im.Bounds())

			// Both washes must follow the rendered ink, including any inherited
			// alignment and spacing. Allow for padding and antialiasing.
			check := func(label string, washColor, inkColor color.RGBA) {
				t.Helper()
				wash := pixelBounds(im, region, washColor)
				ink := pixelBounds(im, region, inkColor)
				if wash.Empty() || ink.Empty() {
					t.Fatalf("%s missing painted pixels: wash=%v ink=%v", label, wash, ink)
				}
				const padTol = 6
				if tc.plainPill {
					marker := h.MustAccessByRole(ui.RoleDeletion, "OLD").Bounds
					if label == "insertion" {
						marker = h.MustAccessByRole(ui.RoleInsertion, "NEW").Bounds
					}
					if math.Abs(float64(marker.Y+marker.H/2)-float64(wash.Min.Y+wash.Max.Y)/2) > padTol || math.Abs(float64(marker.X)-float64(wash.Min.X)) > padTol || math.Abs(float64(marker.X+marker.W)-float64(wash.Max.X)) > padTol {
						t.Errorf("%s marker %+v does not match wash %v", label, marker, wash)
					}
				}
				if wash.Min.X > ink.Min.X+2 || wash.Max.X < ink.Max.X-2 || ink.Min.X-wash.Min.X > padTol || wash.Max.X-ink.Max.X > padTol {
					t.Fatalf("%s wash %v drifted from ink %v", label, wash, ink)
				}
				height := float32(wash.Dy())
				if !wash.Overlaps(ink) || height > lineH+2 {
					t.Fatalf("%s wash %v outside single line of ink %v", label, wash, ink)
				}
				if tc.cmp == symbolCmp && height < lineH-2 {
					t.Fatalf("%s symbol highlight should span one line: height=%.1f line=%.1f", label, height, lineH)
				}
				if tc.plainPill && height >= lineH-2 {
					t.Fatalf("%s plain-text highlight lost compact height: height=%.1f line=%.1f", label, height, lineH)
				}
			}
			check("deletion", delWash, delInk)
			check("insertion", addWash, addInk)
		})
	}
}

func TestWrappedEmojiAndUnicodeHighlightsStayConfinedToChangedLines(t *testing.T) {
	before := "Hello world! cafe\u0301 (NFD: U+0065 U+0301) 👨‍👩‍👧‍👦 🇨🇳 👍🏽"
	after := "Hello worlds! café (NFC: U+00E9) 👩‍👩‍👧‍👦 🇬🇧 👍🏻"
	combined := "Hello worlds! cafe\u0301é (NFDC: U+0065 U+0301E9) 👨‍👩‍👧‍👦👩‍👩‍👧‍👦 🇨🇳🇬🇧 👍🏽👍🏻"

	cmp, err := textdiff.Compare(before, after, textdiff.Characters)
	if err != nil {
		t.Fatal(err)
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			widthSig := ui.NewSignal(float32(1000))
			var diffEl, delSwatch, addSwatch ui.Element
			h := testkit.New(t, func() {
				tokens := theme.TokensOf()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Justify(s.SpaceBetween)).Children(func() {
					ui.Box().Style(s.Width(func() s.Length { return s.Px(widthSig.Get()) })).Children(func() {
						diffEl = textdiff.View(cmp, textdiff.Options{FontSize: 16})
					})
					ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
						delSwatch = ui.Box().Style(s.Width(16), s.Height(16), s.Background(func() s.Color {
							del, _ := diffSurfaceWashes(tokens.Get())
							return del
						}))
						addSwatch = ui.Box().Style(s.Width(16), s.Height(16), s.Background(func() s.Color {
							_, add := diffSurfaceWashes(tokens.Get())
							return add
						}))
					})
				})
			}, testkit.WithSize(1040, 260), testkit.WithMode(mode))

			// Measure single-line width first, then derive a wrapping width that places
			// the trailing emoji change on line 2 regardless of host font metrics.
			singleH := diffEl.Bounds().H
			flagDelWide := h.MustAccessByRole(ui.RoleDeletion, "🇨🇳")
			delThumbWide := h.MustAccessByRole(ui.RoleDeletion, "👍🏽")
			addThumbWide := h.MustAccessByRole(ui.RoleInsertion, "👍🏻")
			dbWide := diffEl.Bounds()

			targetW := delThumbWide.Bounds.X - dbWide.X + delThumbWide.Bounds.W + 4
			if targetW >= addThumbWide.Bounds.X-dbWide.X+addThumbWide.Bounds.W {
				targetW = addThumbWide.Bounds.X - dbWide.X - 2
			}
			widthSig.Set(targetW)
			h.Frame()

			addThumb := h.MustAccessByRole(ui.RoleInsertion, "👍🏻")
			for step := 0; step < 6 && addThumb.Bounds.Y <= diffEl.Bounds().Y+singleH*0.5; step++ {
				targetW -= 20
				widthSig.Set(targetW)
				h.Frame()
				addThumb = h.MustAccessByRole(ui.RoleInsertion, "👍🏻")
			}

			db := diffEl.Bounds()
			if db.H <= singleH || addThumb.Bounds.Y <= db.Y+singleH*0.5 {
				t.Fatalf("failed to wrap trailing emoji onto line 2: singleH=%.1f wrapped=%+v thumb=%+v", singleH, db, addThumb.Bounds)
			}

			im := h.Image()
			delB, addB := delSwatch.Bounds(), addSwatch.Bounds()
			delRGBA := im.RGBAAt(int(delB.X+delB.W/2), int(delB.Y+delB.H/2))
			addRGBA := im.RGBAAt(int(addB.X+addB.W/2), int(addB.Y+addB.H/2))

			// 1. Unchanged prefix ("Hello world") on line 1, bounded dynamically before
			// the first actual change ("s"), must remain completely free of wash pixels.
			firstChange := h.MustAccessByRole(ui.RoleInsertion, "s")
			line1Bottom := int(addThumb.Bounds.Y)
			helloRegion := image.Rect(int(db.X), int(db.Y), int(firstChange.Bounds.X)-4, line1Bottom).Intersect(im.Bounds())
			if helloRegion.Empty() {
				t.Fatalf("empty unchanged prefix region: db=%+v firstChange=%+v", db, firstChange.Bounds)
			}
			if got := countRGBAPixels(im, helloRegion, addRGBA); got != 0 {
				t.Errorf("line-2 insertion wash bled into line-1 unchanged prefix (%d pixels in %v)", got, helloRegion)
			}
			if got := countRGBAPixels(im, helloRegion, delRGBA); got != 0 {
				t.Errorf("deletion wash bled into line-1 unchanged prefix (%d pixels in %v)", got, helloRegion)
			}

			// 2. Empty region on line 2 below line-1 compound emojis must not receive
			// downward vertical bars from line-1 emoji backgrounds.
			flagDel := h.MustAccessByRole(ui.RoleDeletion, "🇨🇳")
			if flagDel.Bounds.Y < addThumb.Bounds.Y-4 && flagDel.Bounds.X > addThumb.Bounds.X+addThumb.Bounds.W+6 {
				belowFlags := image.Rect(
					int(flagDel.Bounds.X),
					line1Bottom,
					int(db.X+db.W),
					int(db.Y+db.H),
				).Intersect(im.Bounds())
				if got := countRGBAPixels(im, belowFlags, delRGBA); got != 0 {
					t.Errorf("line-1 deletion wash bled downward into line 2 (%d pixels in %v)", got, belowFlags)
				}
				if got := countRGBAPixels(im, belowFlags, addRGBA); got != 0 {
					t.Errorf("line-1 insertion wash bled downward into line 2 (%d pixels in %v)", got, belowFlags)
				}
			}

			// 3. Wrapped line-2 emoji paints its semantic wash on line 2, while
			// non-emoji text changes on line 1 keep their compact rounded pill height.
			thumb2Region := image.Rect(
				max(int(db.X), int(addThumb.Bounds.X)-2),
				line1Bottom,
				int(addThumb.Bounds.X+addThumb.Bounds.W)+3,
				int(db.Y+db.H),
			).Intersect(im.Bounds())
			if got := countRGBAPixels(im, thumb2Region, addRGBA); got == 0 {
				t.Errorf("wrapped line-2 insertion emoji missing wash pixels in %v", thumb2Region)
			}
			asciiDel := h.MustAccessByRole(ui.RoleDeletion, "65 U+0301")
			asciiRegion := image.Rect(
				int(asciiDel.Bounds.X),
				int(db.Y),
				int(asciiDel.Bounds.X+asciiDel.Bounds.W),
				line1Bottom,
			).Intersect(im.Bounds())
			if wash := pixelBounds(im, asciiRegion, delRGBA); wash.Empty() || float32(wash.Dy()) >= singleH-2 {
				t.Errorf("ASCII deletion span missing compact wash in %v: bounds=%v line=%.1f", asciiRegion, wash, singleH)
			}

			// 4. Native selection and clipboard bytes stay exact across wrapping.
			h.MustClick(combined)
			h.Key(ui.Cmd, ui.KeyA)
			h.Key(ui.Cmd, ui.KeyC)
			if got := h.Clipboard(); got != combined {
				t.Fatalf("copied combined text = %q, want %q", got, combined)
			}

			// 5. Widening back to single line keeps unchanged prefix clean.
			widthSig.Set(flagDelWide.Bounds.X - dbWide.X + 400)
			h.Frame()
			dbBack := diffEl.Bounds()
			if dbBack.H >= db.H {
				t.Fatalf("expected single-line height < wrapped height: wide=%.1f wrapped=%.1f", dbBack.H, db.H)
			}
			// Collapse the selection so its paint cannot mask a misplaced wash.
			h.ClickAt(ui.Point{X: dbBack.X + 1, Y: dbBack.Center().Y})
			h.Frame()
			imWide := h.Image()
			line := image.Rect(int(dbBack.X), int(dbBack.Y), int(dbBack.X+dbBack.W), int(dbBack.Y+dbBack.H)).Intersect(imWide.Bounds())
			if countRGBAPixels(imWide, line, delRGBA) == 0 || countRGBAPixels(imWide, line, addRGBA) == 0 {
				t.Fatal("missing change colors after widening the view")
			}
			firstWide := h.MustAccessByRole(ui.RoleInsertion, "s")
			helloWide := image.Rect(int(dbBack.X), int(dbBack.Y), int(firstWide.Bounds.X)-4, int(dbBack.Y+dbBack.H)).Intersect(imWide.Bounds())
			if countRGBAPixels(imWide, helloWide, delRGBA) != 0 || countRGBAPixels(imWide, helloWide, addRGBA) != 0 {
				t.Errorf("single-line unchanged prefix stained in %v", helloWide)
			}
		})
	}

	// Explicit newlines and multibyte CJK keep unchanged lines completely unstained.
	t.Run("explicit newlines and multibyte unchanged lines", func(t *testing.T) {
		cjkBefore := "未改首行\n我们明天上线 👍🏽\n未改末行"
		cjkAfter := "未改首行\n我们下周上线 👍🏻\n未改末行"
		cjkCmp, err := textdiff.Compare(cjkBefore, cjkAfter, textdiff.Words)
		if err != nil {
			t.Fatal(err)
		}
		var diffEl, delSwatch, addSwatch ui.Element
		h := testkit.New(t, func() {
			tokens := theme.TokensOf()
			ui.Column().Style(s.Width(360), s.Height(s.Fill), s.Padding(12), s.Justify(s.SpaceBetween)).Children(func() {
				diffEl = textdiff.View(cjkCmp, textdiff.Options{FontSize: 16})
				ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
					delSwatch = ui.Box().Style(s.Width(16), s.Height(16), s.Background(func() s.Color {
						del, _ := diffSurfaceWashes(tokens.Get())
						return del
					}))
					addSwatch = ui.Box().Style(s.Width(16), s.Height(16), s.Background(func() s.Color {
						_, add := diffSurfaceWashes(tokens.Get())
						return add
					}))
				})
			})
		}, testkit.WithSize(420, 240), testkit.WithMode(theme.AppearanceDark))

		delThumb := h.MustAccessByRole(ui.RoleDeletion, "👍🏽")
		im := h.Image()
		delB, addB := delSwatch.Bounds(), addSwatch.Bounds()
		delRGBA := im.RGBAAt(int(delB.X+delB.W/2), int(delB.Y+delB.H/2))
		addRGBA := im.RGBAAt(int(addB.X+addB.W/2), int(addB.Y+addB.H/2))

		db := diffEl.Bounds()
		line1Region := image.Rect(int(db.X), int(db.Y), int(db.X+db.W), int(delThumb.Bounds.Y)).Intersect(im.Bounds())
		line3Region := image.Rect(int(db.X), int(delThumb.Bounds.Y+delThumb.Bounds.H), int(db.X+db.W), int(db.Y+db.H)).Intersect(im.Bounds())
		if countRGBAPixels(im, line1Region, delRGBA) != 0 || countRGBAPixels(im, line1Region, addRGBA) != 0 {
			t.Errorf("unchanged first line stained by line-2 diff washes: %v", line1Region)
		}
		if countRGBAPixels(im, line3Region, delRGBA) != 0 || countRGBAPixels(im, line3Region, addRGBA) != 0 {
			t.Errorf("unchanged third line stained by line-2 diff washes: %v", line3Region)
		}
	})
}
