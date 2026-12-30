package picker_test

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func providerChoices() []picker.SelectOption {
	return []picker.SelectOption{
		{ID: "claude", Label: "Claude"},
		{ID: "openai", Label: "OpenAI"},
		{ID: "kimi", Label: "Kimi"},
		{ID: "qwen", Label: "Qwen"},
		{ID: "locked", Label: "Unavailable", Disabled: true},
	}
}

func TestInlineMultiSelectOpenCountInputStartClearAndRestore(t *testing.T) {
	t.Run("inline-search-flow-updates-and-clear", func(t *testing.T) {
		ids := ui.NewSignalFunc([]string{"claude", "openai"}, slices.Equal)
		query := ui.NewSignal("")
		changes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(480), s.Padding(12)).Children(func() {
				picker.MultiSelect(ids, providerChoices(), picker.MultiSelectOptions{
					SelectOptions: picker.SelectOptions{
						Label:       prop.Str("Service provider"),
						Placeholder: prop.Str("Choose service providers"),
						Query:       query,
						Clearable:   true,
						OnChange:    func() { changes++ },
					},
				})
			})
		}, testkit.WithSize(520, 420), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		// Closed state shows full summary, unique clear button, and no open-only count.
		if !h.HasExactText("Claude, OpenAI") || h.HasText("2 selected") {
			t.Fatalf("closed texts = %v, want full summary without count", h.Texts())
		}
		checkClear := func() {
			t.Helper()
			count := 0
			for _, a := range h.AccessAll() {
				if a.Role != ui.RoleButton {
					continue
				}
				switch a.Name {
				case "Clear selection":
					count++
				case "Toggle options":
				default:
					t.Fatalf("unexpected extra button %q", a.Name)
				}
			}
			if count != 1 {
				t.Fatalf("got %d clear buttons, want one", count)
			}
		}
		checkClear()

		// Open inline search: input starts at leading edge, count sits beside Clear.
		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Service provider")
		h.Frame()
		cb := h.MustAccessByRole(ui.RoleComboBox, "Service provider")
		if !cb.Expanded || !cb.Focused || cb.Description != "Claude, OpenAI" || cb.Value != "" {
			t.Fatalf("open combobox = %+v", cb)
		}
		caret, ok := h.TextCaret()
		if !ok || caret.X < cb.Bounds.X-1 || caret.X > cb.Bounds.X+2 {
			t.Fatalf("open multi caret not at input start: caret=%v ok=%t cb=%v", caret, ok, cb.Bounds)
		}
		if h.HasExactText("Claude, OpenAI") {
			t.Fatal("closed summary stayed visible while inline multi search is open")
		}
		countRect, ok := h.Find("2 selected")
		if !ok {
			t.Fatalf("missing selected count while open: %v", h.Texts())
		}
		checkClear()
		clearBtn := h.MustAccessByRole(ui.RoleButton, "Clear selection")
		toggleBtn := h.MustAccessByRole(ui.RoleButton, "Toggle options")
		if !(cb.Bounds.X < countRect.X && countRect.X+countRect.W <= clearBtn.Bounds.X+1 && clearBtn.Bounds.X < toggleBtn.Bounds.X) {
			t.Fatalf("unexpected open trigger geometry: cb=%v count=%v clear=%v toggle=%v", cb.Bounds, countRect, clearBtn.Bounds, toggleBtn.Bounds)
		}
		startX := cb.Bounds.X

		// Clicking the count does not steal focus, close the popup, or mutate selection.
		h.ClickAt(countRect.Center())
		h.Frame()
		cb = h.MustAccessByRole(ui.RoleComboBox, "Service provider")
		if !cb.Expanded || !cb.Focused || !slices.Equal(ids.Peek(), []string{"claude", "openai"}) || changes != 0 {
			t.Fatalf("clicking count disturbed state: cb=%+v ids=%v changes=%d", cb, ids.Peek(), changes)
		}

		// Typing "qw" keeps input start anchored and preserves the real selection count.
		h.Type("qw")
		h.Frame()
		cb = h.MustAccessByRole(ui.RoleComboBox, "Service provider")
		if cb.Bounds.X != startX || query.Peek() != "qw" || cb.Description != "Claude, OpenAI" {
			t.Fatalf("after typing qw: startX=%.1f cb=%+v query=%q", startX, cb, query.Peek())
		}
		checkClear()
		countAfterType, ok := h.Find("2 selected")
		if !ok || countAfterType.X+countAfterType.W > clearBtn.Bounds.X+1 {
			t.Fatalf("count missing or misaligned after typing qw: ok=%t rect=%v clear=%v", ok, countAfterType, clearBtn.Bounds)
		}
		if _, ok := h.AccessByRole(ui.RoleListItem, "Qwen"); !ok {
			t.Fatal("expected Qwen to match qw")
		}

		// Keyboard confirm updates count while keeping popup open and input focused.
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if !slices.Equal(ids.Peek(), []string{"claude", "openai", "qwen"}) || query.Peek() != "" || changes != 1 {
			t.Fatalf("after Enter confirm: ids=%v query=%q changes=%d", ids.Peek(), query.Peek(), changes)
		}
		cb = h.MustAccessByRole(ui.RoleComboBox, "Service provider")
		if active, _ := h.TextInputActive(); !cb.Expanded || !h.Focused("Service provider") || !active || cb.Description != "Claude, OpenAI, Qwen" || !h.HasExactText("3 selected") {
			t.Fatalf("post-confirm state = %+v focused=%t active=%t texts=%v", cb, h.Focused("Service provider"), active, h.Texts())
		}

		// External update with disabled, missing, and duplicate IDs counts all real entries.
		ids.Set([]string{"claude", "locked", "missing", "claude"})
		h.Frame()
		cb = h.MustAccessByRole(ui.RoleComboBox, "Service provider")
		if active, _ := h.TextInputActive(); !h.Focused("Service provider") || !active || cb.Description != "Claude, Unavailable, missing, Claude" || !h.HasExactText("4 selected") {
			t.Fatalf("external mixed selection state = %+v focused=%t active=%t texts=%v", cb, h.Focused("Service provider"), active, h.Texts())
		}

		// Live locale and theme switches update count copy and paint without remounting input.
		h.SetLocale("zh-Hans")
		h.Frame()
		if !h.HasExactText("已选 4 项") || !h.Focused("Service provider") {
			t.Fatalf("zh-Hans count/focus failed: texts=%v", h.Texts())
		}
		h.SetLocale("en")
		h.Frame()
		beforeTheme := bytes.Clone(h.Image().Pix)
		h.SetMode(theme.AppearanceDark)
		h.Frame()
		h.Frame()
		if bytes.Equal(beforeTheme, h.Image().Pix) || !h.Focused("Service provider") {
			t.Fatal("live theme switch failed to repaint or lost input focus")
		}

		// External empty selection hides count and clear button while keeping input focused.
		ids.Set(nil)
		h.Frame()
		if h.HasText("selected") {
			t.Fatalf("empty selection still displayed count: %v", h.Texts())
		}
		if _, ok := h.AccessByRole(ui.RoleButton, "Clear selection"); ok {
			t.Fatal("empty selection still displayed clear button")
		}
		if cb := h.MustAccessByRole(ui.RoleComboBox, "Service provider"); !h.Focused("Service provider") || cb.Placeholder != "Choose service providers" {
			t.Fatalf("empty open combobox = %+v focused=%t", cb, h.Focused("Service provider"))
		}

		// Closing restores full comma-separated summary.
		ids.Set([]string{"claude", "openai"})
		h.Frame()
		h.Key(0, ui.KeyEscape)
		h.Frame()
		if cb := h.MustAccessByRole(ui.RoleComboBox, "Service provider"); cb.Expanded {
			t.Fatal("Escape did not close popup")
		}
		if !h.HasExactText("Claude, OpenAI") || h.HasText("2 selected") {
			t.Fatalf("closed restore texts = %v", h.Texts())
		}

		// Reopen, type "qw", click Clear: clears selection + query, closes popup, fires OnChange once.
		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Service provider")
		h.Type("qw")
		h.Frame()
		pickerClickRole(t, h.Tester, ui.RoleButton, "Clear selection")
		h.Frame()
		if len(ids.Peek()) != 0 || query.Peek() != "" || changes != 2 {
			t.Fatalf("clear click failed: ids=%v query=%q changes=%d", ids.Peek(), query.Peek(), changes)
		}
		if cb := h.MustAccessByRole(ui.RoleComboBox, "Service provider"); cb.Expanded || cb.Placeholder != "Choose service providers" {
			t.Fatalf("post-clear combobox = %+v", cb)
		}
		if h.HasText("selected") {
			t.Fatalf("post-clear still showed count: %v", h.Texts())
		}
	})

	t.Run("non-clearable-never-adds-clear-action", func(t *testing.T) {
		ids := ui.NewSignalFunc([]string{"claude", "openai"}, slices.Equal)
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
				picker.MultiSelect(ids, providerChoices(), picker.MultiSelectOptions{
					SelectOptions: picker.SelectOptions{
						Label:     prop.Str("Providers"),
						Query:     query,
						Clearable: false,
					},
				})
			})
		}, testkit.WithSize(460, 320), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Providers")
		h.Type("qw")
		h.Frame()
		if !h.HasExactText("2 selected") {
			t.Fatalf("non-clearable open multi select missing count: %v", h.Texts())
		}
		if _, ok := h.AccessByRole(ui.RoleButton, "Clear selection"); ok {
			t.Fatal("non-clearable multi select unexpectedly mounted Clear selection")
		}
	})

	t.Run("other-hosts-keep-original-trigger-rules", func(t *testing.T) {
		for _, tc := range []struct {
			name        string
			withQuery   bool
			removable   bool
			popupSearch bool
			role        ui.AccessRole
		}{
			{"nil-query", false, false, false, ui.RoleComboBox},
			{"removable", true, true, false, ui.RoleComboBox},
			{"popup-search", true, false, true, ui.RolePopUpButton},
		} {
			t.Run(tc.name, func(t *testing.T) {
				ids := ui.NewSignalFunc([]string{"claude", "openai"}, slices.Equal)
				query := ui.NewSignal("")
				h := testkit.New(t, func() {
					o := picker.SelectOptions{
						Label:       prop.Str("Providers"),
						Clearable:   true,
						PopupSearch: tc.popupSearch,
					}
					if tc.withQuery {
						o.Query = query
					}
					ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
						picker.MultiSelect(ids, providerChoices(), picker.MultiSelectOptions{
							SelectOptions: o,
							Removable:     tc.removable,
						})
					})
				}, testkit.WithSize(460, 360), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				pickerClickRole(t, h.Tester, tc.role, "Providers")
				h.Frame()
				if h.HasText("2 selected") {
					t.Fatalf("%s unexpectedly showed inline open count: %v", tc.name, h.Texts())
				}
				if !tc.removable && !h.HasExactText("Claude, OpenAI") {
					t.Fatalf("%s lost its original trigger summary while open: %v", tc.name, h.Texts())
				}
			})
		}
	})
}

