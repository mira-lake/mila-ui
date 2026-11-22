package gallery

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
)

//go:embed recordings/narrative-session.json
var narrativeSessionJSON []byte

const (
	storyStreamTick = 32 * time.Millisecond

	// Compressed-timeline pacing: real gaps between events survive up to the
	// cap; longer recorded waits (checks, turn changes) collapse to it while
	// the affected rows keep their real duration labels.
	narrativeBusyCapMs   = 4200
	narrativeMinBusyMs   = 100
	narrativeCompaction  = 2600 * time.Millisecond
	narrativeDefaultTick = 100 * time.Millisecond

	narrativeSpeed1x = "1"
	narrativeSpeed2x = "2"
	narrativeSpeed4x = "4"
	narrativeSpeed8x = "8"

	// The compaction replay icon follows its interval locally at this pace.
	narrativeCompactionReplay = 1500 * time.Millisecond

	// The idle heartbeat bounds every scheduled wait while playing.
	narrativeHeartbeat = 250 * time.Millisecond
)

// narrativeEvent is one recorded beat of the replay. Tool rows reuse the
// portable sessionItem shape so the standard card readers render them.
type narrativeEvent struct {
	Kind string
	Line int

	Text string `json:"text"` // user and assistant prose
	Real int64  `json:"real"` // recorded duration for labels
	At   int64  `json:"at"`   // compressed-timeline offset in ms
	Dur  int64  `json:"dur"`  // recorded busy span (recap)

	Note  string `json:"note"` // plan completion explanation
	Steps []struct {
		Text, Status string
	} `json:"steps"`

	Question string   `json:"question"`
	Options  []string `json:"options"`
	Answer   string   `json:"answer"`

	Before int `json:"before"`
	After  int `json:"after"` // compaction token counts

	Think []string `json:"think"`
	Edit  map[string]struct {
		Type    string
		Content string
		Diff    string `json:"unified_diff"`
	} `json:"edit"`
	Web *struct {
		Open   []string `json:"open"`
		Output string   `json:"output"`
		Wall   int64    `json:"wall"`
	} `json:"web"`

	Supplement     string `json:"supplement"`      // inventory material key
	SupplementExec string `json:"supplement_exec"` // receipt follows approval
	Requires       string `json:"requires"`        // skipped after a denial

	Item *sessionItem `json:"item"`
}

type narrativeDoc struct {
	Source struct {
		Provider string `json:"provider"`
		Model    string `json:"model"`
	}
	Events []narrativeEvent `json:"events"`
}

type narrativeNodeKind uint8

const (
	narrativeNodeUser narrativeNodeKind = iota
	narrativeNodeProse
	narrativeNodeGroup
	narrativeNodeSolo
)

type narrativeGroup struct {
	id        string
	events    []int
	following int // event whose prose folds this stage; -1 at the end
}

type narrativeNode struct {
	kind  narrativeNodeKind
	event int
	group *narrativeGroup
}

// narrativeScript is the immutable parsed recording with derived pacing.
type narrativeScript struct {
	events         []narrativeEvent
	synth          []*sessionItem // think and edit rows without a recorded item
	nodes          []narrativeNode
	proseDur       []int64 // assistant typing span per event
	text           []narrativeText
	thinkPrefixes  [][][1]string
	outputPrefixes [][]string
	deniedText     [2]narrativeText
	busyDur        []int64 // running span per event
	prevPlan       []int   // preceding plan snapshot per plan event, -1 when none
	turnOf         []int   // 1-based user turn per event
	endAt          int64

	question, approval int // gate event indices
	final              int // prose replaced after a denial
	compaction, recap  int
}

var narrativePlayback = sync.OnceValue(func() *narrativeScript { return readNarrativePlayback() })

func readNarrativePlayback() *narrativeScript {
	var doc narrativeDoc
	if err := json.Unmarshal(narrativeSessionJSON, &doc); err != nil {
		panic(err)
	}
	s := &narrativeScript{
		events:         doc.Events,
		synth:          make([]*sessionItem, len(doc.Events)),
		proseDur:       make([]int64, len(doc.Events)),
		text:           make([]narrativeText, len(doc.Events)),
		thinkPrefixes:  make([][][1]string, len(doc.Events)),
		outputPrefixes: make([][]string, len(doc.Events)),
		deniedText: [2]narrativeText{
			newNarrativeText(galleryText("zh-Hans", "callStoryDeniedClose")),
			newNarrativeText(galleryText("en", "callStoryDeniedClose")),
		},
		busyDur:    make([]int64, len(doc.Events)),
		prevPlan:   make([]int, len(doc.Events)),
		turnOf:     make([]int, len(doc.Events)),
		question:   -1,
		approval:   -1,
		final:      -1,
		compaction: -1,
		recap:      -1,
	}
	groupKind := func(e *narrativeEvent) bool {
		switch e.Kind {
		case "tool", "plan", "question", "approval":
			return true
		}
		return false
	}
	turn, lastPlan := 0, -1
	var open *narrativeGroup
	closeGroup := func(next int) {
		if open != nil {
			open.following = next
			open = nil
		}
	}
	for i := range s.events {
		e := &s.events[i]
		switch e.Kind {
		case "prose":
			s.text[i] = newNarrativeText(e.Text)
			s.proseDur[i] = s.text[i].duration().Milliseconds()
		case "user":
			turn++
		case "tool":
			if e.Item != nil {
				s.busyDur[i] = narrativeBusySpan(e.Item)
				if e.Item.Output != nil {
					s.outputPrefixes[i] = narrativeOutputPrefixes(*e.Item.Output)
				}
			} else {
				s.synth[i] = narrativeSynthItem(i, e)
				s.busyDur[i] = 240
				if len(e.Think) > 0 {
					reasoning := newNarrativeText(strings.Join(e.Think, "\n\n"))
					s.busyDur[i] = clampNarrativeMs(reasoning.duration().Milliseconds(), narrativeMinBusyMs, narrativeBusyCapMs)
					prefixes := make([][1]string, max(0, len(reasoning.ends)-1))
					for j := range prefixes {
						prefixes[j][0] = reasoning.full[:reasoning.ends[j]]
					}
					s.thinkPrefixes[i] = prefixes
				}
			}
		}
		switch e.Kind {
		case "user", "prose":
			closeGroup(i)
			kind := narrativeNodeProse
			if e.Kind == "user" {
				kind = narrativeNodeUser
			}
			s.nodes = append(s.nodes, narrativeNode{kind: kind, event: i})
		case "compaction", "recap":
			closeGroup(-1)
			s.nodes = append(s.nodes, narrativeNode{kind: narrativeNodeSolo, event: i})
			if e.Kind == "compaction" {
				s.compaction = i
				s.busyDur[i] = narrativeCompaction.Milliseconds()
			} else {
				s.recap = i
				s.busyDur[i] = e.Dur
			}
		default:
			if !groupKind(e) {
				continue
			}
			if open == nil {
				open = &narrativeGroup{id: fmt.Sprintf("group-%d", len(s.nodes))}
				s.nodes = append(s.nodes, narrativeNode{kind: narrativeNodeGroup, group: open})
			}
			open.events = append(open.events, i)
			switch e.Kind {
			case "question":
				s.question = i
			case "approval":
				s.approval = i
			case "plan":
				s.prevPlan[i] = lastPlan
				lastPlan = i
			}
		}
		s.turnOf[i] = turn
		s.endAt = max(s.endAt, e.At+max(s.proseDur[i], s.busyDur[i]))
	}
	closeGroup(-1)
	s.endAt++
	// The recorded reply after the approval is replaced by a localized note
	// when the request was rejected; no other position moves.
	if s.approval >= 0 {
		for i := range s.events {
			if s.events[i].Kind == "prose" && s.events[i].At > s.events[s.approval].At {
				s.final = i
			}
		}
	}
	return s
}

