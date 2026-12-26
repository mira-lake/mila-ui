package todo_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/todo"
)

func mountRefresh(tb testing.TB, rail bool, n int, change string) func() {
	items := make([]todo.Item, n)
	for i := range items {
		items[i] = todo.Item{ID: fmt.Sprint(i), Title: "Task"}
	}
	src := ui.NewSignalFunc(items, nil)
	h := testkit.New(tb, func() {
		if rail {
			todo.Rail(src)
		} else {
			todo.Popover(todo.NewState(), src, todo.Options{})
		}
	}, testkit.WithSize(500, 80), testkit.WithReduceMotion(true))
	h.Frame()
	h.Frame()
	return func() {
		switch change {
		case "detail":
			if items[0].Detail == "" {
				items[0].Detail = "Updated"
			} else {
				items[0].Detail = ""
			}
		case "status":
			items[0].Status ^= todo.Completed
		}
		src.Set(items)
		h.Frame()
	}
}

func TestDetailRefreshAllocations(t *testing.T) {
	for _, rail := range []bool{false, true} {
		t.Run(fmt.Sprintf("rail=%t", rail), func(t *testing.T) {
			const n = 500
			if got := testing.AllocsPerRun(5, mountRefresh(t, rail, n, "detail")); got >= n {
				t.Fatalf("detail refresh allocated %v objects for %d items", got, n)
			}
		})
	}
}

func BenchmarkRefresh(b *testing.B) {
	for _, name := range []string{"closed", "rail"} {
		n := 1000
		if name == "rail" {
			n = 100
		}
		for _, change := range []string{"detail", "equal", "status"} {
			b.Run(name+"/"+change, func(b *testing.B) {
				step := mountRefresh(b, name == "rail", n, change)
				b.ReportAllocs()
				for b.Loop() {
					step()
				}
			})
		}
	}
}

func BenchmarkRefreshRailBreathing(b *testing.B) {
	for _, n := range []int{1, 100} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			items := make([]todo.Item, n)
			for i := range items {
				items[i] = todo.Item{ID: fmt.Sprint(i), Status: todo.InProgress}
			}
			h := testkit.New(b, func() { todo.Rail(items) }, testkit.WithSize(500, 80))
			h.Advance(time.Second)
			b.ReportAllocs()
			for b.Loop() {
				h.Advance(time.Second / 30)
			}
			b.ReportMetric(float64(h.Timers()), "timers")
		})
	}
}
