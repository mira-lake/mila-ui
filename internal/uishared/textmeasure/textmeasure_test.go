package textmeasure

import (
	"fmt"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestKeyAttrMapping(t *testing.T) {
	ui.TakeTurn(t)
	key := Key{
		Text:     "00:42",
		Font:     "monospace",
		Size:     18,
		Weight:   s.Semibold,
		Italic:   true,
		Features: "tnum",
		Tracking: 2.5,
	}
	plain := Key{Text: "00:42", Font: "monospace", Size: 12}

	var styledW, plainW, directW float32
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Box().Style(s.Size(s.Fill)).Draw(func(_ *ui.Painter, _ ui.Rect) {
			styledW = MeasureWidth(key)
			plainW = MeasureWidth(plain)
			directW = c.ShapeText(key.Text, key.Attr(), 0).Width
		})
	}, 240, 80)
	t.Cleanup(tt.Close)
	tt.Frame()

	if styledW <= 0 || directW != styledW {
		t.Fatalf("Key.Attr() shaped width = %v, MeasureWidth = %v", directW, styledW)
	}
	if styledW <= plainW {
		t.Fatalf("larger tracked key width (%v) should exceed smaller plain key width (%v)", styledW, plainW)
	}
}

func TestSingleHitInvalidation(t *testing.T) {
	ui.TakeTurn(t)
	base := Key{
		Text:     "Preview",
		Font:     "sans-serif",
		Size:     14,
		Weight:   s.Medium,
		Italic:   false,
		Features: "tnum",
		Tracking: 0.25,
	}
	mutations := []struct {
		name string
		key  Key
	}{
		{"text", func(k Key) Key { k.Text = "Updated"; return k }(base)},
		{"font", func(k Key) Key { k.Font = "monospace"; return k }(base)},
		{"size", func(k Key) Key { k.Size = 16; return k }(base)},
		{"weight", func(k Key) Key { k.Weight = s.Semibold; return k }(base)},
		{"italic", func(k Key) Key { k.Italic = true; return k }(base)},
		{"features", func(k Key) Key { k.Features = ""; return k }(base)},
		{"tracking", func(k Key) Key { k.Tracking = 1.0; return k }(base)},
	}

	var single Single
	var run func(*ui.Context)
	var box ui.Element
	tt := ui.NewTester(func() {
		c := ui.Current()
		box = ui.Box().Style(s.Size(s.Fill)).Draw(func(_ *ui.Painter, _ ui.Rect) {
			if run != nil {
				run(c)
			}
		})
	}, 240, 80)
	t.Cleanup(tt.Close)

	calls := 0
	counter := func(c *ui.Context, key Key) float32 {
		calls++
		return measureContext(c, key)
	}
	render := func(fn func(*ui.Context)) {
		run = fn
		box.Repaint()
		tt.Frame()
	}

	var firstW, repeatW float32
	render(func(c *ui.Context) {
		firstW = single.measure(c, base, counter)
		repeatW = single.measure(c, base, counter)
	})
	if calls != 1 {
		t.Fatalf("expected 1 measurement on initial+hit, got %d", calls)
	}
	if firstW <= 0 || firstW != repeatW {
		t.Fatalf("single cache returned inconsistent widths: first=%v repeat=%v", firstW, repeatW)
	}

	for _, tc := range mutations {
		t.Run(tc.name, func(t *testing.T) {
			render(func(c *ui.Context) {
				single.measure(c, base, counter)
			})
			before := calls
			render(func(c *ui.Context) {
				single.measure(c, tc.key, counter)
				single.measure(c, tc.key, counter)
			})
			if calls != before+1 {
				t.Fatalf("changing %s caused %d misses, want 1", tc.name, calls-before)
			}
		})
	}

	// Locale and zoom changes must invalidate Single.
	render(func(c *ui.Context) {
		single.measure(c, base, counter)
	})
	beforeLocale := calls
	tt.SetLocale("zh-Hans")
	render(func(c *ui.Context) {
		single.measure(c, base, counter)
	})
	if calls != beforeLocale+1 {
		t.Fatalf("locale change caused %d misses, want 1", calls-beforeLocale)
	}
	beforeZoom := calls
	tt.SetZoom(1.5)
	render(func(c *ui.Context) {
		single.measure(c, base, counter)
	})
	if calls != beforeZoom+1 {
		t.Fatalf("zoom change caused %d misses, want 1", calls-beforeZoom)
	}

	// Nil safety.
	var nilSingle *Single
	if w := nilSingle.MeasureIn(nil, base); w != 0 {
		t.Fatalf("nil Single with nil Context = %v, want 0", w)
	}
	if w := single.MeasureIn(nil, base); w != 0 {
		t.Fatalf("Single with nil Context = %v, want 0", w)
	}
	render(func(c *ui.Context) {
		if w := nilSingle.MeasureIn(c, base); w <= 0 {
			t.Fatalf("nil Single with valid Context = %v, want > 0", w)
		}
	})
}

