package gallery

import (
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRestingChipSurfaces(t *testing.T) {
	// Some controls expose the label or inner action to accessibility. Sample
	// the leading padding and edge of the enclosing chip, clear of the glyph.
	for _, tc := range []struct {
		code, name string
		inset      float32
	}{
		{"TagInput-01", "Remove release", 0},
		{"Select-06", "Claude", 9},
		{"Tag-06", "MyGo", 9},
		{"HoverCard-01", "internal/http/router.go", 0},
		{"Composer-03", "Inspect image latency-overview.png", 5},
	} {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			t.Run(tc.code+"/"+string(mode), func(t *testing.T) {
				st := New()
				t.Cleanup(st.Close)
				st.ComponentsOnly = true
				st.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
				st.RestoreBrowserLocation("#components/" + tc.code)
				tt := newGalleryTester(t, st.View, 1280, 900, reducedMotionTesterOptions)
				tt.SetLocale("en")
				tt.SetScale(2)
				tt.Advance(time.Second)
				node, ok := tt.AccessNamed(tc.name)
				if !ok {
					t.Fatalf("missing %q", tc.name)
				}
				r := node.Bounds
				x, y := galleryPixel(2*(r.X-tc.inset)), galleryPixel(2*r.Center().Y)
				tok := theme.TokensFor(st.Appearance.Theme)
				img := tt.Image()
				bg, edge := img.RGBAAt(x+6, y), img.RGBAAt(x, y)
				if !composerPixelNear(bg, tok.Surface.Raised) || !composerPixelNear(edge, theme.Composite(tok.Border.Subtle, tok.Surface.Raised)) {
					t.Errorf("chip at %v has face %v and edge %v, want %v and %v", r, bg, edge, tok.Surface.Raised, tok.Border.Subtle)
				}
				tt.MoveTo(r.Center())
				tt.Frame()
				if after, ok := tt.AccessNamed(tc.name); !ok || after.Bounds != r || after.ID != node.ID {
					t.Errorf("hover moved or replaced chip %q", tc.name)
				}
			})
		}
	}
}

func TestHighContrastReferenceChipHover(t *testing.T) {
	st := New()
	t.Cleanup(st.Close)
	st.ComponentsOnly = true
	st.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}))
	st.RestoreBrowserLocation("#components/HoverCard-01")
	tt := newGalleryTester(t, st.View, 1280, 900, reducedMotionTesterOptions)
	tt.Frame()
	node, ok := tt.AccessNamed("internal/http/router.go")
	if !ok {
		t.Fatal("missing reference")
	}
	tt.MoveTo(node.Bounds.Center())
	edge := tt.Image().RGBAAt(int(node.Bounds.X), int(node.Bounds.Center().Y))
	if !composerPixelNear(edge, st.Appearance.Tokens().Border.Strong) {
		t.Errorf("hover edge %v", edge)
	}
}
