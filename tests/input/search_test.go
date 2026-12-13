package input_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSearchInputInlineClearAndEscape(t *testing.T) {
	query := ui.NewSignal("")
	clears := 0
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(260), s.Padding(12)).Children(func() {
			input.SearchInput(query, input.SearchOptions{
				Placeholder: prop.Str("搜索项目"),
				Size:        button.Small,
				Appearance:  input.Filled,
				Pill:        true,
				OnClear:     func() { clears++ },
			})
		})
	}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))
	h.SetLocale("zh-Hans")

	if _, ok := h.AccessByRole(ui.RoleButton, "清除搜索"); ok {
		t.Fatal("clear button must stay hidden when query is empty")
	}

	if err := h.Click("搜索项目"); err != nil {
		t.Fatalf("focus search input: %v", err)
	}
	h.Type("mila")
	h.Frame()
	if query.Peek() != "mila" {
		t.Fatalf("query = %q, want mila", query.Peek())
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "清除搜索"); !ok {
		t.Fatal("clear button missing when query is non-empty")
	}

	// Clicking clear button clears query and returns focus to editor.
	if err := h.Click("清除搜索"); err != nil {
		t.Fatalf("click clear button: %v", err)
	}
	h.Frame()
	if query.Peek() != "" || clears != 1 {
		t.Fatalf("after clear click: query=%q clears=%d", query.Peek(), clears)
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "清除搜索"); ok {
		t.Fatal("clear button should disappear after clearing")
	}

	// Escape while focused clears non-empty query.
	h.Type("core")
	h.Frame()
	if query.Peek() != "core" {
		t.Fatalf("query = %q, want core", query.Peek())
	}
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if query.Peek() != "" || clears != 2 {
		t.Fatalf("after Escape: query=%q clears=%d", query.Peek(), clears)
	}
}

func TestSearchInputBorderlessCompactAndHideIcon(t *testing.T) {
	query := ui.NewSignal("abc")
	clears := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(260), s.Padding(12), s.Gap(8)).Children(func() {
			input.SearchInput(query, input.SearchOptions{
				Placeholder: prop.Str("Filter items"),
				Size:        button.Compact,
				Appearance:  input.Borderless,
				HideIcon:    true,
				OnClear:     func() { clears++ },
			})
		})
	}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
	h.SetLocale("zh-Hans")

	field, ok := h.AccessByRole(ui.RoleTextField, "Filter items")
	if !ok {
		t.Fatal("missing compact borderless search text field")
	}
	if field.Bounds.H != theme.ControlHeightCompact {
		t.Fatalf("borderless Compact search editor height = %.0f, want %.0f", field.Bounds.H, theme.ControlHeightCompact)
	}
	clearBtn, ok := h.AccessByRole(ui.RoleButton, "清除搜索")
	if !ok {
		t.Fatal("missing inline Mini clear button on Compact SearchInput")
	}
	if clearBtn.Bounds.W != theme.ControlHeightMini || clearBtn.Bounds.H != theme.ControlHeightMini {
		t.Fatalf("inline clear button bounds = %.0fx%.0f, want %.0fx%.0f", clearBtn.Bounds.W, clearBtn.Bounds.H, theme.ControlHeightMini, theme.ControlHeightMini)
	}
	if err := h.Click("清除搜索"); err != nil {
		t.Fatalf("click inline clear: %v", err)
	}
	h.Frame()
	if query.Peek() != "" || clears != 1 {
		t.Fatalf("after clear: query=%q clears=%d, want empty / 1", query.Peek(), clears)
	}
}

func TestSearchInputHideIconShiftsEditorStart(t *testing.T) {
	withIconQuery := ui.NewSignal("")
	hiddenIconQuery := ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(260), s.Padding(12), s.Gap(8)).Children(func() {
			input.SearchInput(withIconQuery, input.SearchOptions{
				Placeholder: prop.Str("With icon"),
				Size:        button.Compact,
				Appearance:  input.Borderless,
			})
			input.SearchInput(hiddenIconQuery, input.SearchOptions{
				Placeholder: prop.Str("No icon"),
				Size:        button.Compact,
				Appearance:  input.Borderless,
				HideIcon:    true,
			})
		})
	}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight))

	withField, ok := h.AccessByRole(ui.RoleTextField, "With icon")
	if !ok {
		t.Fatal("missing With icon editor")
	}
	hideField, ok := h.AccessByRole(ui.RoleTextField, "No icon")
	if !ok {
		t.Fatal("missing No icon editor")
	}
	if hideField.Bounds.X >= withField.Bounds.X {
		t.Fatalf("HideIcon editor X = %.1f, expected strictly left of icon-prefixed editor X = %.1f", hideField.Bounds.X, withField.Bounds.X)
	}
}

