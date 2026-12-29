package codechrome

import (
	"runtime"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCompositionGuardDeferredLocaleDuringIME(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("hello")}
	var guard CompositionGuard
	guard.Reset(st.Buffer)
	var applied *ui.Signal[string]
	var composeStarts int
	var changes []string

	var editorEl ui.Element
	var mounts int
	tt := newChromeTester(t, 480, 200, theme.AppearanceLight, func() {
		c := ui.Current()
		applied = guard.DeferredLocale(c)
		mount.KeyedString(applied.Get, func(_ string) {
			mounts++
			ui.Column().Style(s.Size(s.Fill)).Children(func() {
				editorEl = ui.Untrack(func() ui.Element {
					return editor.View(&st).Style(s.Size(s.Fill))
				})
				guard.WatchCode(&st, editorEl, func() {
					composeStarts++
				}, func(buf *editor.Buffer, edited bool) {
					if edited {
						changes = append(changes, buf.String())
					}
				})
			})
		})
	})
	tt.SetLocale("en")
	tt.Frame()
	if applied.Peek() != "en" {
		t.Fatalf("initial deferred locale = %q, want en", applied.Peek())
	}

	// Idle locale change applies immediately.
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if applied.Peek() != "zh-Hans" {
		t.Fatalf("idle locale update = %q, want zh-Hans", applied.Peek())
	}

	// Focus editor and start IME composition.
	st.Select(5, 5)
	tt.ClickAt(editorEl.Bounds().Center())
	tt.Frame()
	tt.Compose("ni", 2)
	tt.Frame()
	if !guard.Active() {
		t.Fatal("expected CompositionGuard.Active() while composing")
	}
	if composeStarts != 1 {
		t.Fatalf("composeStarts = %d, want 1", composeStarts)
	}
	if len(changes) != 0 {
		t.Fatalf("mid-composition fired onChange: %v", changes)
	}

	// Locale changes during active IME composition must stay deferred without remounting.
	mountsBefore := mounts
	tt.SetLocale("en")
	tt.Frame()
	if applied.Peek() != "zh-Hans" || mounts != mountsBefore {
		t.Fatalf("locale changed mid-composition: applied=%q mounts=%d (want zh-Hans, %d)", applied.Peek(), mounts, mountsBefore)
	}

	// Committing text ends composition, publishes final text once, and flushes deferred locale.
	tt.Type("你")
	tt.Frame()
	tt.Frame()
	if guard.Active() {
		t.Fatal("CompositionGuard remained active after commit")
	}
	if applied.Peek() != "en" || mounts != mountsBefore+1 {
		t.Fatalf("deferred locale did not flush after composition end: applied=%q mounts=%d (want en, %d)", applied.Peek(), mounts, mountsBefore+1)
	}
	if len(changes) != 1 || changes[0] != "hello你" {
		t.Fatalf("committed changes = %v, want [hello你]", changes)
	}
}

func TestCompositionGuardDiscardSyncAndReset(t *testing.T) {
	buf := editor.NewBuffer("alpha")
	st := editor.State{Buffer: buf}
	var guard CompositionGuard
	guard.Reset(buf)
	if guard.Buffer() != buf || guard.Active() {
		t.Fatalf("unexpected initial state: buf=%p active=%v", guard.Buffer(), guard.Active())
	}

	var changeCount int
	show := ui.NewSignal(true)
	var editorEl ui.Element
	tt := newChromeTester(t, 480, 200, theme.AppearanceLight, func() {
		ui.Show(show, func() {
			editorEl = editor.View(&st).Style(s.Size(s.Fill))
			guard.WatchCode(&st, editorEl, nil, func(_ *editor.Buffer, _ bool) {
				changeCount++
			})
		})
	})
	tt.Frame()
	tt.ClickAt(editorEl.Bounds().Center())
	tt.Frame()

	// Unmount while composition is active, then discard uncommitted mark.
	tt.Compose("zz", 2)
	tt.Frame()
	if !guard.Active() {
		t.Fatal("expected active composition before unmount")
	}
	show.Set(false)
	tt.Frame()
	guard.DiscardComposition(nil, nil)
	if guard.Active() {
		t.Fatal("DiscardComposition left active mark")
	}
	if got := buf.String(); got != "alpha" {
		t.Fatalf("DiscardComposition left provisional text %q, want alpha", got)
	}

	// SyncBuffer suppresses re-publishing an already-accounted version.
	buf.Set("alpha!")
	guard.SyncBuffer(buf)
	before := changeCount
	show.Set(true)
	tt.Frame()
	if changeCount != before {
		t.Fatalf("SyncBuffer failed to suppress duplicate publish: before=%d after=%d", before, changeCount)
	}

	// ClearComposition and Reset(nil) handle active/nil states cleanly.
	guard.marked = &editorComposition{state: &st, buffer: buf, before: buf.Snapshot()}
	guard.ClearComposition()
	if guard.Active() {
		t.Fatal("ClearComposition did not clear mark")
	}
	guard.Reset(nil)
	if guard.Buffer() != nil || guard.Active() {
		t.Fatalf("Reset(nil) left state: buf=%p active=%v", guard.Buffer(), guard.Active())
	}
}

