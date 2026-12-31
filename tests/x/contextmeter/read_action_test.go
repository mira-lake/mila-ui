package contextmeter_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

const (
	readTrigger = "Context capacity 46.4%"
	readFull    = "View full context"
	readTools   = "Tools, 100, 10%"
)

type capacityReadHost struct {
	state   *contextmeter.ContextCapacityState
	view    *ui.Tester
	read    *ui.Signal[func(contextmeter.ContextRead)]
	hasRead *ui.Signal[bool]
	reads   []contextmeter.ContextRead
}

func (h *capacityReadHost) setRead(fn func(contextmeter.ContextRead)) {
	h.read.Set(fn)
	h.hasRead.Set(fn != nil)
}

func newCapacityReadHost(t *testing.T, compact bool) *capacityReadHost {
	t.Helper()
	v := contextTestSnapshot()
	v.Categories[0].Name = "Tools"
	v.Categories[0].Value = contextmeter.ContextAmount{Known: true, Amount: 100, Text: "100"}
	h := &capacityReadHost{
		state:   contextmeter.NewContextCapacityState(v),
		hasRead: ui.NewSignal(true),
	}
	h.read = ui.NewSignalFunc[func(contextmeter.ContextRead)](func(r contextmeter.ContextRead) {
		h.reads = append(h.reads, r)
	}, nil)
	opts := []testkit.Option{testkit.WithSize(540, 600), testkit.WithMode(theme.AppearanceLight)}
	if compact {
		opts = append(opts, testkit.WithReduceMotion(true))
	}
	harness := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			ui.DynamicOn(h.hasRead.Get, func(enabled bool) {
				var readFn func(contextmeter.ContextRead)
				if enabled {
					readFn = func(r contextmeter.ContextRead) {
						if fn := h.read.Peek(); fn != nil {
							fn(r)
						}
					}
				}
				contextmeter.ContextCapacity(h.state, contextmeter.ContextCapacityOptions{
					Compact: compact,
					Read:    readFn,
				})
			})
		})
	}, opts...)
	h.view = harness.Tester
	h.view.SetLocale("en")
	h.view.Frame()
	for _, label := range []string{readTrigger, "Details"} {
		if err := h.view.Click(label); err != nil {
			t.Fatal(err)
		}
		h.view.Advance(time.Second)
	}
	return h
}

func (h *capacityReadHost) press(t *testing.T, label string) func() {
	t.Helper()
	b, ok := h.view.AccessByRole(ui.RoleButton, label)
	if !ok || !b.Focusable || b.Disabled || b.Offscreen || b.Bounds.H <= 0 {
		t.Fatalf("reading button %q = %+v, found %t", label, b, ok)
	}
	pt := ui.Point{X: b.Bounds.X + b.Bounds.W/2, Y: b.Bounds.Y + b.Bounds.H/2}
	h.view.Press(pt, 0)
	return func() { h.view.Release(pt) }
}

func TestHeldContextReadUsesDisplayedTarget(t *testing.T) {
	for _, form := range []string{"standard", "compact"} {
		for _, label := range []string{readFull, readTools} {
			for _, field := range []string{"snapshot", "request", "source", "same ref"} {
				for _, timing := range []string{"before release", "redrawn"} {
					t.Run(form+"/"+label+"/"+field+"/"+timing, func(t *testing.T) {
						checkHeldContextRead(t, form == "compact", label, field, timing)
					})
				}
			}
		}
	}
}

