package gallery

import (
	_ "embed"
	"encoding/json"
	"maps"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Source lines order items within a turn and identify the stages used for replay.
//
//go:embed recordings/tool-session.json
var toolSessionJSON []byte

//go:embed recordings/menu-session.json
var menuSessionJSON []byte

//go:embed recordings/navigation-review.json
var navigationReviewJSON []byte

type sessionEntry struct {
	Line      int
	Turn      string `json:"turn_id"`
	Started   *int64 `json:"started_at_ms"`
	Completed *int64 `json:"completed_at_ms"`
	Item      sessionItem
}

type parsedSessionCommand struct{ Type, Path, Query string }

type sessionItem struct {
	ID, Type, Status, Cwd string
	Server, Tool, Path    string
	Arguments, Result     json.RawMessage
	Command               []string
	Parsed                []parsedSessionCommand `json:"parsed_cmd"`
	Output                *string                `json:"aggregated_output"`
	Exit                  *int                   `json:"exit_code"`
	Duration              *struct{ Secs, Nanos int64 }
	Changes               map[string]struct {
		Type, Content string
		Diff          string `json:"unified_diff"`
		MovePath      string `json:"move_path"`
	}
	Stdout, Stderr string
	Summary        []string `json:"summary_text"`
	Content        []struct{ Text string }
}

var (
	directorySession = readSession(toolSessionJSON)
	menuSession      = readSession(menuSessionJSON)
	navigationReview = readSession(navigationReviewJSON)
)

func readSession(data []byte) []sessionEntry {
	var entries []sessionEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		panic(err)
	}
	return entries
}

type sessionRowState struct {
	open   bool
	blocks map[string]*sessionBlock
	reader *markdown.State
}

type sessionBlock struct {
	codeblock.State
	inferredLanguage string
}

func snapshotLanguage(value string) string {
	content := strings.TrimSpace(value)
	switch {
	case looksLikeDiff(content):
		return "diff"
	case (strings.HasPrefix(content, "{") || strings.HasPrefix(content, "[")) && json.Valid([]byte(content)):
		return "json"
	}
	return ""
}

func looksLikeDiff(content string) bool {
	if strings.HasPrefix(content, "diff --git ") || strings.HasPrefix(content, "*** Begin Patch") {
		return true
	}
	hasHunk, hasChange := false, false
	for line := range strings.SplitSeq(content, "\n") {
		if strings.HasPrefix(line, "@@ -") && strings.Contains(line[4:], " @@") {
			hasHunk = true
		} else if hasHunk && (strings.HasPrefix(line, "+") || strings.HasPrefix(line, "-")) {
			hasChange = true
			break
		}
	}
	return hasHunk && hasChange
}

// Keep the reader and its scroll position with this invocation across disclosures.
func (s *sessionRowState) reasoning(c *ui.Context, source string, streaming bool) {
	if source == "" {
		return
	}
	if s.reader == nil {
		s.reader = &markdown.State{}
	}
	ui.Scroll(c.Key("summary")).FillWidth().MinWidth(0).MaxHeight(300).TrackScroll(&s.reader.Scroll).Children(func() {
		markdown.MarkdownReader(c.Key("text"), s.reader, source, markdown.MarkdownReaderOptions{
			Label: galleryText(c.Locale(), "callHeadApproachName"), HideHeader: true, BodySize: 13, Streaming: streaming,
		})
	})
}

func sessionRunning(status string) bool {
	return status == "running" || status == "inProgress" || status == "in_progress"
}

func (s *sessionRowState) input(c *ui.Context, key, language, value string) {
	s.block(c, key, galleryText(c.Locale(), "callInputBlock"), language, value, true)
}

func (s *sessionRowState) feedback(c *ui.Context, key, language, value string) {
	s.block(c, key, galleryText(c.Locale(), "callFeedbackBlock"), language, value, false)
}

