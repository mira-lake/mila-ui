package overlay

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestApplySearchRowFocus(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			tok := theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Tokens()
			var query string
			var rowBounds, inputBounds ui.Rect
			var inputRef, rowRef ui.Handle
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(16).Gap(16).Background(tok.Surface.Canvas).Children(func() {
					row := ui.Row(c).Size(120, 32).Border(theme.BorderWidthBase, tok.Border.Control).Bind(&rowRef)
					row.Children(func() {
						ui.TextInputBase(c, &query).Bind(&inputRef).Fill().FocusRing(false).Label("Search")
					})
					ApplySearchRowFocus(tok, row, tok.Radius.Control)
					ui.ButtonBase(c).Size(120, 24).Label("Results").FocusRing(false)
				})
				rowBounds = rowRef.Bounds(c)
				inputBounds = inputRef.Bounds(c)
			}, 170, 120)
			tt.Frame()
			unfocused := tt.Image()
			wantRow, wantInput := rowBounds, inputBounds
			if err := tt.Click("Search"); err != nil {
				t.Fatal(err)
			}
			tt.Type("query")
			if query != "query" || rowBounds != wantRow || inputBounds != wantInput {
				t.Fatalf("search focus changed text entry or layout: query=%q row=%v input=%v", query, rowBounds, inputBounds)
			}
			focused := tt.Image()
			if err := tt.Click("Results"); err != nil {
				t.Fatal(err)
			}
			blurred := tt.Image()
			// The focus cue paints at the top edge (OLED) or immediately outside
			// it. Input text and the second control never reach this rectangle.
			x := int(wantRow.X + wantRow.W/2)
			y := int(wantRow.Y)
			if mode != theme.AppearanceBlack {
				y -= int(tok.Focus.Offset + 1)
			} else {
				y++
			}
			if focused.RGBAAt(x, y) == blurred.RGBAAt(x, y) || unfocused.RGBAAt(x, y) != blurred.RGBAAt(x, y) {
				t.Fatalf("row edge did not acquire and clear its focus cue at (%d, %d)", x, y)
			}
		})
	}
}

func TestPointerMoved(t *testing.T) {
	for _, tc := range []struct {
		x, y      float32
		tolerance float64
		moved     bool
	}{
		{10, 20, 0, false}, {10.0005, 20, 0, true},
		{10.0005, 20, .001, false}, {9.998, 20, .001, true}, {10, 20.002, .001, true},
	} {
		if got := PointerMoved(tc.x, tc.y, 10, 20, tc.tolerance); got != tc.moved {
			t.Errorf("sample %+v: moved = %v", tc, got)
		}
	}
}

type trackedInputTest struct {
	*ui.Tester
	batch, beforeKey func()
	marks            []bool
	submits, escapes int
	tabs             int
	trackTab         bool
	skipEscape       bool
	text             string
}

func newTrackedInputTest() *trackedInputTest {
	f := &trackedInputTest{}
	f.Tester = ui.NewTester(func(c *ui.Context) {
		if batch := f.batch; batch != nil {
			f.batch = nil
			batch()
		}
		ui.Column(c).ObserveInput(func(ev ui.InputEvent) {
			if fn := f.beforeKey; ev.Kind == ui.InputKeyDown && fn != nil {
				f.beforeKey = nil
				fn()
			}
		}).Children(func() {
			in := ui.TextInputBase(c, &f.text).AutoFocus()
			keys := TrackPreedit(in)
			if !f.skipEscape && keys.Shortcut(in, 0, ui.KeyEscape) {
				f.escapes++
			}
			if f.trackTab && keys.Shortcut(in, 0, ui.KeyTab) {
				f.tabs++
			}
			in.OnTextKey(func(k ui.TextKey) bool {
				marked := keys.Composing(k)
				f.marks = append(f.marks, marked)
				return marked
			}).OnSubmit(func() { f.submits++ })
		})
	}, 240, 80)
	return f
}

func (f *trackedInputTest) betweenBuilds(fn func()) {
	f.batch = fn
	f.Frame()
}

