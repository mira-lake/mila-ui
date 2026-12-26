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
	for _, mode := range []string{"secondary", "middle", "ancestor"} {
		t.Run(mode, func(t *testing.T) {
			content := ui.NewSignal("first")
			disabled := ui.NewSignal(false)
			copies := 0
			h := testkit.New(t, func() {
				ui.Row().Style(s.Gap(12)).Children(func() {
					ui.Button("Other")
					ui.Box().KeepFocus().Disabled(disabled).Children(func() {
						button.CopyButton("Copy", content, button.CopyButtonOptions{
							OnCopied: func(string) { copies++ },
						})
					})
				})
			}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))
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
				disabled.Set(true)
				h.Frame()
				h.Release(b)
			}
			if copies != 0 || h.Clipboard() != "untouched" || !h.Focused("Other") {
				t.Fatalf("unexpected copy or focus change: copies=%d clipboard=%q other=%v", copies, h.Clipboard(), h.Focused("Other"))
			}
			disabled.Set(false)
			h.Frame()
			h.MustFocus("Copy")
			h.Key(0, ui.KeyEnter)
			h.Key(0, ui.KeySpace)
			if copies != 2 || h.Clipboard() != content.Peek() {
				t.Fatalf("keyboard retry: copies=%d clipboard=%q", copies, h.Clipboard())
			}
			h.MustFocus("Other")
			h.MustClick("Copy")
			if copies != 3 || !h.Focused("Other") {
				t.Fatalf("primary retry: copies=%d other=%v", copies, h.Focused("Other"))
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
	source.Set(second)
	tt.Frame()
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
	content.Set("new")
	tt.Frame()
	if tt.HasText("Copied") {
		t.Fatal("feedback survived a change from empty to nonempty content")
	}
}

func TestCopyButtonIndependentDisabledBindings(t *testing.T) {
	parentDis, busy, locked := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	parentClicks := 0
	h := testkit.New(t, func() {
		ui.Row().OnClick(func() { parentClicks++ }).Children(func() {
			ui.Box().Disabled(parentDis).Children(func() {
				button.CopyButton("Copy", "payload", button.CopyButtonOptions{
					Style: button.Style{Busy: busy.Get},
				}).Disabled(locked)
			})
		})
	}, testkit.WithSize(220, 90))
	check := func() {
		t.Helper()
		h.Frame()
		h.MustClick("Copy")
		if !h.MustAccessByRole(ui.RoleButton, "Copy").Disabled || h.Clipboard() != "" || h.Focused("Copy") || parentClicks != 0 {
			t.Fatalf("disabled action: focus=%t clipboard=%q parent clicks=%d", h.Focused("Copy"), h.Clipboard(), parentClicks)
		}
	}
	check()
	locked.Set(true)
	parentDis.Set(false)
	check()
	busy.Set(true)
	locked.Set(false)
	check()
	locked.Set(true)
	busy.Set(false)
	check()
	locked.Set(false)
	h.Frame()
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
						OnCopied: func(string) {
							calls++
							switch action {
							case "transfer":
								other.Focus()
							case "disable":
								disabled.Set(true)
							}
						},
					}).Disabled(disabled)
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
			Style:    button.Style{Busy: busy.Get},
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
	source := ui.NewSignal("first")
	transfer := true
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
	h.Key(0, ui.KeyEnter)
	if h.Clipboard() != "" {
		t.Fatalf("stale keyboard activation copied %q", h.Clipboard())
	}
	h.MustFocus("Copy")
	h.Key(0, ui.KeySpace)
	if h.Clipboard() != source.Peek() {
		t.Fatalf("retry copied %q", h.Clipboard())
	}
}

