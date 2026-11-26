package gallery

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

const (
	composerSettingsID    = "composer-settings"
	composerExpandedWidth = float32(960)
)

func composerStageMaxWidth(widthKey string) float32 {
	if widthKey == "expanded" {
		return composerExpandedWidth
	}
	return composerAttachmentsWidth
}

func composerWidthOptions(locale string) []segmented.SegmentOption {
	return []segmented.SegmentOption{
		{ID: "regular", Label: composerSettingsCopy(locale, "PreviewWidthRegular")},
		{ID: "expanded", Label: composerSettingsCopy(locale, "PreviewWidthExpanded")},
	}
}

type composerSettingsDemo struct {
	Composer composer.State
	Files    *dropzone.State
	Viewer   imageviewer.State
	composerInputPreferences
	tray          composerTopTray
	StageWidthKey string // "regular" or "expanded"
	StreamingKey  string // "idle" or "streaming"
	QueuePaused   bool
	CaptureCount  int
	LastAction    string
	LastEvent     composer.SubmitEvent
	editorHandle  ui.Handle
	DemoSeeded    bool
}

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

func renderSettingsRowIcon(c *ui.Context, icon *ui.SVG) func() {
	if icon == nil {
		return nil
	}
	return func() {
		ui.Icon(c, icon).Size(theme.IconLarge, theme.IconLarge).TextColor(c.Theme().TextMuted).AccessHidden(true)
	}
}

func renderShortcutGuidePopover(c *ui.Context, d *composerInputPreferences, rows []composer.ShortcutRow) {
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())

	c.Key("shortcuts-info-trigger")
	btn := button.Button(c, composerSettingsCopy(locale, "ShortcutsButton"), button.Options{
		Icon:  icons.Info(),
		Style: button.Style{Variant: button.Quiet, Size: button.Small},
	}).FontSize(theme.FontCaption).HasPopup(ui.PopupDialog).Expanded(d.ShortcutsPopoverOpen).OnClick(func() {
		d.ShortcutsPopoverOpen = !d.ShortcutsPopoverOpen
	})

	c.Key("shortcuts-info-popover")
	surface.Popover(c, btn, &d.ShortcutsPopoverOpen, func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
			ui.Text(c, composerSettingsCopy(locale, "ShortcutsHeading")).
				FontSize(theme.FontCaption).FontWeight(600).TextColor(tok.Text.Primary)
			ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
				for i, row := range rows {
					c.Key(fmt.Sprintf("shortcut-row-%d", i))
					ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(12).Children(func() {
						ui.Text(c, row.Action).FontSize(theme.FontCaption).TextColor(tok.Text.Secondary).Grow(1).MinWidth(0)
						ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(3).Children(func() {
							parts := strings.Split(row.Keys, "+")
							for j, part := range parts {
								if j > 0 {
									ui.Text(c, "+").FontSize(10).TextColor(tok.Text.Tertiary).AccessHidden(true)
								}
								c.Key(fmt.Sprintf("cap-%d", j))
								shortcut.Kbd(c, strings.TrimSpace(part), shortcut.KbdOptions{Size: shortcut.CapSmall})
							}
						})
					})
				}
			})
		})
	}).Role(ui.RoleDialog).Label(composerSettingsCopy(locale, "ShortcutsButton"))
}