func narrativeSynthItem(i int, e *narrativeEvent) *sessionItem {
	item := &sessionItem{Status: "completed"}
	switch {
	case len(e.Think) > 0:
		item.Type = "Reasoning"
		item.ID = fmt.Sprintf("think-%d", i)
		item.Summary = e.Think
	case len(e.Edit) > 0:
		item.Type = "FileChange"
		item.ID = fmt.Sprintf("edit-%d", i)
		item.Changes = make(map[string]struct {
			Type, Content string
			Diff          string `json:"unified_diff"`
			MovePath      string `json:"move_path"`
		}, len(e.Edit))
		for path, change := range e.Edit {
			item.Changes[path] = struct {
				Type, Content string
				Diff          string `json:"unified_diff"`
				MovePath      string `json:"move_path"`
			}{Type: change.Type, Content: change.Content, Diff: change.Diff}
		}
	case e.Web != nil:
		item.Type = "CommandExecution"
		item.ID = fmt.Sprintf("web-%d", i)
	}
	return item
}

// Running spans keep real sub-second receipts visible, long checks collapse
// to the cap while their cards retain the recorded duration labels.
func narrativeBusySpan(item *sessionItem) int64 {
	var d time.Duration
	if item.Duration != nil {
		d = time.Duration(item.Duration.Secs)*time.Second + time.Duration(item.Duration.Nanos)
	}
	return clampNarrativeMs(d.Milliseconds(), narrativeMinBusyMs, narrativeBusyCapMs)
}

func clampNarrativeMs(v, lo, hi int64) int64 {
	return max(lo, min(hi, v))
}

func narrativeSpeedValue(id string) int64 {
	switch id {
	case narrativeSpeed1x:
		return 1
	case narrativeSpeed4x:
		return 4
	case narrativeSpeed8x:
		return 8
	default:
		return 2
	}
}

// toolCallStoryDemo tracks one live replay of the recording.
type toolCallStoryDemo struct {
	initialized bool

	playing  bool
	paused   bool
	lastTick time.Time
	elapsed  int64 // compressed-timeline offset in ms
	speed    string

	answered bool
	decision string // "" pending, "approved", "denied"

	rows     map[string]*sessionRowState
	groups   map[string]*card.ToolGroupState
	approval commandApprovalReplay
	question questionReplay

	clock             stageClock
	nameWidth         narrativeNameWidth
	compactionStart   time.Time
	compactionRestart bool

	recapRestart     bool
	recapReplayUntil time.Time
	recapState       card.RecapState
	fileDrawer       toolCallFileDrawer
}

func (d *toolCallStoryDemo) ensureInit() {
	if d.initialized {
		return
	}
	d.initialized = true
	d.playing = true
	if d.speed == "" {
		d.speed = narrativeSpeed2x
	}
	d.resetPlaybackState()
}

func (d *toolCallStoryDemo) resetPlaybackState() {
	d.rows = make(map[string]*sessionRowState)
	d.groups = make(map[string]*card.ToolGroupState)
	d.approval = commandApprovalReplay{}
	d.question = questionReplay{}
	d.answered = false
	d.decision = ""
	d.elapsed = 0
	d.lastTick = time.Time{}
	d.compactionStart = time.Time{}
	d.compactionRestart = false
	d.recapRestart = false
	d.recapReplayUntil = time.Time{}
	d.recapState = card.RecapState{}
}

func (d *toolCallStoryDemo) replayFromStart() {
	speed := d.speed
	*d = toolCallStoryDemo{}
	d.ensureInit()
	d.speed = speed
}

// The settled view keeps the recorded decisions: the question shows its
// original answer and the approval its original allowance.
func (d *toolCallStoryDemo) skipToEnd() {
	script := narrativePlayback()
	speed := d.speed
	*d = toolCallStoryDemo{
		initialized: true,
		speed:       speed,
		playing:     false,
		elapsed:     script.endAt,
		answered:    true,
		decision:    "approved",
	}
	d.rows = make(map[string]*sessionRowState)
	d.groups = make(map[string]*card.ToolGroupState)
	d.approval = commandApprovalReplay{outcome: "approved"}
	d.question = questionReplay{noReplay: true}
}

