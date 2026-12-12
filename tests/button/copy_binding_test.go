package button_test

import (
	"bytes"
	"errors"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCopyButtonRequiresCurrentPrimaryPress(t *testing.T) {
	for _, mode := range []string{"secondary", "middle", "ancestor", "release", "source", "back", "unlocked"} {
		t.Run(mode, func(t *testing.T) {
			content := ui.NewSignal("first")
			disabled := ui.NewSignal(false)
			ownDisabled := ui.NewSignal(false)
			copies := 0
			h := testkit.New(t, func() {
				ui.Row().Style(s.Gap(12)).Children(func() {
					ui.Button("Other")
					ui.Box().KeepFocus().Disabled(disabled).Children(func() {
						b := button.CopyButton("Copy", content, button.CopyButtonOptions{
							Style:    button.Style{ReduceMotion: true, DisabledFunc: ownDisabled.Get},
							OnCopied: func(string) { copies++ },
						})
						if mode == "release" {
							b.OnPointer(func(ev ui.PointerEvent) {
								if ev.Kind == ui.PointerRelease {
									disabled.Set(true)
								}
							})
						}
					})
				})
			}, testkit.WithSize(320, 100))
			h.MustFocus("Other")
			a, b := h.MustFind("Other").Center(), h.MustFind("Copy").Center()
			h.SetClipboard("untouched")
			switch mode {
			case "secondary", "middle":
				other := 1
				if mode == "middle" {
					other = 2
				}
				h.Press(a, 0)
				h.PressButton(b, other, 1)
				h.Release(b)
				h.ReleaseButton(b, other)
			default:
				h.Press(b, 0)
				switch mode {
				case "ancestor":
					disabled.Set(true)
				case "unlocked":
					ownDisabled.Set(true)
					ownDisabled.Set(false)
				case "source", "back":
					content.Set("second")
					if mode == "back" {
						content.Set("first")
					}
				}
				h.Release(b)
			}
			if copies != 0 || h.Clipboard() != "untouched" || !h.Focused("Other") {
				t.Fatalf("unexpected copy or focus change: copies=%d clipboard=%q other=%v", copies, h.Clipboard(), h.Focused("Other"))
			}
			disabled.Set(false)
			h.MustFocus("Copy")
			h.Key(0, ui.KeyEnter)
			h.Key(0, ui.KeySpace)
			if copies != 2 || h.Clipboard() != content.Peek() {
				t.Fatalf("keyboard retry: copies=%d clipboard=%q", copies, h.Clipboard())
			}
			if mode != "release" {
				h.MustFocus("Other")
				h.MustClick("Copy")
				if copies != 3 || !h.Focused("Other") {
					t.Fatalf("primary retry: copies=%d other=%v", copies, h.Focused("Other"))
				}
			}
		})
	}
}

func TestCopyButtonSeparatesLabelAndContentPublications(t *testing.T) {
	label := ui.NewSignal("Copy")
	first, second := ui.NewSignal("same"), ui.NewSignal("same")
	source := ui.NewSignal(first)
	tt := testkit.New(t, func() {
		content := ui.NewMemoFunc(func() string { return source.Get().Get() }, nil)
		button.CopyButton(label, content, button.CopyButtonOptions{})
	})
	tt.SetLocale("en")
	tt.Frame()
	pt := tt.MustFind("Copy").Center()
	tt.Press(pt, 0)
	source.Set(second)
	tt.Frame()
	tt.Release(pt)
	if got := tt.Clipboard(); got != "" {
		t.Fatalf("press crossed an equal-value source change and copied %q", got)
	}
	tt.MustClick("Copy")
	label.Set("Copy again")
	first.Set("old")
	tt.Frame()
	tt.MustAccessByRole(ui.RoleButton, "Copy again")
	if tt.Clipboard() != "same" || !tt.HasText("Copied") {
		t.Fatal("the new label or the retired source disturbed the receipt")
	}
	second.Set("new")
	tt.Frame()
	if tt.HasText("Copied") {
		t.Fatal("the current source changed but its receipt remained visible")
	}
	tt.MustClick("Copy again")
	if got := tt.Clipboard(); got != "new" {
		t.Fatalf("retry copied %q, want new", got)
	}
}

func TestCopyButtonEmptyContentAndEqualPublications(t *testing.T) {
	content := ui.NewSignalFunc("", nil)
	var copied []string
	tt := testkit.New(t, func() {
		button.CopyButton("Copy", content, button.CopyButtonOptions{
			OnCopied: func(s string) { copied = append(copied, s) },
		})
	})
	tt.SetLocale("en")
	tt.Frame()
	tt.SetClipboard("previous")
	tt.MustClick("Copy")
	if tt.Clipboard() != "" || len(copied) != 1 || copied[0] != "" || !tt.HasText("Copied") {
		t.Fatalf("empty copy: clipboard=%q receipts=%q feedback=%q", tt.Clipboard(), copied, tt.Texts())
	}
	pt := tt.MustFind("Copy").Center()
	tt.Press(pt, 0)
	content.Set("")
	tt.Frame()
	tt.Release(pt)
	if len(copied) != 1 || !tt.HasText("Copied") {
		t.Fatalf("equal publication must cancel the press and keep feedback: receipts=%q feedback=%q", copied, tt.Texts())
	}
	content.Set("new")
	tt.Frame()
	if tt.HasText("Copied") {
		t.Fatal("feedback survived a change from empty to nonempty content")
	}
}

func TestCopyButtonIndependentDisabledBindings(t *testing.T) {
	disabled, busy, locked := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	parentClicks := 0
	h := testkit.New(t, func() {
		ui.Row().OnClick(func() { parentClicks++ }).Children(func() {
			button.CopyButton("Copy", "payload", button.CopyButtonOptions{
				Style: button.Style{DisabledFunc: disabled.Get, BusyFunc: busy.Get},
			}).Disabled(locked)
		})
	}, testkit.WithSize(220, 90))
	check := func() {
		t.Helper()
		h.MustClick("Copy")
		if !h.MustAccessByRole(ui.RoleButton, "Copy").Disabled || h.Clipboard() != "" || h.Focused("Copy") || parentClicks != 0 {
			t.Fatalf("disabled action: focus=%t clipboard=%q parent clicks=%d", h.Focused("Copy"), h.Clipboard(), parentClicks)
		}
	}
	check()
	locked.Set(true)
	disabled.Set(false)
	check()
	busy.Set(true)
	locked.Set(false)
	check()
	locked.Set(true)
	busy.Set(false)
	check()
	locked.Set(false)
	h.MustClick("Copy")
	if h.Clipboard() != "payload" {
		t.Fatalf("unlocked copy = %q", h.Clipboard())
	}
}

func TestCopyButtonRetainFocusLeavesTheNextOwnerAlone(t *testing.T) {
	for _, action := range []string{"copy", "transfer", "refusal", "disable"} {
		t.Run(action, func(t *testing.T) {
			disabled := ui.NewSignal(false)
			var other ui.Element
			calls := 0
			h := testkit.New(t, func() {
				ui.Row().Children(func() {
					other = button.Button("Other", button.Options{})
					button.CopyButton("Copy", "payload", button.CopyButtonOptions{
						RetainFocus: true,
						Style:       button.Style{DisabledFunc: disabled.Get},
						OnCopied: func(string) {
							calls++
							switch action {
							case "transfer":
								other.Focus()
							case "disable":
								disabled.Set(true)
							}
						},
					})
				})
			}, testkit.WithSize(320, 100))
			h.MustFocus("Other")
			if action == "refusal" {
				h.FailClipboard(errors.New("write refused"))
			}
			h.MustClick("Copy")
			h.Frame()
			wantCopy := action == "copy" || action == "refusal"
			if h.Focused("Copy") != wantCopy || h.Focused("Other") != (action == "transfer") {
				t.Fatalf("copy focus=%t, next focus=%t", h.Focused("Copy"), h.Focused("Other"))
			}
			if action == "refusal" {
				if calls != 0 || h.Clipboard() == "payload" {
					t.Fatal("failed write reported success")
				}
				h.FailClipboard(nil)
			} else if calls != 1 || h.Clipboard() != "payload" {
				t.Fatalf("copies=%d clipboard=%q", calls, h.Clipboard())
			}
			if wantCopy {
				before := calls
				h.Key(0, ui.KeyEnter)
				if calls != before+1 || !h.Focused("Copy") || h.Clipboard() != "payload" {
					t.Fatal("keyboard retry failed after pointer activation")
				}
			}
		})
	}
}

func TestCopyButtonFocusAndBusyOnReceipt(t *testing.T) {
	busy := ui.NewSignal(false)
	var b ui.Element
	h := testkit.New(t, func() {
		b = button.CopyButton("Copy", "payload", button.CopyButtonOptions{
			Style:    button.Style{BusyFunc: busy.Get},
			OnCopied: func(string) { busy.Set(true) },
		})
	}, testkit.WithSize(220, 90))
	h.MustClick("Copy")
	b.Focus()
	h.Frame()
	if info := h.MustAccessByRole(ui.RoleButton, "Copy"); !info.Disabled || !info.Busy || info.Focused {
		t.Fatalf("busy after receipt: disabled=%t busy=%t focused=%t", info.Disabled, info.Busy, info.Focused)
	}
	busy.Set(false)
	h.MustFocus("Copy")
	h.Key(0, ui.KeyEnter)
	if info := h.MustAccessByRole(ui.RoleButton, "Copy"); !info.Busy || !info.Disabled || info.Focused {
		t.Fatalf("retry: disabled=%t busy=%t focused=%t", info.Disabled, info.Busy, info.Focused)
	}
}

func TestCopyButtonCurrentKeyboardOwner(t *testing.T) {
	for _, mode := range []string{"focus", "content"} {
		t.Run(mode, func(t *testing.T) {
			source := ui.NewSignal("first")
			transfer := mode == "focus"
			h := testkit.New(t, func() {
				ui.Row().Children(func() {
					other := ui.Button("Other")
					button.CopyButton("Copy", source, button.CopyButtonOptions{}).OnKey(func(ev ui.KeyEvent) bool {
						if transfer && ev.Key == ui.KeyEnter {
							transfer = false
							other.Focus()
						}
						return false
					})
				})
			}, testkit.WithSize(320, 100))
			h.MustFocus("Copy")
			if mode == "focus" {
				h.Key(0, ui.KeyEnter)
			} else {
				h.KeyPress(0, ui.KeySpace)
				source.Set("second")
				h.KeyRelease(0, ui.KeySpace)
			}
			if h.Clipboard() != "" {
				t.Fatalf("stale keyboard activation copied %q", h.Clipboard())
			}
			h.MustFocus("Copy")
			h.Key(0, ui.KeySpace)
			if h.Clipboard() != source.Peek() {
				t.Fatalf("retry copied %q", h.Clipboard())
			}
		})
	}
}

func TestCopyButtonDisabledAppearanceAndTouch(t *testing.T) {
	disabled, locked := ui.NewSignal(true), ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(12)).Direction(ui.RightToLeft).Children(func() {
			button.CopyButton("Copy", "payload", button.CopyButtonOptions{
				Style: button.Style{DisabledFunc: disabled.Get, ReduceMotion: true},
			}).Disabled(locked)
		})
	}, testkit.WithSize(220, 90))
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		disabled.Set(true)
		locked.Set(false)
		h.SetMode(mode)
		h.Frame()
		before := bytes.Clone(h.Image().Pix)
		locked.Set(true)
		disabled.Set(false)
		h.Frame()
		if !bytes.Equal(before, h.Image().Pix) {
			t.Errorf("mode %v: internal and caller disabled faces differ", mode)
		}
	}
	locked.Set(false)
	h.Frame()
	pt := h.MustFind("Copy").Center()
	h.FingerDown(pt)
	h.FingerUp(pt)
	h.Frame()
	if h.Clipboard() != "payload" {
		t.Fatalf("touch copy = %q", h.Clipboard())
	}
}