// Card 1: Shared Input & Submission interaction settings section (aligned with Composer-01).
// Reused in Composer-07 (unified settings dialog) and Composer-08 (settings overview page).
func renderComposerInputSettingsSection(c *ui.Context, d *composerInputPreferences, showOrchestration bool) {
	d.seed()
	locale := c.Locale()
	guide := composer.ShortcutGuide(c, d.submitShortcut(), d.sendMode(), showOrchestration && d.QueueEnabled, d.escapeStop())
	guide = append(guide, composer.DraftBoxShortcutRows(c, d.draftBoxOptions())...)

	c.Key("composer-input-settings-card")
	settings.Section(c, settings.SectionOptions{
		Title:         composerSettingsCopy(locale, "SectionInputTitle"),
		Description:   composerSettingsCopy(locale, "SectionInputDesc"),
		ModifiedCount: d.inputModifiedCount(showOrchestration),
		ResetLabel:    composerSettingsCopy(locale, "Reset"),
		OnReset:       d.resetInputDefaults,
		Actions: func() {
			renderShortcutGuidePopover(c, d, guide)
		},
	}, func(s *settings.Scope) {
		s.Row(c.Key("submit-shortcut"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "SendTitle"),
			Description: composerSettingsCopy(locale, "SendDesc"),
			Leading:     renderSettingsRowIcon(c, icons.CornerDownLeft()),
			Modified:    d.ShortcutKey != d.defaultShortcutKey(),
			OnReset:     func() { d.ShortcutKey = d.defaultShortcutKey() },
		}, func() {
			ui.Box(c).Width(216).MaxWidthPercent(100).Children(func() {
				c.Key("submit-shortcut-seg")
				segmented.Segmented(c, &d.ShortcutKey, []segmented.SegmentOption{
					{ID: "enter", Label: "Enter"},
					{ID: "mod-enter", Label: "Ctrl+Enter"},
				}, segmented.Options{
					Label: composerSettingsCopy(locale, "SendTitle"),
					Size:  button.Small,
					Block: true,
				})
			})
		})

		s.Row(c.Key("collapse-on-submit"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "CollapseTitle"),
			Description: composerSettingsCopy(locale, "CollapseDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Minimize2()),
			Modified:    !d.CollapseOnSubmit,
			OnReset:     func() { d.CollapseOnSubmit = true },
		}, func() {
			c.Key("collapse-on-submit-switch")
			toggle.Switch(c, &d.CollapseOnSubmit, toggle.SwitchOptions{
				Label: composerSettingsCopy(locale, "CollapseTitle"),
			})
		})

		if showOrchestration {
			s.Row(c.Key("escape-stop-mode"), settings.RowOptions{
				Title:       composerSettingsCopy(locale, "EscapeStopTitle"),
				Description: composerSettingsCopy(locale, "EscapeStopDesc"),
				Leading:     renderSettingsRowIcon(c, icons.CircleStop()),
				Modified:    d.EscapeStop != "double",
				OnReset:     func() { d.EscapeStop = "double" },
			}, func() {
				ui.Box(c).Width(256).MaxWidthPercent(100).Children(func() {
					c.Key("escape-stop-seg")
					segmented.Segmented(c, &d.EscapeStop, []segmented.SegmentOption{
						{ID: "double", Label: composerSettingsCopy(locale, "EscapeStopDouble")},
						{ID: "single", Label: composerSettingsCopy(locale, "EscapeStopSingle")},
						{ID: "off", Label: composerSettingsCopy(locale, "EscapeStopOff")},
					}, segmented.Options{
						Label: composerSettingsCopy(locale, "EscapeStopTitle"),
						Size:  button.Small,
						Block: true,
					})
				})
			})
		}
	})
}

