package composer_test

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func statusVal(s composer.Status) func() composer.Status {
	return func() composer.Status { return s }
}

func modelsVal(m []composer.ExecutionModel) func() []composer.ExecutionModel {
	return func() []composer.ExecutionModel { return m }
}

func providersVal(p []composer.ExecutionProvider) func() []composer.ExecutionProvider {
	return func() []composer.ExecutionProvider { return p }
}

func permsVal(p []composer.ExecutionPermission) func() []composer.ExecutionPermission {
	return func() []composer.ExecutionPermission { return p }
}

func actionsVal(a []composer.ToolbarAction) func() []composer.ToolbarAction {
	return func() []composer.ToolbarAction { return a }
}

func itemsVal(items []composer.CompletionItem) func() []composer.CompletionItem {
	return func() []composer.CompletionItem { return items }
}

func catsVal(cats []composer.CompletionCategory) func() []composer.CompletionCategory {
	return func() []composer.CompletionCategory { return cats }
}

func goalStatusVal(st composer.GoalStatus) func() composer.GoalStatus {
	return func() composer.GoalStatus { return st }
}

func phaseVal(p recorder.Phase) func() recorder.Phase {
	return func() recorder.Phase { return p }
}

func durationVal(d time.Duration) func() time.Duration {
	return func() time.Duration { return d }
}

func samplesVal(s []float32) func() []float32 {
	return func() []float32 { return s }
}

func floatVal(v float64) func() float64 {
	return func() float64 { return v }
}

func float32Val(v float32) func() float32 {
	return func() float32 { return v }
}

func tintVal(v theme.Tint) func() theme.Tint {
	return func() theme.Tint { return v }
}

func withReducedMotion(build func()) ui.Element {
	return theme.WithReducedMotion(ui.NewSignal(true), build)
}