func checkHeldContextRead(t *testing.T, compact bool, label, field, timing string) {
	t.Helper()
	h := newCapacityReadHost(t, compact)
	release := h.press(t, label)
	next := h.state.Snapshot()
	old := next.Ref
	switch field {
	case "snapshot":
		next.Ref.Snapshot = "2"
	case "request":
		next.Ref.Request = "next"
	case "source":
		next.Ref.Source = "import"
	}
	next.Categories[0].Name = "Functions"
	update := func() {
		if !h.state.Update(old, next) {
			t.Fatal("snapshot update rejected")
		}
	}
	var current []contextmeter.ContextRead
	h.setRead(func(r contextmeter.ContextRead) { current = append(current, r) })
	switch timing {
	case "before release":
		update()
	case "redrawn":
		update()
		h.view.Frame()
	}
	release()
	target := contextmeter.ContextRead{Ref: next.Ref}
	if label == readTools {
		target.Category = "tools"
		label = "Functions, 100, 10%"
	}
	var want []contextmeter.ContextRead
	if next.Ref == old {
		want = []contextmeter.ContextRead{target}
	}
	if len(h.reads) != 0 || !slices.Equal(current, want) {
		t.Fatalf("released into previous %v, current %v; want current %v", h.reads, current, want)
	}
	focus := label
	if next.Ref != old {
		focus = readTrigger
	}
	if !h.state.Open() || !h.state.Expanded() || !h.view.Focused(focus) {
		t.Fatalf("open %t, expanded %t, focused on %q %t", h.state.Open(), h.state.Expanded(), focus, h.view.Focused(focus))
	}
	current = nil
	if err := h.view.Click(label); err != nil {
		t.Fatal(err)
	}
	if len(h.reads) != 0 || !slices.Equal(current, []contextmeter.ContextRead{target}) {
		t.Fatalf("fresh click reached previous %v, current %v; want %v", h.reads, current, target)
	}
}

func TestContextReadRechecksAvailabilityAtDispatch(t *testing.T) {
	for _, tc := range []struct {
		name, label string
		change      func(*contextmeter.ContextSnapshot)
	}{
		{"full unavailable", readFull, func(v *contextmeter.ContextSnapshot) { v.Readable = false }},
		{"category unavailable", readTools, func(v *contextmeter.ContextSnapshot) { v.Categories[0].Readable = false }},
		{"category removed", readTools, func(v *contextmeter.ContextSnapshot) { v.Categories = nil }},
		{"empty category ID", readTools, func(v *contextmeter.ContextSnapshot) { v.Categories[0].ID = "" }},
		{"ambiguous category ID", readTools, func(v *contextmeter.ContextSnapshot) {
			v.Categories = append(v.Categories, contextmeter.ContextCategory{ID: v.Categories[0].ID, Name: "Other"})
		}},
		{"closed during full read", readFull, nil},
		{"closed during category read", readTools, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newCapacityReadHost(t, false)
			release := h.press(t, tc.label)
			initial := h.state.Snapshot()
			if tc.change == nil {
				h.state.Dismiss()
			} else {
				next := h.state.Snapshot()
				tc.change(&next)
				if !h.state.Update(initial.Ref, next) {
					t.Fatal("snapshot update rejected")
				}
			}
			release()
			if len(h.reads) != 0 || !h.state.Expanded() || h.state.Open() != (tc.change != nil) {
				t.Fatalf("reads %v, expanded %t, open %t", h.reads, h.state.Expanded(), h.state.Open())
			}
			if _, ok := h.view.AccessByRole(ui.RoleButton, tc.label); ok {
				t.Fatalf("unavailable action still has a button named %q", tc.label)
			}
			if !h.view.Focused(readTrigger) {
				t.Fatal("focus did not return to the trigger when the read action disappeared")
			}
			if !h.state.Update(initial.Ref, initial) {
				t.Fatal("could not restore snapshot")
			}
			h.view.Frame()
			if !h.state.Open() {
				if err := h.view.Click(readTrigger); err != nil {
					t.Fatal(err)
				}
			}
			if err := h.view.Click(tc.label); err != nil {
				t.Fatal(err)
			}
			target := contextmeter.ContextRead{Ref: initial.Ref}
			if tc.label == readTools {
				target.Category = "tools"
			}
			if !slices.Equal(h.reads, []contextmeter.ContextRead{target}) {
				t.Fatalf("restored action sent %v, want %v", h.reads, target)
			}
		})
	}
}

