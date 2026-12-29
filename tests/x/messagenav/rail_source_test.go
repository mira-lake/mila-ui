package messagenav_test

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"testing"
	"testing/synctest"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/messagenav"
)

func railTurns(n int) []messagenav.Entry {
	entries := make([]messagenav.Entry, n)
	for i := range entries {
		id := strconv.Itoa(i)
		entries[i] = messagenav.Entry{ID: id, Label: "Turn " + id, Detail: "Detail " + id}
	}
	return entries
}

func TestRailKeyboardPreviewAcrossSourceChanges(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "start", Label: "Start"},
		{ID: ":a", Label: "Chapter", Round: 2, Kind: messagenav.Chapter, Detail: "First stage"},
		{ID: "b", Label: "Chapter", Round: 2, Kind: messagenav.Chapter, Detail: "Second stage"},
	}
	source := ui.NewSignalFunc(entries, nil)
	var state messagenav.State
	var jumps []string
	h := testkit.New(t, func() {
		messagenav.Rail(&state, source, messagenav.Options{
			OnNavigate: func(id string) { jumps = append(jumps, id) },
		})
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
	if err := h.Click("Start"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyDown)
	if !h.HasText("First stage") || !slices.Equal(jumps, []string{"start", ":a"}) {
		t.Fatalf("inspecting first chapter: jumps=%v texts=%v", jumps, h.Texts())
	}

	// An equal replacement becomes the live source. Until notification, Enter
	// must still resolve the displayed ID, even if its live position changed.
	next := slices.Clone(entries)
	source.Set(next)
	h.Frame()
	next[1], next[2] = next[2], next[1]
	next[2].Detail = "Updated first stage"
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyEnter)
	if !h.HasText("First stage") || !slices.Equal(jumps, []string{"start", ":a", ":a", ":a"}) {
		t.Fatalf("unpublished reorder changed inspection: jumps=%v texts=%v", jumps, h.Texts())
	}

	source.Set(next)
	h.Frame()
	if !h.HasText("Updated first stage") || h.HasText("Second stage") {
		t.Fatalf("preview lost the inspected ID after reorder: %v", h.Texts())
	}
	next[2].ID = "replacement"
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(jumps, []string{"start", ":a", ":a", ":a"}) {
		t.Fatalf("Enter navigated after live removal: %v", jumps)
	}
	source.Set(next)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("preview survived removal of the inspected chapter")
	}
}

func TestRailClickKeepsDisplayedCursor(t *testing.T) {
	entries := []messagenav.Entry{{ID: "a", Label: "First"}, {ID: "", Label: "Root"}, {ID: "c", Label: "Last", Detail: "Last detail"}}
	var state messagenav.State
	var jumps []string
	h := testkit.New(t, func() {
		messagenav.Rail(&state, entries, messagenav.Options{OnNavigate: func(id string) { jumps = append(jumps, id) }})
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
	pt := h.MustFind("Root").Center()
	h.Press(pt, 0)
	entries[1], entries[2] = entries[2], entries[1]
	h.Release(pt)
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyDown)
	if !slices.Equal(jumps, []string{"", "", "c"}) || !h.HasText("Last detail") {
		t.Fatalf("click, Enter and Down after unpublished reorder: jumps=%q texts=%v", jumps, h.Texts())
	}
}

func TestRailFirstAsyncPageRevealsActiveRow(t *testing.T) {
	checkFirstAsyncPage(t, 96, func(state *messagenav.State, source *ui.Async[[]messagenav.Entry], options messagenav.Options) {
		messagenav.Rail(state, source, options)
	})
}

func checkFirstAsyncPage(t *testing.T, height float32, mount func(*messagenav.State, *ui.Async[[]messagenav.Entry], messagenav.Options)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		var state messagenav.State
		var source *ui.Async[[]messagenav.Entry]
		h := testkit.New(t, func() {
			source = ui.NewAsync(nil, func(ctx context.Context, _ struct{}) ([]messagenav.Entry, error) {
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-release:
				}
				return railTurns(100), nil
			})
			mount(&state, source, messagenav.Options{ActiveID: prop.Str("99"), Height: height})
		}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
		if _, ok := h.Find("Turn 99"); ok {
			t.Fatal("last row visible before first page arrived")
		}
		close(release)
		synctest.Wait()
		h.Frame()
		if len(source.Peek()) != 100 {
			t.Fatal("first page did not arrive")
		}
		row := h.MustAccessByRole(ui.RoleButton, "Turn 99")
		if row.Current != ui.CurrentLocation || row.Offscreen || row.Bounds.H <= 0 || row.Bounds.Y < 0 || row.Bounds.Y+row.Bounds.H > height {
			t.Fatalf("first page did not reveal active row: %+v", row)
		}
	})
}

