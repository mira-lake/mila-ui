package textarea_test

import (
	"image/color"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTextAreaKeepsInsetsClearWhileScrolled(t *testing.T) {
	for _, dark := range []bool{false, true} {
		value := strings.Repeat("Scrollable text with ascenders and descenders\n", 20)
		var scroll ui.ScrollState
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(dark))
			ui.Column(c).Width(320).Padding(12).Children(func() {
				textarea.TextArea(c, &value, textarea.TextAreaOptions{
					Label: "Draft", MinLines: 3, MaxLines: 4,
				}).TrackScroll(&scroll)
			})
		}, 340, 170)
		box, _ := tt.Find("Draft")
		tt.Scroll(box.X+50, box.Y+20, 0, 32)
		if scroll.Y <= 0 {
			t.Fatal("expected an internally scrolled draft")
		}
		inset := theme.Colors(dark).Inset
		want := color.RGBA{R: inset.R, G: inset.G, B: inset.B, A: 255}
		img := tt.Image()
		for dy := 1; dy <= 8; dy++ {
			for x := int(box.X) + 12; x < int(box.X+box.W)-12; x++ {
				for _, y := range []int{int(box.Y) + dy, int(box.Y+box.H) - 1 - dy} {
					if got := img.RGBAAt(x, y); got != want {
						t.Fatalf("dark=%v scroll=%v: text spilled into the inset at (%d,%d): got %v, want %v", dark, scroll.Y, x, y, got, want)
					}
				}
			}
		}
	}
}

func TestTextAreaGrowsForWrappedTextCapsScrollsAndShrinks(t *testing.T) {
	value := ""
	width := float32(320)
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(width).Children(func() {
			c.Key("draft")
			textarea.TextArea(c, &value, textarea.TextAreaOptions{Label: "Draft"}).TrackScroll(&scroll)
		})
	}, 600, 600)
	initial, _ := tt.Find("Draft")
	value = strings.Repeat("多行文字自动折行 ", 12)
	tt.Frame()
	wrapped, _ := tt.Find("Draft")
	if wrapped.H <= initial.H || strings.Contains(value, "\n") {
		t.Fatalf("unbroken paragraph did not grow: initial=%v wrapped=%v", initial, wrapped)
	}
	value = strings.Repeat("正文\n", 40)
	tt.Frame()
	capped, _ := tt.Find("Draft")
	if capped.H < wrapped.H || scroll.MaxY <= 0 {
		t.Fatalf("long draft did not scroll at its cap: bounds=%v scroll=%+v", capped, scroll)
	}
	value += strings.Repeat("extra\n", 40)
	tt.Frame()
	longer, _ := tt.Find("Draft")
	if longer.H != capped.H {
		t.Fatalf("height kept growing: %v -> %v", capped.H, longer.H)
	}
	if err := tt.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyHome)
	tt.Scroll(capped.X+capped.W/2, capped.Y+capped.H/2, 0, 150)
	if scroll.Y <= 0 {
		t.Fatal("wheel did not scroll the text inside the editor")
	}
	value = "短文"
	tt.Frame()
	short, _ := tt.Find("Draft")
	if short.H != initial.H {
		t.Fatalf("deletion did not shrink: %v, want %v", short.H, initial.H)
	}
	value = strings.Repeat("word ", 24)
	tt.Frame()
	wide, _ := tt.Find("Draft")
	width = 160
	tt.Frame()
	narrow, _ := tt.Find("Draft")
	if narrow.H <= wide.H || narrow.H > capped.H {
		t.Fatalf("width did not reflow within bounds: wide=%v narrow=%v cap=%v", wide, narrow, capped.H)
	}
}

func TestTextAreaNativeNewlineUndoAndReadOnly(t *testing.T) {
	value := ""
	o := textarea.TextAreaOptions{Label: "Draft", Placeholder: "Write here", MinLines: 4, MaxLines: 4}
	var handle ui.Handle
	submits := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(300).Children(func() {
			c.Key("draft")
			textarea.TextArea(c, &value, o).Bind(&handle).OnSubmit(func() { submits++ })
		})
	}, 390, 400)
	initial, _ := tt.Access("Draft")
	if !initial.Multiline || initial.Placeholder != "Write here" || value != "" {
		t.Fatalf("missing native multiline semantics: %+v", initial)
	}
	if err := tt.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	tt.Type("中文")
	tt.Key(0, ui.KeyEnter)
	tt.Type("second")
	if value != "中文\nsecond" || submits != 0 {
		t.Fatalf("Enter submitted instead of inserting newline: %q, submits=%d", value, submits)
	}
	// Changing bounds must keep the same editor, focus and native undo history.
	o.MinLines, o.MaxLines = 3, 8
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyZ)
	if value == "中文\nsecond" {
		t.Fatal("sizing change discarded native undo")
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
	if value != "中文\nsecond" {
		t.Fatalf("native redo lost content: %q", value)
	}
	o.ReadOnly, o.Invalid = true, true
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyC)
	tt.Type("replace")
	readOnly, _ := tt.Access("Draft")
	if !readOnly.ReadOnly || !readOnly.Invalid || tt.Clipboard() != value || value != "中文\nsecond" {
		t.Fatalf("read-only copy/edit contract failed: %+v, %q", readOnly, value)
	}
	o.Disabled = true
	tt.Frame()
	disabled, _ := tt.Access("Draft")
	if !disabled.Disabled {
		t.Fatal("disabled state was not exposed")
	}
	// An explicit caller replacement works even when current text is nonempty.
	o.Disabled = false
	value = "调用方替换正文"
	tt.Frame()
	replaced, _ := tt.Access("Draft")
	if replaced.Value != value {
		t.Fatalf("host replacement was blocked: %+v", replaced)
	}
}

