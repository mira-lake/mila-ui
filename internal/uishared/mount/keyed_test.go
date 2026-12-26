package mount

import (
	"math"
	"slices"
	"strconv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestKeyedBuildsOncePerChange(t *testing.T) {
	type key struct {
		ID  int
		Tag string
	}
	source := ui.NewSignal(0)
	unrelated := ui.NewSignal("a")
	var builds []key
	tt := newTester(t, func() {
		Keyed(func() key {
			if source.Get()/2 == 1 {
				return key{1, "next"}
			}
			return key{}
		}, func(k key) {
			builds = append(builds, k)
			ui.Text(unrelated)
		})
	})
	tt.Frame()
	unrelated.Set("b")
	tt.Frame()
	for i := 1; i <= 5; i++ {
		source.Set(i)
		tt.Frame()
	}
	if !slices.Equal(builds, []key{{}, {1, "next"}, {}}) {
		t.Fatalf("built branches %v", builds)
	}
}

func TestKeyedRetainsEqualBranchUntilReplacementIsBuilt(t *testing.T) {
	type key struct {
		ID   int
		Size float64
	}
	source := ui.NewSignal(2)
	child := ui.NewSignal(0)
	var steps []int
	tt := newTester(t, func() {
		Keyed(func() key { return key{source.Get() / 2, math.NaN()} }, func(k key) {
			steps = append(steps, k.ID)
			ui.OnCleanup(func() { steps = append(steps, -k.ID) })
			ui.Text(func() string {
				if child.Get() == 0 {
					return "old"
				}
				return "new"
			})
		})
	})
	tt.Frame()
	child.Set(1)
	source.Set(3)
	tt.Frame()
	source.Set(4)
	tt.Frame()
	if !slices.Equal(steps, []int{1, 2, -1}) {
		t.Fatalf("branch lifetimes %v", steps)
	}
}

type sessionKey struct {
	owner *int
	open  uint64
}

func (k sessionKey) String() string { return "session-" + strconv.FormatUint(k.open, 10) }

func TestSessionKeepsFocusOnlyForTheSameOwner(t *testing.T) {
	type key = sessionKey
	a, b := new(int), new(int)
	current := ui.NewSignal(key{a, 1})
	var btn ui.Element
	var built, retired []key
	tt := newTester(t, func() {
		Session(func() (key, bool) {
			k := current.Get()
			return k, k.owner != nil
		}, func(k key) {
			built = append(built, k)
			ui.OnCleanup(func() { retired = append(retired, k) })
			btn = ui.ButtonBase()
		})
	})
	tt.Frame()
	for _, next := range []key{{b, 1}, {b, 2}, {}} {
		btn.Focus()
		current.Notify()
		tt.Frame()
		if !btn.Focused() {
			t.Fatal("equal session lost focus")
		}
		prev := btn
		current.Set(next)
		tt.Frame()
		if prev.Valid() || btn.Focused() {
			t.Fatal("retired session retained or transferred focus")
		}
	}
	want := []key{{a, 1}, {b, 1}, {b, 2}}
	if !slices.Equal(built, want) || !slices.Equal(retired, want) {
		t.Fatalf("built %v, retired %v", built, retired)
	}
}

func TestSessionReturnsDuringExit(t *testing.T) {
	a, b := sessionKey{new(int), 1}, sessionKey{new(int), 1}
	current := ui.NewSignal(a)
	exit := &ui.Transition{Animation: ui.Animation{Duration: 250 * time.Millisecond}, Opacity: true}
	var btn ui.Element
	builds := 0
	tt := newTester(t, func() {
		Session(func() (sessionKey, bool) {
			k := current.Get()
			return k, k.owner != nil
		}, func(k sessionKey) {
			builds++
			btn = ui.Button("Open").Style(ui.Animate(exit), s.Exit(s.Opacity(0)))
		})
	})
	tt.Frame()
	first := btn
	close := func() {
		btn.Focus()
		current.Set(sessionKey{})
		tt.Frame()
		if !btn.Valid() {
			t.Fatal("expected a live exiting button")
		}
	}
	close()
	current.Set(a)
	tt.Frame()
	if builds != 1 || !first.Valid() || !tt.HasText("Open") {
		t.Fatal("same key did not resume the exiting row")
	}
	tt.Advance(time.Second)
	close()
	current.Set(b)
	tt.Frame()
	if builds != 2 || btn == first || btn.Focused() {
		t.Fatal("different owner inherited an exiting row or its focus")
	}
	tt.Advance(time.Second)
	if first.Valid() || !btn.Valid() {
		t.Fatal("old row did not retire independently")
	}
	current.Set(sessionKey{})
	tt.Frame()
	tt.Advance(time.Second)
	current.Set(b)
	tt.Frame()
	if builds != 3 || !btn.Valid() || btn.Focused() {
		t.Fatal("reopening after exit did not build a fresh row")
	}
}

func TestSessionEmptyAndNumericStringKeys(t *testing.T) {
	key := ui.NewSignal("")
	var built []string
	tt := newTester(t, func() {
		Session(func() (string, bool) { return key.Get(), true }, func(k string) {
			built = append(built, k)
			ui.Text(k)
		})
	})
	key.Set("1")
	tt.Frame()
	if !slices.Equal(built, []string{"", "1"}) {
		t.Fatalf("built %q", built)
	}
}

func TestUnchangedIntAndPointerKeysAllocFree(t *testing.T) {
	src := ui.NewSignal(0)
	target := new(int)
	var builds int
	tt := newTester(t, func() {
		ui.DynamicOn(func() int { return src.Get() & 1 }, func(int) { builds++ })
		Keyed(func() *int {
			_ = src.Get()
			return target
		}, func(*int) { builds++ })
	})
	tt.Frame()
	if n := testing.AllocsPerRun(32, func() {
		src.Set(src.Peek() + 2)
		tt.Frame()
	}); n != 0 || builds != 2 {
		t.Fatalf("unchanged keys allocated %v times per frame, total builds %d", n, builds)
	}
}