func (d *toolCallStoryDemo) stepClock(now time.Time, active bool) {
	if !d.playing || d.paused || !active {
		d.lastTick = time.Time{}
		return
	}
	if !d.lastTick.IsZero() && now.After(d.lastTick) {
		d.elapsed += now.Sub(d.lastTick).Milliseconds() * narrativeSpeedValue(d.speed)
	}
	d.lastTick = now
}

// storyScheduleMin keeps the earliest pending beat.
func storyScheduleMin(cur, candidate time.Duration) time.Duration {
	if candidate <= 0 {
		return cur
	}
	if cur <= 0 || candidate < cur {
		return candidate
	}
	return cur
}

func isStoryTrailingPunct(r rune) bool {
	switch r {
	case '，', '。', '、', '：', '；', '！', '？', '」', '』', '）', ',', '.', ':', ';', '!', '?', ')':
		return true
	}
	return false
}

func storyNextChunkEnd(runes []rune, pos int) int {
	n := len(runes)
	if pos >= n {
		return n
	}
	if runes[pos] < 128 {
		end := min(n, pos+4)
		for i := pos + 1; i < min(n, pos+6); i++ {
			if runes[i] == ' ' || runes[i] == '\n' {
				return i + 1
			}
		}
		return end
	}
	end := min(n, pos+2)
	if end < n && isStoryTrailingPunct(runes[end]) {
		end++
	}
	return end
}

type narrativeText struct {
	full string
	ends []int // Byte offsets after each complete typing step.
}

func newNarrativeText(full string) narrativeText {
	text := narrativeText{full: full}
	runes := []rune(full)
	offsets := make([]int, 0, len(runes)+1)
	for offset := range full {
		offsets = append(offsets, offset)
	}
	offsets = append(offsets, len(full))
	for pos := 0; pos < len(runes); {
		pos = storyNextChunkEnd(runes, pos)
		text.ends = append(text.ends, offsets[pos])
	}
	return text
}

func (text narrativeText) duration() time.Duration {
	return time.Duration(max(1, len(text.ends)-1)) * storyStreamTick
}

func (text narrativeText) at(elapsed time.Duration) (visible string, typing bool, next time.Duration) {
	if elapsed < 0 {
		return "", false, 0
	}
	idx := int(elapsed / storyStreamTick)
	if idx >= len(text.ends)-1 {
		return text.full, false, 0
	}
	return text.full[:text.ends[idx]], true, storyStreamTick - elapsed%storyStreamTick
}

func (s *narrativeScript) prose(index int, decision, locale string) narrativeText {
	if index == s.final && decision == "denied" {
		if strings.HasPrefix(locale, "en") {
			return s.deniedText[1]
		}
		return s.deniedText[0]
	}
	return s.text[index]
}

func ternaryStr(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}

func narrativeOutputPrefixes(full string) []string {
	body := strings.TrimSuffix(full, "\n")
	var prefixes []string
	for i := range len(body) {
		if body[i] == '\n' {
			prefixes = append(prefixes, body[:i])
		}
	}
	if len(prefixes) == 0 {
		return nil
	}
	return append(prefixes, body)
}

// Reveal complete recorded output lines over the live command span.
func narrativePartialOutput(prefixes []string, elapsedMs, busyMs int64) *string {
	const initialWait = 220
	if len(prefixes) == 0 || elapsedMs < initialWait || busyMs <= initialWait {
		return nil
	}
	progress := float64(elapsedMs-initialWait) / float64(busyMs-initialWait)
	count := min(len(prefixes), 1+int(progress*float64(len(prefixes))))
	if prefixes[count-1] == "" {
		return nil
	}
	return &prefixes[count-1]
}

func renderStoryProse(c *ui.Context, key string, text narrativeText, live bool, elapsed time.Duration) time.Duration {
	if live {
		if visible, typing, next := text.at(elapsed); typing {
			t := c.Theme()
			ui.RichText(c.Key(key),
				ui.Span{Text: visible},
				ui.Span{Text: "|", Weight: 600, Color: t.Focus.Alpha(.82)},
			).FillWidth().MinWidth(0).FontSize(15).LineHeight(1.55)
			return next
		}
	}
	ui.Text(c.Key(key), text.full).FillWidth().MinWidth(0).FontSize(15).LineHeight(1.55)
	return 0
}

func storyRowEnterTransition(c *ui.Context, row ui.Element, fresh bool) {
	if fresh && !c.Preferences().ReduceMotion {
		row.Transition(ui.ElementTransition{
			Duration: 150 * time.Millisecond,
			Enter:    &ui.Motion{Y: -4, Opacity: .18, Collapse: true},
		})
	}
}

// All recorded rows in a locale share one summary column, including when a
// category filter reduces the stage to a single kind of activity.
type narrativeNameWidth struct {
	locale, font string
	width        float32
}

func (cache *narrativeNameWidth) measure(c *ui.Context) float32 {
	locale, font := c.Locale(), c.Theme().Font
	if cache.width > 0 && cache.locale == locale && cache.font == font {
		return cache.width
	}
	var width float32
	for _, key := range []string{
		"callPlanName", "callHeadApproachName", "callTraceSearch", "callTraceRead",
		"callCommand", "callHeadCompactName", "callHeadAskName", "callHeadPermissionName",
		"callHeadEditName", "callHeadRecapName", "callHeadFetchName",
	} {
		w, _ := c.MeasureText(0, ui.Span{Text: galleryText(locale, key), Font: font, Size: 13, Weight: 600})
		width = max(width, float32(math.Ceil(float64(w))))
	}
	*cache = narrativeNameWidth{locale, font, width + 2}
	return cache.width
}

func (d *toolCallStoryDemo) row(id string) *sessionRowState {
	if d.rows == nil {
		d.rows = make(map[string]*sessionRowState)
	}
	row := d.rows[id]
	if row == nil {
		row = &sessionRowState{}
		d.rows[id] = row
	}
	return row
}

func (d *toolCallStoryDemo) group(id string) *card.ToolGroupState {
	if d.groups == nil {
		d.groups = make(map[string]*card.ToolGroupState)
	}
	g := d.groups[id]
	if g == nil {
		g = &card.ToolGroupState{}
		d.groups[id] = g
	}
	return g
}

