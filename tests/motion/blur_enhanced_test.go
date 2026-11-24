//go:build mila_enhanced

package motion_test

import (
	"bytes"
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