// Card 2: Multi-slot draft box settings section (aligned with Composer-01).
// Reused in Composer-07 (unified settings dialog) and Composer-08 (settings overview page).
func renderComposerDraftBoxSettingsSection(c *ui.Context, d *composerInputPreferences) {
	d.seed()
	locale := c.Locale()

	c.Key("composer-draftbox-settings-card")
	settings.Section(c, settings.SectionOptions{
		Title:         composerSettingsCopy(locale, "SectionDraftBoxTitle"),
		Description:   composerSettingsCopy(locale, "SectionDraftBoxDesc"),
		ModifiedCount: d.draftBoxModifiedCount(),
		ResetLabel:    composerSettingsCopy(locale, "Reset"),
		OnReset:       d.resetDraftBoxDefaults,
	}, func(s *settings.Scope) {
		s.Row(c.Key("draft-box-enabled"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "DraftBoxTitle"),
			Description: composerSettingsCopy(locale, "DraftBoxDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Layers()),
			Modified:    !d.DraftBoxEnabled,
			OnReset:     func() { d.DraftBoxEnabled = true },
		}, func() {
			c.Key("draft-box-switch")
			toggle.Switch(c, &d.DraftBoxEnabled, toggle.SwitchOptions{
				Label: composerSettingsCopy(locale, "DraftBoxTitle"),
			})
		})

		s.Row(c.Key("draft-box-slots"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "DraftSlotsTitle"),
			Description: composerSettingsCopy(locale, "DraftSlotsDesc"),
			Leading:     renderSettingsRowIcon(c, icons.SquareStack()),
			Modified:    d.DraftBoxSlotsKey != "2",
			OnReset:     func() { d.DraftBoxSlotsKey = "2" },
		}, func() {
			ui.Box(c).Width(216).MaxWidthPercent(100).Children(func() {
				c.Key("draft-box-slots-seg")
				segmented.Segmented(c, &d.DraftBoxSlotsKey, []segmented.SegmentOption{
					{ID: "2", Label: "2"},
					{ID: "3", Label: "3"},
					{ID: "4", Label: "4"},
					{ID: "6", Label: "6"},
				}, segmented.Options{
					Label:    composerSettingsCopy(locale, "DraftSlotsTitle"),
					Size:     button.Small,
					Block:    true,
					Disabled: !d.DraftBoxEnabled,
				})
			})
		})

		s.Row(c.Key("draft-box-preview"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "DraftPreviewTitle"),
			Description: composerSettingsCopy(locale, "DraftPreviewDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Eye()),
			Modified:    !d.DraftBoxPreview,
			OnReset:     func() { d.DraftBoxPreview = true },
		}, func() {
			c.Key("draft-box-preview-switch")
			toggle.Switch(c, &d.DraftBoxPreview, toggle.SwitchOptions{
				Label:    composerSettingsCopy(locale, "DraftPreviewTitle"),
				Disabled: !d.DraftBoxEnabled,
			})
		})

		d.reconcileDraftShortcuts()
		draftBindings := append(d.reservedComposerBindings(locale),
			shortcut.Binding{ID: "draft-prev", Label: composerSettingsCopy(locale, "DraftPrevTitle"), Scope: "composer", Chord: d.DraftPrevChord},
			shortcut.Binding{ID: "draft-next", Label: composerSettingsCopy(locale, "DraftNextTitle"), Scope: "composer", Chord: d.DraftNextChord},
		)

		s.Row(c.Key("draft-prev-shortcut"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "DraftPrevTitle"),
			Description: composerSettingsCopy(locale, "DraftPrevDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Keyboard()),
			Modified:    !d.DraftPrevChord.Equal(composer.DefaultDraftPrevShortcut()),
			OnReset:     func() { d.DraftPrevChord = composer.DefaultDraftPrevShortcut(); d.DraftPrevRec.Cancel() },
		}, func() {
			c.Key("draft-prev-rec")
			shortcut.Recorder(c, &d.DraftPrevChord, &d.DraftPrevRec, shortcut.RecorderOptions{
				BindingID:       "draft-prev",
				Scope:           "composer",
				Label:           composerSettingsCopy(locale, "DraftPrevTitle"),
				Size:            button.Small,
				Compact:         true,
				AutoHideActions: true,
				HasReset:        true,
				ResetValue:      composer.DefaultDraftPrevShortcut(),
				Disabled:        !d.DraftBoxEnabled,
				Bindings:        draftBindings,
				OnChange: func(detail shortcut.ChangeDetail) {
					if d.isReservedComposerChord(detail.Current) {
						d.DraftPrevChord = detail.Previous
						if d.isReservedComposerChord(d.DraftPrevChord) {
							d.DraftPrevChord = composer.DefaultDraftPrevShortcut()
						}
					}
				},
			})
		})

		s.Row(c.Key("draft-next-shortcut"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "DraftNextTitle"),
			Description: composerSettingsCopy(locale, "DraftNextDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Keyboard()),
			Modified:    !d.DraftNextChord.Equal(composer.DefaultDraftNextShortcut()),
			OnReset:     func() { d.DraftNextChord = composer.DefaultDraftNextShortcut(); d.DraftNextRec.Cancel() },
		}, func() {
			c.Key("draft-next-rec")
			shortcut.Recorder(c, &d.DraftNextChord, &d.DraftNextRec, shortcut.RecorderOptions{
				BindingID:       "draft-next",
				Scope:           "composer",
				Label:           composerSettingsCopy(locale, "DraftNextTitle"),
				Size:            button.Small,
				Compact:         true,
				AutoHideActions: true,
				HasReset:        true,
				ResetValue:      composer.DefaultDraftNextShortcut(),
				Disabled:        !d.DraftBoxEnabled,
				Bindings:        draftBindings,
				OnChange: func(detail shortcut.ChangeDetail) {
					if d.isReservedComposerChord(detail.Current) {
						d.DraftNextChord = detail.Previous
						if d.isReservedComposerChord(d.DraftNextChord) {
							d.DraftNextChord = composer.DefaultDraftNextShortcut()
						}
					}
				},
			})
		})
	})
}

// Card 4: Attachments & long paste settings section (aligned with Composer-03).
// Reused in Composer-07 (unified settings dialog) and Composer-08 (settings overview page).
func renderComposerAttachmentsSettingsSection(c *ui.Context, d *composerInputPreferences) {
	d.seed()
	locale := c.Locale()

	c.Key("composer-attachments-settings-card")
	settings.Section(c, settings.SectionOptions{
		Title:         composerSettingsCopy(locale, "SectionAttachmentsTitle"),
		Description:   composerSettingsCopy(locale, "SectionAttachmentsDesc"),
		ModifiedCount: d.attachmentsModifiedCount(),
		ResetLabel:    composerSettingsCopy(locale, "Reset"),
		OnReset:       d.resetAttachmentsDefaults,
	}, func(s *settings.Scope) {
		s.Row(c.Key("long-paste-mode"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "LongPasteTitle"),
			Description: composerSettingsCopy(locale, "LongPasteDesc"),
			Leading:     renderSettingsRowIcon(c, icons.FileText()),
			Modified:    d.LongPasteMode != "collapse",
			OnReset:     func() { d.LongPasteMode = "collapse" },
		}, func() {
			ui.Box(c).Width(216).MaxWidthPercent(100).Children(func() {
				c.Key("long-paste-seg")
				segmented.Segmented(c, &d.LongPasteMode, []segmented.SegmentOption{
					{ID: "collapse", Label: composerSettingsCopy(locale, "LongPasteCollapse")},
					{ID: "direct", Label: composerSettingsCopy(locale, "LongPasteDirect")},
				}, segmented.Options{
					Label: composerSettingsCopy(locale, "LongPasteTitle"),
					Size:  button.Small,
					Block: true,
				})
			})
		})

		s.Row(c.Key("inline-anchors"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "AnchorsTitle"),
			Description: composerSettingsCopy(locale, "AnchorsDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Anchor()),
			Modified:    !d.InlineAnchors,
			OnReset:     func() { d.InlineAnchors = true },
		}, func() {
			c.Key("inline-anchors-switch")
			toggle.Switch(c, &d.InlineAnchors, toggle.SwitchOptions{
				Label: composerSettingsCopy(locale, "AnchorsTitle"),
			})
		})
	})
}

