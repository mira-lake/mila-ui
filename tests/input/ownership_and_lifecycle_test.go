package input_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestInputGroupSameIDUpdateFreshAndInPlaceNotify(t *testing.T) {
	for _, mode := range []string{"fresh-slice", "in-place-notify"} {
		t.Run(mode, func(t *testing.T) {
			sigA := ui.NewSignal("A1")
			sigB := ui.NewSignal("B1")
			phone := ui.NewSignal("999")
			var refA, refB, phoneRef ui.Element

			segs := []input.InputSegment{
				{
					ID:    "area",
					Value: sigA,
					Ref:   &refA,
					Width: 100,
					Options: input.Options{
						Label: func() string { return "Area A" },
					},
				},
				{
					ID:      "phone",
					Value:   phone,
					Ref:     &phoneRef,
					Options: input.Options{Label: prop.Str("Phone")},
				},
			}
			segSig := ui.NewSignalFunc(segs, func(_, _ []input.InputSegment) bool { return false })

			h := testkit.New(t, func() {
				input.Group("Contact", segSig)
			}, testkit.WithSize(360, 100))

			if !refA.Valid() || refB.Valid() {
				t.Fatalf("initial refs mismatch: refA=%v refB=%v", refA.Valid(), refB.Valid())
			}
			if err := h.Click("Area A"); err != nil {
				t.Fatal(err)
			}
			h.Type("x")
			if sigA.Peek() != "A1x" {
				t.Fatalf("initial edit failed: sigA=%q", sigA.Peek())
			}

			// Options-only update (same Value and Ref) keeps editor & undo intact.
			if mode == "fresh-slice" {
				next := slices.Clone(segSig.Peek())
				next[0].Options.Label = func() string { return "Area A2" }
				segSig.Set(next)
			} else {
				segs[0].Options.Label = func() string { return "Area A2" }
				segSig.Notify()
			}
			h.Frame()
			if _, ok := h.AccessByRole(ui.RoleTextField, "Area A2"); !ok {
				t.Fatal("same-ID options-only update did not refresh Label")
			}
			h.Key(ui.Ctrl, ui.KeyZ)
			if sigA.Peek() != "A1" {
				t.Fatalf("options-only update discarded native undo: sigA=%q", sigA.Peek())
			}

			// Replace same-ID segment's Value, Label, and Ref.
			if mode == "fresh-slice" {
				next := slices.Clone(segSig.Peek())
				next[0].Value = sigB
				next[0].Ref = &refB
				next[0].Options.Label = func() string { return "Area B" }
				segSig.Set(next)
			} else {
				segs[0].Value = sigB
				segs[0].Ref = &refB
				segs[0].Options.Label = func() string { return "Area B" }
				segSig.Notify()
			}
			h.Frame()

			if refA != (ui.Element{}) {
				t.Fatal("old segment Ref was not cleared on same-ID owner replacement")
			}
			if !refB.Valid() {
				t.Fatal("new segment Ref was not populated on same-ID owner replacement")
			}
			if _, ok := h.AccessByRole(ui.RoleTextField, "Area B"); !ok {
				t.Fatal("replaced segment label did not update to Area B")
			}

			if err := h.Click("Area B"); err != nil {
				t.Fatal(err)
			}
			h.Type("z")
			if sigB.Peek() != "B1z" || sigA.Peek() != "A1" {
				t.Fatalf("same-ID replacement wrote wrong signal: sigA=%q sigB=%q", sigA.Peek(), sigB.Peek())
			}

			// Removing the segment unmounts it and clears refB.
			if mode == "fresh-slice" {
				segSig.Set(slices.Clone(segSig.Peek()[1:]))
			} else {
				segSig.Set(segs[1:])
			}
			h.Frame()
			if refB != (ui.Element{}) {
				t.Fatal("removing segment did not clear refB on unmount")
			}
		})
	}
}

