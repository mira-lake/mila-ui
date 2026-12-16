package architecture_test

import (
	"errors"
	"fmt"
	"go/types"
	"image"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/filter"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/iconpicker"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/searchresults"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/spoiler"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
	"github.com/mira-lake/mila-ui/ui/toolbar"
	"github.com/mira-lake/mila-ui/ui/treetable"
	"github.com/mira-lake/mila-ui/ui/undobutton"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/meter"
	"github.com/mira-lake/mila-ui/x/quotapool"
	"github.com/mira-lake/mila-ui/x/sidebar"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

// TestPublicLifecycleNilSafeAndIdempotent verifies every public zero-argument
// Close(), Dismiss(), and Reset() method across ui/* and x/* according to its
// documented semantics: nil-receiver safety, real first-call transition, and
// appropriate repeated-call behavior.
func TestPublicLifecycleNilSafeAndIdempotent(t *testing.T) {
	seen := map[string]bool{}
	run := func(name string, fn func(t *testing.T)) {
		t.Helper()
		runLifecycleCase(t, seen, name, fn)
	}

	// --- Permanent Close() owners ---

	run("codeeditor.FileDocument.Close", func(t *testing.T) {
		(*codeeditor.FileDocument)(nil).Close()
		(*codeeditor.FileDocument)(nil).Close()

		ref := filetree.FileRef{Path: "a.go"}
		doc := codeeditor.NewFileDocument(ref)
		tok := doc.BeginRead()
		if !doc.ApplyRead(tok, codeeditor.FileSnapshot{
			Ref: ref, Version: "v1", Text: "package a\n", Kind: "code",
			Encoding: "UTF-8", State: codeeditor.FileComplete, Writable: true,
		}) {
			t.Fatal("ApplyRead setup failed")
		}
		if !doc.Editable() {
			t.Fatal("document should be editable before Close")
		}
		revBefore := doc.Revision()
		doc.Close()
		revAfter1 := doc.Revision()
		if doc.Editable() || revAfter1 <= revBefore {
			t.Fatalf("first Close did not transition state: editable=%v rev=%d->%d", doc.Editable(), revBefore, revAfter1)
		}
		doc.Close()
		if doc.Editable() || doc.Revision() != revAfter1 {
			t.Fatalf("second Close mutated state: editable=%v rev=%d (want %d)", doc.Editable(), doc.Revision(), revAfter1)
		}
	})

	run("dropzone.State.Close", func(t *testing.T) {
		(*dropzone.State)(nil).Close()
		(*dropzone.State)(nil).Close()

		s := dropzone.NewStateWithItems([]dropzone.Item{{ID: "f1", Name: "a.txt", Size: 4}})
		if s.Len() != 1 {
			t.Fatalf("setup Len=%d, want 1", s.Len())
		}
		epochBefore, verBefore := s.Epoch(), s.Version()
		s.Close()
		epoch1, ver1 := s.Epoch(), s.Version()
		if s.Len() != 0 || epoch1 <= epochBefore || ver1 <= verBefore {
			t.Fatalf("first Close did not clear/advance: len=%d epoch=%d->%d ver=%d->%d", s.Len(), epochBefore, epoch1, verBefore, ver1)
		}
		s.Close()
		if s.Len() != 0 || s.Epoch() != epoch1 || s.Version() != ver1 {
			t.Fatalf("second Close mutated state: len=%d epoch=%d (want %d) ver=%d (want %d)", s.Len(), s.Epoch(), epoch1, s.Version(), ver1)
		}
	})

	run("pathpicker.State.Close", func(t *testing.T) {
		(*pathpicker.State)(nil).Close()
		(*pathpicker.State)(nil).Close()

		s := pathpicker.NewState("/work")
		s.OpenDialog()
		s.Close()
		pathAfter1 := s.CurrentPath()
		s.Close()
		if s.CurrentPath() != pathAfter1 {
			t.Fatalf("second Close mutated CurrentPath: %q vs %q", s.CurrentPath(), pathAfter1)
		}
		if s.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "/work", Status: pathpicker.LoadReady}) {
			t.Fatal("closed pathpicker.State accepted ApplyDirectoryResult")
		}
	})

	run("status.PreferenceField.Close", func(t *testing.T) {
		(*status.PreferenceField[bool])(nil).Close()
		(*status.PreferenceField[bool])(nil).Close()

		f := &status.PreferenceField[bool]{ID: "autosave", Known: true}
		ch := f.Begin("save")
		if ch.Request == 0 || f.Closed() {
			t.Fatalf("setup Begin failed: req=%d closed=%v", ch.Request, f.Closed())
		}
		revBefore := f.Revision()
		f.Close()
		rev1 := f.Revision()
		if !f.Closed() || f.PendingRequest().Request != 0 || rev1 <= revBefore {
			t.Fatalf("first Close did not transition: closed=%v pending=%d rev=%d->%d", f.Closed(), f.PendingRequest().Request, revBefore, rev1)
		}
		f.Close()
		if !f.Closed() || f.Revision() != rev1 || f.PendingRequest().Request != 0 {
			t.Fatalf("second Close mutated state: closed=%v rev=%d (want %d)", f.Closed(), f.Revision(), rev1)
		}
	})

	run("treetable.State.Close", func(t *testing.T) {
		(*treetable.State)(nil).Close()
		(*treetable.State)(nil).Close()

		s, err := treetable.NewTreeTableState([]treetable.TreeTableRow{{ID: "r1", Label: "Row 1"}})
		if err != nil {
			t.Fatal(err)
		}
		if !s.HasSelectableRows() {
			t.Fatal("setup expected selectable row before Close")
		}
		s.Close()
		if s.HasSelectableRows() || !errors.Is(s.ReplaceRows(nil), treetable.ErrTreeTableClosed) {
			t.Fatal("first Close did not permanently close treetable.State")
		}
		s.Close()
		if s.HasSelectableRows() || s.Label("r1") != "Row 1" {
			t.Fatalf("second Close corrupted retained snapshot: selectable=%v label=%q", s.HasSelectableRows(), s.Label("r1"))
		}
	})

	run("composer.State.Close", func(t *testing.T) {
		(*composer.State)(nil).Close()
		(*composer.State)(nil).Close()

		s := composer.NewState()
		s.Text = "draft"
		s.Close()
		if s.PinAction("x") {
			t.Fatal("first Close did not block post-close mutation")
		}
		s.Close()
		if s.Text != "draft" || s.PinAction("x") {
			t.Fatalf("second Close changed readable fields or reopened state: text=%q", s.Text)
		}
	})

	run("sidebar.ArchivedSessionsState.Close", func(t *testing.T) {
		(*sidebar.ArchivedSessionsState)(nil).Close()
		(*sidebar.ArchivedSessionsState)(nil).Close()

		s := &sidebar.ArchivedSessionsState{Query: "audit", BatchMode: true}
		s.Close()
		if s.Query != "" || s.BatchMode {
			t.Fatalf("first Close did not clear fields: query=%q batch=%v", s.Query, s.BatchMode)
		}
		s.Close()
		if s.Query != "" || s.BatchMode {
			t.Fatalf("second Close mutated cleared fields: query=%q batch=%v", s.Query, s.BatchMode)
		}
	})

	// --- Transient UI Dismiss() methods ---

	run("card.ToolGroupState.Dismiss", func(t *testing.T) {
		(*card.ToolGroupState)(nil).Dismiss()
		(*card.ToolGroupState)(nil).Dismiss()

		s := card.NewToolGroupState()
		s.SetOpen(true)
		s.Dismiss()
		if !s.IsOpen() || s.Filter() != "" {
			t.Fatalf("first Dismiss altered preserved disclosure/filter state: open=%v filter=%q", s.IsOpen(), s.Filter())
		}
		s.Dismiss()
		if !s.IsOpen() || s.Filter() != "" {
			t.Fatalf("second Dismiss altered state: open=%v filter=%q", s.IsOpen(), s.Filter())
		}
	})

	run("checklist.TodoState.Dismiss", func(t *testing.T) {
		(*checklist.TodoState)(nil).Dismiss()
		(*checklist.TodoState)(nil).Dismiss()

		s := checklist.NewTodoState()
		s.SetOpen(true)
		if !s.IsOpen() {
			t.Fatal("expected open before Dismiss")
		}
		s.Dismiss()
		if s.IsOpen() {
			t.Fatal("first Dismiss did not close TodoState")
		}
		s.Dismiss()
		if s.IsOpen() {
			t.Fatal("second Dismiss reopened TodoState")
		}
	})

	run("colorpicker.State.Dismiss", func(t *testing.T) {
		(*colorpicker.State)(nil).Dismiss()
		(*colorpicker.State)(nil).Dismiss()

		s := colorpicker.NewState(true, colorpicker.FormatHex)
		s.SetOpen(true)
		if !s.Open() {
			t.Fatal("expected open before Dismiss")
		}
		s.Dismiss()
		if s.Open() || s.Clamped() {
			t.Fatalf("first Dismiss left state active: open=%v clamped=%v", s.Open(), s.Clamped())
		}
		s.Dismiss()
		if s.Open() || s.Clamped() {
			t.Fatalf("second Dismiss changed state: open=%v clamped=%v", s.Open(), s.Clamped())
		}
	})

	run("filter.State.Dismiss", func(t *testing.T) {
		(*filter.State)(nil).Dismiss()
		(*filter.State)(nil).Dismiss()

		var unmounted filter.State
		unmounted.Dismiss()
		unmounted.Dismiss()
		if unmounted.Open() {
			t.Fatal("unmounted filter.State reported Open after Dismiss")
		}

		fields := []filter.Field{{
			ID:        "status",
			Label:     "Status",
			Kind:      filter.Choice,
			Operators: []filter.Operator{{ID: "eq", Label: "is"}},
			Options:   []filter.Option{{ID: "open", Label: "Open"}},
		}}
		conds := ui.NewSignalFunc([]filter.Condition(nil), nil)
		var s filter.State
		changes := 0
		h := testkit.New(t, func() {
			filter.Editor(&s, conds, fields, filter.Options{
				OnChange: func(v []filter.Condition) { conds.Set(v); changes++ },
			})
		}, testkit.WithSize(640, 360))
		h.SetLocale("en")
		h.Frame()

		h.MustClickRole(ui.RoleButton, "Add filter")
		if !s.Open() {
			t.Fatal("expected filter.State open after clicking Add filter")
		}
		s.Dismiss()
		h.Frame()
		if s.Open() {
			t.Fatal("first Dismiss did not close filter.State menu")
		}
		s.Dismiss()
		h.Frame()
		if s.Open() || changes != 0 {
			t.Fatalf("second Dismiss mutated state: open=%v changes=%d", s.Open(), changes)
		}

		h.MustClickRole(ui.RoleButton, "Add filter")
		if !s.Open() {
			t.Fatal("filter.State not reusable after repeated Dismiss")
		}
	})

	run("floatingpanel.State.Dismiss", func(t *testing.T) {
		(*floatingpanel.State)(nil).Dismiss()
		(*floatingpanel.State)(nil).Dismiss()

		var s floatingpanel.State
		s.Open(nil)
		if !s.IsOpen() {
			t.Fatal("expected open before Dismiss")
		}
		s.Dismiss()
		if s.IsOpen() {
			t.Fatal("first Dismiss did not close floatingpanel.State")
		}
		s.Dismiss()
		if s.IsOpen() {
			t.Fatal("second Dismiss reopened floatingpanel.State")
		}
	})

	run("hovercard.Scope.Dismiss", func(t *testing.T) {
		(*hovercard.Scope)(nil).Dismiss()
		(*hovercard.Scope)(nil).Dismiss()

		var s hovercard.Scope
		s.Dismiss()
		if s.IsOpen() || s.ActiveID() != "" {
			t.Fatalf("first Dismiss left active hovercard: open=%v active=%q", s.IsOpen(), s.ActiveID())
		}
		s.Dismiss()
		if s.IsOpen() || s.ActiveID() != "" {
			t.Fatalf("second Dismiss changed state: open=%v active=%q", s.IsOpen(), s.ActiveID())
		}
	})

	run("iconpicker.State.Dismiss", func(t *testing.T) {
		(*iconpicker.State)(nil).Dismiss()
		(*iconpicker.State)(nil).Dismiss()

		s := iconpicker.NewState()
		s.Open.Set(true)
		s.Dismiss()
		if s.Open.Peek() {
			t.Fatal("first Dismiss did not clear Open")
		}
		s.Dismiss()
		if s.Open.Peek() {
			t.Fatal("second Dismiss reopened Open")
		}
	})

	run("imageviewer.State.Dismiss", func(t *testing.T) {
		(*imageviewer.State)(nil).Dismiss()
		(*imageviewer.State)(nil).Dismiss()

		var s imageviewer.State
		openReq := s.Open(imageviewer.Item{
			Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "img1"},
			Title:  "Preview",
		})
		if !s.IsOpen() || s.Request() != openReq {
			t.Fatalf("Open failed: open=%v req=%+v", s.IsOpen(), s.Request())
		}
		s.Dismiss()
		after1 := s.Request()
		if s.IsOpen() || after1.Origin != (imageviewer.Origin{}) || after1.Generation <= openReq.Generation {
			t.Fatalf("first Dismiss did not advance/clear request: open=%v req=%+v (open=%+v)", s.IsOpen(), after1, openReq)
		}
		s.Dismiss()
		if s.IsOpen() || s.Request() != after1 {
			t.Fatalf("second Dismiss mutated Request: got %+v, want %+v", s.Request(), after1)
		}
	})

	run("markdown.ImagePreview.Dismiss", func(t *testing.T) {
		(*markdown.ImagePreview)(nil).Dismiss()
		(*markdown.ImagePreview)(nil).Dismiss()

		var p markdown.ImagePreview
		openReq := p.Open(markdown.MediaItem{
			Ref:  markdown.MediaRef{Window: "w", Target: "doc", Message: "m1", Position: "0"},
			Name: "photo.png",
		})
		if !p.IsOpen() || p.Request() != openReq {
			t.Fatalf("Open failed: open=%v req=%+v", p.IsOpen(), p.Request())
		}
		p.Dismiss()
		after1 := p.Request()
		if p.IsOpen() || after1.Ref != openReq.Ref || after1.Generation <= openReq.Generation {
			t.Fatalf("first Dismiss did not preserve ref and advance generation: open=%v req=%+v (open=%+v)", p.IsOpen(), after1, openReq)
		}
		p.Dismiss()
		if p.IsOpen() || p.Request() != after1 {
			t.Fatalf("second Dismiss mutated Request: got %+v, want %+v", p.Request(), after1)
		}
	})

	run("markdowneditor.State.Dismiss", func(t *testing.T) {
		(*markdowneditor.State)(nil).Dismiss()
		(*markdowneditor.State)(nil).Dismiss()

		var s markdowneditor.State
		s.SetMarkdown("# Hello")
		s.Dismiss()
		md1 := s.Markdown()
		s.Dismiss()
		if s.Markdown() != md1 {
			t.Fatalf("second Dismiss altered Markdown content: %q vs %q", s.Markdown(), md1)
		}
	})

	run("menu.ActionMenuState.Dismiss", func(t *testing.T) {
		(*menu.ActionMenuState)(nil).Dismiss()
		(*menu.ActionMenuState)(nil).Dismiss()

		s := menu.NewActionMenuState()
		s.Open.Set(true)
		s.ContextOpen.Set(true)
		if !s.IsOpen() || !s.IsContextOpen() {
			t.Fatal("expected menus open before Dismiss")
		}
		s.Dismiss()
		if s.IsOpen() || s.IsContextOpen() {
			t.Fatalf("first Dismiss left menu open: open=%v ctx=%v", s.IsOpen(), s.IsContextOpen())
		}
		s.Dismiss()
		if s.IsOpen() || s.IsContextOpen() {
			t.Fatalf("second Dismiss reopened menu: open=%v ctx=%v", s.IsOpen(), s.IsContextOpen())
		}
	})

	run("toolbar.State.Dismiss", func(t *testing.T) {
		(*toolbar.State)(nil).Dismiss()
		(*toolbar.State)(nil).Dismiss()

		s := toolbar.NewState()
		s.SetMoreOpen(true)
		if !s.IsMoreOpen() {
			t.Fatal("expected overflow open before Dismiss")
		}
		s.Dismiss()
		if s.IsMoreOpen() {
			t.Fatal("first Dismiss did not close overflow")
		}
		s.Dismiss()
		if s.IsMoreOpen() {
			t.Fatal("second Dismiss reopened overflow")
		}
	})

	run("composer.ExecutionState.Dismiss", func(t *testing.T) {
		(*composer.ExecutionState)(nil).Dismiss()
		(*composer.ExecutionState)(nil).Dismiss()

		var s composer.ExecutionState
		s.SetOpen(true)
		s.SetQuery("model")
		s.Dismiss()
		if s.Open || s.Query != "" {
			t.Fatalf("first Dismiss did not close/clear: open=%v query=%q", s.Open, s.Query)
		}
		s.Dismiss()
		if s.Open || s.Query != "" {
			t.Fatalf("second Dismiss mutated state: open=%v query=%q", s.Open, s.Query)
		}
	})

	run("composer.GoalState.Dismiss", func(t *testing.T) {
		(*composer.GoalState)(nil).Dismiss()
		(*composer.GoalState)(nil).Dismiss()

		var s composer.GoalState
		s.SetOpen(true)
		if !s.Open {
			t.Fatal("expected GoalState open before Dismiss")
		}
		s.Dismiss()
		if s.Open {
			t.Fatal("first Dismiss did not close GoalState")
		}
		s.Dismiss()
		if s.Open {
			t.Fatal("second Dismiss reopened GoalState")
		}
	})

	run("meter.ContextCapacityState.Dismiss", func(t *testing.T) {
		(*meter.ContextCapacityState)(nil).Dismiss()
		(*meter.ContextCapacityState)(nil).Dismiss()

		var s meter.ContextCapacityState
		s.SetOpen(true)
		if !s.Open() {
			t.Fatal("expected ContextCapacityState open before Dismiss")
		}
		s.Dismiss()
		if s.Open() {
			t.Fatal("first Dismiss did not close ContextCapacityState")
		}
		s.Dismiss()
		if s.Open() {
			t.Fatal("second Dismiss reopened ContextCapacityState")
		}
	})

	run("taskmonitor.State.Dismiss", func(t *testing.T) {
		(*taskmonitor.State)(nil).Dismiss()
		(*taskmonitor.State)(nil).Dismiss()

		var s taskmonitor.State
		s.SetOpen(true)
		if !s.Open() {
			t.Fatal("expected taskmonitor.State open before Dismiss")
		}
		s.Dismiss()
		if s.Open() {
			t.Fatal("first Dismiss did not close taskmonitor.State")
		}
		s.Dismiss()
		if s.Open() {
			t.Fatal("second Dismiss reopened taskmonitor.State")
		}
	})

	run("quotapool.RailState.Dismiss", func(t *testing.T) {
		(*quotapool.RailState)(nil).Dismiss()
		(*quotapool.RailState)(nil).Dismiss()

		var s quotapool.RailState
		s.Open("pool-a")
		if s.OpenID() != "pool-a" {
			t.Fatalf("expected OpenID=pool-a, got %q", s.OpenID())
		}
		s.Dismiss()
		if s.OpenID() != "" || s.Pinned() {
			t.Fatalf("first Dismiss did not close rail popover: id=%q pinned=%v", s.OpenID(), s.Pinned())
		}
		s.Dismiss()
		if s.OpenID() != "" || s.Pinned() {
			t.Fatalf("second Dismiss changed state: id=%q pinned=%v", s.OpenID(), s.Pinned())
		}
	})

	// --- Reusable state/cache Reset() methods ---

	run("keybindings.State.Reset", func(t *testing.T) {
		(*keybindings.State)(nil).Reset()
		(*keybindings.State)(nil).Reset()

		s := keybindings.NewState()
		rowRec := s.Recorder("cmd.save")
		rowRec.Start()
		s.AddRecorder.Start()
		if !s.AddRecorder.Recording() || !rowRec.Recording() {
			t.Fatal("expected recorders active before Reset")
		}
		s.Reset()
		if s.AddRecorder.Recording() || rowRec.Recording() {
			t.Fatalf("first Reset left recorder active: add=%v row=%v", s.AddRecorder.Recording(), rowRec.Recording())
		}
		s.Reset()
		if s.AddRecorder.Recording() || rowRec.Recording() {
			t.Fatal("second Reset mutated reset state")
		}
	})

	run("markdown.FocusRailState.Reset", func(t *testing.T) {
		(*markdown.FocusRailState)(nil).Reset()
		(*markdown.FocusRailState)(nil).Reset()

		var s markdown.FocusRailState
		s.SetEnabled(true)
		s.Reset()
		_, ok1 := s.ActiveBlock()
		en1 := s.Enabled()
		s.Reset()
		_, ok2 := s.ActiveBlock()
		if ok1 || ok2 || s.Enabled() != en1 {
			t.Fatalf("FocusRailState.Reset not idempotent: ok=%v/%v enabled=%v/%v", ok1, ok2, en1, s.Enabled())
		}
	})

	run("markdown.State.Reset", func(t *testing.T) {
		(*markdown.State)(nil).Reset()
		(*markdown.State)(nil).Reset()

		var s markdown.State
		s.SetFindOpen(true)
		s.SetFindQuery("needle")
		if !s.FindOpen() {
			t.Fatal("expected FindOpen=true before Reset")
		}
		s.Reset()
		if s.FindOpen() || s.FindCount() != 0 {
			t.Fatalf("first Reset did not close find bar: open=%v count=%d", s.FindOpen(), s.FindCount())
		}
		q1 := s.FindQuery()
		s.Reset()
		if s.FindOpen() || s.FindCount() != 0 || s.FindQuery() != q1 {
			t.Fatalf("second Reset mutated markdown.State: open=%v count=%d query=%q (want %q)", s.FindOpen(), s.FindCount(), s.FindQuery(), q1)
		}
	})

	run("searchresults.State.Reset", func(t *testing.T) {
		(*searchresults.State)(nil).Reset()
		(*searchresults.State)(nil).Reset()

		var s searchresults.State
		req := s.Begin("query")
		if !s.Loading() || s.Query() != "query" {
			t.Fatalf("Begin setup failed: loading=%v query=%q", s.Loading(), s.Query())
		}
		s.Reset()
		if s.Loading() || s.Apply(req, searchresults.Batch{Complete: true}) {
			t.Fatal("first Reset did not clear loading/invalidate request")
		}
		s.Reset()
		if s.Loading() || len(s.Results()) != 0 {
			t.Fatal("second Reset mutated cleared searchresults.State")
		}
	})

	run("shortcut.RecorderState.Reset", func(t *testing.T) {
		(*shortcut.RecorderState)(nil).Reset()
		(*shortcut.RecorderState)(nil).Reset()

		var s shortcut.RecorderState
		s.Start()
		if !s.Recording() {
			t.Fatal("expected Recording=true before Reset")
		}
		s.Reset()
		if s.Recording() {
			t.Fatal("first Reset did not stop recording")
		}
		s.Reset()
		if s.Recording() {
			t.Fatal("second Reset restarted recording")
		}
	})

	run("spoiler.State.Reset", func(t *testing.T) {
		(*spoiler.State)(nil).Reset()
		(*spoiler.State)(nil).Reset()
		if (*spoiler.State)(nil).Revealed() || (*spoiler.State)(nil).PeekRevealed() {
			t.Fatal("nil spoiler.State reported Revealed=true")
		}

		s := spoiler.NewState()
		var observed []bool
		h := testkit.New(t, func() {
			ui.Watch(s.Revealed, func(v, _ bool) {
				observed = append(observed, v)
			})
			spoiler.Text(s, "secret-token", spoiler.Options{})
		}, testkit.WithSize(320, 120))
		h.Frame()

		s.SetRevealed(true)
		h.Frame()
		if !s.PeekRevealed() {
			t.Fatal("expected spoiler.State revealed before Reset")
		}
		s.Reset()
		h.Frame()
		if s.PeekRevealed() {
			t.Fatal("first Reset did not conceal spoiler.State")
		}
		countAfter1 := len(observed)
		s.Reset()
		h.Frame()
		if s.PeekRevealed() || len(observed) != countAfter1 {
			t.Fatalf("second Reset mutated state or notified subscribers: revealed=%v observed=%v (want len %d)",
				s.PeekRevealed(), observed, countAfter1)
		}

		s.SetRevealed(true)
		h.Frame()
		if !s.PeekRevealed() || len(observed) != countAfter1+1 || !observed[len(observed)-1] {
			t.Fatalf("spoiler.State not reusable or dropped subscriber after Reset: revealed=%v observed=%v",
				s.PeekRevealed(), observed)
		}
	})

	run("tableofcontents.State.Reset", func(t *testing.T) {
		(*tableofcontents.State)(nil).Reset()
		(*tableofcontents.State)(nil).Reset()

		// tableofcontents.State holds only mount-populated unexported internals;
		// mount it so Reset clears live row slots and stays reusable on remount.
		var s tableofcontents.State
		items := []tableofcontents.Item{{ID: "h1", Label: "Overview", Level: 1, Position: 0}}
		reading := tableofcontents.Reading{Y: 0, Max: 200, Height: 100}
		mounted := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Show(mounted, func() {
				tableofcontents.Navigation(&s, items, reading, tableofcontents.Options{})
			})
		}, testkit.WithSize(320, 240))
		h.Frame()
		s.Reset()
		s.Reset()
		mounted.Set(false)
		h.Frame()
		mounted.Set(true)
		h.Frame()
		if !h.HasText("Overview") {
			t.Fatal("tableofcontents.State not reusable after repeated Reset")
		}
	})

	run("undobutton.State.Reset", func(t *testing.T) {
		(*undobutton.State)(nil).Reset()
		(*undobutton.State)(nil).Reset()

		var s undobutton.State
		s.Reset()
		if s.Phase() != undobutton.Idle {
			t.Fatalf("first Reset phase=%v, want Idle", s.Phase())
		}
		s.Reset()
		if s.Phase() != undobutton.Idle {
			t.Fatalf("second Reset phase=%v, want Idle", s.Phase())
		}
	})

	run("quotapool.RailState.Reset", func(t *testing.T) {
		(*quotapool.RailState)(nil).Reset()
		(*quotapool.RailState)(nil).Reset()

		var s quotapool.RailState
		s.SetOpen("pool-a", true)
		if s.OpenID() != "pool-a" || !s.Pinned() {
			t.Fatalf("setup SetOpen failed: id=%q pinned=%v", s.OpenID(), s.Pinned())
		}
		s.Reset()
		if s.OpenID() != "" || s.Pinned() {
			t.Fatalf("first Reset left active state: id=%q pinned=%v", s.OpenID(), s.Pinned())
		}
		s.Reset()
		if s.OpenID() != "" || s.Pinned() {
			t.Fatalf("second Reset mutated cleared state: id=%q pinned=%v", s.OpenID(), s.Pinned())
		}
	})

	run("sidebar.WorkspaceFilterState.Reset", func(t *testing.T) {
		(*sidebar.WorkspaceFilterState)(nil).Reset()
		(*sidebar.WorkspaceFilterState)(nil).Reset()

		projects := []sidebar.WorkspaceProject{{
			ID:    "p1",
			Label: "Alpha",
			Sessions: []sidebar.WorkspaceSession{
				{ID: "s1", Title: "Deploy release"},
			},
		}}
		var s sidebar.WorkspaceFilterState
		s.SearchOpen = true
		s.SearchQuery = "deploy"
		s.ViewMenuOpen = true
		filtered, filtering := s.FilterProjects(projects, sidebar.WorkspacePrefs{})
		if !filtering || len(filtered) != 1 || len(s.FilterOpenOverrides) == 0 {
			t.Fatalf("setup FilterProjects failed: filtering=%v len=%d overrides=%d",
				filtering, len(filtered), len(s.FilterOpenOverrides))
		}

		s.Reset()
		if s.SearchOpen || s.SearchQuery != "" || s.ViewMenuOpen || len(s.FilterOpenOverrides) != 0 {
			t.Fatalf("first Reset left active filter state: open=%v query=%q menu=%v overrides=%d",
				s.SearchOpen, s.SearchQuery, s.ViewMenuOpen, len(s.FilterOpenOverrides))
		}
		if _, active := s.FilterProjects(projects, sidebar.WorkspacePrefs{}); active {
			t.Fatal("FilterProjects remained in filtering mode after first Reset")
		}

		s.Reset()
		if s.SearchOpen || s.SearchQuery != "" || s.ViewMenuOpen || len(s.FilterOpenOverrides) != 0 {
			t.Fatalf("second Reset mutated cleared state: open=%v query=%q menu=%v overrides=%d",
				s.SearchOpen, s.SearchQuery, s.ViewMenuOpen, len(s.FilterOpenOverrides))
		}

		s.SearchQuery = "deploy"
		if _, active := s.FilterProjects(projects, sidebar.WorkspacePrefs{}); !active {
			t.Fatal("WorkspaceFilterState not reusable after repeated Reset")
		}
	})

	run("threadpanel.ArtifactViewState.Reset", func(t *testing.T) {
		(*threadpanel.ArtifactViewState)(nil).Reset()
		(*threadpanel.ArtifactViewState)(nil).Reset()

		var s threadpanel.ArtifactViewState
		s.Markdown.SetFindOpen(true)
		s.Markdown.SetFindQuery("abc")
		if !s.Markdown.FindOpen() {
			t.Fatal("expected embedded Markdown FindOpen=true before Reset")
		}
		s.Reset()
		if s.Markdown.FindOpen() || s.Markdown.FindCount() != 0 {
			t.Fatalf("first Reset did not close embedded Markdown find bar: open=%v count=%d", s.Markdown.FindOpen(), s.Markdown.FindCount())
		}
		q1 := s.Markdown.FindQuery()
		s.Reset()
		if s.Markdown.FindOpen() || s.Markdown.FindCount() != 0 || s.Markdown.FindQuery() != q1 {
			t.Fatal("second Reset mutated cleared ArtifactViewState")
		}
	})

	run("threadpanel.ArtifactsState.Reset", func(t *testing.T) {
		(*threadpanel.ArtifactsState)(nil).Reset()
		(*threadpanel.ArtifactsState)(nil).Reset()

		// ArtifactsState.Reset clears unexported preparedCache and embedded
		// markdownState while preserving caller-owned SelectedID for remount.
		s := threadpanel.ArtifactsState{SelectedID: "a1"}
		data := ui.NewSignal(&threadpanel.ArtifactsData{
			Items: []threadpanel.Artifact{{
				ID: "a1", Title: "Plan", Kind: threadpanel.ArtifactKindDoc,
				Revisions: []threadpanel.ArtifactRevision{{ID: "r1", Content: "# Plan"}},
			}},
		})
		mounted := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Show(mounted, func() {
				threadpanel.ArtifactsPanel(&s, data, threadpanel.ArtifactsOptions{Width: 400})
			})
		}, testkit.WithSize(480, 320))
		h.Frame()
		s.Reset()
		if s.SelectedID != "a1" {
			t.Fatalf("first Reset dropped SelectedID: %q", s.SelectedID)
		}
		s.Reset()
		if s.SelectedID != "a1" {
			t.Fatalf("second Reset mutated SelectedID: %q", s.SelectedID)
		}
		mounted.Set(false)
		h.Frame()
		mounted.Set(true)
		h.Frame()
		if !h.HasText("Plan") {
			t.Fatal("ArtifactsState not reusable after repeated Reset")
		}
	})

	run("threadpanel.CollaborationState.Reset", func(t *testing.T) {
		(*threadpanel.CollaborationState)(nil).Reset()
		(*threadpanel.CollaborationState)(nil).Reset()

		var s threadpanel.CollaborationState
		s.SearchOpen = true
		s.Query = "worker"
		s.Reset()
		if s.SearchOpen || s.Query != "" {
			t.Fatalf("first Reset left search state: open=%v query=%q", s.SearchOpen, s.Query)
		}
		s.Reset()
		if s.SearchOpen || s.Query != "" {
			t.Fatalf("second Reset mutated cleared state: open=%v query=%q", s.SearchOpen, s.Query)
		}
	})

	run("threadpanel.FileViewState.Reset", func(t *testing.T) {
		(*threadpanel.FileViewState)(nil).Reset()
		(*threadpanel.FileViewState)(nil).Reset()

		var s threadpanel.FileViewState
		openReq := s.ImageViewer.Open(imageviewer.Item{Origin: imageviewer.Origin{Window: "w", Source: "f", Item: "i1"}})
		s.Reset()
		after1 := s.ImageViewer.Request()
		if s.ImageViewer.IsOpen() || after1.Generation <= openReq.Generation {
			t.Fatalf("first Reset did not dismiss embedded ImageViewer: open=%v req=%+v", s.ImageViewer.IsOpen(), after1)
		}
		s.Reset()
		if s.ImageViewer.IsOpen() || s.ImageViewer.Request() != after1 {
			t.Fatalf("second Reset mutated FileViewState ImageViewer: req=%+v (want %+v)", s.ImageViewer.Request(), after1)
		}
	})

	run("threadpanel.FilesState.Reset", func(t *testing.T) {
		(*threadpanel.FilesState)(nil).Reset()
		(*threadpanel.FilesState)(nil).Reset()

		var s threadpanel.FilesState
		openReq := s.ImageViewer.Open(imageviewer.Item{Origin: imageviewer.Origin{Window: "w", Source: "f", Item: "i2"}})
		s.Reset()
		after1 := s.ImageViewer.Request()
		if s.ImageViewer.IsOpen() || after1.Generation <= openReq.Generation {
			t.Fatalf("first Reset did not dismiss embedded ImageViewer: open=%v req=%+v", s.ImageViewer.IsOpen(), after1)
		}
		s.Reset()
		if s.ImageViewer.IsOpen() || s.ImageViewer.Request() != after1 {
			t.Fatalf("second Reset mutated FilesState ImageViewer: req=%+v (want %+v)", s.ImageViewer.Request(), after1)
		}
	})

	run("threadpanel.GitState.Reset", func(t *testing.T) {
		(*threadpanel.GitState)(nil).Reset()
		(*threadpanel.GitState)(nil).Reset()

		// GitState.Reset clears unexported actionMenu, previewDiff, and view
		// handles while preserving caller-owned SelectedSHA across remounts.
		s := threadpanel.GitState{SelectedSHA: "abc1234"}
		data := ui.NewSignal(&threadpanel.GitData{
			Branch: "main",
			Commits: []threadpanel.GitCommit{
				{SHA: "abc1234", ShortSHA: "abc1234", Subject: "Initial commit"},
			},
		})
		mounted := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Show(mounted, func() {
				threadpanel.GitPanel(&s, data, threadpanel.GitOptions{Width: 400})
			})
		}, testkit.WithSize(480, 320))
		h.Frame()
		s.Reset()
		if s.SelectedSHA != "abc1234" {
			t.Fatalf("first Reset dropped SelectedSHA: %q", s.SelectedSHA)
		}
		s.Reset()
		if s.SelectedSHA != "abc1234" {
			t.Fatalf("second Reset mutated SelectedSHA: %q", s.SelectedSHA)
		}
		mounted.Set(false)
		h.Frame()
		mounted.Set(true)
		h.Frame()
		if !h.HasText("Initial commit") {
			t.Fatal("GitState not reusable after repeated Reset")
		}
	})

	run("threadpanel.LaunchState.Reset", func(t *testing.T) {
		(*threadpanel.LaunchState)(nil).Reset()
		(*threadpanel.LaunchState)(nil).Reset()

		// LaunchState holds mount-populated unexported transition hooks and
		// measured geometry; mount LaunchCanvas so Reset executes live teardown
		// and remains reusable across repeated Reset calls.
		var s threadpanel.LaunchState
		active := ui.NewSignal(false)
		h := testkit.New(t, func() {
			threadpanel.LaunchCanvas(&s, threadpanel.LaunchCanvasOptions{
				Active: active.Get,
				Title:  func() { ui.Text("Launch Ready") },
			})
		}, testkit.WithSize(480, 320))
		h.Frame()
		active.Set(true)
		h.Frame()
		s.Reset()
		s.Reset()
		active.Set(false)
		h.Frame()
		if !h.HasText("Launch Ready") {
			t.Fatal("LaunchState not reusable after repeated Reset")
		}
	})

	// --- Viewport command Reset() aliases (not disposal or dismissal) ---

	run("imageviewer.State.Reset", func(t *testing.T) {
		(*imageviewer.State)(nil).Reset()
		(*imageviewer.State)(nil).Reset()

		// Reset is an alias for Fit that refreshes the viewport; on a closed
		// State it leaves the viewer closed and its Request untouched.
		var closed imageviewer.State
		closed.Reset()
		closed.Reset()
		if closed.IsOpen() || closed.Request() != (imageviewer.Request{}) {
			t.Fatalf("Reset on closed State mutated viewer: open=%v req=%+v", closed.IsOpen(), closed.Request())
		}

		var s imageviewer.State
		bmp := ui.NewBitmap(image.NewNRGBA(image.Rect(0, 0, 800, 600)))
		openReq := s.Open(imageviewer.Item{
			Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "img-reset"},
			Image:  bmp,
			Title:  "Viewport Reset",
		})
		h := testkit.New(t, func() {
			imageviewer.Viewer(&s, imageviewer.Options{})
		}, testkit.WithSize(480, 320))
		h.Frame()

		if !s.IsOpen() || !s.IsFitted() {
			t.Fatalf("setup expected open fitted viewer: open=%v fitted=%v", s.IsOpen(), s.IsFitted())
		}
		fitScale := s.EffectiveScale()
		s.ZoomIn()
		h.Frame()
		if s.IsFitted() || s.EffectiveScale() <= fitScale {
			t.Fatalf("ZoomIn setup did not leave fitted viewport: fitted=%v scale=%v (fit=%v)",
				s.IsFitted(), s.EffectiveScale(), fitScale)
		}

		// First Reset restores fitted stage scale and centered pan while
		// keeping the viewer open and preserving the active opening Request.
		s.Reset()
		h.Frame()
		px, py := s.Pan()
		if !s.IsOpen() || s.Request() != openReq || !s.IsFitted() || px != 0 || py != 0 || s.EffectiveScale() != fitScale {
			t.Fatalf("first Reset did not restore fitted viewport: open=%v req=%+v (want %+v) fitted=%v pan=(%v,%v) scale=%v (want %v)",
				s.IsOpen(), s.Request(), openReq, s.IsFitted(), px, py, s.EffectiveScale(), fitScale)
		}

		// Repeated Reset refreshes the viewport without dismissing or altering
		// the open Request or fitted geometry.
		s.Reset()
		h.Frame()
		px, py = s.Pan()
		if !s.IsOpen() || s.Request() != openReq || !s.IsFitted() || px != 0 || py != 0 || s.EffectiveScale() != fitScale {
			t.Fatalf("second Reset altered open viewport state: open=%v req=%+v (want %+v) fitted=%v pan=(%v,%v) scale=%v (want %v)",
				s.IsOpen(), s.Request(), openReq, s.IsFitted(), px, py, s.EffectiveScale(), fitScale)
		}
	})

	assertLifecycleCoverage(t, publicZeroArgLifecycleMethods(loadPublicUITypeIndex(t)), seen)
}