func TestTrackPreeditTextKeys(t *testing.T) {
	for _, k := range []ui.Key{ui.KeyEnter, ui.KeyEscape, ui.KeyTab, ui.KeyUp, ui.KeyDown} {
		f := newTrackedInputTest()
		f.Compose("ni", 2)
		f.Key(ui.Ctrl, k)
		f.betweenBuilds(func() {
			f.Compose("", 0)
			f.Key(ui.Ctrl, k)
			f.Compose("ni", 2)
			f.Key(ui.Ctrl, k)
			f.Type("你")
			f.Key(ui.Ctrl, k)
		})
		if !slices.Equal(f.marks, []bool{true, false, true, false}) || f.text != "你" {
			t.Errorf("key %v: marks=%v text=%q", k, f.marks, f.text)
		}
	}
}

func TestTrackPreeditRawNavigation(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyTab, ui.KeyUp, ui.KeyDown} {
		f := newTrackedInputTest()
		f.betweenBuilds(func() {
			f.beforeKey = func() { f.Compose("ni", 2) }
			f.Key(0, key)
			f.Compose("", 0)
			f.Key(0, key)
		})
		if !slices.Equal(f.marks, []bool{true, false}) {
			t.Errorf("raw key %v: marks=%v", key, f.marks)
		}
	}
}

func TestTrackPreeditCoalescedSubmit(t *testing.T) {
	for _, ordinaryFirst := range []bool{false, true} {
		f := newTrackedInputTest()
		f.betweenBuilds(func() {
			if ordinaryFirst {
				f.Key(0, ui.KeyEnter)
			}
			// Start a composition after Tester's platform filter and before
			// the focused editor sees the unmodified key.
			f.beforeKey = func() { f.Compose("wen", 3) }
			f.Key(0, ui.KeyEnter)
			f.Key(ui.Ctrl, ui.KeyUp)
			f.Type("文")
			if !ordinaryFirst {
				f.Key(0, ui.KeyEnter)
			}
		})
		if f.submits != 1 || f.text != "文" {
			t.Errorf("ordinary first=%t: submits=%d text=%q", ordinaryFirst, f.submits, f.text)
		}
	}
	f := newTrackedInputTest()
	f.betweenBuilds(func() {
		f.beforeKey = func() { f.Compose("ni", 2) }
		f.Key(0, ui.KeyEnter)
		f.Compose("", 0)
		f.Key(0, ui.KeyDown)
	})
	if f.submits != 0 {
		t.Fatal("a navigation key after cancellation submitted the earlier candidate")
	}
	f.Key(0, ui.KeyEnter)
	if f.submits != 1 {
		t.Fatal("ordinary Enter after cancellation did not submit")
	}
}

func TestTrackPreeditRoutedEscapeOrder(t *testing.T) {
	f := newTrackedInputTest()
	f.betweenBuilds(func() {
		f.beforeKey = func() { f.Compose("ni", 2) }
		f.Key(0, ui.KeyEscape)
		f.Type("你")
		f.Key(ui.Shift, ui.KeyEscape)
		f.Key(0, ui.KeyEscape)
	})
	if f.escapes != 1 || f.text != "你" || !slices.Equal(f.marks, []bool{false}) {
		t.Fatalf("escapes=%d text=%q text-key marks=%v", f.escapes, f.text, f.marks)
	}
}

func TestTrackPreeditShortcutOrder(t *testing.T) {
	f := newTrackedInputTest()
	f.trackTab = true
	f.Frame()
	f.betweenBuilds(func() {
		f.Key(0, ui.KeyTab)
		f.beforeKey = func() { f.Compose("ni", 2) }
		f.Key(0, ui.KeyEscape)
		f.Type("你")
		f.Key(0, ui.KeyEscape)
	})
	if f.tabs != 1 || f.escapes != 1 {
		t.Fatalf("ordinary Tab and Escape fired %d and %d times", f.tabs, f.escapes)
	}
}

func TestTrackPreeditRetiredShortcut(t *testing.T) {
	f := newTrackedInputTest()
	f.trackTab = true
	f.Frame()
	f.betweenBuilds(func() {
		f.Key(0, ui.KeyTab)
		f.Key(0, ui.KeyEscape)
		f.skipEscape = true
	})
	f.Frame()
	f.skipEscape = false
	f.Frame()
	f.betweenBuilds(func() {
		f.beforeKey = func() { f.Compose("ni", 2) }
		f.Key(0, ui.KeyEscape)
		f.Compose("", 0)
	})
	if f.tabs != 1 || f.escapes != 0 {
		t.Fatalf("retired shortcut escaped into the new composition: tabs=%d escapes=%d", f.tabs, f.escapes)
	}
	f.Key(0, ui.KeyEscape)
	if f.escapes != 1 {
		t.Fatal("the next ordinary Escape was suppressed")
	}
}