func TestInlineSingleSelectOpenPlaceholderCaretAndMinimal(t *testing.T) {
	t.Run("default-inline-single-search", func(t *testing.T) {
		selected := ui.NewSignal("claude")
		query := ui.NewSignal("")
		changes := 0
		choices := providerChoices()
		choices[0].Icon = icons.Folder()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
				picker.Select(selected, choices, picker.SelectOptions{
					Label:       prop.Str("Provider"),
					Placeholder: prop.Str("Choose a provider"),
					Query:       query,
					Clearable:   true,
					OnChange:    func() { changes++ },
				})
			})
		}, testkit.WithSize(460, 380), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		// Closed shows primary label with empty input placeholder.
		cb := h.MustAccessByRole(ui.RoleComboBox, "Provider")
		if cb.Placeholder != "" || cb.Description != "Claude" || !h.HasExactText("Claude") {
			t.Fatalf("closed single select = %+v texts=%v", cb, h.Texts())
		}

		// Open uses old value as placeholder with caret at start, empty Query, no fake select-all.
		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Provider")
		h.Frame()
		cb = h.MustAccessByRole(ui.RoleComboBox, "Provider")
		if !cb.Expanded || !cb.Focused || cb.Placeholder != "Claude" || cb.Description != "Claude" ||
			cb.Value != "" || query.Peek() != "" {
			t.Fatalf("open single search combobox = %+v query=%q", cb, query.Peek())
		}
		caret, ok := h.TextCaret()
		if !ok || caret.X < cb.Bounds.X-1 || caret.X > cb.Bounds.X+2 {
			t.Fatalf("open single caret not at input start: caret=%v ok=%t cb=%v", caret, ok, cb.Bounds)
		}
		startX := cb.Bounds.X

		// Typing keeps start edge fixed; backspacing to empty restores old value placeholder.
		h.Type("ki")
		h.Frame()
		cb = h.MustAccessByRole(ui.RoleComboBox, "Provider")
		if cb.Bounds.X != startX || query.Peek() != "ki" || selected.Peek() != "claude" {
			t.Fatalf("after typing ki: startX=%.1f cb=%+v query=%q selected=%q", startX, cb, query.Peek(), selected.Peek())
		}
		h.Key(0, ui.KeyBackspace)
		h.Key(0, ui.KeyBackspace)
		h.Frame()
		cb = h.MustAccessByRole(ui.RoleComboBox, "Provider")
		if query.Peek() != "" || cb.Value != "" || cb.Placeholder != "Claude" {
			t.Fatalf("after backspacing to empty: cb=%+v query=%q", cb, query.Peek())
		}
		if caretAfter, ok := h.TextCaret(); !ok || caretAfter.X < cb.Bounds.X-1 || caretAfter.X > cb.Bounds.X+2 {
			t.Fatalf("caret after backspace not back at input start: caret=%v ok=%t cb=%v", caretAfter, ok, cb.Bounds)
		}

		// External selection updates refresh placeholder without remounting or losing focus.
		selected.Set("openai")
		h.Frame()
		if cb := h.MustAccessByRole(ui.RoleComboBox, "Provider"); !h.Focused("Provider") || cb.Placeholder != "OpenAI" || cb.Description != "OpenAI" {
			t.Fatalf("external update while open = %+v focused=%t", cb, h.Focused("Provider"))
		}
		selected.Set("")
		h.Frame()
		if cb := h.MustAccessByRole(ui.RoleComboBox, "Provider"); !h.Focused("Provider") || cb.Placeholder != "Choose a provider" {
			t.Fatalf("external clear while open = %+v focused=%t", cb, h.Focused("Provider"))
		}
		selected.Set("claude")
		h.Frame()

		// IME composition Enter does not commit prematurely; committed text confirms cleanly.
		h.Compose("Qw", 2)
		h.Key(0, ui.KeyEnter)
		if selected.Peek() != "claude" || changes != 0 {
			t.Fatalf("IME Enter committed prematurely: selected=%q changes=%d", selected.Peek(), changes)
		}
		h.Type("Qwen")
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if selected.Peek() != "qwen" || query.Peek() != "" || changes != 1 {
			t.Fatalf("committed single selection failed: selected=%q query=%q changes=%d", selected.Peek(), query.Peek(), changes)
		}
		if cb := h.MustAccessByRole(ui.RoleComboBox, "Provider"); cb.Expanded || cb.Placeholder != "" || cb.Description != "Qwen" {
			t.Fatalf("closed post-confirm single = %+v", cb)
		}
	})

	t.Run("minimal-narrow-truncates-cleanly-when-open", func(t *testing.T) {
		selected := ui.NewSignal("long")
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(160), s.Padding(8)).Children(func() {
				picker.Select(selected, []picker.SelectOption{
					{ID: "long", Label: "Stable release channel with extended details"},
					{ID: "beta", Label: "Beta"},
				}, picker.SelectOptions{
					Label:     prop.Str("Channel"),
					Variant:   picker.SelectMinimal,
					Query:     query,
					Clearable: true,
				})
			})
		}, testkit.WithSize(180, 260), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Channel")
		h.Frame()
		grp := h.MustAccessByRole(ui.RoleGroup, "Channel")
		cb := h.MustAccessByRole(ui.RoleComboBox, "Channel")
		clearBtn := h.MustAccessByRole(ui.RoleButton, "Clear selection")
		toggleBtn := h.MustAccessByRole(ui.RoleButton, "Toggle options")
		if grp.Bounds.H != 24 || cb.Bounds.H != 24 || cb.Bounds.W < 40 {
			t.Fatalf("minimal open editor collapsed or wrapped: grp=%v cb=%v", grp.Bounds, cb.Bounds)
		}
		if cb.Bounds.X+cb.Bounds.W > clearBtn.Bounds.X+1 || toggleBtn.Bounds.X+toggleBtn.Bounds.W > grp.Bounds.X+grp.Bounds.W+1 {
			t.Fatalf("minimal open editor overflowed actions: grp=%v cb=%v clear=%v toggle=%v", grp.Bounds, cb.Bounds, clearBtn.Bounds, toggleBtn.Bounds)
		}
		if cb.Placeholder != "Stable release channel with extended details" || query.Peek() != "" {
			t.Fatalf("minimal open placeholder=%q query=%q", cb.Placeholder, query.Peek())
		}
	})
}