// Card 2: Shared Command Palette & Completion rules section.
// Reused in Composer-02 (in-place debugging), Composer-07 (unified settings dialog), and Composer-08 (settings overview page).
func renderComposerCompletionSettingsSection(c *ui.Context, d *composerInputPreferences) {
	d.seed()
	locale := c.Locale()

	c.Key("composer-completion-settings-card")
	settings.Section(c, settings.SectionOptions{
		Title:         composerSettingsCopy(locale, "SectionCompletionTitle"),
		Description:   composerSettingsCopy(locale, "SectionCompletionDesc"),
		ModifiedCount: d.completionModifiedCount(),
		ResetLabel:    composerSettingsCopy(locale, "Reset"),
		OnReset:       d.resetCompletionDefaults,
	}, func(s *settings.Scope) {
		s.Row(c.Key("mention-order"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "MentionOrderTitle"),
			Description: composerSettingsCopy(locale, "MentionOrderDesc"),
			Leading:     renderSettingsRowIcon(c, icons.FolderClosed()),
			Modified:    d.MentionOrder != "file",
			OnReset:     func() { d.MentionOrder = "file" },
		}, func() {
			ui.Box(c).Width(216).MaxWidthPercent(100).Children(func() {
				c.Key("mention-order-seg")
				segmented.Segmented(c, &d.MentionOrder, []segmented.SegmentOption{
					{ID: "file", Label: composerSettingsCopy(locale, "OrderFilesFirst")},
					{ID: "folder", Label: composerSettingsCopy(locale, "OrderFoldersFirst")},
				}, segmented.Options{
					Label: composerSettingsCopy(locale, "MentionOrderTitle"),
					Size:  button.Small,
					Block: true,
				})
			})
		})

		s.Row(c.Key("entity-order"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "EntityOrderTitle"),
			Description: composerSettingsCopy(locale, "EntityOrderDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Sparkles()),
			Modified:    d.EntityOrder != "model",
			OnReset:     func() { d.EntityOrder = "model" },
		}, func() {
			ui.Box(c).Width(216).MaxWidthPercent(100).Children(func() {
				c.Key("entity-order-seg")
				segmented.Segmented(c, &d.EntityOrder, []segmented.SegmentOption{
					{ID: "model", Label: composerSettingsCopy(locale, "OrderModelsFirst")},
					{ID: "session", Label: composerSettingsCopy(locale, "OrderSessionsFirst")},
				}, segmented.Options{
					Label: composerSettingsCopy(locale, "EntityOrderTitle"),
					Size:  button.Small,
					Block: true,
				})
			})
		})

		s.Row(c.Key("mru-toggle"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "MRUTitle"),
			Description: composerSettingsCopy(locale, "MRUDesc"),
			Leading:     renderSettingsRowIcon(c, icons.History()),
			Modified:    !d.PrioritizeRecent,
			OnReset:     func() { d.PrioritizeRecent = true },
		}, func() {
			c.Key("mru-switch")
			toggle.Switch(c, &d.PrioritizeRecent, toggle.SwitchOptions{
				Label: composerSettingsCopy(locale, "MRUTitle"),
			})
		})

		s.Row(c.Key("drill-down-toggle"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "DrillDownTitle"),
			Description: composerSettingsCopy(locale, "DrillDownDesc"),
			Leading:     renderSettingsRowIcon(c, icons.FolderOpen()),
			Modified:    !d.FolderDrillDown,
			OnReset:     func() { d.FolderDrillDown = true },
		}, func() {
			c.Key("drill-down-switch")
			toggle.Switch(c, &d.FolderDrillDown, toggle.SwitchOptions{
				Label: composerSettingsCopy(locale, "DrillDownTitle"),
			})
		})

		s.Row(c.Key("hidden-files-toggle"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "HiddenFilesTitle"),
			Description: composerSettingsCopy(locale, "HiddenFilesDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Eye()),
			Modified:    d.IncludeHidden,
			OnReset:     func() { d.IncludeHidden = false },
		}, func() {
			c.Key("hidden-files-switch")
			toggle.Switch(c, &d.IncludeHidden, toggle.SwitchOptions{
				Label: composerSettingsCopy(locale, "HiddenFilesTitle"),
			})
		})

		s.Row(c.Key("sibling-workspace-toggle"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "SiblingTitle"),
			Description: composerSettingsCopy(locale, "SiblingDesc"),
			Leading:     renderSettingsRowIcon(c, icons.GitBranch()),
			Modified:    !d.IncludeSiblingWorkspace,
			OnReset:     func() { d.IncludeSiblingWorkspace = true },
		}, func() {
			c.Key("sibling-workspace-switch")
			toggle.Switch(c, &d.IncludeSiblingWorkspace, toggle.SwitchOptions{
				Label: composerSettingsCopy(locale, "SiblingTitle"),
			})
		})
	})
}