func TestPermanentCloseRejectsReuse(t *testing.T) {
	seen := map[string]bool{}
	run := func(name string, fn func(t *testing.T)) {
		t.Helper()
		runLifecycleCase(t, seen, name, fn)
	}

	run("codeeditor.FileDocument", func(t *testing.T) {
		ref := filetree.FileRef{Path: "main.go"}
		doc := codeeditor.NewFileDocument(ref)
		readTok := doc.BeginRead()
		if !doc.ApplyRead(readTok, codeeditor.FileSnapshot{
			Ref: ref, Version: "v1", Text: "package main\nfunc main() {}\n",
			Kind: "code", Encoding: "UTF-8", State: codeeditor.FileComplete, Writable: true,
		}) {
			t.Fatal("ApplyRead setup failed")
		}
		pendingRead := doc.BeginRead()
		doc.Editor.Buffer.Reset("package main\nfunc main() { _ = 1 }\n")
		saveTok, ok := doc.BeginSave()
		if !ok {
			t.Fatal("BeginSave setup failed")
		}

		doc.Close()
		doc.Close()

		if doc.Editable() {
			t.Fatal("closed FileDocument remained editable")
		}
		if tok := doc.BeginRead(); tok.Request != 0 {
			t.Fatalf("closed FileDocument accepted BeginRead: %+v", tok)
		}
		if doc.ApplyRead(pendingRead, codeeditor.FileSnapshot{Ref: ref, Version: "v2", Text: "x", State: codeeditor.FileComplete}) {
			t.Fatal("closed FileDocument accepted ApplyRead")
		}
		if _, ok := doc.BeginSave(); ok {
			t.Fatal("closed FileDocument accepted BeginSave")
		}
		if doc.ApplySave(saveTok, codeeditor.FileSaveReply{State: status.Confirmed, Version: "v2"}) {
			t.Fatal("closed FileDocument accepted ApplySave")
		}
		if doc.Discard() {
			t.Fatal("closed FileDocument accepted Discard")
		}
		revBeforeLocate := doc.Revision()
		fbBeforeLocate := doc.LocationFeedback
		if doc.Locate(codeeditor.FileLocation{Ref: ref, Version: "v1", ID: "loc-1", Line: 1, Column: 1}) {
			t.Fatal("closed FileDocument accepted Locate")
		}
		if doc.Revision() != revBeforeLocate || doc.LocationFeedback != fbBeforeLocate {
			t.Fatalf("Locate on closed FileDocument mutated revision/feedback: rev=%d->%d fb=%q->%q",
				revBeforeLocate, doc.Revision(), fbBeforeLocate, doc.LocationFeedback)
		}
	})

	run("dropzone.State", func(t *testing.T) {
		s := dropzone.NewStateWithItems([]dropzone.Item{{ID: "i1", Name: "doc.txt", Size: 8}})
		s.Close()
		s.Close()

		if added := s.AddPaths([]string{"/nonexistent.txt"}); len(added) != 0 {
			t.Fatalf("closed dropzone.State accepted AddPaths: %+v", added)
		}
		if added := s.AddCandidates([]dropzone.Candidate{{Name: "a.txt", Data: []byte("hi")}}); len(added) != 0 {
			t.Fatalf("closed dropzone.State accepted AddCandidates: %+v", added)
		}
		s.Replace([]dropzone.Item{{ID: "i2", Name: "b.txt", Size: 2}})
		s.SetError("late error")
		if s.EnqueuePaths(nil, []string{"/a.txt"}) {
			t.Fatal("closed dropzone.State accepted EnqueuePaths")
		}
		if id := s.StashSelection(); id != 0 {
			t.Fatalf("closed dropzone.State accepted StashSelection: %d", id)
		}
		if s.Len() != 0 || s.Error() != "" {
			t.Fatalf("closed dropzone.State mutated: len=%d err=%q", s.Len(), s.Error())
		}

		var el ui.Element
		h := testkit.New(t, func() {
			el = dropzone.View(s, dropzone.Options{})
		}, testkit.WithSize(400, 240))
		h.Frame()
		if el.Valid() {
			t.Fatal("closed dropzone.State must not mount View")
		}
	})

	run("pathpicker.State", func(t *testing.T) {
		s := pathpicker.NewState("/work")
		value := ui.NewSignal("/work/")
		h := testkit.New(t, func() {
			pathpicker.PathInput(value, s, pathpicker.InputOptions{})
		}, testkit.WithSize(640, 320))
		h.Frame()

		before := s.CurrentPath()
		s.Close()
		s.Close()

		// Updating external value signal on an already-mounted PathInput must not mutate CurrentPath.
		value.Set("/other/file")
		h.Frame()
		h.Frame()

		s.SetPath("/other")
		s.Navigate("/other", func(pathpicker.LoadRequest) {
			t.Fatal("closed pathpicker.State must not trigger Navigate load")
		})
		s.Refresh(func(pathpicker.LoadRequest) {
			t.Fatal("closed pathpicker.State must not trigger Refresh load")
		})
		if got := s.CurrentPath(); got != before {
			t.Fatalf("closed pathpicker.State mutated path from %q to %q", before, got)
		}

		var browserEl, inputEl, dialogEl ui.Element
		openSig := ui.NewSignal(true)
		h2 := testkit.New(t, func() {
			browserEl = pathpicker.Browser(s, pathpicker.Options{})
			inputEl = pathpicker.PathInput(value, s, pathpicker.InputOptions{})
			dialogEl = pathpicker.PathPickerDialog(openSig, s, pathpicker.DialogOptions{})
		}, testkit.WithSize(400, 240))
		h2.Frame()
		if browserEl.Valid() || inputEl.Valid() || dialogEl.Valid() {
			t.Fatalf("closed pathpicker.State mounted elements: browser=%v input=%v dialog=%v", browserEl.Valid(), inputEl.Valid(), dialogEl.Valid())
		}
	})

	run("status.PreferenceField", func(t *testing.T) {
		f := &status.PreferenceField[bool]{
			Ref:   status.PreferenceRef{Target: "app", Window: "w1", Scope: "user", Source: "local"},
			ID:    "notify",
			Known: true,
		}
		f.Edit(true)
		req := f.Begin("save")
		verBefore := f.Version

		f.Close()
		f.Close()

		if !f.Closed() {
			t.Fatal("PreferenceField not marked Closed")
		}
		f.Edit(false)
		if f.Version != verBefore || !f.Value {
			t.Fatalf("closed PreferenceField accepted Edit: ver=%d (want %d) val=%v", f.Version, verBefore, f.Value)
		}
		if late := f.Begin("save"); late.Request != 0 {
			t.Fatalf("closed PreferenceField accepted Begin: %+v", late)
		}
		if f.Receive(req.PreferenceRequest, status.Confirmed, "late", "") {
			t.Fatal("closed PreferenceField accepted late receipt")
		}
	})

	run("treetable.State", func(t *testing.T) {
		s, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
			{ID: "p1", Label: "Parent", HasChildren: true},
		})
		if err != nil {
			t.Fatal(err)
		}
		origSort := ui.SortOrder{Column: "name", Descending: false}
		origLayout := ui.TableLayout{Order: []string{"name"}}
		s.SetSort(origSort)
		s.SetLayout(origLayout)
		pending, ok := s.RequestChildren("p1")
		if !ok {
			t.Fatal("RequestChildren setup failed")
		}

		s.Close()
		s.Close()

		if !errors.Is(s.ReplaceRows(nil), treetable.ErrTreeTableClosed) {
			t.Fatal("closed treetable.State accepted ReplaceRows")
		}
		if _, ok := s.RequestChildren("p1"); ok {
			t.Fatal("closed treetable.State accepted RequestChildren")
		}
		if !errors.Is(s.ReceiveChildren(pending, nil, nil), treetable.ErrTreeTableStaleRequest) {
			t.Fatal("closed treetable.State accepted ReceiveChildren")
		}
		s.SetSort(ui.SortOrder{Column: "name", Descending: true})
		if s.Sort() != origSort {
			t.Fatalf("closed treetable.State accepted SetSort: got %+v, want %+v", s.Sort(), origSort)
		}
		s.SetLayout(ui.TableLayout{Order: []string{"other", "name"}})
		if got := s.Layout(); len(got.Order) != 1 || got.Order[0] != "name" {
			t.Fatalf("closed treetable.State accepted SetLayout: got %+v", got)
		}
		s.SetExpanded("p1", true)
		s.SetChecked("p1", true)
		s.SetAllChecked(true)
		if s.IsExpanded("p1") || s.CheckedLeafCount() != 0 {
			t.Fatalf("closed treetable.State mutated expand/check: expanded=%v checked=%d", s.IsExpanded("p1"), s.CheckedLeafCount())
		}

		colCalls := 0
		cols := func() []ui.TableColumn {
			colCalls++
			return []ui.TableColumn{{ID: "name", Title: "Name"}}
		}
		var tableEl, collEl ui.Element
		h := testkit.New(t, func() {
			tableEl = treetable.TreeTable(s, cols, nil, treetable.Options{})
			collEl = treetable.CollectionView(s, cols, nil, treetable.CollectionOptions{})
		}, testkit.WithSize(400, 240))
		h.Frame()
		if tableEl.Valid() || collEl.Valid() {
			t.Fatalf("closed treetable.State mounted elements: treeTable=%v collectionView=%v", tableEl.Valid(), collEl.Valid())
		}
		if colCalls != 0 {
			t.Fatalf("closed treetable.State evaluated live columns getter %d time(s), want 0", colCalls)
		}
	})

	run("composer.State", func(t *testing.T) {
		s := composer.NewState()
		s.Text = "final"
		s.Close()
		s.Close()

		s.ReplaceDraft("resurrected")
		if s.Text != "final" {
			t.Fatalf("closed composer.State mutated Text to %q", s.Text)
		}
		if blk := s.EnqueueBlock("late", nil, nil); blk.ID != "" {
			t.Fatalf("closed composer.State accepted EnqueueBlock: %+v", blk)
		}
		if s.PinAction("plan") {
			t.Fatal("closed composer.State accepted PinAction")
		}
		if s.SelectDraftSlot(1) {
			t.Fatal("closed composer.State accepted SelectDraftSlot")
		}
		var el ui.Element
		h := testkit.New(t, func() {
			el = composer.Composer(s, composer.Options{})
		}, testkit.WithSize(480, 240))
		h.Frame()
		if el.Valid() {
			t.Fatal("closed composer.State must not mount Composer")
		}
	})

	run("sidebar.ArchivedSessionsState", func(t *testing.T) {
		entries := ui.NewSignalFunc([]sidebar.ArchivedSession{
			{ID: "s1", Title: "Archived session", ProjectID: "p1", ProjectLabel: "proj", ArchivedAtOrder: 10},
		}, func(a, b []sidebar.ArchivedSession) bool { return false })
		var st sidebar.ArchivedSessionsState
		var callbacks int
		h := testkit.New(t, func() {
			sidebar.ArchivedSessionsView(&st, entries, sidebar.ArchivedSessionsOptions{
				RestoreUndo: 50 * time.Millisecond,
				OnRestore:   func([]string) { callbacks++ },
				OnDelete:    func([]string) { callbacks++ },
				OnClose:     func() { callbacks++ },
			})
		}, testkit.WithSize(800, 480))
		h.Frame()

		st.Close()
		st.Close()

		// Dynamic entries update while view stays mounted must not panic or invoke callbacks.
		entries.Set([]sidebar.ArchivedSession{
			{ID: "s2", Title: "Late update", ProjectID: "p2", ProjectLabel: "proj2", ArchivedAtOrder: 20},
		})
		h.Frame()
		h.Advance(100 * time.Millisecond)
		h.Frame()
		if callbacks != 0 {
			t.Fatalf("closed ArchivedSessionsView fired %d callbacks", callbacks)
		}

		var remount ui.Element
		h2 := testkit.New(t, func() {
			remount = sidebar.ArchivedSessionsView(&st, entries, sidebar.ArchivedSessionsOptions{})
		}, testkit.WithSize(400, 240))
		h2.Frame()
		if remount.Valid() {
			t.Fatal("closed ArchivedSessionsState must not mount ArchivedSessionsView")
		}
	})

	assertLifecycleCoverage(t, publicZeroArgCloseOwners(loadPublicUITypeIndex(t)), seen)
}

