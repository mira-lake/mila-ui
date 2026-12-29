package tableofcontents_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func chapters(prefix string) []tableofcontents.Item {
	items := make([]tableofcontents.Item, 20)
	for i := range items {
		label := fmt.Sprintf("%s %02d", prefix, i)
		items[i] = tableofcontents.Item{ID: label, Label: label, Level: 1, Position: float32(i * 100)}
	}
	return items
}

func TestRevealAfterHeadingLayout(t *testing.T) {
	for _, scenario := range []string{"initial", "replacement", "remount", "reorder"} {
		t.Run(scenario, func(t *testing.T) {
			var state tableofcontents.State
			initialItems := chapters("Old chapter")
			itemsSig := ui.NewSignalFunc(initialItems, slices.Equal)
			initialReading := tableofcontents.Reading{Max: 1900, Height: 100}
			if scenario == "initial" {
				initialReading.ActiveID = initialItems[19].ID
			}
			readingSig := ui.NewSignal(initialReading)
			mounted := ui.NewSignal(true)
			var ctx *ui.Context

			h := testkit.New(t, func() {
				ctx = ui.Current()
				ctx.DisableAnimations()
				ui.Show(mounted.Get, func() {
					tableofcontents.Navigation(&state, itemsSig, readingSig.Get, tableofcontents.Options{
						Height: 112,
					})
				}, func() {
					ui.Text("Other page")
				})
			}, testkit.WithAlwaysShowScrollbars(), testkit.WithSize(280, 250))

			switch scenario {
			case "replacement":
				ctx.DisableAnimations()
				r := readingSig.Peek()
				r.ActiveID = itemsSig.Peek()[19].ID
				readingSig.Set(r)
				h.Frame()
				// Moving by hand must be possible even while the last item is current.
				row := directoryButton(t, h, itemsSig.Peek()[19].Label)
				if !directoryRowVisible(h, row) {
					t.Fatal("the original active row was never revealed")
				}
				h.Scroll(ui.Point{X: row.Bounds.X + 10, Y: row.Bounds.Y + 5}, 0, -1000)
				h.Advance(3 * time.Second)
				if !directoryRowVisible(h, directoryButton(t, h, itemsSig.Peek()[0].Label)) {
					t.Fatal("manual scroll did not return to the start")
				}
				itemsSig.Set(chapters("New chapter"))
			case "remount":
				ctx.DisableAnimations()
				mounted.Set(false)
				h.Frame()
				h.Advance(time.Second)
				if h.FrameRequested() || h.Timers() != 0 || h.HasText(itemsSig.Peek()[0].Label) {
					t.Fatal("unmounted directory is still active")
				}
				ctx.DisableAnimations()
				mounted.Set(true)
			case "reorder":
				next := slices.Clone(itemsSig.Peek())
				next[0], next[19] = next[19], next[0]
				next[0].Position, next[19].Position = 0, 1900
				itemsSig.Set(next)
			}

			ctx.DisableAnimations()
			r := readingSig.Peek()
			curItems := itemsSig.Peek()
			r.ActiveID = curItems[19].ID
			readingSig.Set(r)
			h.Frame()
			h.Advance(time.Second)
			row := directoryButton(t, h, curItems[19].Label)
			if !directoryRowVisible(h, row) || row.Current != ui.CurrentLocation {
				t.Fatalf("active heading was not fully revealed: %+v", row)
			}
			if h.FrameRequested() || h.Timers() != 0 {
				t.Fatalf("directory did not settle: pending=%v timers=%d", h.FrameRequested(), h.Timers())
			}
		})
	}
}

func TestManualDirectoryScrollSuppressesRevealAfterIdle(t *testing.T) {
	var state tableofcontents.State
	items := chapters("Chapter")
	readingSig := ui.NewSignal(tableofcontents.Reading{Max: 1900, Height: 100})
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		ctx.DisableAnimations()
		tableofcontents.Navigation(&state, items, readingSig.Get, tableofcontents.Options{
			Height: 112,
		})
	}, testkit.WithSize(280, 250))

	row := directoryButton(t, h, items[0].Label)
	h.Advance(5 * time.Second)
	ctx.DisableAnimations()
	r := readingSig.Peek()
	r.Y = 1900
	readingSig.Set(r)
	h.Scroll(ui.Point{X: row.Bounds.X + 10, Y: row.Bounds.Y + 5}, 0, 28)
	if top := directoryButton(t, h, items[1].Label); !directoryRowVisible(h, top) {
		t.Fatalf("article progress overrode manual directory scroll: %+v", top)
	}
	h.Advance(3 * time.Second)
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("manual directory scroll scheduled idle frames: pending=%v timers=%d", h.FrameRequested(), h.Timers())
	}
}