// Card 5: Shared WorkingBar & Top Utility Rail settings section wrapper (aligned with Composer-05).
// Reused in Composer-07 (unified settings dialog) and Composer-08 (settings overview page).
func renderComposerWorkingSettingsSection(c *ui.Context, tray *composerTopTray) {
	locale := c.Locale()
	modCount := 0
	if !tray.isWorkingDefault() {
		modCount = 1
	}
	c.Key("composer-working-settings-card")
	settings.Section(c, settings.SectionOptions{
		Title:         composerSettingsCopy(locale, "SectionWorkingTitle"),
		Description:   composerSettingsCopy(locale, "SectionWorkingDesc"),
		ModifiedCount: modCount,
		ResetLabel:    composerSettingsCopy(locale, "Reset"),
		OnReset:       tray.resetWorkingDefaults,
	}, func(s *settings.Scope) {
		s.Block(c.Key("working-block"), settings.BlockOptions{}, func() {
			tray.WorkingSettings.render(c, tray)
		})
	})
}

// Card 6: Shared Orchestration Queue & Work Batch settings section (aligned with Composer-06).
// Reused in Composer-06 (in-place tuning), Composer-07 (unified settings dialog), and Composer-08 (settings overview page).
func renderComposerQueueSettingsSection(c *ui.Context, q *composerQueuePreferences, submitShortcut composer.SubmitShortcut) {
	q.seedQueue()
	locale := c.Locale()
	guide := composer.ShortcutGuide(c, submitShortcut, q.sendMode(), true, composer.EscapeStopDouble)
	overrideKeys := "Ctrl+Enter"
	if len(guide) > 2 {
		overrideKeys = guide[2].Keys
	}
	followUpDesc := galleryText(locale, "composerSettingsFollowUpDescQueue", map[string]any{"override": overrideKeys})
	if q.FollowUpMode == "steer" {
		followUpDesc = galleryText(locale, "composerSettingsFollowUpDescSteer", map[string]any{"override": overrideKeys})
	}

	c.Key("composer-queue-settings-card")
	settings.Section(c, settings.SectionOptions{
		Title:         composerSettingsCopy(locale, "SectionQueueTitle"),
		Description:   composerSettingsCopy(locale, "SectionQueueDesc"),
		ModifiedCount: q.queueModifiedCount(),
		ResetLabel:    composerSettingsCopy(locale, "Reset"),
		OnReset:       q.resetQueueDefaults,
	}, func(s *settings.Scope) {
		s.Row(c.Key("queue-enabled"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "QueueEnabledTitle"),
			Description: composerSettingsCopy(locale, "QueueEnabledDesc"),
			Leading:     renderSettingsRowIcon(c, icons.ListOrdered()),
			Modified:    !q.QueueEnabled,
			OnReset:     func() { q.QueueEnabled = true },
		}, func() {
			c.Key("queue-enabled-switch")
			toggle.Switch(c, &q.QueueEnabled, toggle.SwitchOptions{
				Label: composerSettingsCopy(locale, "QueueEnabledTitle"),
			})
		})

		s.Row(c.Key("follow-up-mode"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "FollowUpTitle"),
			Description: followUpDesc,
			Leading:     renderSettingsRowIcon(c, icons.Zap()),
			Modified:    q.FollowUpMode != "queue",
			OnReset:     func() { q.FollowUpMode = "queue" },
		}, func() {
			ui.Box(c).Width(216).MaxWidthPercent(100).Children(func() {
				c.Key("follow-up-seg")
				segmented.Segmented(c, &q.FollowUpMode, []segmented.SegmentOption{
					{ID: "queue", Label: composerSettingsCopy(locale, "FollowUpQueue")},
					{ID: "steer", Label: composerSettingsCopy(locale, "FollowUpSteer")},
				}, segmented.Options{
					Label:    composerSettingsCopy(locale, "FollowUpTitle"),
					Size:     button.Small,
					Block:    true,
					Disabled: !q.QueueEnabled,
				})
			})
		})

		s.Row(c.Key("queue-priority"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "QueuePriorityTitle"),
			Description: composerSettingsCopy(locale, "QueuePriorityDesc"),
			Leading:     renderSettingsRowIcon(c, icons.ListFilter()),
			Modified:    q.QueuePriorityKey != "agent-first",
			OnReset:     func() { q.QueuePriorityKey = "agent-first" },
		}, func() {
			ui.Box(c).Width(280).MaxWidthPercent(100).Children(func() {
				c.Key("queue-priority-seg")
				segmented.Segmented(c, &q.QueuePriorityKey, []segmented.SegmentOption{
					{ID: "agent-first", Label: composerSettingsCopy(locale, "QueuePriorityAgentFirst")},
					{ID: "fifo", Label: composerSettingsCopy(locale, "QueuePriorityFIFO")},
					{ID: "user-first", Label: composerSettingsCopy(locale, "QueuePriorityUserFirst")},
				}, segmented.Options{
					Label:    composerSettingsCopy(locale, "QueuePriorityTitle"),
					Size:     button.Small,
					Block:    true,
					Disabled: !q.QueueEnabled,
				})
			})
		})

		s.Row(c.Key("queue-auto-merge"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "QueueAutoMergeTitle"),
			Description: composerSettingsCopy(locale, "QueueAutoMergeDesc"),
			Leading:     renderSettingsRowIcon(c, icons.GitMerge()),
			Modified:    !q.AutoMergeCallbacks,
			OnReset:     func() { q.AutoMergeCallbacks = true },
		}, func() {
			c.Key("queue-auto-merge-switch")
			toggle.Switch(c, &q.AutoMergeCallbacks, toggle.SwitchOptions{
				Label:    composerSettingsCopy(locale, "QueueAutoMergeTitle"),
				Disabled: !q.QueueEnabled,
			})
		})

		s.Row(c.Key("queue-batch-cards"), settings.RowOptions{
			Title:       composerSettingsCopy(locale, "QueueBatchCardsTitle"),
			Description: composerSettingsCopy(locale, "QueueBatchCardsDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Boxes()),
			Modified:    !q.ShowBatchCards,
			OnReset:     func() { q.ShowBatchCards = true },
		}, func() {
			c.Key("queue-batch-cards-switch")
			toggle.Switch(c, &q.ShowBatchCards, toggle.SwitchOptions{
				Label:    composerSettingsCopy(locale, "QueueBatchCardsTitle"),
				Disabled: !q.QueueEnabled,
			})
		})
	})
}