func TestDynamicOnRemountIsolatesEditorsAndClearsUndo(t *testing.T) {
	type kindSpec struct {
		name      string
		hasSubmit bool
		build     func(sig *ui.Signal[string], onAction func(string)) *ui.TextInputElement
	}

	kinds := []kindSpec{
		{
			name:      "Input",
			hasSubmit: true,
			build: func(sig *ui.Signal[string], _ func(string)) *ui.TextInputElement {
				return input.Input(sig, input.Options{Label: prop.Str("Field")})
			},
		},
		{
			name:      "PasswordInput",
			hasSubmit: true,
			build: func(sig *ui.Signal[string], _ func(string)) *ui.TextInputElement {
				rev := ui.NewSignal(true)
				return input.PasswordInput(sig, input.Options{Label: prop.Str("Field"), Reveal: rev})
			},
		},
		{
			name:      "SearchInput",
			hasSubmit: true,
			build: func(sig *ui.Signal[string], _ func(string)) *ui.TextInputElement {
				return input.SearchInput(sig, input.SearchOptions{Label: prop.Str("Field")})
			},
		},
		{
			name:      "ActionInput",
			hasSubmit: false,
			build: func(sig *ui.Signal[string], onAction func(string)) *ui.TextInputElement {
				return input.ActionInput(sig, input.ActionInputOptions{
					Input:    input.Options{Label: prop.Str("Field")},
					Action:   prop.Str("Go"),
					OnSubmit: onAction,
				})
			},
		},
		{
			name:      "SelectInput",
			hasSubmit: true,
			build: func(sig *ui.Signal[string], _ func(string)) *ui.TextInputElement {
				choice := ui.NewSignal("https")
				return input.SelectInput(choice, sig, input.SelectInputOptions{
					SelectLabel: prop.Str("Scheme"),
					Choices:     func() []string { return []string{"https", "http"} },
					Input:       input.Options{Label: prop.Str("Field")},
				})
			},
		},
	}

	for _, tc := range kinds {
		t.Run(tc.name, func(t *testing.T) {
			sigA := ui.NewSignal("alpha")
			sigB := ui.NewSignal("beta")
			active := ui.NewSignal(sigA)
			callerDisabled := ui.NewSignal(false)
			changes := 0
			submits := 0
			var actions []string
			var ed *ui.TextInputElement

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(320), s.Padding(8)).Children(func() {
					ui.DynamicOn(active.Get, func(sig *ui.Signal[string]) {
						ed = tc.build(sig, func(v string) { actions = append(actions, v) })
						ed.OnChange(func() { changes++ })
						if tc.hasSubmit {
							ed.OnSubmit(func() { submits++ })
						}
						ed.Element.Disabled(callerDisabled)
					})
				})
			}, testkit.WithSize(360, 120), testkit.WithReduceMotion(true))

			if err := h.Click("Field"); err != nil {
				t.Fatal(err)
			}
			h.Type("1")
			if sigA.Peek() != "alpha1" || changes != 1 {
				t.Fatalf("owner A edit failed: sigA=%q changes=%d", sigA.Peek(), changes)
			}

			// Disable returned editor via caller handle, then remount A -> B.
			callerDisabled.Set(true)
			active.Set(sigB)
			h.Frame()

			if !ed.Valid() {
				t.Fatal("remounted editor invalid")
			}
			info, ok := h.AccessByRole(ui.RoleTextField, "Field")
			if !ok || !info.Disabled {
				t.Fatalf("caller Disabled(true) was dropped across remount: %+v", info)
			}
			h.Type("blocked")
			if sigB.Peek() != "beta" || sigA.Peek() != "alpha1" {
				t.Fatalf("disabled editor accepted input after remount: sigA=%q sigB=%q", sigA.Peek(), sigB.Peek())
			}

			// Re-enable returned editor, verify undo never resurrects owner A's text.
			callerDisabled.Set(false)
			h.Frame()
			if err := h.Click("Field"); err != nil {
				t.Fatal(err)
			}
			h.Key(ui.Ctrl, ui.KeyZ)
			if sigB.Peek() != "beta" || sigA.Peek() != "alpha1" {
				t.Fatalf("Ctrl+Z resurrected old owner text into B: sigA=%q sigB=%q", sigA.Peek(), sigB.Peek())
			}

			// Editing writes B, preserves A, and invokes fresh callbacks.
			h.Key(0, ui.KeyEnd)
			h.Type("!")
			h.Key(0, ui.KeyEnter)
			if sigB.Peek() != "beta!" || sigA.Peek() != "alpha1" {
				t.Fatalf("post-remount edit targeted wrong signal: sigA=%q sigB=%q", sigA.Peek(), sigB.Peek())
			}
			if changes < 2 {
				t.Fatalf("caller OnChange lost after remount: changes=%d", changes)
			}
			if tc.hasSubmit && submits != 1 {
				t.Fatalf("caller OnSubmit lost after remount: submits=%d", submits)
			}
			if !tc.hasSubmit && !slices.Equal(actions, []string{"beta!"}) {
				t.Fatalf("ActionInput OnSubmit lost or observed wrong owner: actions=%v", actions)
			}
		})
	}

	t.Run("same-text remount clears undo and updates SettingRow", func(t *testing.T) {
		sigA := ui.NewSignal("same")
		sigB := ui.NewSignal("same")
		active := ui.NewSignal(sigA)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Gap(8)).Children(func() {
				ui.DynamicOn(active.Get, func(sig *ui.Signal[string]) {
					input.SettingRow(input.FieldOptions{Label: prop.Str("Bound row")}, func() ui.Element {
						return input.Input(sig, input.Options{}).Element
					})
				})
			})
		}, testkit.WithSize(360, 180))

		if err := h.Click("Bound row"); err != nil {
			t.Fatal(err)
		}
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type("same")
		// Now owner A has undo history from prior text to "same"; remount to B which also holds "same".
		active.Set(sigB)
		h.Frame()

		if _, ok := h.AccessByRole(ui.RoleTextField, "Bound row"); !ok {
			t.Fatal("SettingRow LabelledBy broke across remount")
		}
		if err := h.Click("Bound row"); err != nil {
			t.Fatal(err)
		}
		h.Key(ui.Ctrl, ui.KeyZ)
		if sigB.Peek() != "same" {
			t.Fatalf("same-text remount leaked undo history from A to B: sigB=%q", sigB.Peek())
		}
	})
}

