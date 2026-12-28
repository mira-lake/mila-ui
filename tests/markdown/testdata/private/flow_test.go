package markdown

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unsafe"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
)

func TestFlowWidthSampleKeepsMovementUntilPublication(t *testing.T) {
	var sample readerWidthSample
	sample.observe(748.75, false)
	sample.observe(780, false)
	sample.observe(749, true)
	if !sample.moving || sample.latest != 749 {
		t.Fatal("returning to the previous width hid movement within one update")
	}
	sample.observe(749.25, false)
	sample.observe(749, true)
	if sample.moving || sample.latest != 749 {
		t.Fatal("subpixel variation prevented the next update from settling")
	}
}

func TestFlowPreservesBlockStructure(t *testing.T) {
	blocks := []string{
		"## A heading", "  A paragraph and [a link](/guide).", "Indented\n--------",
		"    first\n    # code\n    | literal |", "> Quote\n>\n> - a\n>   - nested",
		"  ~~~go\n# inside\n---\n| a | b |\n~~~", "1. One\n   1. One a\n2. Two",
		"| Field | Value |\n| ---- | ---: |\n| key | 42 |", "中文\n换行",
		"***", "- [x] Done\n- [ ] More", "$$\nx^2\n$$", "###### Last",
	}
	// Vary the split point so every block can start a new section.
	for i := range blocks {
		body := strings.Join(blocks, "\n\n") + "\n\n"
		src := strings.Repeat(body, 6) + "~~~go\n# unfinished\n"
		if i%2 != 0 {
			src = strings.ReplaceAll(src, "\n", "\r\n")
		}
		doc := parser.Parse(src)
		flow := splitFlow(doc, &nativemd.Theme{FontSize: 16, BlockSpacing: 0.75})
		if flow == nil {
			t.Fatalf("no sections starting with block %d", i)
		}
		next, offset := 1, 0
		for n, section := range flow.sections {
			if !strings.HasPrefix(src[offset:], section.text) || section.sealed != (n+1 < len(flow.sections)) {
				t.Fatalf("broken source or tail at block %d", next)
			}
			part := parser.Parse(section.text)
			for j := 1; j < part.Len(); j++ {
				if next >= doc.Len() {
					t.Fatalf("extra block in section %d", n)
				}
				a, b := part.Block(j), doc.Block(next)
				if a.Kind != b.Kind || a.Level != b.Level || a.Start+offset != b.Start || a.End+offset != b.End || a.Next-j != b.Next-next || a.Tight != b.Tight {
					t.Fatalf("section %d block %d (%s at %d), want %s at %d", n, next, a.Kind, a.Start+offset, b.Kind, b.Start)
				}
				next++
			}
			offset += len(section.text)
		}
		if next != doc.Len() || offset != len(src) {
			t.Fatal("lost source blocks")
		}
		blocks = append(blocks[1:], blocks[0])
	}
}

func TestFlowAppendedSourceMatchesWholeDocument(t *testing.T) {
	var st State
	var raw strings.Builder
	for i := range 40 {
		fmt.Fprintf(&raw, "### 配置 %d\n\n中文\n换行\n\n|a|b|\n|---|---|\n|%d|", i, i)
		for _, end := range []string{"", "输出|\n\n", "~~~text\n保持\n换行\n", "~~~\n\n"} {
			raw.WriteString(end)
			got := st.renderSource(raw.String())
			var fresh State
			want := fresh.renderSource(raw.String())
			if got != want || st.document(got).Len() != parser.Parse(want).Len() {
				t.Fatalf("diverged after %d bytes", raw.Len())
			}
		}
	}
	if got := st.renderSource("新\n文"); got != "新文" || st.document(got).Len() != 2 {
		t.Fatalf("replacement read old blocks: %q", got)
	}
	st.Reset()
	if st.parsed != nil {
		t.Fatal("retained a document after reset")
	}
}

