package gallery

import (
	_ "embed"
	"encoding/json"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
)

//
//go:embed recordings/tool-session.json
var toolSessionJSON []byte

type sessionEntry struct {
	Line      int
	Turn      string `json:"turn_id"`
	Started   *int64 `json:"started_at_ms"`
	Completed *int64 `json:"completed_at_ms"`
	Item      sessionItem
}

type sessionItem struct {
	ID, Type, Status string
	Command          []string
	Parsed           []struct{ Type, Path, Query string } `json:"parsed_cmd"`
	Output           string                               `json:"aggregated_output"`
	Exit             *int                                 `json:"exit_code"`
	Duration         *struct{ Secs, Nanos int64 }
	Changes          map[string]struct {
		Type, Content string
		Diff          string `json:"unified_diff"`
		MovePath      string `json:"move_path"`
	}
	Stdout, Stderr string
	Summary        []string `json:"summary_text"`
	Content        []struct{ Text string }
}

var toolSession = func() []sessionEntry {
	var entries []sessionEntry
	if err := json.Unmarshal(toolSessionJSON, &entries); err != nil {
		panic(err)
	}
	return entries
}()

type sessionRowState struct {
	open   bool
	blocks map[string]*codeblock.CodeBlockState
}

func (s *sessionRowState) block(c *ui.Context, key, title, language, value string) {
	if s.blocks == nil {
		s.blocks = make(map[string]*codeblock.CodeBlockState)
	}
	state := s.blocks[key]
	if state == nil {
		state = &codeblock.CodeBlockState{}
		s.blocks[key] = state
	}
	codeblock.CodeBlock(c.Key(key), state, value, codeblock.CodeBlockOptions{
		Title: title, Label: title, Language: language, Copy: true, MaxHeight: 240,
	})
}

func (i *sessionItem) shellCommand() string {
	if len(i.Command) == 3 && (i.Command[1] == "-c" || i.Command[1] == "-lc") {
		return i.Command[2]
	}
	return strings.Join(i.Command, " ")
}

func (entry *sessionEntry) header(locale string) card.ToolCallOptions {
	i := &entry.Item
	text := func(k string) string { return galleryText(locale, k) }
	o := card.ToolCallOptions{Name: text("callCommand"), Icon: icons.Terminal(), Status: text("callDone"), Succeeded: i.Status == "completed"}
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
	case "FileChange":
		paths := slices.Sorted(maps.Keys(i.Changes))
		o.Name, o.Icon = text("callHeadEditName"), icons.FilePenLine()
		if len(paths) == 1 {
			o.Summary = paths[0]
		}
		if len(paths) > 1 {
			o.Summary = galleryText(locale, "callSessionFiles", map[string]any{"file": paths[0], "count": len(paths)})
		}
	case "Reasoning":
		o.Name, o.Icon, o.Status = text("callHeadApproachName"), icons.Sparkles(), text("callHeadApproachStatus")
		if len(i.Summary) > 0 {
			o.Summary = strings.TrimSpace(strings.Trim(i.Summary[0], "*"))
		}
	}
	if i.Status == "failed" || (i.Exit != nil && *i.Exit != 0) {
		o.Succeeded, o.Failed, o.StatusIcon, o.Status = false, true, icons.CircleAlert(), text("callSessionFailure")
		if i.Exit != nil {
			o.Status = galleryText(locale, "callSessionExit", map[string]any{"code": *i.Exit})
		}
	}
	return o
}

func (i *sessionItem) detail(c *ui.Context, row *sessionRowState) {
	text := func(k string) string { return galleryText(c.Locale(), k) }
	switch i.Type {
	case "CommandExecution":
		row.block(c, "cmd", text("callSessionCommand"), "sh", i.shellCommand())
		row.block(c, "out", text("callSessionOutput"), "", i.Output)
	case "FileChange":
		for _, path := range slices.Sorted(maps.Keys(i.Changes)) {
			change := i.Changes[path]
			title, body, lang := path, change.Diff, "diff"
			if change.MovePath != "" {
				title += " → " + change.MovePath
			}
			if change.Type != "update" {
				body, lang = change.Content, ""
			}
			row.block(c, path, title, lang, body)
		}
		if i.Stdout != "" {
			row.block(c, "stdout", text("callSessionReceipt"), "", i.Stdout)
		}
		if i.Stderr != "" {
			row.block(c, "stderr", "stderr", "", i.Stderr)
		}
	case "Reasoning":
		for _, s := range i.Summary {
			ui.Text(c, strings.Trim(strings.TrimSpace(s), "*")).FontSize(13)
		}
	}
}

func (d *toolCallDemo) renderSession(c *ui.Context) {
	if d.replay == nil {
		d.replay = make(map[string]*sessionRowState)
	}
	var width float32
	for _, key := range []string{"callTraceRead", "callTraceSearch", "callCommand", "callHeadListName", "callHeadEditName", "callHeadApproachName"} {
		w, _ := c.MeasureText(0, ui.Span{Text: galleryText(c.Locale(), key), Font: c.Theme().Font, Size: 13, Weight: 600})
		width = max(width, float32(math.Ceil(float64(w))))
	}
	ui.Column(c).FillWidth().MinWidth(0).Padding(16).Gap(5).Children(func() {
		for _, entry := range toolSession {
			i := &entry.Item
			if i.Type == "AgentMessage" {
				for _, part := range i.Content {
					ui.Text(c, strings.TrimSpace(part.Text)).FontSize(15).LineHeight(1.5).Padding(8, 0, 4)
				}
				continue
			}
			row := d.replay[i.ID]
			if row == nil {
				row = &sessionRowState{}
				d.replay[i.ID] = row
			}
			o := entry.header(c.Locale())
			o.NameWidth = width
			o.Detail = func() { i.detail(c, row) }
			card.ToolCall(c.Key(i.ID), &row.open, o)
		}
	})
}
