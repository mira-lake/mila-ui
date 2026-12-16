package visual_test

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
)

type visualTolerance struct {
	channelEpsilon  int
	maxDiffRatio    float64
	maxDiffPixels   int
	maxChannelDelta int
}

var defaultVisualTolerance = visualTolerance{
	channelEpsilon:  2,
	maxDiffRatio:    0.0015, // 0.15% of viewport pixels
	maxDiffPixels:   100,    // strict cap catching compact patch regressions such as 12x12 blocks (144 px)
	maxChannelDelta: 24,
}

type visualDiffReport struct {
	wantBounds        image.Rectangle
	gotBounds         image.Rectangle
	sizeMismatch      bool
	totalPixels       int
	minorDiffPixels   int
	significantPixels int
	significantRatio  float64
	maxChannelDelta   int
	hasFirstDiff      bool
	firstDiffPoint    image.Point
	firstWantRGBA     color.RGBA
	firstGotRGBA      color.RGBA
	passed            bool
	failureReason     string
}

func pixelChannelDelta(a, b color.RGBA) int {
	dr := absDeltaU8(a.R, b.R)
	dg := absDeltaU8(a.G, b.G)
	db := absDeltaU8(a.B, b.B)
	da := absDeltaU8(a.A, b.A)
	return max(max(dr, dg), max(db, da))
}

func absDeltaU8(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func isUniformRGBA(img *image.RGBA) bool {
	if img == nil {
		return true
	}
	b := img.Bounds()
	if b.Empty() {
		return true
	}
	first := img.RGBAAt(b.Min.X, b.Min.Y)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.RGBAAt(x, y) != first {
				return false
			}
		}
	}
	return true
}

func compareVisualImages(want, got *image.RGBA, tol visualTolerance) visualDiffReport {
	if want == nil || got == nil {
		return visualDiffReport{
			sizeMismatch:  true,
			passed:        false,
			failureReason: "nil image supplied to visual comparison",
		}
	}
	wb := want.Bounds()
	gb := got.Bounds()
	rep := visualDiffReport{
		wantBounds: wb,
		gotBounds:  gb,
	}
	if wb.Dx() != gb.Dx() || wb.Dy() != gb.Dy() {
		rep.sizeMismatch = true
		rep.failureReason = fmt.Sprintf("dimension mismatch: want %dx%d, got %dx%d", wb.Dx(), wb.Dy(), gb.Dx(), gb.Dy())
		return rep
	}
	w, h := wb.Dx(), wb.Dy()
	rep.totalPixels = w * h
	if rep.totalPixels == 0 {
		rep.passed = true
		return rep
	}

	for y := range h {
		for x := range w {
			wc := want.RGBAAt(wb.Min.X+x, wb.Min.Y+y)
			gc := got.RGBAAt(gb.Min.X+x, gb.Min.Y+y)
			delta := pixelChannelDelta(wc, gc)
			if delta == 0 {
				continue
			}
			if delta > rep.maxChannelDelta {
				rep.maxChannelDelta = delta
			}
			if delta <= tol.channelEpsilon {
				rep.minorDiffPixels++
				continue
			}
			rep.significantPixels++
			if !rep.hasFirstDiff {
				rep.hasFirstDiff = true
				rep.firstDiffPoint = image.Pt(x, y)
				rep.firstWantRGBA = wc
				rep.firstGotRGBA = gc
			}
		}
	}

	rep.significantRatio = float64(rep.significantPixels) / float64(rep.totalPixels)
	var reasons []string
	if rep.significantRatio > tol.maxDiffRatio {
		reasons = append(reasons, fmt.Sprintf("significant diff ratio %.4f%% > %.4f%%", rep.significantRatio*100, tol.maxDiffRatio*100))
	}
	if tol.maxDiffPixels >= 0 && rep.significantPixels > tol.maxDiffPixels {
		reasons = append(reasons, fmt.Sprintf("significant diff pixels %d > %d", rep.significantPixels, tol.maxDiffPixels))
	}
	if tol.maxChannelDelta >= 0 && rep.maxChannelDelta > tol.maxChannelDelta {
		reasons = append(reasons, fmt.Sprintf("max channel delta %d > %d", rep.maxChannelDelta, tol.maxChannelDelta))
	}
	if len(reasons) == 0 {
		rep.passed = true
	} else {
		rep.failureReason = strings.Join(reasons, "; ")
	}
	return rep
}

