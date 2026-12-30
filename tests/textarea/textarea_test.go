package textarea_test

import (
	"image/color"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTextAreaKeepsInsetsClearWhileScrolled(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(string(mode), func(t *testing.T) {
			value := ui.NewSignal(strings.Repeat("Scrollable text with ascenders and descenders\n", 20))
			var lines ui.Reader[ui.TextLines]
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(320), s.Padding(12)).Children(func() {
					ta := textarea.TextArea(value, textarea.Options{
						Label: prop.Str("Draft"), MinLines: 3, MaxLines: 4,
					})
					lines = ta.TrackLines()
				})
			}, testkit.WithSize(340, 170), testkit.WithMode(mode))
			box := tt.MustFind("Draft")
			tt.Scroll(ui.Point{X: box.X + 50, Y: box.Y + 20}, 0, 32)
			if lines.Peek().ScrollY <= 0 {
				t.Fatal("expected an internally scrolled draft")
			}
			inset := tt.Tokens().Peek().Surface.Inset
			want := color.RGBA{R: inset.R, G: inset.G, B: inset.B, A: 255}
			img := tt.Image()
			for dy := 1; dy <= 8; dy++ {
				for x := int(box.X) + 12; x < int(box.X+box.W)-12; x++ {
					for _, y := range []int{int(box.Y) + dy, int(box.Y+box.H) - 1 - dy} {
						if got := img.RGBAAt(x, y); got != want {
							t.Fatalf("mode=%s scroll=%v: text spilled into the inset at (%d,%d): got %v, want %v", mode, lines.Peek().ScrollY, x, y, got, want)
						}
					}
				}
			}
		})
	}
}

func TestTextAreaGrowsForWrappedTextCapsScrollsAndShrinks(t *testing.T) {
	value := ui.NewSignal("")
	width := ui.NewSignal[float32](320)
	var lines ui.Reader[ui.TextLines]
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(width)).Children(func() {
			ta := textarea.TextArea(value, textarea.Options{Label: prop.Str("Draft")})
			lines = ta.TrackLines()
		})
	}, testkit.WithSize(600, 600))

	initial := tt.MustFind("Draft")
	value.Set(strings.Repeat("多行文字自动折行 ", 12))
	tt.Frame()
	wrapped := tt.MustFind("Draft")
	if wrapped.H <= initial.H || strings.Contains(value.Peek(), "\n") {
		t.Fatalf("unbroken paragraph did not grow: initial=%v wrapped=%v", initial, wrapped)
	}

	value.Set(strings.Repeat("正文\n", 40))
	tt.Frame()
	capped := tt.MustFind("Draft")
	if capped.H < wrapped.H || lines.Peek().Height() <= capped.H {
		t.Fatalf("long draft did not scroll at its cap: bounds=%v contentH=%v", capped, lines.Peek().Height())
	}

	value.Set(value.Peek() + strings.Repeat("extra\n", 40))
	tt.Frame()
	longer := tt.MustFind("Draft")
	if longer.H != capped.H {
		t.Fatalf("height kept growing: %v -> %v", capped.H, longer.H)
	}

	tt.MustClick("Draft")
	tt.Key(ui.Ctrl, ui.KeyHome)
	tt.Scroll(ui.Point{X: capped.X + capped.W/2, Y: capped.Y + capped.H/2}, 0, 150)
	if lines.Peek().ScrollY <= 0 {
		t.Fatal("wheel did not scroll the text inside the editor")
	}

	value.Set("短文")
	tt.Frame()
	short := tt.MustFind("Draft")
	if short.H != initial.H {
		t.Fatalf("deletion did not shrink: %v, want %v", short.H, initial.H)
	}

	value.Set(strings.Repeat("word ", 24))
	tt.Frame()
	wide := tt.MustFind("Draft")
	width.Set(160)
	tt.Frame()
	narrow := tt.MustFind("Draft")
	if narrow.H <= wide.H || narrow.H > capped.H {
		t.Fatalf("width did not reflow within bounds: wide=%v narrow=%v cap=%v", wide, narrow, capped.H)
	}
}

