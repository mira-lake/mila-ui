//go:build mila_enhanced

package motion_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBlurOutUpEnhancedStaggeredPaintOnlyAndCJK(t *testing.T) {
	for _, tc := range []struct {
		name string
		text string
	}{
		{"cjk", "界面动效，克制而有呼吸感"},
		{"mixed", "发布 Mila v0.10 版本"},
		{"english", "Calm motion anchored in clarity"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			replay := 0
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Fill().Background(c.Theme().Background).Padding(24).Children(func() {
					c.Key("stagger")
					motion.BlurOutUp(c, tc.text, motion.BlurOutUpOptions{
						Key:     replay,
						Mode:    motion.BlurOutUpStaggered,
						Stagger: 40 * time.Millisecond,
					}).FontSize(22).FontWeight(600).TextColor(c.Theme().Text)
				})
			}, 440, 100)

			settled := bytes.Clone(tt.Image().Pix)
			replay++
			tt.Frame()
			buildsBefore := builds
			// At 55ms, leading segment has started blooming while trailing segments have not yet reached their stagger start.
			tt.Advance(55 * time.Millisecond)
			early := bytes.Clone(tt.Image().Pix)
			saveInspectPNG(t, tt, "blur-enhanced-"+tc.name+"-early")

			tt.Advance(140 * time.Millisecond)
			mid := bytes.Clone(tt.Image().Pix)
			saveInspectPNG(t, tt, "blur-enhanced-"+tc.name+"-mid")

			tt.Advance(900 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("enhanced staggered BlurOutUp did not settle")
			}
			if builds != buildsBefore {
				t.Fatalf("enhanced staggered BlurOutUp rebuilt view %d times during animation; expected paint-only", builds-buildsBefore)
			}
			if bytes.Equal(early, mid) || bytes.Equal(mid, settled) {
				t.Fatal("enhanced staggered BlurOutUp did not progress visually across early/mid/settled frames")
			}
			if !bytes.Equal(settled, tt.Image().Pix) {
				t.Fatal("settled enhanced BlurOutUp differed from initial rest frame")
			}
		})
	}
}

func TestBlurOutUpEnhancedDefersShapingAndDropsIdleMotion(t *testing.T) {
	// With RevealOnMount=false on a hidden mount, BlurOutUp must not eagerly
	// call ShapeText or allocate per-rune segment buffers proportional to text length.
	measureHiddenMount := func(text string) float64 {
		seq := 0
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Hidden(true).Children(func() {
				c.Key(seq)
				motion.BlurOutUp(c, text, motion.BlurOutUpOptions{
					Mode:          motion.BlurOutUpStaggered,
					RevealOnMount: false,
				})
			})
		}, 320, 80)
		return testing.AllocsPerRun(20, func() {
			seq++
			tt.Frame()
		})
	}
	shortAllocs := measureHiddenMount("Short label")
	longAllocs := measureHiddenMount(strings.Repeat("Deferred shaping avoids eager work on hidden mounts. ", 8))
	if longAllocs > shortAllocs+2 {
		t.Fatalf("hidden RevealOnMount=false mount scaled with text length (short=%.1f, long=%.1f allocs); eager shaping detected", shortAllocs, longAllocs)
	}

	// Settled/idle BlurOutUp matches plain RichText rendering, stays idle with
	// zero pending frames, and lazily shapes once a keyed reveal actually starts.
	const sample = "Deferred staggered reveal settles cleanly"
	plain := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Background(c.Theme().Background).Padding(24).Children(func() {
			ui.RichText(c, ui.Span{Text: sample}).FontSize(20).FontWeight(600).TextColor(c.Theme().Text)
		})
	}, 440, 100)
	plainPix := bytes.Clone(plain.Image().Pix)

	replay := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Background(c.Theme().Background).Padding(24).Children(func() {
			c.Key("lazy")
			motion.BlurOutUp(c, sample, motion.BlurOutUpOptions{
				Key:           replay,
				Mode:          motion.BlurOutUpStaggered,
				RevealOnMount: false,
				Stagger:       35 * time.Millisecond,
			}).FontSize(20).FontWeight(600).TextColor(c.Theme().Text)
		})
	}, 440, 100)

	if tt.FramePending() {
		t.Fatal("idle RevealOnMount=false BlurOutUp scheduled frames")
	}
	if !bytes.Equal(plainPix, tt.Image().Pix) {
		t.Fatal("idle BlurOutUp diverged from plain RichText")
	}

	// Triggering a keyed replay lazily shapes and animates, then returns to idle rest.
	replay++
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("keyed replay after deferred mount did not start reveal")
	}
	tt.Advance(100 * time.Millisecond)
	mid := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(plainPix, mid) {
		t.Fatal("deferred BlurOutUp did not animate mid-reveal")
	}
	tt.Advance(900 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("deferred BlurOutUp did not settle")
	}
	if !bytes.Equal(plainPix, tt.Image().Pix) {
		t.Fatal("settled BlurOutUp diverged from plain RichText")
	}
	// Subsequent idle rebuilds remain settled without scheduling frames.
	tt.Frame()
	if tt.FramePending() || !bytes.Equal(plainPix, tt.Image().Pix) {
		t.Fatal("idle rebuild after settlement re-activated motion or changed pixels")
	}
}
