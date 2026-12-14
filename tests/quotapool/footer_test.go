package quotapool_test

import (
	"reflect"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/quotapool"
)

func TestFooterEditsSurvivePoolUpdates(t *testing.T) {
	for _, layout := range []string{"detail", "rail"} {
		t.Run(layout, func(t *testing.T) {
			p := quotapool.Pool{ID: "one", Label: "Reserve", Primary: 75}
			data := ui.NewSignalFunc(p, nil)
			draft := ui.NewSignal("orbit")
			var input *ui.TextInputElement
			builds := 0
			footer := func(pool ui.Reader[quotapool.Pool]) {
				builds++
				ui.Text(func() string {
					p := pool.Get()
					if p.Refreshing {
						return "Syncing"
					}
					return "Current " + strconv.Itoa(int(p.Primary))
				})
				input = ui.TextInput(draft)
				input.Label("Note").Style(s.Width(s.Fill))
			}
			var state quotapool.RailState
			tt := testkit.New(t, func() {
				if layout == "rail" {
					quotapool.Rail(&state, func() []quotapool.Pool { return []quotapool.Pool{data.Get()} }, quotapool.RailOptions{RenderCardFooter: footer})
				} else {
					quotapool.DetailCard(data.Get, quotapool.DetailCardOptions{RenderFooter: footer})
				}
			}, testkit.WithSize(540, 440), testkit.WithReduceMotion(true))
			if layout == "rail" {
				clickPool(t, tt, p.Label)
			}
			tt.MustFocus("Note")
			if !tt.HasText("Current 75") {
				t.Fatal("missing initial footer reading")
			}
			original := input
			input.SetTextSelection(1, 4)
			tt.Type("A")
			if draft.Peek() != "oAt" {
				t.Fatalf("initial edit got %q", draft.Peek())
			}
			input.SetTextSelection(1, 2)
			p.Primary = 32
			data.Set(p)
			tt.Frame()
			if !tt.HasText("Current 32") {
				t.Fatal("stale primary in footer")
			}
			a, b := input.TextSelection()
			if a != 1 || b != 2 || !tt.Focused("Note") || original != input || !original.Valid() {
				t.Errorf("reading changed editor: selection=(%d,%d) focused=%t same=%t", a, b, tt.Focused("Note"), original == input)
			}
			tt.Key(ui.Cmd, ui.KeyZ)
			if draft.Peek() != "orbit" {
				t.Errorf("undo lost edit history, got %q", draft.Peek())
			}
			input.SetTextSelection(1, 1)
			tt.Compose("ni", 1)
			if !input.Composing() {
				t.Fatal("preedit did not start")
			}
			p.Refreshing = true
			data.Set(p)
			tt.Frame()
			if !tt.HasText("Syncing") {
				t.Fatal("stale refresh state in footer")
			}
			if !input.Composing() || !tt.Focused("Note") || input != original || builds != 1 {
				t.Errorf("refresh replaced composing footer: builds=%d composing=%t focused=%t", builds, input.Composing(), tt.Focused("Note"))
			}
			assertMarked := func(want string, caret int) {
				t.Helper()
				client := tt.TextInputState().Client
				if client == nil {
					t.Fatal("missing text client")
				}
				mark, ok := client.MarkedRange()
				text, _ := client.TextForRange(mark)
				if !ok || text != want || mark.Start != 1 || client.Selection().Caret() != 1+caret || draft.Peek() != "orbit" {
					t.Fatalf("preedit=%q range=%v caret=%d draft=%q", text, mark, client.Selection().Caret(), draft.Peek())
				}
			}
			assertMarked("ni", 1)
			tt.Compose("ning", 3)
			p.Primary = 64
			data.Set(p)
			tt.Frame()
			assertMarked("ning", 3)
			tt.Key(0, ui.KeyEscape)
			if !tt.Focused("Note") || layout == "rail" && state.OpenID() != p.ID {
				t.Fatal("dialog consumed Escape during composition")
			}
			tt.Compose("ning", 4)
			tt.Type("宁")
			if draft.Peek() != "o宁rbit" {
				t.Fatalf("composition committed at the wrong caret: %q", draft.Peek())
			}
			if layout == "rail" {
				tt.Key(0, ui.KeyEscape)
				if state.OpenID() != "" || !tt.Focused("Reserve") {
					t.Fatal("Escape did not return to the trigger after commit")
				}
			}
		})
	}
}