// arrived reports whether an event has appeared on the compressed clock. A
// denial suppresses only the rows that depended on the rejected operation.
func (d *toolCallStoryDemo) arrived(script *narrativeScript, i int) bool {
	e := &script.events[i]
	if d.decision == "denied" && e.Requires != "" {
		return false
	}
	return d.elapsed >= e.At
}

func (d *toolCallStoryDemo) busy(script *narrativeScript, i int) bool {
	// Human-decision requests arrive settled; they hold the stage open
	// through RevealIDs instead of a running span.
	switch script.events[i].Kind {
	case "question", "approval":
		return false
	}
	return d.arrived(script, i) && d.elapsed < script.events[i].At+max(script.busyDur[i], narrativeMinBusyMs)
}

// narrativeRowID keeps one stable identity per row across filters and
// disclosure; the shared renderers pin their own keys for the two requests.
func narrativeRowID(script *narrativeScript, i int) string {
	e := &script.events[i]
	switch e.Kind {
	case "question":
		return "narrative-question"
	case "approval":
		return "command-approval"
	}
	if e.Item != nil && e.Item.ID != "" {
		return e.Item.ID
	}
	if item := script.synth[i]; item != nil && item.ID != "" {
		return item.ID
	}
	return fmt.Sprintf("%s-%d", e.Kind, i)
}

// The category taxonomy follows the shared group order; the recorded web
// lookups and plan updates appear as their own filter families.
var narrativeCategoryOrder = [...]string{"thought", "question", "approval", "read", "search", "edit", "command", "web", "mcp", "plan", "media", "other"}

func (e *narrativeEvent) category() string {
	switch e.Kind {
	case "question":
		return "question"
	case "approval":
		return "approval"
	case "plan":
		return "plan"
	}
	if e.Web != nil {
		return "web"
	}
	if len(e.Think) > 0 {
		return "thought"
	}
	if e.Item == nil {
		return "edit"
	}
	switch e.Item.Type {
	case "Reasoning":
		return "thought"
	case "FileChange":
		return "edit"
	case "CommandExecution":
		if len(e.Item.Parsed) == 1 {
			switch e.Item.Parsed[0].Type {
			case "read":
				return "read"
			case "search", "list_files":
				return "search"
			}
		}
		if len(e.Item.Parsed) > 1 {
			switch e.Item.commandCategory() {
			case "read":
				return "read"
			case "search":
				return "search"
			}
		}
		return "command"
	case "McpToolCall":
		return "mcp"
	case "ImageView":
		return "media"
	}
	return "other"
}

// Invocation counts mirror the shared group header contract: public
// summaries and pending requests stay outside the tool total.
func (e *narrativeEvent) countsTowardInvocations() bool {
	switch e.Kind {
	case "question", "approval":
		return false
	}
	return e.category() != "thought"
}

// narrativeScript.questionMaterial builds the live question card from the
// recorded event, reusing the shared question replay machinery.
func (s *narrativeScript) questionMaterial(locale string) inventoryMaterial {
	e := &s.events[s.question]
	options := make([]questionOption, len(e.Options))
	for i, label := range e.Options {
		options[i] = questionOption{Label: label, Description: label}
	}
	return inventoryMaterial{
		Provider: "Codex",
		Event:    "narrative-question",
		Summary:  galleryText(locale, "callStoryQuestionTopic"),
		question: &recordedQuestion{
			Question:           e.Question,
			Options:            options,
			Answer:             e.Answer,
			Status:             "resolved",
			ResponseCapability: "live",
			IsBlocking:         true,
		},
	}
}

