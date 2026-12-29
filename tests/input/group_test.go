package input_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestInputGroupReorderRetainsFocusAndIndependentUndo(t *testing.T) {
	area := ui.NewSignal("")
	phone := ui.NewSignal("")
	var areaEl, phoneEl ui.Element
	segList := ui.NewSignalFunc([]input.InputSegment{
		{ID: "area", Value: area, Ref: &areaEl, Width: 88, Options: input.Options{Label: prop.Str("Area")}},
		{ID: "phone", Value: phone, Ref: &phoneEl, Options: input.Options{Label: prop.Str("Phone")}},
	}, func(_, _ []input.InputSegment) bool { return false })

	h := testkit.New(t, func() {
		input.Group("Contact", segList)
	}, testkit.WithSize(340, 100))

	if err := h.Click("Area"); err != nil {
		t.Fatal(err)
	}
	h.Type("021")
	if err := h.Click("Phone"); err != nil {
		t.Fatal(err)
	}
	h.Type("123")
	rev := slices.Clone(segList.Peek())
	slices.Reverse(rev)
	segList.Set(rev)
	h.Frame()
	if !h.Focused("Phone") || area.Peek() != "021" || phone.Peek() != "123" {
		t.Fatal("reorder changed the native focus or independent drafts")
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	if phone.Peek() != "" || area.Peek() != "021" {
		t.Fatalf("phone undo crossed editors or was remounted: area=%q phone=%q", area.Peek(), phone.Peek())
	}
	if err := h.Click("Area"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	if area.Peek() != "" || phone.Peek() != "" {
		t.Fatalf("area undo was not retained independently: area=%q phone=%q", area.Peek(), phone.Peek())
	}
}

func TestActionInputObserversRunOnceWithCurrentDraft(t *testing.T) {
	value := ui.NewSignal("")
	var changes, actions []string
	var ed *ui.TextInputElement

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			ed = input.ActionInput(value, input.ActionInputOptions{
				Input:    input.Options{Label: prop.Str("Query")},
				Action:   prop.Str("Find"),
				OnSubmit: func(v string) { actions = append(actions, v) },
			}).OnChange(func() { changes = append(changes, value.Peek()) })
		})
	}, testkit.WithSize(340, 100))

	if ed == nil || !ed.Valid() {
		t.Fatal("ActionInput returned invalid editor")
	}
	if err := h.Click("Query"); err != nil {
		t.Fatal(err)
	}
	h.Type("current")
	h.Key(0, ui.KeyEnter)
	for range 3 {
		h.Frame()
	}
	if !slices.Equal(changes, []string{"current"}) ||
		!slices.Equal(actions, []string{"current"}) {
		t.Fatalf("notices repeated or observed an old draft: changes=%q actions=%q", changes, actions)
	}
	if err := h.Click("Find"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(actions, []string{"current", "current"}) || len(changes) != 1 {
		t.Fatal("button activation repeated an editor notice")
	}
}

func TestActionInputReadOnlyKeyboardSubmission(t *testing.T) {
	value := ui.NewSignal("unchanged")
	disabled := ui.NewSignal(false)
	busy := ui.NewSignal(false)
	var sent []string

	h := testkit.New(t, func() {
		input.ActionInput(value, input.ActionInputOptions{
			Input:    input.Options{Label: prop.Str("Query"), ReadOnly: prop.True},
			Action:   prop.Str("Find"),
			Busy:     busy.Get,
			OnSubmit: func(v string) { sent = append(sent, v) },
		}).Disabled(disabled)
	}, testkit.WithSize(340, 100))

	if err := h.Click("Query"); err != nil {
		t.Fatal(err)
	}
	h.Type("discard")
	h.Key(ui.Shift, ui.KeyEnter)
	h.Key(0, ui.KeyEnter)
	busy.Set(true)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	busy.Set(false)
	disabled.Set(true)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if value.Peek() != "unchanged" || !slices.Equal(sent, []string{"unchanged"}) {
		t.Fatalf("read-only keyboard action changed the draft or ignored its availability: value=%q sent=%q", value.Peek(), sent)
	}
}