func TestTrackPreeditNativeEditCommand(t *testing.T) {
	f := newTrackedInputTest()
	f.betweenBuilds(func() {
		f.Compose("ni", 2)
		f.Command("selectAll")
		f.Key(ui.Ctrl, ui.KeyUp)
	})
	if f.text != "ni" || !slices.Equal(f.marks, []bool{false}) {
		t.Fatalf("edit command left text=%q, marks=%v", f.text, f.marks)
	}
}

func TestPreedit(t *testing.T) {
	var draft string
	active := false
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.TextInputBase(c, &draft).AutoFocus().OnTextKey(func(chord ui.TextKey) bool {
			calls++
			// Use a live editor event for each key shape. Tester routes
			// unmodified keys to the input method while a candidate is active.
			enter := chord
			enter.Mods = 0
			escape := enter
			escape.Key = ui.KeyEscape
			shiftEscape := escape
			shiftEscape.Mods = ui.Shift
			_, live := any(chord).(interface{ Composing() bool })
			for _, snapshot := range []Preedit{false, true} {
				want := bool(snapshot)
				if live {
					want = active
				}
				pending := snapshot.Enter(enter)
				if TakePreeditSubmit(&pending) != want || TakePreeditSubmit(&pending) {
					t.Errorf("active=%t snapshot=%t: Enter suppression should be %t, then false", active, snapshot, want)
				}
				if got := snapshot.Enter(chord); got != want {
					t.Errorf("active=%t snapshot=%t: Ctrl+Enter = %t, want %t", active, snapshot, got, want)
				}
				if got := snapshot.Escape(escape); got != want {
					t.Errorf("active=%t snapshot=%t: Escape = %t, want %t", active, snapshot, got, want)
				}
				if snapshot.Escape(enter) || snapshot.Escape(shiftEscape) || snapshot.Enter(escape) {
					t.Error("preedit matched a different key or modified Escape")
				}
			}
			return true
		})
	}, 240, 80)
	tt.Key(ui.Ctrl, ui.KeyEnter)
	active = true
	tt.Compose("ni", 2)
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if calls != 2 {
		t.Fatalf("received %d text keys, want 2", calls)
	}
}

func TestTrackPreeditOnFrame(t *testing.T) {
	var value string
	var seen, keys []bool
	tt := ui.NewTester(func(c *ui.Context) {
		frame := ui.Row(c)
		frame.Children(func() {
			field := ui.TextInputBase(c, &value).AutoFocus()
			tracker := TrackPreeditOn(field, frame, func(ev ui.InputEvent, marked bool) {
				if ev.Kind == ui.InputKeyDown {
					seen = append(seen, marked)
				}
			})
			field.ObserveInput(func(ui.InputEvent) {}).OnTextKey(func(k ui.TextKey) bool {
				keys = append(keys, tracker.Composing(k))
				return true
			})
		})
	}, 240, 80)
	tt.Compose("ni", 2)
	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Command("selectAll")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if want := []bool{true, false}; !slices.Equal(seen, want) || !slices.Equal(keys, want) || value != "ni" {
		t.Fatalf("surface marks=%v key marks=%v text=%q", seen, keys, value)
	}
}

func TestPendingShortcutReadsBothQueues(t *testing.T) {
	p := PreeditTracker{
		pressed: []preeditPress{{preeditChord{ui.Shift, ui.KeyUp}, true}},
		waiting: []preeditPress{{preeditChord{0, ui.KeyDown}, false}},
	}
	for range 2 {
		if !p.PendingShortcut(ui.Shift, ui.KeyUp) || !p.PendingShortcut(0, ui.KeyDown) ||
			p.PendingShortcut(0, ui.KeyUp) || p.PendingShortcut(ui.Ctrl, ui.KeyDown) {
			t.Fatal("pending shortcut lookup changed or mismatched a chord")
		}
	}
}

func TestTextKeyComposingState(t *testing.T) {
	var text string
	type state struct{ marked, live bool }
	var got []state
	var snapshot bool
	tt := ui.NewTester(func(c *ui.Context) {
		ui.TextInputBase(c, &text).AutoFocus().OnTextKey(func(k ui.TextKey) bool {
			marked, live := TextKeyComposingState(k, snapshot)
			got = append(got, state{marked, live})
			return true
		})
	}, 240, 80)
	tt.Compose("ni", 2)
	tt.Key(ui.Ctrl, ui.KeyUp)
	snapshot = true
	tt.Compose("", 0)
	tt.Key(ui.Ctrl, ui.KeyUp)
	_, live := any(ui.TextKey{}).(interface{ Composing() bool })
	want := []state{{live, live}, {!live, live}}
	if !slices.Equal(got, want) {
		t.Fatalf("states = %v, want %v", got, want)
	}
}