func TestTextAreaNativeNewlineUndoAndReadOnly(t *testing.T) {
	value := ui.NewSignal("")
	readOnly := ui.NewSignal(false)
	invalid := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	submits := 0

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			ta := textarea.TextArea(value, textarea.Options{
				Label:       prop.Str("Draft"),
				Placeholder: prop.Str("Write here"),
				MinLines:    3,
				MaxLines:    8,
				ReadOnly:    readOnly.Get,
				Invalid:     invalid.Get,
			})
			ta.Disabled(disabled)
			ta.OnSubmit(func() { submits++ })
		})
	}, testkit.WithSize(390, 400))

	initial := tt.MustAccessNamed("Draft")
	if !initial.Multiline || initial.Placeholder != "Write here" || value.Peek() != "" {
		t.Fatalf("missing native multiline semantics: %+v", initial)
	}

	tt.MustClick("Draft")
	tt.Type("中文")
	tt.Key(0, ui.KeyEnter)
	tt.Type("second")
	if value.Peek() != "中文\nsecond" || submits != 0 {
		t.Fatalf("Enter submitted instead of inserting newline: %q, submits=%d", value.Peek(), submits)
	}

	// Native undo and redo preserve editor history while live props stay reactive.
	tt.Key(ui.Ctrl, ui.KeyZ)
	if value.Peek() == "中文\nsecond" {
		t.Fatal("native undo failed")
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
	if value.Peek() != "中文\nsecond" {
		t.Fatalf("native redo lost content: %q", value.Peek())
	}

	readOnly.Set(true)
	invalid.Set(true)
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyC)
	tt.Type("replace")
	roInfo := tt.MustAccessNamed("Draft")
	if !roInfo.ReadOnly || !roInfo.Invalid || tt.Clipboard() != value.Peek() || value.Peek() != "中文\nsecond" {
		t.Fatalf("read-only copy/edit contract failed: %+v, clip=%q val=%q", roInfo, tt.Clipboard(), value.Peek())
	}

	disabled.Set(true)
	tt.Frame()
	disInfo := tt.MustAccessNamed("Draft")
	if !disInfo.Disabled {
		t.Fatal("disabled state was not exposed")
	}

	// An explicit caller replacement works even when current text is nonempty.
	disabled.Set(false)
	value.Set("调用方替换正文")
	tt.Frame()
	replaced := tt.MustAccessNamed("Draft")
	if replaced.Value != value.Peek() {
		t.Fatalf("host replacement was blocked: %+v", replaced)
	}
}

func TestTextAreaFixedHeightKeepsFullDraft(t *testing.T) {
	value := ui.NewSignal("short")
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			textarea.TextArea(value, textarea.Options{Label: prop.Str("Draft"), MinLines: 4, MaxLines: 4})
		})
	}, testkit.WithSize(390, 400))

	before := tt.MustFind("Draft")
	longText := strings.Repeat("long draft\n", 50)
	value.Set(longText)
	tt.Frame()
	after := tt.MustAccessNamed("Draft")
	if before.H != after.Bounds.H || after.Value != longText {
		t.Fatalf("fixed height grew or truncated the draft: before=%v after=%v", before, after.Bounds)
	}
}