// renderToolCallStory replays the recorded session on the compressed clock.
func renderToolCallStory(c *ui.Context, story *toolCallStoryDemo, prefs *toolCallIconSettings, active bool) {
	t := c.Theme()
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }

	root := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(780).Gap(14)
	if story == nil {
		story = ui.Local(root, "story-state", func() toolCallStoryDemo { return toolCallStoryDemo{} })
	}
	story.ensureInit()

	if prefs == nil {
		prefs = ui.Local(root, "story-prefs", func() toolCallIconSettings { return toolCallIconSettings{} })
	}
	prefs.ensureInit()

	script := narrativePlayback()

	// Advance the deterministic timeline clock at the selected speed.
	frame := story.clock.toolFrame(c, active)
	story.stepClock(frame.now, frame.active)

	// recorded question and the inserted approval request.
	var nextWakeup time.Duration
	if script.question >= 0 && !story.answered && story.elapsed >= script.events[script.question].At {
		if story.question.phase == questionHistory {
			story.question = questionReplay{phase: questionPending, open: true, noReplay: true}
		}
		story.playing = false
		story.lastTick = time.Time{}
		if story.question.phase == questionDelivered || story.question.phase == questionSkipped {
			story.answered = true
			story.question.open = false
			story.playing = true
		}
	}
	if script.approval >= 0 {
		a := &script.events[script.approval]
		if story.elapsed >= a.At && story.decision == "" {
			if story.approval.outcome == "" {
				story.approval = commandApprovalReplay{outcome: "pending", request: sessionRowState{open: true}}
			}
			story.playing = false
			story.lastTick = time.Time{}
		}
		if story.decision == "" && (story.approval.outcome == "approved" || story.approval.outcome == "denied") {
			story.decision = story.approval.outcome
			story.playing = true
			story.lastTick = time.Time{}
			if story.decision == "denied" {
				// A denial ends the stage where the recorded reply began.
				story.elapsed = script.events[script.final].At - 200
			} else {
				story.elapsed = a.At
			}
		}
	}
	if story.playing && story.elapsed >= script.endAt {
		story.playing = false
		story.lastTick = time.Time{}
	}

	nameWidth := story.nameWidth.measure(c)
	cardStyle := prefs.selectedCardStyle()
	groupStyle := prefs.selectedGroupStyle()

	root.Children(func() {
		// Compact live comparison & playback control bar synchronized with
		// ToolCall-06 & localStorage: card and group framing on the left,
		// speed and transport on the right.
		ui.Row(c.Key("controls")).FillWidth().MinWidth(0).Wrap().Gap(8).Padding(8, 10).Radius(10).
			Background(t.Surface.Alpha(.30)).Border(1, t.Border.Alpha(.52)).
			AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Row(c.Key("styles")).MinWidth(0).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				segmented.Segmented(c.Key("card-style"), &prefs.cardStyle, []segmented.SegmentOption{
					{ID: "outlined", Label: text("callStyleOutlined")},
					{ID: "quiet", Label: text("callStyleQuiet")},
					{ID: "soft", Label: text("callStyleSoft")},
				}, segmented.SegmentedOptions{
					Size:     button.Small,
					Label:    text("callStyleCardSection"),
					OnChange: func(string) { prefs.savePersisted() },
				})
				segmented.Segmented(c.Key("group-style"), &prefs.groupStyle, []segmented.SegmentOption{
					{ID: "contained", Label: text("callStyleContained")},
					{ID: "separated", Label: text("callStyleSeparated")},
				}, segmented.SegmentedOptions{
					Size:     button.Small,
					Label:    text("callStyleGroupSection"),
					OnChange: func(string) { prefs.savePersisted() },
				})
			})
			ui.Row(c.Key("playback")).MinWidth(0).Wrap().Gap(4).AlignItems(ui.Center).Children(func() {
				segmented.Segmented(c.Key("speed"), &story.speed, []segmented.SegmentOption{
					{ID: narrativeSpeed1x, Label: "1×"},
					{ID: narrativeSpeed2x, Label: "2×"},
					{ID: narrativeSpeed4x, Label: "4×"},
					{ID: narrativeSpeed8x, Label: "8×"},
				}, segmented.SegmentedOptions{
					Size:  button.Small,
					Label: text("callStorySpeed"),
					// Switching speed rescales only future progression.
					OnChange: func(string) { story.lastTick = time.Time{} },
				})
				switch {
				case story.playing:
					pauseLabel, pauseIcon := text("callStoryPause"), icons.Pause()
					if story.paused {
						pauseLabel, pauseIcon = text("callStoryResume"), icons.Play()
					}
					button.Button(c.Key("toggle-pause"), pauseLabel, button.ButtonOptions{
						Icon:  pauseIcon,
						Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() {
						story.paused = !story.paused
						story.lastTick = time.Time{}
					})
					button.Button(c.Key("skip-story"), text("callStorySkipToEnd"), button.ButtonOptions{
						Icon:  icons.SkipForward(),
						Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() { story.skipToEnd() })
					button.Button(c.Key("reset-story"), text("callStoryReplay"), button.ButtonOptions{
						Icon:  icons.RotateCcw(),
						Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() { story.replayFromStart() })
				case story.elapsed < script.endAt:
					ui.Row(c.Key("await-pill")).Padding(2, 7).Radius(4).Background(t.Warning.Alpha(.12)).Border(1, t.Warning.Alpha(.26)).AlignItems(ui.Center).Children(func() {
						ui.Text(c, text("callStoryAwaitingInput")).FontSize(11).FontWeight(500).TextColor(t.Warning.Mix(t.Text, .26))
					})
					button.Button(c.Key("skip-story"), text("callStorySkipToEnd"), button.ButtonOptions{
						Icon:  icons.SkipForward(),
						Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() { story.skipToEnd() })
					button.Button(c.Key("reset-story"), text("callStoryReplay"), button.ButtonOptions{
						Icon:  icons.RotateCcw(),
						Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() { story.replayFromStart() })
				default:
					button.Button(c.Key("reset-story"), text("callStoryReplayLive"), button.ButtonOptions{
						Icon:  icons.RotateCcw(),
						Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small},
					}).OnClick(func() { story.replayFromStart() })
				}
			})
		})

		for _, node := range script.nodes {
			switch node.kind {
			case narrativeNodeUser:
				if !story.arrived(script, node.event) {
					continue
				}
				e := &script.events[node.event]
				speechbubble.Bubble(c, speechbubble.Options{
					Text:         e.Text,
					Metadata:     galleryText(locale, "callStoryTurn", map[string]any{"turn": script.turnOf[node.event]}),
					Alignment:    speechbubble.End,
					MaxWidth:     640,
					PreviewLines: -1,
				})
			case narrativeNodeProse:
				if !story.arrived(script, node.event) {
					continue
				}
				e := &script.events[node.event]
				prose := script.prose(node.event, story.decision, locale)
				live := story.elapsed < e.At+script.proseDur[node.event]
				if step := renderStoryProse(c, fmt.Sprintf("prose-%d", node.event), prose, live, time.Duration(story.elapsed-e.At)*time.Millisecond); step > 0 {
					nextWakeup = storyScheduleMin(nextWakeup, step)
				}
			case narrativeNodeSolo:
				if !story.arrived(script, node.event) {
					continue
				}
				story.renderSolo(c, script, node.event, nameWidth, cardStyle, prefs, &nextWakeup, frame)
			case narrativeNodeGroup:
				story.renderGroup(c, script, node.group, nameWidth, groupStyle, prefs, &nextWakeup, frame)
			}
		}
		story.fileDrawer.render(c)
	})

	speed := time.Duration(narrativeSpeedValue(story.speed))
	if story.playing && !story.paused && frame.active {
		// Idle spans still schedule: the next future beat, the completion
		// boundary, or the finer live spans collected during the walk. A
		// short heartbeat keeps the clock frame-dense across long recorded
		// waits so no replay step ever depends on a distant timer.
		if nextWakeup == 0 {
			for i := range script.events {
				if script.events[i].At > story.elapsed {
					nextWakeup = time.Duration(script.events[i].At-story.elapsed) * time.Millisecond
					break
				}
			}
		}
		if nextWakeup == 0 && story.elapsed < script.endAt {
			nextWakeup = time.Duration(script.endAt-story.elapsed) * time.Millisecond
		}
		nextWakeup = storyScheduleMin(nextWakeup, narrativeHeartbeat)
		if nextWakeup > 0 {
			c.After(max(time.Millisecond, nextWakeup/speed))
		}
	}
}