func TestDiscardCompositionOnlyUndoesThePendingEdit(t *testing.T) {
	for _, step := range []string{"first", "updated", "undone"} {
		undone := step == "undone"
		buffer := editor.NewBuffer("")
		buffer.Set("kept")
		before := buffer.Snapshot()
		mark := &editorComposition{state: &editor.State{Buffer: buffer}, buffer: buffer, before: before}
		buffer.Edit(editor.Edit{Start: 4, End: 4, Text: "文"})
		if step == "updated" {
			buffer.EditJoined(editor.Edit{Start: 4, End: 7, Text: "字"})
		}
		mark.version = buffer.Version()
		markedText := buffer.String()
		state := CompositionGuard{lastBuf: buffer, marked: mark}
		if undone && (!buffer.Undo() || !buffer.CanRedo()) {
			t.Fatal("missing composition redo step")
		}
		state.DiscardComposition(nil, nil)
		if state.marked != nil || state.lastVer != buffer.Version() || buffer.String() != "kept" {
			t.Fatalf("step=%s, text=%q, version=%d, marked=%v", step, buffer.String(), state.lastVer, state.marked != nil)
		}
		if !buffer.Redo() || buffer.String() != markedText {
			t.Fatalf("step=%s, redo restored %q", step, buffer.String())
		}
	}
}

func TestCompositionGuardResetPreservesGenerationAcrossStaleCleanup(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("hello")}
	var guard CompositionGuard
	guard.SyncBuffer(st.Buffer)

	showOld := ui.NewSignal(true)
	showNew := ui.NewSignal(false)
	var appliedNew *ui.Signal[string]
	var editorEl ui.Element

	tt := newChromeTester(t, 480, 200, theme.AppearanceLight, func() {
		c := ui.Current()
		ui.Show(showOld, func() {
			_ = guard.DeferredLocale(c)
		})
		ui.Show(showNew, func() {
			appliedNew = guard.DeferredLocale(c)
			mount.KeyedString(appliedNew.Get, func(_ string) {
				ui.Column().Style(s.Size(s.Fill)).Children(func() {
					editorEl = ui.Untrack(func() ui.Element {
						return editor.View(&st).Style(s.Size(s.Fill))
					})
					guard.WatchCode(&st, editorEl, nil, nil)
				})
			})
		})
	})
	tt.SetLocale("en")
	tt.Frame()

	// Reset and mount a new scope before the old scope's OnCleanup runs.
	guard.Reset(st.Buffer)
	showNew.Set(true)
	tt.Frame()

	// Unmounting the pre-Reset scope must not clear the post-Reset callback.
	showOld.Set(false)
	tt.Frame()
	if guard.onCompositionEnd == nil {
		t.Fatal("stale pre-Reset cleanup cleared post-Reset onCompositionEnd callback")
	}

	// Verify deferred locale still flushes when IME composition ends in the new scope.
	st.Select(5, 5)
	tt.ClickAt(editorEl.Bounds().Center())
	tt.Frame()
	tt.Compose("ni", 2)
	tt.Frame()
	if !guard.Active() {
		t.Fatal("expected active IME composition on post-Reset scope")
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if appliedNew.Peek() != "en" {
		t.Fatalf("locale updated mid-composition: got %q, want en", appliedNew.Peek())
	}
	tt.Type("你")
	tt.Frame()
	tt.Frame()
	if appliedNew.Peek() != "zh-Hans" {
		t.Fatalf("post-Reset DeferredLocale did not flush after composition end: got %q, want zh-Hans", appliedNew.Peek())
	}
}

