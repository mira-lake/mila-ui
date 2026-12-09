package input_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSearchInputInlineClearAndEscape(t *testing.T) {
	query := ""
	clears := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Box(c).Width(260).Padding(12).Children(func() {
			c.Key("search")
			input.SearchInput(c, &query, input.SearchOptions{
				Placeholder:  "搜索项目",
				Size:         button.Small,
				Appearance:   input.Filled,
				Pill:         true,
				ReduceMotion: true,
				OnClear:      func() { clears++ },
			})
		})
	}, 320, 100)

	if _, ok := tt.AccessByRole(ui.RoleButton, "清除搜索"); ok {
		t.Fatal("clear button must stay hidden when query is empty")
	}

	if err := tt.Click("搜索项目"); err != nil {
		t.Fatalf("focus search input: %v", err)
	}
	tt.Type("mila")
	tt.Frame()
	if query != "mila" {
		t.Fatalf("query = %q, want mila", query)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "清除搜索"); !ok {
		t.Fatal("clear button missing when query is non-empty")
	}

	// Clicking clear button clears query and returns focus to editor.
	if err := tt.Click("清除搜索"); err != nil {
		t.Fatalf("click clear button: %v", err)
	}
	tt.Frame()
	if query != "" || clears != 1 {
		t.Fatalf("after clear click: query=%q clears=%d", query, clears)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "清除搜索"); ok {
		t.Fatal("clear button should disappear after clearing")
	}

	// Escape while focused clears non-empty query.
	tt.Type("core")
	tt.Frame()
	if query != "core" {
		t.Fatalf("query = %q, want core", query)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if query != "" || clears != 2 {
		t.Fatalf("after Escape: query=%q clears=%d", query, clears)
	}
}

func TestSearchInputBorderlessCompactAndHideIcon(t *testing.T) {
	query := "abc"
	clears := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(260).Padding(12).Gap(8).Children(func() {
			c.Key("borderless-compact")
			input.SearchInput(c, &query, input.SearchOptions{
				Placeholder:  "Filter items",
				Size:         button.Compact,
				Appearance:   input.Borderless,
				HideIcon:     true,
				ReduceMotion: true,
				OnClear:      func() { clears++ },
			})
		})
	}, 320, 120)

	field, ok := tt.AccessByRole(ui.RoleTextField, "Filter items")
	if !ok {
		t.Fatal("missing compact borderless search text field")
	}
	if field.Bounds.H != theme.ControlHeightCompact {
		t.Fatalf("borderless Compact search editor height = %.0f, want %.0f", field.Bounds.H, theme.ControlHeightCompact)
	}
	clearBtn, ok := tt.AccessByRole(ui.RoleButton, "清除搜索")
	if !ok {
		t.Fatal("missing inline Mini clear button on Compact SearchInput")
	}
	if clearBtn.Bounds.W != theme.ControlHeightMini || clearBtn.Bounds.H != theme.ControlHeightMini {
		t.Fatalf("inline clear button bounds = %.0fx%.0f, want %.0fx%.0f", clearBtn.Bounds.W, clearBtn.Bounds.H, theme.ControlHeightMini, theme.ControlHeightMini)
	}
	if err := tt.Click("清除搜索"); err != nil {
		t.Fatalf("click inline clear: %v", err)
	}
	tt.Frame()
	if query != "" || clears != 1 {
		t.Fatalf("after clear: query=%q clears=%d, want empty / 1", query, clears)
	}
}

