package consumer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPublicComposition(t *testing.T) {
	var value string
	var state editor.State // documented native state, initially no buffer
	var list ui.ListState
	rows := []string{"Alpha", "Beta"}
	list.Key = func(i int) any { return rows[i] }
	columns := []ui.TableColumn{{ID: "name", Title: "Name", Width: 240}}
	open, busy := false, false
	submitted := ""
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Children(func() {
			input.ActionInput(c.Key("query"), &value, input.ActionInputOptions{Input: input.InputOptions{Label: "Query"}, Action: "Search", Busy: busy, Submit: func(s string) { submitted = s; busy = true }})
			a := button.Button(c.Key("anchor"), "Details", button.ButtonOptions{}).OnClick(func() { open = !open })
			surface.Popover(c.Key("popover"), a, &open, func() { input.Input(c.Key("detail"), &value, input.InputOptions{Label: "Detail"}) })
			table.Table(c.Key("table"), &list, columns, len(rows), func(row, col int) { ui.Text(c, rows[row]) }, table.TableOptions{Label: "Rows", EmptyMessage: "No rows"}).Height(140)
			codeeditor.CodeEditor(c.Key("editor"), &state, codeeditor.CodeEditorOptions{Label: "Source", Height: 180, HideHeader: true, HideStatus: true})
		})
	}, 640, 640)
	if state.Buffer == nil {
		t.Fatal("zero editor state not initialized")
	}
	value = "snapshot"
	tt.Frame()
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	if submitted != "snapshot" || !busy {
		t.Fatal("intent not delivered")
	}
	value = "new draft"
	tt.Frame()
	_ = tt.Click("Search")
	if submitted != "snapshot" {
		t.Fatal("busy resubmitted")
	}
	busy = false
	tt.Frame()
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	if !open {
		t.Fatal("popover not opened")
	}
	tt.Key(0, ui.KeyEscape)
	if open {
		t.Fatal("escape did not dismiss")
	}
	rows = nil
	tt.Frame()
	if !tt.HasText("No rows") {
		t.Fatal("empty table absent")
	}
	rows = []string{"Gamma"}
	columns[0].Title = "Renamed"
	tt.Frame()
	if !tt.HasText("Gamma") || !tt.HasText("Renamed") {
		t.Fatal("mutable host data not reflected")
	}
	state.Buffer.Set("new code")
	tt.Frame()
	if state.Buffer.String() != "new code" {
		t.Fatal("host draft lost")
	}
}
func TestAsyncConsumerReceipts(t *testing.T) {
	ref := filetree.FileRef{Server: "server", Session: "session", Root: "/root", Source: "disk", Window: "window", Path: "/root/file"}
	d := codeeditor.NewFileDocument(ref)
	snap := codeeditor.FileSnapshot{Ref: ref, Version: "v1", Text: "original", Kind: "code", Encoding: "UTF-8", State: codeeditor.FileComplete, Writable: true}
	a := d.BeginRead()
	b := d.BeginRead()
	if d.ApplyRead(a, snap) {
		t.Fatal("old read accepted")
	}
	if !d.ApplyRead(b, snap) || !d.Editable() {
		t.Fatal("latest read not applied")
	}
	d.Editor.Buffer.Set("submitted")
	req, ok := d.BeginSave()
	if !ok {
		t.Fatal("no save")
	}
	d.Editor.Buffer.Set("newer draft")
	if !d.ApplySave(req, codeeditor.FileSaveReply{State: status.SaveUnknown}) {
		t.Fatal("unknown rejected")
	}
	if _, ok := d.BeginSave(); ok {
		t.Fatal("duplicate uncertain save")
	}
	if !d.ApplySave(req, codeeditor.FileSaveReply{State: status.Confirmed, Version: "v2"}) {
		t.Fatal("reconciliation rejected")
	}
	if d.Editor.Buffer.String() != "newer draft" || !d.Dirty() {
		t.Fatal("newer draft lost")
	}
	late := d.BeginRead()
	d.Close()
	if d.ApplyRead(late, snap) {
		t.Fatal("closed accepted")
	}
}