func TestActionInputButtonRejectsSecondaryCaptureSteal(t *testing.T) {
	value := ui.NewSignal("hello")
	sent := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Gap(8)).Children(func() {
			ui.Button("Other")
			input.ActionInput(value, input.ActionInputOptions{
				Input:    input.Options{Label: prop.Str("Query")},
				Action:   prop.Str("Find"),
				OnSubmit: func(string) { sent++ },
			})
		})
	}, testkit.WithSize(340, 140), testkit.WithReduceMotion(true))
	h.Frame()

	other := h.MustAccessByRole(ui.RoleButton, "Other").Bounds.Center()
	btn := h.MustAccessByRole(ui.RoleButton, "Find").Bounds.Center()
	h.PressButton(other, 0, 1)
	h.PressButton(btn, 1, 1)
	h.ReleaseButton(btn, 0)
	h.ReleaseButton(btn, 1)
	h.Frame()
	if sent != 0 {
		t.Fatalf("ActionInput submit button fired %d times after secondary-button capture transfer", sent)
	}
}

func TestGroupFocusAcrossSegmentChanges(t *testing.T) {
	for _, change := range []string{"remove", "disable", "rebuild"} {
		t.Run(change, func(t *testing.T) {
			disabled := ui.NewSignal(false)
			rows := ui.NewSignalFunc([]input.InputSegment{
				{ID: "area", Disabled: disabled.Get, Options: input.Options{Label: prop.Str("Area")}},
				{ID: "phone", Options: input.Options{Label: prop.Str("Phone")}},
			}, nil)
			h := testkit.New(t, func() { input.Group("Contact", rows) }, testkit.WithSize(340, 100))
			h.MustClick("Area")
			want := "Phone"
			switch change {
			case "remove":
				rows.Set(rows.Peek()[1:])
			case "disable":
				disabled.Set(true)
			case "rebuild":
				next := slices.Clone(rows.Peek())
				next[0].Options.Password = true
				rows.Set(next)
				want = "Area"
			}
			h.SettleFrames(3)
			if !h.Focused(want) {
				t.Errorf("expected focus on %s", want)
			}
		})
	}
}

func TestSelectInputReadOnlyFocus(t *testing.T) {
	ro := ui.NewSignal(false)
	h := testkit.New(t, func() {
		input.SelectInput(ui.NewSignal("one"), ui.NewSignal(""), input.SelectInputOptions{
			SelectLabel: prop.Str("Kind"), Choices: func() []string { return []string{"one", "two"} },
			Input: input.Options{Label: prop.Str("Value"), ReadOnly: ro.Get},
		})
	}, testkit.WithSize(360, 220))
	h.Key(0, ui.KeyTab)
	if !h.Focused("Kind") {
		t.Fatal("trigger did not take focus")
	}
	ro.Set(true)
	h.SettleFrames(3)
	if !h.Focused("Value") {
		t.Error("read-only transition lost focus")
	}
}

func TestGroupSegmentFocusOrder(t *testing.T) {
	for _, mode := range []string{"static", "disable", "remove", "static-reveal", "disable-reveal", "remove-reveal", "rebuild-reveal"} {
		t.Run(mode, func(t *testing.T) {
			disabled := ui.NewSignal(false)
			items := []input.InputSegment{
				{ID: "a", Options: input.Options{Label: prop.Str("First")}},
				{ID: "b", Options: input.Options{Label: prop.Str("Middle")}, Disabled: disabled.Get},
				{ID: "c", Options: input.Options{Label: prop.Str("Last")}},
			}
			focus := "Middle"
			if strings.HasSuffix(mode, "-reveal") {
				items[1].Options.Password = true
				items[1].Options.Reveal = ui.NewSignal(false)
				focus = "Show password"
			}
			rows := ui.NewSignalFunc(items, nil)
			h := testkit.New(t, func() {
				if strings.HasPrefix(mode, "static") {
					input.Group("Contact", items)
				} else {
					input.Group("Contact", rows)
				}
			}, testkit.WithSize(460, 120))
			h.SetLocale("en")
			h.MustFocus(focus)
			want := "Last"
			switch {
			case strings.HasPrefix(mode, "remove"):
				rows.Set([]input.InputSegment{items[0], items[2]})
			case mode == "rebuild-reveal":
				next := slices.Clone(items)
				next[1].Options.Password = false
				rows.Set(next)
				want = "Middle"
			default:
				disabled.Set(true)
			}
			h.SettleFrames(3)
			if !h.Focused(want) {
				t.Errorf("expected focus on %s, first focused=%t", want, h.Focused("First"))
			}
		})
	}
}