func (s *sessionRowState) block(c *ui.Context, key, title, language, value string, wrap bool) {
	s.renderBlock(c, key, value, wrap, codeblock.Options{Title: title, Language: language})
}

func (s *sessionRowState) renderBlock(c *ui.Context, key, value string, wrap bool, options codeblock.Options) {
	if s.blocks == nil {
		s.blocks = make(map[string]*sessionBlock)
	}
	multiline := strings.Contains(strings.TrimSuffix(value, "\n"), "\n")
	state := s.blocks[key]
	if state == nil {
		state = &sessionBlock{}
		state.Wrap, state.LineNumbers = wrap, multiline
		s.blocks[key] = state
	}
	if state.Source() != value {
		state.inferredLanguage = snapshotLanguage(value)
	}
	if options.Language == "" {
		options.Language = state.inferredLanguage
	}
	options.Controls, options.Copy, options.Embedded, options.MaxHeight = true, true, true, 300
	codeblock.CodeBlock(c.Key(key), &state.State, value, options)
}

// A combined read has one source language only when every path agrees.
func (i *sessionItem) readLanguage() string {
	if len(i.Parsed) == 0 || i.Status != "completed" || (i.Exit != nil && *i.Exit != 0) {
		return ""
	}
	var language string
	for _, command := range i.Parsed {
		if command.Type != "read" {
			return ""
		}
		l := editor.LanguageFor(command.Path)
		if l == nil || (language != "" && l.Name != language) {
			return ""
		}
		language = l.Name
	}
	return language
}

// A receipt without a payload still occupies its place below the call.
func toolCallNotice(c *ui.Context, title, message string) {
	t := c.Theme()
	edge := t.Border.Alpha(.28)
	if t.Dark {
		edge = t.Border.Alpha(.22)
	}
	ui.Row(c).FillWidth().MinWidth(0).MinHeight(28).Padding(4, 8).Gap(10).AlignItems(ui.Center).
		Background(theme.TokensOf(c).Surface.Inset).Border(1, edge).Radius(6).Children(func() {
		ui.Text(c, title).FontSize(12).FontWeight(500).TextColor(t.TextMuted)
		ui.Text(c, message).FontSize(12).TextColor(t.TextMuted).MinWidth(0)
	})
}

func (i *sessionItem) shellCommand() string {
	if len(i.Command) == 3 && (i.Command[1] == "-c" || i.Command[1] == "-lc") {
		return i.Command[2]
	}
	return strings.Join(i.Command, " ")
}

// Ignore plain shell environment assignments in the visual summary only.
var sessionEnvPrefix = regexp.MustCompile(`^([A-Za-z_][A-Za-z_0-9]*=[^[:space:]"';|&()]+[[:blank:]]+)+`)