func buildDiffVisualization(want, got *image.RGBA, epsilon int) *image.RGBA {
	wb := want.Bounds()
	gb := got.Bounds()
	w := max(wb.Dx(), gb.Dx())
	h := max(wb.Dy(), gb.Dy())
	diff := image.NewRGBA(image.Rect(0, 0, w, h))

	for y := range h {
		for x := range w {
			inWant := x < wb.Dx() && y < wb.Dy()
			inGot := x < gb.Dx() && y < gb.Dy()
			if !inWant || !inGot {
				diff.SetRGBA(x, y, color.RGBA{R: 255, G: 0, B: 255, A: 255})
				continue
			}
			wc := want.RGBAAt(wb.Min.X+x, wb.Min.Y+y)
			gc := got.RGBAAt(gb.Min.X+x, gb.Min.Y+y)
			delta := pixelChannelDelta(wc, gc)
			switch {
			case delta > epsilon:
				if delta >= 24 {
					diff.SetRGBA(x, y, color.RGBA{R: 255, G: 0, B: 204, A: 255})
				} else {
					diff.SetRGBA(x, y, color.RGBA{R: 255, G: 48, B: 48, A: 255})
				}
			case delta > 0:
				diff.SetRGBA(x, y, color.RGBA{R: 184, G: 136, B: 32, A: 255})
			default:
				luma := uint8((int(gc.R)*299 + int(gc.G)*587 + int(gc.B)*114) / 3000)
				diff.SetRGBA(x, y, color.RGBA{R: luma, G: luma, B: luma, A: 255})
			}
		}
	}
	return diff
}

func validateVisualBaselineName(name string) error {
	if name == "" {
		return errors.New("visual baseline name must not be empty")
	}
	for i := range len(name) {
		ch := name[i]
		valid := (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_'
		if !valid {
			return fmt.Errorf("invalid visual baseline name %q: must match ^[a-z0-9_-]+$", name)
		}
	}
	return nil
}

func writePNGFile(path string, img image.Image) (retErr error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".visual-*.png.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer func() {
		if retErr != nil {
			_ = os.Remove(tmpPath)
		}
	}()
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(tmp, img); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, path)
}

func readPNGFile(path string) (*image.RGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	decoded, err := png.Decode(f)
	if err != nil {
		return nil, err
	}
	return testkit.ToRGBA(decoded), nil
}