func TestMinimalMultiSelectLongQueryPreservesCount(t *testing.T) {
	for _, tc := range []struct{ locale, count string }{{"en", "2 selected"}, {"zh-Hans", "已选 2 项"}} {
		t.Run(tc.locale, func(t *testing.T) {
			ids := ui.NewSignalFunc([]string{"claude", "openai"}, slices.Equal)
			query := ui.NewSignal("")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(164)).Children(func() {
					picker.MultiSelect(ids, providerChoices(), picker.MultiSelectOptions{
						SelectOptions: picker.SelectOptions{Label: prop.Str("Providers"), Variant: picker.SelectMinimal, Clearable: true, Query: query},
					})
				})
			}, testkit.WithSize(180, 300), testkit.WithReduceMotion(true))
			h.SetLocale(tc.locale)
			h.Frame()
			pickerClickRole(t, h.Tester, ui.RoleComboBox, "Providers")
			h.Frame()
			before := h.MustFind(tc.count)
			h.Type(strings.Repeat("W", 200))
			h.Frame()
			count := h.MustFind(tc.count)
			input := h.MustAccessByRole(ui.RoleComboBox, "Providers").Bounds
			if count.W < before.W || input.W < 32 || input.X+input.W > count.X || count.X+count.W > 164 {
				t.Fatalf("long query squeezed or overlapped the count: input=%v count=%v -> %v", input, before, count)
			}
		})
	}
}

