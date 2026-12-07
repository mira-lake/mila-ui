package gallery

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type composerQueuePreferences struct {
	QueueEnabled       bool
	FollowUpMode       string // "queue" or "steer"
	QueuePriorityKey   string // "agent-first", "fifo", or "user-first"
	AutoMergeCallbacks bool
	ShowBatchCards     bool
	QueueSeeded        bool
}

func (q *composerQueuePreferences) seedQueue() {
	if q.QueueSeeded {
		return
	}
	q.QueueSeeded = true
	q.resetQueueDefaults()
}

func (q *composerQueuePreferences) resetQueueDefaults() {
	q.QueueEnabled = true
	q.FollowUpMode = "queue"
	q.QueuePriorityKey = "agent-first"
	q.AutoMergeCallbacks = true
	q.ShowBatchCards = true
}

func (q *composerQueuePreferences) queueModifiedCount() int {
	n := 0
	if !q.QueueEnabled {
		n++
	}
	if q.FollowUpMode != "queue" {
		n++
	}
	if q.QueuePriorityKey != "agent-first" {
		n++
	}
	if !q.AutoMergeCallbacks {
		n++
	}
	if !q.ShowBatchCards {
		n++
	}
	return n
}

func (q *composerQueuePreferences) isQueueDefault() bool {
	return q.queueModifiedCount() == 0
}

func (q *composerQueuePreferences) sendMode() composer.SendMode {
	if q.FollowUpMode == "steer" {
		return composer.SendModeSteer
	}
	return composer.SendModeQueue
}

func (q *composerQueuePreferences) queuePriority() composer.QueuePriority {
	switch q.QueuePriorityKey {
	case "fifo":
		return composer.QueuePriorityFIFO
	case "user-first":
		return composer.QueuePriorityUserFirst
	default:
		return composer.QueuePriorityAgentFirst
	}
}

type composerInputPreferences struct {
	// Card 1: Input & submission preferences
	DefaultShortcutKey   string
	ShortcutKey          string // "mod-enter" or "enter"
	CollapseOnSubmit     bool
	EscapeStop           string // "double", "single", or "off"
	UsageBorderMode      string // "monochrome", "semantic", or "off"
	PlanCardTint         bool
	ShortcutsPopoverOpen bool

	// Card 2: Multi-slot draft box preferences
	DraftBoxEnabled  bool
	DraftBoxSlotsKey string // "2", "3", "4", "6"
	DraftBoxPreview  bool
	DraftPrevChord   shortcut.Chord
	DraftNextChord   shortcut.Chord
	DraftPrevRec     shortcut.RecorderState
	DraftNextRec     shortcut.RecorderState

	// Card 3: Command palette & completion preferences
	ShortRefs               bool
	ShowDockRefs            bool
	DockCollapsed           bool
	TagTint                 theme.Tint
	TagTintEdit             settings.SliderEdit
	MentionOrder            string // "file" or "folder"
	EntityOrder             string // "model" or "session"
	PrioritizeRecent        bool
	FolderDrillDown         bool
	IncludeHidden           bool
	IncludeSiblingWorkspace bool
	RecentSeq               int
	RecentRanks             map[string]int
	LastPicked              string
	Seeded                  bool

	// Card 4: Attachments & long paste preferences
	LongPasteMode string // "collapse" or "direct"
	InlineAnchors bool

	// Card 6: Orchestration queue & batch preferences
	composerQueuePreferences

	cachedItemsKey   composerItemsCacheKey
	cachedItemsValid bool
	cachedItems      []composer.CompletionItem
}

type composerItemsCacheKey struct {
	locale         string
	baseLen        int
	includeHidden  bool
	includeSibling bool
	prioritizeRec  bool
	recentSeq      int
}

func composerSettingsCopy(language, key string) string {
	return galleryText(language, "composerSettings"+key)
}

func (d *composerInputPreferences) seed() {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.resetDefaults()
}

func (d *composerInputPreferences) resetDefaults() {
	d.resetInputDefaults()
	d.resetDraftBoxDefaults()
	d.resetCompletionDefaults()
	d.resetAttachmentsDefaults()
	d.resetQueueDefaults()
	d.QueueSeeded = true
}

func (d *composerInputPreferences) resetInputDefaults() {
	d.ShortcutKey = d.defaultShortcutKey()
	d.CollapseOnSubmit = true
	d.EscapeStop = "double"
	d.UsageBorderMode = "monochrome"
	d.PlanCardTint = false
}