func directoryRowVisible(h *testkit.Harness, row ui.AccessInfo) bool {
	dir, ok := h.AccessByRole(ui.RoleNavigation, "")
	return ok && !row.Offscreen && row.Bounds.H == 28 && row.Bounds.Y >= dir.Bounds.Y &&
		row.Bounds.Y+row.Bounds.H <= dir.Bounds.Y+dir.Bounds.H
}

func directoryButton(t *testing.T, h *testkit.Harness, label string) ui.AccessInfo {
	t.Helper()
	row, ok := h.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("directory button %q missing", label)
	}
	return row
}

func TestHiddenDirectoryWaitsForLayoutWithoutPolling(t *testing.T) {
	var state tableofcontents.State
	items := chapters("Heading")
	readingSig := ui.NewSignal(tableofcontents.Reading{Max: 1900, Height: 100})
	hidden := ui.NewSignal(false)
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		ctx.DisableAnimations()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Hidden(hidden).Children(func() {
			tableofcontents.Navigation(&state, items, readingSig.Get, tableofcontents.Options{
				Height: 112,
			})
		})
	}, testkit.WithSize(280, 250))

	ctx.DisableAnimations()
	hidden.Set(true)
	r := readingSig.Peek()
	r.ActiveID = items[19].ID
	readingSig.Set(r)
	h.Frame()
	for range 4 {
		h.Advance(time.Second)
	}
	if h.FrameRequested() || h.Timers() != 0 {
		t.Errorf("hidden directory continues requesting layout frames: pending=%v timers=%d", h.FrameRequested(), h.Timers())
	}
	ctx.DisableAnimations()
	hidden.Set(false)
	h.Frame()
	h.Advance(time.Second)
	if row := directoryButton(t, h, items[19].Label); !directoryRowVisible(h, row) || row.Current != ui.CurrentLocation {
		t.Fatalf("restored directory did not reveal the active heading: %+v", row)
	}
}

func TestKeyboardRevealInsideScrollingPage(t *testing.T) {
	items := chapters("Chapter")
	source := ui.NewSignalFunc(items, slices.Equal)
	page := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().TrackScroll(page).Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.ScrollBoth)).Children(func() {
			ui.Box().Style(s.Height(150))
			tableofcontents.Navigation(nil, source, tableofcontents.Reading{}, tableofcontents.Options{Height: 180}).Style(s.Width(400))
			ui.Box().Style(s.Height(220))
		})
	}, testkit.WithSize(280, 220))
	page.ScrollTo(55, 250)
	h.Frame()
	h.MustClick(items[4].Label)
	h.Key(0, ui.KeyHome)
	h.Advance(time.Second)
	if first := directoryButton(t, h, items[0].Label); !first.Focused || !directoryRowVisible(h, first) {
		t.Fatalf("Home left the focused row clipped by the page: %+v", first)
	}
	for _, step := range []struct {
		y     float32
		key   ui.Key
		index int
	}{{0, ui.KeyEnd, 19}, {250, ui.KeyHome, 0}} {
		page.ScrollTo(55, step.y)
		h.Frame()
		label := items[step.index].Label
		if page.X() != 55 || !directoryButton(t, h, label).Offscreen {
			t.Fatalf("expected %q outside a horizontally clipped page", label)
		}
		h.Key(0, step.key)
		h.Advance(time.Second)
		row := directoryButton(t, h, label)
		if !row.Focused || !directoryRowVisible(h, row) || row.Bounds.Y < 0 || row.Bounds.Y+row.Bounds.H > 220 || page.X() != 55 {
			t.Errorf("keyboard reveal of %q at page X=%g left row %+v", label, page.X(), row.Bounds)
		}
	}

	// Replace the destination and press Home before it has a layout.
	page.ScrollTo(55, 250)
	h.Frame()
	h.MustClick(items[4].Label)
	replaced := slices.Clone(items)
	replaced[0].ID, replaced[0].Label = "new", "New chapter"
	source.Set(replaced)
	h.Key(0, ui.KeyHome)
	h.Advance(time.Second)
	first := directoryButton(t, h, replaced[0].Label)
	if !first.Focused || !directoryRowVisible(h, first) || page.X() != 55 || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("new row after Home: focused=%v, bounds=%v, page X=%g", first.Focused, first.Bounds, page.X())
	}
}