func TestInlineMultiSelectRTLNarrowIMEVirtualAndAppearances(t *testing.T) {
	t.Run("rtl-layout", func(t *testing.T) {
		ids := ui.NewSignalFunc([]string{"claude", "openai"}, slices.Equal)
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Direction(ui.RightToLeft).Style(s.Width(420), s.Padding(12)).Children(func() {
				picker.MultiSelect(ids, providerChoices(), picker.MultiSelectOptions{
					SelectOptions: picker.SelectOptions{
						Label:     prop.Str("Providers"),
						Query:     query,
						Clearable: true,
					},
				})
			})
		}, testkit.WithSize(460, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Providers")
		h.Frame()
		cb := h.MustAccessByRole(ui.RoleComboBox, "Providers")
		countRect, ok := h.Find("2 selected")
		if !ok {
			t.Fatalf("missing RTL count: %v", h.Texts())
		}
		clearBtn := h.MustAccessByRole(ui.RoleButton, "Clear selection")
		toggleBtn := h.MustAccessByRole(ui.RoleButton, "Toggle options")
		if !(toggleBtn.Bounds.X < clearBtn.Bounds.X && clearBtn.Bounds.X+clearBtn.Bounds.W <= countRect.X+1 && countRect.X+countRect.W <= cb.Bounds.X+1) {
			t.Fatalf("RTL order wrong: toggle=%v clear=%v count=%v cb=%v", toggleBtn.Bounds, clearBtn.Bounds, countRect, cb.Bounds)
		}
		rightEdge := cb.Bounds.X + cb.Bounds.W
		if caret, ok := h.TextCaret(); !ok || caret.X < rightEdge-3 || caret.X > rightEdge+1 {
			t.Fatalf("RTL caret not at reading start: caret=%v ok=%t cb=%v", caret, ok, cb.Bounds)
		}
		h.Type("qw")
		h.Frame()
		cbAfter := h.MustAccessByRole(ui.RoleComboBox, "Providers")
		if cbAfter.Bounds.X+cbAfter.Bounds.W != rightEdge {
			t.Fatalf("RTL typing shifted input start edge: %.1f -> %.1f", rightEdge, cbAfter.Bounds.X+cbAfter.Bounds.W)
		}
	})

	t.Run("narrow-width-and-ime", func(t *testing.T) {
		ids := ui.NewSignalFunc([]string{"claude", "openai"}, slices.Equal)
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(180), s.Padding(8)).Children(func() {
				picker.MultiSelect(ids, providerChoices(), picker.MultiSelectOptions{
					SelectOptions: picker.SelectOptions{
						Label:     prop.Str("Providers"),
						Query:     query,
						Clearable: true,
					},
				})
			})
		}, testkit.WithSize(200, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Providers")
		h.Frame()
		grp := h.MustAccessByRole(ui.RoleGroup, "Providers")
		cb := h.MustAccessByRole(ui.RoleComboBox, "Providers")
		countRect, ok := h.Find("2 selected")
		clearBtn := h.MustAccessByRole(ui.RoleButton, "Clear selection")
		toggleBtn := h.MustAccessByRole(ui.RoleButton, "Toggle options")
		if !ok || grp.Bounds.H > 38 || cb.Bounds.W < 36 {
			t.Fatalf("narrow open trigger wrapped or squeezed input: grp=%v cb=%v countOK=%t", grp.Bounds, cb.Bounds, ok)
		}
		if countRect.X+countRect.W > clearBtn.Bounds.X+1 || toggleBtn.Bounds.X+toggleBtn.Bounds.W > grp.Bounds.X+grp.Bounds.W+1 {
			t.Fatalf("narrow open trigger overflowed: grp=%v cb=%v count=%v clear=%v toggle=%v", grp.Bounds, cb.Bounds, countRect, clearBtn.Bounds, toggleBtn.Bounds)
		}

		// The tester consumes plain Enter during composition.
		// TestComboEnterDeliveredDuringPreedit covers delivery to the handler.
		h.Compose("Qw", 2)
		h.Frame()
		if !h.HasExactText("2 selected") || !h.Focused("Providers") {
			t.Fatalf("IME composition disturbed count or focus: texts=%v", h.Texts())
		}
		h.Key(0, ui.KeyEnter)
		if !slices.Equal(ids.Peek(), []string{"claude", "openai"}) {
			t.Fatalf("IME Enter prematurely toggled selection: %v", ids.Peek())
		}
		h.Type("Qwen")
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if !slices.Equal(ids.Peek(), []string{"claude", "openai", "qwen"}) || !h.HasExactText("3 selected") {
			t.Fatalf("post-IME confirm failed: ids=%v texts=%v", ids.Peek(), h.Texts())
		}
	})

	t.Run("eager-and-virtual-appearances", func(t *testing.T) {
		for _, count := range []int{8, 200} {
			choices := make([]picker.SelectOption, count)
			for i := range choices {
				id := strconv.Itoa(i)
				choices[i] = picker.SelectOption{ID: id, Label: fmt.Sprintf("Option %03d", i)}
			}
			for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
				t.Run(fmt.Sprintf("n=%d/%s", count, mode), func(t *testing.T) {
					ids := ui.NewSignalFunc([]string{"0", "1"}, slices.Equal)
					query := ui.NewSignal("")
					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(360), s.Padding(12)).Children(func() {
							picker.MultiSelect(ids, choices, picker.MultiSelectOptions{
								SelectOptions: picker.SelectOptions{
									Label:     prop.Str("Items"),
									Query:     query,
									Clearable: true,
								},
							})
						})
					}, testkit.WithSize(400, 420), testkit.WithMode(mode), testkit.WithReduceMotion(true))
					h.SetLocale("en")
					h.Frame()
					tok := h.Tokens().Peek()

					pickerClickRole(t, h.Tester, ui.RoleComboBox, "Items")
					h.Key(0, ui.KeyDown)
					h.Key(0, ui.KeyDown)
					h.Key(0, ui.KeyDown) // Active row = Option 002; Option 000 & 001 are resting selected.
					h.Frame()

					if !h.HasExactText("2 selected") {
						t.Fatalf("missing count in n=%d %s popup: %v", count, mode, h.Texts())
					}
					if count > 128 && countMountedOptions(h) > 24 {
						t.Fatalf("virtual list mounted too many rows: %d", countMountedOptions(h))
					}

					selRow := h.MustAccessByRole(ui.RoleListItem, "Option 000")
					actRow := h.MustAccessByRole(ui.RoleListItem, "Option 002")
					if !selRow.Selected || selRow.Focused || actRow.Selected || !actRow.Focused {
						t.Fatalf("row semantics wrong: sel=%+v act=%+v", selRow, actRow)
					}

					img := h.Image()
					wantRest := pickerPixel(theme.Composite(tok.RestingSurface(s.Transparent), tok.Surface.Overlay))
					wantActive := pickerPixel(tok.MenuRowSurface(false, true, false))
					gotRest := img.RGBAAt(int(selRow.Bounds.X+selRow.Bounds.W-12), int(selRow.Bounds.Y+selRow.Bounds.H/2))
					gotActive := img.RGBAAt(int(actRow.Bounds.X+actRow.Bounds.W-12), int(actRow.Bounds.Y+actRow.Bounds.H/2))
					if gotRest != wantRest || gotActive != wantActive || gotRest == gotActive {
						t.Fatalf("mode=%s n=%d fills: restingSelected=%v (want %v) active=%v (want %v)",
							mode, count, gotRest, wantRest, gotActive, wantActive)
					}
					if tok.Traits.StrongBorders {
						if got := img.RGBAAt(int(actRow.Bounds.X+actRow.Bounds.W/2), int(actRow.Bounds.Y)); got != pickerPixel(tok.Focus.Ring) {
							t.Fatalf("mode=%s active row missing strong highlight border: got %v want %v", mode, got, tok.Focus.Ring)
						}
					}

					h.Key(0, ui.KeyEnter)
					h.Frame()
					if !slices.Equal(ids.Peek(), []string{"0", "1", "2"}) || !h.HasExactText("3 selected") {
						t.Fatalf("toggle in n=%d %s failed: ids=%v texts=%v", count, mode, ids.Peek(), h.Texts())
					}
				})
			}
		}
	})
}