func TestCopyButtonReceiptLeavesFocusedEditorAlone(t *testing.T) {
	draft := ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ed := ui.TextInput(draft)
			ed.Label("Draft")
			button.CopyButton("Copy", "payload", button.CopyButtonOptions{
				OnCopied: func(string) { ed.Focus() },
			})
		})
	}, testkit.WithSize(320, 140))
	h.MustFocus("Copy")
	h.Key(0, ui.KeyEnter)
	h.Type("next")
	if !h.Focused("Draft") || draft.Peek() != "next" {
		t.Fatalf("receipt took editor focus: focused=%t draft=%q", h.Focused("Draft"), draft.Peek())
	}
}

func TestCopyButtonKeepsCallerTabOrder(t *testing.T) {
	copies := 0
	h := testkit.New(t, func() {
		ui.Row().Children(func() {
			ui.Button("Before")
			button.CopyButton("Copy", "payload", button.CopyButtonOptions{
				OnCopied: func(string) { copies++ },
			}).TabStop(false)
			ui.Button("After")
		})
	}, testkit.WithSize(340, 80))
	check := func() {
		t.Helper()
		h.MustFocus("Before")
		h.Key(0, ui.KeyTab)
		if !h.Focused("After") {
			t.Fatalf("tab stopped on copy=%t", h.Focused("Copy"))
		}
	}
	check()
	h.MustFocus("Copy")
	h.FailClipboard(errors.New("refused"))
	h.Key(0, ui.KeyEnter)
	if !h.Focused("Copy") || copies != 0 || h.Clipboard() != "" {
		t.Fatalf("refusal: focus=%t copies=%d clipboard=%q", h.Focused("Copy"), copies, h.Clipboard())
	}
	h.FailClipboard(nil)
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeySpace)
	if !h.Focused("Copy") || copies != 2 || h.Clipboard() != "payload" {
		t.Fatalf("keyboard: focus=%t copies=%d clipboard=%q", h.Focused("Copy"), copies, h.Clipboard())
	}
	check()
}