func TestTableBoundedCapInvalidationAndClear(t *testing.T) {
	ui.TakeTurn(t)
	var table Table
	table.Cap = 4
	var run func(*ui.Context)
	var box ui.Element
	tt := ui.NewTester(func() {
		c := ui.Current()
		box = ui.Box().Style(s.Size(s.Fill)).Draw(func(_ *ui.Painter, _ ui.Rect) {
			if run != nil {
				run(c)
			}
		})
	}, 240, 80)
	t.Cleanup(tt.Close)

	calls := 0
	counter := func(c *ui.Context, key Key) float32 {
		calls++
		return measureContext(c, key)
	}
	render := func(fn func(*ui.Context)) {
		run = fn
		box.Repaint()
		tt.Frame()
	}

	// Fill up to Cap=4 and verify hits do not re-measure.
	fill4 := func(c *ui.Context) {
		for i := range 4 {
			k := Key{Text: fmt.Sprintf("item-%d", i), Size: 14}
			w1 := table.measure(c, k, counter)
			w2 := table.measure(c, k, counter)
			if w1 <= 0 || w1 != w2 {
				t.Fatalf("item %d width mismatch: %v vs %v", i, w1, w2)
			}
		}
	}
	render(fill4)
	if calls != 4 || len(table.entries) != 4 {
		t.Fatalf("after 4 unique keys: calls=%d len=%d, want 4/4", calls, len(table.entries))
	}

	// Querying cached keys again stays at 4 calls and 4 entries.
	render(fill4)
	if calls != 4 || len(table.entries) != 4 {
		t.Fatalf("after repeat frame: calls=%d len=%d, want 4/4", calls, len(table.entries))
	}

	// The fifth key starts a generation and retains the four earlier widths.
	render(func(c *ui.Context) {
		table.measure(c, Key{Text: "item-overflow", Size: 14}, counter)
	})
	if calls != 5 || len(table.entries) != 1 || len(table.previous) != 4 {
		t.Fatalf("after overflow: calls=%d current=%d previous=%d, want 5/1/4", calls, len(table.entries), len(table.previous))
	}

	// Changing any single Key field misses cleanly without colliding.
	kBase := Key{Text: "alpha", Font: "sans-serif", Size: 13, Weight: s.Regular, Italic: false, Features: "", Tracking: 0}
	kItalic := kBase
	kItalic.Italic = true
	kTracked := kBase
	kTracked.Tracking = 1.5
	render(func(c *ui.Context) {
		table.measure(c, kBase, counter)
		table.measure(c, kItalic, counter)
		table.measure(c, kTracked, counter)
	})
	if len(table.entries) != 4 {
		t.Fatalf("distinct style keys len=%d, want 4", len(table.entries))
	}

	// Locale and zoom switches clear stale entries automatically.
	beforeLocale := calls
	run = func(c *ui.Context) {
		table.measure(c, kBase, counter)
	}
	tt.SetLocale("zh-Hans")
	if calls != beforeLocale+1 || len(table.entries) != 1 || len(table.previous) != 0 {
		t.Fatalf("after locale switch: calls=%d (before %d) current=%d previous=%d", calls, beforeLocale, len(table.entries), len(table.previous))
	}

	beforeZoom := calls
	tt.SetZoom(1.25)
	if calls != beforeZoom+1 || len(table.entries) != 1 {
		t.Fatalf("after zoom switch: calls=%d (before %d) len=%d, want +1 and len=1", calls, beforeZoom, len(table.entries))
	}

	// DefaultCap bounds zero-Cap tables.
	var defaultTable Table
	render(func(c *ui.Context) {
		for i := range DefaultCap + 10 {
			defaultTable.measure(c, Key{Text: fmt.Sprintf("k-%d", i), Size: 12}, counter)
			if len(defaultTable.entries) > DefaultCap || len(defaultTable.previous) > DefaultCap {
				t.Fatalf("generation exceeded DefaultCap: current=%d previous=%d", len(defaultTable.entries), len(defaultTable.previous))
			}
		}
	})
	if len(defaultTable.entries) != 10 || len(defaultTable.previous) != DefaultCap {
		t.Fatalf("after overflow: current=%d previous=%d, want 10/%d", len(defaultTable.entries), len(defaultTable.previous), DefaultCap)
	}

	// Clear resets Len to 0 and forces re-measurement.
	beforeClear := calls
	defaultTable.Clear()
	if len(defaultTable.entries) != 0 || len(defaultTable.previous) != 0 {
		t.Fatalf("after Clear: current=%d previous=%d", len(defaultTable.entries), len(defaultTable.previous))
	}
	render(func(c *ui.Context) {
		defaultTable.measure(c, Key{Text: "k-0", Size: 12}, counter)
	})
	if calls != beforeClear+1 || len(defaultTable.entries) != 1 {
		t.Fatalf("after Clear + Measure: calls=%d (before %d) len=%d", calls, beforeClear, len(defaultTable.entries))
	}

	// Nil safety.
	var nilTable *Table
	nilTable.Clear()
	if w := nilTable.MeasureIn(nil, kBase); w != 0 {
		t.Fatalf("nil Table with nil Context = %v, want 0", w)
	}
	if w := table.MeasureIn(nil, kBase); w != 0 {
		t.Fatalf("Table with nil Context = %v, want 0", w)
	}
	render(func(c *ui.Context) {
		if w := nilTable.MeasureIn(c, kBase); w <= 0 {
			t.Fatalf("nil Table with valid Context = %v, want > 0", w)
		}
	})
}