func (d *composerInputPreferences) resetDraftBoxDefaults() {
	d.DraftBoxEnabled = true
	d.DraftBoxSlotsKey = "2"
	d.DraftBoxPreview = true
	d.DraftPrevChord = composer.DefaultDraftPrevShortcut()
	d.DraftNextChord = composer.DefaultDraftNextShortcut()
	d.DraftPrevRec.Cancel()
	d.DraftNextRec.Cancel()
}

func (d *composerInputPreferences) resetAttachmentsDefaults() {
	d.LongPasteMode = "collapse"
	d.InlineAnchors = true
}

func (d *composerInputPreferences) resetCompletionDefaults() {
	d.ShortRefs = true
	d.ShowDockRefs = false
	d.DockCollapsed = false
	d.TagTint = theme.Tint{}
	d.MentionOrder = "file"
	d.EntityOrder = "model"
	d.PrioritizeRecent = true
	d.FolderDrillDown = true
	d.IncludeHidden = false
	d.IncludeSiblingWorkspace = true
	d.RecentSeq = 0
	d.RecentRanks = nil
	d.LastPicked = ""
}

func (d *composerInputPreferences) inputModifiedCount(showOrchestration bool) int {
	n := 0
	if d.ShortcutKey != d.defaultShortcutKey() {
		n++
	}
	if !d.CollapseOnSubmit {
		n++
	}
	if showOrchestration && d.EscapeStop != "double" {
		n++
	}
	if d.UsageBorderMode != "" && d.UsageBorderMode != "monochrome" {
		n++
	}
	if d.PlanCardTint {
		n++
	}
	return n
}

func (d *composerInputPreferences) draftBoxModifiedCount() int {
	n := 0
	if !d.DraftBoxEnabled {
		n++
	}
	if d.DraftBoxSlotsKey != "2" {
		n++
	}
	if !d.DraftBoxPreview {
		n++
	}
	if !d.DraftPrevChord.Equal(composer.DefaultDraftPrevShortcut()) {
		n++
	}
	if !d.DraftNextChord.Equal(composer.DefaultDraftNextShortcut()) {
		n++
	}
	return n
}

func (d *composerInputPreferences) attachmentsModifiedCount() int {
	n := 0
	if d.LongPasteMode != "collapse" {
		n++
	}
	if !d.InlineAnchors {
		n++
	}
	return n
}

func (d *composerInputPreferences) draftSlots() int {
	if n, err := strconv.Atoi(d.DraftBoxSlotsKey); err == nil && n >= 2 {
		return n
	}
	return 2
}

func (d *composerInputPreferences) reservedComposerBindings(locale string) []shortcut.Binding {
	sendLabel := composerSettingsCopy(locale, "SendTitle")
	out := []shortcut.Binding{
		{ID: "composer-reserved-enter", Label: sendLabel, Scope: "composer", Chord: shortcut.NewChord(0, ui.KeyEnter)},
		{ID: "composer-reserved-shift-enter", Label: sendLabel, Scope: "composer", Chord: shortcut.NewChord(ui.Shift, ui.KeyEnter)},
		{ID: "composer-reserved-ctrl-enter", Label: sendLabel, Scope: "composer", Chord: shortcut.NewChord(ui.Ctrl, ui.KeyEnter)},
		{ID: "composer-reserved-cmd-enter", Label: sendLabel, Scope: "composer", Chord: shortcut.NewChord(ui.Super, ui.KeyEnter)},
		{ID: "composer-reserved-plan", Label: "Plan", Scope: "composer", Chord: shortcut.NewChord(ui.Shift, ui.KeyTab)},
		{ID: "composer-reserved-esc", Label: "Escape", Scope: "composer", Chord: shortcut.NewChord(0, ui.KeyEscape)},
	}
	if d.QueueEnabled && d.submitShortcut() == composer.SubmitModEnter {
		out = append(out, shortcut.Binding{
			ID: "composer-reserved-alt-enter", Label: composerSettingsCopy(locale, "FollowUpTitle"),
			Scope: "composer", Chord: shortcut.NewChord(ui.Alt, ui.KeyEnter),
		})
	}
	return out
}

func (d *composerInputPreferences) isReservedComposerChord(chord shortcut.Chord) bool {
	if chord.IsZero() {
		return false
	}
	for _, b := range d.reservedComposerBindings("en") {
		if chord.Equal(b.Chord) {
			return true
		}
	}
	return false
}

