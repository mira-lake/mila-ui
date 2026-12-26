// Package toolcallexamples contains compilable Mila UI x/toolcall usage examples.
package toolcallexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

// CallRow demonstrates a single tool invocation row with inline diff stats,
// a clickable summary target, an in-place trailing action, and collapsible detail.
func CallRow(expanded *ui.Signal[bool], onOpenSummary, onOpenDiff func()) {
	stats := &toolcall.DiffStats{Added: 18, Deleted: 4}
	toolcall.ToolCall(expanded, toolcall.Options{
		Style:            toolcall.Outlined,
		Name:             prop.Str("Edit"),
		Summary:          prop.Str("router.go"),
		Status:           prop.Str("Done"),
		Elapsed:          prop.Str("0.2 s"),
		Icon:             icons.FilePenLine(),
		IconTone:         toolcall.IconMutate,
		Succeeded:        prop.True,
		OpenSummaryLabel: prop.Str("Open router.go"),
		OnOpenSummary:    onOpenSummary,
		DiffStats:        func() *toolcall.DiffStats { return stats },
		TrailingAction: func() *toolcall.Action {
			if onOpenDiff == nil {
				return nil
			}
			return &toolcall.Action{
				Icon:    icons.FileDiff(),
				Label:   "Open diff",
				OnClick: onOpenDiff,
			}
		},
		Detail: func() {
			ui.Text("Updated route handler and verified unit tests.")
		},
	})
}

// ExecutionGroup demonstrates a chronological execution stage with priority-ranked
// category filters and caller-filtered child rows.
func ExecutionGroup(state *toolcall.GroupState, readOpen, runOpen *ui.Signal[bool]) {
	filters := []toolcall.GroupFilter{
		{ID: "read", Label: "Read", Count: 1, Priority: toolcall.GroupFilterCompleted},
		{ID: "command", Label: "Run", Count: 1, Priority: toolcall.GroupFilterRunning},
	}
	toolcall.Group(state, toolcall.GroupOptions{
		Style: toolcall.GroupContained,
		Header: toolcall.Options{
			Name:      prop.Str("Checks"),
			Icon:      icons.Layers(),
			Summary:   prop.Str("2 calls"),
			Status:    prop.Str("Done"),
			Succeeded: prop.True,
		},
		Filters: func() []toolcall.GroupFilter { return filters },
		Rows: func() {
			ui.Show(func() bool { return state.Includes("r1", "read") }, func() {
				toolcall.ToolCall(readOpen, toolcall.Options{
					Name:      prop.Str("Read"),
					Summary:   prop.Str("router.go"),
					Status:    prop.Str("Done"),
					Icon:      icons.FileText(),
					IconTone:  toolcall.IconInspect,
					Succeeded: prop.True,
					Detail:    func() { ui.Text("Loaded 142 lines.") },
				}).Key("r1")
			})
			ui.Show(func() bool { return state.Includes("c1", "command") }, func() {
				toolcall.ToolCall(runOpen, toolcall.Options{
					Name:      prop.Str("Run"),
					Summary:   prop.Str("go test ./..."),
					Status:    prop.Str("Done"),
					Icon:      icons.Terminal(),
					IconTone:  toolcall.IconExecute,
					Succeeded: prop.True,
					Detail:    func() { ui.Text("ok") },
				}).Key("c1")
			})
		},
	})
}

// ConversationRecap demonstrates a conversation recap card that opens automatically
// on its first settled successful result and preserves reader disclosure thereafter.
func ConversationRecap(state *toolcall.RecapState, busy *ui.Signal[bool]) {
	toolcall.Recap(state, toolcall.Options{
		Name:      prop.Str("/recap"),
		Summary:   prop.Str("Session summary"),
		Icon:      icons.BookOpenText(),
		Busy:      busy.Get,
		Succeeded: prop.Not(busy.Get),
		Status: func() string {
			if busy.Get() {
				return "Generating"
			}
			return "Done"
		},
		Detail: func() {
			ui.Text("Inspected 2 files and verified tests.")
		},
	})
}

// TranslatedThinking shares the host's reading preference across reasoning rows.
func TranslatedThinking(expanded, ready *ui.Signal[bool], view *ui.Signal[toolcall.TranslationView]) {
	toolcall.Thinking(expanded, toolcall.ThinkingOptions{
		OriginalSummary:   prop.Str("Checking the schema"),
		TranslatedSummary: prop.Str("Vérification du schéma"),
		TranslationReady:  ready.Get,
		View:              view.Get,
		OnViewChange:      view.Set,
		Detail: func(v toolcall.TranslationView) {
			if v == toolcall.TranslationViewTranslated {
				ui.Text("Les deux tables utilisent la même clé.")
				return
			}
			ui.Text("Both tables use the same key.")
		},
	})
}
