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