func TestCopyButtonRejectsTransientPressChanges(t *testing.T) {
	for _, mode := range []string{"ancestor", "signal", "content-func", "disabled", "busy", "release-content", "release-disabled"} {
		t.Run(mode, func(t *testing.T) {
			var parent ui.Element
			var c *ui.Context
			content := ui.NewSignal("original")
			disabled, busy := ui.NewSignal(false), ui.NewSignal(false)
			copies := 0
			ran := false
			change := func() {
				ran = true
				switch mode {
				case "ancestor":
					parent.Disabled(true)
					parent.Disabled(false)
				case "signal", "content-func", "release-content":
					content.Set("changed")
					content.Set("original")
				case "disabled", "release-disabled":
					disabled.Set(true)
					disabled.Set(false)
				case "busy":
					busy.Set(true)
					busy.Set(false)
				}
			}
			onRelease := mode == "release-content" || mode == "release-disabled"
			h := testkit.New(t, func() {
				c = ui.Current()
				ui.Row().Children(func() {
					ui.Button("Other")
					parent = ui.Box().KeepFocus()
					parent.Children(func() {
						o := button.CopyButtonOptions{
							Style:    button.Style{DisabledFunc: disabled.Get, BusyFunc: busy.Get, ReduceMotion: true},
							OnCopied: func(string) { copies++ },
						}
						if mode == "content-func" {
							button.CopyButton("Copy", content.Get, o)
						} else {
							copyBtn := button.CopyButton("Copy", content, o)
							if onRelease {
								copyBtn.OnPointer(func(ev ui.PointerEvent) {
									if ev.Kind == ui.PointerRelease && !ran {
										change()
									}
								})
							}
						}
					})
				})
			}, testkit.WithSize(320, 80))
			h.MustFocus("Other")
			pt := h.MustFind("Copy").Center()
			h.Press(pt, 0)
			if mode == "ancestor" {
				change()
			} else if !onRelease {
				c.Post(change)
				h.Frame()
				if !ran {
					t.Fatal("change did not run before release")
				}
			}
			h.Release(pt)
			if !ran {
				t.Fatal("change did not run")
			}
			if copies != 0 || h.Clipboard() != "" || !h.Focused("Other") {
				t.Fatalf("stale press: copies=%d text=%q kept focus=%t", copies, h.Clipboard(), h.Focused("Other"))
			}
			h.MustClick("Copy")
			if copies != 1 || h.Clipboard() != "original" || !h.Focused("Other") {
				t.Fatalf("retry: copies=%d text=%q kept focus=%t", copies, h.Clipboard(), h.Focused("Other"))
			}
		})
	}
}