func TestDisabledProbeDefersShowUnmountOutOfDraw(t *testing.T) {
	query := ui.NewSignal("hello")
	parentDisabled := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280), s.Padding(8), s.Gap(8)).Disabled(parentDisabled).Children(func() {
			input.SearchInput(query, input.SearchOptions{Label: prop.Str("Search")})
		})
	}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	parentDisabled.Set(true)
	h.Frame()
	// Draw must not synchronously unmount sibling Show branches mid-paint;
	// Frame 2 applies the posted snapshot and settles with zero further requests.
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "Clear search"); ok {
		t.Fatal("Clear search did not hide after posted disabled snapshot")
	}
	if h.FrameRequested() {
		t.Fatal("disabled SearchInput kept requesting frames after settling")
	}

	// Rapid re-enable makes controls immediately usable again.
	parentDisabled.Set(false)
	h.Frame()
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "Clear search"); !ok {
		t.Fatal("Clear search did not reappear after re-enable")
	}
	if err := h.Click("Clear search"); err != nil {
		t.Fatal(err)
	}
	if query.Peek() != "" {
		t.Fatalf("Clear search did not work after re-enable: query=%q", query.Peek())
	}
}

func TestActionInputIconOnlyContentAndTooltip(t *testing.T) {
	for _, iconOnly := range []bool{false, true} {
		name := "text-and-icon"
		if iconOnly {
			name = "icon-only"
		}
		t.Run(name, func(t *testing.T) {
			val := ui.NewSignal("hello")
			submits := 0

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(300), s.Padding(8)).Children(func() {
					input.ActionInput(val, input.ActionInputOptions{
						Input:    input.Options{Label: prop.Str("Message")},
						Action:   prop.Str("Send"),
						Icon:     icons.Mail,
						IconOnly: iconOnly,
						OnSubmit: func(string) { submits++ },
					})
				})
			}, testkit.WithSize(340, 100))

			btn, ok := h.AccessByRole(ui.RoleButton, "Send")
			if !ok {
				t.Fatalf("Send button missing when iconOnly=%v", iconOnly)
			}
			if iconOnly && btn.Bounds.W > 40 {
				t.Fatalf("IconOnly=true button stayed wide: %v", btn.Bounds.W)
			}
			if !iconOnly && btn.Bounds.W < 40 {
				t.Fatalf("IconOnly=false button stayed narrow: %v", btn.Bounds.W)
			}
			if iconOnly && btn.Description != "Send" {
				t.Fatalf("IconOnly=true missing tooltip description: %+v", btn)
			}
			if !iconOnly && btn.Description != "" {
				t.Fatalf("IconOnly=false unexpectedly kept tooltip description: %+v", btn)
			}
			h.MoveTo(ui.Point{X: 1, Y: 1})
			h.Advance(time.Second)
			h.MoveTo(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
			h.Advance(time.Second)
			_, hasTooltip := h.AccessByRole(ui.RoleTooltip, "")
			if iconOnly != hasTooltip {
				t.Fatalf("IconOnly=%v tooltip popup mismatch: hasTooltip=%v", iconOnly, hasTooltip)
			}
			if err := h.Click("Send"); err != nil {
				t.Fatal(err)
			}
			if submits != 1 {
				t.Fatalf("Send click failed: submits=%d", submits)
			}
		})
	}
}

