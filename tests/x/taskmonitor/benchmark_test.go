package taskmonitor_test

import (
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
)

func BenchmarkPanelUpdate(b *testing.B) {
	for _, mode := range []string{"Elapsed", "Equal", "EqualAnonymous", "Reorder"} {
		b.Run(mode, func(b *testing.B) {
			var st taskmonitor.State
			tasks := make([]taskmonitor.Task, 1000)
			for i := range tasks {
				id := strconv.Itoa(i)
				tasks[i] = taskmonitor.Task{ID: id, Title: id, Status: taskmonitor.TaskStatus(1 + i%5)}
				if mode == "EqualAnonymous" {
					tasks[i].ID = ""
				}
			}
			source := ui.NewSignalFunc(tasks, nil)
			h := testkit.New(b, func() { taskmonitor.Panel(&st, source, taskmonitor.Options{}) }, testkit.WithSize(360, 480), testkit.WithReduceMotion(true))
			h.Frame()
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				i++
				switch mode {
				case "Elapsed":
					tasks[0].Elapsed = []string{"1s", "2s"}[i%2]
				case "Reorder":
					tasks[0].Status = taskmonitor.TaskStatus(1 + i%2)
				}
				source.Set(tasks)
				h.Frame()
			}
		})
	}
}

func TestPanelUpdateReusesStableRows(t *testing.T) {
	var st taskmonitor.State
	tasks := make([]taskmonitor.Task, 100)
	for i := range tasks {
		id := strconv.Itoa(i)
		tasks[i] = taskmonitor.Task{ID: id, Title: id, Status: taskmonitor.TaskCompleted}
	}
	source := ui.NewSignalFunc(tasks, nil)
	h := testkit.New(t, func() { taskmonitor.Panel(&st, source, taskmonitor.Options{}) }, testkit.WithSize(360, 480), testkit.WithReduceMotion(true))
	h.Frame()
	// Even if the host edits its slice in place, a single duration change
	// should allocate less than one object per row.
	i := 0
	allocs := testing.AllocsPerRun(5, func() {
		i++
		tasks[0].Elapsed = []string{"1s", "2s"}[i%2]
		source.Set(tasks)
		h.Frame()
	})
	if allocs >= float64(len(tasks)) {
		t.Errorf("one elapsed update allocated %.0f objects for %d rows", allocs, len(tasks))
	}
	tasks[1].Status = taskmonitor.TaskWaiting
	tasks[1].Title = "New first"
	source.Set(tasks)
	h.Frame()
	first, ok := h.Find("New first")
	prev, found := h.Find("0")
	if !ok || !found || first.Y >= prev.Y || !h.HasText("1s") {
		t.Fatalf("updated row=%v previous=%v", first, prev)
	}
}

func TestPanelEqualNonUniqueSnapshots(t *testing.T) {
	var st taskmonitor.State
	tasks := make([]taskmonitor.Task, 100)
	for i := range tasks {
		tasks[i] = taskmonitor.Task{Title: strconv.Itoa(i), Status: taskmonitor.TaskCompleted}
		if i%2 == 1 {
			tasks[i].ID = "shared"
		}
	}
	source := ui.NewSignalFunc(tasks, nil)
	h := testkit.New(t, func() { taskmonitor.Panel(&st, source, taskmonitor.Options{}) }, testkit.WithSize(360, 480), testkit.WithReduceMotion(true))
	h.Frame()
	copyOfTasks := append([]taskmonitor.Task(nil), tasks...)
	allocs := testing.AllocsPerRun(5, func() {
		source.Set(copyOfTasks)
		h.Frame()
	})
	if allocs >= float64(len(tasks)) {
		t.Fatalf("equal snapshot allocated %.0f objects for %d rows", allocs, len(tasks))
	}
}
