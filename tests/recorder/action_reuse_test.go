package recorder_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRecorderSecondaryPressCancelsAction(t *testing.T) {
	hits := 0
	action := func() { hits++ }
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			recorder.Recorder(recorder.Options{
				Phase:        constPhase(recorder.Recording),
				CancelLabel:  prop.Str("Discard"),
				ConfirmLabel: prop.Str("Finish"),
				OnCancel:     action,
				OnConfirm:    action,
			})
			recorder.Recorder(recorder.Options{
				Expansion:  recorder.InPlace,
				StartLabel: prop.Str("Record"),
				OnStart:    action,
			})
		})
	}, testkit.WithSize(400, 140), testkit.WithReduceMotion(true))
	center := func(name string) ui.Point {
		r := h.MustAccessByRole(ui.RoleButton, name).Bounds
		return pt(r.X+r.W/2, r.Y+r.H/2)
	}
	for _, name := range []string{"Discard", "Finish", "Record"} {
		target := center(name)
		source := center("Discard")
		if target == source {
			source = center("Finish")
		}
		before := hits
		for _, other := range []int{1, 2} {
			for _, start := range []ui.Point{source, target} {
				h.PressButton(start, 0, 1)
				h.PressButton(target, other, 1)
				h.ReleaseButton(target, 0)
				h.ReleaseButton(target, other)
				if hits != before {
					t.Fatalf("%s activated after button %d took capture from %v", name, other, start)
				}
			}
		}
		h.ClickAt(target)
		if hits != before+1 {
			t.Fatalf("%s did not accept a fresh click", name)
		}
	}
}

func TestRecorderProcessingLabelFollowsDynamicTypographyScale(t *testing.T) {
	base := *theme.ResolveOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight}, false)
	scaled := base
	scaled.Typography.Label = base.Typography.Label * 2
	scaled.Typography.Caption = base.Typography.Caption * 2
	tokSig := ui.NewSignalFunc(&base, nil)

	h := testkit.New(t, func() {
		theme.WithTokens(tokSig, func() {
			recorder.Recorder(recorder.Options{
				Phase:     constPhase(recorder.Processing),
				BusyLabel: prop.Str("Transcribing"),
				OnCancel:  func() {},
				Width:     320,
			})
		})
	}, testkit.WithSize(360, 120), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	before := h.MustAccessByRole(ui.RoleStatus, "Transcribing").Bounds
	tokSig.Set(&scaled)
	h.Frame()
	after := h.MustAccessByRole(ui.RoleStatus, "Transcribing").Bounds
	if after.H <= before.H+4 {
		t.Fatalf("processing label did not scale with dynamic typography: before=%+v after=%+v", before, after)
	}
}