func TestTextAreaLineBounds(t *testing.T) {
	value := ui.NewSignal("")
	bounds := ui.NewSignal([2]int{0, 0})
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			ui.DynamicOn(bounds.Get, func(b [2]int) {
				textarea.TextArea(value, textarea.Options{
					Label:    prop.Str("Draft"),
					MinLines: b[0],
					MaxLines: b[1],
				})
			})
		})
	}, testkit.WithSize(390, 500))

	height := func(t *testing.T, valueToSet string, lo, hi int) float32 {
		t.Helper()
		value.Set(valueToSet)
		bounds.Set([2]int{lo, hi})
		tt.Frame()
		editor := tt.MustAccessNamed("Draft")
		if editor.Value != valueToSet || value.Peek() != valueToSet {
			t.Fatalf("line bounds changed the host's draft: editor=%+v value=%q", editor, value.Peek())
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
	value := ui.NewSignal(initial)
	invalid := ui.NewSignal(false)
	var changes []string
	var ed *ui.TextAreaElement

	tt := testkit.New(t, func() {
		ed = textarea.TextArea(value, textarea.Options{
			Label:    prop.Str("Draft"),
			MinLines: 1,
			MaxLines: 4,
			Invalid:  invalid.Get,
		})
		ed.OnChange(func() { changes = append(changes, value.Peek()) })
	}, testkit.WithSize(420, 400))

	tt.MustClick("Draft")
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Compose("zhong", 5)
	invalid.Set(true)
	tt.Frame()
	if !ed.Composing() || !tt.Focused("Draft") || value.Peek() != initial || len(changes) != 0 {
		t.Fatalf("preedit leaked into the host or lost focus: composing=%t value=%q changes=%q", ed.Composing(), value.Peek(), changes)
	}

	tt.Type("中")
	if ed.Composing() || value.Peek() != initial+"中" || len(changes) != 1 || changes[0] != value.Peek() {
		t.Fatalf("commit did not notify once: composing=%t value=%q changes=%q", ed.Composing(), value.Peek(), changes)
	}

	tt.Key(ui.Ctrl, ui.KeyZ)
	if value.Peek() != initial {
		t.Fatalf("one undo did not restore the previous draft: %q", value.Peek())
	}

	tt.Compose("wen", 3)
	changes = nil
	value.Set("宿主替换\n第二行")
	tt.Frame()
	if ed.Composing() || !tt.Focused("Draft") || value.Peek() != "宿主替换\n第二行" || len(changes) != 0 {
		t.Fatalf("host replacement lost ownership: composing=%t value=%q changes=%q", ed.Composing(), value.Peek(), changes)
	}
}

func TestTextAreaEditorStopsTakingInputWhenDisabledOrUnmounted(t *testing.T) {
	first := ui.NewSignal("first")
	second := ui.NewSignal("second")
	showFirst := ui.NewSignal(true)
	firstDisabled := ui.NewSignal(false)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(380), s.Gap(8)).Children(func() {
			ui.Show(showFirst, func() {
				textarea.TextArea(first, textarea.Options{
					Label: prop.Str("First"),
				}).InputMethod(func() bool { return !firstDisabled.Get() }).Disabled(firstDisabled)
			})
			textarea.TextArea(second, textarea.Options{Label: prop.Str("Second")})
		})
	}, testkit.WithSize(400, 400))

	tt.MustClick("First")
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Compose("pending", 7)
	firstDisabled.Set(true)
	tt.Frame()
	if active, _ := tt.TextInputActive(); active {
		t.Fatal("disabled editor still owns native input")
	}
	tt.Type("blocked")

	firstDisabled.Set(false)
	tt.Frame()
	tt.MustClick("First")
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Compose("pending", 7)
	showFirst.Set(false)
	tt.Frame()
	tt.Frame()
	tt.Type("unmounted")
	if first.Peek() != "first" || second.Peek() != "second" {
		t.Fatalf("input reached a disabled, absent or unfocused editor: first=%q second=%q", first.Peek(), second.Peek())
	}

	showFirst.Set(true)
	tt.Frame()
	tt.MustClick("Second")
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type("!")
	if first.Peek() != "first" || second.Peek() != "second!" {
		t.Fatalf("editor identity leaked after remount: first=%q second=%q", first.Peek(), second.Peek())
	}
}