func TestSteadyStateZeroAllocs(t *testing.T) {
	ui.TakeTurn(t)
	key := Key{
		Text:     "steady-state.go",
		Font:     "sans-serif",
		Size:     13,
		Weight:   s.Semibold,
		Italic:   true,
		Features: "tnum",
	}
	var single Single
	var table Table
	var singleAllocs, tableAllocs float64
	var wantW float32

	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Box().Style(s.Size(s.Fill)).Draw(func(_ *ui.Painter, _ ui.Rect) {
			if wantW != 0 {
				return
			}
			wantW = c.ShapeText(key.Text, key.Attr(), 0).Width
			if got := single.MeasureIn(c, key); got != wantW {
				t.Errorf("Single.MeasureIn = %v, want %v", got, wantW)
			}
			if got := table.MeasureIn(c, key); got != wantW {
				t.Errorf("Table.MeasureIn = %v, want %v", got, wantW)
			}
			singleAllocs = testing.AllocsPerRun(50, func() {
				_ = single.MeasureIn(c, key)
			})
			tableAllocs = testing.AllocsPerRun(50, func() {
				_ = table.MeasureIn(c, key)
			})
		})
	}, 240, 80)
	t.Cleanup(tt.Close)
	tt.Frame()

	if wantW <= 0 {
		t.Fatalf("expected positive measured width, got %v", wantW)
	}
	if singleAllocs != 0 {
		t.Fatalf("Single.MeasureIn steady-state allocated %v times, want 0", singleAllocs)
	}
	if tableAllocs != 0 {
		t.Fatalf("Table.MeasureIn steady-state allocated %v times, want 0", tableAllocs)
	}
}