func TestCompositionEndComparesEqualLengthSnapshots(t *testing.T) {
	ui.TakeTurn(t)
	const size = 1 << 20
	for _, changed := range []bool{false, true} {
		buf := editor.NewBuffer(strings.Repeat("a", size))
		before := buf.Snapshot()
		buf.Edit(editor.Edit{Start: size - 1, End: size, Text: "b"})
		if !changed {
			buf.Undo()
		}
		st := editor.State{Buffer: buf}
		g := CompositionGuard{marked: &editorComposition{state: &st, buffer: buf, before: before, ending: true}}
		called := false
		var start, end runtime.MemStats
		tt := ui.NewTester(func() {
			g.WatchComposition(&st, ui.Box(), nil, func(edited bool) {
				runtime.ReadMemStats(&end)
				called = true
				if edited != changed {
					t.Errorf("edited=%v, want %v", edited, changed)
				}
			})
			runtime.ReadMemStats(&start)
		}, 80, 40)
		tt.Frame()
		tt.Close()
		if !called {
			t.Fatal("missing composition end")
		}
		if n := end.TotalAlloc - start.TotalAlloc; n >= size {
			t.Errorf("comparing %d bytes allocated %d bytes", size, n)
		}
	}
}

func TestCompositionGuardOnStartReentrancy(t *testing.T) {
	t.Run("clear-composition", func(t *testing.T) {
		st := editor.State{Buffer: editor.NewBuffer("hello")}
		var guard CompositionGuard
		guard.Reset(st.Buffer)
		var editorEl ui.Element
		tt := newChromeTester(t, 480, 200, theme.AppearanceLight, func() {
			editorEl = editor.View(&st).Style(s.Size(s.Fill))
			guard.WatchCode(&st, editorEl, guard.ClearComposition, nil)
		})
		tt.Frame()
		tt.ClickAt(editorEl.Bounds().Center())
		tt.Frame()
		tt.Compose("n", 1)
		tt.Frame()
		if guard.Active() {
			t.Fatal("expected ClearComposition inside onStart to keep mark cleared")
		}
	})

	t.Run("reset-in-onstart", func(t *testing.T) {
		st := editor.State{Buffer: editor.NewBuffer("hello")}
		other := editor.NewBuffer("other")
		var guard CompositionGuard
		guard.Reset(st.Buffer)
		var changes int
		var editorEl ui.Element
		tt := newChromeTester(t, 480, 200, theme.AppearanceLight, func() {
			editorEl = editor.View(&st).Style(s.Size(s.Fill))
			guard.WatchCode(&st, editorEl, func() {
				st.Buffer = other
				guard.Reset(other)
			}, func(_ *editor.Buffer, _ bool) {
				changes++
			})
		})
		tt.Frame()
		tt.ClickAt(editorEl.Bounds().Center())
		tt.Frame()
		tt.Compose("n", 1)
		tt.Frame()
		if guard.Active() || guard.Buffer() != other || changes != 0 {
			t.Fatalf("after Reset in onStart: active=%v buf=%p changes=%d want false %p 0", guard.Active(), guard.Buffer(), changes, other)
		}
	})

	t.Run("swap-buffer-in-onstart", func(t *testing.T) {
		orig := editor.NewBuffer("hello")
		origVer := orig.Version()
		other := editor.NewBuffer("other")
		for range 5 {
			other.Edit(editor.Edit{Start: 0, End: 0, Text: "x"})
		}
		if other.Version() == origVer {
			t.Fatal("expected distinct buffer versions")
		}
		st := editor.State{Buffer: orig}
		var guard CompositionGuard
		guard.Reset(orig)
		var started *editorComposition
		var editorEl ui.Element
		tt := newChromeTester(t, 480, 200, theme.AppearanceLight, func() {
			editorEl = editor.View(&st).Style(s.Size(s.Fill))
			guard.WatchComposition(&st, editorEl, func() {
				started = guard.marked
				st.Buffer = other
			}, nil)
		})
		tt.Frame()
		tt.ClickAt(editorEl.Bounds().Center())
		tt.Frame()
		tt.Compose("n", 1)
		tt.Frame()
		if started == nil || started.buffer != orig || guard.marked != nil {
			t.Fatalf("started = %+v, retained = %+v", started, guard.marked)
		}
		if started.before.Version() != origVer {
			t.Fatalf("cross-buffer version writeback: got %d, want orig version %d (other=%d)", started.before.Version(), origVer, other.Version())
		}
	})

	t.Run("nil-buffer-in-onstart", func(t *testing.T) {
		orig := editor.NewBuffer("hello")
		st := editor.State{Buffer: orig}
		var guard CompositionGuard
		guard.Reset(orig)
		var started *editorComposition
		var editorEl ui.Element
		tt := newChromeTester(t, 480, 200, theme.AppearanceLight, func() {
			editorEl = editor.View(&st).Style(s.Size(s.Fill))
			guard.WatchComposition(&st, editorEl, func() {
				started = guard.marked
				st.Buffer = nil
			}, nil)
		})
		tt.Frame()
		tt.ClickAt(editorEl.Bounds().Center())
		tt.Frame()
		tt.Compose("n", 1)
		tt.Frame()
		if started == nil || started.buffer != orig || guard.marked != nil {
			t.Fatalf("started = %+v, retained = %+v", started, guard.marked)
		}
	})
}

