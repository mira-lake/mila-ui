package expandabletext_test

import (
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestInheritedLetterSpacingClampsFoldedPreview(t *testing.T) {
	const body = "hello world hello world"
	const width = 210 // Fits unspaced text with room to spare, but not four extra DIPs per letter.
	const lineH = float32(24)

	t.Run("static-letter-spacing", func(t *testing.T) {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(width), s.LetterSpacing(4)).Children(func() {
				expandabletext.Text(open, body, expandabletext.Options{
					Lines:      1,
					FontSize:   16,
					LineHeight: 1.5,
					MoreLabel:  prop.Str("Read more"),
					LessLabel:  prop.Str("Show less"),
				})
				ui.Box().Label("After").Style(s.Size(10, 10))
			})
		}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true))
		h.Frame()
		h.Frame()

		btn, ok := h.AccessByRole(ui.RoleButton, "Read more")
		if !ok {
			t.Fatal("missing disclosure toggle when inherited LetterSpacing wraps text past Lines=1")
		}
		if math.Abs(float64(btn.Bounds.Y-(lineH+4))) > 1.5 {
			t.Fatalf("toggle Y = %.2f, want ~%.2f (1-line preview + 4 DIP gap)", btn.Bounds.Y, lineH+4)
		}
		afterFolded := h.MustFind("After")
		if afterFolded.Y >= btn.Bounds.Y+btn.Bounds.H+10 {
			t.Fatalf("sibling Y = %.2f exceeds folded preview + toggle height (toggle=%+v)", afterFolded.Y, btn.Bounds)
		}

		h.MustClickRole(ui.RoleButton, "Read more")
		h.Frame()
		bodyRect := h.MustFind(body)
		if bodyRect.H < lineH*1.8 {
			t.Fatalf("expanded body height = %.2f, want ~%.2f (2 wrapped lines)", bodyRect.H, lineH*2)
		}
	})

	t.Run("dynamic-letter-spacing-roundtrip", func(t *testing.T) {
		open := ui.NewSignal(false)
		ls := ui.NewSignal[float32](0)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(width), s.Dynamic(func() s.Attr {
				return s.LetterSpacing(ls.Get())
			})).Children(func() {
				expandabletext.Text(open, body, expandabletext.Options{
					Lines:      1,
					FontSize:   16,
					LineHeight: 1.5,
					MoreLabel:  prop.Str("Read more"),
					LessLabel:  prop.Str("Show less"),
				})
				ui.Box().Label("After").Style(s.Size(10, 10))
			})
		}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true))
		h.Frame()
		h.Frame()

		if _, ok := h.AccessByRole(ui.RoleButton, "Read more"); ok {
			t.Fatal("unexpected toggle at LetterSpacing=0")
		}
		if y := h.MustFind("After").Y; math.Abs(float64(y-lineH)) > 1 {
			t.Fatalf("initial sibling Y = %.2f, want %.2f", y, lineH)
		}

		ls.Set(4)
		h.Frame()
		h.Frame()
		btn, ok := h.AccessByRole(ui.RoleButton, "Read more")
		if !ok {
			t.Fatal("dynamic LetterSpacing=4 did not expose disclosure toggle")
		}
		if math.Abs(float64(btn.Bounds.Y-(lineH+4))) > 1.5 {
			t.Fatalf("after LetterSpacing=4: toggle Y = %.2f, want ~%.2f", btn.Bounds.Y, lineH+4)
		}

		ls.Set(0)
		h.Frame()
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleButton, "Read more"); ok {
			t.Fatal("restoring LetterSpacing=0 kept stale disclosure toggle")
		}
		if y := h.MustFind("After").Y; math.Abs(float64(y-lineH)) > 1 {
			t.Fatalf("after LetterSpacing=0: sibling Y = %.2f, want %.2f", y, lineH)
		}
	})
}