func TestActionInputNativeOnSubmitPrecedenceAndIME(t *testing.T) {
	val := ui.NewSignal("query")
	busy := ui.NewSignal(false)
	nativeSubmits := 0
	var actionSubmits []string

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Padding(8)).Children(func() {
			ed := input.ActionInput(val, input.ActionInputOptions{
				Input:    input.Options{Label: prop.Str("Search")},
				Action:   prop.Str("Run"),
				Busy:     busy.Get,
				OnSubmit: func(v string) { actionSubmits = append(actionSubmits, v) },
			})
			ed.OnSubmit(func() { nativeSubmits++ })
		})
	}, testkit.WithSize(340, 100))

	if err := h.Click("Search"); err != nil {
		t.Fatal(err)
	}

	// While IME composing, Enter chooses candidate and triggers neither callback.
	h.Compose("ni", 2)
	h.Key(0, ui.KeyEnter)
	if nativeSubmits != 0 || len(actionSubmits) != 0 {
		t.Fatalf("IME candidate Enter fired callbacks: native=%d action=%v", nativeSubmits, actionSubmits)
	}
	h.Compose("", 0)

	// Unmodified Enter and Shift+Enter are consumed by chained native
	// TextInputElement.OnSubmit before ActionInput's outer frame OnKey runs.
	h.Key(0, ui.KeyEnter)
	if nativeSubmits != 1 || len(actionSubmits) != 0 {
		t.Fatalf("unmodified Enter precedence mismatch: native=%d action=%v", nativeSubmits, actionSubmits)
	}
	h.Key(ui.Shift, ui.KeyEnter)
	if nativeSubmits != 2 || len(actionSubmits) != 0 {
		t.Fatalf("Shift+Enter precedence mismatch with chained native OnSubmit: native=%d action=%v", nativeSubmits, actionSubmits)
	}

	// Clicking the attached button always invokes ActionInputOptions.OnSubmit.
	if err := h.Click("Run"); err != nil {
		t.Fatal(err)
	}
	if nativeSubmits != 2 || !slices.Equal(actionSubmits, []string{"query"}) {
		t.Fatalf("button click should invoke ActionInputOptions.OnSubmit: native=%d action=%v", nativeSubmits, actionSubmits)
	}

	// Busy blocks ActionInput action while leaving native editor editable.
	runBtn, ok := h.AccessByRole(ui.RoleButton, "Run")
	if !ok {
		t.Fatal("Run button missing")
	}
	runPt := ui.Point{X: runBtn.Bounds.X + runBtn.Bounds.W/2, Y: runBtn.Bounds.Y + runBtn.Bounds.H/2}
	busy.Set(true)
	h.Frame()
	h.ClickAt(runPt)
	if len(actionSubmits) != 1 {
		t.Fatalf("Busy button fired action: %v", actionSubmits)
	}
	if err := h.Click("Search"); err != nil {
		t.Fatal(err)
	}
	h.Type("2")
	if val.Peek() != "query2" {
		t.Fatalf("Busy blocked typing in ActionInput editor: val=%q", val.Peek())
	}
}