func (entry *sessionEntry) header(locale string) card.ToolCallOptions {
	i := &entry.Item
	text := func(k string) string { return galleryText(locale, k) }
	o := card.ToolCallOptions{Name: text("callCommand"), Icon: icons.Terminal()}
	if i.Status == "completed" {
		o.Succeeded, o.Status = true, text("callDone")
	}
	var elapsed time.Duration
	if i.Duration != nil {
		elapsed = time.Duration(i.Duration.Secs)*time.Second + time.Duration(i.Duration.Nanos)
	} else if entry.Started != nil && entry.Completed != nil {
		elapsed = time.Duration(*entry.Completed-*entry.Started) * time.Millisecond
	}
	if elapsed >= 100*time.Millisecond {
		o.Elapsed = toolCallElapsed(elapsed)
	} else if elapsed > 0 {
		o.Elapsed = "<0.1 s"
	}
	switch i.Type {
	case "CommandExecution":
		o.Summary = strings.TrimSpace(i.shellCommand())
		// The last line of the captured shell script usually carries the operation,
		// after any environment setup. The reader always has the full command.
		if n := strings.LastIndexByte(o.Summary, '\n'); n >= 0 {
			o.Summary = o.Summary[n+1:]
		}
		o.Summary = sessionEnvPrefix.ReplaceAllString(o.Summary, "")
		o.Summary = strings.TrimPrefix(o.Summary, "python3 scripts/build_job.py -- ")
		if len(i.Parsed) > 1 && i.Parsed[0].Type == "search" && i.commandCategory() == "search" {
			o.Name, o.Icon = text("callTraceSearch"), icons.Search()
			if query := i.Parsed[0].Query; query != "" {
				o.Summary = query
			}
		}
		if len(i.Parsed) > 1 && i.commandCategory() == "read" {
			o.Name, o.Icon = text("callTraceRead"), icons.FileText()
			paths := make(map[string]bool)
			for _, p := range i.Parsed {
				paths[p.Path] = true
			}
			o.Summary = galleryText(locale, "callSessionFiles", map[string]any{"file": i.Parsed[0].Path, "count": len(paths)})
		}
		if len(i.Parsed) == 1 {
			p := i.Parsed[0]
			switch p.Type {
			case "read":
				o.Name, o.Icon, o.Summary = text("callTraceRead"), icons.FileText(), p.Path
			case "search":
				o.Name, o.Icon = text("callTraceSearch"), icons.Search()
				if p.Query != "" {
					o.Summary = p.Query
				}
			case "list_files":
				o.Name, o.Icon = text("callHeadListName"), icons.Folder()
				if p.Path != "" {
					o.Summary = p.Path
				}
			}
		}
	case "McpToolCall":
		o.Name, o.Icon, o.Summary = text("callHeadMcpName"), icons.Plug(), i.Server+"."+i.Tool
	case "ImageView":
		o.Name, o.Icon, o.Summary = text("callHeadImageViewName"), icons.Image(), i.Path
		o.Succeeded, o.Status = true, text("callInventoryRecorded")
	case "FileChange":
		paths := slices.Sorted(maps.Keys(i.Changes))
		o.Name, o.Icon = text("callHeadEditName"), icons.FilePenLine()
		o.DiffStats = itemDiffStats(i)
		if len(paths) == 1 {
			o.Summary = paths[0]
		}
		if len(paths) > 1 {
			o.Summary = galleryText(locale, "callSessionFiles", map[string]any{"file": paths[0], "count": len(paths)})
		}
	case "Reasoning":
		o.HideStatusText = true
		o.Name, o.Icon, o.Status = text("callHeadApproachName"), icons.Sparkles(), text("callHeadApproachStatus")
		if len(i.Summary) > 0 {
			o.Summary = localizedSessionReasoningPlain(locale, i.Summary[0])
		}
	}
	stopped, mark := stoppedToolOutcome(i.Status)
	switch {
	case sessionRunning(i.Status):
		o.Busy, o.Status, o.HideStatusText = true, text("callBusy"), true
	case stopped != "":
		o.StatusIcon = mark()
		o.Status, o.Succeeded, o.HideStatusText = text(stopped), false, false
		if i.Exit != nil && *i.Exit != 0 {
			o.Status += " · " + galleryText(locale, "callSessionExit", map[string]any{"code": *i.Exit})
		}
	case i.Status == "failed" || (i.Exit != nil && *i.Exit != 0):
		o.Succeeded, o.Failed, o.Status, o.HideStatusText = false, true, text("callSessionFailure"), false
		if i.Exit != nil && *i.Exit != 0 {
			o.Status = galleryText(locale, "callSessionExit", map[string]any{"code": *i.Exit})
		}
	}
	return o
}

func toolCallExit(c *ui.Context, code int) {
	ui.Text(c, galleryText(c.Locale(), "callSessionExit", map[string]any{"code": code})).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(11).TextColor(c.Theme().TextMuted)
}

func (i *sessionItem) detail(c *ui.Context, row *sessionRowState) {
	i.detailWithOpener(c, row, nil)
}