func TestSearchInputHideIconShiftsEditorStart(t *testing.T) {
	withIconQuery := ""
	hiddenIconQuery := ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		ui.Column(c).Width(260).Padding(12).Gap(8).Children(func() {
			c.Key("with-icon")
			input.SearchInput(c, &withIconQuery, input.SearchOptions{
				Placeholder: "With icon",
				Size:        button.Compact,
				Appearance:  input.Borderless,
			})
			c.Key("hide-icon")
			input.SearchInput(c, &hiddenIconQuery, input.SearchOptions{
				Placeholder: "No icon",
				Size:        button.Compact,
				Appearance:  input.Borderless,
				HideIcon:    true,
			})
		})
	}, 320, 120)

	withField, ok := tt.AccessByRole(ui.RoleTextField, "With icon")
	if !ok {
		t.Fatal("missing With icon editor")
	}
	hideField, ok := tt.AccessByRole(ui.RoleTextField, "No icon")
	if !ok {
		t.Fatal("missing No icon editor")
	}
	if hideField.Bounds.X >= withField.Bounds.X {
		t.Fatalf("HideIcon editor X = %.1f, expected strictly left of icon-prefixed editor X = %.1f", hideField.Bounds.X, withField.Bounds.X)
	}
}

func TestInputBorderlessOmitsOuterBorderAndFocusRingAcrossInputs(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	plain := ""
	floatVal := ""
	numVal := "5"
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Column(c).Fill().Background(app.Tokens().Surface.Canvas).Padding(20).Gap(16).Children(func() {
			c.Key("plain")
			input.Input(c, &plain, input.Options{
				Label:      "Plain borderless",
				Appearance: input.Borderless,
				Size:       button.Compact,
			})
			c.Key("float")
			input.FloatInput(c, &floatVal, input.FloatOptions{
				Label:        "Float borderless",
				Appearance:   input.Borderless,
				Style:        input.FloatInside,
				ReduceMotion: true,
				Error:        "Required",
			})
			c.Key("num")
			input.NumberInput(c, &numVal, input.NumberOptions{
				Label:        "Number borderless",
				Appearance:   input.Borderless,
				Size:         button.Mini,
				ReduceMotion: true,
			})
		})
	}, 320, 220)

	bg := tt.Image().RGBAAt(2, 2)
	for _, label := range []string{"Plain borderless", "Float borderless", "Number borderless"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("focus %q: %v", label, err)
		}
		tt.Frame()
		node, ok := tt.AccessByRole(ui.RoleTextField, label)
		if !ok {
			t.Fatalf("missing focused field %q", label)
		}
		img := tt.Image()
		// Sample just above the top edge (outer focus ring zone) and at the
		// top-right edge (outer border zone): both must stay pure canvas.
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
	secret := "abc"
	reveal := false
	num := "10"
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		ui.Column(c).Width(240).Padding(12).Gap(10).Children(func() {
			c.Key("pw")
			input.Input(c, &secret, input.Options{
				Label:    "Secret",
				Size:     button.Mini,
				Password: true,
				Reveal:   &reveal,
			})
			c.Key("num")
			input.NumberInput(c, &num, input.NumberOptions{
				Label:        "Count",
				Size:         button.Mini,
				ReduceMotion: true,
			})
		})
	}, 280, 120)

	pwField, ok := tt.AccessByRole(ui.RoleTextField, "Secret")
	if !ok {
		t.Fatal("missing Mini password field")
	}
	revealBtn, ok := tt.AccessByRole(ui.RoleButton, "显示密码")
	if !ok {
		t.Fatal("missing Mini password reveal button")
	}
	if revealBtn.Bounds.H > theme.ControlHeightMini-2 || revealBtn.Bounds.Y < pwField.Bounds.Y-1 || revealBtn.Bounds.Y+revealBtn.Bounds.H > pwField.Bounds.Y+pwField.Bounds.H+1 {
		t.Fatalf("Mini password reveal button %+v overflows field %+v", revealBtn.Bounds, pwField.Bounds)
	}

	numField, ok := tt.AccessByRole(ui.RoleTextField, "Count")
	if !ok {
		t.Fatal("missing Mini NumberInput display")
	}
	decBtn, ok := tt.AccessByRole(ui.RoleButton, "减少")
	if !ok {
		t.Fatal("missing Mini NumberInput decrease button")
	}
	if decBtn.Bounds.H > theme.ControlHeightMini-2 || decBtn.Bounds.Y < numField.Bounds.Y-1 || decBtn.Bounds.Y+decBtn.Bounds.H > numField.Bounds.Y+numField.Bounds.H+1 {
		t.Fatalf("Mini NumberInput stepper %+v overflows frame %+v", decBtn.Bounds, numField.Bounds)
	}
}