func runLifecycleCase(t *testing.T, seen map[string]bool, name string, fn func(t *testing.T)) {
	t.Helper()
	if fn == nil {
		t.Errorf("lifecycle test %q has nil body", name)
		return
	}
	if seen[name] {
		t.Errorf("duplicate lifecycle test %q", name)
		return
	}
	seen[name] = true
	t.Run(name, fn)
}

func publicZeroArgLifecycleMethods(idx *publicUITypeIndex) map[string]bool {
	out := map[string]bool{}
	for _, rel := range sortedMapKeys(idx.byPath) {
		pkg := idx.byPath[rel]
		prefix := pkg.Name()
		if len(idx.byName[prefix]) > 1 {
			prefix = rel
		}
		scope := pkg.Scope()
		for _, name := range scope.Names() {
			tn, ok := scope.Lookup(name).(*types.TypeName)
			if !ok || !tn.Exported() || tn.IsAlias() || types.IsInterface(tn.Type()) {
				continue
			}
			for _, verb := range []string{"Close", "Dismiss", "Reset"} {
				obj, _, _ := types.LookupFieldOrMethod(tn.Type(), true, pkg, verb)
				fn, ok := obj.(*types.Func)
				if !ok || !fn.Exported() || fn.Pkg() != pkg || fn.Signature().Params().Len() != 0 {
					continue
				}
				recv := fn.Signature().Recv()
				if recv == nil {
					continue
				}
				if named, ok := unwrapExportedType(recv.Type()).(*types.Named); ok && named.Obj() != tn && named.Obj().Exported() {
					continue
				}
				out[prefix+"."+name+"."+verb] = true
			}
		}
	}
	return out
}