func (d *composerInputPreferences) reconcileDraftShortcuts() {
	if d.isReservedComposerChord(d.DraftPrevChord) {
		d.DraftPrevChord = composer.DefaultDraftPrevShortcut()
		d.DraftPrevRec.Cancel()
	}
	if d.isReservedComposerChord(d.DraftNextChord) {
		d.DraftNextChord = composer.DefaultDraftNextShortcut()
		d.DraftNextRec.Cancel()
	}
}

func (d *composerInputPreferences) draftBoxOptions() composer.DraftBoxOptions {
	d.reconcileDraftShortcuts()
	return composer.DraftBoxOptions{
		Disabled:     !d.DraftBoxEnabled,
		Slots:        d.draftSlots(),
		PrevShortcut: d.DraftPrevChord,
		NextShortcut: d.DraftNextChord,
		HidePreview:  !d.DraftBoxPreview,
	}
}

func (d *composerInputPreferences) completionModifiedCount() int {
	n := 0
	if !d.ShortRefs {
		n++
	}
	if d.ShowDockRefs {
		n++
	}
	if d.DockCollapsed {
		n++
	}
	if d.TagTint.IsSet() {
		n++
	}
	if d.MentionOrder != "file" {
		n++
	}
	if d.EntityOrder != "model" {
		n++
	}
	if !d.PrioritizeRecent {
		n++
	}
	if !d.FolderDrillDown {
		n++
	}
	if d.IncludeHidden {
		n++
	}
	if !d.IncludeSiblingWorkspace {
		n++
	}
	if len(d.RecentRanks) > 0 {
		n++
	}
	return n
}

func (d *composerInputPreferences) isInputDefault(showOrchestration bool) bool {
	return d.inputModifiedCount(showOrchestration) == 0
}

func (d *composerInputPreferences) isDraftBoxDefault() bool {
	return d.draftBoxModifiedCount() == 0
}

func (d *composerInputPreferences) isAttachmentsDefault() bool {
	return d.attachmentsModifiedCount() == 0
}

func (d *composerInputPreferences) isCompletionDefault() bool {
	return d.completionModifiedCount() == 0
}

func (d *composerInputPreferences) isDefault() bool {
	return d.isInputDefault(true) && d.isDraftBoxDefault() && d.isCompletionDefault() && d.isAttachmentsDefault() && d.isQueueDefault()
}

func (d *composerInputPreferences) defaultShortcutKey() string {
	if d.DefaultShortcutKey != "" {
		return d.DefaultShortcutKey
	}
	return "mod-enter"
}

func (d *composerInputPreferences) submitShortcut() composer.SubmitShortcut {
	if d.ShortcutKey == "enter" {
		return composer.SubmitEnter
	}
	return composer.SubmitModEnter
}

func (d *composerInputPreferences) escapeStop() composer.EscapeStopMode {
	switch d.EscapeStop {
	case "single":
		return composer.EscapeStopSingle
	case "off":
		return composer.EscapeStopOff
	default:
		return composer.EscapeStopDouble
	}
}

func (d *composerInputPreferences) disableLongPasteCollapse() bool {
	return d.LongPasteMode == "direct"
}

func (d *composerInputPreferences) usageBorderOptions(remaining float64, known bool) composer.UsageBorderOptions {
	return usageBorderOptionsForMode(d.UsageBorderMode, remaining, known)
}

func (d *composerInputPreferences) planTintOption() theme.Tint {
	return planTintOptionForEnabled(d.PlanCardTint)
}

func planTintOptionForEnabled(enabled bool) theme.Tint {
	if enabled {
		return theme.TintPercent(100)
	}
	return theme.Tint{}
}

func usageBorderOptionsForMode(mode string, remaining float64, known bool) composer.UsageBorderOptions {
	switch mode {
	case "off":
		return composer.UsageBorderOptions{}
	case "semantic":
		return composer.UsageBorderOptions{
			Enabled:   true,
			Remaining: remaining,
			Unknown:   !known,
			Style:     composer.UsageBorderSemantic,
		}
	default:
		return composer.UsageBorderOptions{
			Enabled:   true,
			Remaining: remaining,
			Unknown:   !known,
			Style:     composer.UsageBorderMonochrome,
		}
	}
}

