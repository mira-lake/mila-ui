package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestSessionSelection(t *testing.T) {
	for _, mode := range []string{"away", "caret", "remount", "slot", "checkout"} {
		t.Run(mode, func(t *testing.T) {
			st := composer.NewState()
			t.Cleanup(st.Close)
			st.ReplaceDraft("A世界D")
			page := ui.NewSignal(0)
			var ed *ui.TextAreaElement
			h := testkit.NewToolbar(t, 800, 480, false, func() {
				ui.DynamicOn(page.Get, func(i int) {
					if i != 1 {
						composer.Composer(st, composer.Options{OnEditor: func(e *ui.TextAreaElement) { ed = e }})
					}
				})
			})
			h.MustFocus("Message composer")
			end := 3
			if mode == "caret" {
				end = 1
			}
			ed.SetTextSelection(1, end)
			h.Frame()
			switch mode {
			case "away", "caret":
				page.Set(1)
				h.Frame()
				page.Set(2)
			case "remount":
				page.Set(2)
			case "slot":
				st.SelectDraftSlot(1)
				h.Frame()
				st.SelectDraftSlot(0)
			case "checkout":
				if !st.CheckoutBlock(st.EnqueueBlock("other", nil, nil).ID) {
					t.Fatal("checkout failed")
				}
				h.Frame()
				if !st.CancelCheckout() {
					t.Fatal("cancel failed")
				}
			}
			h.Frame()
			if a, z := ed.TextSelection(); a != 1 || z != end {
				t.Fatalf("selection %d..%d in %q", a, z, st.Text)
			}
		})
	}
}

func TestSelectionBeforeEditorCallback(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	st.ReplaceDraft("word")
	show := ui.NewSignal(true)
	var ed *ui.TextAreaElement
	h := testkit.NewToolbar(t, 800, 480, false, func() {
		ui.Show(show.Get, func() {
			composer.Composer(st, composer.Options{OnEditor: func(e *ui.TextAreaElement) {
				if ed != nil {
					if a, z := e.TextSelection(); a != 1 || z != 3 {
						t.Errorf("callback selection %d..%d", a, z)
					}
					e.SetTextSelection(2, 4)
				}
				ed = e
			}})
		})
	})
	h.MustFocus("Message composer")
	ed.SetTextSelection(1, 3)
	h.Frame()
	show.Set(false)
	h.Frame()
	show.Set(true)
	h.Frame()
	h.MustFocus("Message composer")
	h.Type("X")
	if st.Text != "woX" {
		t.Fatalf("override lost: %q", st.Text)
	}
}

func TestDetachedDraftReplacementSelection(t *testing.T) {
	for _, op := range []string{"slot", "checkout"} {
		t.Run(op, func(t *testing.T) {
			st := composer.NewState()
			t.Cleanup(st.Close)
			st.ReplaceDraft("abc")
			show := ui.NewSignal(true)
			var ed *ui.TextAreaElement
			h := testkit.NewToolbar(t, 800, 480, false, func() {
				ui.Show(show.Get, func() { composer.Composer(st, composer.Options{OnEditor: func(e *ui.TextAreaElement) { ed = e }}) })
			})
			h.MustFocus("Message composer")
			ed.SetTextSelection(1, 1)
			h.Frame()
			show.Set(false)
			h.Frame()
			st.Text = "e\u0301"
			if op == "slot" {
				if !st.SelectDraftSlot(1) || !st.SelectDraftSlot(0) {
					t.Fatal("slot failed")
				}
			} else if !st.CheckoutBlock(st.EnqueueBlock("other", nil, nil).ID) || !st.CancelCheckout() {
				t.Fatal("checkout failed")
			}
			show.Set(true)
			h.Frame()
			if a, z := ed.TextSelection(); a != 2 || z != 2 {
				t.Fatalf("stale selection %d..%d in %q", a, z, st.Text)
			}
		})
	}
}