func TestTextAreaBorderlessTransparentNoMaskAutoGrowScrollAndHooks(t *testing.T) {
	surface := s.Hex("#203040")
	wantSurface := color.RGBA{R: surface.R, G: surface.G, B: surface.B, A: 255}
	highlight := s.Hex("#f59e0b")

	value := ui.NewSignal("")
	invalid := ui.NewSignal(false)
	showRanges := ui.NewSignal(false)
	var lines ui.Reader[ui.TextLines]
	var changes []string
	var pasted []string
	var enterIntercepted int
	var ed *ui.TextAreaElement

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Padding(16), s.Background(surface)).Children(func() {
			ed = textarea.TextArea(value, textarea.Options{
				Label:       prop.Str("Prompt"),
				Placeholder: prop.Str("Ask anything"),
				MinLines:    1,
				MaxLines:    4,
				Invalid:     invalid.Get,
				Borderless:  true,
			})
			lines = ed.TrackLines()
			ed.OnChange(func() { changes = append(changes, value.Peek()) }).
				OnTextKey(func(k ui.TextKey) bool {
					if k.Key == ui.KeyEnter && k.Mods == 0 {
						enterIntercepted++
						return true
					}
					return false
				}).
				OnPaste(func(text string) bool {
					pasted = append(pasted, text)
					return true
				}).
				TextRanges(func() []ui.TextRange {
					if !showRanges.Get() {
						return nil
					}
					return []ui.TextRange{{Start: 0, End: 5, Color: highlight, Weight: s.Semibold}}
				})
		})
	}, testkit.WithSize(360, 260), testkit.WithMode(theme.AppearanceDark))

	initial := tt.MustFind("Prompt")
	// Unfocused: transparent face and no border on all four corners.
	img := tt.Image()
	for _, pt := range [][2]int{
		{int(initial.X), int(initial.Y)},
		{int(initial.X + initial.W - 1), int(initial.Y)},
		{int(initial.X), int(initial.Y + initial.H - 1)},
		{int(initial.X + initial.W - 1), int(initial.Y + initial.H - 1)},
	} {
		if got := img.RGBAAt(pt[0], pt[1]); got != wantSurface {
			t.Fatalf("unfocused borderless corner (%d,%d) painted %v, want parent surface %v", pt[0], pt[1], got, wantSurface)
		}
	}

	tt.MustClick("Prompt")
	if !tt.Focused("Prompt") {
		t.Fatal("borderless textarea did not take focus")
	}

	// Focused + Invalid: no border, no focus ring outside the box, and no Inset fill.
	// (x == initial.X holds the blinking caret when Padding is 0.)
	invalid.Set(true)
	tt.Frame()
	if info := tt.MustAccessNamed("Prompt"); !info.Invalid || !info.Multiline {
		t.Fatalf("borderless invalid semantics missing: %+v", info)
	}
	img = tt.Image()
	for _, pt := range [][2]int{
		{int(initial.X) - 2, int(initial.Y) - 2},
		{int(initial.X + initial.W/2), int(initial.Y) - 2},
		{int(initial.X + initial.W + 1), int(initial.Y + initial.H/2)},
		{int(initial.X + initial.W - 1), int(initial.Y)},
		{int(initial.X + initial.W - 1), int(initial.Y + initial.H - 1)},
		{int(initial.X + initial.W/2), int(initial.Y)},
	} {
		if got := img.RGBAAt(pt[0], pt[1]); got != wantSurface {
			t.Fatalf("focused invalid borderless pixel (%d,%d) painted %v, want parent surface %v", pt[0], pt[1], got, wantSurface)
		}
	}

	// Native OnTextKey, Shift+Enter newline, OnChange, OnPaste, Composing all work directly.
	tt.Type("hello")
	tt.Key(0, ui.KeyEnter)
	if enterIntercepted != 1 || value.Peek() != "hello" {
		t.Fatalf("OnTextKey failed: intercepted=%d value=%q", enterIntercepted, value.Peek())
	}
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Type("world")
	if value.Peek() != "hello\nworld" || len(changes) == 0 {
		t.Fatalf("Shift+Enter or OnChange failed: value=%q changes=%q", value.Peek(), changes)
	}
	tt.SetClipboard("pasted-snippet")
	tt.Key(ui.Ctrl, ui.KeyV)
	if len(pasted) != 1 || pasted[0] != "pasted-snippet" || value.Peek() != "hello\nworld" {
		t.Fatalf("OnPaste interception failed: pasted=%q value=%q", pasted, value.Peek())
	}
	tt.Compose("ni", 2)
	if !ed.Composing() {
		t.Fatal("Composing() did not report active IME composition on borderless editor")
	}
	tt.Compose("", 0)

	// TextRanges highlight renders directly on the borderless editor.
	beforeRange := append([]byte(nil), tt.Image().Pix...)
	showRanges.Set(true)
	tt.Frame()
	img = tt.Image()
	if string(beforeRange) == string(img.Pix) {
		t.Fatal("TextRanges styling did not change rendered pixels in borderless mode")
	}
	foundHighlight := false
	for y := int(initial.Y); y < int(initial.Y+initial.H) && !foundHighlight; y++ {
		for x := int(initial.X); x < int(initial.X+initial.W); x++ {
			got := img.RGBAAt(x, y)
			if got.R > got.B+40 && got != wantSurface {
				foundHighlight = true
				break
			}
		}
	}
	if !foundHighlight {
		t.Fatal("TextRanges color did not tint glyphs in borderless mode")
	}
	showRanges.Set(false)
	tt.Frame()

	// Visual wrapping, auto-grow up to MaxLines, internal scroll, and no Inset scroll mask.
	value.Set(strings.Repeat("wrapped borderless content line ", 6))
	tt.Frame()
	wrapped := tt.MustFind("Prompt")
	if wrapped.H <= initial.H {
		t.Fatalf("borderless editor did not auto-grow: initial=%v wrapped=%v", initial, wrapped)
	}
	value.Set(strings.Repeat("line\n", 16))
	tt.Frame()
	capped := tt.MustFind("Prompt")
	if lines.Peek().Height() <= capped.H {
		t.Fatalf("borderless editor did not enable internal scroll at cap: bounds=%v contentH=%v", capped, lines.Peek().Height())
	}
	tt.Scroll(ui.Point{X: capped.X + capped.W/2, Y: capped.Y + capped.H/2}, 0, 48)
	if lines.Peek().ScrollY <= 0 {
		t.Fatal("wheel did not scroll borderless editor")
	}
	inset := tt.Tokens().Peek().Surface.Inset
	insetRGBA := color.RGBA{R: inset.R, G: inset.G, B: inset.B, A: 255}
	img = tt.Image()
	for x := int(capped.X) + 12; x < int(capped.X+capped.W)-12; x++ {
		if got := img.RGBAAt(x, int(capped.Y)+2); got == insetRGBA {
			t.Fatalf("borderless editor painted an Inset scroll mask pixel %v at (%d,%d)", got, x, int(capped.Y)+2)
		}
	}
}

