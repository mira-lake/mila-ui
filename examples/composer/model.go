// Package composerexamples contains canonical, compilable Mila UI AI composer usage examples.
package composerexamples

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/contextmeter"
	"github.com/mira-lake/mila-ui/x/goal"
	"github.com/mira-lake/mila-ui/x/modelpicker"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
	"github.com/mira-lake/mila-ui/x/todo"
	"github.com/mira-lake/mila-ui/x/working"
)

// ShellModel holds host-owned state for Composer01.
type ShellModel struct {
	Composer     composer.State
	VoicePhase   *ui.Signal[recorder.Phase]
	VoiceElapsed *ui.Signal[time.Duration]
}

// Close releases host-owned resources held by m.
func (m *ShellModel) Close() {
	if m == nil {
		return
	}
	m.Composer.Close()
}

// CompletionModel holds host-owned state for Composer02.
type CompletionModel struct {
	Composer  composer.State
	ShortRefs *ui.Signal[bool]
}

// Close releases host-owned resources held by m.
func (m *CompletionModel) Close() {
	if m == nil {
		return
	}
	m.Composer.Close()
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

// Close releases host-owned resources held by m.
func (m *AttachmentModel) Close() {
	if m == nil {
		return
	}
	m.Composer.Close()
	if m.Files != nil {
		m.Files.Close()
	}
	m.Viewer.Dismiss()
}

// ToolbarModel holds host-owned execution, context, and attachment state for Composer04.
type ToolbarModel struct {
	Composer  composer.State
	Files     *dropzone.State
	Context   *contextmeter.ContextCapacityState
	ModelID   *ui.Signal[string]
	EffortID  *ui.Signal[string]
	SpeedID   *ui.Signal[string]
	PermID    *ui.Signal[string]
	Providers func() []modelpicker.Provider
	Models    func() []modelpicker.Model
	PermList  func() []modelpicker.Permission
	Items     func() []composer.CompletionItem
	Remaining func(modelID string) float64
}

// Close releases host-owned resources held by m.
func (m *ToolbarModel) Close() {
	if m == nil {
		return
	}
	m.Composer.Close()
	if m.Files != nil {
		m.Files.Close()
	}
	if m.Context != nil {
		m.Context.Dismiss()
	}
}

// UtilityRailModel holds host-owned top-tray state for Composer05.
type UtilityRailModel struct {
	Composer     composer.State
	Todo         todo.State
	Todos        *ui.Signal[[]todo.Item]
	Goal         goal.State
	GoalStatus   *ui.Signal[goal.Status]
	GoalTitle    *ui.Signal[string]
	TasksPopover taskmonitor.State
	Tasks        *ui.Signal[[]taskmonitor.Task]
	Context      *contextmeter.ContextCapacityState
	WorkingData  func() working.BarData
	Execution    modelpicker.Options
}

// Close releases host-owned resources held by m.
func (m *UtilityRailModel) Close() {
	if m == nil {
		return
	}
	m.Composer.Close()
	m.Todo.Dismiss()
	m.Goal.Dismiss()
	m.TasksPopover.Dismiss()
	if m.Context != nil {
		m.Context.Dismiss()
	}
}

// OrchestrationModel holds host-owned queue orchestration state for Composer06.
type OrchestrationModel struct {
	SendLabel           prop.Text
	SendHint            prop.Text
	SteerDisabledReason func(composer.TurnBlock) string
	Composer            composer.State
	QueuePaused         *ui.Signal[bool]
	Context             *contextmeter.ContextCapacityState
	Status              func() composer.Status
	IsRunning           func() bool
	TopTray             func()
	Execution           modelpicker.Options
}

// Close releases host-owned resources held by m.
func (m *OrchestrationModel) Close() {
	if m == nil {
		return
	}
	m.Composer.Close()
	if m.Context != nil {
		m.Context.Dismiss()
	}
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

// Close releases host-owned resources held by m.
func (m *ConversationModel) Close() {
	if m == nil {
		return
	}
	m.Draft.Close()
	if m.Files != nil {
		m.Files.Close()
	}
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

// Close releases host-owned resources held by m.
func (m *SettingsModel) Close() {
	if m == nil {
		return
	}
	m.Composer.Close()
	if m.Files != nil {
		m.Files.Close()
	}
	m.Viewer.Dismiss()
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