func TestContextReadKeyboardFollowsCategoryID(t *testing.T) {
	h := newCapacityReadHost(t, true)
	tabTo := func(label string) {
		t.Helper()
		for range len(h.view.AccessAll()) {
			if h.view.Focused(label) {
				return
			}
			h.view.Key(0, ui.KeyTab)
		}
		t.Fatalf("Tab did not reach %q", label)
	}
	tabTo(readTools)
	next := h.state.Snapshot()
	tools := next.Categories[0]
	tools.Name, tools.Value.Text = "Functions", "100.0"
	next.Categories = []contextmeter.ContextCategory{{ID: "notes", Name: "Notes", Readable: true}, tools}
	if !h.state.Update(next.Ref, next) {
		t.Fatal("category update rejected")
	}
	h.view.Frame()
	const label = "Functions, 100.0, 10%"
	if !h.view.Focused(label) {
		t.Fatal("focus did not follow the renamed and reordered category")
	}
	h.view.Key(0, ui.KeySpace)
	want := contextmeter.ContextRead{Ref: next.Ref, Category: "tools"}
	if !slices.Equal(h.reads, []contextmeter.ContextRead{want}) {
		t.Fatalf("Space sent %v, want %v", h.reads, want)
	}

	old := next.Ref
	next.Ref.Request = "replacement"
	h.view.KeyPress(0, ui.KeySpace)
	if !h.state.Update(old, next) {
		t.Fatal("request update rejected")
	}
	h.view.KeyRelease(0, ui.KeySpace)
	if !slices.Equal(h.reads, []contextmeter.ContextRead{want}) {
		t.Fatalf("Space sent the retired target: %v", h.reads)
	}
	tabTo(label)
	h.view.Key(0, ui.KeyEnter)
	replacement := contextmeter.ContextRead{Ref: next.Ref, Category: "tools"}
	if !slices.Equal(h.reads, []contextmeter.ContextRead{want, replacement}) {
		t.Fatalf("fresh Enter sent %v, want %v then %v", h.reads, want, replacement)
	}
	tabTo(readFull)
	h.view.Key(0, ui.KeySpace)
	full := contextmeter.ContextRead{Ref: next.Ref}
	if !slices.Equal(h.reads, []contextmeter.ContextRead{want, replacement, full}) {
		t.Fatalf("full-context Space sent %v", h.reads)
	}
	h.view.Key(0, ui.KeyEscape)
	if h.state.Open() || !h.view.Focused(readTrigger) {
		t.Fatal("Escape did not return focus to the capacity trigger")
	}
}

func TestRestoredReadCallbackRequiresNewPress(t *testing.T) {
	for _, label := range []string{readFull, readTools} {
		t.Run(label, func(t *testing.T) {
			h := newCapacityReadHost(t, true)
			release := h.press(t, label)
			h.setRead(nil)
			h.view.Frame()
			if _, ok := h.view.AccessByRole(ui.RoleButton, label); ok {
				t.Fatalf("button %q remained while Read was nil", label)
			}
			var current []contextmeter.ContextRead
			h.setRead(func(r contextmeter.ContextRead) { current = append(current, r) })
			h.view.Frame()
			release()
			if len(h.reads) != 0 || len(current) != 0 {
				t.Fatalf("restored callback received an old press: previous %v, current %v", h.reads, current)
			}
			target := contextmeter.ContextRead{Ref: h.state.Snapshot().Ref}
			if label == readTools {
				target.Category = "tools"
			}
			if err := h.view.Click(label); err != nil {
				t.Fatal(err)
			}
			if len(h.reads) != 0 || !slices.Equal(current, []contextmeter.ContextRead{target}) {
				t.Fatalf("new press reached previous %v, current %v; want %v", h.reads, current, target)
			}
		})
	}
}