func TestTextAreaFillHeightFillsContainerAndScrollsInternally(t *testing.T) {
	value := ui.NewSignal("short")
	bounded := ui.NewSignal(true)
	var lines ui.Reader[ui.TextLines]

	tt := testkit.New(t, func() {
		col := ui.Column().Style(
			s.Width(320),
			s.Dynamic(func() s.Attr {
				if bounded.Get() {
					return s.Height(320)
				}
				return s.Attr{}
			}),
		)
		col.Children(func() {
			ui.Box().Style(s.Height(40), s.NoShrink(true))
			ta := textarea.TextArea(value, textarea.Options{
				Label:      prop.Str("Expanded"),
				MinLines:   2,
				MaxLines:   4,
				Borderless: true,
				FillHeight: true,
			})
			lines = ta.TrackLines()
			ui.Box().Style(s.Height(44), s.NoShrink(true))
		})
	}, testkit.WithSize(360, 400), testkit.WithMode(theme.AppearanceLight))

	const wantFilledH = float32(320 - 40 - 44)
	shortBox := tt.MustFind("Expanded")
	if shortBox.H != wantFilledH {
		t.Fatalf("FillHeight short draft bounds = %+v, want H=%v", shortBox, wantFilledH)
	}

	value.Set(strings.Repeat("expanded draft line\n", 40))
	tt.Frame()
	longBox := tt.MustFind("Expanded")
	if longBox.H != wantFilledH || lines.Peek().Height() <= longBox.H {
		t.Fatalf("FillHeight long draft did not stay bounded and scroll: bounds=%+v contentH=%v", longBox, lines.Peek().Height())
	}
	tt.Scroll(ui.Point{X: longBox.X + longBox.W/2, Y: longBox.Y + longBox.H/2}, 0, 120)
	if lines.Peek().ScrollY <= 0 {
		t.Fatal("FillHeight editor did not scroll via wheel")
	}

	// Unbounded parent falls back cleanly to MinLines/MaxLines without collapsing to zero.
	bounded.Set(false)
	tt.Frame()
	fallback := tt.MustFind("Expanded")
	if fallback.H <= 0 || fallback.H >= wantFilledH {
		t.Fatalf("unbounded FillHeight fallback bounds = %+v, want positive bounded line height < %v", fallback, wantFilledH)
	}
}

func TestTextAreaStandaloneInvalidBorderUsesDangerColor(t *testing.T) {
	appearances := []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	}
	for _, ao := range appearances {
		name := string(ao.Mode)
		if ao.HighContrast {
			name += "-hc"
		}
		t.Run(name, func(t *testing.T) {
			value := ui.NewSignal("draft")
			refVal := ui.NewSignal("draft")
			invalid := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(300),
					s.Padding(16),
					s.Gap(12),
					s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
				).Children(func() {
					input.Input(refVal, input.Options{
						Label:   prop.Str("Reference"),
						Invalid: prop.True,
					})
					textarea.TextArea(value, textarea.Options{
						Label:   prop.Str("Notes"),
						Invalid: invalid.Get,
					})
				})
			}, testkit.WithSize(340, 260), testkit.WithAppearanceOptions(ao))

			tok := tt.Tokens().Peek()
			refBox := tt.MustFind("Reference")
			box := tt.MustFind("Notes")
			wantMark := color.RGBA{R: tok.Status.Danger.Mark.R, G: tok.Status.Danger.Mark.G, B: tok.Status.Danger.Mark.B, A: tok.Status.Danger.Mark.A}
			borderX, borderY := int(box.X+box.W/2), int(box.Y)
			if got := tt.Image().RGBAAt(borderX, borderY); got == wantMark {
				t.Fatalf("valid textarea unexpectedly painted danger mark border %v", got)
			}

			invalid.Set(true)
			tt.Frame()
			info := tt.MustAccessNamed("Notes")
			if !info.Invalid {
				t.Fatal("invalid semantics missing")
			}
			img := tt.Image()
			// input.Input returns its inner TextInputBase inside a 1-DIP bordered frame.
			refBorder := img.RGBAAt(int(refBox.X+refBox.W/2), int(refBox.Y)-1)
			gotBorder := img.RGBAAt(borderX, borderY)
			if gotBorder != wantMark || gotBorder != refBorder {
				t.Fatalf("invalid textarea border = %v, reference input = %v, want Status.Danger.Mark %v", gotBorder, refBorder, wantMark)
			}
		})
	}
}

