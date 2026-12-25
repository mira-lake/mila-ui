package gallery

import (
	_ "embed"
	"encoding/json"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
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

func (i *sessionItem) sortedChangePaths() []string {
	if i == nil || len(i.Changes) == 0 {
		return nil
	}
	paths := make([]string, 0, len(i.Changes))
	for path := range i.Changes {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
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
	open   *ui.Signal[bool]
	blocks map[string]*codeblock.State
	reader *markdown.State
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
func (s *sessionRowState) reasoning(source string, streaming bool) {
	s.reasoningStream(func() string { return source }, func() bool { return streaming })
}

func (s *sessionRowState) reasoningStream(source func() string, streaming func() bool) {
	if s.reader == nil {
		s.reader = &markdown.State{}
	}
	ui.Show(func() bool { return source() != "" }, func() {
		ui.ScrollView().Key("summary").Style(style.Width(style.Fill), style.MinWidth(0), style.MaxHeight(300)).TrackScroll(s.reader.Scroll()).Children(func() {
			markdown.Reader(s.reader, source, markdown.MarkdownReaderOptions{
				Label: liveGallery("callHeadApproachName"), HideHeader: true, BodySize: 13, Streaming: streaming,
			})
		})
	})
}

// A command keeps its two editors while output arrives. Only a change
// between an absent, empty and populated result changes the output slot.
func (row *sessionRowState) liveDetail(read func() sessionItem, openFile func(toolCallFileTarget)) {
	c := ui.Current()
	item := readers.UntrackValue(read)
	switch item.Type {
	case "Reasoning":
		row.reasoningStream(func() string { return localizedSessionReasoningBody(c.Locale(), read().Summary) }, func() bool { return sessionRunning(read().Status) })
	case "CommandExecution":
		row.input("cmd", "sh", item.shellCommand())
		ui.DynamicOn(func() string {
			i := read()
			switch {
			case i.Output == nil && sessionRunning(i.Status):
				return "callGroupAwaitOutput"
			case i.Output == nil:
				return "callOutputUnavailable"
			case *i.Output != "":
				return ""
			case i.Status == "completed" && (i.Exit == nil || *i.Exit == 0):
				return "callCompletedNoOutput"
			default:
				return "callSessionEmptyOutput"
			}
		}, func(notice string) {
			if notice != "" {
				toolCallNotice(liveGallery("callFeedbackBlock"), liveGallery(notice))
				return
			}
			row.sourceBlock("out", func() string {
				if v := read().Output; v != nil {
					return *v
				}
				return ""
			}, false, codeblock.Options{Title: liveGallery("callFeedbackBlock"), Language: func() string {
				v := read()
				if lang := v.readLanguage(); lang != "" {
					return lang
				}
				if v.Output == nil {
					return ""
				}
				return snapshotLanguage(*v.Output)
			}})
		})
		ui.DynamicOn(func() *int { return read().Exit }, func(exit *int) {
			if exit != nil {
				toolCallExit(*exit)
			}
		})
	default:
		item.detailWithOpener(row, openFile)
	}
}

func sessionRunning(status string) bool {
	return status == "running" || status == "inProgress" || status == "in_progress"
}

func (s *sessionRowState) input(key, language, value string) {
	s.blockText(key, liveGallery("callInputBlock"), language, value, true)
}

func (s *sessionRowState) feedback(key, language, value string) {
	s.blockText(key, liveGallery("callFeedbackBlock"), language, value, false)
}

func (s *sessionRowState) block(key, title, language, value string, wrap bool) {
	s.blockText(key, prop.Str(title), language, value, wrap)
}

func (s *sessionRowState) blockText(key string, title prop.Text, language, value string, wrap bool) {
	o := codeblock.Options{Title: title}
	if language != "" {
		o.Language = prop.Str(language)
	}
	s.renderBlock(key, value, wrap, o)
}

func (s *sessionRowState) renderBlock(key, value string, wrap bool, options codeblock.Options) {
	s.sourceBlock(key, func() string { return value }, wrap, options)
}

func (s *sessionRowState) sourceBlock(key string, source func() string, wrap bool, options codeblock.Options) {
	value := ui.Untrack(source)
	if s.blocks == nil {
		s.blocks = make(map[string]*codeblock.State)
	}
	multiline := strings.Contains(strings.TrimSuffix(value, "\n"), "\n")
	state := s.blocks[key]
	if state == nil {
		state = &codeblock.State{}
		state.SetWrap(wrap)
		state.SetLineNumbers(multiline)
		s.blocks[key] = state
	}
	if options.Language == nil {
		options.Language = func() string { return snapshotLanguage(source()) }
	}
	options.Controls, options.Copy, options.Embedded, options.MaxHeight = true, true, true, 300
	codeblock.CodeBlock(state, source, options)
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
func toolCallNotice[T, M ui.StringValue](title T, message M) {
	c := ui.Current()
	tokens := theme.TokensOf()
	edge := func() style.Color {
		if c.Theme().Dark {
			return style.Palette.Border.Alpha(.22)
		}
		return style.Palette.Border.Alpha(.28)
	}
	ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(28), style.Padding(4, 8), style.Gap(10), style.Align(style.Center), style.Background(func() style.Color { return tokens.Get().Surface.Inset }), style.BorderWidth(1), style.BorderColor(edge), style.Radius(6)).Children(func() {
		ui.Text(title).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(style.Palette.TextMuted))
		ui.Text(message).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.MinWidth(0))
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
	name := text("callCommand")
	icon := icons.Terminal()
	var summary, status, elapsedText string
	var succeeded, busy, failed, hideStatusText bool
	var statusIcon func() *ui.SVG
	var diffStats *card.ToolCallDiffStats

	if i.Status == "completed" {
		succeeded, status = true, text("callDone")
	}
	var elapsed time.Duration
	if i.Duration != nil {
		elapsed = time.Duration(i.Duration.Secs)*time.Second + time.Duration(i.Duration.Nanos)
	} else if entry.Started != nil && entry.Completed != nil {
		elapsed = time.Duration(*entry.Completed-*entry.Started) * time.Millisecond
	}
	if elapsed >= 100*time.Millisecond {
		elapsedText = toolCallElapsed(elapsed)
	} else if elapsed > 0 {
		elapsedText = "<0.1 s"
	}
	switch i.Type {
	case "CommandExecution":
		summary = strings.TrimSpace(i.shellCommand())
		// The last line of the captured shell script usually carries the operation,
		// after any environment setup. The reader always has the full command.
		if n := strings.LastIndexByte(summary, '\n'); n >= 0 {
			summary = summary[n+1:]
		}
		summary = sessionEnvPrefix.ReplaceAllString(summary, "")
		summary = strings.TrimPrefix(summary, "python3 scripts/build_job.py -- ")
		if len(i.Parsed) > 1 && i.Parsed[0].Type == "search" && i.commandCategory() == "search" {
			name, icon = text("callTraceSearch"), icons.Search()
			if query := i.Parsed[0].Query; query != "" {
				summary = query
			}
		}
		if len(i.Parsed) > 1 && i.commandCategory() == "read" {
			name, icon = text("callTraceRead"), icons.FileText()
			paths := make(map[string]bool)
			for _, p := range i.Parsed {
				paths[p.Path] = true
			}
			summary = galleryText(locale, "callSessionFiles", map[string]any{"file": i.Parsed[0].Path, "count": len(paths)})
		}
		if len(i.Parsed) == 1 {
			p := i.Parsed[0]
			switch p.Type {
			case "read":
				name, icon, summary = text("callTraceRead"), icons.FileText(), p.Path
			case "search":
				name, icon = text("callTraceSearch"), icons.Search()
				if p.Query != "" {
					summary = p.Query
				}
			case "list_files":
				name, icon = text("callHeadListName"), icons.Folder()
				if p.Path != "" {
					summary = p.Path
				}
			}
		}
	case "McpToolCall":
		name, icon, summary = text("callHeadMcpName"), icons.Plug(), i.Server+"."+i.Tool
	case "ImageView":
		name, icon, summary = text("callHeadImageViewName"), icons.Image(), i.Path
		succeeded, status = true, text("callInventoryRecorded")
	case "FileChange":
		paths := i.sortedChangePaths()
		name, icon = text("callHeadEditName"), icons.FilePenLine()
		diffStats = itemDiffStats(i)
		if len(paths) == 1 {
			summary = paths[0]
		}
		if len(paths) > 1 {
			summary = galleryText(locale, "callSessionFiles", map[string]any{"file": paths[0], "count": len(paths)})
		}
	case "Reasoning":
		hideStatusText = true
		name, icon, status = text("callHeadApproachName"), icons.Sparkles(), text("callHeadApproachStatus")
		if len(i.Summary) > 0 {
			summary = localizedSessionReasoningPlain(locale, i.Summary[0])
		}
	}
	stopped, mark := stoppedToolOutcome(i.Status)
	switch {
	case sessionRunning(i.Status):
		busy, status, hideStatusText = true, text("callBusy"), true
	case stopped != "":
		statusIcon = mark
		status, succeeded, hideStatusText = text(stopped), false, false
		if i.Exit != nil && *i.Exit != 0 {
			status += " · " + galleryText(locale, "callSessionExit", map[string]any{"code": *i.Exit})
		}
	case i.Status == "failed" || (i.Exit != nil && *i.Exit != 0):
		succeeded, failed, status, hideStatusText = false, true, text("callSessionFailure"), false
		if i.Exit != nil && *i.Exit != 0 {
			status = galleryText(locale, "callSessionExit", map[string]any{"code": *i.Exit})
		}
	}
	o := card.ToolCallOptions{
		Name:           prop.Str(name),
		Summary:        prop.Str(summary),
		Status:         prop.Str(status),
		Elapsed:        prop.Str(elapsedText),
		Icon:           icon,
		StatusIcon:     statusIcon,
		Succeeded:      prop.Flag(succeeded),
		Busy:           prop.Flag(busy),
		Failed:         prop.Flag(failed),
		HideStatusText: prop.Flag(hideStatusText),
	}
	if diffStats != nil {
		o.DiffStats = func() *card.ToolCallDiffStats { return diffStats }
	}
	return o
}

func toolCallExit(code int) {
	ui.Text(liveGallery("callSessionExit", map[string]any{"code": code})).Style(style.Font(theme.TokensOf().Peek().Typography.MonoFont), style.FontSize(11), style.TextColor(style.Palette.TextMuted))
}

func (i *sessionItem) detail(row *sessionRowState) {
	i.detailWithOpener(row, nil)
}

func (i *sessionItem) detailWithOpener(row *sessionRowState, openFile func(toolCallFileTarget)) {
	switch i.Type {
	case "CommandExecution", "Reasoning":
		row.liveDetail(func() sessionItem { return *i }, openFile)
	case "McpToolCall":
		row.input("arguments", "json", string(i.Arguments))
		row.feedback("result", "json", string(i.Result))
	case "ImageView":
		row.input("path", "", i.Path)
	case "FileChange":
		multi := len(i.Changes) > 1
		for _, path := range i.sortedChangePaths() {
			change := i.Changes[path]
			titleStr, body, lang := path, change.Diff, "diff"
			if change.MovePath != "" {
				titleStr += " → " + change.MovePath
			}
			var title prop.Text = prop.Str(titleStr)
			if change.Type == "add" {
				title = liveGallery("callSessionAdded", map[string]any{"file": path})
			}
			if change.Type == "add" || change.Type == "delete" {
				body, lang = change.Content, ""
				if l := editor.LanguageFor(path); l != nil {
					lang = l.Name
				}
			}
			opts := codeblock.Options{Title: title, Language: prop.Str(lang)}
			if multi && openFile != nil {
				src := change.Content
				if src == "" {
					src = reconstructSourceFromDiff(change.Diff)
				}
				diffBody := change.Diff
				if diffBody == "" && change.Type == "add" && change.Content != "" {
					diffBody = "+++ " + path + "\n+" + strings.ReplaceAll(strings.TrimSuffix(change.Content, "\n"), "\n", "\n+")
				}
				opts.Actions = fileCodeBlockActions(openFile, toolCallFileTarget{
					Path:     path,
					Language: fileLanguageForPath(path),
					Source:   src,
					Diff:     diffBody,
					Stats:    changeDiffStats(change.Type, change.Diff, change.Content),
				})
			}
			row.renderBlock(path, body, false, opts)
		}
		if i.Stdout != "" {
			row.feedback("stdout", "", i.Stdout)
		}
		if i.Stderr != "" {
			row.block("stderr", "stderr", "", i.Stderr, false)
		}
	}
}

// All recorded rows in a locale share one summary column, including when the
// reader filters the stage down to a single kind of activity.
func sessionToolNameWidth(locale string) float32 {
	c := ui.Current()
	var width float32
	for _, key := range []string{"callTraceRead", "callTraceSearch", "callCommand", "callHeadListName", "callHeadEditName", "callHeadApproachName", "callHeadMcpName", "callHeadImageViewName", "callHeadPermissionName"} {
		w := ui.ShapeRichText([]ui.Span{{Text: galleryText(locale, key)}}, style.Of(style.Font(ui.Untrack(c.Theme).Font), style.FontSize(13), style.FontWeight(600)), 0).Width
		width = max(width, float32(math.Ceil(float64(w))))
	}
	return width + 2
}

func (d *toolCallDemo) renderSession(entries []sessionEntry) {
	c := ui.Current()
	if d.replay == nil {
		d.replay = make(map[string]*sessionRowState)
	}
	ui.DynamicOn(c.Locale, func(locale string) {
		width := sessionToolNameWidth(locale)
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(10)).Children(func() {
			for start := 0; start < len(entries); {
				first := &entries[start].Item
				if first.Type == "AgentMessage" {
					first.renderMessage()
					start++
					continue
				}
				end := start + 1
				for end < len(entries) && entries[end].Item.Type != "AgentMessage" {
					end++
				}
				stage := entries[start:end]
				head, failure := groupHeader(locale, stage, true, &d.iconSettings)
				d.renderOverviewGroupWithCat("session/"+first.ID, "system", head, failure, func() {
					for i := range stage {
						entry := &stage[i]
						id := entry.Item.ID
						row := d.replay[id]
						if row == nil {
							row = &sessionRowState{}
							d.replay[id] = row
						}
						entry.renderRowWithFileOpener(row, width, &d.iconSettings, d.fileDrawer.openTarget)
					}
				})
				start = end
			}
		})
	})
}

func (i *sessionItem) renderMessage() ui.Element {
	message := ui.Column().Key(i.ID).Style(style.Width(style.Fill), style.MinWidth(0)).Style(style.Padding(8, 0, 4, 0))
	return message.Children(func() {
		for _, part := range i.Content {
			state := &markdown.State{}
			if key, ok := sessionMessageLocaleKeys[i.ID]; ok {
				markdown.Reader(state, liveGallery(key), markdown.MarkdownReaderOptions{HideHeader: true, BodySize: 15})
			} else {
				markdown.Reader(state, part.Text, markdown.MarkdownReaderOptions{HideHeader: true, BodySize: 15})
			}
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

func (entry *sessionEntry) iconColor(prefs *toolCallIconSettings) style.Color {
	return prefs.colorForCategory(entry.categoryID())
}

func (entry *sessionEntry) renderRowWithFileOpener(row *sessionRowState, width float32, prefs *toolCallIconSettings, openFile func(toolCallFileTarget)) ui.Element {
	return row.renderEntry(func() sessionEntry { return *entry }, width, prefs, openFile)
}
func (row *sessionRowState) renderEntry(read func() sessionEntry, width float32, prefs *toolCallIconSettings, openFile func(toolCallFileTarget)) ui.Element {
	c := ui.Current()
	snapshot := readers.UntrackValue(read)
	catID := snapshot.categoryID()
	o := toolReceipt(func() card.ToolCallOptions {
		e := read()
		return e.header(c.Locale())
	})
	o.BusyIconAccent = prefs.readBusyAccent
	o.NameWidth = width

	var dynamicOpenSummary func()
	var hasReadSource *ui.Memo[bool]
	if openFile != nil {
		switch snapshot.Item.Type {
		case "CommandExecution":
			if len(snapshot.Item.Parsed) == 1 && snapshot.Item.Parsed[0].Type == "read" && snapshot.Item.Parsed[0].Path != "" {
				path := snapshot.Item.Parsed[0].Path
				o.OpenSummaryLabel = func() string { return galleryText(c.Locale(), "callOpenFile") + " · " + path }
				hasReadSource = ui.NewMemo(func() bool {
					src := read().Item.Output
					return src != nil && *src != ""
				})
				dynamicOpenSummary = func() {
					src := ui.Untrack(func() *string { return read().Item.Output })
					if src != nil && *src != "" {
						openFile(toolCallFileTarget{Path: path, Language: fileLanguageForPath(path), Source: *src, Mode: toolCallFileViewSource})
					}
				}
			}
		case "FileChange":
			i := &snapshot.Item
			stats := itemDiffStats(i)
			paths := i.sortedChangePaths()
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
					Stats:    stats,
				}
				if src != "" {
					o.OpenSummaryLabel = func() string { return galleryText(c.Locale(), "callOpenFile") + " · " + path }
					o.OnOpenSummary = func() {
						t := target
						t.Mode = toolCallFileViewSource
						openFile(t)
					}
				}
				if diffBody != "" {
					o.TrailingAction = func() *card.ToolCallAction {
						return makeFileDiffAction(c.Locale(), path, func() {
							t := target
							t.Mode = toolCallFileViewDiff
							openFile(t)
						})
					}
				}
			} else if len(paths) > 1 {
				diffBody := combinedItemDiff(i)
				if diffBody != "" {
					o.TrailingAction = func() *card.ToolCallAction {
						locale := c.Locale()
						title := prop.ReadText(o.Summary)
						return makeFileDiffAction(locale, title, func() {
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
	}
	detail := func() { row.liveDetail(func() sessionItem { return read().Item }, openFile) }
	var hasReasoningDetail *ui.Memo[bool]
	if snapshot.Item.Type == "Reasoning" {
		hasReasoningDetail = ui.NewMemo(func() bool {
			for _, part := range read().Item.Summary {
				if strings.TrimSpace(part) != "" {
					return true
				}
			}
			return false
		})
	} else {
		o.Detail = detail
	}
	open := toolOpen(&row.open)
	if hasReadSource == nil && hasReasoningDetail == nil {
		return prefs.mountToolCall(catID, open, o)
	}
	type entryKey struct {
		chrome    toolCallChromeKey
		hasSource bool
		hasDetail bool
	}
	box := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
	box.Children(func() {
		ui.DynamicOn(func() entryKey {
			k := entryKey{chrome: prefs.readChrome(catID), hasDetail: true}
			if hasReadSource != nil {
				k.hasSource = hasReadSource.Get()
			}
			if hasReasoningDetail != nil {
				k.hasDetail = hasReasoningDetail.Get()
			}
			return k
		}, func(k entryKey) {
			cur := o
			cur.Style, cur.IconTone, cur.IconTint = k.chrome.style, k.chrome.tone, k.chrome.tint
			if hasReadSource != nil && k.hasSource {
				cur.OnOpenSummary = dynamicOpenSummary
			}
			if hasReasoningDetail != nil && k.hasDetail {
				cur.Detail = detail
			}
			card.ToolCall(open, cur)
		})
	})
	return box
}
