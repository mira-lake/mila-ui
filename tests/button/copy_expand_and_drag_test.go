package button_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCopyButtonExpandLabelStaysExpandedDuringReceipt(t *testing.T) {
	copies := 0
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Align(s.Start)).Children(func() {
			button.CopyButton("Copy", "hello", button.CopyButtonOptions{
				Style:       button.Style{Size: button.Small, Variant: button.Quiet},
				ExpandLabel: true,
				OnCopied:    func(string) { copies++ },
			})
		})
	}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	restBtn := tt.MustAccessByRole(ui.RoleButton, "Copy")
	restW := restBtn.Bounds.W
	center := ui.Point{X: restBtn.Bounds.X + restBtn.Bounds.W/2, Y: restBtn.Bounds.Y + restBtn.Bounds.H/2}

	tt.MoveTo(center)
	tt.Frame()
	hoverW := tt.MustAccessByRole(ui.RoleButton, "Copy").Bounds.W
	if hoverW <= restW+10 {
		t.Fatalf("expected hover expansion: restW=%.1f hoverW=%.1f", restW, hoverW)
	}

	tt.ClickAt(center)
	tt.Frame()
	outside := ui.Point{X: restBtn.Bounds.X + hoverW + 40, Y: restBtn.Bounds.Y + restBtn.Bounds.H + 30}
	tt.MoveTo(outside)
	tt.Advance(50 * time.Millisecond)
	tt.Frame()

	receiptBtn := tt.MustAccessByRole(ui.RoleButton, "Copy")
	if copies != 1 {
		t.Fatalf("copies=%d, want 1", copies)
	}
	if receiptBtn.Bounds.W <= restW+10 {
		t.Fatalf("CopyButton(ExpandLabel:true) collapsed during active receipt: restW=%.1f receiptW=%.1f", restW, receiptBtn.Bounds.W)
	}
	if receiptBtn.Description != "Copied" {
		t.Fatalf("receipt description=%q, want single %q", receiptBtn.Description, "Copied")
	}
}

func TestCopyButtonCompetingPressDoesNotBlockImmediateEnter(t *testing.T) {
	copies := 0
	var ctx *ui.Context
	tt := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16), s.Align(s.Start)).Children(func() {
			button.CopyButton("Copy", "hello", button.CopyButtonOptions{
				Style:    button.Style{Size: button.Small, Variant: button.Quiet},
				OnCopied: func(string) { copies++ },
			})
			ui.Button("Other")
		})
	}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	copyPt := tt.MustFind("Copy").Center()

	// Left-press Copy (focusing it), right-press Copy (competing capture steal),
	// release Left on Copy: inner clipboard guard blocks click without consuming
	// any stacked outer GuardSelfRelease, so an immediate Enter shortcut queued
	// before Release's own c.Post cleanup must not be swallowed.
	tt.Press(copyPt, 0)
	tt.PressButton(copyPt, 1, 1)
	copiesBeforeEnter := -1
	ctx.Post(func() {
		copiesBeforeEnter = copies
		tt.Key(0, ui.KeyEnter)
	})
	tt.Release(copyPt)
	tt.ReleaseButton(copyPt, 1)
	if copiesBeforeEnter != 0 {
		t.Fatalf("competing secondary press hijack copied %d times", copiesBeforeEnter)
	}
	if copies != 1 {
		t.Fatalf("immediate Enter before Post cleanup copied %d times, want 1", copies)
	}
}

func TestToggleButtonHitSlopReleaseActivatesAndOffElementLeavesEnterReady(t *testing.T) {
	active := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Align(s.Start)).Children(func() {
			button.ToggleButton(active, "Pin", button.Options{
				Style: button.Style{Size: button.Compact},
			}).Style(s.HitSlop(12))
		})
	}, testkit.WithSize(320, 140), testkit.WithMode(theme.AppearanceLight))
	tt.Frame()

	r := tt.MustFind("Pin")
	inside := r.Center()
	inSlop := ui.Point{X: r.X + r.W + 6, Y: inside.Y}
	outside := ui.Point{X: r.X + r.W + 40, Y: r.Y + r.H + 40}

	// Releasing inside s.HitSlop beyond the button's layout box must still activate.
	tt.Press(inside, 0)
	tt.MoveTo(inSlop)
	tt.Release(inSlop)
	tt.Frame()
	if !active.Peek() {
		t.Fatal("release inside HitSlop beyond layout box was rejected")
	}

	// Releasing outside HitSlop must not toggle and must leave keyboard Enter working.
	tt.Press(inside, 0)
	tt.MoveTo(outside)
	tt.Release(outside)
	tt.Frame()
	if !active.Peek() {
		t.Fatal("off-element release should not toggle")
	}

	tt.MustFocus("Pin")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if active.Peek() {
		t.Fatal("off-element pointer release blocked subsequent keyboard Enter")
	}
}

func TestToggleGroupDuplicateIDsDisambiguateWithoutCollision(t *testing.T) {
	s1 := ui.NewSignal(false)
	s2 := ui.NewSignal(false)
	s3 := ui.NewSignal(false)
	items := []button.ToggleItem{
		{ID: "a", Label: "First", On: s1},
		{ID: "a", Label: "Second", On: s2},
		{ID: "a#1", Label: "Third", On: s3},
	}
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Align(s.Start)).Children(func() {
			button.ToggleGroup(items, button.ToggleGroupOptions{})
		})
	}, testkit.WithSize(420, 120), testkit.WithMode(theme.AppearanceLight))
	tt.Frame()

	for _, label := range []string{"First", "Second", "Third"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
	}
	tt.Frame()
	if !s1.Peek() || !s2.Peek() || !s3.Peek() {
		t.Fatalf("duplicate-ID toggle group items did not toggle independently: s1=%v s2=%v s3=%v", s1.Peek(), s2.Peek(), s3.Peek())
	}
}

func TestToggleGroupSyncReenableBeforeNextLayoutAllowsActivation(t *testing.T) {
	s1 := ui.NewSignal(false)
	disabled := ui.NewSignal(true)
	items := []button.ToggleItem{
		{ID: "a", Label: "Bold", On: s1},
	}
	tt := testkit.New(t, func() {
		ui.Box().Style(s.Padding(24)).Disabled(disabled).Children(func() {
			button.ToggleGroup(items, button.ToggleGroupOptions{})
		})
	}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight))
	tt.Frame()

	boldPt := tt.MustFind("Bold").Center()

	// Synchronously re-enable and flush without running a layout/paint frame first:
	// groupDis still holds the previous layout width, while DisabledSync reflects enabled immediately.
	disabled.Set(false)
	ui.Flush()
	tt.ClickAt(boldPt)
	tt.Frame()

	if !s1.Peek() {
		t.Fatal("ToggleGroup item rejected activation after ancestor synchronously re-enabled before next layout")
	}
}
