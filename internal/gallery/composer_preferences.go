package gallery

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type composerQueuePreferences struct {
	QueueEnabled       *ui.Signal[bool]
	FollowUpMode       *ui.Signal[string] // "queue" or "steer"
	QueuePriorityKey   *ui.Signal[string] // "agent-first", "fifo", or "user-first"
	AutoMergeCallbacks *ui.Signal[bool]
	ShowBatchCards     *ui.Signal[bool]
	QueueSeeded        bool
}

func (q *composerQueuePreferences) seedQueue() {
	if q.QueueSeeded {
		return
	}
	q.QueueSeeded = true
	q.QueueEnabled = ui.NewSignal(true)
	q.FollowUpMode = ui.NewSignal("queue")
	q.QueuePriorityKey = ui.NewSignal("agent-first")
	q.AutoMergeCallbacks = ui.NewSignal(true)
	q.ShowBatchCards = ui.NewSignal(true)
}

func (q *composerQueuePreferences) resetQueueDefaults() {
	q.QueueEnabled.Set(true)
	q.FollowUpMode.Set("queue")
	q.QueuePriorityKey.Set("agent-first")
	q.AutoMergeCallbacks.Set(true)
	q.ShowBatchCards.Set(true)
}

func (q *composerQueuePreferences) queueModifiedCount() int {
	n := 0
	if !q.QueueEnabled.Get() {
		n++
	}
	if q.FollowUpMode.Get() != "queue" {
		n++
	}
	if q.QueuePriorityKey.Get() != "agent-first" {
		n++
	}
	if !q.AutoMergeCallbacks.Get() {
		n++
	}
	if !q.ShowBatchCards.Get() {
		n++
	}
	return n
}

func (q *composerQueuePreferences) isQueueDefault() bool {
	return q.queueModifiedCount() == 0
}

func (q *composerQueuePreferences) sendMode() composer.SendMode {
	if q.FollowUpMode.Get() == "steer" {
		return composer.SendModeSteer
	}
	return composer.SendModeQueue
}