func TestSubHalfDipWrapThresholdUpdatesDisclosure(t *testing.T) {
	const body = "hello world hello world"
	const lineH = float32(24)

	// Locate the native wrap threshold via binary search so the test does not
	// depend on host font metrics.
	refW := ui.NewSignal[float32](300)
	refH := testkit.New(t, func() {
		ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(refW.Get()) })).Children(func() {
			ui.Text(body).Label("ref").PreserveSpaces().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.FontSize(16),
				s.FontWeight(s.Regular),
				s.LineHeight(1.5),
			)
		})
	}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true))
	refH.Frame()

	lo, hi := float32(80), float32(300)
	for range 24 {
		mid := (lo + hi) / 2
		refW.Set(mid)
		refH.Frame()
		if refH.MustFind("ref").H > lineH*1.5 {
			lo = mid
		} else {
			hi = mid
		}
	}
	narrow := lo - 0.1
	wide := hi + 0.1
	if wide-narrow >= 0.5 {
		t.Fatalf("threshold bracket too wide: narrow=%.4f wide=%.4f", narrow, wide)
	}

	open := ui.NewSignal(false)
	colW := ui.NewSignal[float32](240)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(colW.Get()) })).Children(func() {
			expandabletext.Text(open, body, expandabletext.Options{
				Lines:      1,
				FontSize:   16,
				LineHeight: 1.5,
				MoreLabel:  prop.Str("Read more"),
				LessLabel:  prop.Str("Show less"),
			})
			ui.Box().Label("After").Style(s.Size(10, 10))
		})
	}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true))
	h.Frame()
	h.Frame()

	step := func(w float32, wantToggle bool) {
		t.Helper()
		colW.Set(w)
		h.Frame()
		h.Frame()
		_, hasToggle := h.AccessByRole(ui.RoleButton, "Read more")
		if hasToggle != wantToggle {
			t.Fatalf("width=%.4f: toggle=%v, want %v (after.Y=%.2f)", w, hasToggle, wantToggle, h.MustFind("After").Y)
		}
		if !wantToggle {
			if y := h.MustFind("After").Y; math.Abs(float64(y-lineH)) > 1 {
				t.Fatalf("width=%.4f: sibling Y=%.2f, want %.2f", w, y, lineH)
			}
		} else {
			btn := h.MustAccessByRole(ui.RoleButton, "Read more").Bounds
			if math.Abs(float64(btn.Y-(lineH+4))) > 1.5 {
				t.Fatalf("width=%.4f: toggle Y=%.2f, want ~%.2f", w, btn.Y, lineH+4)
			}
		}
	}

	step(240, false)
	step(wide, false)
	step(narrow, true)
	step(100, true)
	step(narrow, true)
	step(wide, false)
}

func TestPermanentOpenSkipsMeasurementAndFadeBackground(t *testing.T) {
	val := ui.NewSignal("line1\nline2")
	colW := ui.NewSignal[float32](300)
	reads := 0
	fadeReads := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(colW.Get()) })).Children(func() {
			expandabletext.Text(nil, func() string {
				reads++
				return val.Get()
			}, expandabletext.Options{
				Lines: 1,
				FadeBackground: func() s.Color {
					fadeReads++
					return s.RGB(255, 255, 255)
				},
			})
		})
	}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true))
	h.Frame()
	if fadeReads != 0 {
		t.Fatalf("permanent-open initial mount called FadeBackground %d times, want 0", fadeReads)
	}

	reads, fadeReads = 0, 0
	for range 10 {
		val.Set(val.Peek() + "a")
		h.Frame()
	}
	if reads != 10 {
		t.Fatalf("permanent-open 10 appends read value %d times, want 10 (native text only)", reads)
	}
	if fadeReads != 0 {
		t.Fatalf("permanent-open appends called FadeBackground %d times, want 0", fadeReads)
	}

	reads, fadeReads = 0, 0
	for i := range 10 {
		colW.Set(300 + float32((i+1)*10))
		h.Frame()
	}
	if reads != 0 {
		t.Fatalf("permanent-open 10 width resizes read value %d times, want 0", reads)
	}
	if fadeReads != 0 {
		t.Fatalf("permanent-open resizes called FadeBackground %d times, want 0", fadeReads)
	}
}

