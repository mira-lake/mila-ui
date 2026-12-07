package gallery

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Only structured reads and patches touching the menu's Go sources are
// included. Their relative paths and source positions span the original turns.
//
//go:embed recordings/menu-file-history.json
var menuFileHistoryJSON []byte

type recordedFileEvent struct {
	ID, Turn, Status string
	Exit             *int
	Line, TurnNumber int
	Reads            []string
	Changes          map[string]filePatch
}

type filePatch struct{ Type, Body string }

// Preview one changed source line. The expanded block keeps the complete patch.
func (p filePatch) preview() string {
	var removed string
	for line := range strings.SplitSeq(p.Body, "\n") {
		if p.Type == "update" {
			if strings.HasPrefix(line, "-") && removed == "" {
				removed = strings.TrimSpace(line[1:])
			}
			if !strings.HasPrefix(line, "+") {
				continue
			}
			line = line[1:]
		}
		if source := strings.TrimSpace(line); source != "" {
			return source
		}
	}
	return removed
}

type fileHistoryIndex struct {
	events               []recordedFileEvent
	paths                []picker.SelectOption
	byPath               map[string][]int
	readCalls, editCalls int
}

var menuFiles = func() fileHistoryIndex {
	index := fileHistoryIndex{byPath: map[string][]int{}}
	if err := json.Unmarshal(menuFileHistoryJSON, &index.events); err != nil {
		panic(err)
	}
	edits := map[string]int{}
	for n, event := range index.events {
		if len(event.Reads) > 0 {
			index.readCalls++
		}
		if len(event.Changes) > 0 {
			index.editCalls++
		}
		for _, path := range event.Reads {
			index.byPath[path] = append(index.byPath[path], n)
		}
		for path := range event.Changes {
			index.byPath[path] = append(index.byPath[path], n)
			edits[path]++
		}
	}
	for path := range index.byPath {
		index.paths = append(index.paths, picker.SelectOption{ID: path, Label: path})
	}
	slices.SortFunc(index.paths, func(a, b picker.SelectOption) int {
		if n := cmp.Compare(edits[b.ID], edits[a.ID]); n != 0 {
			return n
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return index
}()

type fileHistoryReader struct {
	path, query string
	group       card.ToolGroupState
	rows        map[string]*sessionRowState
}

func (d *fileHistoryReader) render(c *ui.Context, prefs *toolCallIconSettings) {
	if d.path == "" {
		d.path = menuFiles.paths[0].ID
	}
	if d.rows == nil {
		d.rows = make(map[string]*sessionRowState)
	}
	text := func(key string, args ...map[string]any) string { return galleryText(c.Locale(), key, args...) }
	ui.Column(c).FillWidth().MaxWidth(780).MinWidth(0).Gap(8).Children(func() {
		ui.Text(c, text("callFileScope", map[string]any{"files": len(menuFiles.paths), "reads": menuFiles.readCalls, "edits": menuFiles.editCalls})).FontSize(12).TextColor(c.Theme().TextMuted)
		picker.Select(c.Key("file"), &d.path, menuFiles.paths, picker.SelectOptions{Label: text("callFileSelect"), Query: &d.query})
		indices := menuFiles.byPath[d.path]
		var totals groupCounts
		var edits int
		for _, n := range indices {
			event := menuFiles.events[n]
			totals.add(&sessionItem{Type: "CommandExecution", Status: event.Status, Exit: event.Exit})
			if _, ok := event.Changes[d.path]; ok {
				edits++
			}
		}
		filters := []card.ToolGroupFilter{{ID: "read", Label: text("callGroupFilter_read"), Count: len(indices) - edits}, {ID: "edit", Label: text("callGroupFilter_edit"), Count: edits}}
		head, failures := totals.header(c, true, prefs)
		head.Name, head.Icon, head.IconColor = text("callFileTimeline"), icons.History(), prefs.colorForCategory(c, "read")
		card.ToolGroup(c.Key("history"), &d.group, card.ToolGroupOptions{
			Style:  prefs.selectedGroupStyle(),
			Header: head, FailureText: failures,
			Filters: filters, FilterLabel: text("callGroupCategories"), MoreLabel: text("callGroupMore"), Rows: func() {
				width := sessionToolNameWidth(c)
				for _, n := range indices {
					event := &menuFiles.events[n]
					change, edited := event.Changes[d.path]
					category := "read"
					if edited {
						category = "edit"
					}
					if !d.group.Includes(event.ID, category) {
						continue
					}
					key := d.path + "/" + event.ID
					row := d.rows[key]
					if row == nil {
						row = &sessionRowState{}
						d.rows[key] = row
					}
					entry := sessionEntry{Item: sessionItem{Type: "CommandExecution", Status: event.Status, Exit: event.Exit}}
					o := entry.header(c.Locale())
					o.Style = prefs.selectedCardStyle()
					o.Name, o.Icon, o.IconColor, o.NameWidth = text("callTraceRead"), icons.FileText(), prefs.colorForCategory(c, "read"), width
					o.Summary = text("callFilePosition", map[string]any{"turn": event.TurnNumber, "line": strconv.Itoa(event.Line)})
					if edited {
						o.Name, o.Icon, o.IconColor = text("callHeadEditName"), icons.FilePenLine(), prefs.colorForCategory(c, "edit")
						if preview := change.preview(); preview != "" {
							o.Summary += " · " + preview
						}
						o.Detail = func() {
							language := "diff"
							if change.Type != "update" {
								language = "go"
							}
							row.block(c, "patch", d.path, language, change.Body, false)
						}
					} else {
						o.Detail = func() {
							for _, path := range event.Reads {
								ui.Text(c, path).FillWidth().MinWidth(0).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(12)
							}
						}
					}
					card.ToolCall(c.Key(key), &row.open, o)
				}
			},
		})
	})
}