func verifyVisualBaseline(goldenDir, diagDir, name string, got *image.RGBA, tol visualTolerance, update bool) (visualDiffReport, error) {
	if err := validateVisualBaselineName(name); err != nil {
		return visualDiffReport{}, err
	}
	if got == nil || got.Bounds().Empty() {
		return visualDiffReport{}, fmt.Errorf("visual baseline %q rendered an empty image", name)
	}
	if isUniformRGBA(got) {
		b := got.Bounds()
		px := got.RGBAAt(b.Min.X, b.Min.Y)
		return visualDiffReport{}, fmt.Errorf("visual baseline %q rendered a uniform single-color frame (%dx%d rgba=%+v); refusing blank baseline", name, b.Dx(), b.Dy(), px)
	}

	goldenPath := filepath.Join(goldenDir, name+".png")
	if update {
		if err := writePNGFile(goldenPath, got); err != nil {
			return visualDiffReport{}, fmt.Errorf("write visual baseline %s: %w", goldenPath, err)
		}
		return visualDiffReport{gotBounds: got.Bounds(), passed: true}, nil
	}

	want, err := readPNGFile(goldenPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			gotPath := filepath.Join(diagDir, name+"-got.png")
			if writeErr := writePNGFile(gotPath, got); writeErr != nil {
				return visualDiffReport{}, fmt.Errorf(
					"missing visual baseline %s (failed to save diagnostic output %s: %v); regenerate with: MILA_VISUAL_UPDATE=1 go test -count=1 ./tests/visual",
					goldenPath, gotPath, writeErr,
				)
			}
			return visualDiffReport{}, fmt.Errorf(
				"missing visual baseline %s (captured %dx%d to %s); regenerate with: MILA_VISUAL_UPDATE=1 go test -count=1 ./tests/visual",
				goldenPath, got.Bounds().Dx(), got.Bounds().Dy(), gotPath,
			)
		}
		return visualDiffReport{}, fmt.Errorf("read visual baseline %s: %w", goldenPath, err)
	}

	rep := compareVisualImages(want, got, tol)
	if rep.passed {
		return rep, nil
	}

	gotPath := filepath.Join(diagDir, "got.png")
	diffPath := filepath.Join(diagDir, "diff.png")
	if err := writePNGFile(gotPath, got); err != nil {
		return rep, fmt.Errorf("visual baseline %q failed (%s), and writing got.png failed: %w", name, rep.failureReason, err)
	}
	diffImg := buildDiffVisualization(want, got, tol.channelEpsilon)
	if err := writePNGFile(diffPath, diffImg); err != nil {
		return rep, fmt.Errorf("visual baseline %q failed (%s), and writing diff.png failed: %w", name, rep.failureReason, err)
	}

	firstDetail := "none"
	if rep.hasFirstDiff {
		firstDetail = fmt.Sprintf("(%d,%d) want=rgba(%d,%d,%d,%d) got=rgba(%d,%d,%d,%d)",
			rep.firstDiffPoint.X, rep.firstDiffPoint.Y,
			rep.firstWantRGBA.R, rep.firstWantRGBA.G, rep.firstWantRGBA.B, rep.firstWantRGBA.A,
			rep.firstGotRGBA.R, rep.firstGotRGBA.G, rep.firstGotRGBA.B, rep.firstGotRGBA.A,
		)
	}
	return rep, fmt.Errorf(
		"visual regression in %q (%s): %s | size want=%dx%d got=%dx%d | diff=%d/%d (%.4f%%, minor_aa=%d) | max_channel_delta=%d | first_diff=%s | diagnostics: got=%s diff=%s | update: MILA_VISUAL_UPDATE=1 go test -count=1 ./tests/visual",
		name, goldenPath, rep.failureReason,
		rep.wantBounds.Dx(), rep.wantBounds.Dy(), rep.gotBounds.Dx(), rep.gotBounds.Dy(),
		rep.significantPixels, rep.totalPixels, rep.significantRatio*100, rep.minorDiffPixels,
		rep.maxChannelDelta, firstDetail, gotPath, diffPath,
	)
}

func assertVisualBaseline(t *testing.T, goldenDir, name string, got *image.RGBA, update bool) {
	t.Helper()
	rep, err := verifyVisualBaseline(goldenDir, t.TempDir(), name, got, defaultVisualTolerance, update)
	if err != nil {
		t.Error(err)
		return
	}
	if !update {
		t.Logf("baseline %s: %dx%d sig_diff=%d minor_aa=%d max_delta=%d",
			name, rep.gotBounds.Dx(), rep.gotBounds.Dy(), rep.significantPixels, rep.minorDiffPixels, rep.maxChannelDelta)
	}
}