func TestEditorSelectionEndsCompositionWithoutRedo(t *testing.T) {
	buf := editor.NewBuffer("hi")
	st := editor.State{Buffer: buf}
	var guard CompositionGuard
	guard.Reset(buf)
	var input ui.Element
	changes := 0
	tt := newChromeTester(t, 480, 200, theme.AppearanceLight, func() {
		input = editor.View(&st).Style(s.Size(s.Fill))
		guard.WatchCode(&st, input, nil, func(_ *editor.Buffer, edited bool) {
			if edited {
				changes++
			}
		})
	})
	tt.Frame()
	input.Focus()
	tt.Key(0, ui.KeyEnd)
	tt.Compose("ni", 2)
	tt.Frame()
	if !st.Composing() || !guard.Active() || changes != 0 || buf.CanRedo() {
		t.Fatal("expected composition without redo history")
	}
	st.Select(0, 0)
	tt.Frame()
	tt.Frame()
	if !input.Focused() || st.Composing() || guard.Active() || buf.String() != "hini" || changes != 1 {
		t.Fatalf("after selection: focused=%v composing=%v active=%v text=%q changes=%d", input.Focused(), st.Composing(), guard.Active(), buf.String(), changes)
	}
}

func TestCompositionGuardClearAndDiscardFlushDeferredLocale(t *testing.T) {
	for _, mode := range []string{"discard", "clear"} {
		t.Run(mode, func(t *testing.T) {
			st := editor.State{Buffer: editor.NewBuffer("hello")}
			var guard CompositionGuard
			guard.Reset(st.Buffer)
			var applied *ui.Signal[string]
			var editorEl ui.Element

			tt := newChromeTester(t, 480, 200, theme.AppearanceLight, func() {
				c := ui.Current()
				applied = guard.DeferredLocale(c)
				editorEl = ui.Untrack(func() ui.Element {
					return editor.View(&st).Style(s.Size(s.Fill))
				})
				guard.WatchComposition(&st, editorEl, nil, nil)
			})
			tt.SetLocale("en")
			tt.Frame()
			if applied.Peek() != "en" {
				t.Fatalf("initial deferred locale = %q, want en", applied.Peek())
			}

			st.Select(5, 5)
			tt.ClickAt(editorEl.Bounds().Center())
			tt.Frame()
			tt.Compose("ni", 2)
			tt.Frame()
			if !guard.Active() {
				t.Fatal("expected active composition")
			}

			tt.SetLocale("zh-Hans")
			tt.Frame()
			if applied.Peek() != "en" {
				t.Fatalf("locale updated during composition: got %q, want en", applied.Peek())
			}

			if mode == "discard" {
				guard.DiscardComposition(nil, nil)
			} else {
				guard.ClearComposition()
			}
			tt.Frame()
			if guard.Active() {
				t.Fatalf("%s left composition active", mode)
			}
			if applied.Peek() != "zh-Hans" {
				t.Fatalf("%s did not flush deferred locale: got %q, want zh-Hans", mode, applied.Peek())
			}
		})
	}
}