func TestKeyboardRevealAfterGlideLeavesPage(t *testing.T) {
	items := chapters("Chapter")
	page := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().TrackScroll(page).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			tableofcontents.Navigation(nil, items, tableofcontents.Reading{ActiveID: items[19].ID}, tableofcontents.Options{Height: 180})
			ui.Box().Style(s.Height(300))
		})
	}, testkit.WithSize(280, 220))
	h.Advance(time.Second)
	h.MustClick(items[19].Label)
	h.Key(0, ui.KeyHome)
	h.Advance(50 * time.Millisecond)
	if !h.FrameRequested() {
		t.Fatal("expected a keyboard glide towards the first row")
	}
	page.ScrollTo(0, page.MaxY())
	h.Frame()
	h.Advance(time.Second)
	if dir, ok := h.AccessByRole(ui.RoleNavigation, ""); !ok || !dir.Offscreen || h.FrameRequested() || h.Timers() != 0 {
		t.Fatal("directory did not settle offscreen")
	}
	h.Key(0, ui.KeyHome)
	h.Advance(time.Second)
	first := directoryButton(t, h, items[0].Label)
	if !first.Focused || !directoryRowVisible(h, first) || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("returning to the page lost the keyboard target: %+v", first)
	}
}

func TestKeyboardRevealRespectsReducedMotion(t *testing.T) {
	var state tableofcontents.State
	items := chapters("Section")
	h := testkit.New(t, func() {
		tableofcontents.Navigation(&state, items, tableofcontents.Reading{Max: 1900}, tableofcontents.Options{
			Height: 112,
		})
	}, testkit.WithAlwaysShowScrollbars(), testkit.WithSize(250, 220), testkit.WithReduceMotion(true))

	if err := h.Click(items[0].Label); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		key   ui.Key
		index int
	}{{ui.KeyEnd, 19}, {ui.KeyHome, 0}} {
		h.Key(0, step.key)
		label := items[step.index].Label
		row := directoryButton(t, h, label)
		if !h.Focused(label) || !directoryRowVisible(h, row) || h.FrameRequested() || h.Timers() != 0 {
			t.Fatalf("keyboard reveal of %q: %+v, pending=%v, timers=%d", label, row, h.FrameRequested(), h.Timers())
		}
	}
}

func TestManualScrollAtBoundaryCancelsPendingReveal(t *testing.T) {
	var state tableofcontents.State
	items := chapters("Section")
	readingSig := ui.NewSignal(tableofcontents.Reading{Max: 1900, Height: 100})
	reduceSig := ui.NewSignal(false)
	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduceSig, func() {
			tableofcontents.Navigation(&state, items, readingSig.Get, tableofcontents.Options{
				Height: 112,
			})
		})
	}, testkit.WithAlwaysShowScrollbars(), testkit.WithSize(250, 220))

	first := directoryButton(t, h, items[0].Label)
	r := readingSig.Peek()
	r.Y = r.Max
	readingSig.Set(r)
	h.Frame()
	if !h.FrameRequested() {
		t.Fatal("expected a pending reveal")
	}
	// The viewport is still at the top when the reader scrolls toward it.
	h.Scroll(ui.Point{X: first.Bounds.X + 20, Y: first.Bounds.Y + 8}, 0, -40)
	reduceSig.Set(true)
	h.Frame()
	if row := directoryButton(t, h, items[0].Label); row.Bounds != first.Bounds || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("automatic reveal overrode manual scroll: %v, want %v (pending=%v timers=%d)",
			row.Bounds, first.Bounds, h.FrameRequested(), h.Timers())
	}
}