func TestInheritedThemeFontSizeInvalidation(t *testing.T) {
	ui.TakeTurn(t)
	var single Single
	var table Table
	inheritedKey := Key{Text: "Inherited metrics"}

	smallTheme := ui.LightTheme()
	smallTheme.FontSize = 11
	largeTheme := ui.LightTheme()
	largeTheme.FontSize = 24
	themeSig := ui.NewSignal(smallTheme)

	var gotSingle, gotTable, direct float32
	var box ui.Element
	tt := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(smallTheme)
		ui.Watch(themeSig.Get, func(next, _ *ui.Theme) {
			c.SetTheme(next)
		})
		box = ui.Box().Style(s.Size(s.Fill)).Draw(func(_ *ui.Painter, _ ui.Rect) {
			direct = c.ShapeText(inheritedKey.Text, inheritedKey.Attr(), 0).Width
			gotSingle = single.MeasureIn(c, inheritedKey)
			gotTable = table.MeasureIn(c, inheritedKey)
		})
	}, 320, 80)
	t.Cleanup(tt.Close)
	tt.Frame()

	smallW := direct
	if gotSingle != smallW || gotTable != smallW || smallW <= 0 {
		t.Fatalf("small theme widths = (single=%v table=%v direct=%v)", gotSingle, gotTable, smallW)
	}

	themeSig.Set(largeTheme)
	box.Repaint()
	tt.Frame()
	if direct <= smallW {
		t.Fatalf("expected larger theme font size to measure wider: small=%v large=%v", smallW, direct)
	}
	if gotSingle != direct || gotTable != direct {
		t.Fatalf("inherited theme font size change reused stale width: single=%v table=%v want=%v", gotSingle, gotTable, direct)
	}
}

func TestNaNInputsBypassCacheWithoutPollutingValidEntries(t *testing.T) {
	ui.TakeTurn(t)
	var single Single
	var table Table
	table.Cap = 4

	validKey := Key{Text: "valid-entry", Size: 14}
	nanSize := Key{Text: "nan-size", Size: float32(math.NaN())}
	nanTrack := Key{Text: "nan-track", Size: 14, Tracking: float32(math.NaN())}

	calls := 0
	counter := func(c *ui.Context, key Key) float32 {
		calls++
		return measureContext(c, key)
	}

	var run func(*ui.Context)
	var box ui.Element
	tt := ui.NewTester(func() {
		c := ui.Current()
		box = ui.Box().Style(s.Size(s.Fill)).Draw(func(_ *ui.Painter, _ ui.Rect) {
			if run != nil {
				run(c)
			}
		})
	}, 240, 80)
	t.Cleanup(tt.Close)
	render := func(fn func(*ui.Context)) {
		run = fn
		box.Repaint()
		tt.Frame()
	}

	render(func(c *ui.Context) {
		single.measure(c, validKey, counter)
		table.measure(c, validKey, counter)
	})
	if calls != 2 || len(table.entries) != 1 {
		t.Fatalf("warmed state = (calls=%d len=%d), want (2, 1)", calls, len(table.entries))
	}

	// Repeated NaN Size and Tracking calls bypass the cache without evicting validKey or growing Table.
	render(func(c *ui.Context) {
		for range 6 {
			single.measure(c, nanSize, counter)
			single.measure(c, nanTrack, counter)
			table.measure(c, nanSize, counter)
			table.measure(c, nanTrack, counter)
		}
	})
	if len(table.entries) != 1 {
		t.Fatalf("NaN keys altered len(table.entries) = %d, want 1", len(table.entries))
	}

	callsBeforeValid := calls
	render(func(c *ui.Context) {
		single.measure(c, validKey, counter)
		table.measure(c, validKey, counter)
	})
	if calls != callsBeforeValid {
		t.Fatalf("validKey was evicted by NaN measurements: extra calls=%d", calls-callsBeforeValid)
	}
}