func TestDiscardInterleavedEdit(t *testing.T) {
	for _, action := range []string{"append", "prefix", "ending", "reenter", "unchanged", "update", "overlap", "same-text"} {
		t.Run(action, func(t *testing.T) {
			buf := editor.NewBuffer("abc")
			st := editor.State{Buffer: buf}
			ro := ui.NewSignal(false)
			var guard CompositionGuard
			guard.Reset(buf)
			var changes []string
			var el ui.Element
			tt := newChromeTester(t, 480, 200, theme.AppearanceLight, func() {
				el = editor.View(&st).Style(s.Size(s.Fill))
				guard.WatchReadOnly(&st, ro.Get)
				guard.WatchCode(&st, el, nil, func(b *editor.Buffer, edited bool) {
					if edited {
						changes = append(changes, b.String())
					}
				})
			})
			tt.Frame()
			el.Focus()
			st.Select(1, 2)
			text := "x"
			if action == "unchanged" {
				text = "b"
			}
			tt.Compose(text, 1)
			tt.Frame()
			if !guard.Active() || !st.Composing() {
				t.Fatal("missing mark")
			}
			appendText := func() { n := buf.Len(); buf.Edit(editor.Edit{Start: n, End: n, Text: "!"}) }
			want := "abc!"
			switch action {
			case "update":
				want = "axyzc!"
				tt.Compose("xyz", 3)
				tt.Frame()
				appendText()
				ro.Set(true)
			case "overlap":
				buf.Edit(editor.Edit{Start: 1, End: 2, Text: "host"})
				ro.Set(true)
				want = "ahostc"
			case "same-text":
				tt.TextInputState().Client.SetMarkedText(nil, "x", ui.TextInputRange{})
				buf.Edit(editor.Edit{Start: 3, End: 3, Text: "x"})
				ro.Set(true)
				want = "axcx"
			case "append", "unchanged":
				want = buf.String() + "!"
				appendText()
				ro.Set(true)
			case "prefix":
				buf.Edit(editor.Edit{Text: "!"})
				ro.Set(true)
				want = "!axc"
			case "ending":
				st.Select(0, 0)
				guard.DiscardComposition(nil, nil)
				want = "axc"
			case "reenter":
				guard.DiscardComposition(func(b *editor.Buffer) { b.Undo(); appendText() }, nil)
			}
			tt.Frame()
			tt.Frame()
			if buf.String() != want || len(changes) != 1 || changes[0] != want {
				t.Fatalf("text %q changes %q, want %q once", buf.String(), changes, want)
			}
		})
	}
}

func TestGuardNativeCompositionContinuity(t *testing.T) {
	for _, action := range []string{"reject", "clear", "resume", "overlap", "detach"} {
		t.Run(action, func(t *testing.T) {
			st := editor.State{Buffer: editor.NewBuffer("abc")}
			var g CompositionGuard
			g.Reset(st.Buffer)
			var el ui.Element
			var changes []string
			show := ui.NewSignal(true)
			tt := newChromeTester(t, 480, 200, theme.AppearanceLight, func() {
				ui.Show(show, func() {
					el = editor.View(&st).Style(s.Size(s.Fill))
					if action == "overlap" {
						g.WatchCode(&st, el, nil, func(*editor.Buffer, bool) { changes = append(changes, "old") })
					}
					g.WatchCode(&st, el, func() {
						switch action {
						case "reject":
							st.ReadOnly = true
							st.Refresh()
						case "clear":
							g.ClearComposition()
						}
					}, func(b *editor.Buffer, edited bool) {
						if edited {
							changes = append(changes, b.String())
						}
					})
				})
			})
			tt.Frame()
			el.Focus()
			st.Select(3, 3)
			if action == "overlap" {
				tt.Type("x")
				if len(changes) != 1 || changes[0] != "abcx" {
					t.Fatalf("changes %q", changes)
				}
				return
			}
			tt.Compose("n", 1)
			tt.Frame()
			switch action {
			case "reject":
				st.ReadOnly = false
				st.Refresh()
				st.Insert("x")
				if len(changes) != 1 || changes[0] != "abcx" {
					t.Fatalf("changes %q", changes)
				}
			case "clear":
				if len(changes) != 0 {
					t.Fatalf("published provisional %q", changes)
				}
				tt.Type("你")
				tt.Frame()
				if len(changes) != 1 || changes[0] != "abc你" {
					t.Fatalf("changes %q", changes)
				}
			case "resume":
				g.ClearComposition()
				tt.Compose("ni", 2)
				tt.Type("你")
				tt.Frame()
				st.Run(editor.Undo)
				if st.Buffer.String() != "abc" {
					t.Fatalf("after undo %q", st.Buffer.String())
				}
			case "detach":
				show.Set(false)
				tt.Frame()
				before := st.Selection()
				if !ReleaseDetachedMark(&st) || st.Selection() != before {
					t.Fatalf("selection %v want %v", st.Selection(), before)
				}
			}
		})
	}
}