func TestInputBorderlessOmitsOuterBorderAndFocusRingAcrossInputs(t *testing.T) {
	plain := ui.NewSignal("")
	floatVal := ui.NewSignal("")
	numVal := ui.NewSignal("5")
	h := testkit.New(t, func() {
		toks := theme.TokensOf()
		ui.Column().Style(
			s.Size(s.Fill),
			s.Padding(20),
			s.Gap(16),
			s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
		).Children(func() {
			input.Input(plain, input.Options{
				Label:      prop.Str("Plain borderless"),
				Appearance: input.Borderless,
				Size:       button.Compact,
			})
			input.FloatInput(floatVal, input.FloatOptions{
				Label:      prop.Str("Float borderless"),
				Appearance: input.Borderless,
				Style:      input.FloatInside,
				Error:      prop.Str("Required"),
			})
			input.NumberInput(numVal, input.NumberOptions{
				Label:      prop.Str("Number borderless"),
				Appearance: input.Borderless,
				Size:       button.Mini,
			})
		})
	}, testkit.WithSize(320, 220), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	bg := h.Image().RGBAAt(2, 2)
	for _, label := range []string{"Plain borderless", "Float borderless", "Number borderless"} {
		if err := h.Click(label); err != nil {
			t.Fatalf("focus %q: %v", label, err)
		}
		h.Frame()
		node, ok := h.AccessByRole(ui.RoleTextField, label)
		if !ok {
			t.Fatalf("missing focused field %q", label)
		}
		img := h.Image()
		ringY := max(0, int(node.Bounds.Y)-2)
		sampleX := int(node.Bounds.X + node.Bounds.W*0.75)
		if got := img.RGBAAt(sampleX, ringY); got != bg {
			t.Fatalf("%q painted outer focus ring pixel %+v != canvas %+v at (%d,%d)", label, got, bg, sampleX, ringY)
		}
		if got := img.RGBAAt(sampleX, int(node.Bounds.Y)); got != bg {
			t.Fatalf("%q painted top border pixel %+v != canvas %+v at (%d,%d)", label, got, bg, sampleX, int(node.Bounds.Y))
		}
	}
}

func TestMiniPasswordAndNumberInputButtonsStayWithinFrame(t *testing.T) {
	secret := ui.NewSignal("abc")
	reveal := ui.NewSignal(false)
	num := ui.NewSignal("10")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(240), s.Padding(12), s.Gap(10)).Children(func() {
			input.Input(secret, input.Options{
				Label:    prop.Str("Secret"),
				Size:     button.Mini,
				Password: true,
				Reveal:   reveal,
			})
			input.NumberInput(num, input.NumberOptions{
				Label: prop.Str("Count"),
				Size:  button.Mini,
			})
		})
	}, testkit.WithSize(280, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("zh-Hans")

	pwField, ok := h.AccessByRole(ui.RoleTextField, "Secret")
	if !ok {
		t.Fatal("missing Mini password field")
	}
	revealBtn, ok := h.AccessByRole(ui.RoleButton, "显示密码")
	if !ok {
		t.Fatal("missing Mini password reveal button")
	}
	if revealBtn.Bounds.H > theme.ControlHeightMini-2 || revealBtn.Bounds.Y < pwField.Bounds.Y-1 || revealBtn.Bounds.Y+revealBtn.Bounds.H > pwField.Bounds.Y+pwField.Bounds.H+1 {
		t.Fatalf("Mini password reveal button %+v overflows field %+v", revealBtn.Bounds, pwField.Bounds)
	}

	numField, ok := h.AccessByRole(ui.RoleTextField, "Count")
	if !ok {
		t.Fatal("missing Mini NumberInput display")
	}
	decBtn, ok := h.AccessByRole(ui.RoleButton, "减少")
	if !ok {
		t.Fatal("missing Mini NumberInput decrease button")
	}
	if decBtn.Bounds.H > theme.ControlHeightMini-2 || decBtn.Bounds.Y < numField.Bounds.Y-1 || decBtn.Bounds.Y+decBtn.Bounds.H > numField.Bounds.Y+numField.Bounds.H+1 {
		t.Fatalf("Mini NumberInput stepper %+v overflows frame %+v", decBtn.Bounds, numField.Bounds)
	}
}

