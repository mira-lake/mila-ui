package textdiff_test

import (
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCombinedDiffPaintsSemanticWashesOnOLED(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true})
	tok := theme.TokensFor(app.Theme)
	wantDel := tok.Surface.Canvas.Mix(tok.Status.Danger.Mark, 0.30)
	wantAdd := tok.Surface.Canvas.Mix(tok.Status.Success.Mark, 0.28)
	if wantDel.R < 50 || wantAdd.G < 45 {
		t.Fatalf("OLED inline diff surfaces are too dim: del=%v add=%v", wantDel, wantAdd)
	}
	cmp, err := textdiff.Compare("removed", "inserted", textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		textdiff.View(c, cmp, textdiff.Options{})
	}, 320, 80)
	im := tt.Image()
	for _, wash := range []ui.Color{wantDel, wantAdd} {
		want := color.RGBA{R: wash.R, G: wash.G, B: wash.B, A: wash.A}
		count := 0
		for y := 0; y < im.Bounds().Dy(); y++ {
			for x := 0; x < im.Bounds().Dx(); x++ {
				if im.RGBAAt(x, y) == want {
					count++
				}
			}
		}
		if count == 0 {
			t.Errorf("semantic diff wash %v did not paint", wash)
		}
	}
}

func TestSnapshotAndDetachedRanges(t *testing.T) {
	c, err := textdiff.Compare("我们明天发布。", "我们下周发布。", textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	s := c.Segments()
	if len(s) != 4 || s[0].Text != "我们" || s[1].Kind != textdiff.Deleted || s[2].Kind != textdiff.Inserted || s[3].Text != "发布。" {
		t.Fatalf("unexpected diff: %+v", s)
	}
	s[0].Text = "mutated"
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
	for _, dark := range []bool{false, true} {
		display := textdiff.Combined
		width := float32(600)
		appearance := dark
		mounted := true
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(appearance))
			ui.Column(c).Width(width).Padding(20).Children(func() {
				if mounted {
					textdiff.View(c.Key("diff"), cmp, textdiff.Options{Description: "Text comparison", Display: display})
				}
			})
		}, 680, 480)
		if !tt.HasText("明天") || !tt.HasText("下周") {
			t.Fatal("missing visible changes")
		}
		if _, ok := tt.AccessByRole(ui.RoleDeletion, "明天"); !ok {
			t.Fatal("missing deletion role")
		}
		if _, ok := tt.AccessByRole(ui.RoleInsertion, "下周"); !ok {
			t.Fatal("missing insertion role")
		}
		wide, _ := tt.Find(combined)
		if err := tt.Click(combined); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Ctrl, ui.KeyA)
		width = 260
		appearance = !dark
		tt.Frame()
		narrow, _ := tt.Find(combined)
		if narrow.H <= wide.H {
			t.Fatalf("no native wrapping: %v -> %v", wide, narrow)
		}
		tt.Key(ui.Ctrl, ui.KeyC)
		if got := tt.Clipboard(); got != combined {
			t.Fatalf("resize and appearance change lost selection: %q", got)
		}
		appearance = dark
		for _, mode := range []textdiff.Display{textdiff.Combined, textdiff.OriginalOnly, textdiff.ReplacementOnly} {
			display = mode
			tt.Frame()
			want := combined
			if mode == textdiff.OriginalOnly {
				want = before
			}
			if mode == textdiff.ReplacementOnly {
				want = after
			}
			if err := tt.Click(want); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Key(ui.Ctrl, ui.KeyC)
			if tt.Clipboard() != want {
				t.Fatalf("display %v copied %q, want %q", mode, tt.Clipboard(), want)
			}
		}
		mounted = false
		tt.Frame()
		if tt.HasText(combined) || tt.HasText(after) {
			t.Fatal("unmounted diff remained in the text tree")
		}
		mounted = true
		display = textdiff.Combined
		tt.Frame()
		if err := tt.Click(combined); err != nil {
			t.Fatal(err)
		}
		if dir := os.Getenv("MILA_EVIDENCE"); dir != "" {
			name := "textdiff-light.png"
			if dark {
				name = "textdiff-dark.png"
			}
			f, err := os.Create(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, tt.Image())
			closeErr := f.Close()
			if err != nil {
				t.Fatal(err)
			}
			if closeErr != nil {
				t.Fatal(closeErr)
			}
		}
	}
}

func TestViewInvalidTypographyUsesDefaults(t *testing.T) {
	cmp, err := textdiff.Compare("old text", "new text", textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	var size float32
	tt := ui.NewTester(func(c *ui.Context) {
		textdiff.View(c, cmp, textdiff.Options{FontSize: size, LineHeight: size}).Label("Prose comparison")
	}, 340, 140)
	baseline, ok := tt.Find("Prose comparison")
	if !ok {
		t.Fatal("default text diff missing")
	}
	for _, size = range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		tt.Frame()
		got, ok := tt.Find("Prose comparison")
		if !ok || got != baseline {
			t.Fatalf("measurement %v produced %+v, default bounds %+v", size, got, baseline)
		}
	}
}