func TestFlowWindowSetActiveTakesSliceAndReusesKeys(t *testing.T) {
	var f flowWindow
	initial := []int{0, 1, 120, 121, 122, 123, 124, 200}
	f.setActive(initial)
	if unsafe.SliceData(f.active) != unsafe.SliceData(initial) {
		t.Fatal("setActive copied initial slice instead of taking ownership")
	}
	prevKeys := slices.Clone(f.activeKeys)

	next := []int{0, 1, 121, 122, 123, 124, 125, 200}
	f.setActive(next)
	if unsafe.SliceData(f.active) != unsafe.SliceData(next) {
		t.Fatal("setActive copied next slice instead of taking ownership")
	}
	wantKeys := []string{"0", "1", "121", "122", "123", "124", "125", "200"}
	if !slices.Equal(f.activeKeys, wantKeys) {
		t.Fatalf("activeKeys = %v, want %v", f.activeKeys, wantKeys)
	}
	// Overlapping indices >= 100 must reuse existing string headers rather than calling Itoa again.
	overlapPairs := [][2]int{{3, 2}, {4, 3}, {5, 4}, {6, 5}, {7, 7}}
	for _, pair := range overlapPairs {
		oldIdx, newIdx := pair[0], pair[1]
		if unsafe.StringData(f.activeKeys[newIdx]) != unsafe.StringData(prevKeys[oldIdx]) {
			t.Fatalf("overlapping key %q (index %d -> %d) was reallocated instead of reused", f.activeKeys[newIdx], oldIdx, newIdx)
		}
	}

	winA := make([]int, 0, 23)
	winB := make([]int, 0, 23)
	winA = append(winA, 0, 1)
	winB = append(winB, 0, 1)
	for i := 150; i < 170; i++ {
		winA = append(winA, i)
		winB = append(winB, i+1)
	}
	winA = append(winA, 300)
	winB = append(winB, 300)
	f.setActive(winA)
	flip := false
	allocs := testing.AllocsPerRun(50, func() {
		flip = !flip
		if flip {
			f.setActive(winB)
		} else {
			f.setActive(winA)
		}
	})
	if allocs > 2 {
		t.Fatalf("sliding 20-section window allocated %.1f times per update, want <= 2", allocs)
	}
}

func TestFlowMenuPendingSurvivesBottomClamp(t *testing.T) {
	for _, tc := range []struct {
		name      string
		newHeight float32
		minDelta  float32
	}{
		{"partial-shrink", 288, 50},
		{"sharp-shrink", 20, 1000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sections := make([]flowSection, 40)
			for i := range sections {
				sections[i] = flowSection{text: fmt.Sprintf("Section %d", i), sealed: true}
			}
			heights := make([]float32, len(sections))
			heights[0], heights[1] = 300, 300
			sizes := &flowSizes{heights: heights, estimate: 300, edge: -1}
			f := &flowWindow{
				sections: sections,
				sizes:    sizes,
				mounted:  make(map[int]*nativemd.ViewElement),
			}
			f.setActive([]int{0, 1, len(sections) - 1})
			scroll := ui.NewScrollState()
			tt := ui.NewTester(func() {
				ui.ScrollView().TrackScroll(scroll).Style(s.Width(400), s.Height(200)).Children(func() {
					f.el = ui.Column().Style(s.Width(s.Fill)).Placer(f)
				})
			}, 400, 200)
			defer tt.Close()
			tt.Frame()

			// Scroll close to the estimated bottom while still inside reading range.
			scroll.ScrollTo(0, scroll.MaxY()-50)
			tt.Frame()
			beforeY := scroll.Y()
			if beforeY <= 5000 {
				t.Fatalf("expected deep estimated scroll position, got y=%g", beforeY)
			}

			// Open the context menu and shrink unmeasured sections so the
			// outer scroll view clamps Shown().Y to the new bottom (h - shown.H).
			f.menuPending = true
			for i := 2; i < len(heights); i++ {
				heights[i] = tc.newHeight
			}
			f.prefix = f.prefix[:0]
			f.el.Relayout()
			tt.Frame()
			tt.Frame()
			if scroll.Y() >= beforeY-tc.minDelta {
				t.Fatalf("expected bottom clamp to pull scroll up: before=%g after=%g", beforeY, scroll.Y())
			}
			if !f.menuPending {
				t.Fatal("bottom clamp cleared menuPending before Select All")
			}

			// An explicit manual scroll away from the clamped bottom must clear menuPending.
			scroll.ScrollTo(0, 100)
			tt.Frame()
			if f.menuPending {
				t.Fatal("manual scroll did not clear menuPending")
			}
		})
	}
}
