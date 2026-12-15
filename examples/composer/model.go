// Package composerexamples contains canonical, compilable Mila UI AI composer usage examples.
package composerexamples

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/taskmonitor"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

// ShellModel holds host-owned state for Composer01.
type ShellModel struct {
	Composer     composer.State
	VoicePhase   *ui.Signal[recorder.Phase]
	VoiceElapsed *ui.Signal[time.Duration]
}

// CompletionModel holds host-owned state for Composer02.
type CompletionModel struct {
	Composer  composer.State
	ShortRefs *ui.Signal[bool]
}

// CompletionPrefs holds host-owned completion and dock settings for Composer02.
type CompletionPrefs struct {
	FolderDrillDown bool
	ShowDockRefs    bool
	DockCollapsed   bool
	TagTintPct      float32
}

// AttachmentModel holds host-owned state for Composer03.
type AttachmentModel struct {
	Tree     filetree.State
	Composer composer.State
	Files    *dropzone.State
	Viewer   imageviewer.State
}

// ToolbarModel holds host-owned execution, context, and attachment state for Composer04.
type ToolbarModel struct {
	Composer  composer.State
	Files     *dropzone.State
	Context   *meter.ContextCapacityState
	ModelID   *ui.Signal[string]
	EffortID  *ui.Signal[string]
	SpeedID   *ui.Signal[string]
	PermID    *ui.Signal[string]
	Providers func() []composer.ExecutionProvider
	Models    func() []composer.ExecutionModel
	PermList  func() []composer.ExecutionPermission
	Items     func() []composer.CompletionItem
	Remaining func(modelID string) float64
}

// UtilityRailModel holds host-owned top-tray state for Composer05.
type UtilityRailModel struct {
	Composer     composer.State
	Todo         checklist.TodoState
	Todos        *ui.Signal[[]checklist.TodoItem]
	Goal         composer.GoalState
	GoalStatus   *ui.Signal[composer.GoalStatus]
	GoalTitle    *ui.Signal[string]
	TasksPopover taskmonitor.State
	Tasks        *ui.Signal[[]taskmonitor.Task]
	Context      *meter.ContextCapacityState
	WorkingData  func() working.BarData
	Execution    composer.ExecutionOptions
}

// OrchestrationModel holds host-owned queue orchestration state for Composer06.
type OrchestrationModel struct {
	Composer    composer.State
	QueuePaused *ui.Signal[bool]
	Context     *meter.ContextCapacityState
	Status      func() composer.Status
	IsRunning   func() bool
	TopTray     func()
	Execution   composer.ExecutionOptions
}

// OrchestrationPrefs holds host-owned queue preferences for Composer06.
type OrchestrationPrefs struct {
	QueueEnabled       bool
	ShowBatchCards     bool
	Priority           composer.QueuePriority
	AutoMergeCallbacks bool
}

// ConversationModel holds host-owned state for the complete conversation Composer07.
type ConversationModel struct {
	Draft                composer.State
	Files                *dropzone.State
	Status               func() composer.Status
	ActiveModelRemaining func() float64
	Completion           composer.CompletionOptions
	Toolbar              composer.ToolbarOptions
	TopTray              func()
	ShouldEnqueue        func(composer.SubmitEvent) bool
}

// ConversationPrefs holds host-owned behavioral preferences for Composer07.
type ConversationPrefs struct {
	SubmitShortcut           composer.SubmitShortcut
	CollapseOnSubmit         bool
	EscapeStop               composer.EscapeStopMode
	PlanTint                 theme.Tint
	DisableLongPasteCollapse bool
	InlineAnchors            bool
}

// SettingsModel holds host-owned state bound directly to Composer08 preferences.
type SettingsModel struct {
	Composer       composer.State
	Files          *dropzone.State
	Viewer         imageviewer.State
	QueuePaused    *ui.Signal[bool]
	Status         func() composer.Status
	RemainingQuota func() float64
	Candidates     func() []composer.CompletionItem
}

// SettingsPrefs holds host-owned settings mapped directly onto composer.Options in Composer08.
type SettingsPrefs struct {
	SubmitShortcut           composer.SubmitShortcut
	CollapseOnSubmit         bool
	EscapeStop               composer.EscapeStopMode
	DraftSlots               int
	DraftPrevChord           shortcut.Chord
	DraftNextChord           shortcut.Chord
	DraftPreview             bool
	QueueEnabled             bool
	ShowBatchCards           bool
	DisableLongPasteCollapse bool
	InlineAnchors            bool
	ShowDockRefs             bool
	DockCollapsed            bool
	TagTint                  theme.Tint
	PlanTint                 theme.Tint
}

// CompletionOptions builds composer.CompletionOptions from host-owned preferences and candidates.
func (p SettingsPrefs) CompletionOptions(candidates func() []composer.CompletionItem) composer.CompletionOptions {
	return composer.CompletionOptions{Items: candidates}
}