// --- Composer-08: AI Composer Settings Overview ---

func (d *composerSettingsDemo) seedDemo(locale string) {
	if d.DemoSeeded {
		return
	}
	d.DemoSeeded = true
	d.DefaultShortcutKey = "enter"
	d.composerInputPreferences.seed()
	d.StageWidthKey = "regular"
	d.StreamingKey = "idle"
	if d.Files == nil {
		d.Files = dropzone.NewState()
	}
	d.tray.reset(locale)
	d.tray.WorkingExecKey = "idle"
}

func (d *composerSettingsDemo) close() {
	d.Composer.Close()
	if d.Files != nil {
		d.Files.Close()
		d.Files = nil
	}
	d.Viewer.Close()
	d.tray.close()
}

func renderComposerSettings(c *ui.Context, d *composerSettingsDemo, compactPreview bool) {
	locale := c.Locale()
	d.seedDemo(locale)
	if compactPreview {
		// Compact catalog card preview highlights the Input & submission settings card.
		ui.Column(c).FillWidth().MinWidth(0).MaxWidth(680).Gap(10).Children(func() {
			renderComposerInputSettingsSection(c, &d.composerInputPreferences, true)
		})
		return
	}

	t := c.Theme()
	d.Composer.SendMode = d.sendMode()
	status := composer.StatusIdle
	if d.StreamingKey == "streaming" {
		status = composer.StatusStreaming
		d.tray.WorkingExecKey = "working"
	} else {
		d.tray.WorkingExecKey = "idle"
	}

	if d.StageWidthKey == "" {
		d.StageWidthKey = "regular"
	}
	stageMaxWidth := composerStageMaxWidth(d.StageWidthKey)

	c.Key("composer-settings-page")
	ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(24).Children(func() {
		c.Key("settings-page-header-wrap")
		ui.Column(c).FillWidth().MinWidth(0).MaxWidth(780).Children(func() {
			c.Key("settings-page-header")
			settings.PageHeader(c, settings.PageHeaderOptions{
				Title:       composerSettingsCopy(locale, "Title"),
				Context:     d.overviewSummaryLine(locale),
				Description: composerSettingsCopy(locale, "Description"),
				Divider:     true,
				Actions: func() {
					c.Key("reset-all-settings")
					button.Button(c, composerSettingsCopy(locale, "ResetAll"), button.Options{
						Icon:  icons.RotateCcw(),
						Style: button.Style{Variant: button.Quiet, Size: button.Small, Disabled: d.isDefault() && d.tray.isWorkingDefault()},
					}).FontSize(theme.FontCaption).OnClick(func() {
						d.resetDefaults()
						d.tray.resetWorkingDefaults()
						d.tray.reset(locale)
					})
				},
			})
		})

		// Live sandbox synced with all six settings cards below; stage width
		// switches between Regular (680 DIP) and Expanded (960 DIP).
		c.Key("live-composer-stage")
		ui.Column(c).FillWidth().MinWidth(0).MaxWidth(stageMaxWidth).Gap(10).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Text(c, composerSettingsCopy(locale, "LiveStageTitle")).
					FontSize(theme.FontCaption).FontWeight(600).TextColor(t.Text).SingleLine()
				ui.Row(c).Wrap().AlignItems(ui.Center).Gap(6).Children(func() {
					c.Key("preview-width-seg")
					segmented.Segmented(c, &d.StageWidthKey, composerWidthOptions(locale), segmented.Options{
						Label: composerSettingsCopy(locale, "PreviewWidthLabel"),
						Size:  button.Small,
					})
					c.Key("preview-stream-seg")
					segmented.Segmented(c, &d.StreamingKey, []segmented.SegmentOption{
						{ID: "idle", Label: composerSettingsCopy(locale, "PreviewIdle")},
						{ID: "streaming", Label: composerSettingsCopy(locale, "PreviewStreaming")},
					}, segmented.Options{
						Label: composerSettingsCopy(locale, "LiveStageTitle"),
						Size:  button.Small,
						OnChange: func(string) {
							d.LastAction = ""
						},
					})
					c.Key("preview-insert-image")
					button.Button(c, composerAttachmentsCopy(locale, "InsertImage"), button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small},
					}).FontSize(theme.FontCaption).OnClick(func() {
						d.CaptureCount++
						name := fmt.Sprintf("capture-%02d.png", d.CaptureCount)
						if item, ok := d.Files.AddPNGBytes(name, composerAttachmentsChartPNG()); ok && d.InlineAnchors {
							d.Composer.QueueAttachmentAnchor(item.ID, "image", item.Name)
						}
					})
					c.Key("preview-insert-log")
					button.Button(c, composerAttachmentsCopy(locale, "InsertLog"), button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small},
					}).FontSize(theme.FontCaption).OnClick(func() {
						sn := d.Composer.AddPastedSnippet(composerAttachmentsExtraLog)
						if d.InlineAnchors {
							d.Composer.QueueAttachmentAnchor(sn.ID, "paste", sn.Preview)
						}
					})
				})
			})

			var topTray func(*ui.Context)
			if d.StreamingKey == "streaming" {
				topTray = func(c *ui.Context) {
					d.tray.renderTopTray(c, locale, "composer-08-settings", false)
				}
			}

			c.Key("composer-settings-live")
			composer.Composer(c, &d.Composer, composer.Options{
				MaxWidth:           stageMaxWidth,
				Placeholder:        composerSettingsCopy(locale, "Placeholder"),
				Status:             status,
				SendModeVisibility: composer.SendModeHidden,
				SubmitShortcut:     d.submitShortcut(),
				CollapseOnSubmit:   d.CollapseOnSubmit,
				EscapeStop:         d.escapeStop(),
				DraftBox:           d.draftBoxOptions(),
				MinLines:           2,
				MaxLines:           6,
				Completion:         d.completionOptions(locale, composerCompletionItems(locale)),
				Attachments: composer.AttachmentOptions{
					Enabled:                  true,
					Files:                    d.Files,
					ImageViewer:              &d.Viewer,
					DisableLongPasteCollapse: d.disableLongPasteCollapse(),
					InlineAnchors:            d.InlineAnchors,
				},
				Orchestration: composer.OrchestrationOptions{
					Enabled:        d.QueueEnabled,
					Placement:      composer.OrchestrationAboveTopTray,
					Paused:         d.QueuePaused,
					HideBatchCards: !d.ShowBatchCards,
					OnPausedChange: func(paused bool) {
						d.QueuePaused = paused
						if paused {
							d.LastAction = "paused"
						} else {
							d.LastAction = "resumed"
						}
					},
					OnChange: func() {
						d.LastAction = "queued"
					},
				},
				TopTray: topTray,
				OnEditor: func(ed ui.Element) {
					ed.Bind(&d.editorHandle)
				},
				OnSubmit: func(ev composer.SubmitEvent) {
					d.LastEvent = ev
					if d.QueueEnabled && d.StreamingKey == "streaming" && ev.Mode != composer.SendModeSteer {
						d.Composer.EnqueueSubmission(ev)
						d.LastAction = "queued"
					} else {
						d.LastAction = "submitted"
					}
					d.Composer.ClearDraft()
					d.Files.Clear()
				},
				OnStop: func() {
					d.StreamingKey = "idle"
					d.QueuePaused = d.Composer.OrchestrationTurnCount() > 0 || d.Composer.OrchestrationBatchCount() > 0
					d.LastAction = "stopped"
				},
			})

			statusLine := composerSettingsCopy(locale, "StatusIdle")
			if d.StreamingKey == "streaming" {
				statusLine = composerSettingsCopy(locale, "StatusStreaming")
			}
			switch {
			case d.LastAction == "stopped":
				statusLine = galleryText(locale, "composerConversationStopped")
			case d.LastAction == "paused":
				statusLine = composerOrchCopy(locale, "FeedbackQueuePaused")
			case d.LastAction == "resumed":
				statusLine = composerOrchCopy(locale, "FeedbackQueueResumed")
			case d.LastAction == "queued":
				if d.Composer.OrchestrationTurnCount() == 0 && d.Composer.OrchestrationBatchCount() == 0 {
					statusLine = composerOrchCopy(locale, "FeedbackQueueEmpty")
				} else {
					statusLine = galleryText(locale, "composerOrchFeedbackQueue", map[string]any{
						"turns":    strconv.Itoa(d.Composer.OrchestrationTurnCount()),
						"messages": strconv.Itoa(d.Composer.OrchestrationMessageCount()),
					})
				}
			case d.LastAction == "submitted":
				statusLine = galleryText(locale, "composerCompletionFeedbackSubmitted", map[string]any{
					"count": fmt.Sprint(len(d.LastEvent.References)),
					"text":  d.LastEvent.Text,
				})
			case d.LastPicked != "":
				statusLine = galleryText(locale, "composerSettingsStatusPicked", map[string]any{
					"token": d.LastPicked,
				})
			}
			ui.Text(c, statusLine).Role(ui.RoleStatus).
				FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine().Ellipsis("…")
		})

		c.Key("composer-settings-cards")
		settings.Page(c, settings.PageOptions{MaxWidth: 780, Gap: 24}, func() {
			// Card 1: Input & submission (Composer-01)
			renderComposerInputSettingsSection(c, &d.composerInputPreferences, true)

			// Card 2: Multi-slot draft box (Composer-01)
			renderComposerDraftBoxSettingsSection(c, &d.composerInputPreferences)

			// Card 3: Command palette & completion (Composer-02)
			renderComposerCompletionSettingsSection(c, &d.composerInputPreferences)

			// Card 4: Attachments & long paste (Composer-03)
			renderComposerAttachmentsSettingsSection(c, &d.composerInputPreferences)

			// Card 5: WorkingBar & top utility rail (Composer-05)
			renderComposerWorkingSettingsSection(c, &d.tray)

			// Card 6: Orchestration queue & work batch cards (Composer-06)
			renderComposerQueueSettingsSection(c, &d.composerQueuePreferences, d.submitShortcut())
		})
	})
}