func TestRailWaitsForActiveIDWithoutHidingRows(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		var state messagenav.State
		h := testkit.New(t, func() {
			active := ui.NewAsync(nil, func(ctx context.Context, _ struct{}) (string, error) {
				select {
				case <-ctx.Done():
					return "", ctx.Err()
				case <-release:
					return "99", nil
				}
			})
			messagenav.Rail(&state, railTurns(100), messagenav.Options{ActiveID: active.Get, Height: 96})
		}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
		h.MustFind("Turn 0")
		close(release)
		synctest.Wait()
		h.Frame()
		row := h.MustAccessByRole(ui.RoleButton, "Turn 99")
		if row.Offscreen || row.Current != ui.CurrentLocation {
			t.Fatalf("late active ID was not revealed: %+v", row)
		}
	})
}

func TestRailKeyboardAfterPressedRowRetires(t *testing.T) {
	for _, change := range []string{"remove", "replace"} {
		t.Run(change, func(t *testing.T) {
			entries := []messagenav.Entry{{ID: "a", Label: "First"}, {ID: "b", Label: "Next", Detail: "Next detail"}, {ID: "c", Label: "Last"}}
			source := ui.NewSignalFunc(entries, nil)
			var state messagenav.State
			var jumps []string
			h := testkit.New(t, func() {
				messagenav.Rail(&state, source, messagenav.Options{OnNavigate: func(id string) { jumps = append(jumps, id) }})
			}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
			h.MustClick("First")
			pt := h.MustFind("Last").Center()
			h.Press(pt, 0)
			if change == "remove" {
				entries = entries[:2]
			} else {
				entries[2].Detail = "Updated detail"
			}
			source.Set(entries)
			h.Frame()
			h.Release(pt)
			h.Key(0, ui.KeyDown)
			h.Key(0, ui.KeyEnter)
			if !slices.Equal(jumps, []string{"a", "b", "b"}) || !h.HasText("Next detail") {
				t.Fatalf("retired press affected Down and Enter: jumps=%v texts=%v", jumps, h.Texts())
			}
		})
	}
}

func TestRailActiveIDDoesNotPublishSourceEdits(t *testing.T) {
	for _, surface := range []string{"rail", "navigator"} {
		t.Run(surface, func(t *testing.T) {
			entries := []messagenav.Entry{{ID: "a", Label: "First"}, {ID: "b", Label: "Second", Detail: "Published"}}
			source := ui.NewSignalFunc(entries, nil)
			active := ui.NewSignal("a")
			var state messagenav.NavigatorState
			h := testkit.New(t, func() {
				opts := messagenav.Options{ActiveID: active.Get}
				if surface == "rail" {
					messagenav.Rail(&state.Rail, source, opts)
				} else {
					messagenav.Navigator(&state, source, messagenav.NavigatorOptions{Options: opts})
				}
			}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
			entries[1].Detail = "Edited"
			active.Set("b")
			h.Frame()
			row := h.MustAccessByRole(ui.RoleButton, "Second")
			if row.Current != ui.CurrentLocation || row.Description != " · Published" {
				t.Fatalf("active change must use displayed data: current=%v description=%q", row.Current, row.Description)
			}
			source.Set(entries)
			h.Frame()
			if got := h.MustAccessByRole(ui.RoleButton, "Second").Description; got != " · Edited" {
				t.Fatalf("description after publishing edit = %q", got)
			}
		})
	}
}

func TestRailPreviewRechecksViewport(t *testing.T) {
	for _, change := range []string{"height", "pitch"} {
		t.Run(change, func(t *testing.T) {
			entries := railTurns(12)
			height := ui.NewSignal[float32](144)
			var state messagenav.State
			h := testkit.New(t, func() {
				messagenav.Rail(&state, entries, messagenav.Options{}).Style(s.Height(height.Get))
			}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
			h.MustClick("Turn 6")
			h.MoveTo(ui.Point{X: 380, Y: 210})
			h.Key(0, ui.KeyDown)
			if !h.HasText("Detail 7") {
				t.Fatal("missing initial keyboard preview")
			}
			if change == "height" {
				height.Set(48)
			} else {
				h.SetPreferences(ui.Preferences{Pointer: ui.PointerCoarse, AnyPointer: ui.PointerCoarse})
			}
			h.Frame()
			if !h.MustAccessByRole(ui.RoleList, "").Focused || h.MustFind("Turn 0").Y != 0 {
				t.Fatal("expected focus and scroll position to stay put")
			}
			if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
				t.Fatal("offscreen keyboard preview stayed open")
			}
			h.MustHover("Turn 1")
			h.Advance(140 * time.Millisecond)
			if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
				t.Fatal("hover took precedence over a valid offscreen selection")
			}
			height.Set(144)
			h.SetPreferences(ui.Preferences{})
			h.Frame()
			if !h.HasText("Detail 7") {
				t.Fatalf("preview missing after viewport restored: %v", h.Texts())
			}
		})
	}
}

func TestRailHoverAfterInspectedRowRemoved(t *testing.T) {
	entries := []messagenav.Entry{{ID: "a", Label: "First"}, {ID: "b", Label: "Second", Detail: "Second detail"}, {ID: "c", Label: "Last", Detail: "Last detail"}}
	source := ui.NewSignalFunc(entries, nil)
	var state messagenav.State
	h := testkit.New(t, func() {
		messagenav.Rail(&state, source, messagenav.Options{})
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
	h.MustClick("First")
	h.MoveTo(ui.Point{X: 380, Y: 210})
	h.Key(0, ui.KeyDown)
	if !h.HasText("Second detail") {
		t.Fatal("keyboard preview did not open")
	}
	source.Set([]messagenav.Entry{entries[0], entries[2]})
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("preview survived removal")
	}
	h.MustHover("Last")
	h.Advance(150 * time.Millisecond)
	if !h.HasText("Last detail") {
		t.Fatalf("hover blocked after removal: %v", h.Texts())
	}
}

func TestRailEqualReplacementRevalidatesLiveID(t *testing.T) {
	entries := []messagenav.Entry{{ID: "a", Label: "First"}, {ID: "b", Label: "Second", Detail: "Published"}}
	source := ui.NewSignalFunc(entries, nil)
	var state messagenav.State
	var jumps []string
	h := testkit.New(t, func() {
		messagenav.Rail(&state, source, messagenav.Options{OnNavigate: func(id string) { jumps = append(jumps, id) }})
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
	h.MustClick("First")
	h.Key(0, ui.KeyDown)
	next := slices.Clone(entries)
	source.Set(next)
	h.Frame()
	next[1] = messagenav.Entry{ID: "c", Label: "Replacement"}
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(jumps, []string{"a", "b"}) || !h.HasText("Published") {
		t.Fatalf("Enter on removed ID after equal replacement: jumps=%v texts=%v", jumps, h.Texts())
	}
}

func TestRailGraceRefreshKeepsOriginalDeadline(t *testing.T) {
	entries := []messagenav.Entry{{ID: "", Label: "Start", Detail: "Initial detail"}}
	source := ui.NewSignalFunc(entries, nil)
	var state messagenav.State
	h := testkit.New(t, func() {
		messagenav.Rail(&state, source, messagenav.Options{})
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
	row, ok := h.Find("Start")
	if !ok {
		t.Fatal("missing first tick")
	}
	h.MoveTo(row.Center())
	h.Advance(150 * time.Millisecond)
	if !h.HasText("Initial detail") {
		t.Fatal("hover did not open the first preview")
	}
	h.MoveTo(ui.Point{X: 380, Y: 210})
	h.Frame()
	entries[0].Detail = "Refreshed detail"
	source.Set(entries)
	h.Frame()
	if !h.HasText("Refreshed detail") || h.Timers() != 1 {
		t.Fatalf("refresh during grace: texts=%v timers=%d, want updated preview and one timer", h.Texts(), h.Timers())
	}
	// At 92 ms we are past the original 80 ms grace, but not a restarted one.
	h.Advance(28 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok || h.Timers() != 0 {
		t.Fatalf("source update extended leave grace: tooltip=%v timers=%d", ok, h.Timers())
	}
}

func TestRailSimultaneousActiveAndSource(t *testing.T) {
	entries := railTurns(100)
	source := ui.NewSignalFunc(entries, nil)
	active := ui.NewSignal("0")
	var state messagenav.State
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("Move").OnClick(func() {
				active.Set("1")
				next := slices.Clone(entries)
				next[1], next[99] = next[99], next[1]
				source.Set(next)
			})
			messagenav.Rail(&state, func() []messagenav.Entry { return source.Get() }, messagenav.Options{
				Height: 96, ActiveID: active.Get,
			})
		})
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
	h.MustClick("Move")
	row := h.MustAccessByRole(ui.RoleButton, "Turn 1")
	if row.Offscreen || row.Current != ui.CurrentLocation || row.Bounds.H <= 0 {
		t.Fatalf("active row was not revealed at its new position: %+v", row)
	}
	if _, ok := h.Find("Turn 0"); ok {
		t.Fatal("list still shows old position after moving the active row")
	}
}

func BenchmarkRailSourceAndHover(b *testing.B) {
	for _, n := range []int{100, 10000} {
		for _, op := range []string{"equal", "edit", "active", "hover"} {
			b.Run(fmt.Sprintf("%d/%s", n, op), func(b *testing.B) {
				entries := railTurns(n)
				equivalent := [2][]messagenav.Entry{slices.Clone(entries), entries}
				source := ui.NewSignalFunc(entries, nil)
				active := ui.NewSignal(entries[n-1].ID)
				reads := 0
				var state messagenav.State
				h := testkit.New(b, func() {
					messagenav.Rail(&state, func() []messagenav.Entry {
						reads++
						return source.Get()
					}, messagenav.Options{Height: 144, ActiveID: active.Get})
				}, testkit.WithSize(420, 240))
				points := [2]ui.Point{h.MustFind(entries[n-2].Label).Center(), h.MustFind(entries[n-1].Label).Center()}
				if op == "hover" {
					h.MoveTo(points[1])
					h.Advance(300 * time.Millisecond)
					for i, pt := range points {
						h.MoveTo(pt)
						if !h.HasText(entries[n-2+i].Detail) {
							b.Fatal("missing preview on warm handoff")
						}
					}
				}
				reads = 0
				b.ReportAllocs()
				b.ResetTimer()
				for i := range b.N {
					switch op {
					case "hover":
						h.MoveTo(points[i%2])
					case "active":
						active.Set(entries[n-2+i%2].ID)
						h.Frame()
					case "edit":
						entries[0].Detail = [2]string{"Changed", "Original"}[i%2]
						source.Set(entries)
						h.Frame()
					case "equal":
						source.Set(equivalent[i%2])
						h.Frame()
					}
				}
				b.StopTimer()
				target := entries[n-1-b.N%2]
				switch op {
				case "hover":
					if !h.HasText(target.Detail) {
						b.Fatal("last handoff missed the target")
					}
				case "active":
					if h.MustAccessByRole(ui.RoleButton, target.Label).Current != ui.CurrentLocation {
						b.Fatal("active location did not follow the host")
					}
				case "equal", "edit":
					if reads < b.N {
						b.Fatalf("only %d source reads for %d notifications", reads, b.N)
					}
					h.Scroll(points[1], 0, -float32(n)*44)
					h.Advance(time.Second)
					if got := h.MustAccessByRole(ui.RoleButton, entries[0].Label).Description; got != " · "+entries[0].Detail {
						b.Fatalf("first row after %s updates: got %q, want detail %q", op, got, entries[0].Detail)
					}
				}
			})
		}
	}
}

func TestCollapsedRailCannotNavigate(t *testing.T) {
	height := ui.NewSignal(float32(100))
	jumps := 0
	var state messagenav.State
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("Before")
			messagenav.Rail(&state, railTurns(3), messagenav.Options{
				AvailableHeight: height.Get, OnNavigate: func(string) { jumps++ },
			})
			ui.Button("After")
		})
	}, testkit.WithSize(400, 280), testkit.WithReduceMotion(true))
	h.MustClick("Turn 0")
	height.Set(1)
	h.Frame()
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if jumps != 1 {
		t.Errorf("hidden rail navigated %d times", jumps-1)
	}
	h.MustFocus("Before")
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Error("hidden rail still takes Tab focus")
	}
	height.Set(100)
	h.Frame()
	h.MustClick("Turn 1")
	if jumps != 2 {
		t.Error("unexpected navigation count after restoring height")
	}
}