func (i *sessionItem) detailWithOpener(c *ui.Context, row *sessionRowState, openFile func(toolCallFileTarget)) {
	text := func(k string) string { return galleryText(c.Locale(), k) }
	switch i.Type {
	case "CommandExecution":
		row.input(c, "cmd", "sh", i.shellCommand())
		switch {
		case i.Output == nil && sessionRunning(i.Status):
			toolCallNotice(c, text("callFeedbackBlock"), text("callGroupAwaitOutput"))
		case i.Output == nil:
			toolCallNotice(c, text("callFeedbackBlock"), text("callOutputUnavailable"))
		case *i.Output == "":
			message := "callSessionEmptyOutput"
			if i.Status == "completed" && (i.Exit == nil || *i.Exit == 0) {
				message = "callCompletedNoOutput"
			}
			toolCallNotice(c, text("callFeedbackBlock"), text(message))
		default:
			row.feedback(c, "out", i.readLanguage(), *i.Output)
		}
		if i.Exit != nil {
			toolCallExit(c, *i.Exit)
		}
	case "McpToolCall":
		row.input(c, "arguments", "json", string(i.Arguments))
		row.feedback(c, "result", "json", string(i.Result))
	case "ImageView":
		row.input(c, "path", "", i.Path)
	case "FileChange":
		multi := len(i.Changes) > 1
		for _, path := range slices.Sorted(maps.Keys(i.Changes)) {
			change := i.Changes[path]
			title, body, lang := path, change.Diff, "diff"
			if change.MovePath != "" {
				title += " → " + change.MovePath
			}
			if change.Type == "add" {
				title = galleryText(c.Locale(), "callSessionAdded", map[string]any{"file": path})
			}
			if change.Type == "add" || change.Type == "delete" {
				body, lang = change.Content, ""
				if l := editor.LanguageFor(path); l != nil {
					lang = l.Name
				}
			}
			opts := codeblock.Options{Title: title, Language: lang}
			if multi && openFile != nil {
				src := change.Content
				if src == "" {
					src = reconstructSourceFromDiff(change.Diff)
				}
				diffBody := change.Diff
				if diffBody == "" && change.Type == "add" && change.Content != "" {
					diffBody = "+++ " + path + "\n+" + strings.ReplaceAll(strings.TrimSuffix(change.Content, "\n"), "\n", "\n+")
				}
				opts.Actions = fileCodeBlockActions(c, openFile, toolCallFileTarget{
					Path:     path,
					Language: fileLanguageForPath(path),
					Source:   src,
					Diff:     diffBody,
					Stats:    changeDiffStats(change.Type, change.Diff, change.Content),
				})
			}
			row.renderBlock(c, path, body, false, opts)
		}
		if i.Stdout != "" {
			row.feedback(c, "stdout", "", i.Stdout)
		}
		if i.Stderr != "" {
			row.block(c, "stderr", "stderr", "", i.Stderr, false)
		}
	case "Reasoning":
		row.reasoning(c, localizedSessionReasoningBody(c.Locale(), i.Summary), sessionRunning(i.Status))
	}
}

// All recorded rows in a locale share one summary column, including when the
// reader filters the stage down to a single kind of activity.
func sessionToolNameWidth(c *ui.Context) float32 {
	var width float32
	for _, key := range []string{"callTraceRead", "callTraceSearch", "callCommand", "callHeadListName", "callHeadEditName", "callHeadApproachName", "callHeadMcpName", "callHeadImageViewName", "callHeadPermissionName"} {
		w, _ := c.MeasureText(0, ui.Span{Text: galleryText(c.Locale(), key), Font: c.Theme().Font, Size: 13, Weight: 600})
		width = max(width, float32(math.Ceil(float64(w))))
	}
	return width + 2
}

