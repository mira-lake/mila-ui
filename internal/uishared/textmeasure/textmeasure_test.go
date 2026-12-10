package textmeasure

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestKeySpanMapping(t *testing.T) {
	key := Key{
		Text:     "00:42",
		Font:     "Inter",
		Size:     14,
		Weight:   600,
		Italic:   true,
		Features: "tnum",
		Tracking: 0.5,
		Lang:     "en",
	}
	got := key.Span()
	want := ui.Span{
		Text:          "00:42",
		Font:          "Inter",
		Size:          14,
		Weight:        600,
		Italic:        true,
		Features:      "tnum",
		LetterSpacing: 0.5,
		Lang:          "en",
	}
	if got != want {
		t.Fatalf("Key.Span() = %+v, want %+v", got, want)
	}
}

func TestSingleHitInvalidationAndReset(t *testing.T) {
	base := Key{
		Text:     "Preview",
		Font:     "sans-serif",
		Size:     14,
		Weight:   500,
		Italic:   false,
		Features: "tnum",
		Tracking: 0.25,
		Lang:     "en",
	}
	mutations := []struct {
		name string
		key  Key
	}{
		{"text", func(k Key) Key { k.Text = "Updated"; return k }(base)},
		{"font", func(k Key) Key { k.Font = "monospace"; return k }(base)},
		{"size", func(k Key) Key { k.Size = 16; return k }(base)},
		{"weight", func(k Key) Key { k.Weight = 600; return k }(base)},
		{"italic", func(k Key) Key { k.Italic = true; return k }(base)},
		{"features", func(k Key) Key { k.Features = ""; return k }(base)},
		{"tracking", func(k Key) Key { k.Tracking = 1.0; return k }(base)},
		{"lang", func(k Key) Key { k.Lang = "zh-Hans"; return k }(base)},
	}

	var single Single
	var run func(*ui.Context)
	tt := ui.NewTester(func(c *ui.Context) {
		if run != nil {
			run(c)
		}
	}, 240, 80)

	calls := 0
	counter := func(c *ui.Context, key Key) float32 {
		calls++
		return measureContext(c, key)
	}

	var firstW, repeatW float32
	run = func(c *ui.Context) {
		firstW = single.measure(c, base, counter)
		repeatW = single.measure(c, base, counter)
	}
	tt.Frame()
	if calls != 1 {
		t.Fatalf("expected 1 measurement on initial+hit, got %d", calls)
	}
	if firstW <= 0 || firstW != repeatW {
		t.Fatalf("single cache returned inconsistent widths: first=%v repeat=%v", firstW, repeatW)
	}

	for _, tc := range mutations {
		t.Run(tc.name, func(t *testing.T) {
			run = func(c *ui.Context) {
				single.measure(c, base, counter)
			}
			tt.Frame()
			before := calls
			run = func(c *ui.Context) {
				single.measure(c, tc.key, counter)
				single.measure(c, tc.key, counter)
			}
			tt.Frame()
			if calls != before+1 {
				t.Fatalf("changing %s caused %d misses, want 1", tc.name, calls-before)
			}
		})
	}

	// Reset must force re-measurement of the exact same key.
	run = func(c *ui.Context) {
		single.measure(c, base, counter)
	}
	tt.Frame()
	beforeReset := calls
	single.Reset()
	tt.Frame()
	if calls != beforeReset+1 {
		t.Fatalf("Reset caused %d misses, want 1", calls-beforeReset)
	}

	// Locale and zoom changes must invalidate Single.
	beforeLocale := calls
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if calls != beforeLocale+1 {
		t.Fatalf("locale change caused %d misses, want 1", calls-beforeLocale)
	}
	beforeZoom := calls
	tt.SetZoom(1.5)
	tt.Frame()
	if calls != beforeZoom+1 {
		t.Fatalf("zoom change caused %d misses, want 1", calls-beforeZoom)
	}

	// Nil safety.
	var nilSingle *Single
	nilSingle.Reset()
	if w := nilSingle.Measure(nil, base); w != 0 {
		t.Fatalf("nil Single with nil Context = %v, want 0", w)
	}
	if w := single.Measure(nil, base); w != 0 {
		t.Fatalf("Single with nil Context = %v, want 0", w)
	}
	run = func(c *ui.Context) {
		if w := nilSingle.Measure(c, base); w <= 0 {
			t.Fatalf("nil Single with valid Context = %v, want > 0", w)
		}
	}
	tt.Frame()
}

