package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"strings"
	"testing"
)

func TestExampleCodeCacheKeepsOnlyCurrentSource(t *testing.T) {
	var cache exampleCodeCache[string]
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
	for index := range sliderIDs {
		for _, language := range []string{"zh-Hans", "en", "zh-Hans"} {
			for _, disabled := range []bool{false, true, false} {
				d.Disabled = disabled
				for _, seg := range []string{"0", "24", "0"} {
					d.Segments = seg
					if got, want := sliderCode(index, &d, language), buildSliderCode(index, &d, language); got != want {
						t.Fatalf("stale slider source: %d %s %v %s", index, language, disabled, seg)
					}
					key := d.code.key
					d.Value++
					d.Low++
					d.High++
					if sliderCode(index, &d, language) != d.code.text || key != d.code.key {
						t.Fatal("value-only edit invalidated source")
					}
				}
			}
		}
	}
}

func TestMenuCodeCacheTracksConfiguration(t *testing.T) {
	d := newMenuFamily().Forms[0]
	index := 0
	check := func(c *ui.Context) {
		if got, want := menuCode(c, index, &d), buildMenuCode(c.Locale(), index, &d); got != want {
			t.Fatalf("stale menu source: index=%d locale=%s", index, c.Locale())
		}
	}
	tt := ui.NewTester(check, 400, 300)
	for index = range menuIDs {
		for _, locale := range []string{"zh-Hans", "en", "zh-Hans"} {
			tt.SetLocale(locale)
			// Every configuration field changes independently; returning to a prior
			// setting must regenerate it rather than retaining a history of outputs.
			for _, change := range []func(){
				func() { d.Disabled = !d.Disabled }, func() { d.Custom = !d.Custom },
				func() { d.Tall = !d.Tall }, func() { d.ShowHints = !d.ShowHints },
				func() { d.Placement = "before" }, func() { d.Placement = "above-end" },
				func() { d.Disabled = !d.Disabled }, func() { d.Custom = !d.Custom },
				func() { d.Tall = !d.Tall }, func() { d.ShowHints = !d.ShowHints },
			} {
				change()
				tt.Frame()
			}
			key := d.code.key
			d.BarOpen = "file"
			d.Open = !d.Open
			d.Checked = !d.Checked
			d.Last = "new intent"
			tt.Frame()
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
			var clipped string
			tt := ui.NewTester(func(c *ui.Context) {
				s.documentCode(c, "usage", "Example", source)
				clipped = c.Services().ReadClipboard()
			}, 600, 400)
			// Native syntax highlighting splits long code into selectable chunks.
			// Reconstruct their visible text instead of requiring one text node.
			hasWholeSource := func() bool { return strings.Contains(strings.Join(tt.Texts(), "\n"), source) }
			shown := strings.Join(tt.Texts(), "\n")
			if strings.Contains(shown, "// final") || strings.Contains(shown, "// original line") || !tt.HasText("展开代码") {
				t.Fatal("default collapsed code block leaked source or lost expand button")
			}
			if err := tt.Click("复制代码"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if clipped != source || !tt.HasText("已复制") {
				t.Fatal("copying while collapsed did not copy full source")
			}
			if err := tt.Click("展开代码"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !hasWholeSource() || !tt.HasText("收起代码") {
				t.Fatal("clicking 展开代码 did not restore full source")
			}
			if err := tt.Click("收起代码"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			shown = strings.Join(tt.Texts(), "\n")
			if strings.Contains(shown, "// final") || strings.Contains(shown, "// original line") || !tt.HasText("展开代码") {
				t.Fatal("clicking 收起代码 did not truly hide the code block")
			}
		})
	}
}