func TestSubmitCheckoutYieldsFocus(t *testing.T) {
	for _, op := range []string{"submit", "collapse", "editor", "button"} {
		t.Run(op, func(t *testing.T) {
			st := composer.NewState()
			st.Expanded = op == "collapse"
			t.Cleanup(st.Close)

			id := st.EnqueueBlock("draft", nil, nil).ID
			title := ui.NewSignal("")

			h := testkit.NewToolbar(t, 780, 480, false, func() {
				field := ui.TextInput(title).Label("Title")

				composer.Composer(st, composer.Options{
					Orchestration: composer.OrchestrationOptions{
						Enabled: true,
					},
					CollapseOnSubmit: true,
					OnExpandedChange: func(expanded bool) {
						if !expanded && op == "collapse" {
							field.Focus()
						}
					},
					OnEditor: func(*ui.TextAreaElement) {
						if st.HasActiveCheckout() && op == "editor" {
							field.Focus()
						}
					},
					OnSubmit: func(e composer.SubmitEvent) {
						st.ClearDraft()

						if !st.CheckoutBlock(id) {
							t.Fatal("checkout")
						}

						if op != "submit" {
							return
						}
						field.Focus()
						if !field.Focused() {
							t.Fatal("focus")
						}
					},
				})
			})

			h.MustFocus("Message composer")
			h.Type("send")
			if op == "button" {
				h.Frame()
				h.MustFocus("Send")
				h.Key(0, ui.KeyEnter)
			} else {
				h.Key(ui.Cmd, ui.KeyEnter)
			}
			h.Frame()

			if !st.HasActiveCheckout() || st.Text != "draft" {
				t.Fatal("not checked out")
			}

			h.Type("A")

			wantTitle, wantDraft := "A", "draft"
			if op == "button" {
				wantTitle, wantDraft = "", "draftA"
			}
			if title.Peek() != wantTitle || st.Text != wantDraft {
				t.Fatalf("title=%q draft=%q", title.Peek(), st.Text)
			}
		})
	}
}

func TestSlotEditorFocusObserver(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)

	gained := 0

	h := testkit.NewToolbar(t, 780, 480, false, func() {
		composer.Composer(st, composer.Options{
			OnEditor: func(e *ui.TextAreaElement) {
				if st.DraftSlotIndex() == 1 {
					e.OnFocus(func(in bool) {
						if in {
							gained++
						}
					})
				}
			},
		})
	})

	h.MustFocus("Message composer")
	h.Key(ui.Alt, ui.KeyDown)
	h.Frame()

	if st.DraftSlotIndex() != 1 ||
		!h.Focused("Message composer") ||
		gained != 1 {
		t.Fatalf(
			"slot=%d focus=%v gained=%d",
			st.DraftSlotIndex(),
			h.Focused("Message composer"),
			gained,
		)
	}
}

func TestEditorSeesFinalLabelSelection(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)

	st.ReplaceDraftWithReferences("@user", []composer.Reference{{
		ID:      "u",
		Trigger: composer.TriggerMention,
		Token:   "@user",
		RuneEnd: 5,
	}})

	pos := -1

	h := testkit.NewToolbar(t, 780, 480, false, func() {
		ui.Button("Restore").OnClick(func() {
			st.ReplaceDraft("Note ")
			sn := st.AddPastedSnippet("body")

			if !st.InsertAttachmentAnchor(
				sn.ID, "paste", "body", "[Log]", "", -1, -1,
			) {
				t.Fatal("insert")
			}
		})

		composer.Composer(st, composer.Options{
			Attachments: composer.AttachmentOptions{
				Enabled:       prop.True,
				InlineAnchors: prop.True,
			},
			OnEditor: func(e *ui.TextAreaElement) {
				if st.Text == "Note [Log]" {
					_, pos = e.TextSelection()
					e.SetTextSelection(0, 0)
				}
			},
		})
	})

	h.MustClick("Restore")
	h.Frame()
	h.MustFocus("Message composer")

	a, b := st.TextSelection()
	h.Type("X")

	if pos < 10 || a != 0 || b != 0 ||
		st.Text != "XNote [Log]" {
		t.Fatalf(
			"native=%d caret=%d..%d text=%q",
			pos, a, b, st.Text,
		)
	}
}
