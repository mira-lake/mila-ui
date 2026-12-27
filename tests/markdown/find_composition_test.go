package markdown_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

const compositionDocument = "颜色 颜色 颜色 颜"

func TestFindKeysDuringComposition(t *testing.T) {
	for _, chord := range []struct {
		name string
		key  ui.Key
		mods ui.Modifiers
		want string
	}{
		{"next", ui.KeyEnter, 0, "2/3"},
		{"previous", ui.KeyEnter, ui.Shift, "3/3"},
		{"close", ui.KeyEscape, 0, ""},
		{"replace source", ui.KeyEnter, 0, "1/2"},
	} {
		t.Run(chord.name, func(t *testing.T) {
			var state markdown.State
			sourceSig := ui.NewSignal(compositionDocument)
			escapedToWindow := false

			h := testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyEscape, func() { escapedToWindow = true })
				markdown.Reader(&state, sourceSig, markdown.MarkdownReaderOptions{
					Height: 120,
					Find:   true,
				})
			}, testkit.WithSize(440, 280))
			h.SetLocale("zh-Hans")
			h.Frame()

			h.MustClick("文内查找")
			h.Type("颜")
			h.Frame()
			if !h.HasText("1/4") || !h.Focused("查找内容") {
				t.Fatalf("query did not select the first match: %v", h.Texts())
			}

			// Enter composition and send raw KeyPress/KeyRelease (bypassing Tester.Key's
			// platform pre-filter) to verify the editor's own IME guard blocks navigation/close.
			h.Compose("se", 2)
			h.KeyPress(chord.mods, chord.key)
			h.KeyRelease(chord.mods, chord.key)
			h.Frame()
			if !h.Focused("查找内容") || !h.HasText("1/4") || escapedToWindow {
				t.Fatalf("composing key leaked: focused=%v texts=%v escaped=%v", h.Focused("查找内容"), h.Texts(), escapedToWindow)
			}

			// Commit composition, then send key immediately.
			h.Compose("", 0)
			h.Type("色")
			if chord.name == "replace source" {
				sourceSig.Set("替换后的颜色、颜色")
				h.Frame()
			} else {
				h.KeyPress(chord.mods, chord.key)
				h.KeyRelease(chord.mods, chord.key)
			}
			h.Frame()
			h.Frame()

			if escapedToWindow {
				t.Fatal("find Escape leaked to window shortcut")
			}
			if chord.key == ui.KeyEscape {
				if _, ok := h.Find("查找内容"); ok {
					t.Fatal("Escape after commit kept the field open")
				}
			} else if !h.Focused("查找内容") || !h.HasText(chord.want) {
				t.Fatalf("navigation after commit: want %s, got %v", chord.want, h.Texts())
			}
		})
	}
}

func TestFindCloseRetiresPendingNavigation(t *testing.T) {
	for _, cause := range []string{"Escape", "pause", "disable", "unmount"} {
		t.Run(cause, func(t *testing.T) {
			var state markdown.State
			mountedSig := ui.NewSignal(true)
			pausedSig := ui.NewSignal(false)
			disabledSig := ui.NewSignal(false)

			h := testkit.New(t, func() {
				ui.Show(mountedSig.Get, func() {
					ui.Column().Style(s.Width(s.Fill)).Disabled(disabledSig).Children(func() {
						markdown.Reader(&state, compositionDocument, markdown.MarkdownReaderOptions{
							Height: 120,
							Find:   true,
							Paused: pausedSig.Get,
						})
					})
				})
			}, testkit.WithSize(440, 280))
			h.SetLocale("zh-Hans")
			h.Frame()

			h.MustClick("文内查找")
			h.Type("颜")
			h.Frame()
			if !h.HasText("1/4") {
				t.Fatalf("missing initial search results: %v", h.Texts())
			}

			h.Compose("se", 2)
			h.Compose("", 0)
			h.Type("色")
			switch cause {
			case "Escape":
				h.Key(0, ui.KeyEscape)
			case "pause":
				pausedSig.Set(true)
			case "disable":
				disabledSig.Set(true)
			case "unmount":
				mountedSig.Set(false)
			}
			h.Frame()
			h.Frame()
			if _, ok := h.Find("查找内容"); ok {
				t.Fatal("find stayed open")
			}

			mountedSig.Set(true)
			pausedSig.Set(false)
			disabledSig.Set(false)
			h.Frame()
			h.Frame()
			h.MustClick("文内查找")
			h.Frame()
			if !h.HasText("1/3") && !h.HasText("1/4") {
				t.Fatalf("reopened search applied an old navigation: %v", h.Texts())
			}
		})
	}
}