func TestTextAreaFixedHeightKeepsFullDraft(t *testing.T) {
	value := "short"
	o := textarea.TextAreaOptions{Label: "Draft", MinLines: 4, MaxLines: 4}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(300).Children(func() { textarea.TextArea(c, &value, o) })
	}, 390, 400)
	before, _ := tt.Find("Draft")
	value = strings.Repeat("long draft\n", 50)
	tt.Frame()
	after, _ := tt.Access("Draft")
	if before.H != after.Bounds.H || after.Value != value {
		t.Fatal("fixed height grew or truncated the draft")
	}
}

func TestTextAreaLineBounds(t *testing.T) {
	opts := textarea.TextAreaOptions{Label: "Draft"}
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(300).Children(func() { textarea.TextArea(c, &value, opts) })
	}, 390, 500)
	height := func(t *testing.T, valueToSet string, minLines, maxLines int) float32 {
		t.Helper()
		value, opts.MinLines, opts.MaxLines = valueToSet, minLines, maxLines
		tt.Frame()
		editor, ok := tt.Access("Draft")
		if !ok || editor.Value != valueToSet || value != valueToSet {
			t.Fatalf("line bounds changed the host's draft: editor=%+v value=%q", editor, value)
		}
		return editor.Bounds.H
	}
	draft := strings.Repeat("e\u0301 👩‍💻\n", 20)
	for _, tc := range []struct {
		name               string
		value              string
		minLines, maxLines int
		wantLines          int
	}{
		{"default minimum", "", -1, 0, 3},
		{"default maximum", draft, 0, -1, 8},
		{"maximum below minimum", draft, 4, 2, 4},
		{"default maximum below minimum", "", 9, 0, 9},
		{"trailing blank line", "正文\n", 1, 8, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := height(t, tc.value, tc.minLines, tc.maxLines)
			want := height(t, "", tc.wantLines, tc.wantLines)
			if got != want {
				t.Fatalf("height = %v, want %v", got, want)
			}
		})
	}
}

func TestTextAreaHostValueAndComposition(t *testing.T) {
	const initial = "e\u0301 👩‍💻"
	value := initial
	var changes []string
	var composing bool
	opts := textarea.TextAreaOptions{Label: "Draft", MinLines: 1}
	tt := ui.NewTester(func(c *ui.Context) {
		editor := textarea.TextArea(c.Key("draft"), &value, opts)
		composing = editor.Composing()
		editor.OnChange(func() { changes = append(changes, value) })
	}, 420, 400)
	if err := tt.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Compose("zhong", 5)
	opts.Invalid, opts.MaxLines = true, 4
	tt.Frame()
	if !composing || !tt.Focused("Draft") || value != initial || len(changes) != 0 {
		t.Fatalf("preedit leaked into the host or lost focus: composing=%t value=%q changes=%q", composing, value, changes)
	}
	tt.Type("中")
	if composing || value != initial+"中" || len(changes) != 1 || changes[0] != value {
		t.Fatalf("commit did not notify once: composing=%t value=%q changes=%q", composing, value, changes)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if value != initial {
		t.Fatalf("one undo did not restore the previous draft: %q", value)
	}

	tt.Compose("wen", 3)
	changes = nil
	value = "宿主替换\n第二行"
	tt.Frame()
	if composing || !tt.Focused("Draft") || value != "宿主替换\n第二行" || len(changes) != 0 {
		t.Fatalf("host replacement lost ownership: composing=%t value=%q changes=%q", composing, value, changes)
	}
}

func TestTextAreaEditorStopsTakingInputWhenDisabledOrUnmounted(t *testing.T) {
	first, second := "first", "second"
	showFirst := true
	firstOpts := textarea.TextAreaOptions{Label: "First"}
	tt := ui.NewTester(func(c *ui.Context) {
		if showFirst {
			textarea.TextArea(c.Key("first"), &first, firstOpts)
		}
		textarea.TextArea(c.Key("second"), &second, textarea.TextAreaOptions{Label: "Second"})
	}, 400, 400)
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Compose("pending", 7)
	firstOpts.Disabled = true
	tt.Frame()
	if active, _ := tt.TextInputActive(); active {
		t.Fatal("disabled editor still owns native input")
	}
	tt.Type("blocked")
	firstOpts.Disabled = false
	tt.Frame()
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Compose("pending", 7)
	showFirst = false
	tt.Frame()
	tt.Frame()
	tt.Type("unmounted")
	if first != "first" || second != "second" {
		t.Fatalf("input reached a disabled, absent or unfocused editor: first=%q second=%q", first, second)
	}
	showFirst = true
	tt.Frame()
	if err := tt.Click("Second"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type("!")
	if first != "first" || second != "second!" {
		t.Fatalf("editor identity leaked after remount: first=%q second=%q", first, second)
	}
}