func TestTextAreaExplicitAndInheritedDisabledUseSharedDisabledFace(t *testing.T) {
	appearances := []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	}
	for _, ao := range appearances {
		name := string(ao.Mode)
		if ao.HighContrast {
			name += "-hc"
		}
		t.Run(name, func(t *testing.T) {
			explicitVal := ui.NewSignal("")
			inheritedVal := ui.NewSignal("")
			refVal := ui.NewSignal("")
			tt := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(300),
					s.Padding(16),
					s.Gap(12),
					s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
				).Children(func() {
					input.Input(refVal, input.Options{Label: prop.Str("Disabled Input")}).Disabled(true)
					textarea.TextArea(explicitVal, textarea.Options{Label: prop.Str("Explicit Disabled"), Invalid: prop.True}).Disabled(true)
					ui.Column().Style(s.Width(s.Fill)).Disabled(true).DimDisabled(false).Children(func() {
						textarea.TextArea(inheritedVal, textarea.Options{Label: prop.Str("Inherited Disabled"), Invalid: prop.True})
					})
				})
			}, testkit.WithSize(340, 380), testkit.WithAppearanceOptions(ao))
			tt.Frame()

			tok := tt.Tokens().Peek()
			refBox := tt.MustFind("Disabled Input")
			expBox := tt.MustFind("Explicit Disabled")
			inhBox := tt.MustFind("Inherited Disabled")

			img := tt.Image()
			wantSurface := color.RGBA{R: tok.Disabled.Surface.R, G: tok.Disabled.Surface.G, B: tok.Disabled.Surface.B, A: tok.Disabled.Surface.A}
			refBorder := img.RGBAAt(int(refBox.X+refBox.W/2), int(refBox.Y)-1)
			refFace := img.RGBAAt(int(refBox.X+refBox.W/2), int(refBox.Y+refBox.H/2))
			wantDangerMark := color.RGBA{R: tok.Status.Danger.Mark.R, G: tok.Status.Danger.Mark.G, B: tok.Status.Danger.Mark.B, A: tok.Status.Danger.Mark.A}

			for _, tc := range []struct {
				label string
				box   ui.Rect
			}{
				{"explicit", expBox},
				{"inherited", inhBox},
			} {
				midX := int(tc.box.X + tc.box.W/2)
				borderPx := img.RGBAAt(midX, int(tc.box.Y))
				topMaskPx := img.RGBAAt(midX, int(tc.box.Y)+4)
				bodyPx := img.RGBAAt(midX, int(tc.box.Y+tc.box.H/2))
				bottomMaskPx := img.RGBAAt(midX, int(tc.box.Y+tc.box.H)-4)
				if borderPx != refBorder || borderPx == wantDangerMark {
					t.Errorf("%s disabled border = %v, want shared disabled input border %v (not danger %v)", tc.label, borderPx, refBorder, wantDangerMark)
				}
				if bodyPx != wantSurface || bodyPx != refFace {
					t.Errorf("%s disabled face = %v, ref = %v, want Disabled.Surface %v", tc.label, bodyPx, refFace, wantSurface)
				}
				if topMaskPx != wantSurface || bottomMaskPx != wantSurface {
					t.Errorf("%s disabled spill mask = (top=%v, bottom=%v), want Disabled.Surface %v", tc.label, topMaskPx, bottomMaskPx, wantSurface)
				}
			}
		})
	}
}