func TestFadeBackgroundNotPolledDuringAnimation(t *testing.T) {
	open := ui.NewSignal(false)
	bgSig := ui.NewSignal(s.RGB(255, 255, 255))
	fadeReads := 0
	body := strings.Repeat("abc\n", 20)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			expandabletext.Text(open, body, expandabletext.Options{
				Lines:    2,
				Duration: time.Second,
				Ease:     ui.Linear,
				FadeBackground: func() s.Color {
					fadeReads++
					return bgSig.Get()
				},
			})
		})
	}, testkit.WithSize(400, 800))
	h.Frame()

	fadeReads = 0
	open.Set(true)
	for range 70 {
		h.Frame()
	}
	if fadeReads != 0 {
		t.Fatalf("FadeBackground called %d times during 70-frame animation with constant color, want 0", fadeReads)
	}

	// Dynamic FadeBackground signal change during animation must still be observed.
	open.Set(false)
	h.Frame()
	h.Advance(100 * time.Millisecond)
	fadeReads = 0
	bgSig.Set(s.Color{})
	h.Frame()
	if fadeReads == 0 {
		t.Fatal("dynamic FadeBackground signal change was not observed during animation")
	}
}

func TestParentMonospaceFontZeroLetterSpacingClampsAtThreshold(t *testing.T) {
	const body = "hello world hello world"
	const lineH = float32(24)

	// Measure the native wrap threshold of the actual body inside a parent with
	// an explicit monospace font and zero letter spacing (using the default
	// theme whose UIFont is empty).
	colW := ui.NewSignal[float32](360)
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(
			s.Font("monospace"),
			s.Dynamic(func() s.Attr { return s.Width(colW.Get()) }),
		).Children(func() {
			expandabletext.Text(open, body, expandabletext.Options{
				Lines:      1,
				FontSize:   16,
				LineHeight: 1.5,
				MoreLabel:  prop.Str("Read more"),
				LessLabel:  prop.Str("Show less"),
			})
			ui.Box().Label("After").Style(s.Size(10, 10))
		})
	}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true))
	h.Frame()

	// Binary search the exact wrap threshold of the rendered body text.
	lo, hi := float32(80), float32(360)
	for range 22 {
		mid := (lo + hi) / 2
		colW.Set(mid)
		h.Frame()
		h.Frame()
		if h.MustFind(body).H > lineH*1.5 {
			lo = mid
		} else {
			hi = mid
		}
	}

	// Just below the rendered body's wrap threshold: body is 2 lines, so the
	// folded preview MUST clamp to 1 line and show the disclosure toggle.
	narrow := lo - 0.5
	colW.Set(narrow)
	h.Frame()
	h.Frame()
	if bodyH := h.MustFind(body).H; bodyH < lineH*1.8 {
		t.Fatalf("narrow width %.2f: rendered body height = %.2f, expected 2 wrapped lines", narrow, bodyH)
	}
	btn, ok := h.AccessByRole(ui.RoleButton, "Read more")
	if !ok {
		t.Fatalf("narrow width %.2f under parent monospace font: missing disclosure toggle (after.Y=%.2f)", narrow, h.MustFind("After").Y)
	}
	if math.Abs(float64(btn.Bounds.Y-(lineH+4))) > 1.5 {
		t.Fatalf("narrow width %.2f: toggle Y = %.2f, want ~%.2f", narrow, btn.Bounds.Y, lineH+4)
	}

	// Just above the rendered body's wrap threshold: body fits on 1 line, so
	// no disclosure toggle may remain.
	wide := hi + 0.5
	colW.Set(wide)
	h.Frame()
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "Read more"); ok {
		t.Fatalf("wide width %.2f under parent monospace font: unexpected disclosure toggle", wide)
	}
	if y := h.MustFind("After").Y; math.Abs(float64(y-lineH)) > 1 {
		t.Fatalf("wide width %.2f: sibling Y = %.2f, want %.2f", wide, y, lineH)
	}
}
