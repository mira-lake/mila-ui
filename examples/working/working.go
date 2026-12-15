// Package workingexamples contains canonical, compilable Mila UI working state, working bar, and activity indicator examples.
package workingexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/working"
)

// SampleRoundMetrics builds a representative metrics snapshot for Working02 and Working11.
func SampleRoundMetrics(ref working.MetricsRef, terminal bool, outcome string) working.MetricsSnapshot {
	return working.MetricsSnapshot{
		Ref:      ref,
		Terminal: terminal,
		Outcome:  outcome,
		Source:   "In-memory demo snapshot",
		Coverage: "Sample round readings",
		Observed: "2026-11-12T19:00:00+08:00",
		Metrics: []working.Metric{
			{ID: "model", Label: "Model", Value: "Sol", Known: true, Group: "Model settings"},
			{ID: "thinking", Label: "Reasoning effort", Value: "high", Known: true, Group: "Model settings"},
			{ID: "elapsed", Label: "Elapsed", Value: "1m 24s", Compact: "1m 24s", Known: true, Group: "Readings"},
			{ID: "total", Label: "Total", Value: "24,800", Compact: "24.8k", Unit: "Token", Known: true, Group: "Readings"},
			{ID: "speed", Label: "Output speed", Value: "≈ 42", Compact: "≈ 42", Unit: "Token/s", Known: true, Group: "Readings"},
			{ID: "hit", Label: "Cache hit rate", Value: "85.7", Compact: "85.7", Unit: "%", Known: true, Group: "Quality"},
			{ID: "first", Label: "Time to first token", Value: "0.8", Compact: "0.8", Unit: "s", Known: true, Group: "Quality"},
			{ID: "input", Label: "Total input", Value: "22,400", Compact: "22.4k", Unit: "Token", Known: true, Group: "Token breakdown"},
			{ID: "read", Label: "Cache read", Value: "19,200", Compact: "19.2k", Unit: "Token", Known: true, Group: "Token breakdown"},
			{ID: "write", Label: "Cache write", Value: "0", Compact: "0", Unit: "Token", Known: true, Group: "Token breakdown"},
			{ID: "output", Label: "Output", Value: "2,400", Compact: "2.4k", Unit: "Token", Known: true, Group: "Token breakdown"},
			{ID: "reasoning", Label: "Reasoning", Value: "1,200", Compact: "1.2k", Unit: "Token", Known: true, Group: "Token breakdown"},
		},
	}
}

// Working01 demonstrates driving WorkingBar directly from an observed execution state signal.
//
//mila:example Working-01
func Working01(observedExecution *ui.Signal[working.ExecutionState]) {
	// WorkingBar derives the face, ink and cadence from the observed execution.
	// Initialize observedExecution with ui.NewSignal(working.ExecutionWorking) on the owning model.
	working.Bar(func() working.BarData {
		return working.BarData{
			Visible:         true,
			Execution:       observedExecution.Get(),
			AnimateActivity: true,
		}
	}, working.BarOptions{})
}

// Working02 demonstrates mounting a lifecycle WorkingBar with a live MetricsSnapshot signal.
//
//mila:example Working-02
func Working02(hasObservation bool, ref working.MetricsRef, snapshot *ui.Signal[working.MetricsSnapshot]) {
	// The host mounts the bar after the first observed round and publishes later
	// observations with snapshot.Set on the UI thread while preserving ref.
	if hasObservation {
		working.Bar(func() working.BarData {
			return working.BarData{
				Snapshot:        snapshot.Get(),
				Slot:            ref,
				Visible:         true,
				Status:          "Working",
				Execution:       working.ExecutionWorking,
				Disconnected:    false,
				AnimateActivity: true,
			}
		}, working.BarOptions{
			Activity: working.ActivityCodex,
		})
	}
}

// Working11 demonstrates the RoundMetrics footer with copy and fork actions for a completed round.
//
//mila:example Working-11
func Working11(forks *ui.Signal[int]) {
	// Retain forks (ui.NewSignal(0)) on the owning host model.
	ref := working.MetricsRef{Session: "s", Thread: "t", Round: "4", Window: "w"}
	snapshot := working.MetricsSnapshot{
		Ref:      ref,
		Terminal: true,
		Outcome:  "Completed",
		Source:   "In-memory demo snapshot",
		Coverage: "Sample round readings",
		Observed: "2026-11-12T19:00:00+08:00",
		Metrics: []working.Metric{
			{ID: "model", Label: "Model", Value: "Sol", Known: true, Group: "Model settings"},
			{ID: "thinking", Label: "Reasoning effort", Value: "high", Known: true, Group: "Model settings"},
			{ID: "elapsed", Label: "Elapsed", Value: "1m 24s", Compact: "1m 24s", Known: true, Group: "Readings"},
			{ID: "total", Label: "Total", Value: "24,800", Compact: "24.8k", Unit: "Token", Known: true, Group: "Readings"},
			{ID: "speed", Label: "Output speed", Value: "≈ 42", Compact: "≈ 42", Unit: "Token/s", Known: true, Group: "Readings"},
			{ID: "hit", Label: "Cache hit rate", Value: "85.7", Compact: "85.7", Unit: "%", Known: true, Group: "Quality"},
			{ID: "first", Label: "Time to first token", Value: "0.8", Compact: "0.8", Unit: "s", Known: true, Group: "Quality"},
			{ID: "input", Label: "Total input", Value: "22,400", Compact: "22.4k", Unit: "Token", Known: true, Group: "Token breakdown"},
			{ID: "read", Label: "Cache read", Value: "19,200", Compact: "19.2k", Unit: "Token", Known: true, Group: "Token breakdown"},
			{ID: "write", Label: "Cache write", Value: "0", Compact: "0", Unit: "Token", Known: true, Group: "Token breakdown"},
			{ID: "output", Label: "Output", Value: "2,400", Compact: "2.4k", Unit: "Token", Known: true, Group: "Token breakdown"},
			{ID: "reasoning", Label: "Reasoning", Value: "1,200", Compact: "1.2k", Unit: "Token", Known: true, Group: "Token breakdown"},
		},
	}

	replyText := "This round's changes are complete and verified.\nSplit the read and write paths into independent snapshots with boundary tests. Open the trailing icon to inspect this round's breakdown."
	working.RoundMetrics(
		func() working.MetricsSnapshot { return snapshot },
		func() working.MetricsRef { return ref },
		working.MetricsOptions{
			Actions: func() {
				look := button.Style{Size: button.Small, Variant: button.Quiet}
				button.CopyButton("Copy reply", replyText, button.CopyButtonOptions{Style: look, ExpandLabel: true}).Key("round-copy")
				button.ExpandingIconButton("Fork conversation from this round", icons.GitFork(), look).Key("round-fork").OnClick(func() {
					forks.Update(func(n int) int { return n + 1 })
				})
			},
		},
	)
	ui.Show(func() bool { return forks.Get() > 0 }, func() {
		ui.Textf("%s (#%d)", "Forked a new conversation from Round 4", forks).Role(ui.RoleStatus)
	})
}
