package gallery

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

// The chart timeline shares the question, command approval and recap readers
// with the tool inventory. Denying the command skips its dependent rows.
//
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
	events          []narrativeEvent
	synth           []*sessionItem // think and edit rows without a recorded item
	nodes           []narrativeNode
	proseDur        []int64 // assistant typing span per event
	text            []narrativeText
	textZH          []narrativeText
	thinkPrefixes   [][][1]string
	thinkPrefixesZH [][][1]string
	deniedText      [2]narrativeText
	outputPrefixes  [][]string
	busyDur         []int64 // running span per event
	prevPlan        []int   // preceding plan snapshot per plan event, -1 when none
	turnOf          []int   // 1-based user turn per event
	endAt           int64

	question, approval int // gate event indices
	approvalGroup      string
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
		events:          doc.Events,
		synth:           make([]*sessionItem, len(doc.Events)),
		proseDur:        make([]int64, len(doc.Events)),
		text:            make([]narrativeText, len(doc.Events)),
		textZH:          make([]narrativeText, len(doc.Events)),
		thinkPrefixes:   make([][][1]string, len(doc.Events)),
		thinkPrefixesZH: make([][][1]string, len(doc.Events)),
		outputPrefixes:  make([][]string, len(doc.Events)),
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
		case "tool", "plan", "approval":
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
			s.textZH[i] = newNarrativeText(narrativeLocalizedProse("zh-Hans", e.Text))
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
					s.thinkPrefixes[i] = narrativeThinkPrefixes(reasoning)
					reasoningZH := newNarrativeText(strings.Join(narrativeLocalizedThink("zh-Hans", e.Think), "\n\n"))
					s.thinkPrefixesZH[i] = narrativeThinkPrefixes(reasoningZH)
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
		case "compaction", "recap", "question":
			closeGroup(-1)
			s.nodes = append(s.nodes, narrativeNode{kind: narrativeNodeSolo, event: i})
			switch e.Kind {
			case "compaction":
				s.compaction = i
				s.busyDur[i] = narrativeCompaction.Milliseconds()
			case "recap":
				s.recap = i
				s.busyDur[i] = e.Dur
			case "question":
				s.question = i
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
			case "approval":
				s.approval = i
				s.approvalGroup = open.id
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
	fraction time.Duration // scaled remainder below one timeline millisecond
	elapsed  int64         // compressed-timeline offset in ms
	speed    string

	recorded bool // Showing the fixed answers supplied by skipToEnd.
	answered bool
	decision string // "" pending, "approved", "denied"

	rows     map[string]*sessionRowState
	groups   map[string]*toolcall.GroupState
	approval commandApprovalReplay
	question questionReplay

	clock             toolReplayClock
	nameWidth         narrativeNameWidth
	compactionStart   time.Time
	compactionRestart bool
	compactionReading compactionDisclosure

	recap      recapReplay
	fileDrawer toolCallFileDrawer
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
	d.groups = make(map[string]*toolcall.GroupState)
	d.approval = commandApprovalReplay{}
	d.question = questionReplay{}
	d.recorded = false
	d.answered = false
	d.decision = ""
	d.elapsed = 0
	d.fraction = 0
	d.lastTick = time.Time{}
	d.compactionStart = time.Time{}
	d.compactionRestart = false
	d.compactionReading = compactionDisclosure{}
	d.recap = recapReplay{}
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
		recorded:    true,
		answered:    true,
		decision:    "approved",
	}
	d.rows = make(map[string]*sessionRowState)
	d.groups = make(map[string]*toolcall.GroupState)
	d.approval = commandApprovalReplay{outcome: "approved"}
	d.question = questionReplay{noReplay: true}
}