func TestSelectPopupKeyboardFocusRingUnclipped(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode theme.AppearanceMode
		hc   bool
	}{
		{"light", theme.AppearanceLight, false},
		{"dark", theme.AppearanceDark, false},
		{"black", theme.AppearanceBlack, false},
		{"light-hc", theme.AppearanceLight, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := ui.NewSignal("claude")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(360), s.Padding(16)).Children(func() {
					picker.Select(selected, providerChoices(), picker.SelectOptions{
						Label: prop.Str("Service provider"),
					})
				})
			}, testkit.WithSize(400, 380), testkit.WithMode(tc.mode), testkit.WithHighContrast(tc.hc), testkit.WithReduceMotion(true))
			tok := h.Tokens().Peek()
			ring := pickerPixel(tok.Focus.Ring)

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Service provider")
			h.Key(0, ui.KeyDown) // Focus OpenAI with keyboard focus ring.
			h.Frame()

			claude := h.MustAccessByRole(ui.RoleListItem, "Claude")
			openai := h.MustAccessByRole(ui.RoleListItem, "OpenAI")
			kimi := h.MustAccessByRole(ui.RoleListItem, "Kimi")
			if !claude.Selected || !openai.Focused {
				t.Fatalf("unexpected row state: claude=%+v openai=%+v", claude, openai)
			}

			assertAllEdges := func(label string, r ui.Rect) {
				t.Helper()
				img := h.Image()
				for _, pt := range []struct {
					side string
					x, y int
				}{
					{"left", int(r.X), int(r.Y + r.H/2)},
					{"right", int(r.X + r.W - 1), int(r.Y + r.H/2)},
					{"top", int(r.X + r.W/2), int(r.Y)},
					{"bottom", int(r.X + r.W/2), int(r.Y + r.H - 1)},
				} {
					if got := img.RGBAAt(pt.x, pt.y); got != ring {
						t.Errorf("%s %s focus edge at (%d,%d) = %v, want %v (bounds=%v)", label, pt.side, pt.x, pt.y, got, ring, r)
					}
				}
			}

			assertAllEdges("OpenAI", openai.Bounds)

			// Focus ring stays inside OpenAI and does not bleed into Claude or Kimi.
			img := h.Image()
			if got := img.RGBAAt(int(claude.Bounds.X+claude.Bounds.W/2), int(claude.Bounds.Y+claude.Bounds.H-1)); got == ring {
				t.Errorf("OpenAI focus ring bled into Claude bottom edge: %v", got)
			}
			if got := img.RGBAAt(int(kimi.Bounds.X+kimi.Bounds.W/2), int(kimi.Bounds.Y)); got == ring {
				t.Errorf("OpenAI focus ring bled into Kimi top edge: %v", got)
			}
			// Single-select selected row preserves its selection surface fill (distinct from resting Kimi).
			overlayGround := theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas)
			wantSingleSel := pickerPixel(theme.Composite(tok.Selection.Surface, overlayGround))
			gotClaude := img.RGBAAt(int(claude.Bounds.X+claude.Bounds.W/2), int(claude.Bounds.Y+claude.Bounds.H/2))
			gotKimi := img.RGBAAt(int(kimi.Bounds.X+kimi.Bounds.W/2), int(kimi.Bounds.Y+kimi.Bounds.H/2))
			channelClose := func(a, b uint8) bool { return int(a)-int(b) <= 1 && int(b)-int(a) <= 1 }
			if gotClaude == gotKimi || !channelClose(gotClaude.R, wantSingleSel.R) || !channelClose(gotClaude.G, wantSingleSel.G) || !channelClose(gotClaude.B, wantSingleSel.B) {
				t.Errorf("single-select selected row fill = %v (kimi=%v), want ~%v", gotClaude, gotKimi, wantSingleSel)
			}

			// First row (Claude) also renders an unclipped 4-sided focus ring at the top of ScrollView.
			h.Key(0, ui.KeyUp)
			h.Frame()
			claude = h.MustAccessByRole(ui.RoleListItem, "Claude")
			if !claude.Focused {
				t.Fatalf("KeyUp did not focus Claude: %+v", claude)
			}
			assertAllEdges("Claude", claude.Bounds)
		})
	}
}