// renderSolo renders the context operation between turns or after the closing reply.
func (d *toolCallStoryDemo) renderSolo(c *ui.Context, script *narrativeScript, idx int, nameWidth float32, cardStyle card.ToolCallStyle, prefs *toolCallIconSettings, nextWakeup *time.Duration, frame toolReplayFrame) {
	switch script.events[idx].Kind {
	case "compaction":
		d.renderCompaction(c, script, idx, nameWidth, cardStyle, prefs, nextWakeup, frame)
	case "recap":
		d.renderRecap(c, script, idx, nameWidth, cardStyle, prefs, nextWakeup, frame)
	}
}

func (d *toolCallStoryDemo) renderContextGroup(c *ui.Context, kind string, prefs *toolCallIconSettings, outcome card.ToolCallOptions, rows func()) {
	key := "context/" + kind
	count := galleryText(c.Locale(), "callGroupCount", map[string]any{"count": 1})
	card.ToolGroup(c.Key(key), d.group(key), card.ToolGroupOptions{
		Style: prefs.selectedGroupStyle(),
		Header: card.ToolCallOptions{
			Name: galleryText(c.Locale(), "callSectionSession"), Icon: icons.Layers(), IconColor: prefs.colorForCategory(c.Theme(), "system"),
			Summary: count, ExpandedSummary: count, Status: outcome.Status, Busy: outcome.Busy, Succeeded: outcome.Succeeded, HideStatusText: true,
		},
		Rows: rows,
	})
}

func (d *toolCallStoryDemo) renderGroup(c *ui.Context, script *narrativeScript, g *narrativeGroup, nameWidth float32, groupStyle card.ToolGroupStyle, prefs *toolCallIconSettings, nextWakeup *time.Duration, frame toolReplayFrame) {
	visible := make([]int, 0, len(g.events))
	for _, i := range g.events {
		if d.arrived(script, i) {
			visible = append(visible, i)
		}
	}
	if len(visible) == 0 {
		return
	}
	locale := c.Locale()

	busy := make([]bool, len(visible))
	running, failed, invocations, requests := 0, 0, 0, 0
	counts := make(map[string]int)
	reading := false
	var revealIDs []string
	for j, i := range visible {
		e := &script.events[i]
		isBusy := d.busy(script, i)
		busy[j] = isBusy
		if isBusy {
			running++
			span := script.events[i].At + max(script.busyDur[i], narrativeMinBusyMs) - d.elapsed
			tick := narrativeDefaultTick - (time.Duration(d.elapsed-script.events[i].At)*time.Millisecond)%narrativeDefaultTick
			*nextWakeup = storyScheduleMin(*nextWakeup, time.Duration(span)*time.Millisecond)
			*nextWakeup = storyScheduleMin(*nextWakeup, tick)
		}
		counts[e.category()]++
		switch e.Kind {
		case "question", "approval":
			requests++
		default:
			if e.countsTowardInvocations() {
				invocations++
			}
		}
		reading = reading || d.row(narrativeRowID(script, i)).open
		if e.Item != nil && (e.Item.Status == "failed" || e.Item.Exit != nil && *e.Item.Exit != 0) {
			failed++
		}
		switch e.Kind {
		case "question":
			if !d.answered {
				revealIDs = append(revealIDs, "narrative-question")
			}
			reading = reading || d.question.open
		case "approval":
			if d.decision == "" {
				revealIDs = append(revealIDs, "command-approval")
			}
			reading = reading || d.approval.request.open
		}
	}

	summary := galleryText(locale, "callGroupCount", map[string]any{"count": invocations})
	if invocations == 0 && requests > 0 {
		summary = galleryText(locale, "callGroupRequests", map[string]any{"count": requests})
	} else if invocations == 0 && counts["thought"] > 0 {
		summary = galleryText(locale, "callGroupThoughts", map[string]any{"count": counts["thought"]})
	}
	if running > 0 {
		summary = galleryText(locale, "callGroupRunning", map[string]any{"count": running}) + " · " + summary
	}
	following := g.following >= 0 && d.elapsed >= script.events[g.following].At
	status := "callInventoryRecorded"
	if running > 0 {
		status = "callBusy"
	} else if following {
		status = "callDone"
	}
	var failureText string
	if failed > 0 {
		failureText = galleryText(locale, "callGroupFailures", map[string]any{"count": failed})
	}

	state := d.group(g.id)
	header := card.ToolCallOptions{
		Name:            galleryText(locale, "callGroupName"),
		Icon:            icons.Layers(),
		IconColor:       prefs.colorForCategory(c.Theme(), "system"),
		Summary:         summary,
		ExpandedSummary: summary,
		Status:          galleryText(locale, status),
		Busy:            running > 0,
		Succeeded:       following && running == 0,
		HideStatusText:  true,
	}
	if len(revealIDs) > 0 {
		header.Status, header.Attention, header.Succeeded = galleryText(locale, "callWaiting"), true, false
	}
	card.ToolGroup(c.Key(g.id), state, card.ToolGroupOptions{
		Style:         groupStyle,
		Header:        header,
		FailureText:   failureText,
		FollowingText: following,
		Reading:       reading,
		RevealIDs:     revealIDs,
		FilterLabel:   galleryText(locale, "callGroupCategories"),
		MoreLabel:     galleryText(locale, "callGroupMore"),
		Filters:       narrativeFilters(locale, counts),
		Rows: func() {
			for j, i := range visible {
				e := &script.events[i]
				if !state.Includes(narrativeRowID(script, i), e.category()) {
					continue
				}
				d.renderGroupRow(c, script, i, busy[j], nameWidth, prefs, nextWakeup, frame)
			}
		},
	})
}

func narrativeFilters(locale string, counts map[string]int) []card.ToolGroupFilter {
	var filters []card.ToolGroupFilter
	for _, id := range narrativeCategoryOrder {
		if n := counts[id]; n > 0 {
			filters = append(filters, card.ToolGroupFilter{ID: id, Label: galleryText(locale, "callGroupFilter_"+id), Count: n})
		}
	}
	return filters
}