func TestCopyButtonDisabledAppearanceAndTouch(t *testing.T) {
	parentDis, locked := ui.NewSignal(true), ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(12)).Direction(ui.RightToLeft).Disabled(parentDis).Children(func() {
			button.CopyButton("Copy", "payload", button.CopyButtonOptions{}).Disabled(locked)
		})
	}, testkit.WithSize(220, 90), testkit.WithReduceMotion(true))
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		parentDis.Set(true)
		locked.Set(false)
		h.SetMode(mode)
		h.Frame()
		before := bytes.Clone(h.Image().Pix)
		locked.Set(true)
		parentDis.Set(false)
		h.Frame()
		if !bytes.Equal(before, h.Image().Pix) {
			t.Errorf("mode %v: parent and direct disabled faces differ", mode)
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

func TestCopyButtonLazyContentWithSourceVersion(t *testing.T) {
	version := ui.NewSignal(5)
	payload := "v5"
	reads := 0
	tt := testkit.New(t, func() {
		button.CopyButton("Copy", func() string {
			reads++
			return payload
		}, button.CopyButtonOptions{
			RetainFocus:   true,
			SourceVersion: version.Get,
		})
	})
	tt.SetLocale("en")
	tt.Frame()
	if reads != 0 {
		t.Fatalf("lazy content evaluated %d times on mount, want 0", reads)
	}

	// Advancing and changing SourceVersion (including to zero) must not evaluate content eagerly.
	payload = "v6"
	version.Set(6)
	tt.Frame()
	payload = "v0"
	version.Set(0)
	tt.Frame()
	if reads != 0 {
		t.Fatalf("lazy content evaluated %d times on version changes, want 0", reads)
	}

	// Activating copy evaluates content exactly once and displays Copied.
	tt.MustClick("Copy")
	if reads != 1 || tt.Clipboard() != "v0" || !tt.HasText("Copied") {
		t.Fatalf("first lazy copy: reads=%d clipboard=%q texts=%v", reads, tt.Clipboard(), tt.Texts())
	}

	// Re-notifying with the same version keeps the receipt alive.
	version.Notify()
	tt.Frame()
	if reads != 1 || !tt.HasText("Copied") {
		t.Fatalf("same-version notify disturbed receipt or read content: reads=%d texts=%v", reads, tt.Texts())
	}

	// Changing version retires the receipt without eagerly reading content.
	payload = "v7"
	version.Set(7)
	tt.Frame()
	if reads != 1 || tt.HasText("Copied") {
		t.Fatalf("version change did not retire receipt cleanly: reads=%d texts=%v", reads, tt.Texts())
	}

	// Failed write shows Copy failed and retires when SourceVersion changes again.
	tt.FailClipboard(errors.New("write refused"))
	tt.MustClick("Copy")
	if reads != 2 || !tt.HasText("Copy failed") {
		t.Fatalf("failed lazy copy: reads=%d texts=%v", reads, tt.Texts())
	}
	tt.FailClipboard(nil)
	payload = "v0-again"
	version.Set(0)
	tt.Frame()
	if reads != 2 || tt.HasText("Copy failed") {
		t.Fatalf("version reset to zero did not retire failed receipt: reads=%d texts=%v", reads, tt.Texts())
	}

	tt.MustClick("Copy")
	if reads != 3 || tt.Clipboard() != "v0-again" || !tt.HasText("Copied") {
		t.Fatalf("retry after version change: reads=%d clipboard=%q texts=%v", reads, tt.Clipboard(), tt.Texts())
	}
}

func TestCopyButtonRejectsReplacedSource(t *testing.T) {
	for _, versioned := range []bool{false, true} {
		for _, key := range []bool{false, true} {
			version := ui.NewSignal(1)
			text := ui.NewSignal("old")
			reads := 0
			h := testkit.New(t, func() {
				var o button.CopyButtonOptions
				if versioned {
					o.SourceVersion = version.Get
				}
				button.CopyButton("Copy", func() string { reads++; return text.Get() }, o)
			})
			p := h.MustFind("Copy").Center()
			if key {
				h.MustFocus("Copy")
				h.KeyPress(0, ui.KeySpace)
			} else {
				h.Press(p, 0)
			}
			text.Set("new")
			version.Set(2)
			h.Frame()
			if key {
				h.KeyRelease(0, ui.KeySpace)
			} else {
				h.Release(p)
			}
			if h.Clipboard() != "" || versioned && reads != 0 {
				t.Errorf("stale press copied %q with %d reads, versioned=%v key=%v", h.Clipboard(), reads, versioned, key)
			}
			h.ClickAt(p)
			if h.Clipboard() != "new" {
				t.Error("fresh click did not copy replacement")
			}
		}
	}
}