func TestSearchableSelectUnfocusedActivationFocusesSearchInput(t *testing.T) {
	t.Run("inline-single-select", func(t *testing.T) {
		val := ui.NewSignal("")
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(360), s.Padding(12), s.Gap(8)).Children(func() {
				ui.Button("Outside")
				ui.Box().KeepFocus().Children(func() {
					picker.Select(val, providerChoices(), picker.SelectOptions{
						Label: prop.Str("Provider"),
						Query: query,
					})
				})
			})
		}, testkit.WithSize(420, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustClick("Outside")
		cb := h.MustAccessByRole(ui.RoleComboBox, "Provider")
		h.ClickAt(cb.Bounds.Center())
		h.Frame()

		cb = h.MustAccessByRole(ui.RoleComboBox, "Provider")
		if !cb.Expanded || !cb.Focused {
			t.Fatalf("unfocused activation did not open and focus inline single search: %+v", cb)
		}
		h.Type("Ki")
		h.Frame()
		if query.Peek() != "Ki" {
			t.Fatalf("typing after unfocused open did not filter: query=%q", query.Peek())
		}
	})

	t.Run("inline-multi-select", func(t *testing.T) {
		ids := ui.NewSignalFunc([]string{"claude"}, slices.Equal)
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(360), s.Padding(12), s.Gap(8)).Children(func() {
				ui.Button("Outside")
				ui.Box().KeepFocus().Children(func() {
					picker.MultiSelect(ids, providerChoices(), picker.MultiSelectOptions{
						SelectOptions: picker.SelectOptions{
							Label: prop.Str("Providers"),
							Query: query,
						},
					})
				})
			})
		}, testkit.WithSize(420, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustClick("Outside")
		cb := h.MustAccessByRole(ui.RoleComboBox, "Providers")
		h.ClickAt(cb.Bounds.Center())
		h.Frame()

		cb = h.MustAccessByRole(ui.RoleComboBox, "Providers")
		if !cb.Expanded || !cb.Focused {
			t.Fatalf("unfocused activation did not open and focus multi search: %+v", cb)
		}
		h.Type("Ki")
		h.Frame()
		if query.Peek() != "Ki" {
			t.Fatalf("typing after unfocused open did not filter multi select: query=%q", query.Peek())
		}
	})

	t.Run("search-select", func(t *testing.T) {
		query := ui.NewSignal("")
		searchOpts := []picker.SearchOption{
			{ID: "claude", Label: "Claude"},
			{ID: "openai", Label: "OpenAI"},
			{ID: "kimi", Label: "Kimi"},
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(360), s.Padding(12), s.Gap(8)).Children(func() {
				ui.Button("Outside")
				ui.Box().KeepFocus().Children(func() {
					picker.SearchSelect(query, "", searchOpts, picker.SearchOptions{
						Label: prop.Str("Search provider"),
					})
				})
			})
		}, testkit.WithSize(420, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustClick("Outside")
		cb := h.MustAccessByRole(ui.RoleComboBox, "Search provider")
		h.ClickAt(cb.Bounds.Center())
		h.Frame()

		cb = h.MustAccessByRole(ui.RoleComboBox, "Search provider")
		if !cb.Expanded || !cb.Focused {
			t.Fatalf("unfocused activation did not open and focus SearchSelect: %+v", cb)
		}
		h.Type("Ki")
		h.Frame()
		if query.Peek() != "Ki" {
			t.Fatalf("typing after unfocused open did not filter SearchSelect: query=%q", query.Peek())
		}
	})
}