func TestFindButtonsAfterComposition(t *testing.T) {
	for _, tc := range []struct{ name, button, want string }{
		{"next", "下一个匹配", "2/3"},
		{"previous", "上一个匹配", "3/3"},
		{"replace", "下一个匹配", "1/2"},
		{"close", "下一个匹配", "1/3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state markdown.State
			sourceSig := ui.NewSignal(compositionDocument)

			h := testkit.New(t, func() {
				markdown.Reader(&state, sourceSig, markdown.MarkdownReaderOptions{
					Height: 120,
					Find:   true,
				})
			}, testkit.WithSize(440, 280))
			h.SetLocale("zh-Hans")
			h.Frame()

			h.MustClick("文内查找")
			h.Type("颜")
			h.Frame()
			if !h.HasText("1/4") {
				t.Fatalf("initial results unavailable: %v", h.Texts())
			}
			h.Compose("se", 2)
			h.Compose("", 0)
			h.Type("色")
			h.MustClick(tc.button)
			switch tc.name {
			case "replace":
				sourceSig.Set("颜色、颜色")
			case "close":
				h.Key(0, ui.KeyEscape)
			}
			h.Frame()
			h.Frame()
			if tc.name == "close" {
				if _, ok := h.Find("查找内容"); ok {
					t.Fatal("find remained open")
				}
				h.MustClick("文内查找")
				h.Frame()
			}
			if !h.HasText(tc.want) {
				t.Fatalf("want %s after navigation button, got %v", tc.want, h.Texts())
			}
		})
	}
}

func TestFindReplacementDoesNotCommitPreedit(t *testing.T) {
	var state markdown.State
	var changes []string
	source := ui.NewSignal("hit hit")
	h := testkit.New(t, func() {
		ui.Watch(state.FindQuery, func(query, _ string) { changes = append(changes, query) })
		markdown.Reader(&state, source, markdown.MarkdownReaderOptions{Find: true, Height: 160})
	}, testkit.WithSize(440, 280))
	h.SetLocale("en")
	h.Frame()
	h.MustClick("Find in document")
	h.Type("hit")
	changes = nil
	h.Compose("ab", 2)
	source.Set("Only hitX")
	h.Frame()
	if active, off := h.TextInputActive(); !active || !off {
		t.Errorf("platform did not see composition cancellation: active=%t off=%t", active, off)
	}
	h.Frame()
	if active, off := h.TextInputActive(); !active || off {
		t.Errorf("input method was not restored: active=%t off=%t", active, off)
	}
	if state.FindQuery() != "hit" || !h.Focused("Find text") || state.FindCount() != 1 {
		t.Fatalf("replacement changed the unconfirmed query: query=%q, results=%v", state.FindQuery(), h.Texts())
	}
	h.Type("X")
	if state.FindQuery() != "hitX" || state.FindCount() != 1 || len(changes) != 1 || changes[0] != "hitX" {
		t.Fatalf("query updates=%q, committed query=%q, results=%v", changes, state.FindQuery(), h.Texts())
	}
}

func TestFindCompositionRetirement(t *testing.T) {
	for _, reason := range []string{"disabled", "unmount", "hidden", "blur", "superseded", "source", "blur then source"} {
		hidden := ui.NewSignal(false)
		var st markdown.State
		source := ui.NewSignal(compositionDocument)
		mounted, disabled := ui.NewSignal(true), ui.NewSignal(false)
		var c *ui.Context
		notifications := 0
		h := testkit.New(t, func() {
			c = ui.Current()
			ui.AfterFrame(func() {})
			ui.WatchFunc(st.FindQuery, func(string, string) { notifications++ }, nil)
			ui.Show(mounted.Get, func() {
				ui.Column().Disabled(disabled).Hidden(hidden).Style(s.Width(s.Fill)).Children(func() {
					markdown.Reader(&st, source, markdown.MarkdownReaderOptions{Find: true, Height: 120})
				})
			})
		}, testkit.WithSize(440, 280))
		h.SetLocale("en")
		h.Frame()
		h.MustClick("Find in document")
		h.Type("a")
		h.Compose("pending", 3)
		notifications = 0
		want, count := "a", 0
		if reason == "blur" || reason == "superseded" {
			c.Blur()
			want, count = "apending", 1
			if reason == "superseded" {
				want = "host"
				st.SetFindQuery(want)
			}
		} else if reason == "blur then source" {
			c.Blur()
			source.Set("new document")
		} else if reason == "source" {
			source.Set("another document")
			h.SettleFrames(2)
			c.Blur()
		} else if reason == "hidden" {
			hidden.Set(true)
		} else if reason == "unmount" {
			mounted.Set(false)
		} else {
			disabled.Set(true)
		}
		h.SettleFrames(2)
		if st.FindQuery() != want || notifications != count {
			t.Errorf("%s committed %q notifications=%d", reason, st.FindQuery(), notifications)
		}
	}
}

func TestFindReplacementRestoresCurrentSessionInputMethod(t *testing.T) {
	var state markdown.State
	source := ui.NewSignal("old")
	h := testkit.New(t, func() {
		markdown.Reader(&state, source, markdown.MarkdownReaderOptions{Find: true, Height: 160})
	}, testkit.WithSize(440, 280))
	h.SetLocale("en")
	h.Frame()
	h.MustClick("Find in document")
	h.Compose("文", 1)
	source.Set("first")
	ui.Flush()
	source.Set("second")
	h.Frame()
	if active, off := h.TextInputActive(); !active || !off {
		t.Errorf("missing cancellation after two replacements: active=%t off=%t", active, off)
	}
	h.Frame()
	if active, off := h.TextInputActive(); !active || off {
		t.Fatalf("input method unavailable: active=%t off=%t", active, off)
	}
	h.Compose("后", 1)
	source.Set("third")
	h.Frame()
	state.SetFindOpen(false)
	h.Frame()
	state.SetFindOpen(true)
	h.SettleFrames(2)
	if active, off := h.TextInputActive(); !active || off || state.FindQuery() != "" {
		t.Fatalf("new session: active=%t off=%t query=%q", active, off, state.FindQuery())
	}
}
