package readers

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/egoist/mygo/ui"
)

func TestWatchSnapshotAsyncAndCleanup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ui.TakeTurn(t)
		type item struct {
			ID    int
			Label string
		}
		type change struct{ next, previous item }
		var changes []change
		var retired []int
		key := ui.NewSignal(1)
		side := ui.NewSignal(0)
		release := make(chan struct{})
		tt := ui.NewTester(func() {
			loaded := ui.NewAsync(key.Get, func(_ context.Context, id int) (item, error) {
				<-release
				return item{id, "ready"}, nil
			})
			WatchSnapshot(loaded.Get, func(next, previous item) {
				side.Get()
				changes = append(changes, change{next, previous})
				ui.OnCleanup(func() { retired = append(retired, next.ID) })
			})
		}, 80, 80)
		defer tt.Close()
		synctest.Wait()
		tt.Frame()
		if len(changes) != 0 {
			t.Fatal("pending input published a zero value")
		}
		close(release)
		synctest.Wait()
		tt.Frame()
		side.Set(1)
		tt.Frame()
		key.Set(2)
		tt.Frame()
		synctest.Wait()
		tt.Frame()
		first, second := item{1, "ready"}, item{2, "ready"}
		if !slices.Equal(changes, []change{{first, item{}}, {second, first}}) || !slices.Equal(retired, []int{1}) {
			t.Fatalf("changes %v, retired %v", changes, retired)
		}
	})
}

func TestWatchSnapshotDeduplicatesBeforeApply(t *testing.T) {
	ui.TakeTurn(t)
	type selection struct{ ID int }
	source := ui.NewSignal(0)
	other := ui.NewSignal(0)
	var reads int
	var seen [][2]int
	tt := ui.NewTester(func() {
		WatchSnapshot(func() selection {
			reads++
			return selection{source.Get() / 2}
		}, func(next, previous selection) {
			other.Get()
			seen = append(seen, [2]int{next.ID, previous.ID})
		})
	}, 80, 80)
	t.Cleanup(tt.Close)
	tt.Frame()
	other.Set(1)
	tt.Frame()
	for i := 1; i <= 4; i++ {
		source.Set(i)
		tt.Frame()
	}
	if reads != 5 || !slices.Equal(seen, [][2]int{{0, 0}, {1, 0}, {2, 1}}) {
		t.Fatalf("reads %d, applied %v", reads, seen)
	}
}