func TestTableCapShrinkClearsBeforeHit(t *testing.T) {
	ui.TakeTurn(t)
	var table Table
	table.Cap = 4
	calls := 0
	counter := func(c *ui.Context, key Key) float32 {
		calls++
		return measureContext(c, key)
	}
	var run func(*ui.Context)
	var box ui.Element
	tt := ui.NewTester(func() {
		c := ui.Current()
		box = ui.Box().Style(s.Size(s.Fill)).Draw(func(_ *ui.Painter, _ ui.Rect) {
			if run != nil {
				run(c)
			}
		})
	}, 240, 80)
	t.Cleanup(tt.Close)
	render := func(fn func(*ui.Context)) {
		run = fn
		box.Repaint()
		tt.Frame()
	}

	render(func(c *ui.Context) {
		for i := range 4 {
			table.measure(c, Key{Text: fmt.Sprintf("k-%d", i), Size: 14}, counter)
		}
	})
	if len(table.entries) != 4 {
		t.Fatalf("initial len = %d, want 4", len(table.entries))
	}

	// Equal to Cap still hits cleanly.
	callsAtCap := calls
	hitK0 := func(c *ui.Context) {
		table.measure(c, Key{Text: "k-0", Size: 14}, counter)
	}
	render(hitK0)
	if calls != callsAtCap || len(table.entries) != 4 {
		t.Fatalf("hit at len==Cap unexpectedly missed: calls=%d (was %d) len=%d", calls, callsAtCap, len(table.entries))
	}

	// Shrinking Cap below current Len clears before hitting an existing key.
	table.Cap = 1
	render(hitK0)
	if calls != callsAtCap+1 || len(table.entries) != 1 {
		t.Fatalf("after Cap shrink to 1: calls=%d (was %d) len=%d, want +1 and len=1", calls, callsAtCap, len(table.entries))
	}
}

func TestSubtreeThemedFontSizeMatchesShapeText(t *testing.T) {
	ui.TakeTurn(t)
	rootTheme := *ui.LightTheme()
	rootTheme.FontSize = 14
	bigTheme := *ui.LightTheme()
	bigTheme.FontSize = 24

	const sample = "Hello Subtree World"
	var (
		rootMountW, bigMountW     float32
		bigBindingW               float32
		rawShapeInSubtreeW        float32
		explicit14W, explicit24W  float32
		singleMountW, tableMountW float32
		singleBig                 Single
		table                     Table
	)

	tt := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(&rootTheme)
		ui.Untrack(func() struct{} {
			rootMountW = MeasureWidth(Key{Text: sample})
			explicit14W = c.ShapeText(sample, Key{Text: sample, Font: rootTheme.Font, Size: 14}.Attr(), 0).Width
			explicit24W = c.ShapeText(sample, Key{Text: sample, Font: bigTheme.Font, Size: 24}.Attr(), 0).Width
			return struct{}{}
		})
		ui.Themed(&bigTheme).Children(func() {
			ui.Untrack(func() struct{} {
				rawShapeInSubtreeW = c.ShapeText(sample, Key{Text: sample}.Attr(), 0).Width
				bigMountW = MeasureWidth(Key{Text: sample})
				singleMountW = singleBig.MeasureIn(c, Key{Text: sample})
				tableMountW = table.Measure(Key{Text: sample})
				return struct{}{}
			})
			ui.Box().Style(s.Width(func() s.Length {
				bigBindingW = singleBig.MeasureIn(c, Key{Text: sample})
				return s.Length(bigBindingW)
			}), s.Height(20))
		})
	}, 240, 120)
	t.Cleanup(tt.Close)
	tt.Frame()

	if len(tt.Untracked()) != 0 {
		t.Fatalf("unexpected untracked reads: %v", tt.Untracked())
	}
	if rootMountW != explicit14W {
		t.Fatalf("14-DIP root width = %v, want explicit 14-DIP %v", rootMountW, explicit14W)
	}
	// Raw ShapeText without explicit size falls back to root 14 DIP; textmeasure
	// must resolve the 24-DIP Themed subtree font/size into both cache key and ShapeText.
	if rawShapeInSubtreeW != explicit14W {
		t.Fatalf("raw ShapeText fallback width = %v, expected root 14-DIP %v", rawShapeInSubtreeW, explicit14W)
	}
	if bigMountW != explicit24W || singleMountW != explicit24W || tableMountW != explicit24W || bigBindingW != explicit24W {
		t.Fatalf("24-DIP Themed subtree widths mount=%v single=%v table=%v binding=%v, want explicit 24-DIP %v (14-DIP=%v)",
			bigMountW, singleMountW, tableMountW, bigBindingW, explicit24W, explicit14W)
	}
	if bigMountW <= rootMountW {
		t.Fatalf("24-DIP subtree width (%v) must exceed 14-DIP root width (%v)", bigMountW, rootMountW)
	}
}