func (d *toolCallStoryDemo) renderGroupRow(c *ui.Context, script *narrativeScript, idx int, busy bool, nameWidth float32, prefs *toolCallIconSettings, nextWakeup *time.Duration, frame toolReplayFrame) {
	e := &script.events[idx]
	fresh := d.elapsed-e.At < 180
	switch {
	case e.Web != nil:
		d.renderWebRow(c, script, idx, busy, nameWidth, prefs, nextWakeup)
	case e.Kind == "plan":
		d.renderPlanRow(c, script, idx, busy, nameWidth, prefs, nextWakeup)
	case e.Kind == "question":
		material := script.questionMaterial(c.Locale())
		d.question.render(c, nameWidth, &material, prefs, frame)
	case e.Kind == "approval":
		m := inventoryMaterials["callHeadPermission"]
		d.approval.renderRequest(c, nameWidth, m, &d.approval.request, false, prefs)
	default:
		entry := narrativeEntryView(script, idx, d.elapsed, busy)
		row := d.row(narrativeRowID(script, idx))
		node := entry.renderRowWithFileOpener(c, row, nameWidth, prefs, d.fileDrawer.openTarget)
		storyRowEnterTransition(c, node, fresh && d.playing)
	}
}

// narrativeEntryView projects one recorded event into the portable session
// shape. Busy rows keep their original receipt hidden while their live clock
// runs; think rows stream their recorded summary text.
func narrativeEntryView(script *narrativeScript, i int, elapsed int64, busy bool) sessionEntry {
	e := &script.events[i]
	item := e.Item
	if item == nil {
		item = script.synth[i]
	}
	entry := sessionEntry{Line: e.Line, Item: *item}
	if !busy {
		return entry
	}
	entry = entry.runningCommand()
	live := clampNarrativeMs(elapsed-e.At, narrativeMinBusyMs, narrativeBusyCapMs)
	entry.Item.Duration = &struct{ Secs, Nanos int64 }{live / 1000, (live % 1000) * 1e6}
	if prefixes := script.thinkPrefixes[i]; len(prefixes) > 0 {
		step := int(time.Duration(elapsed-e.At) * time.Millisecond / storyStreamTick)
		if step >= 0 && step < len(prefixes) {
			entry.Item.Summary = prefixes[step][:]
		}
	}
	entry.Item.Output = narrativePartialOutput(script.outputPrefixes[i], elapsed-e.At, script.busyDur[i])
	return entry
}

// The recorded web lookups read public chart references with the Codex web
// tool; the row keeps the opened targets and a fetched excerpt.
func (d *toolCallStoryDemo) renderWebRow(c *ui.Context, script *narrativeScript, idx int, busy bool, nameWidth float32, prefs *toolCallIconSettings, nextWakeup *time.Duration) {
	e := &script.events[idx]
	t := c.Theme()
	text := func(key string) string { return galleryText(c.Locale(), key) }
	row := d.row(narrativeRowID(script, idx))
	o := card.ToolCallOptions{
		Style:     prefs.selectedCardStyle(),
		NameWidth: nameWidth,
		Name:      text("callHeadFetchName"),
		Icon:      icons.Link(),
		IconColor: prefs.colorForCategory(t, "web"),
		Summary:   galleryText(c.Locale(), "callStoryWebFetch", map[string]any{"count": len(e.Web.Open)}),
		Status:    text("callDone"),
		Succeeded: !busy,
	}
	if busy {
		o.Busy, o.HideStatusText = true, true
		o.Status = text("callBusy")
		if span := e.At + max(clampNarrativeMs(e.Web.Wall, narrativeMinBusyMs, 1500), narrativeMinBusyMs) - d.elapsed; span > 0 {
			*nextWakeup = storyScheduleMin(*nextWakeup, time.Duration(span)*time.Millisecond)
		}
	}
	o.Detail = func() {
		targets := "open:\n"
		for _, ref := range e.Web.Open {
			targets += "  - " + ref + "\n"
		}
		row.block(c, "input", text("callInputBlock"), "json", targets, false)
		if busy {
			toolCallNotice(c, text("callFeedbackBlock"), text("callGroupAwaitOutput"))
			return
		}
		row.block(c, "output", text("callFeedbackBlock"), "", e.Web.Output, false)
	}
	node := card.ToolCall(c.Key(narrativeRowID(script, idx)), &row.open, o)
	storyRowEnterTransition(c, node, d.elapsed-e.At < 180 && d.playing)
}

// Plan rows replay the recorded update_plan steps with the shared segmented
// progress ring and a retained per-invocation disclosure.
func (d *toolCallStoryDemo) renderPlanRow(c *ui.Context, script *narrativeScript, idx int, busy bool, nameWidth float32, prefs *toolCallIconSettings, nextWakeup *time.Duration) {
	text := func(key string) string { return galleryText(c.Locale(), key) }
	e := &script.events[idx]
	t := c.Theme()
	steps := make(toolPlanSteps, len(e.Steps))
	for i, step := range e.Steps {
		steps[i] = toolPlanStep{Text: step.Text, Status: step.Status}
	}
	var previous toolPlanSteps
	if p := script.prevPlan[idx]; p >= 0 {
		prev := script.events[p].Steps
		previous = make(toolPlanSteps, len(prev))
		for i, step := range prev {
			previous[i] = toolPlanStep{Text: step.Text, Status: step.Status}
		}
	}
	row := d.row(fmt.Sprintf("plan-%d", idx))
	var mark func()
	if !busy {
		mark = toolCallPlanMark(c, steps.completed(), len(steps))
	}
	o := card.ToolCallOptions{
		Style:          prefs.selectedCardStyle(),
		NameWidth:      nameWidth,
		Name:           text("callPlanName"),
		Icon:           icons.ListTodo(),
		IconColor:      prefs.colorForCategory(t, "plan"),
		Summary:        steps.summary(c.Locale(), previous),
		Status:         ternaryStr(busy, text("callBusy"), text("callPlanRecorded")),
		HideStatusText: busy,
		Busy:           busy,
		Succeeded:      !busy,
		ResultMark:     mark,
		Detail:         func() { steps.render(c) },
	}
	if e.Note != "" && !busy {
		o.Detail = func() {
			ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
				steps.render(c)
				ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(.5)).AccessHidden(true)
				ui.Text(c, e.Note).FontSize(12.5).LineHeight(1.5).TextColor(t.TextMuted)
			})
		}
	}
	node := card.ToolCall(c.Key(fmt.Sprintf("plan-%d", idx)), &row.open, o)
	storyRowEnterTransition(c, node, d.elapsed-e.At < 180 && d.playing)
}