func (d *composerSettingsDemo) source() string {
	return `// Imports: MyGo ui; Mila ui/composer, ui/settings.
// Bind host settings state directly to composer.Options; Composer owns zero persistence.
c.Key("chat-composer")
composer.Composer(c, &m.Composer, composer.Options{
    Status:           m.status(),
    SubmitShortcut:   m.prefs.SubmitShortcut,
    CollapseOnSubmit: m.prefs.CollapseOnSubmit,
    EscapeStop:       m.prefs.EscapeStop,
    DraftBox: composer.DraftBoxOptions{
        Disabled:     !m.prefs.DraftBoxEnabled,
        Slots:        m.prefs.DraftSlots,
        PrevShortcut: m.prefs.DraftPrevChord,
        NextShortcut: m.prefs.DraftNextChord,
        HidePreview:  !m.prefs.DraftPreview,
    },
    Orchestration: composer.OrchestrationOptions{
        Enabled:        m.prefs.QueueEnabled,
        Paused:         m.queuePaused,
        HideBatchCards: !m.prefs.ShowBatchCards,
        OnPausedChange: m.setQueuePaused,
    },
    Attachments: composer.AttachmentOptions{
        Enabled:                  true,
        Files:                    m.Files,
        ImageViewer:              &m.Viewer,
        DisableLongPasteCollapse: m.prefs.DisableLongPasteCollapse,
        InlineAnchors:            m.prefs.InlineAnchors,
    },
    Completion: m.prefs.CompletionOptions(m.Candidates),
    OnSubmit:   m.sendMessage,
    OnStop:     m.stopTurn,
})`
}

func (s *State) composerSettingsSections() []documentSection {
	d := &s.Composers.SettingsForm
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.SettingsModule
	}
	d.seedDemo(s.locale)
	return []documentSection{
		{ID: "usage", Title: composerSettingsCopy(s.locale, "Title"), Body: func(c *ui.Context, _ float32) {
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = d.source()
			}
			s.documentExample(c, documentExampleOptions{
				ID:    composerSettingsID,
				Label: composerSettingsCopy(c.Locale(), "Title"),
				Code:  code,
				Preview: func() {
					renderComposerSettings(c, d, false)
				},
			})
		}},
		{ID: "contract", Title: composerSettingsCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, composerSettingsCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}

func composerSettingsCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            749,
		ID:               composerSettingsID,
		Name:             composerSettingsCopy("zh-Hans", "Title"),
		ShortName:        composerSettingsCopy("zh-Hans", "Title"),
		Purpose:          composerSettingsCopy("zh-Hans", "Purpose"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "AI 输入框",
		Category:         "AI 输入",
		Topic:            "composer",
		sourceFile:       "composer_settings.go",
		Measure:          MeasureWide,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.composerSettingsSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.composerSettingsSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