func (d *composerInputPreferences) categories(locale string) []composer.CompletionCategory {
	mentionCats := []composer.CompletionCategory{
		{ID: "file", Trigger: composer.TriggerMention, Label: composerSettingsCopy(locale, "CatFiles"), Icon: icons.File()},
		{ID: "folder", Trigger: composer.TriggerMention, Label: composerSettingsCopy(locale, "CatFolders"), Icon: icons.FolderClosed()},
	}
	if d.MentionOrder == "folder" {
		mentionCats[0], mentionCats[1] = mentionCats[1], mentionCats[0]
	}

	entityCats := []composer.CompletionCategory{
		{ID: "model", Trigger: composer.TriggerEntity, Label: composerCompletionCopy(locale, "CatModels"), Icon: icons.Sparkles()},
		{ID: "session", Trigger: composer.TriggerEntity, Label: composerCompletionCopy(locale, "CatSessions"), Icon: icons.MessageSquare()},
	}
	if d.EntityOrder == "session" {
		entityCats[0], entityCats[1] = entityCats[1], entityCats[0]
	}

	out := make([]composer.CompletionCategory, 0, len(mentionCats)+len(entityCats))
	out = append(out, mentionCats...)
	out = append(out, entityCats...)
	return out
}

func (d *composerInputPreferences) items(locale string, base []composer.CompletionItem) []composer.CompletionItem {
	key := composerItemsCacheKey{
		locale:         locale,
		baseLen:        len(base),
		includeHidden:  d.IncludeHidden,
		includeSibling: d.IncludeSiblingWorkspace,
		prioritizeRec:  d.PrioritizeRecent,
		recentSeq:      d.RecentSeq,
	}
	if d.cachedItemsValid && d.cachedItemsKey == key {
		return d.cachedItems
	}
	items := make([]composer.CompletionItem, 0, len(base)+4)
	for _, item := range base {
		if item.Trigger == composer.TriggerMention && !d.IncludeSiblingWorkspace && strings.HasPrefix(item.ShortToken, "../") {
			continue
		}
		if d.PrioritizeRecent && d.RecentRanks != nil {
			if boost, ok := d.RecentRanks[item.ID]; ok {
				item.RecentRank = 1000 + boost
			}
		}
		items = append(items, item)
	}
	if d.IncludeHidden {
		hidden := []composer.CompletionItem{
			composerCompletionFolder(locale, ".github/"),
			composerCompletionFolder(locale, ".github/workflows/"),
			composerCompletionFile(".github/workflows/checks.yml"),
			composerCompletionFile(".gitignore"),
		}
		for _, item := range hidden {
			if d.PrioritizeRecent && d.RecentRanks != nil {
				if boost, ok := d.RecentRanks[item.ID]; ok {
					item.RecentRank = 1000 + boost
				}
			}
			items = append(items, item)
		}
	}
	d.cachedItemsKey = key
	d.cachedItemsValid = true
	d.cachedItems = items
	return items
}

func (d *composerInputPreferences) completionOptions(locale string, items []composer.CompletionItem) composer.CompletionOptions {
	return composer.CompletionOptions{
		Items:                  d.items(locale, items),
		Categories:             d.categories(locale),
		DisableFolderDrillDown: !d.FolderDrillDown,
		DisableShortRefs:       !d.ShortRefs,
		OnSelect: func(ref composer.Reference) {
			if ref.ID != "" {
				if d.RecentRanks == nil {
					d.RecentRanks = make(map[string]int)
				}
				d.RecentSeq++
				d.RecentRanks[ref.ID] = d.RecentSeq
				d.LastPicked = ref.Token
			}
		},
	}
}

func (d *composerInputPreferences) dockOptions() composer.DockOptions {
	return composer.DockOptions{
		ShowReferences:   d.ShowDockRefs,
		DefaultCollapsed: d.DockCollapsed,
	}
}

func (d *composerInputPreferences) tagTint() theme.Tint {
	return d.TagTintEdit.PreviewTint(d.TagTint)
}

func (d *composerInputPreferences) overviewSummaryLine(locale string) string {
	key := "Ctrl+Enter"
	if d.ShortcutKey == "enter" {
		key = "Enter"
	}
	follow := composerSettingsCopy(locale, "SummaryQueue")
	if d.FollowUpMode == "steer" {
		follow = composerSettingsCopy(locale, "SummarySteer")
	}
	anchors := composerSettingsCopy(locale, "SummaryAnchorsOff")
	if d.InlineAnchors {
		anchors = composerSettingsCopy(locale, "SummaryAnchorsOn")
	}
	return key + " · " + follow + " · " + anchors
}