func makeSyntheticSceneImage(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	bg := color.RGBA{R: 245, G: 246, B: 248, A: 255}
	card := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	accent := color.RGBA{R: 37, G: 99, B: 235, A: 255}
	ink := color.RGBA{R: 24, G: 24, B: 27, A: 255}
	for y := range h {
		for x := range w {
			c := bg
			if x >= 16 && x < w-16 && y >= 16 && y < h-16 {
				c = card
			}
			if x >= 32 && x < 120 && y >= 32 && y < 64 {
				c = accent
			}
			if x >= 140 && x < 240 && y >= 42 && y < 54 {
				c = ink
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func TestVisualComparisonEngine(t *testing.T) {
	t.Run("IdenticalImagePasses", func(t *testing.T) {
		goldenDir := t.TempDir()
		diagDir := t.TempDir()
		base := makeSyntheticSceneImage(320, 200)

		if _, err := verifyVisualBaseline(goldenDir, diagDir, "sample-light", base, defaultVisualTolerance, true); err != nil {
			t.Fatalf("update synthetic baseline: %v", err)
		}
		if _, err := verifyVisualBaseline(goldenDir, diagDir, "sample-light", testkit.CloneRGBA(base), defaultVisualTolerance, false); err != nil {
			t.Fatalf("identical baseline verify failed: %v", err)
		}
		rep := compareVisualImages(base, base, defaultVisualTolerance)
		if !rep.passed || rep.significantPixels != 0 || rep.minorDiffPixels != 0 || rep.maxChannelDelta != 0 {
			t.Fatalf("unexpected identical diff report: %+v", rep)
		}
	})

	t.Run("MinorAntialiasNoiseWithinTolerancePasses", func(t *testing.T) {
		base := makeSyntheticSceneImage(320, 200)
		jittered := testkit.CloneRGBA(base)
		// Apply <= 2 per-channel jitter along many edge pixels, plus a handful of small AA shifts.
		for x := 32; x < 120; x++ {
			c := jittered.RGBAAt(x, 32)
			c.R += 2
			jittered.SetRGBA(x, 32, c)
		}
		for i := range 8 {
			c := jittered.RGBAAt(32+i, 63)
			c.B -= 6
			jittered.SetRGBA(32+i, 63, c)
		}
		rep := compareVisualImages(base, jittered, defaultVisualTolerance)
		if !rep.passed {
			t.Fatalf("expected minor AA jitter to pass, got failure: %s (%+v)", rep.failureReason, rep)
		}
		if rep.minorDiffPixels != 88 || rep.significantPixels != 8 || rep.maxChannelDelta != 6 {
			t.Fatalf("unexpected AA jitter metrics: %+v", rep)
		}
	})

	t.Run("Tampered12x12PatchFailsWithDiagnostics", func(t *testing.T) {
		goldenDir := t.TempDir()
		diagDir := t.TempDir()
		base := makeSyntheticSceneImage(480, 280)
		if _, err := verifyVisualBaseline(goldenDir, diagDir, "button-patch", base, defaultVisualTolerance, true); err != nil {
			t.Fatalf("write synthetic golden: %v", err)
		}

		// Tamper a 12x12 color patch (144 pixels) over the button region.
		tampered := testkit.CloneRGBA(base)
		for y := 40; y < 52; y++ {
			for x := 48; x < 60; x++ {
				tampered.SetRGBA(x, y, color.RGBA{R: 220, G: 38, B: 38, A: 255})
			}
		}

		_, err := verifyVisualBaseline(goldenDir, diagDir, "button-patch", tampered, defaultVisualTolerance, false)
		if err == nil {
			t.Fatal("expected 12x12 tampered patch to fail visual comparison")
		}
		msg := err.Error()
		for _, wantSubstr := range []string{"144/", "first_diff=(48,40)", "got.png", "diff.png", "MILA_VISUAL_UPDATE=1"} {
			if !strings.Contains(msg, wantSubstr) {
				t.Errorf("error message missing %q:\n%s", wantSubstr, msg)
			}
		}

		// Diagnostics must live exclusively in diagDir and never pollute goldenDir.
		if _, statErr := os.Stat(filepath.Join(diagDir, "got.png")); statErr != nil {
			t.Fatalf("expected diagnostic got.png in temp dir: %v", statErr)
		}
		diffImg, readErr := readPNGFile(filepath.Join(diagDir, "diff.png"))
		if readErr != nil {
			t.Fatalf("expected diagnostic diff.png in temp dir: %v", readErr)
		}
		if diffImg.RGBAAt(50, 45) != (color.RGBA{R: 255, G: 0, B: 204, A: 255}) {
			t.Errorf("expected highlighted magenta diff pixel at (50,45), got %+v", diffImg.RGBAAt(50, 45))
		}
		entries, listErr := os.ReadDir(goldenDir)
		if listErr != nil || len(entries) != 1 || entries[0].Name() != "button-patch.png" {
			t.Errorf("goldenDir must not be polluted by diagnostics; entries=%v err=%v", entries, listErr)
		}
	})

	t.Run("Subtle12x12ShiftAlsoFailsByPixelCap", func(t *testing.T) {
		base := makeSyntheticSceneImage(640, 380)
		subtle := testkit.CloneRGBA(base)
		for y := 40; y < 52; y++ {
			for x := 48; x < 60; x++ {
				c := subtle.RGBAAt(x, y)
				c.R += 8
				subtle.SetRGBA(x, y, c)
			}
		}
		rep := compareVisualImages(base, subtle, defaultVisualTolerance)
		if rep.passed {
			t.Fatalf("expected subtle 12x12 patch shift (144 px, delta 8) to fail, got pass: %+v", rep)
		}
		if rep.significantPixels != 144 {
			t.Fatalf("significantPixels = %d, want 144", rep.significantPixels)
		}
	})

	t.Run("MissingBaselineFailsWithUpdateHint", func(t *testing.T) {
		goldenDir := t.TempDir()
		diagDir := t.TempDir()
		base := makeSyntheticSceneImage(240, 160)

		_, err := verifyVisualBaseline(goldenDir, diagDir, "missing-scene-dark", base, defaultVisualTolerance, false)
		if err == nil {
			t.Fatal("expected missing baseline to fail when update mode is disabled")
		}
		if !strings.Contains(err.Error(), "MILA_VISUAL_UPDATE=1") {
			t.Errorf("missing baseline error should include update instructions; got: %v", err)
		}
		entries, listErr := os.ReadDir(goldenDir)
		if listErr != nil || len(entries) != 0 {
			t.Errorf("missing baseline check must not create files in goldenDir; entries=%v err=%v", entries, listErr)
		}
	})

	t.Run("UniformBlankImageRejected", func(t *testing.T) {
		goldenDir := t.TempDir()
		diagDir := t.TempDir()
		blank := image.NewRGBA(image.Rect(0, 0, 120, 80))
		for y := range 80 {
			for x := range 120 {
				blank.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 255, A: 255})
			}
		}
		if _, err := verifyVisualBaseline(goldenDir, diagDir, "blank-light", blank, defaultVisualTolerance, true); err == nil {
			t.Fatal("expected uniform blank image to be rejected in update mode")
		}
		if _, err := verifyVisualBaseline(goldenDir, diagDir, "blank-light", blank, defaultVisualTolerance, false); err == nil {
			t.Fatal("expected uniform blank image to be rejected in verify mode")
		}

		// Even when a valid baseline already exists on disk, blank output must fail
		// in both verify and update modes without overwriting the saved baseline.
		valid := makeSyntheticSceneImage(120, 80)
		if _, err := verifyVisualBaseline(goldenDir, diagDir, "existing-light", valid, defaultVisualTolerance, true); err != nil {
			t.Fatalf("seed valid baseline: %v", err)
		}
		goldenPath := filepath.Join(goldenDir, "existing-light.png")
		beforeBytes, err := os.ReadFile(goldenPath)
		if err != nil {
			t.Fatalf("read seeded baseline: %v", err)
		}
		if _, err := verifyVisualBaseline(goldenDir, diagDir, "existing-light", blank, defaultVisualTolerance, false); err == nil {
			t.Fatal("expected uniform blank image to fail verify against existing baseline")
		}
		if _, err := verifyVisualBaseline(goldenDir, diagDir, "existing-light", blank, defaultVisualTolerance, true); err == nil {
			t.Fatal("expected uniform blank image to fail update against existing baseline")
		}
		afterBytes, err := os.ReadFile(goldenPath)
		if err != nil {
			t.Fatalf("re-read seeded baseline: %v", err)
		}
		if string(beforeBytes) != string(afterBytes) {
			t.Fatal("rejected blank update mutated existing baseline file")
		}
	})

	t.Run("InvalidBaselineNamesRejected", func(t *testing.T) {
		goldenDir := t.TempDir()
		diagDir := t.TempDir()
		base := makeSyntheticSceneImage(160, 100)
		for _, badName := range []string{"", "../escape", "sub/dir", `sub\dir`, "..", "UpperCase", "has space", "dot.png"} {
			if _, err := verifyVisualBaseline(goldenDir, diagDir, badName, base, defaultVisualTolerance, true); err == nil {
				t.Errorf("expected invalid baseline name %q to be rejected in update mode", badName)
			}
			if _, err := verifyVisualBaseline(goldenDir, diagDir, badName, base, defaultVisualTolerance, false); err == nil {
				t.Errorf("expected invalid baseline name %q to be rejected in verify mode", badName)
			}
		}
		entries, err := os.ReadDir(goldenDir)
		if err != nil || len(entries) != 0 {
			t.Fatalf("invalid baseline names must not create files in goldenDir; entries=%v err=%v", entries, err)
		}
	})

	t.Run("RatioLimitFailsIndependently", func(t *testing.T) {
		// 40x40 = 1600 px; 4 differing pixels = 0.25% > 0.15%, while count (4 <= 100)
		// and maxChannelDelta (6 <= 24) both stay within limits.
		base := makeSyntheticSceneImage(40, 40)
		shifted := testkit.CloneRGBA(base)
		for x := range 4 {
			c := shifted.RGBAAt(x, 0)
			c.R -= 6
			shifted.SetRGBA(x, 0, c)
		}
		rep := compareVisualImages(base, shifted, defaultVisualTolerance)
		if rep.passed {
			t.Fatalf("expected ratio-only breach to fail, got pass: %+v", rep)
		}
		if !strings.Contains(rep.failureReason, "significant diff ratio") {
			t.Errorf("expected failure reason to cite ratio limit, got: %q", rep.failureReason)
		}
		if strings.Contains(rep.failureReason, "significant diff pixels") || strings.Contains(rep.failureReason, "max channel delta") {
			t.Errorf("expected ratio-only failure without pixel/delta breaches, got: %q", rep.failureReason)
		}
	})

	t.Run("MaxChannelDeltaFailsIndependently", func(t *testing.T) {
		// 480x280 = 134400 px; 1 differing pixel with delta 40 stays far below both
		// ratio (0.0007% <= 0.15%) and pixel cap (1 <= 100), breaching only maxChannelDelta.
		base := makeSyntheticSceneImage(480, 280)
		spike := testkit.CloneRGBA(base)
		c := spike.RGBAAt(100, 100)
		c.G -= 40
		spike.SetRGBA(100, 100, c)

		rep := compareVisualImages(base, spike, defaultVisualTolerance)
		if rep.passed {
			t.Fatalf("expected single-pixel channel spike to fail, got pass: %+v", rep)
		}
		if !strings.Contains(rep.failureReason, "max channel delta") {
			t.Errorf("expected failure reason to cite max channel delta, got: %q", rep.failureReason)
		}
		if strings.Contains(rep.failureReason, "significant diff ratio") || strings.Contains(rep.failureReason, "significant diff pixels") {
			t.Errorf("expected channel-delta-only failure without ratio/pixel breaches, got: %q", rep.failureReason)
		}
	})

	t.Run("DimensionMismatchFails", func(t *testing.T) {
		a := makeSyntheticSceneImage(320, 200)
		b := makeSyntheticSceneImage(300, 200)
		rep := compareVisualImages(a, b, defaultVisualTolerance)
		if rep.passed || !rep.sizeMismatch {
			t.Fatalf("expected dimension mismatch failure, got %+v", rep)
		}
	})
}