func TestJoinedInputUnavailableDuringFocusChange(t *testing.T) {
	for _, kind := range []string{"group", "select"} {
		for _, mode := range []string{"hidden", "closing", "disabled", "window"} {
			t.Run(kind+"/"+mode, func(t *testing.T) {
				change, hidden, disabled, open := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(true)
				var target ui.Element
				focused := false
				h := testkit.New(t, func() {
					ui.Show(open, func() {
						ui.Column().Hidden(hidden).Disabled(disabled).Style(s.Width(s.Fill), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.Linear}}), s.Exit(s.Opacity(0))).Children(func() {
							if kind == "group" {
								input.Group("Contact", ui.NewSignalFunc([]input.InputSegment{
									{ID: "a", Disabled: change.Get, Options: input.Options{Label: prop.Str("Kind")}},
									{ID: "b", Ref: &target, Options: input.Options{Label: prop.Str("Value")}},
								}, nil))
							} else {
								target = input.SelectInput(ui.NewSignal("one"), ui.NewSignal(""), input.SelectInputOptions{
									SelectLabel: prop.Str("Kind"), Choices: func() []string { return []string{"one", "two"} },
									Input: input.Options{Label: prop.Str("Value"), ReadOnly: change.Get},
								}).Element
							}
							target.OnFocus(func(on bool) { focused = focused || on })
						})
					})
				}, testkit.WithSize(360, 220))
				h.Key(0, ui.KeyTab)
				if !h.Focused("Kind") {
					t.Fatal("missing initial focus")
				}
				change.Set(true)
				switch mode {
				case "hidden":
					hidden.Set(true)
				case "disabled":
					disabled.Set(true)
				case "closing":
					open.Set(false)
				case "window":
					h.SetWindowHidden(true)
				}
				h.SettleFrames(3)
				if focused {
					t.Error("focused an unavailable field")
				}
			})
		}
	}
}

func TestGroupRespectsFocusRedirect(t *testing.T) {
	off := ui.NewSignal(false)
	tail, lookup := ui.NewSignal(""), ui.NewSignal("")
	var b, out ui.Element
	redirected := false
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			input.Group("G", []input.InputSegment{
				{ID: "a", Disabled: off.Get, Options: input.Options{Label: prop.Str("A")}},
				{ID: "b", Ref: &b},
				{ID: "c", Value: tail},
			})
			out = ui.TextInput(lookup).Label("Lookup")
			b.OnFocus(func(on bool) {
				if on {
					out.Focus()
					redirected = out.Focused()
				}
			})
		})
	})
	h.MustFocus("A")
	off.Set(true)
	h.Frame()
	h.Type("7")
	if tail.Peek() != "" || !redirected || !out.Focused() || lookup.Peek() != "7" {
		t.Fatalf("redirected=%v focused=%v lookup=%q tail=%q", redirected, out.Focused(), lookup.Peek(), tail.Peek())
	}
}

func TestGroupHeldBackspace(t *testing.T) {
	for _, mode := range []string{"remove", "disable"} {
		t.Run(mode, func(t *testing.T) {
			phone, ext := ui.NewSignal("5551234"), ui.NewSignal("12")
			rows := []input.InputSegment{
				{ID: "p", Value: phone, Options: input.Options{Label: prop.Str("Phone")}},
				{ID: "e", Value: ext, Options: input.Options{Label: prop.Str("Ext")}},
			}
			h := testkit.New(t, func() {
				if mode == "disable" {
					rows[1].Disabled = func() bool {
						return ext.Get() == ""
					}
					input.Group("Contact", rows)
					return
				}
				input.Group("Contact", func() []input.InputSegment {
					if ext.Get() == "" {
						return rows[:1]
					}
					return rows
				})
			})
			h.MustFocus("Phone")
			h.Command("selectAll")
			h.Key(0, ui.KeyTab)
			if !h.Focused("Ext") {
				t.Fatal("Tab missed Ext")
			}
			h.Key(0, ui.KeyEnd)
			h.KeyPress(0, ui.KeyBackspace)
			h.KeyRepeat(0, ui.KeyBackspace)
			moved := h.Focused("Phone")
			if ext.Peek() != "" || phone.Peek() != "5551234" {
				t.Fatal("unexpected value before repeat")
			}
			h.KeyRepeat(0, ui.KeyBackspace)
			h.KeyRelease(0, ui.KeyBackspace)
			if !moved || ext.Peek() != "" || phone.Peek() != "5551234" {
				t.Fatalf("phoneFocused=%v ext=%q phone=%q", moved, ext.Peek(), phone.Peek())
			}
			h.Key(0, ui.KeyBackspace)
			if phone.Peek() != "" {
				t.Fatalf("fresh Backspace left %q", phone.Peek())
			}
		})
	}
}