func (d *toolCallStoryDemo) stepClock(now time.Time, active bool) {
	if !d.playing || d.paused || !active {
		d.lastTick = time.Time{}
		return
	}
	if !d.lastTick.IsZero() && now.After(d.lastTick) {
		delta := now.Sub(d.lastTick)*time.Duration(narrativeSpeedValue(d.speed)) + d.fraction
		d.elapsed += delta.Milliseconds()
		d.fraction = delta % time.Millisecond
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

func narrativeThinkPrefixes(reasoning narrativeText) [][1]string {
	prefixes := make([][1]string, max(0, len(reasoning.ends)-1))
	for j := range prefixes {
		prefixes[j][0] = reasoning.full[:reasoning.ends[j]]
	}
	return prefixes
}

var narrativeUserLocaleKeys = map[string]string{
	"Which chart fits a sequence of response-time measurements?":       "callStoryUser0",
	"Show the median and the slowest response time together.":          "callStoryUser9",
	"Can the same dashboard show how requests are divided by outcome?": "callStoryUser32",
}

var narrativeProseLocaleKeys = map[string]string{
	"A line chart shows how values change between samples. I will check the available series and the input used by the chart.": "callStoryProse1",
	"The chart package includes line, area, bar and pie views. A sparkline can fit beside a single metric.":                    "callStoryProse2",
	"The line chart supports gaps. A missing measurement leaves an empty interval in the line.":                                "callStoryProse6",
	"Use a common time axis for the series. Readouts can then compare visible values at the same instant.":                     "callStoryProse8",
	"Two line series can share the same axis. The legend provides one visibility control for each series.":                     "callStoryProse10",
	"I will keep the samples in their original order, then check how the readout behaves when a series is hidden.":             "callStoryProse13",
	"Both series share a time axis. Selecting a point shows its timestamp and the values of the visible series.":               "callStoryProse22",
	"The interaction test now covers missing values, keyboard movement and series visibility.":                                 "callStoryProse26",
	"The line chart is ready. The highlighted sample remains selected when the window changes size.":                           "callStoryProse30",
	"A pie or donut chart can show the share of successful, failed and canceled requests.":                                     "callStoryProse33",
	"I will display the request count in the center and use the legend for selecting one outcome.":                             "callStoryProse35",
	"The donut chart shows the total request count. Select an outcome in the legend to inspect its share.":                     "callStoryProse51",
}

var narrativeThinkLocaleKeys = map[string]string{
	"Choosing a chart for ordered samples":       "callStoryThink7",
	"Reading the visible series":                 "callStoryThink16",
	"Matching the readout to the active point":   "callStoryThink18",
	"Preserving gaps in a series":                "callStoryThink20",
	"Checking the available chart methods":       "callStoryThink23",
	"Waiting for chart tests":                    "callStoryThink28",
	"Selecting an outcome":                       "callStoryThink41",
	"Sharing the active segment with the legend": "callStoryThink47",
}

var narrativePlanStepLocaleKeys = map[string]string{
	"Read the series model":    "callStoryPlanReadSeries",
	"Add the combined readout": "callStoryPlanAddReadout",
	"Run chart tests":          "callStoryPlanRunChartTests",
	"Read the slice model":     "callStoryPlanReadSlice",
	"Add the outcome legend":   "callStoryPlanAddLegend",
	"Run pie chart tests":      "callStoryPlanRunPieTests",
}

var narrativePlanNoteLocaleKeys = map[string]string{
	"Keyboard and pointer input select the same sample.": "callStoryPlanNote29",
}

var narrativeQuestionLocaleKeys = map[string]string{
	"How should the dashboard display request outcomes?": "callStoryQuestionText",
}

var narrativeQuestionOptionLocaleKeys = map[string]string{
	"Donut with a total": "callStoryQuestionOpt0",
	"Pie with a legend":  "callStoryQuestionOpt1",
}

func narrativeLocalizedProse(locale, fallback string) string {
	if key, ok := narrativeProseLocaleKeys[fallback]; ok {
		return galleryText(locale, key)
	}
	return fallback
}

func narrativeLocalizedThink(locale string, fallback []string) []string {
	if len(fallback) == 0 {
		return fallback
	}
	out := make([]string, len(fallback))
	for i, part := range fallback {
		if key, ok := narrativeThinkLocaleKeys[part]; ok {
			out[i] = galleryText(locale, key)
		} else {
			out[i] = part
		}
	}
	return out
}

func (s *narrativeScript) userText(index int, locale string) string {
	raw := s.events[index].Text
	if !strings.HasPrefix(locale, "en") {
		if key, ok := narrativeUserLocaleKeys[raw]; ok {
			return galleryText(locale, key)
		}
	}
	return raw
}

func (s *narrativeScript) prose(index int, decision, locale string) narrativeText {
	if index == s.final && decision == "denied" {
		if strings.HasPrefix(locale, "en") {
			return s.deniedText[1]
		}
		return s.deniedText[0]
	}
	if !strings.HasPrefix(locale, "en") && s.textZH[index].full != "" {
		return s.textZH[index]
	}
	return s.text[index]
}

func (s *narrativeScript) thinkSummary(index int, locale string) []string {
	if !strings.HasPrefix(locale, "en") {
		return narrativeLocalizedThink(locale, s.events[index].Think)
	}
	return s.events[index].Think
}

func (s *narrativeScript) thinkPrefixSlice(index int, locale string) [][1]string {
	if !strings.HasPrefix(locale, "en") && len(s.thinkPrefixesZH[index]) > 0 {
		return s.thinkPrefixesZH[index]
	}
	return s.thinkPrefixes[index]
}

func (s *narrativeScript) planSteps(index int, locale string) toolPlanSteps {
	raw := s.events[index].Steps
	steps := make(toolPlanSteps, len(raw))
	for i, step := range raw {
		label := step.Text
		if !strings.HasPrefix(locale, "en") {
			if key, ok := narrativePlanStepLocaleKeys[step.Text]; ok {
				label = galleryText(locale, key)
			}
		}
		steps[i] = toolPlanStep{Text: label, Status: step.Status}
	}
	return steps
}

func (s *narrativeScript) planNote(index int, locale string) string {
	note := s.events[index].Note
	if note != "" && !strings.HasPrefix(locale, "en") {
		if key, ok := narrativePlanNoteLocaleKeys[note]; ok {
			return galleryText(locale, key)
		}
	}
	return note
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

// All recorded rows in a locale share one summary column, including when a
// category filter reduces the stage to a single kind of activity.
type narrativeNameWidth struct {
	locale, font string
	width        float32
}

func (cache *narrativeNameWidth) measure(locale string) float32 {
	c := ui.Current()
	font := ui.Untrack(c.Theme).Font
	if cache.width > 0 && cache.locale == locale && cache.font == font {
		return cache.width
	}
	var width float32
	for _, key := range []string{
		"callPlanName", "callHeadApproachName", "callTraceSearch", "callTraceRead",
		"callCommand", "callHeadCompactName", "callHeadAskName", "callHeadPermissionName",
		"callHeadEditName", "callHeadRecapName", "callHeadFetchName",
	} {
		w := ui.ShapeRichText([]ui.Span{{Text: galleryText(locale, key)}}, style.Of(style.Font(font), style.FontSize(13), style.FontWeight(600)), 0).Width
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

func (d *toolCallStoryDemo) group(id string) *toolcall.GroupState {
	if d.groups == nil {
		d.groups = make(map[string]*toolcall.GroupState)
	}
	g := d.groups[id]
	if g == nil {
		g = &toolcall.GroupState{}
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
var narrativeCategoryOrder = [...]string{"approval", "question", "thought", "read", "search", "edit", "command", "web", "mcp", "plan", "media", "other"}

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
	en := strings.HasPrefix(locale, "en")
	questionText := e.Question
	answerText := e.Answer
	if !en {
		if key, ok := narrativeQuestionLocaleKeys[e.Question]; ok {
			questionText = galleryText(locale, key)
		}
		if key, ok := narrativeQuestionOptionLocaleKeys[e.Answer]; ok {
			answerText = galleryText(locale, key)
		}
	}
	options := make([]questionOption, len(e.Options))
	for i, label := range e.Options {
		display := label
		if !en {
			if key, ok := narrativeQuestionOptionLocaleKeys[label]; ok {
				display = galleryText(locale, key)
			}
		}
		options[i] = questionOption{Label: display, Description: display}
	}
	return inventoryMaterial{
		Provider: "Codex",
		Event:    "narrative-question",
		Summary:  galleryText(locale, "callStoryQuestionTopic"),
		question: &recordedQuestion{
			Question:           questionText,
			Options:            options,
			Answer:             answerText,
			Status:             "resolved",
			ResponseCapability: "live",
			IsBlocking:         true,
		},
	}
}