func TestSearchInputDisableEscapeClearAndPreeditGuard(t *testing.T) {
	t.Run("DisableEscapeClear lets enclosing dialog handle Escape while inline clear still works", func(t *testing.T) {
		dialog := true
		query := "filter"
		clears := 0
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.DialogBase(c, &dialog, func(_, panel ui.Element) {
				panel.Width(260).Padding(12)
				c.Key("search")
				input.SearchInput(c, &query, input.SearchOptions{
					Placeholder:        "Search overlay",
					Size:               theme.ControlSmall,
					DisableEscapeClear: true,
					ReduceMotion:       true,
					OnClear:            func() { clears++ },
				}).AutoFocus()
			})
		}, 360, 160)

		if !tt.Focused("Search overlay") {
			t.Fatal("search input inside dialog did not receive focus")
		}
		// Inline clear button still clears and fires OnClear.
		if err := tt.Click("清除搜索"); err != nil {
			t.Fatalf("click inline clear with DisableEscapeClear: %v", err)
		}
		tt.Frame()
		if query != "" || clears != 1 || !dialog {
			t.Fatalf("inline clear failed: query=%q clears=%d dialog=%v", query, clears, dialog)
		}

		// Typing a new query then pressing Escape leaves query intact and lets the dialog dismiss.
		tt.Type("keep")
		tt.Frame()
		if query != "keep" {
			t.Fatalf("query = %q, want keep", query)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if dialog || query != "keep" || clears != 1 {
			t.Fatalf("DisableEscapeClear did not let dialog handle Escape: dialog=%v query=%q clears=%d", dialog, query, clears)
		}
	})

	t.Run("Escape during IME preedit does not clear query", func(t *testing.T) {
		query := "abc"
		clears := 0
		var tt *ui.Tester
		var batch func()
		markOnKey := false
		tt = ui.NewTester(func(c *ui.Context) {
			if send := batch; send != nil {
				batch = nil
				send()
			}
			c.Root().ObserveInput(func(ev ui.InputEvent) {
				if markOnKey && ev.Kind == ui.InputKeyDown {
					markOnKey = false
					tt.Compose("ni", 2)
				}
			})
			c.SetTheme(theme.Theme(false))
			ui.Box(c).Width(260).Padding(12).Children(func() {
				c.Key("search")
				input.SearchInput(c, &query, input.SearchOptions{
					Placeholder:  "Find",
					Size:         theme.ControlSmall,
					ReduceMotion: true,
					OnClear:      func() { clears++ },
				})
			})
		}, 320, 100)

		if err := tt.Click("Find"); err != nil {
			t.Fatalf("focus search input: %v", err)
		}
		tt.Frame()

		// Pressing Escape while composing must not clear the committed query.
		tt.Compose("ni", 2)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if query != "abc" || clears != 0 {
			t.Fatalf("Escape during IME preedit cleared query: query=%q clears=%d", query, clears)
		}

		// Coalesced preedit + Escape in the same batch must also not clear.
		batch = func() {
			tt.Compose("", 0)
			markOnKey = true
			tt.Key(0, ui.KeyEscape)
		}
		tt.Frame()
		tt.Frame()
		if markOnKey || query != "abc" || clears != 0 {
			t.Fatalf("coalesced preedit Escape cleared query: delivered=%v query=%q clears=%d", !markOnKey, query, clears)
		}

		// After canceling composition, an ordinary Escape clears the query.
		tt.Compose("", 0)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if query != "" || clears != 1 {
			t.Fatalf("ordinary Escape after preedit did not clear: query=%q clears=%d", query, clears)
		}
	})
}