func TestTextAreaControlSmallScrollMaskAndBorderlessFillHeight(t *testing.T) {
	smallScrollVal := ui.NewSignal(strings.Repeat("Compact multiline line with ascenders and descenders\n", 15))
	singleSmall := ui.NewSignal("one")
	singleMed := ui.NewSignal("one")
	borderlessVal := ui.NewSignal("x")
	fillVal := ui.NewSignal("y")
	var smallLines ui.Reader[ui.TextLines]

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			textarea.TextArea(singleMed, textarea.Options{Label: prop.Str("MediumOne"), MinLines: 1, MaxLines: 1})
			textarea.TextArea(singleSmall, textarea.Options{Label: prop.Str("SmallOne"), Size: theme.ControlSmall, MinLines: 1, MaxLines: 1})
			ta := textarea.TextArea(smallScrollVal, textarea.Options{Label: prop.Str("SmallScroll"), Size: theme.ControlSmall, MinLines: 2, MaxLines: 3})
			smallLines = ta.TrackLines()
			textarea.TextArea(borderlessVal, textarea.Options{Label: prop.Str("BorderlessSmall"), Size: theme.ControlSmall, Borderless: true, MinLines: 1, MaxLines: 1})
			ui.Column().Style(s.Height(22)).Children(func() {
				textarea.TextArea(fillVal, textarea.Options{Label: prop.Str("FillSmall"), Size: theme.ControlSmall, FillHeight: true, MinLines: 1, MaxLines: 1})
			})
		})
	}, testkit.WithSize(320, 340), testkit.WithMode(theme.AppearanceLight))

	tok := tt.Tokens().Peek()
	medBox := tt.MustFind("MediumOne")
	smallBox := tt.MustFind("SmallOne")
	if smallBox.H < theme.ControlHeightSmall-0.5 || smallBox.H >= medBox.H {
		t.Fatalf("ControlSmall 1-line height = %.1f, want >= %.0f and < Medium (%.1f)", smallBox.H, theme.ControlHeightSmall, medBox.H)
	}

	borderlessBox := tt.MustFind("BorderlessSmall")
	if borderlessBox.H >= theme.ControlHeightSmall {
		t.Fatalf("Borderless+ControlSmall was forced to button height: got %.1f", borderlessBox.H)
	}

	fillBox := tt.MustFind("FillSmall")
	if fillBox.H > 22.5 {
		t.Fatalf("FillHeight+ControlSmall was forced above parent 22px height: got %.1f", fillBox.H)
	}

	scrollBox := tt.MustFind("SmallScroll")
	tt.Scroll(ui.Point{X: scrollBox.X + 40, Y: scrollBox.Y + 20}, 0, 32)
	if smallLines.Peek().ScrollY <= 0 {
		t.Fatal("SmallScroll did not scroll internally")
	}
	img := tt.Image()
	wantMask := color.RGBA{R: tok.Surface.Inset.R, G: tok.Surface.Inset.G, B: tok.Surface.Inset.B, A: 255}
	for _, y := range []int{int(scrollBox.Y) + 2, int(scrollBox.Y+scrollBox.H) - 3} {
		for x := int(scrollBox.X) + 12; x < int(scrollBox.X+scrollBox.W)-24; x += 8 {
			if got := img.RGBAAt(x, y); got != wantMask {
				t.Fatalf("ControlSmall scroll mask leaked at (%d,%d): got %v, want %v", x, y, got, wantMask)
			}
		}
	}
}