func TestJoinedInputCancelsDeferredFocus(t *testing.T) {
	for _, kind := range []string{"group", "select"} {
		for _, mode := range []string{"blur", "inactive"} {
			t.Run(kind+"/"+mode, func(t *testing.T) {
				lock := ui.NewSignal(false)
				var c *ui.Context
				var dst ui.Element
				gains := 0
				h := testkit.New(t, func() {
					c = ui.Current()
					if kind == "group" {
						input.Group("G", []input.InputSegment{
							{ID: "a", Disabled: lock.Get, Options: input.Options{Label: prop.Str("Kind")}},
							{
								ID: "b", Ref: &dst,
								Value: ui.NewSignal("draft"),
							},
						})
					} else {
						dst = input.SelectInput(
							ui.NewSignal("one"),
							ui.NewSignal("draft"),
							input.SelectInputOptions{
								SelectLabel: prop.Str("Kind"),
								Choices:     func() []string { return []string{"one", "two"} },
								Input:       input.Options{ReadOnly: lock.Get},
							},
						).Element
					}
					dst.OnFocus(func(on bool) {
						if on {
							gains++
						}
					})
				})
				h.Key(0, ui.KeyTab)
				if !h.Focused("Kind") {
					t.Fatal("initial focus")
				}
				lock.Set(true)
				if mode == "blur" {
					c.Blur()
				} else {
					h.SetWindowActive(false)
				}
				h.SettleFrames(2)
				if gains != 0 || dst.Focused() {
					t.Fatalf("gains=%d focused=%v", gains, dst.Focused())
				}
			})
		}
	}
}

func TestGroupBlurCancelsReplacementFocus(t *testing.T) {
	for _, mode := range []string{"remove", "rebuild"} {
		t.Run(mode, func(t *testing.T) {
			var c *ui.Context
			rows := ui.NewSignalFunc([]input.InputSegment{
				{ID: "a", Options: input.Options{Label: prop.Str("First")}},
				{ID: "b", Options: input.Options{Label: prop.Str("Last")}},
			}, nil)
			h := testkit.New(t, func() { c = ui.Current(); input.Group("Group", rows) })
			h.MustFocus("First")
			if mode == "remove" {
				rows.Set(rows.Peek()[1:])
			} else {
				next := slices.Clone(rows.Peek())
				next[0].Options.Password = true
				rows.Set(next)
			}
			c.Blur()
			h.SettleFrames(3)
			if c.Root().FocusWithin() {
				t.Fatalf("first=%v last=%v", h.Focused("First"), h.Focused("Last"))
			}
		})
	}
}

func TestGroupFocusHandoff(t *testing.T) {
	for _, blur := range []bool{false, true} {
		disabled := ui.NewSignal(false)
		var candidate ui.Element
		leaves := 0
		h := testkit.New(t, func() {
			c := ui.Current()
			input.Group("Group", []input.InputSegment{
				{ID: "a", Disabled: disabled.Get, Options: input.Options{Label: prop.Str("First")}},
				{ID: "b", Ref: &candidate},
				{ID: "c", Options: input.Options{Label: prop.Str("Last")}},
			}).OnFocusLeave(func() { leaves++ })
			candidate.OnFocus(func(on bool) {
				if on && blur {
					c.Blur()
				}
			})
		})
		h.MustFocus("First")
		disabled.Set(true)
		h.SettleFrames(2)
		if blur && h.Focused("Last") || !blur && (leaves != 0 || !candidate.Focused()) {
			t.Errorf("blur=%v leaves=%d last=%v", blur, leaves, h.Focused("Last"))
		}
	}
}