func TestTableBoundedCapInvalidationAndClear(t *testing.T) {
	var table Table
	table.Cap = 4
	var run func(*ui.Context)
	tt := ui.NewTester(func(c *ui.Context) {
		if run != nil {
			run(c)
		}
	}, 240, 80)

	calls := 0
	counter := func(c *ui.Context, key Key) float32 {
		calls++
		return measureContext(c, key)
	}

	// Fill up to Cap=4 and verify hits do not re-measure.
	run = func(c *ui.Context) {
		for i := range 4 {
			k := Key{Text: fmt.Sprintf("item-%d", i), Size: 14}
			w1 := table.measure(c, k, counter)
			w2 := table.measure(c, k, counter)
			if w1 <= 0 || w1 != w2 {
				t.Fatalf("item %d width mismatch: %v vs %v", i, w1, w2)
			}
		}
	}
	tt.Frame()
	if calls != 4 || table.Len() != 4 {
		t.Fatalf("after 4 unique keys: calls=%d len=%d, want 4/4", calls, table.Len())
	}

	// Querying cached keys again stays at 4 calls and 4 entries.
	tt.Frame()
	if calls != 4 || table.Len() != 4 {
		t.Fatalf("after repeat frame: calls=%d len=%d, want 4/4", calls, table.Len())
	}

	// Inserting a 5th distinct key clears the table first, bounding Len <= Cap.
	run = func(c *ui.Context) {
		table.measure(c, Key{Text: "item-overflow", Size: 14}, counter)
	}
	tt.Frame()
	if calls != 5 || table.Len() != 1 {
		t.Fatalf("after overflow insert: calls=%d len=%d, want 5/1", calls, table.Len())
	}

	// Changing any single Key field misses cleanly without colliding.
	kBase := Key{Text: "alpha", Font: "sans-serif", Size: 13, Weight: 400, Italic: false, Features: "", Tracking: 0, Lang: "en"}
	kItalic := kBase
	kItalic.Italic = true
	kTracked := kBase
	kTracked.Tracking = 1.5
	run = func(c *ui.Context) {
		table.measure(c, kBase, counter)
		table.measure(c, kItalic, counter)
		table.measure(c, kTracked, counter)
	}
	tt.Frame()
	if table.Len() != 4 {
		t.Fatalf("distinct style keys len=%d, want 4", table.Len())
	}

	// Locale and zoom switches clear stale entries automatically.
	beforeLocale := calls
	run = func(c *ui.Context) {
		table.measure(c, kBase, counter)
	}
	tt.SetLocale("zh-Hans")
	if calls != beforeLocale+1 || table.Len() != 1 {
		t.Fatalf("after locale switch: calls=%d (before %d) len=%d, want +1 and len=1", calls, beforeLocale, table.Len())
	}

	beforeZoom := calls
	tt.SetZoom(1.25)
	if calls != beforeZoom+1 || table.Len() != 1 {
		t.Fatalf("after zoom switch: calls=%d (before %d) len=%d, want +1 and len=1", calls, beforeZoom, table.Len())
	}

	// DefaultCap bounds zero-Cap tables.
	var defaultTable Table
	run = func(c *ui.Context) {
		for i := range DefaultCap + 10 {
			defaultTable.measure(c, Key{Text: fmt.Sprintf("k-%d", i), Size: 12}, counter)
			if defaultTable.Len() > DefaultCap {
				t.Fatalf("default table exceeded DefaultCap (%d > %d)", defaultTable.Len(), DefaultCap)
			}
		}
	}
	tt.Frame()
	if defaultTable.Len() != 10 {
		t.Fatalf("default table len after %d inserts = %d, want 10", DefaultCap+10, defaultTable.Len())
	}

	// Clear resets Len to 0 and forces re-measurement.
	beforeClear := calls
	defaultTable.Clear()
	if defaultTable.Len() != 0 {
		t.Fatalf("Len after Clear = %d, want 0", defaultTable.Len())
	}
	run = func(c *ui.Context) {
		defaultTable.measure(c, Key{Text: "k-0", Size: 12}, counter)
	}
	tt.Frame()
	if calls != beforeClear+1 || defaultTable.Len() != 1 {
		t.Fatalf("after Clear + Measure: calls=%d (before %d) len=%d", calls, beforeClear, defaultTable.Len())
	}

	// Nil safety.
	var nilTable *Table
	nilTable.Clear()
	if nilTable.Len() != 0 {
		t.Fatalf("nil Table.Len() = %d, want 0", nilTable.Len())
	}
	if w := nilTable.Measure(nil, kBase); w != 0 {
		t.Fatalf("nil Table with nil Context = %v, want 0", w)
	}
	if w := table.Measure(nil, kBase); w != 0 {
		t.Fatalf("Table with nil Context = %v, want 0", w)
	}
	run = func(c *ui.Context) {
		if w := nilTable.Measure(c, kBase); w <= 0 {
			t.Fatalf("nil Table with valid Context = %v, want > 0", w)
		}
	}
	tt.Frame()
}

