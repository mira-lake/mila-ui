package markdown_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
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
		{"candidate then close", ui.KeyEscape, 0, ""},
		{"replace source", ui.KeyEnter, 0, "1/2"},
	} {
		t.Run(chord.name, func(t *testing.T) {
			var state markdown.State
			var tt *ui.Tester
			var send func()
			markOnKey := false
			source := compositionDocument
			tt = ui.NewTester(func(c *ui.Context) {
				c.Root().ObserveInput(func(ev ui.InputEvent) {
					if markOnKey && ev.Kind == ui.InputKeyDown {
						markOnKey = false
						tt.Compose("se", 2)
					}
				}).DrawOver(func(*ui.Painter, ui.Rect) {
					if batch := send; batch != nil {
						send = nil
						batch()
					}
				})
				markdown.MarkdownReader(c, &state, source, markdown.MarkdownReaderOptions{Height: 120, Find: true})
				c.OnWindowShortcut(0, ui.KeyEscape, func() { t.Fatal("find Escape reached the window") })
			}, 440, 280)
			if !markdown.FindAvailable() {
				if _, ok := tt.Find("文内查找"); ok {
					t.Fatal("unavailable native search exposed a command")
				}
				return
			}
			if err := tt.Click("文内查找"); err != nil {
				t.Fatal(err)
			}
			tt.Type("颜")
			if !tt.HasText("1/4") || !tt.Focused("查找内容") {
				t.Fatalf("query did not select the first match: %v", tt.Texts())
			}
			// Inject the mark in capture so the platform filter delivers a real key.
			key := func() { tt.Key(chord.mods, chord.key) }
			markOnKey = true
			send = key
			tt.Frame()
			tt.Frame()
			if markOnKey || !tt.Focused("查找内容") || !tt.HasText("1/4") {
				t.Fatalf("candidate key: delivered=%v texts=%v", !markOnKey, tt.Texts())
			}
			send = func() {
				if chord.name == "candidate then close" {
					tt.Compose("", 0)
					markOnKey = true
					key()
				}
				tt.Type("色")
				key()
				if chord.name == "replace source" {
					source = "替换后的颜色、颜色"
				}
			}
			tt.Frame()
			tt.Frame()
			if chord.key == ui.KeyEscape {
				if _, ok := tt.Find("查找内容"); ok {
					t.Fatal("Escape after commit kept the field open")
				}
			} else if !tt.Focused("查找内容") || !tt.HasText(chord.want) {
				t.Fatalf("navigation after commit: want %s, got %v", chord.want, tt.Texts())
			}
		})
	}
}

func TestFindCloseRetiresPendingNavigation(t *testing.T) {
	if !markdown.FindAvailable() {
		t.Skip("requires document search")
	}
	for _, cause := range []string{"Escape", "pause", "disable", "unmount"} {
		t.Run(cause, func(t *testing.T) {
			var state markdown.State
			var tt *ui.Tester
			pending, mounted, paused, disabled := false, true, false, false
			tt = ui.NewTester(func(c *ui.Context) {
				if mounted {
					ui.Column(c).FillWidth().Disabled(disabled).Children(func() {
						markdown.MarkdownReader(c, &state, compositionDocument, markdown.MarkdownReaderOptions{Height: 120, Find: true, Paused: paused})
					})
				}
				c.Root().DrawOver(func(*ui.Painter, ui.Rect) {
					if !pending {
						return
					}
					pending = false
					tt.Type("色")
					tt.Key(0, ui.KeyEnter)
					switch cause {
					case "Escape":
						tt.Key(0, ui.KeyEscape)
					case "pause":
						paused = true
					case "disable":
						disabled = true
					case "unmount":
						mounted = false
					}
				})
			}, 440, 280)
			if err := tt.Click("文内查找"); err != nil {
				t.Fatal(err)
			}
			tt.Type("颜")
			if !tt.HasText("1/4") {
				t.Fatal("missing initial search results")
			}
			tt.Compose("se", 2)
			pending = true
			tt.Frame()
			tt.Frame()
			if _, ok := tt.Find("查找内容"); ok {
				t.Fatal("find stayed open")
			}
			mounted, paused, disabled = true, false, false
			tt.Frame()
			if err := tt.Click("文内查找"); err != nil {
				t.Fatal(err)
			}
			// A field removed before text binding may still hold the previous query.
			if !tt.HasText("1/3") && !tt.HasText("1/4") {
				t.Fatalf("reopened search applied an old navigation: %v", tt.Texts())
			}
		})
	}
}

func TestFindButtonsAfterComposition(t *testing.T) {
	if !markdown.FindAvailable() {
		t.Skip("requires document search")
	}
	for _, tc := range []struct{ name, button, want string }{
		{"next", "下一个匹配", "2/3"}, {"previous", "上一个匹配", "3/3"},
		{"replace", "下一个匹配", "1/2"}, {"close", "下一个匹配", "1/3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state markdown.State
			var tt *ui.Tester
			var batch func()
			source := compositionDocument
			tt = ui.NewTester(func(c *ui.Context) {
				markdown.MarkdownReader(c, &state, source, markdown.MarkdownReaderOptions{Height: 120, Find: true})
				c.Root().DrawOver(func(*ui.Painter, ui.Rect) {
					if send := batch; send != nil {
						batch = nil
						send()
					}
				})
			}, 440, 280)
			if err := tt.Click("文内查找"); err != nil {
				t.Fatal(err)
			}
			tt.Type("颜")
			if !tt.HasText("1/4") {
				t.Fatal("initial results unavailable")
			}
			tt.Compose("se", 2)
			batch = func() {
				tt.Type("色")
				if err := tt.Click(tc.button); err != nil {
					t.Fatal(err)
				}
				switch tc.name {
				case "replace":
					source = "颜色、颜色"
				case "close":
					tt.Key(0, ui.KeyEscape)
				}
			}
			tt.Frame()
			tt.Frame()
			if tc.name == "close" {
				if _, ok := tt.Find("查找内容"); ok {
					t.Fatal("find remained open")
				}
				if err := tt.Click("文内查找"); err != nil {
					t.Fatal(err)
				}
			}
			if !tt.HasText(tc.want) {
				t.Fatalf("want %s after navigation button, got %v", tc.want, tt.Texts())
			}
		})
	}
}
