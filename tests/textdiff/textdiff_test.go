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

func TestCombinedDiffPaintsSemanticWashesAcrossAppearancesAndLiveSwitch(t *testing.T) {
	cmp, err := textdiff.Compare("removed", "inserted", textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}

	rawWashes := func(tok *theme.Tokens) (delWash, addWash s.Color) {
		delWash = tok.Diff.DeletedSurface
		addWash = tok.Diff.AddedSurface
		if tok.Traits.FlatRestingSurfaces {
			delWash = tok.Surface.Canvas.Mix(tok.Status.Danger.Mark, 0.30)
			addWash = tok.Surface.Canvas.Mix(tok.Status.Success.Mark, 0.28)
		}
		return delWash, addWash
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
						del, _ := rawWashes(tokens.Get())
						return del
					}))
					addSwatch = ui.Box().Style(s.Width(16), s.Height(16), s.Background(func() s.Color {
						_, add := rawWashes(tokens.Get())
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
		rawDel, rawAdd := rawWashes(tok)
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

func pixelXRange(im interface {
	Bounds() image.Rectangle
	RGBAAt(x, y int) color.RGBA
}, region image.Rectangle, want color.RGBA) (minX, maxX int, found bool) {
	minX = region.Max.X
	maxX = region.Min.X
	for y := region.Min.Y; y < region.Max.Y; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			if im.RGBAAt(x, y) == want {
				if !found {
					found = true
				}
				minX = min(minX, x)
				maxX = max(maxX, x)
			}
		}
	}
	return minX, maxX, found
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

		delMinX, delMaxX, delFound := pixelXRange(im, region, delRGBA)
		addMinX, addMaxX, addFound := pixelXRange(im, region, addRGBA)
		if !delFound || !addFound {
			t.Fatalf("%s: diff wash pixels missing (del=%v add=%v)", label, delFound, addFound)
		}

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