func TestContextReadCallbackCanUpdateAndClose(t *testing.T) {
	for _, label := range []string{readFull, readTools} {
		t.Run(label, func(t *testing.T) {
			h := newCapacityReadHost(t, false)
			want := contextmeter.ContextRead{Ref: h.state.Snapshot().Ref}
			if label == readTools {
				want.Category = "tools"
			}
			var first, second []contextmeter.ContextRead
			h.setRead(func(r contextmeter.ContextRead) {
				first = append(first, r)
				next := h.state.Snapshot()
				next.Detail = "Updated while reading"
				if !h.state.Update(r.Ref, next) {
					t.Fatal("same-ref update inside Read rejected")
				}
				h.setRead(func(r contextmeter.ContextRead) {
					second = append(second, r)
					h.state.Dismiss()
				})
			})
			h.view.Frame()
			if err := h.view.Click(label); err != nil {
				t.Fatal(err)
			}
			h.view.Advance(time.Second)
			if !slices.Equal(first, []contextmeter.ContextRead{want}) || len(second) != 0 || !h.view.HasText("Updated while reading") {
				t.Fatalf("first read and synchronous update: first %v, second %v, texts %v", first, second, h.view.Texts())
			}
			if err := h.view.Click(label); err != nil {
				t.Fatal(err)
			}
			h.view.Advance(time.Second)
			if !slices.Equal(first, []contextmeter.ContextRead{want}) || !slices.Equal(second, []contextmeter.ContextRead{want}) || h.state.Open() {
				t.Fatalf("second read and synchronous close: first %v, second %v, open %t", first, second, h.state.Open())
			}
		})
	}
}

func TestCapacityCategoryEditKeepsBudgetRowsMounted(t *testing.T) {
	h := newCapacityReadHost(t, true)
	if err := h.view.Focus(readTools); err != nil {
		t.Fatal(err)
	}
	before := h.view.Stats().Made
	next := h.state.Snapshot()
	next.Categories[0].Name = "Functions"
	if !h.state.Update(next.Ref, next) {
		t.Fatal("same-source update rejected")
	}
	h.view.Frame()
	if !h.view.Focused("Functions, 100, 10%") || !h.view.HasText("536") {
		t.Fatalf("category focus or remaining budget lost: %v", h.view.Texts())
	}
	if made := h.view.Stats().Made - before; made != 0 {
		t.Fatalf("one category rename created %d elements", made)
	}
}

func TestCapacityDetailsFocusRingFitsScrollClip(t *testing.T) {
	h := newCapacityReadHost(t, true).view
	for range len(h.AccessAll()) {
		if h.Focused(readTools) {
			break
		}
		h.Key(0, ui.KeyTab)
	}
	row, ok := h.AccessByRole(ui.RoleButton, readTools)
	if !ok || !row.Focused {
		t.Fatal("missing keyboard focus on first category")
	}
	for _, high := range []bool{false, true} {
		h.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: high})
		h.Advance(time.Second)
		img := h.Image()
		// The scroll clip must leave the full focus stroke on every edge.
		edge := func(x, y, dx, dy int) (peak, width int) {
			for i := -4; i <= 4; i++ {
				c := img.RGBAAt(x+i*dx, y+i*dy)
				contrast := int(c.B) - int(c.R)
				peak = max(peak, contrast)
				if contrast >= 50 {
					width++
				}
			}
			return peak, width
		}
		r := row.Bounds
		left, lw := edge(int(r.X), int(r.Center().Y), 1, 0)
		right, rw := edge(int(r.X+r.W), int(r.Center().Y), 1, 0)
		top, tw := edge(int(r.Center().X), int(r.Y), 0, 1)
		if right < 50 || left < right/2 || top < right/2 {
			t.Fatalf("focus ring contrast left=%d top=%d right=%d", left, top, right)
		}
		if lw != rw || tw != rw {
			t.Fatalf("high contrast=%v, stroke left=%d top=%d right=%d", high, lw, tw, rw)
		}
	}
}