func TestReducingMotionDuringKeyboardRevealKeepsFocusTarget(t *testing.T) {
	var state tableofcontents.State
	items := chapters("Section")
	reduceSig := ui.NewSignal(false)
	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduceSig, func() {
			tableofcontents.Navigation(&state, items, tableofcontents.Reading{Max: 1900}, tableofcontents.Options{
				Height: 112,
			})
		})
	}, testkit.WithAlwaysShowScrollbars(), testkit.WithSize(250, 220))

	if err := h.Click(items[0].Label); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyEnd)
	if !h.FrameRequested() {
		t.Fatal("expected a pending keyboard reveal")
	}
	reduceSig.Set(true)
	h.Frame()
	label := items[len(items)-1].Label
	if !h.Focused(label) || !directoryRowVisible(h, directoryButton(t, h, label)) || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("reducing motion lost the keyboard reveal target: focused=%v pending=%v timers=%d",
			h.Focused(label), h.FrameRequested(), h.Timers())
	}
}

func TestDefaultLandmarkFollowsLocale(t *testing.T) {
	var state tableofcontents.State
	h := testkit.New(t, func() {
		tableofcontents.Navigation(&state, chapters("Section"), tableofcontents.Reading{}, tableofcontents.Options{})
	}, testkit.WithSize(240, 220))

	for locale, label := range map[string]string{"en": "Contents", "zh-Hans": "目录"} {
		h.SetLocale(locale)
		if _, ok := h.AccessByRole(ui.RoleNavigation, label); !ok {
			t.Errorf("missing %s navigation landmark %q", locale, label)
		}
	}
}

func TestResizeDuringSmoothKeyboardRevealKeepsFocusTarget(t *testing.T) {
	var state tableofcontents.State
	items := chapters("Section")
	heightSig := ui.NewSignal(float32(190))
	h := testkit.New(t, func() {
		tableofcontents.Navigation(&state, items, tableofcontents.Reading{Y: 0, Max: 1900, Height: 100}, tableofcontents.Options{}).
			Style(s.Dynamic(func() s.Attr {
				return s.Height(heightSig.Get())
			}))
	}, testkit.WithSize(260, 240))

	if err := h.Click(items[0].Label); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyEnd)
	h.Advance(60 * time.Millisecond)
	if !h.FrameRequested() {
		t.Fatal("expected an active keyboard glide before resize")
	}

	// Shrink the directory viewport mid-glide while reading remains at row 0.
	heightSig.Set(114)
	h.Frame()
	h.Advance(2 * time.Second)

	lastLabel := items[len(items)-1].Label
	row := directoryButton(t, h, lastLabel)
	vp, ok := h.AccessByRole(ui.RoleScroll, "")
	if !ok {
		t.Fatal("missing directory viewport")
	}
	if !h.Focused(lastLabel) {
		t.Fatalf("resize during keyboard glide dropped focus from %q", lastLabel)
	}
	if row.Offscreen || row.Bounds.H <= 0 || row.Bounds.Y < vp.Bounds.Y+5 || row.Bounds.Y+row.Bounds.H > vp.Bounds.Y+vp.Bounds.H-5 {
		t.Fatalf("last focused row %+v did not settle inside shrunk viewport %v", row, vp.Bounds)
	}
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("resized keyboard glide did not settle: pending=%v timers=%d", h.FrameRequested(), h.Timers())
	}
}

