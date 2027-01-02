package approval_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/approval"
)

func TestApprovalOtherInputUnmountFocusHandoff(t *testing.T) {
	for _, tc := range []struct {
		name        string
		multiSelect bool
		optional    bool
		initial     string
	}{
		{name: "single-required", multiSelect: false, optional: false, initial: "custom value"},
		{name: "single-optional", multiSelect: false, optional: true, initial: "custom value"},
		{name: "multi-select", multiSelect: true, optional: false, initial: `["custom value"]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("programmatic-clear", func(t *testing.T) {
				var st approval.State
				st.SetOpen(true)
				st.SetAnswer(0, tc.initial)
				h := startApprovalKeyboard(t, func() {
					approval.Card(&st, approval.Options{
						Name: prop.Str("Review"),
						Questions: []approval.Question{{
							Header:      "Pick",
							Other:       true,
							MultiSelect: tc.multiSelect,
							Optional:    tc.optional,
							Options:     []approval.Option{{Label: "Preset"}},
						}},
					})
				})

				h.MustFocus("Custom answer")
				st.SetAnswer(0, "")
				h.Frame()
				h.Frame()

				if tc.multiSelect {
					if !h.Focused("Other") {
						t.Fatal("clearing focused multi-select Custom answer did not hand focus to Other checkbox")
					}
					return
				}
				group := h.MustAccessByRole(ui.RoleRadioGroup, "Pick")
				if !group.Focused {
					t.Fatal("clearing focused single-choice Custom answer did not hand focus to radio group")
				}
				checkGroupRing(t, h, group)
			})

			t.Run("external-focus-preserved", func(t *testing.T) {
				var st approval.State
				st.SetOpen(true)
				st.SetAnswer(0, tc.initial)
				h := startApprovalKeyboard(t, func() {
					approval.Card(&st, approval.Options{
						Name: prop.Str("Review"),
						Questions: []approval.Question{{
							Header:      "Pick",
							Other:       true,
							MultiSelect: tc.multiSelect,
							Optional:    tc.optional,
							Options:     []approval.Option{{Label: "Preset"}},
						}},
					})
				})

				h.MustFocus("Before")
				st.SetAnswer(0, "")
				h.Frame()
				h.Frame()
				if !h.Focused("Before") {
					t.Fatal("clearing unfocused Custom answer stole external focus")
				}
			})

			t.Run("host-blur-preserved", func(t *testing.T) {
				for _, order := range []string{"blur-before-clear", "clear-flush-then-blur"} {
					t.Run(order, func(t *testing.T) {
						var st approval.State
						st.SetOpen(true)
						st.SetAnswer(0, tc.initial)
						var c *ui.Context
						h := testkit.New(t, func() {
							c = ui.Current()
							approval.Card(&st, approval.Options{
								Name: prop.Str("Review"),
								Questions: []approval.Question{{
									Header:      "Pick",
									Other:       true,
									MultiSelect: tc.multiSelect,
									Optional:    tc.optional,
									Options:     []approval.Option{{Label: "Preset"}},
								}},
							})
						}, testkit.WithSize(720, 560), testkit.WithReduceMotion(true))
						h.SetLocale("en")
						h.MustFocus("Custom answer")

						if order == "blur-before-clear" {
							c.Blur()
							st.SetAnswer(0, "")
						} else {
							st.SetAnswer(0, "")
							ui.Flush()
							c.Blur()
						}
						h.Frame()
						h.Frame()

						for _, item := range h.AccessAll() {
							if item.Focused {
								t.Fatalf("%s: handoff overrode host c.Blur() with focused %q", order, item.Name)
							}
						}
					})
				}
			})
		})
	}
}

func TestApprovalFileWrapHeldEnterDoesNotOscillate(t *testing.T) {
	var st approval.State
	st.SetOpen(true)
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name: prop.Str("File review"),
			Files: []approval.File{{
				Name: "notes.txt",
				Kind: "Modify",
				Text: "a very long line of text that demonstrates wrapping toggle stability",
			}},
		})
	}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	h.MustFocus("Soft wrap")
	before := h.MustAccessByRole(ui.RoleButton, "Soft wrap").Checked

	h.KeyPress(0, ui.KeyEnter)
	afterPress := h.MustAccessByRole(ui.RoleButton, "Soft wrap").Checked
	if afterPress == before {
		t.Fatalf("initial Enter did not toggle Soft wrap (checked=%v)", afterPress)
	}

	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	afterRepeat := h.MustAccessByRole(ui.RoleButton, "Soft wrap").Checked
	if afterRepeat != afterPress {
		t.Fatalf("held Enter oscillated Soft wrap state (%v -> %v -> %v)", before, afterPress, afterRepeat)
	}

	h.Key(0, ui.KeyEnter)
	afterFresh := h.MustAccessByRole(ui.RoleButton, "Soft wrap").Checked
	if afterFresh != before {
		t.Fatalf("fresh Enter did not toggle Soft wrap back (got %v, want %v)", afterFresh, before)
	}
}

func TestApprovalOtherInputComposingClearFocusHandoff(t *testing.T) {
	for _, tc := range []struct {
		name        string
		multiSelect bool
		optional    bool
		initial     string
	}{
		{name: "single-required", multiSelect: false, optional: false, initial: "custom value"},
		{name: "single-optional", multiSelect: false, optional: true, initial: "custom value"},
		{name: "multi-select", multiSelect: true, optional: false, initial: `["custom value"]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, flushMode := range []string{"frame-only", "explicit-flush"} {
				t.Run(flushMode, func(t *testing.T) {
					var st approval.State
					st.SetOpen(true)
					st.SetAnswer(0, tc.initial)
					h := startApprovalKeyboard(t, func() {
						approval.Card(&st, approval.Options{
							Name: prop.Str("Review"),
							Questions: []approval.Question{{
								Header:      "Pick",
								Other:       true,
								MultiSelect: tc.multiSelect,
								Optional:    tc.optional,
								Options:     []approval.Option{{Label: "Preset"}},
							}},
						})
					})

					h.MustFocus("Custom answer")
					h.Compose("ni", 2)
					if !h.Focused("Custom answer") {
						t.Fatal("precondition: Custom answer lost focus during composition")
					}

					st.SetAnswer(0, "")
					if flushMode == "explicit-flush" {
						ui.Flush()
					}
					h.Frame()
					h.Frame()

					if tc.multiSelect {
						if !h.Focused("Other") {
							t.Fatal("clearing composing multi-select Custom answer did not hand focus to Other checkbox")
						}
						return
					}
					group := h.MustAccessByRole(ui.RoleRadioGroup, "Pick")
					if !group.Focused {
						t.Fatal("clearing composing single-choice Custom answer did not hand focus to radio group")
					}
					checkGroupRing(t, h, group)
				})
			}

			t.Run("equal-overwrite-cancels-composition", func(t *testing.T) {
				var st approval.State
				st.SetOpen(true)
				st.SetAnswer(0, tc.initial)
				decisionCount := 0
				h := startApprovalKeyboard(t, func() {
					approval.Card(&st, approval.Options{
						Name: prop.Str("Review"),
						Questions: []approval.Question{{
							Header:      "Pick",
							Other:       true,
							MultiSelect: tc.multiSelect,
							Optional:    tc.optional,
							Options:     []approval.Option{{Label: "Preset"}},
						}},
						Actions: []approval.Action{{
							Label:   "Approve",
							Primary: true,
							OnClick: func() { decisionCount++ },
						}},
					})
				})

				h.MustFocus("Custom answer")
				h.Compose("ni", 2)
				st.SetAnswer(0, tc.initial)
				h.Frame()
				h.Frame()

				if !h.Focused("Custom answer") {
					t.Fatal("equal overwrite did not keep focus in Custom answer")
				}
				h.MustClick("Approve")
				if decisionCount != 1 {
					t.Fatalf("first decision click after equal overwrite got count=%d, want 1", decisionCount)
				}
				field := h.MustAccessByRole(ui.RoleTextField, "Custom answer")
				if field.Value != "custom value" {
					t.Fatalf("equal overwrite left marked text in Custom answer: got %q, want %q", field.Value, "custom value")
				}
			})

			t.Run("composing-clear-with-host-blur-preserved", func(t *testing.T) {
				var st approval.State
				st.SetOpen(true)
				st.SetAnswer(0, tc.initial)
				var c *ui.Context
				h := testkit.New(t, func() {
					c = ui.Current()
					approval.Card(&st, approval.Options{
						Name: prop.Str("Review"),
						Questions: []approval.Question{{
							Header:      "Pick",
							Other:       true,
							MultiSelect: tc.multiSelect,
							Optional:    tc.optional,
							Options:     []approval.Option{{Label: "Preset"}},
						}},
					})
				}, testkit.WithSize(720, 560), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.MustFocus("Custom answer")
				h.Compose("ni", 2)
				st.SetAnswer(0, "")
				ui.Flush()
				c.Blur()
				h.Frame()
				h.Frame()
				for _, item := range h.AccessAll() {
					if item.Focused {
						t.Fatalf("composing clear overrode host c.Blur() with focused %q", item.Name)
					}
				}
			})
		})
	}
}

