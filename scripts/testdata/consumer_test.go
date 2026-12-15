package consumer_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPublicComposition(t *testing.T) {
	ui.TakeTurn(t)
	value := ui.NewSignal("")
	var state editor.State // The native editor creates its buffer on first use.
	rows := ui.NewSignalFunc([]string{"Alpha", "Beta"}, nil)
	title := ui.NewSignal("Name")
	actionLabel := ui.NewSignal("Search")
	open, busy, disabled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	submitted := ""
	applied := 0
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		ui.Column().Style(style.Size(style.Fill)).Children(func() {
			input.ActionInput(value, input.ActionInputOptions{
				Input:  input.Options{Label: prop.Str("Query")},
				Action: actionLabel.Get,
				Busy:   busy.Get,
				OnSubmit: func(s string) {
					submitted = s
					busy.Set(true)
				},
			}).Key("query")
			button.Button("Apply", button.Options{}).Key("apply").Disabled(disabled).OnClick(func() {
				applied++
			})
			a := button.Button("Details", button.Options{}).Key("anchor").OnClick(func() { open.Set(!open.Peek()) })
			surface.Popover(a, open, func() {
				input.Input(value, input.Options{Label: prop.Str("Detail")}).Key("detail")
			})
			ui.DynamicOn(title.Get, func(name string) {
				columns := []ui.TableColumn{{ID: "name", Title: name, Width: 240}}
				table.Table(rows.Get, func(row string) string { return row }, columns, func(row string, _ int) {
					ui.Text(row)
				}, table.Options{Label: prop.Str("Rows"), EmptyMessage: prop.Str("No rows")}).Style(style.Height(140))
			})
			codeeditor.CodeEditor(&state, codeeditor.Options{Label: prop.Str("Source"), Height: 180, HideHeader: true, HideStatus: true}).Key("editor")
		})
	}, 640, 640)
	t.Cleanup(func() {
		tt.Close()
		for kind, issues := range map[string][]string{
			"untracked read": tt.Untracked(),
			"owned write":    tt.OwnedWrites(),
			"store write":    tt.StoreWrites(),
			"static effect":  tt.StaticEffects(),
		} {
			if len(issues) > 0 {
				t.Errorf("%s: %s", kind, issues[0])
			}
		}
	})
	if state.Buffer == nil {
		t.Fatal("zero editor state not initialized")
	}
	value.Set("snapshot")
	tt.Frame()
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	if submitted != "snapshot" || !busy.Peek() {
		t.Fatal("intent not delivered")
	}
	value.Set("new draft")
	tt.Frame()
	_ = tt.Click("Search")
	if submitted != "snapshot" {
		t.Fatal("busy resubmitted")
	}
	busy.Set(false)
	actionLabel.Set("Run query")
	tt.Frame()
	if !tt.HasText("Run query") {
		t.Fatal("direct prop.Text reader update not reflected")
	}
	if err := tt.Click("Apply"); err != nil {
		t.Fatal(err)
	}
	if applied != 1 {
		t.Fatalf("enabled button click count = %d, want 1", applied)
	}
	disabled.Set(true)
	tt.Frame()
	var disabledApply ui.AccessInfo
	var foundDisabledApply bool
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleButton && node.Name == "Apply" {
			disabledApply = node
			foundDisabledApply = true
			break
		}
	}
	if !foundDisabledApply || !disabledApply.Disabled || disabledApply.Bounds.W <= 0 || disabledApply.Bounds.H <= 0 {
		t.Fatalf("disabled Apply button missing or not disabled: found=%t info=%+v", foundDisabledApply, disabledApply)
	}
	tt.ClickAt(disabledApply.Bounds.Center())
	if applied != 1 {
		t.Fatalf("disabled button fired click (count = %d)", applied)
	}
	disabled.Set(false)
	tt.Frame()
	if err := tt.Click("Apply"); err != nil {
		t.Fatal(err)
	}
	if applied != 2 {
		t.Fatalf("re-enabled button click count = %d, want 2", applied)
	}
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	if !open.Peek() || !tt.HasText("Detail") {
		t.Fatal("popover not opened")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("escape did not dismiss")
	}
	rows.Set(nil)
	tt.Frame()
	if !tt.HasText("No rows") {
		t.Fatal("empty table absent")
	}
	rows.Set([]string{"Gamma"})
	tt.Frame()
	if !tt.HasText("Gamma") || !tt.HasText("Name") {
		t.Fatal("new rows missing from existing table")
	}
	title.Set("Renamed")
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
	ui.TakeTurn(t)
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