func TestSearchInputDisableEscapeClearAndPreeditGuard(t *testing.T) {
	t.Run("DisableEscapeClear lets enclosing dialog handle Escape while inline clear still works", func(t *testing.T) {
		dialog := ui.NewSignal(true)
		query := ui.NewSignal("filter")
		clears := 0
		h := testkit.New(t, func() {
			ui.DialogBase(dialog, func(_, panel ui.Element) {
				panel.Style(s.Width(260), s.Padding(12)).Children(func() {
					input.SearchInput(query, input.SearchOptions{
						Placeholder:        prop.Str("Search overlay"),
						Size:               theme.ControlSmall,
						DisableEscapeClear: true,
						OnClear:            func() { clears++ },
					}).AutoFocus()
				})
			})
		}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
		h.SetLocale("zh-Hans")

		if !h.Focused("Search overlay") {
			t.Fatal("search input inside dialog did not receive focus")
		}
		if err := h.Click("清除搜索"); err != nil {
			t.Fatalf("click inline clear with DisableEscapeClear: %v", err)
		}
		h.Frame()
		if query.Peek() != "" || clears != 1 || !dialog.Peek() {
			t.Fatalf("inline clear failed: query=%q clears=%d dialog=%v", query.Peek(), clears, dialog.Peek())
		}

		h.Type("keep")
		h.Frame()
		if query.Peek() != "keep" {
			t.Fatalf("query = %q, want keep", query.Peek())
		}
		h.Key(0, ui.KeyEscape)
		h.Frame()
		if dialog.Peek() || query.Peek() != "keep" || clears != 1 {
			t.Fatalf("DisableEscapeClear did not let dialog handle Escape: dialog=%v query=%q clears=%d", dialog.Peek(), query.Peek(), clears)
		}
	})

	t.Run("Escape during IME preedit does not clear query", func(t *testing.T) {
		query := ui.NewSignal("abc")
		clears := 0
		markOnKey := false
		var h *testkit.Harness
		h = testkit.New(t, func() {
			ui.Box().Style(s.Width(260), s.Padding(12)).ObserveInput(func(ev ui.InputEvent) {
				if markOnKey && ev.Kind == ui.InputKeyDown {
					markOnKey = false
					h.Compose("ni", 2)
				}
			}).Children(func() {
				input.SearchInput(query, input.SearchOptions{
					Placeholder: prop.Str("Find"),
					Size:        theme.ControlSmall,
					OnClear:     func() { clears++ },
				})
			})
		}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))

		if err := h.Click("Find"); err != nil {
			t.Fatalf("focus search input: %v", err)
		}
		h.Frame()

		// Pressing Escape while composing must not clear the committed query.
		h.Compose("ni", 2)
		h.Frame()
		h.Key(0, ui.KeyEscape)
		h.Frame()
		if query.Peek() != "abc" || clears != 0 {
			t.Fatalf("Escape during IME preedit cleared query: query=%q clears=%d", query.Peek(), clears)
		}

		// Coalesced preedit + Escape in the same turn must also not clear.
		h.Compose("", 0)
		markOnKey = true
		h.Key(0, ui.KeyEscape)
		h.Frame()
		if markOnKey || query.Peek() != "abc" || clears != 0 {
			t.Fatalf("coalesced preedit Escape cleared query: delivered=%v query=%q clears=%d", !markOnKey, query.Peek(), clears)
		}

		// After canceling composition, an ordinary Escape clears the query.
		h.Compose("", 0)
		h.Frame()
		h.Key(0, ui.KeyEscape)
		h.Frame()
		if query.Peek() != "" || clears != 1 {
			t.Fatalf("ordinary Escape after preedit did not clear: query=%q clears=%d", query.Peek(), clears)
		}
	})
}