func TestApprovalInheritedConfirmRepeatDoesNotReinvokeOnConfirmKeyOrBlockOtherMods(t *testing.T) {
	t.Run("side-effecting-confirm-callback-not-called-on-repeat", func(t *testing.T) {
		var st [2]approval.State
		id := ui.NewSignal(0)
		busy := ui.NewSignal(false)
		confirmCalls := 0
		decisions := 0
		shortcuts := 0
		h := startApprovalKeyboard(t, func() {
			ui.Shortcut(ui.Ctrl, ui.KeyEnter, func() { shortcuts++ })
			ui.DynamicOn(id.Get, func(i int) {
				approval.Card(&st[i], approval.Options{
					Name: prop.Str("Review"),
					OnConfirmKey: func(e ui.KeyEvent) bool {
						if e.Repeat || e.Mods != ui.Ctrl {
							return false
						}
						confirmCalls++
						if busy.Peek() {
							id.Set(i + 1)
						}
						return true
					},
					Actions: []approval.Action{{
						Label:    "Allow",
						Primary:  true,
						Disabled: busy.Get,
						OnClick: func() {
							decisions++
							busy.Set(true)
						},
					}},
				})
			})
		})

		h.MustFocus("Allow")
		h.KeyPress(ui.Ctrl, ui.KeyEnter)
		if id.Peek() != 0 || decisions != 1 || confirmCalls != 1 {
			t.Fatalf("initial confirm: id=%d decisions=%d confirmCalls=%d", id.Peek(), decisions, confirmCalls)
		}
		h.KeyRepeat(ui.Ctrl, ui.KeyEnter)
		h.KeyRelease(ui.Ctrl, ui.KeyEnter)
		if id.Peek() != 0 || decisions != 1 || confirmCalls != 1 || shortcuts != 0 {
			t.Fatalf("held Ctrl+Enter repeat side effects: id=%d decisions=%d confirmCalls=%d shortcuts=%d",
				id.Peek(), decisions, confirmCalls, shortcuts)
		}
	})

	t.Run("menu-and-group-scope-to-confirming-mods", func(t *testing.T) {
		for _, mode := range []string{"group", "menu"} {
			t.Run(mode, func(t *testing.T) {
				var s approval.State
				busy := ui.NewSignal(false)
				confirmCalls := 0
				decisions := 0
				var leaked []ui.Modifiers
				h := startApprovalKeyboard(t, func() {
					ui.Column().OnKey(func(ev ui.KeyEvent) bool {
						if ev.Key == ui.KeyEnter && ev.Repeat {
							leaked = append(leaked, ev.Mods)
							return true
						}
						return false
					}).Children(func() {
						actions := []approval.Action{{
							Label:    "Allow",
							Primary:  true,
							Disabled: busy.Get,
							OnClick: func() {
								decisions++
								busy.Set(true)
							},
						}}
						if mode == "menu" {
							actions = []approval.Action{menuAction(func() { decisions++ })}
						}
						approval.Card(&s, approval.Options{
							Name: prop.Str("Review"),
							OnConfirmKey: func(ev ui.KeyEvent) bool {
								if !ev.Repeat && (ev.Mods == ui.Ctrl || ev.Mods == ui.Super) {
									confirmCalls++
									return true
								}
								return false
							},
							Actions: actions,
						})
					})
				})

				if mode == "group" {
					h.MustFocus("Allow")
				} else {
					h.MustClick(rejectMenu)
					h.keys(ui.KeyDown)
				}
				h.KeyPress(ui.Ctrl, ui.KeyEnter)
				h.KeyRepeat(ui.Ctrl, ui.KeyEnter)
				// Unrelated Super+Enter repeat passes through; plain Enter repeat stays blocked by IgnoreInheritedRepeat.
				h.KeyRepeat(ui.Super, ui.KeyEnter)
				h.KeyRepeat(0, ui.KeyEnter)
				h.KeyRelease(ui.Ctrl, ui.KeyEnter)
				if decisions != 1 || confirmCalls != 1 {
					t.Fatalf("%s: decisions=%d confirmCalls=%d", mode, decisions, confirmCalls)
				}
				if len(leaked) != 1 || leaked[0] != ui.Super {
					t.Fatalf("%s: leaked repeat mods = %v, want [%v]", mode, leaked, ui.Super)
				}
				// Fresh Ctrl+Enter press after release passes through without disarming plain Enter.
				leaked = nil
				h.KeyPress(ui.Ctrl, ui.KeyEnter)
				h.KeyRepeat(ui.Ctrl, ui.KeyEnter)
				h.KeyRelease(ui.Ctrl, ui.KeyEnter)
				h.KeyRepeat(0, ui.KeyEnter)
				if len(leaked) != 1 || leaked[0] != ui.Ctrl {
					t.Fatalf("%s: fresh Ctrl+Enter leaked = %v, want [%v]", mode, leaked, ui.Ctrl)
				}
			})
		}
	})

	t.Run("released-confirm-mods-do-not-revive-on-next-enter-press", func(t *testing.T) {
		for _, path := range []string{"new-menu", "new-group", "new-outside"} {
			t.Run(path, func(t *testing.T) {
				var s approval.State
				busy := ui.NewSignal(false)
				decisions := 0
				ctrlRepeats := 0
				h := startApprovalKeyboard(t, func() {
					ui.Column().OnKey(func(ev ui.KeyEvent) bool {
						if ev.Key == ui.KeyEnter && ev.Mods == ui.Ctrl && ev.Repeat {
							ctrlRepeats++
							return true
						}
						return false
					}).Children(func() {
						act := menuAction(func() {
							decisions++
							if path == "new-group" && decisions == 2 {
								busy.Set(true)
							}
						})
						act.Disabled = busy.Get
						approval.Card(&s, approval.Options{
							Name:         prop.Str("Review"),
							OnConfirmKey: func(ev ui.KeyEvent) bool { return ev.Mods == ui.Ctrl },
							Actions:      []approval.Action{act},
						})
					})
				})

				h.MustClick(rejectMenu)
				h.keys(ui.KeyDown)
				h.KeyPress(ui.Ctrl, ui.KeyEnter)
				if !h.Focused(rejectMenu) || decisions != 1 {
					t.Fatalf("first Ctrl+Enter confirm failed: triggerFocused=%v decisions=%d", h.Focused(rejectMenu), decisions)
				}
				h.KeyRelease(ui.Ctrl, ui.KeyEnter)

				switch path {
				case "new-menu", "new-group":
					h.keys(ui.KeyDown)
					h.KeyPress(0, ui.KeyEnter)
					h.KeyRepeat(ui.Ctrl, ui.KeyEnter)
					h.KeyRelease(0, ui.KeyEnter)
					if decisions != 2 {
						t.Fatalf("%s: expected 2 decisions, got %d", path, decisions)
					}
				case "new-outside":
					h.MustFocus("After")
					h.KeyPress(ui.Ctrl, ui.KeyEnter)
					h.MustFocus(rejectMenu)
					h.KeyRepeat(ui.Ctrl, ui.KeyEnter)
					h.KeyRelease(ui.Ctrl, ui.KeyEnter)
					if decisions != 1 {
						t.Fatalf("%s: expected 1 decision, got %d", path, decisions)
					}
				}
				if ctrlRepeats != 1 {
					t.Fatalf("%s: stale Ctrl+Enter guard swallowed repeat across release: got %d, want 1", path, ctrlRepeats)
				}
			})
		}
	})
}