func TestRowReflowAndGrowthDuringSmoothGlideTracksUpdatedTarget(t *testing.T) {
	t.Run("row-wrap-reflow-mid-glide", func(t *testing.T) {
		var state tableofcontents.State
		items := make([]tableofcontents.Item, 20)
		for i := range items {
			label := fmt.Sprintf("Section %02d with enough descriptive words to wrap onto extra lines", i)
			if i == 19 {
				label = "Final target"
			}
			items[i] = tableofcontents.Item{ID: fmt.Sprintf("s%d", i), Label: label, Level: 1, Position: float32(i * 100)}
		}
		h := testkit.New(t, func() {
			tableofcontents.Navigation(&state, items, tableofcontents.Reading{Y: 0, Max: 1900, Height: 100}, tableofcontents.Options{
				Height: 112,
			})
		}, testkit.WithSize(520, 220))

		if err := h.Click(items[0].Label); err != nil {
			t.Fatal(err)
		}
		h.Key(0, ui.KeyEnd)
		h.Advance(60 * time.Millisecond)
		if !h.FrameRequested() {
			t.Fatal("expected active keyboard glide before width reflow")
		}

		// Narrow the window mid-glide so earlier rows wrap taller and push Final target deeper.
		h.Resize(160, 220)
		h.Advance(2 * time.Second)

		row := directoryButton(t, h, "Final target")
		vp, ok := h.AccessByRole(ui.RoleScroll, "")
		if !ok {
			t.Fatal("missing directory viewport")
		}
		if !h.Focused("Final target") {
			t.Fatal("reflow mid-glide lost focus on Final target")
		}
		if row.Offscreen || row.Bounds.H <= 0 || row.Bounds.Y < vp.Bounds.Y+5 || row.Bounds.Y+row.Bounds.H > vp.Bounds.Y+vp.Bounds.H-5 {
			t.Fatalf("reflowed Final target %+v outside viewport %v", row, vp.Bounds)
		}
		if h.FrameRequested() || h.Timers() != 0 {
			t.Fatalf("reflowed glide did not settle: pending=%v timers=%d", h.FrameRequested(), h.Timers())
		}
	})

	t.Run("viewport-growth-brings-target-in-view", func(t *testing.T) {
		var state tableofcontents.State
		items := chapters("Section")[:10]
		heightSig := ui.NewSignal(float32(126))
		h := testkit.New(t, func() {
			tableofcontents.Navigation(&state, items, tableofcontents.Reading{Y: 0, Max: 900, Height: 100}, tableofcontents.Options{}).
				Style(s.Dynamic(func() s.Attr {
					return s.Height(heightSig.Get())
				}))
		}, testkit.WithSize(240, 420))

		if err := h.Click(items[0].Label); err != nil {
			t.Fatal(err)
		}
		h.Key(0, ui.KeyEnd)
		h.Advance(60 * time.Millisecond)
		if !h.FrameRequested() {
			t.Fatal("expected active keyboard glide before viewport growth")
		}

		// Expand height so the entire list fits in view mid-glide.
		heightSig.Set(370)
		h.Frame()
		h.Advance(2 * time.Second)

		lastLabel := items[len(items)-1].Label
		row := directoryButton(t, h, lastLabel)
		vp, ok := h.AccessByRole(ui.RoleScroll, "")
		if !ok {
			t.Fatal("missing directory viewport")
		}
		if !h.Focused(lastLabel) || row.Offscreen || row.Bounds.Y < vp.Bounds.Y || row.Bounds.Y+row.Bounds.H > vp.Bounds.Y+vp.Bounds.H {
			t.Fatalf("expanded viewport left %q misplaced: %+v in %v", lastLabel, row, vp.Bounds)
		}
		if h.FrameRequested() || h.Timers() != 0 {
			t.Fatalf("expanded viewport glide did not settle: pending=%v timers=%d", h.FrameRequested(), h.Timers())
		}
	})
}

func TestMountedResetPreservesKeyboardReveal(t *testing.T) {
	var state tableofcontents.State
	items := chapters("Section")
	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(mounted.Get, func() {
			tableofcontents.Navigation(&state, items, tableofcontents.Reading{Max: 1900}, tableofcontents.Options{Height: 112})
		})
	}, testkit.WithSize(250, 220), testkit.WithReduceMotion(true))
	for _, width := range []float32{200, 240} {
		mounted.Set(true)
		h.Frame()
		if err := h.Click(items[0].Label); err != nil {
			t.Fatal(err)
		}
		state.Reset()
		state.Reset()
		h.Resize(width, 220)
		h.Frame()
		h.Key(0, ui.KeyEnd)
		label := items[len(items)-1].Label
		if !h.Focused(label) {
			t.Error("End did not focus the last row after reset")
		}
		if !directoryRowVisible(h, directoryButton(t, h, label)) {
			t.Fatal("last row not revealed after resize")
		}
		mounted.Set(false)
		h.Frame()
	}
}