func (q *composerQueuePreferences) queuePriority() composer.QueuePriority {
	switch q.QueuePriorityKey.Get() {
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
	ShortcutKey          *ui.Signal[string] // "mod-enter" or "enter"
	CollapseOnSubmit     *ui.Signal[bool]
	EscapeStop           *ui.Signal[string] // "double", "single", or "off"
	UsageBorderMode      *ui.Signal[string] // "monochrome", "semantic", or "off"
	PlanCardTint         *ui.Signal[bool]
	ShortcutsPopoverOpen *ui.Signal[bool]

	// Card 2: Multi-slot draft box preferences
	DraftBoxEnabled  *ui.Signal[bool]
	DraftBoxSlotsKey *ui.Signal[string] // "2", "3", "4", "6"
	DraftBoxPreview  *ui.Signal[bool]
	DraftPrevChord   *ui.Signal[shortcut.Chord]
	DraftNextChord   *ui.Signal[shortcut.Chord]
	DraftPrevRec     shortcut.RecorderState
	DraftNextRec     shortcut.RecorderState

	// Card 3: Command palette & completion preferences
	ShortRefs               *ui.Signal[bool]
	ShowDockRefs            *ui.Signal[bool]
	DockCollapsed           *ui.Signal[bool]
	TagTint                 *ui.Signal[theme.Tint]
	TagTintEdit             settings.SliderEdit
	MentionOrder            *ui.Signal[string] // "file" or "folder"
	EntityOrder             *ui.Signal[string] // "model" or "session"
	PrioritizeRecent        *ui.Signal[bool]
	FolderDrillDown         *ui.Signal[bool]
	IncludeHidden           *ui.Signal[bool]
	IncludeSiblingWorkspace *ui.Signal[bool]
	recent                  *ui.Signal[int]
	RecentRanks             map[string]int
	LastPicked              string
	Seeded                  bool

	// Card 4: Attachments & long paste preferences
	LongPasteMode *ui.Signal[string] // "collapse" or "direct"
	InlineAnchors *ui.Signal[bool]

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
	d.ShortcutsPopoverOpen = ui.NewSignal(false)
	d.recent = ui.NewSignal(0)
	d.ShortcutKey = ui.NewSignal(d.defaultShortcutKey())
	d.CollapseOnSubmit = ui.NewSignal(true)
	d.EscapeStop = ui.NewSignal("double")
	d.UsageBorderMode = ui.NewSignal("monochrome")
	d.PlanCardTint = ui.NewSignal(false)
	d.DraftBoxEnabled = ui.NewSignal(true)
	d.DraftBoxSlotsKey = ui.NewSignal("2")
	d.DraftBoxPreview = ui.NewSignal(true)
	d.DraftPrevChord = ui.NewSignal(composer.DefaultDraftPrevShortcut())
	d.DraftNextChord = ui.NewSignal(composer.DefaultDraftNextShortcut())
	d.LongPasteMode = ui.NewSignal("collapse")
	d.InlineAnchors = ui.NewSignal(true)
	d.ShortRefs = ui.NewSignal(true)
	d.ShowDockRefs = ui.NewSignal(false)
	d.DockCollapsed = ui.NewSignal(false)
	d.TagTint = ui.NewSignal(theme.Tint{})
	d.MentionOrder = ui.NewSignal("file")
	d.EntityOrder = ui.NewSignal("model")
	d.PrioritizeRecent = ui.NewSignal(true)
	d.FolderDrillDown = ui.NewSignal(true)
	d.IncludeHidden = ui.NewSignal(false)
	d.IncludeSiblingWorkspace = ui.NewSignal(true)
	d.seedQueue()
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
	d.ShortcutKey.Set(d.defaultShortcutKey())
	d.CollapseOnSubmit.Set(true)
	d.EscapeStop.Set("double")
	d.UsageBorderMode.Set("monochrome")
	d.PlanCardTint.Set(false)
}

func (d *composerInputPreferences) resetDraftBoxDefaults() {
	d.DraftBoxEnabled.Set(true)
	d.DraftBoxSlotsKey.Set("2")
	d.DraftBoxPreview.Set(true)
	d.DraftPrevChord.Set(composer.DefaultDraftPrevShortcut())
	d.DraftNextChord.Set(composer.DefaultDraftNextShortcut())
	d.DraftPrevRec.Cancel()
	d.DraftNextRec.Cancel()
}

func (d *composerInputPreferences) resetAttachmentsDefaults() {
	d.LongPasteMode.Set("collapse")
	d.InlineAnchors.Set(true)
}

func (d *composerInputPreferences) resetCompletionDefaults() {
	d.ShortRefs.Set(true)
	d.ShowDockRefs.Set(false)
	d.DockCollapsed.Set(false)
	d.TagTint.Set(theme.Tint{})
	d.MentionOrder.Set("file")
	d.EntityOrder.Set("model")
	d.PrioritizeRecent.Set(true)
	d.FolderDrillDown.Set(true)
	d.IncludeHidden.Set(false)
	d.IncludeSiblingWorkspace.Set(true)
	d.RecentRanks = nil
	d.LastPicked = ""
	d.recent.Set(0)
}

func (d *composerInputPreferences) inputModifiedCount(showOrchestration bool) int {
	n := 0
	if d.ShortcutKey.Get() != d.defaultShortcutKey() {
		n++
	}
	if !d.CollapseOnSubmit.Get() {
		n++
	}
	if showOrchestration && d.EscapeStop.Get() != "double" {
		n++
	}
	if d.UsageBorderMode.Get() != "" && d.UsageBorderMode.Get() != "monochrome" {
		n++
	}
	if d.PlanCardTint.Get() {
		n++
	}
	return n
}

func (d *composerInputPreferences) draftBoxModifiedCount() int {
	n := 0
	if !d.DraftBoxEnabled.Get() {
		n++
	}
	if d.DraftBoxSlotsKey.Get() != "2" {
		n++
	}
	if !d.DraftBoxPreview.Get() {
		n++
	}
	if !d.DraftPrevChord.Get().Equal(composer.DefaultDraftPrevShortcut()) {
		n++
	}
	if !d.DraftNextChord.Get().Equal(composer.DefaultDraftNextShortcut()) {
		n++
	}
	return n
}

func (d *composerInputPreferences) attachmentsModifiedCount() int {
	n := 0
	if d.LongPasteMode.Get() != "collapse" {
		n++
	}
	if !d.InlineAnchors.Get() {
		n++
	}
	return n
}

func (d *composerInputPreferences) draftSlots() int {
	if n, err := strconv.Atoi(d.DraftBoxSlotsKey.Get()); err == nil && n >= 2 {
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
	if d.QueueEnabled.Get() && d.submitShortcut() == composer.SubmitModEnter {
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
	if d.isReservedComposerChord(d.DraftPrevChord.Get()) {
		d.DraftPrevChord.Set(composer.DefaultDraftPrevShortcut())
		d.DraftPrevRec.Cancel()
	}
	if d.isReservedComposerChord(d.DraftNextChord.Get()) {
		d.DraftNextChord.Set(composer.DefaultDraftNextShortcut())
		d.DraftNextRec.Cancel()
	}
}

func (d *composerInputPreferences) draftBoxOptions() composer.DraftBoxOptions {
	slots := d.draftSlots()
	if !d.DraftBoxEnabled.Get() {
		slots = 1
	}
	return composer.DraftBoxOptions{
		Slots:        slots,
		PrevShortcut: d.DraftPrevChord.Get(),
		NextShortcut: d.DraftNextChord.Get(),
		HidePreview:  !d.DraftBoxPreview.Get(),
	}
}

func (d *composerInputPreferences) completionModifiedCount() int {
	n := 0
	if !d.ShortRefs.Get() {
		n++
	}
	if d.ShowDockRefs.Get() {
		n++
	}
	if d.DockCollapsed.Get() {
		n++
	}
	if d.TagTint.Get().IsSet() {
		n++
	}
	if d.MentionOrder.Get() != "file" {
		n++
	}
	if d.EntityOrder.Get() != "model" {
		n++
	}
	if !d.PrioritizeRecent.Get() {
		n++
	}
	if !d.FolderDrillDown.Get() {
		n++
	}
	if d.IncludeHidden.Get() {
		n++
	}
	if !d.IncludeSiblingWorkspace.Get() {
		n++
	}
	if d.recent.Get() > 0 {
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
	if d.ShortcutKey.Get() == "enter" {
		return composer.SubmitEnter
	}
	return composer.SubmitModEnter
}

func (d *composerInputPreferences) escapeStop() composer.EscapeStopMode {
	switch d.EscapeStop.Get() {
	case "single":
		return composer.EscapeStopSingle
	case "off":
		return composer.EscapeStopOff
	default:
		return composer.EscapeStopDouble
	}
}

func (d *composerInputPreferences) disableLongPasteCollapse() bool {
	return d.LongPasteMode.Get() == "direct"
}

func (d *composerInputPreferences) usageBorderOptions(remaining float64, known bool) composer.UsageBorderOptions {
	return usageBorderOptionsForMode(d.UsageBorderMode.Get(), remaining, known)
}

func (d *composerInputPreferences) planTintOption() theme.Tint {
	return planTintOptionForEnabled(d.PlanCardTint.Get())
}

func planTintOptionForEnabled(enabled bool) theme.Tint {
	if enabled {
		return theme.TintPercent(100)
	}
	return theme.Tint{}
}

func usageBorderOptionsLive(mode string, readRemaining func() float64, readUnknown prop.Bool) composer.UsageBorderOptions {
	switch mode {
	case "off":
		return composer.UsageBorderOptions{}
	case "semantic":
		return composer.UsageBorderOptions{
			Enabled:   true,
			Remaining: readRemaining,
			Unknown:   readUnknown,
			Style:     composer.UsageBorderSemantic,
		}
	default:
		return composer.UsageBorderOptions{
			Enabled:   true,
			Remaining: readRemaining,
			Unknown:   readUnknown,
			Style:     composer.UsageBorderMonochrome,
		}
	}
}

func usageBorderOptionsForMode(mode string, remaining float64, known bool) composer.UsageBorderOptions {
	return usageBorderOptionsLive(mode, func() float64 { return remaining }, prop.Flag(!known))
}

func (d *composerInputPreferences) categories(locale string) []composer.CompletionCategory {
	mentionCats := []composer.CompletionCategory{
		{ID: "file", Trigger: composer.TriggerMention, Label: composerSettingsCopy(locale, "CatFiles"), Icon: icons.File()},
		{ID: "folder", Trigger: composer.TriggerMention, Label: composerSettingsCopy(locale, "CatFolders"), Icon: icons.FolderClosed()},
	}
	if d.MentionOrder.Get() == "folder" {
		mentionCats[0], mentionCats[1] = mentionCats[1], mentionCats[0]
	}

	entityCats := []composer.CompletionCategory{
		{ID: "model", Trigger: composer.TriggerEntity, Label: composerCompletionCopy(locale, "CatModels"), Icon: icons.Sparkles()},
		{ID: "session", Trigger: composer.TriggerEntity, Label: composerCompletionCopy(locale, "CatSessions"), Icon: icons.MessageSquare()},
	}
	if d.EntityOrder.Get() == "session" {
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
		includeHidden:  d.IncludeHidden.Get(),
		includeSibling: d.IncludeSiblingWorkspace.Get(),
		prioritizeRec:  d.PrioritizeRecent.Get(),
		recentSeq:      d.recent.Get(),
	}
	if d.cachedItemsValid && d.cachedItemsKey == key {
		return d.cachedItems
	}
	items := make([]composer.CompletionItem, 0, len(base)+4)
	for _, item := range base {
		if item.Trigger == composer.TriggerMention && !d.IncludeSiblingWorkspace.Get() && strings.HasPrefix(item.ShortToken, "../") {
			continue
		}
		if d.PrioritizeRecent.Get() && d.RecentRanks != nil {
			if boost, ok := d.RecentRanks[item.ID]; ok {
				item.RecentRank = 1000 + boost
			}
		}
		items = append(items, item)
	}
	if d.IncludeHidden.Get() {
		hidden := []composer.CompletionItem{
			composerCompletionFolder(locale, ".github/"),
			composerCompletionFolder(locale, ".github/workflows/"),
			composerCompletionFile(".github/workflows/checks.yml"),
			composerCompletionFile(".gitignore"),
		}
		for _, item := range hidden {
			if d.PrioritizeRecent.Get() && d.RecentRanks != nil {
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

func (d *composerInputPreferences) completionOptions(locale string, items []composer.CompletionItem, disableFolderDrillDown bool) composer.CompletionOptions {
	return composer.CompletionOptions{
		Items:                  func() []composer.CompletionItem { return d.items(locale, items) },
		Categories:             func() []composer.CompletionCategory { return d.categories(locale) },
		DisableFolderDrillDown: disableFolderDrillDown,
		DisableShortRefs:       func() bool { return !d.ShortRefs.Get() },
		OnSelect: func(ref composer.Reference) {
			if ref.ID != "" {
				if d.RecentRanks == nil {
					d.RecentRanks = make(map[string]int)
				}
				defer d.recent.Set(d.recent.Peek() + 1)
				d.RecentRanks[ref.ID] = d.recent.Peek() + 1
				d.LastPicked = ref.Token
			}
		},
	}
}

func (d *composerInputPreferences) tagTint() theme.Tint {
	return d.TagTintEdit.PreviewTint(d.TagTint.Get())
}

func (d *composerInputPreferences) overviewSummaryLine(locale string) string {
	key := "Ctrl+Enter"
	if d.ShortcutKey.Get() == "enter" {
		key = "Enter"
	}
	follow := composerSettingsCopy(locale, "SummaryQueue")
	if d.FollowUpMode.Get() == "steer" {
		follow = composerSettingsCopy(locale, "SummarySteer")
	}
	anchors := composerSettingsCopy(locale, "SummaryAnchorsOff")
	if d.InlineAnchors.Get() {
		anchors = composerSettingsCopy(locale, "SummaryAnchorsOn")
	}
	return key + " · " + follow + " · " + anchors
}

// Keep reserved bindings valid even while the settings dialog is closed.
func (d *composerInputPreferences) bindDraftShortcuts() {
	ui.Watch(func() bool { return d.QueueEnabled.Get() && d.submitShortcut() == composer.SubmitModEnter }, func(_, _ bool) { d.reconcileDraftShortcuts() })
}

func (q *composerQueuePreferences) bindSendMode(state *composer.State, fallback bool) {
	readers.WatchInt(func() int {
		if fallback && !q.QueueEnabled.Get() {
			return int(composer.SendModeQueue)
		}
		return int(q.sendMode())
	}, func(raw, _ int) {
		mode := composer.SendMode(raw)
		if state.SendMode != mode {
			state.SendMode = mode
			state.Refresh()
		}
	})
}

func (d *composerInputPreferences) close() {
	d.DraftPrevRec.Close()
	d.DraftNextRec.Close()
}