func (d *toolCallDemo) renderSession(c *ui.Context, entries []sessionEntry) {
	if d.replay == nil {
		d.replay = make(map[string]*sessionRowState)
	}
	width := sessionToolNameWidth(c)
	ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
		for start := 0; start < len(entries); {
			first := &entries[start].Item
			if first.Type == "AgentMessage" {
				first.renderMessage(c)
				start++
				continue
			}
			end := start + 1
			for end < len(entries) && entries[end].Item.Type != "AgentMessage" {
				end++
			}
			stage := entries[start:end]
			head, failure := groupHeader(c, stage, true, &d.iconSettings)
			d.renderOverviewGroup(c, "session/"+first.ID, head, failure, func() {
				for i := range stage {
					entry := &stage[i]
					id := entry.Item.ID
					row := d.replay[id]
					if row == nil {
						row = &sessionRowState{}
						d.replay[id] = row
					}
					entry.renderRowWithFileOpener(c, row, width, &d.iconSettings, d.fileDrawer.openTarget)
				}
			})
			start = end
		}
	})
}

func (i *sessionItem) renderMessage(c *ui.Context) ui.Element {
	message := ui.Column(c.Key(i.ID)).FillWidth().MinWidth(0).Padding(8, 0, 4)
	return message.Children(func() {
		for index, part := range i.Content {
			state := ui.Local(message, index, func() markdown.State { return markdown.State{} })
			text := localizedSessionMessage(c.Locale(), i.ID, part.Text)
			markdown.MarkdownReader(c.Key(index), state, text, markdown.MarkdownReaderOptions{HideHeader: true, BodySize: 15})
		}
	})
}

var sessionMessageLocaleKeys = map[string]string{
	"tool-session-7":  "callGroupMsg7",
	"tool-session-13": "callGroupMsg13",
	"tool-session-16": "callGroupMsg16",
}

var sessionReasoningLocaleKeys = map[string]string{
	"Checking row-mask rendering":       "callGroupThinkRowMask",
	"Waiting for gallery tests":         "callGroupThinkGalleryTests",
	"Selecting the active row":          "callGroupThinkActiveRow",
	"Measuring the visible rows":        "callGroupThinkVisibleRows",
	"Checking label contrast":           "callGroupThinkLabelContrast",
	"Checking keyboard focus":           "callGroupThinkKeyboardFocus",
	"Comparing narrow and wide layouts": "callGroupThinkLayouts",
	"Reading row bounds":                "callGroupThinkRowBounds",
	"Testing keyboard navigation":       "callGroupThinkKeyboardNav",
	"Selecting a visible item":          "callGroupThinkVisibleItem",
	"Checking the current page":         "callGroupThinkCurrentPage",
	"Restoring focus":                   "callGroupThinkRestoreFocus",
}

func localizedSessionMessage(locale, id, fallback string) string {
	if key, ok := sessionMessageLocaleKeys[id]; ok {
		return galleryText(locale, key)
	}
	return fallback
}

func localizedSessionReasoningPlain(locale, raw string) string {
	plain := strings.TrimSpace(strings.Trim(raw, "*"))
	if key, ok := sessionReasoningLocaleKeys[plain]; ok {
		return galleryText(locale, key)
	}
	return plain
}

func localizedSessionReasoningBody(locale string, parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	out := make([]string, len(parts))
	for i, part := range parts {
		plain := strings.TrimSpace(strings.Trim(part, "*"))
		if key, ok := sessionReasoningLocaleKeys[plain]; ok {
			translated := galleryText(locale, key)
			if strings.HasPrefix(part, "**") && strings.HasSuffix(part, "**") {
				out[i] = "**" + translated + "**"
			} else {
				out[i] = translated
			}
			continue
		}
		out[i] = part
	}
	return strings.Join(out, "\n\n")
}

