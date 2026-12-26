package gallery

import (
	_ "embed"
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/toolcall"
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
	sort.Slice(index.paths, func(i, j int) bool {
		a, b := index.paths[i], index.paths[j]
		if edits[a.ID] != edits[b.ID] {
			return edits[b.ID] < edits[a.ID]
		}
		return a.ID < b.ID
	})
	return index
}()

type fileHistoryReader struct {
	path, query *ui.Signal[string]
	group       toolcall.GroupState
	rows        map[string]*sessionRowState
}

func (d *fileHistoryReader) render(prefs *toolCallIconSettings) {
	c := ui.Current()
	if d.path == nil {
		d.path = ui.NewSignal(menuFiles.paths[0].ID)
		d.query = ui.NewSignal("")
	}
	if d.rows == nil {
		d.rows = make(map[string]*sessionRowState)
	}
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(780), s.MinWidth(0), s.Gap(8)).Children(func() {
		ui.Text(liveGallery("callFileScope", map[string]any{"files": len(menuFiles.paths), "reads": menuFiles.readCalls, "edits": menuFiles.editCalls})).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		picker.Select(d.path, menuFiles.paths, picker.SelectOptions{Label: liveGallery("callFileSelect"), Query: d.query})
		type fileHistoryKey struct {
			path, locale string
		}
		ui.DynamicOn(func() fileHistoryKey { return fileHistoryKey{d.path.Get(), c.Locale()} }, func(k fileHistoryKey) {
			path, locale := k.path, k.locale
			text := func(key string, args ...map[string]any) string { return galleryText(locale, key, args...) }
			indices := menuFiles.byPath[path]
			var totals groupCounts
			var edits int
			for _, n := range indices {
				event := menuFiles.events[n]
				totals.add(&sessionItem{Type: "CommandExecution", Status: event.Status, Exit: event.Exit})
				if _, ok := event.Changes[path]; ok {
					edits++
				}
			}
			filters := []toolcall.GroupFilter{{ID: "read", Label: text("callGroupFilter_read"), Count: len(indices) - edits}, {ID: "edit", Label: text("callGroupFilter_edit"), Count: edits}}
			head, failures := totals.header(locale, true, prefs)
			head.Name, head.Icon = prop.Str(text("callFileTimeline")), icons.History()
			prefs.mountToolGroup("read", &d.group, toolcall.GroupOptions{
				Header:      head,
				FailureText: prop.Str(failures),
				Filters:     func() []toolcall.GroupFilter { return filters }, FilterLabel: prop.Str(text("callGroupCategories")), MoreLabel: prop.Str(text("callGroupMore")), Rows: func() {
					width := sessionToolNameWidth(locale)
					for _, n := range indices {
						event := &menuFiles.events[n]
						change, edited := event.Changes[path]
						category := "read"
						if edited {
							category = "edit"
						}
						ui.Show(func() bool { return d.group.Includes(event.ID, category) }, func() {
							key := path + "/" + event.ID
							row := d.rows[key]
							if row == nil {
								row = &sessionRowState{}
								d.rows[key] = row
							}
							entry := sessionEntry{Item: sessionItem{Type: "CommandExecution", Status: event.Status, Exit: event.Exit}}
							o := entry.header(locale)
							catID := "read"
							name, icon := text("callTraceRead"), icons.FileText()
							summary := text("callFilePosition", map[string]any{"turn": event.TurnNumber, "line": strconv.Itoa(event.Line)})
							o.NameWidth = width
							if edited {
								catID = "edit"
								name, icon = text("callHeadEditName"), icons.FilePenLine()
								if preview := change.preview(); preview != "" {
									summary += " · " + preview
								}
								o.Detail = func() {
									language := "diff"
									if change.Type != "update" {
										language = "go"
									}
									row.block("patch", path, language, change.Body, false)
								}
							} else {
								o.Detail = func() {
									for _, path := range event.Reads {
										ui.Text(path).Style(s.Width(s.Fill), s.MinWidth(0), s.Font(theme.TokensOf().Peek().Typography.MonoFont), s.FontSize(12))
									}
								}
							}
							o.Name, o.Icon, o.Summary = prop.Str(name), icon, prop.Str(summary)
							prefs.mountToolCall(catID, toolOpen(&row.open), o)
						})
					}
				},
			})
		})
	})
}