// The compaction card shares Button-18's folding pixel field with the
// context-window action and replays its recorded interval locally.
func (d *toolCallStoryDemo) renderCompaction(c *ui.Context, script *narrativeScript, idx int, nameWidth float32, cardStyle card.ToolCallStyle, prefs *toolCallIconSettings, nextWakeup *time.Duration, frame toolReplayFrame) {
	e := &script.events[idx]
	text := func(key string) string { return galleryText(c.Locale(), key) }
	if d.compactionRestart {
		d.compactionStart, d.compactionRestart = frame.now, false
	}
	replayElapsed := narrativeCompactionReplay
	replayRunning := false
	if !d.compactionStart.IsZero() {
		replayElapsed = min(narrativeCompactionReplay, frame.now.Sub(d.compactionStart))
		if replayElapsed >= narrativeCompactionReplay {
			d.compactionStart = time.Time{}
		} else {
			replayRunning = true
			frame.after(c, narrativeCompactionReplay-replayElapsed)
		}
	}
	running := d.busy(script, idx) || replayRunning
	if d.busy(script, idx) {
		if span := e.At + narrativeCompaction.Milliseconds() - d.elapsed; span > 0 {
			*nextWakeup = storyScheduleMin(*nextWakeup, time.Duration(span)*time.Millisecond)
		}
	}
	o := card.ToolCallOptions{
		Style:           cardStyle,
		NameWidth:       nameWidth,
		Name:            text("callHeadCompactName"),
		Icon:            icons.Layers(),
		IconColor:       prefs.colorForCategory(c.Theme(), "system"),
		CompactionField: true,
		Summary:         compactionShort(e.Before) + " → " + compactionShort(e.After),
		Status:          text("callDone"),
		Succeeded:       !running,
		Elapsed:         toolCallElapsed(time.Duration(e.Real) * time.Millisecond),
		Busy:            running,
		HideStatusText:  true,
	}
	if running {
		o.Summary, o.Status = text("callCompactActive"), text("callBusy")
	}
	o.Detail = func() {
		renderCompactionReading(c, e.Before, e.After, running, func() { d.compactionRestart = true })
	}
	d.renderContextGroup(c, "compaction", prefs, o, func() {
		card.ToolCall(c.Key("compaction"), &d.row("compaction").open, o)
	})
}

// The closing /recap receipt comes from the shared inventory recording and
// replays its observed generating interval.
func (d *toolCallStoryDemo) renderRecap(c *ui.Context, script *narrativeScript, idx int, nameWidth float32, cardStyle card.ToolCallStyle, prefs *toolCallIconSettings, nextWakeup *time.Duration, frame toolReplayFrame) {
	e := &script.events[idx]
	m := inventoryMaterials["callHeadRecap"]
	text := func(key string) string { return galleryText(c.Locale(), key) }
	interval := time.Duration(e.Dur) * time.Millisecond
	if interval <= 0 {
		interval = time.Duration(e.Real) * time.Millisecond
	}
	if d.recapRestart {
		d.recapState, d.recapRestart = card.RecapState{}, false
		d.recapReplayUntil = frame.now.Add(interval)
	}
	replayRunning := frame.now.Before(d.recapReplayUntil)
	if replayRunning {
		frame.after(c, d.recapReplayUntil.Sub(frame.now))
	}
	running := d.busy(script, idx) || replayRunning
	if d.busy(script, idx) {
		if span := e.At + max(e.Dur, narrativeMinBusyMs) - d.elapsed; span > 0 {
			*nextWakeup = storyScheduleMin(*nextWakeup, time.Duration(span)*time.Millisecond)
		}
	}
	o := card.ToolCallOptions{
		Style:     cardStyle,
		NameWidth: nameWidth,
		Name:      text("callHeadRecapName"),
		Icon:      icons.BookOpenText(),
		IconColor: prefs.colorForCategory(c.Theme(), "system"),
	}
	if running {
		o.Busy, o.HideStatusText = true, true
		o.Summary = text("callRecapGenerating")
		o.Status = text("callBusy")
	} else if m.recap != nil && strings.TrimSpace(m.recap.Summary) != "" {
		o.Succeeded = true
		o.Summary, o.ExpandedSummary = m.recap.Summary, m.Provider
		o.Status = text("callDone")
		o.Elapsed = toolCallElapsed(interval)
		o.Detail = func() {
			t := c.Theme()
			ui.Text(c, m.recap.Summary).FillWidth().MinWidth(0).FontSize(14).LineHeight(1.5).Selectable().PreserveSpaces()
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).Padding(6, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(t.Border.Alpha(.34)).Children(func() {
				if strings.TrimSpace(m.recap.Next) != "" {
					ui.Row(c).Padding(1.5, 6).Radius(4).Background(t.Focus.Alpha(.13)).Border(1, t.Focus.Alpha(.24)).Shrink(0).Children(func() {
						ui.Text(c, "Next").FontSize(11).FontWeight(600).TextColor(t.Focus.Mix(t.Text, .32))
					})
					ui.Text(c, m.recap.Next).MinWidth(0).Grow(1).FontSize(13).Selectable().PreserveSpaces()
				} else {
					ui.Box(c).Grow(1)
				}
				label := text("callRecapReplay")
				button.IconButton(c.Key("replay"), label, icons.RotateCcw(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).
					Shrink(0).Size(26, 26).Tooltip(label).OnClick(func() { d.recapRestart = true })
			})
		}
	} else {
		o.Summary = text("callRecapMissing")
		o.Status = text("callDone")
		o.Succeeded = true
	}
	d.renderContextGroup(c, "recap", prefs, o, func() {
		card.Recap(c.Key("story-recap"), &d.recapState, o)
	})
}