func TestTrackEditSourceOn(t *testing.T) {
	var text string
	var observed, changes []bool
	tt := ui.NewTester(func(c *ui.Context) {
		wrap := ui.Row(c)
		wrap.Children(func() {
			field := ui.TextInputBase(c, &text).AutoFocus()
			src := TrackEditSourceOn(field, wrap, func(ev ui.InputEvent, _, direct bool) {
				if ev.Kind == ui.InputText {
					observed = append(observed, direct)
				}
			})
			field.OnChange(func() {
				changes = append(changes, src.ConsumeDirectChar())
			})
		})
	}, 240, 80)

	tt.Type("/")
	tt.Type("ab")
	tt.Compose("a", 1)
	tt.Compose("", 0)
	tt.Frame()
	tt.Type("/")
	tt.SetClipboard("/")
	tt.Command("paste")
	tt.Command("pasteAndMatchStyle")
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Type("x")

	if want := []bool{true, false, false, true}; !slices.Equal(observed, want) {
		t.Errorf("text sources %v, want %v", observed, want)
	}
	if want := []bool{true, false, false, false, false, false, true}; !slices.Equal(changes, want) {
		t.Errorf("change sources %v, want %v (text %q)", changes, want, text)
	}
}

func TestEditSourceAfterCompositionEnd(t *testing.T) {
	for _, tc := range []struct {
		boundary string
		direct   bool
	}{
		{"same batch", false}, {"intervening change", false}, {"duplicate end", false},
		{"pointer", true}, {"key", true}, {"command", true}, {"focus", true},
		{"disabled", true}, {"remount", true}, {"native mark", true},
	} {
		t.Run(tc.boundary, func(t *testing.T) {
			var text string
			var observed, changes []bool
			var batch func()
			var unmounted, disabled, skipObserver bool
			tt := ui.NewTester(func(c *ui.Context) {
				if fn := batch; fn != nil {
					batch = nil
					fn()
				}
				if unmounted {
					return
				}
				field := ui.TextInputBase(c, &text).Label("Path").Disabled(disabled)
				if !disabled {
					field.Focus()
				}
				src := TrackEditSourceOn(field, field, func(ev ui.InputEvent, _, direct bool) {
					if ev.Kind == ui.InputText {
						observed = append(observed, direct)
					}
				})
				if skipObserver {
					field.ObserveInput(nil)
				}
				field.OnChange(func() { changes = append(changes, src.ConsumeDirectChar()) })
			}, 240, 80)
			end := func() {
				tt.Compose("a", 1)
				tt.Compose("", 0)
			}
			batch = func() {
				if tc.boundary == "intervening change" {
					tt.Type("x")
				}
				end()
				if tc.boundary == "same batch" {
					tt.Type("/")
				}
			}
			tt.Frame()
			switch tc.boundary {
			case "intervening change":
				// OnChange for the earlier edit runs after the mark has ended.
				if len(changes) != 1 {
					t.Fatalf("expected one change before the commit, got %v", changes)
				}
			case "duplicate end":
				tt.Compose("", 0)
			case "pointer":
				if err := tt.Click("Path"); err != nil {
					t.Fatal(err)
				}
			case "key":
				tt.Key(0, ui.KeyEnd)
			case "command":
				tt.Command("copy")
			case "focus":
				tt.SetFocused(false)
				tt.SetFocused(true)
			case "disabled":
				disabled = true
				tt.Frame()
				disabled = false
				tt.Frame()
			case "remount":
				unmounted = true
				tt.Frame()
				unmounted = false
				tt.Frame()
			case "native mark":
				// A new native mark can arrive while another observer owns the surface.
				skipObserver = true
				tt.Frame()
				end()
				skipObserver = false
				tt.Frame()
			}
			if tc.boundary != "same batch" {
				observed, changes = nil, nil
				tt.Type("/")
			}
			want := []bool{tc.direct}
			if !slices.Equal(observed, want) || !slices.Equal(changes, want) {
				t.Fatalf("text sources %v, change sources %v, want %v", observed, changes, want)
			}
		})
	}
}
