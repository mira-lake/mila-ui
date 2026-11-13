package textarea_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"strings"
	"testing"
)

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