func TestResetKeepsFocusedChapterVisible(t *testing.T) {
	var state tableofcontents.State
	items := chapters("Section")
	reading := ui.NewSignal(tableofcontents.Reading{Max: 1900})
	h := testkit.New(t, func() {
		tableofcontents.Navigation(&state, items, reading.Get, tableofcontents.Options{Height: 112})
	}, testkit.WithSize(250, 220), testkit.WithReduceMotion(true))
	h.MustFocus(items[0].Label)
	h.Key(0, ui.KeyEnd)
	last := items[len(items)-1].Label
	if !directoryRowVisible(h, directoryButton(t, h, last)) {
		t.Fatal("last chapter not revealed")
	}
	state.Reset()
	reading.Set(tableofcontents.Reading{Max: 1900, Y: 1})
	h.Frame()
	if !h.Focused(last) || !directoryRowVisible(h, directoryButton(t, h, last)) {
		t.Fatal("reset scrolled away from the focused chapter")
	}
}

func TestReaderResetDocument(t *testing.T) {
	doc := func(name string) []tableofcontents.Item {
		items := chapters(name)
		items[19].ID = "summary"
		return items
	}
	for _, order := range []string{"reset", "reading first", "items first"} {
		t.Run(order, func(t *testing.T) {
			reading := ui.NewSignal(tableofcontents.Reading{Y: 1900, Max: 1900, Height: 100})
			var state tableofcontents.State
			var selected []string
			items := ui.NewSignalFunc(doc("A"), slices.Equal)
			h := testkit.New(t, func() {

				tableofcontents.Navigation(&state, items.Get, reading.Get, tableofcontents.Options{
					Height:     112,
					OnNavigate: func(id string) { selected = append(selected, id) },
				})
			}, testkit.WithSize(280, 250), testkit.WithReduceMotion(true))

			last := directoryButton(t, h, "A 19")
			if last.Offscreen {
				t.Fatal("first document did not reveal last heading")
			}
			h.MustClick("A 19")
			selected = nil
			h.Scroll(testkit.AccessCenter(last), 0, -1000)
			if order == "items first" {
				h.SettleFrames(3)
			} else {
				h.Advance(3 * time.Second)
			}
			last = directoryButton(t, h, "A 19")
			if !last.Offscreen || !last.Focused {
				t.Fatal("expected focus on the scrolled-out heading")
			}

			if order == "items first" {
				items.Set(doc("B"))
				h.SettleFrames(2)
			}
			state.Reset()
			if order == "reading first" {
				reading.Set(tableofcontents.Reading{Y: 1900, Max: 1950, Height: 100})
				h.SettleFrames(2)
			}
			items.Set(doc("B"))
			h.SettleFrames(4)
			next := directoryButton(t, h, "B 19")
			h.Key(0, ui.KeyEnter)
			if !slices.Equal(selected, []string{"summary"}) || next.Current != ui.CurrentLocation || !next.Focused || next.Offscreen {
				t.Fatalf("current=%v focused=%v offscreen=%v onNavigate=%v", next.Current, next.Focused, next.Offscreen, selected)
			}
		})
	}
}

func TestResetBeforeAppend(t *testing.T) {
	var state tableofcontents.State
	items := ui.NewSignalFunc(chapters("Chapter"), slices.Equal)
	h := testkit.New(t, func() {
		tableofcontents.Navigation(&state, items.Get, tableofcontents.Reading{Max: 1900}, tableofcontents.Options{Height: 112})
	}, testkit.WithSize(250, 220), testkit.WithReduceMotion(true))
	h.MustFocus("Chapter 00")
	h.Key(0, ui.KeyEnd)
	state.Reset()
	h.SettleFrames(4)
	items.Set(append(items.Peek(), tableofcontents.Item{ID: "tail", Label: "Tail", Level: 1, Position: 2000}))
	h.SettleFrames(4)
	if row := directoryButton(t, h, "Chapter 19"); !row.Focused || row.Offscreen {
		t.Fatal("append displaced keyboard focus")
	}
}