func TestMarkReplacementResumesLocaleAndEdits(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("one")}
	var guard CompositionGuard
	guard.Reset(st.Buffer)
	show := ui.NewSignal(true)
	var input ui.Element
	var locale *ui.Signal[string]
	var latest string
	tt := newChromeTester(t, 480, 200, theme.AppearanceLight, func() {
		locale = guard.DeferredLocale(ui.Current())
		ui.Show(show.Get, func() {
			input = ui.Untrack(func() ui.Element {
				return editor.View(&st).Style(s.Size(s.Fill))
			})
			guard.WatchCode(&st, input, nil, func(buf *editor.Buffer, edited bool) {
				if edited {
					latest = buf.String()
				}
			})
		})
	})
	tt.SetLocale("en")
	tt.Frame()
	input.Focus()
	tt.Compose("x", 1)
	tt.Frame()
	if !st.Composing() {
		t.Fatal("missing mark")
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if locale.Peek() != "en" || !guard.Active() {
		t.Fatal("locale not deferred")
	}
	tt.TextInputState().Client.UnmarkText()
	// Publish the native unmark before replacing the buffer in the same turn.
	st.Select(0, 0)
	if guard.marked == nil || !guard.marked.ending {
		t.Fatal("expected a pending commit")
	}
	st.Buffer = editor.NewBuffer("two")
	st.Refresh()
	tt.Frame()
	if locale.Peek() != "zh-Hans" {
		t.Errorf("deferred locale %q", locale.Peek())
	}
	tt.SetLocale("en")
	tt.Frame()
	if guard.marked != nil || locale.Peek() != "en" {
		t.Errorf("retained=%t locale=%s", guard.marked != nil, locale.Peek())
	}
	show.Set(false)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	input.Focus()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("three")
	tt.Frame()
	if latest != "three" {
		t.Errorf("last edit %q", latest)
	}
}

func TestDiscardNativeReplacement(t *testing.T) {
	for _, mode := range []string{"limit", "range", "longer-range", "endings"} {
		t.Run(mode, func(t *testing.T) {
			source, want := "abc", "abc"
			if mode == "endings" {
				source, want = "a\r\nb\r\nc", "a\nb\nc"
			}
			b := editor.NewBuffer(source)
			raw := func() string {
				var out strings.Builder
				b.WriteTo(&out)
				return out.String()
			}
			st := editor.State{Buffer: b}
			var g CompositionGuard
			g.Reset(b)
			var el ui.Element
			ro := ui.NewSignal(false)
			var changes []string
			tt := newChromeTester(t, 480, 200, theme.AppearanceLight, func() {
				el = editor.View(&st).Style(s.Size(s.Fill))
				g.WatchReadOnly(&st, func() bool { st.Version(); return ro.Get() || mode == "limit" && b.Len() > 3 })
				g.WatchCode(&st, el, nil, func(b *editor.Buffer, edited bool) {
					if edited {
						changes = append(changes, raw())
					}
				})
			})
			tt.Frame()
			el.Focus()
			st.Select(0, 1)
			tt.Frame()
			if mode == "longer-range" {
				tt.TextInputState().Client.SetMarkedText(&ui.TextInputRange{Start: 1, End: 3}, "a", ui.TextInputRange{Start: 1, End: 1})
			} else if mode == "range" {
				tt.TextInputState().Client.SetMarkedText(&ui.TextInputRange{Start: 1, End: 2}, "a", ui.TextInputRange{Start: 1, End: 1})
			} else {
				tt.Compose("ni", 2)
			}
			tt.Frame()
			if mode == "endings" {
				b.SetLineEnding("\n")
			}
			if mode != "limit" {
				ro.Set(true)
			}
			tt.Frame()
			tt.Frame()
			var expected []string
			if mode == "endings" {
				expected = []string{want}
			}
			if raw() != want || g.Active() || !slices.Equal(changes, expected) {
				t.Fatalf("buffer %q changes %q active %t", raw(), changes, g.Active())
			}
		})
	}
}