func TestSteadyStateZeroAllocs(t *testing.T) {
	key := Key{
		Text:     "steady-state.go",
		Font:     "sans-serif",
		Size:     13,
		Weight:   600,
		Italic:   true,
		Features: "tnum",
	}
	var single Single
	var table Table
	var singleAllocs, tableAllocs float64
	var wantW float32

	tt := ui.NewTester(func(c *ui.Context) {
		wantW, _ = c.MeasureText(0, key.Span())
		if got := single.Measure(c, key); got != wantW {
			t.Errorf("Single.Measure = %v, want %v", got, wantW)
		}
		if got := table.Measure(c, key); got != wantW {
			t.Errorf("Table.Measure = %v, want %v", got, wantW)
		}
		singleAllocs = testing.AllocsPerRun(50, func() {
			_ = single.Measure(c, key)
		})
		tableAllocs = testing.AllocsPerRun(50, func() {
			_ = table.Measure(c, key)
		})
	}, 240, 80)
	_ = tt

	if wantW <= 0 {
		t.Fatalf("expected positive measured width, got %v", wantW)
	}
	if singleAllocs != 0 {
		t.Fatalf("Single.Measure steady-state allocated %v times, want 0", singleAllocs)
	}
	if tableAllocs != 0 {
		t.Fatalf("Table.Measure steady-state allocated %v times, want 0", tableAllocs)
	}
}

func TestInheritedThemeFontSizeInvalidation(t *testing.T) {
	var single Single
	var table Table
	inheritedKey := Key{Text: "Inherited metrics"}

	smallTheme := ui.LightTheme()
	smallTheme.FontSize = 11
	largeTheme := ui.LightTheme()
	largeTheme.FontSize = 24
	activeTheme := smallTheme

	var gotSingle, gotTable, direct float32
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(activeTheme)
		direct, _ = c.MeasureText(0, inheritedKey.Span())
		gotSingle = single.Measure(c, inheritedKey)
		gotTable = table.Measure(c, inheritedKey)
	}, 320, 80)

	smallW := direct
	if gotSingle != smallW || gotTable != smallW || smallW <= 0 {
		t.Fatalf("small theme widths = (single=%v table=%v direct=%v)", gotSingle, gotTable, smallW)
	}

	activeTheme = largeTheme
	tt.Frame()
	if direct <= smallW {
		t.Fatalf("expected larger theme font size to measure wider: small=%v large=%v", smallW, direct)
	}
	if gotSingle != direct || gotTable != direct {
		t.Fatalf("inherited theme font size change reused stale width: single=%v table=%v want=%v", gotSingle, gotTable, direct)
	}
}

func TestNaNInputsBypassCacheWithoutPollutingValidEntries(t *testing.T) {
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
	tt := ui.NewTester(func(c *ui.Context) {
		if run != nil {
			run(c)
		}
	}, 240, 80)

	run = func(c *ui.Context) {
		single.measure(c, validKey, counter)
		table.measure(c, validKey, counter)
	}
	tt.Frame()
	if calls != 2 || table.Len() != 1 {
		t.Fatalf("warmed state = (calls=%d len=%d), want (2, 1)", calls, table.Len())
	}

	// Repeated NaN Size and Tracking calls bypass the cache without evicting validKey or growing Table.
	run = func(c *ui.Context) {
		for range 6 {
			single.measure(c, nanSize, counter)
			single.measure(c, nanTrack, counter)
			table.measure(c, nanSize, counter)
			table.measure(c, nanTrack, counter)
		}
	}
	tt.Frame()
	if table.Len() != 1 {
		t.Fatalf("NaN keys altered Table.Len() = %d, want 1", table.Len())
	}

	callsBeforeValid := calls
	run = func(c *ui.Context) {
		single.measure(c, validKey, counter)
		table.measure(c, validKey, counter)
	}
	tt.Frame()
	if calls != callsBeforeValid {
		t.Fatalf("validKey was evicted by NaN measurements: extra calls=%d", calls-callsBeforeValid)
	}
}

func TestTableCapShrinkClearsBeforeHit(t *testing.T) {
	var table Table
	table.Cap = 4
	calls := 0
	counter := func(c *ui.Context, key Key) float32 {
		calls++
		return measureContext(c, key)
	}
	var run func(*ui.Context)
	tt := ui.NewTester(func(c *ui.Context) {
		if run != nil {
			run(c)
		}
	}, 240, 80)

	run = func(c *ui.Context) {
		for i := range 4 {
			table.measure(c, Key{Text: fmt.Sprintf("k-%d", i), Size: 14}, counter)
		}
	}
	tt.Frame()
	if table.Len() != 4 {
		t.Fatalf("initial len = %d, want 4", table.Len())
	}

	// Equal to Cap still hits cleanly.
	callsAtCap := calls
	run = func(c *ui.Context) {
		table.measure(c, Key{Text: "k-0", Size: 14}, counter)
	}
	tt.Frame()
	if calls != callsAtCap || table.Len() != 4 {
		t.Fatalf("hit at len==Cap unexpectedly missed: calls=%d (was %d) len=%d", calls, callsAtCap, table.Len())
	}

	// Shrinking Cap below current Len clears before hitting an existing key.
	table.Cap = 1
	tt.Frame()
	if calls != callsAtCap+1 || table.Len() != 1 {
		t.Fatalf("after Cap shrink to 1: calls=%d (was %d) len=%d, want +1 and len=1", calls, callsAtCap, table.Len())
	}
}
