package gallery

import (
	"fmt"
	"strings"
	"testing"
)

func TestExampleCodeCacheKeepsOnlyCurrentSource(t *testing.T) {
	var cache exampleCodeCache
	builds := 0
	build := func() string { builds++; return "source" }
	cache.get("first", build)
	if n := testing.AllocsPerRun(100, func() { cache.get("first", build) }); n != 0 || builds != 1 {
		t.Fatalf("unchanged source regenerated: builds=%d allocs=%g", builds, n)
	}
	cache.get("second", build)
	cache.get("first", build)
	if builds != 3 {
		t.Fatal("cache retained historical configurations")
	}
}

func TestSliderCodeCacheTracksConfiguration(t *testing.T) {
	d := newSliderFamily().Forms[0]
	for index := 1; index < len(sliderIDs); index++ {
		for _, language := range []string{"zh-Hans", "en", "zh-Hans"} {
			for _, disabled := range []bool{false, true, false} {
				d.Disabled.Set(disabled)
				for _, seg := range []string{"0", "24", "0"} {
					d.Segments.Set(seg)
					if got, want := sliderCode(index, &d, language), buildSliderCode(index, &d, language); got != want {
						t.Fatalf("stale slider source: %d %s %v %s", index, language, disabled, seg)
					}
					key := d.code.key
					d.Value.Set(d.Value.Peek() + 1)
					d.Low.Set(d.Low.Peek() + 1)
					d.High.Set(d.High.Peek() + 1)
					if sliderCode(index, &d, language) != d.code.text || key != d.code.key {
						t.Fatal("value-only edit invalidated source")
					}
				}
			}
		}
	}
}

func TestMenuCodeCacheTracksConfiguration(t *testing.T) {
	d := newMenuDemo()
	for index := 1; index < len(menuIDs); index++ {
		for _, locale := range []string{"zh-Hans", "en", "zh-Hans"} {
			check := func() {
				t.Helper()
				if got, want := menuCodeForLocale(locale, index, &d), buildMenuCode(locale, index, &d); got != want {
					t.Fatalf("stale menu source: index=%d locale=%s key=%+v", index, locale, d.code.key)
				}
			}
			check()
			for _, change := range []func(){
				func() { d.Disabled.Set(!d.Disabled.Peek()) }, func() { d.Custom.Set(!d.Custom.Peek()) },
				func() { d.Tall.Set(!d.Tall.Peek()) }, func() { d.ShowHints.Set(!d.ShowHints.Peek()) },
				func() { d.Placement.Set("before") }, func() { d.Placement.Set("above-end") },
				func() { d.TrailingMode.Set("hover") }, func() { d.TrailingMode.Set("off") },
				func() { d.TrailingMode.Set("watermark") },
				func() { d.Disabled.Set(!d.Disabled.Peek()) }, func() { d.Custom.Set(!d.Custom.Peek()) },
				func() { d.Tall.Set(!d.Tall.Peek()) }, func() { d.ShowHints.Set(!d.ShowHints.Peek()) },
			} {
				change()
				check()
			}
			key := d.code.key
			d.BarOpen.Set("file")
			d.Open.Set(!d.Open.Peek())
			d.Checked.Set(!d.Checked.Peek())
			d.Last.Set("new intent")
			d.Current.Set("docs-site")
			check()
			if key != d.code.key {
				t.Fatal("interaction-only state invalidated source")
			}
		}
	}
}

func TestDocumentCodeCollapseHidesBodyAndPreservesFullClipboardCopy(t *testing.T) {
	for _, lines := range []int{1, 7, 8, 9, 64} {
		t.Run(fmt.Sprint(lines), func(t *testing.T) {
			source := strings.Repeat("// original line\n", lines-1) + "// final"
			s := &State{}
			tt := newGalleryTester(t, func() {
				s.documentCode("usage", "Example", source)
			}, 600, 400)
			// Native syntax highlighting splits long code into selectable chunks.
			// Reconstruct their visible text instead of requiring one text node.
			hasWholeSource := func() bool { return strings.Contains(strings.Join(tt.Texts(), "\n"), source) }
			shown := strings.Join(tt.Texts(), "\n")
			if strings.Contains(shown, "// final") || strings.Contains(shown, "// original line") || !tt.HasText("展开") {
				t.Fatal("default collapsed code block leaked source or lost expand button")
			}
			if err := tt.Click("复制"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if tt.Clipboard() != source || !tt.HasText("已复制") {
				t.Fatal("copying while collapsed did not copy full source")
			}
			if err := tt.Click("展开"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !hasWholeSource() || !tt.HasText("收起") {
				t.Fatal("clicking 展开 did not restore full source")
			}
			if err := tt.Click("收起"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			shown = strings.Join(tt.Texts(), "\n")
			if strings.Contains(shown, "// final") || strings.Contains(shown, "// original line") || !tt.HasText("展开") {
				t.Fatal("clicking 收起 did not truly hide the code block")
			}
		})
	}
}