func TestFooterReaderLifetimeAndIsolation(t *testing.T) {
	for _, layout := range []string{"detail", "rail"} {
		t.Run(layout, func(t *testing.T) {
			p := samplePools()[0]
			icon := *p.Icon
			p.Icon = &icon
			other := samplePools()[1]
			data := ui.NewSignalFunc(p, nil)
			var reader ui.Reader[quotapool.Pool]
			var button ui.Element
			var clicked quotapool.Pool
			var built, retired int
			makeBuilder := func(label string) func(ui.Reader[quotapool.Pool]) {
				return func(pool ui.Reader[quotapool.Pool]) {
					built++
					reader = pool
					ui.OnCleanup(func() { retired++ })
					ui.Text(func() string {
						value := pool.Get()
						if len(value.Groups) == 0 {
							return ""
						}
						w := value.Groups[0].Windows[0]
						return label + " " + value.Label + " " + strconv.Itoa(int(w.Remaining)) + " " + strconv.Itoa(int(*w.Elapsed))
					})
					button = ui.Button("Read current").OnClick(func() { clicked = pool.Peek() })
				}
			}
			slotKind := ui.NewSignal(0)
			var st quotapool.RailState
			tt := testkit.New(t, func() {
				ui.DynamicOn(slotKind.Get, func(kind int) {
					var render func(ui.Reader[quotapool.Pool])
					switch kind {
					case 0:
						render = makeBuilder("First")
					case 1:
						render = makeBuilder("Second")
					}
					if layout == "rail" {
						quotapool.Rail(&st, func() []quotapool.Pool { return []quotapool.Pool{data.Get(), other} }, quotapool.RailOptions{RenderCardFooter: render})
					} else {
						quotapool.DetailCard(data.Get, quotapool.DetailCardOptions{RenderFooter: render})
					}
				})
			}, testkit.WithSize(620, 580), testkit.WithReduceMotion(true))
			if layout == "rail" {
				clickPool(t, tt, p.Label)
			}
			if !tt.HasText("First Aurora 74 42") || built != 1 {
				t.Fatal("initial builder missing")
			}
			// The host may retain and modify a nested read without changing later
			// reads, incoming telemetry, or the next host callback.
			held := reader.Peek()
			for _, result := range []quotapool.Pool{reader.Get(), reader.Peek()} {
				if result.Icon == p.Icon || result.Icon == held.Icon || result.Groups[0].Windows[0].Elapsed == held.Groups[0].Windows[0].Elapsed {
					t.Fatal("reader returned borrowed pointers")
				}
				*result.Icon = ui.SVG{}
				result.Groups[0].Title = "Changed"
				result.Groups[0].Windows[0].Remaining = 43
				*result.Groups[0].Windows[0].Elapsed = 71
				if !reflect.DeepEqual(reader.Peek(), held) || !reflect.DeepEqual(p, held) {
					t.Fatal("mutating a read changed its source")
				}
			}
			// Mutating shared input in place only publishes on notification.
			*p.Icon = *other.Icon
			p.Groups[0].Windows[0].Remaining = 33
			*p.Groups[0].Windows[0].Elapsed = 89
			if !reflect.DeepEqual(held, reader.Peek()) {
				t.Fatal("incoming slice aliases changed the published snapshot")
			}
			data.Notify()
			tt.Frame()
			tt.MustClick("Read current")
			if held.Groups[0].Windows[0].Remaining != 74 || *held.Groups[0].Windows[0].Elapsed != 42 || *held.Icon == *p.Icon {
				t.Fatal("retained read followed a later publication")
			}
			if !tt.HasText("First Aurora 33 89") || !reflect.DeepEqual(clicked, p) || built != 1 || retired != 0 {
				t.Fatal("notification did not update mounted bindings and callbacks in place")
			}

			replace := func(change func(), want string) {
				t.Helper()
				previous, oldButton, oldCount := reader, button, retired
				change()
				tt.Frame()
				if oldButton.Valid() || retired != oldCount+1 || !reflect.DeepEqual(previous.Peek(), quotapool.Pool{}) {
					t.Fatalf("footer retained after replacement, old button valid=%t retired=%d", oldButton.Valid(), retired)
				}
				if want != "" {
					if !tt.HasText(want) || !button.Valid() || reader == previous {
						t.Fatalf("replacement did not mount %q", want)
					}
				} else if tt.HasText("Read current") {
					t.Fatal("nil builder kept the old footer")
				}
			}
			replace(func() {
				slotKind.Set(1)
				if layout == "rail" {
					tt.Frame()
					st.Open(p.ID)
				}
			}, "Second Aurora 33 89")
			replace(func() {
				if layout == "rail" {
					st.Open(other.ID)
				} else {
					data.Set(other)
				}
			}, "Second Beacon 8 42")
			tt.MustClick("Read current")
			if !reflect.DeepEqual(clicked, other) {
				t.Fatal("footer callback retained the previous pool")
			}
			replace(func() {
				slotKind.Set(2)
				if layout == "rail" {
					tt.Frame()
					st.Open(other.ID)
				}
			}, "")
			if retired != 3 || built != 3 {
				t.Fatalf("lifetime mismatch: built=%d retired=%d", built, retired)
			}
		})
	}
}