func (entry *sessionEntry) categoryID() string {
	i := &entry.Item
	switch i.Type {
	case "CommandExecution":
		if len(i.Parsed) > 1 {
			if i.Parsed[0].Type == "search" && i.commandCategory() == "search" {
				return "search"
			}
			if i.commandCategory() == "read" {
				return "read"
			}
		}
		if len(i.Parsed) == 1 {
			switch i.Parsed[0].Type {
			case "read":
				return "read"
			case "search", "list_files":
				return "search"
			}
		}
		return "command"
	case "McpToolCall":
		return "mcp"
	case "ImageView":
		return "media"
	case "FileChange":
		return "edit"
	case "Reasoning":
		return "think"
	case "ApprovalRequest":
		return "interaction"
	default:
		return "other"
	}
}

func (entry *sessionEntry) iconColor(c *ui.Context, prefs *toolCallIconSettings) ui.Color {
	return prefs.colorForCategory(c, entry.categoryID())
}

func (entry *sessionEntry) renderRowWithFileOpener(c *ui.Context, row *sessionRowState, width float32, prefs *toolCallIconSettings, openFile func(toolCallFileTarget)) ui.Element {
	i := &entry.Item
	locale := c.Locale()
	o := entry.header(locale)
	o.Style = prefs.selectedCardStyle()
	o.NameWidth = width
	o.IconColor = entry.iconColor(c, prefs)
	o.BusyIconAccent = prefs.busyIconAccentEnabled()
	if openFile != nil {
		switch i.Type {
		case "CommandExecution":
			if len(i.Parsed) == 1 && i.Parsed[0].Type == "read" && i.Parsed[0].Path != "" && i.Output != nil && *i.Output != "" {
				path := i.Parsed[0].Path
				src := *i.Output
				o.OpenSummaryLabel = galleryText(locale, "callOpenFile") + " · " + path
				o.OnOpenSummary = func() {
					openFile(toolCallFileTarget{
						Path:     path,
						Language: fileLanguageForPath(path),
						Source:   src,
						Mode:     toolCallFileViewSource,
					})
				}
			}
		case "FileChange":
			paths := slices.Sorted(maps.Keys(i.Changes))
			if len(paths) == 1 {
				path := paths[0]
				change := i.Changes[path]
				src := change.Content
				if src == "" {
					src = reconstructSourceFromDiff(change.Diff)
				}
				diffBody := change.Diff
				if diffBody == "" && change.Type == "add" && change.Content != "" {
					diffBody = "+++ " + path + "\n+" + strings.ReplaceAll(strings.TrimSuffix(change.Content, "\n"), "\n", "\n+")
				}
				target := toolCallFileTarget{
					Path:     path,
					Language: fileLanguageForPath(path),
					Source:   src,
					Diff:     diffBody,
					Stats:    o.DiffStats,
				}
				if src != "" {
					o.OpenSummaryLabel = galleryText(locale, "callOpenFile") + " · " + path
					o.OnOpenSummary = func() {
						t := target
						t.Mode = toolCallFileViewSource
						openFile(t)
					}
				}
				if diffBody != "" {
					o.TrailingAction = makeFileDiffAction(locale, path, func() {
						t := target
						t.Mode = toolCallFileViewDiff
						openFile(t)
					})
				}
			} else if len(paths) > 1 {
				diffBody := combinedItemDiff(i)
				if diffBody != "" {
					title := o.Summary
					stats := o.DiffStats
					o.TrailingAction = makeFileDiffAction(locale, title, func() {
						openFile(toolCallFileTarget{
							Path:  title,
							Diff:  diffBody,
							Stats: stats,
							Mode:  toolCallFileViewDiff,
						})
					})
				}
			}
		}
	}
	if i.Type != "Reasoning" || slices.ContainsFunc(i.Summary, func(part string) bool { return strings.TrimSpace(part) != "" }) {
		o.Detail = func() { i.detailWithOpener(c, row, openFile) }
	}
	return card.ToolCall(c.Key(i.ID), &row.open, o)
}