func labelKeys(n int) []Key {
	keys := make([]Key, n)
	for i := range keys {
		keys[i] = Key{Text: fmt.Sprintf("label-%d", i), Size: 14}
	}
	return keys
}

func BenchmarkTableSequential(b *testing.B) {
	for _, n := range []int{DefaultCap, DefaultCap + 1} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			keys := labelKeys(n)
			var c *ui.Context
			tt := ui.NewTester(func() { c = ui.Current() }, 240, 80)
			defer tt.Close()
			var table Table
			// Warm both maps when the scan crosses a generation boundary.
			for range 2 {
				for _, key := range keys {
					table.MeasureIn(c, key)
				}
			}
			b.ReportAllocs()
			for b.Loop() {
				for _, key := range keys {
					table.MeasureIn(c, key)
				}
			}
		})
	}
}

func TestTableSequentialScans(t *testing.T) {
	ui.TakeTurn(t)
	var c *ui.Context
	tt := ui.NewTester(func() { c = ui.Current() }, 240, 80)
	defer tt.Close()
	for _, n := range []int{DefaultCap, DefaultCap + 1} {
		keys := labelKeys(n)
		var table Table
		calls := 0
		measure := func(_ *ui.Context, _ Key) float32 {
			calls++
			return 1
		}
		scan := func() {
			for _, key := range keys {
				table.measure(c, key, measure)
			}
		}
		for round, want := range []int{n, 0, 0} {
			calls = 0
			scan()
			if calls != want {
				t.Errorf("%d labels, round %d: measured %d, want %d", n, round+1, calls, want)
			}
		}
		if allocs := testing.AllocsPerRun(50, scan); allocs != 0 {
			t.Errorf("%d labels: warm scan allocated %v times", n, allocs)
		}
	}
}

func TestTablePromotesBeforeRotation(t *testing.T) {
	ui.TakeTurn(t)
	var c *ui.Context
	tt := ui.NewTester(func() { c = ui.Current() }, 240, 80)
	defer tt.Close()
	table := Table{Cap: 2}
	calls := 0
	read := func(text string) float32 {
		return table.measure(c, Key{Text: text}, func(*ui.Context, Key) float32 {
			calls++
			return float32(calls)
		})
	}
	read("a")
	read("b")
	read("c")
	read("d")
	if got := read("a"); got != 1 {
		t.Errorf("width from previous generation = %v, want 1", got)
	}
	if got := read("b"); got != 5 {
		t.Errorf("unpromoted width = %v, want fresh measurement 5", got)
	}
	if got := read("a"); got != 1 {
		t.Errorf("promoted width = %v, want 1", got)
	}

	// Only the previous generation exceeds the new limit.
	read("c")
	table.Cap = 1
	if got := read("c"); got != 6 || len(table.previous) != 0 {
		t.Errorf("after shrink: width=%v previous=%d, want 6/0", got, len(table.previous))
	}
}

func TestNonFiniteTypographyWidth(t *testing.T) {
	ui.TakeTurn(t)
	var table Table
	var single Single
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Box().Style(s.Size(s.Fill)).Draw(func(_ *ui.Painter, _ ui.Rect) {
			want := MeasureWidth(Key{Text: "abc"})
			for _, v := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
				for _, k := range []Key{{Text: "abc", Size: v}, {Text: "abc", Tracking: v}} {
					for _, w := range []float32{MeasureWidth(k), single.MeasureIn(c, k), table.MeasureIn(c, k)} {
						if w != want || !(w > 0 && w <= math.MaxFloat32) {
							t.Errorf("key=%+v width=%v", k, w)
						}
					}
				}
			}
		})
	}, 240, 80)
	t.Cleanup(tt.Close)
	tt.Frame()
}
