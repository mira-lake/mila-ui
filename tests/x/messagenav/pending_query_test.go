package messagenav_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/messagenav"
)

func TestPendingIndexRejectsOldQuery(t *testing.T) {
	lookup := sampleLookup{
		{ID: "one", Label: "First prompt", Round: 1},
		{ID: "twelve", Label: "Twelfth prompt", Round: 12},
	}
	index := func(keys ...uint64) messagenav.EntryIndex {
		return messagenav.EntryIndex{
			Keys: keys, Lookup: lookup, IndexedTurns: 2, MaxRound: 12,
		}
	}
	for _, mode := range []string{
		"enter", "reduced", "down", "row", "host", "refresh", "ready",
	} {
		t.Run(mode, func(t *testing.T) {
			var st messagenav.NavigatorState
			var src *ui.AsyncSource[messagenav.EntryIndex]
			var ids []string
			requested := false
			refreshed := ui.NewSignal(false)
			h := testkit.New(t, func() {
				pending, s := ui.NewAsyncSource[messagenav.EntryIndex]()
				src = s
				messagenav.IndexedNavigator(&st, func(q messagenav.IndexQuery) messagenav.EntryIndex {
					if refreshed.Get() {
						if q.Round == 1 {
							requested = true
							return pending.Get()
						}
						return index(20)
					}
					switch q.Round {
					case 1:
						return index(10)
					case 12:
						requested = true
						return pending.Get()
					}
					return index(10, 20)
				}, messagenav.NavigatorOptions{Options: messagenav.Options{
					OnNavigate: func(id string) {
						ids = append(ids, id)
					},
				}})
			}, testkit.WithSize(900, 700),
				testkit.WithReduceMotion(mode != "enter"))
			h.SetLocale("en")
			h.MustClick("Open turn directory")
			h.SettleFrames(20)
			h.Type("#1")
			if st.Directory.Query() != "#1" || !h.HasText("1 match") {
				t.Fatal("bad #1 projection")
			}
			if mode == "refresh" {
				refreshed.Set(true)
			} else if mode == "host" {
				st.Directory.SetQuery("#12")
			} else {
				h.Type("2")
			}
			h.Frame()
			field := h.MustAccessByRole(ui.RoleTextField, "Search conversation")
			want := "#12"
			if mode == "refresh" {
				want = "#1"
			}
			if !field.Focused || field.Value != want ||
				!requested || st.Directory.Query() != want || len(ids) != 0 {
				t.Fatalf("bad setup for query %q", want)
			}
			if mode == "ready" {
				src.Resolve(index(20))
				h.Frame()
			}
			switch mode {
			case "row":
				// The rail also exposes the same ID.
				// Click only the wide directory row.
				var row ui.Rect
				for _, n := range h.AccessAll() {
					if n.Role == ui.RoleButton &&
						n.Name == "First prompt" &&
						n.Bounds.W > field.Bounds.W {
						row = n.Bounds
					}
				}
				if row.W == 0 {
					t.Fatal("missing directory row")
				}
				t.Logf("row=%v", row)
				h.ClickAt(row.Center())
			case "down":
				h.Key(0, ui.KeyDown)
			default:
				h.Key(0, ui.KeyEnter)
			}
			t.Logf("q=%q ids=%q open=%t",
				st.Directory.Query(), ids, st.Open())
			if mode == "ready" {
				if len(ids) != 1 || ids[0] != "twelve" || st.Open() {
					t.Fatal("wrong ready result")
				}
			} else if len(ids) != 0 || !st.Open() {
				t.Error("activated while waiting")
			}
		})
	}
}