func publicZeroArgCloseOwners(idx *publicUITypeIndex) map[string]bool {
	out := map[string]bool{}
	for key := range publicZeroArgLifecycleMethods(idx) {
		if owner, ok := strings.CutSuffix(key, ".Close"); ok {
			out[owner] = true
		}
	}
	return out
}

func diffLifecycleCoverage(want, got map[string]bool) []string {
	var errs []string
	for k := range want {
		if !got[k] {
			errs = append(errs, fmt.Sprintf("uncovered public zero-arg lifecycle method %s", k))
		}
	}
	for k := range got {
		if !want[k] {
			errs = append(errs, fmt.Sprintf("stale lifecycle test %s (no matching public zero-arg method)", k))
		}
	}
	slices.Sort(errs)
	return errs
}

func assertLifecycleCoverage(t *testing.T, want, got map[string]bool) {
	t.Helper()
	for _, msg := range diffLifecycleCoverage(want, got) {
		t.Error(msg)
	}
}

func TestLifecycleCoverageReportsDrift(t *testing.T) {
	want := publicZeroArgLifecycleMethods(loadPublicUITypeIndex(t))
	if len(want) == 0 {
		t.Fatal("expected public zero-arg lifecycle methods")
	}
	missing := maps.Clone(want)
	delete(missing, "filter.State.Dismiss")
	if errs := diffLifecycleCoverage(want, missing); len(errs) != 1 || !strings.Contains(errs[0], "uncovered") {
		t.Fatalf("missing owner check: got %v", errs)
	}
	stale := maps.Clone(want)
	stale["ghost.State.Close"] = true
	if errs := diffLifecycleCoverage(want, stale); len(errs) != 1 || !strings.Contains(errs[0], "stale") {
		t.Fatalf("stale owner check: got %v", errs)
	}
	if want["annotation.State.Reset"] || want["notification.State.Dismiss"] {
		t.Fatal("parameterized Reset/Dismiss should not appear in zero-arg lifecycle set")
	}
}