func TestInlineClearClickSequence(t *testing.T) {
	ids := ui.NewSignalFunc([]string{"0"}, slices.Equal)
	h := testkit.New(t, func() {
		picker.MultiSelect(ids, itemChoices(50, false, false), picker.MultiSelectOptions{
			SelectOptions: picker.SelectOptions{Label: prop.Str("Providers"), Query: ui.NewSignal(""), Clearable: true},
		})
	}, testkit.WithSize(480, 400), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	p := h.MustAccessByRole(ui.RoleButton, "Clear selection").Bounds.Center()
	for _, n := range []int{1, 2} {
		h.ClickCount(p, n)
		if len(ids.Peek()) != 0 || h.MustAccessByRole(ui.RoleComboBox, "Providers").Expanded {
			t.Fatalf("click %d: expected empty, closed field", n)
		}
	}
	h.Advance(time.Second)
	h.ClickAt(p)
	if !h.MustAccessByRole(ui.RoleComboBox, "Providers").Expanded {
		t.Fatal("fresh press did not open the list")
	}
	h.Key(0, ui.KeyEscape)
	ids.Set([]string{"0"})
	h.Frame()
	h.ClickAt(p)
	h.ClickAt(h.MustAccessByRole(ui.RoleComboBox, "Providers").Bounds.Center())
	if !h.MustAccessByRole(ui.RoleComboBox, "Providers").Expanded {
		t.Fatal("quick click elsewhere was blocked")
	}
	before := h.MustAccessByRole(ui.RoleListItem, "Item 004").Bounds
	p = before.Center()
	h.FingerDown(p)
	for range 4 {
		p.Y -= 13
		h.FingerMove(p)
	}
	h.FingerUp(p)
	if after := h.MustAccessByRole(ui.RoleListItem, "Item 004").Bounds; after.Y >= before.Y-10 || len(ids.Peek()) != 0 {
		t.Fatalf("swipe: before=%v after=%v selection=%v", before, after, ids.Peek())
	}
}

func TestInlineClearReplacement(t *testing.T) {
	for _, single := range []bool{false, true} {
		h := testkit.New(t, func() {
			o := picker.SelectOptions{Label: prop.Str("Provider"), Clearable: true, Query: ui.NewSignal("")}
			if single {
				picker.Select(ui.NewSignal("claude"), providerChoices(), o)
				return
			}
			o.Variant = picker.SelectMinimal
			picker.MultiSelect(ui.NewSignalFunc([]string{"claude"}, slices.Equal), providerChoices(), picker.MultiSelectOptions{SelectOptions: o})
		}, testkit.WithSize(480, 400), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		p := h.MustAccessByRole(ui.RoleButton, "Clear selection").Bounds.Center()
		h.ClickCount(p, 1)
		h.ClickCount(p, 2)
		if h.MustAccessByRole(ui.RoleComboBox, "Provider").Expanded {
			t.Errorf("replacement reopened after clear, single=%t", single)
		}
		h.ClickAt(h.MustAccessByRole(ui.RoleButton, "Toggle options").Bounds.Center())
		if !h.MustAccessByRole(ui.RoleComboBox, "Provider").Expanded {
			t.Errorf("fresh disclosure click failed, single=%t", single)
		}
	}
}