func TestTextAreaCompositionOnFocusLoss(t *testing.T) {
	for _, cause := range []string{"blur", "disabled", "hidden", "unmounted", "modal", "window-blur", "context", "blank", "tab", "dialog", "read-only", "cancel-hidden", "cancel-disabled"} {
		t.Run(cause, func(t *testing.T) {
			value := ui.NewSignal("a")
			disabled, hidden, show := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(true)
			ro := ui.NewSignal(false)
			var seen []string
			var callback, leave, saved string
			var calls, notifications int
			var c *ui.Context
			var ed *ui.TextAreaElement
			open := ui.NewSignal(cause == "dialog")
			tt := testkit.New(t, func() {
				c = ui.Current()
				ui.WatchFunc(value.Get, func(next, _ string) { notifications++ }, nil)
				ui.Watch(value.Get, func(next, _ string) { seen = append(seen, next) })
				mount := func() {
					ui.Column().Disabled(disabled).Hidden(hidden).Children(func() {
						ui.Show(show, func() {
							ed = textarea.TextArea(value, textarea.Options{Label: prop.Str("Draft"), ReadOnly: ro.Get}).OnChange(func() { calls++; callback = value.Peek() })
							ed.Element.OnFocusLeave(func() { leave = value.Peek() })
						})
					})
					ui.Button("Next").OnClick(func() { saved = value.Peek(); open.Set(false) })
				}
				if cause == "dialog" {
					ui.Dialog(open, func(ui.Element) { mount() })
				} else {
					mount()
					ui.Dialog(open, func(ui.Element) { ui.Button("Close").AutoFocus() })
				}
			}, testkit.WithSize(400, 300))
			tt.MustClick("Draft")
			tt.Key(ui.Ctrl, ui.KeyEnd)
			tt.Compose("文", 1)
			seen = nil
			notifications = 0
			if cause == "cancel-disabled" || cause == "cancel-hidden" {
				ed.InputMethod(false)
			}
			switch cause {
			case "context":
				c.Blur()
			case "blank":
				bounds := c.Root().Bounds()
				tt.ClickAt(ui.Point{X: bounds.X + bounds.W - 1, Y: bounds.Y + bounds.H - 1})
			case "tab":
				tt.KeyPress(0, ui.KeyTab)
				tt.KeyRelease(0, ui.KeyTab)
			case "blur", "dialog":
				tt.MustClick("Next")
			case "read-only":
				ro.Set(true)
			case "hidden", "cancel-hidden":
				hidden.Set(true)
			case "disabled", "cancel-disabled":
				disabled.Set(true)
			case "unmounted":
				show.Set(false)
			case "modal":
				open.Set(true)
			case "window-blur":
				tt.SetWindowActive(false)
				tt.SetFocused(false)
			}
			tt.SettleFrames(2)
			if cause == "cancel-hidden" || cause == "cancel-disabled" || cause == "unmounted" || cause == "read-only" {
				if ed.Valid() && ui.Untrack(ed.Composing) {
					t.Fatal("retired preedit retained")
				}
				if value.Peek() != "a" || len(seen) != 0 || notifications != 0 || calls != 0 {
					t.Fatalf("retired value=%q changes=%q notifications=%d callbacks=%d", value.Peek(), seen, notifications, calls)
				}
				return
			}
			// SurfaceBlur notifies OnFocusLeave before the platform ends
			// keyboard focus. Native OnChange still observes the final text.
			wantLeave := "a文"
			if cause == "window-blur" {
				wantLeave = "a"
			}
			if calls != 1 || callback != "a文" || leave != wantLeave || notifications != 1 || len(seen) != 1 || seen[0] != "a文" || value.Peek() != "a文" {
				t.Fatalf("value=%q changes=%q notifications=%d callbacks=%d callback=%q leave=%q", value.Peek(), seen, notifications, calls, callback, leave)
			}
			if (cause == "dialog" || cause == "blur") && saved != "a文" {
				t.Fatalf("button saw %q", saved)
			}
			if cause == "hidden" || cause == "disabled" {
				hidden.Set(false)
				disabled.Set(false)
				tt.SettleFrames(2)
			}
			if cause == "dialog" {
				return
			}
			if cause == "modal" {
				open.Set(false)
				tt.Frame()
			}
			if cause == "window-blur" {
				tt.SetWindowActive(true)
				tt.SetFocused(true)
			}
			ed.Focus()
			tt.Frame()
			if start, end := ed.TextSelection(); start != 2 || end != 2 {
				t.Errorf("selection %d..%d", start, end)
			}
			tt.Key(ui.Cmd, ui.KeyZ)
			if value.Peek() != "a" || calls != 2 || callback != "a" {
				t.Errorf("undo value=%q calls=%d callback=%q", value.Peek(), calls, callback)
			}
			tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
			if value.Peek() != "a文" || calls != 3 || callback != "a文" {
				t.Errorf("redo value=%q calls=%d callback=%q", value.Peek(), calls, callback)
			}
		})
	}
}

func TestTextAreaReadOnlyPreservesHostInputMethod(t *testing.T) {
	ro := ui.NewSignal(false)
	h := testkit.New(t, func() {
		textarea.TextArea(ui.NewSignal(""), textarea.Options{Label: prop.Str("Draft"), ReadOnly: ro.Get}).InputMethod(false)
	}, testkit.WithSize(360, 140))
	h.MustClick("Draft")
	ro.Set(true)
	h.Frame()
	ro.Set(false)
	h.Frame()
	if active, off := h.TextInputActive(); !active || !off {
		t.Fatalf("read-only cycle changed input method: active=%v disabled=%v", active, off)
	}
}

func TestTextAreaHostPolicyDuringComposition(t *testing.T) {
	ro := ui.NewSignal(false)
	im := ui.NewSignal(true)
	v := ui.NewSignal("abc")

	h := testkit.New(t, func() {
		textarea.TextArea(v, textarea.Options{
			Label:    prop.Str("D"),
			ReadOnly: ro.Get,
		}).InputMethod(im.Get)
	}, testkit.WithSize(360, 140))

	h.MustClick("D")
	h.Key(0, ui.KeyEnd)
	h.Compose("a", 1)

	ro.Set(true)
	h.Frame()

	im.Set(false)
	h.Frame()

	ro.Set(false)
	h.Frame()

	if active, off := h.TextInputActive(); !active || !off {
		t.Fatalf("active=%v off=%v", active, off)
	}
	im.Set(true)
	h.Frame()
	h.Compose("wen", 3)
	h.Type("文")
	h.Type("abc")
	if v.Peek() != "abc文abc" {
		t.Fatalf("typed %q", v.Peek())
	}
}
