package annotation_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
)

func TestSharedReaderEditorClickKeepsDraft(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Size(s.Fill)).Children(func() {
			for _, embedded := range []bool{true, false} {
				ui.Column().Style(s.Width(420)).Children(func() {
					annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: embedded})
				})
			}
		})
	}, testkit.WithSize(920, 580), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	r, ok := tt.Find("Same text.")
	if !ok || r.X >= 420 {
		t.Fatal("missing first paragraph")
	}
	tt.Press(ui.Point{X: r.X + 1, Y: r.Center().Y}, 0)
	tt.MoveTo(r.Center())
	tt.Release(r.Center())
	tt.Frame()
	tt.Type("draft")
	tt.Frame()
	if st.Draft() != "draft" {
		t.Fatalf("initial draft %q", st.Draft())
	}
	for _, n := range tt.AccessAll() {
		if n.Name == "Annotation comment" && n.Bounds.Center().X < 420 {
			tt.ClickAt(n.Bounds.Center())
			tt.Frame()
			if !st.HasSelection() || st.Draft() != "draft" {
				t.Fatalf("draft after click %q", st.Draft())
			}
			return
		}
	}
	t.Fatal("missing first editor")
}

func TestPendingSourceProtectsDraft(t *testing.T) {
	for _, source := range []string{"document", "readonly"} {
		for _, action := range []string{"collect", "cancel", "drag", "focus", "type"} {
			t.Run(source+"/"+action, func(t *testing.T) {
				d := document(t, "v1")
				var st annotation.State
				pending := ui.NewSignal(false)
				tt := testkit.New(t, func() {
					doc, _ := ui.NewAsyncSource[*annotation.Document]()
					ro, _ := ui.NewAsyncSource[bool]()
					ui.Column().Style(s.Width(420)).Children(func() {
						ui.Button("Outside")
						annotation.Reader(&st, func() *annotation.Document {
							if pending.Get() && source == "document" {
								return doc.Get()
							}
							return d
						}, annotation.ReaderOptions{Embedded: true, ReadOnly: func() bool { return pending.Get() && source == "readonly" && ro.Get() }})
					})
				}, testkit.WithSize(460, 600), testkit.WithReduceMotion(true))
				tt.SetLocale("en")
				tt.Frame()
				if err := st.Select(d, selected("first", 0, 4)); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				tt.Type("draft")
				if st.Draft() != "draft" {
					t.Fatal("missing draft")
				}
				if action == "focus" {
					if err := tt.Click("Outside"); err != nil {
						t.Fatal(err)
					}
				}
				pending.Set(true)
				tt.Frame()
				switch action {
				case "type":
					tt.Type("overwrite")
				case "collect":
					tt.Key(ui.Ctrl, ui.KeyEnter)
				case "cancel":
					tt.Key(0, ui.KeyEscape)
				case "drag":
					r, ok := tt.Find("Same text.")
					if !ok {
						t.Fatal("missing text")
					}
					tt.Press(ui.Point{X: r.X + 1, Y: r.Center().Y}, 0)
					tt.MoveTo(r.Center())
					tt.Release(r.Center())
				case "focus":
					if err := st.Select(d, selected("first", 1, 4)); err != nil {
						t.Fatal(err)
					}
					tt.Frame()
					if tt.Focused("Annotation comment") {
						t.Fatal("pending draft stole focus")
					}
					pending.Set(false)
					tt.Frame()
					if tt.Focused("Annotation comment") {
						t.Fatal("resuming stole focus")
					}
					if err := tt.Focus("Annotation comment"); err != nil {
						t.Fatal(err)
					}
					tt.Type("hello")
					if st.Draft() != "hello" {
						t.Fatalf("recovered draft %q", st.Draft())
					}
					return
				}
				tt.Frame()
				if st.Draft() != "draft" || !st.HasSelection() || len(st.Notes()) != 0 {
					t.Fatalf("draft %q notes %v", st.Draft(), st.Notes())
				}
			})
		}
	}
}

func TestSubmitPressAcrossReset(t *testing.T) {
	first, second := document(t, "v1"), document(t, "v2")
	doc := ui.NewSignal(first)
	var st annotation.State
	st.Reset(first)
	st.SetMessage("first")
	var sent []annotation.Feedback
	reset := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Watch(reset.Get, func(next, _ bool) {
			if next {
				st.Reset(second)
				doc.Set(second)
				st.SetMessage("second")
			}
		})
		annotation.Review(&st, doc.Get, annotation.ReviewOptions{OnSubmit: func(f annotation.Feedback) { sent = append(sent, f) }})
	}, testkit.WithSize(480, 600))
	tt.SetLocale("en")
	tt.Frame()
	r, ok := tt.Find("Submit feedback")
	if !ok {
		t.Fatal("missing submit")
	}
	tt.Press(r.Center(), 0)
	reset.Set(true)
	tt.Release(r.Center())
	if len(sent) > 0 {
		t.Fatalf("submitted %+v", sent)
	}
}

func TestDraftOwnerTransition(t *testing.T) {
	for _, action := range []string{"unlock", "unmount", "reset", "readonly", "pending"} {
		t.Run(action, func(t *testing.T) {
			d := document(t, "v1")
			var st annotation.State
			show := ui.NewSignal(true)
			ro := ui.NewSignal(action == "unlock")
			var src *ui.AsyncSource[bool]
			tt := testkit.New(t, func() {
				a, source := ui.NewAsyncSource[bool]()
				src = source
				source.Resolve(false)
				ui.Row().Style(s.Size(s.Fill)).Children(func() {
					reader := func(embedded bool, readOnly func() bool) {
						ui.Column().Style(s.Width(400)).Children(func() {
							annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: embedded, ReadOnly: readOnly})
						})
					}
					ui.Show(show, func() { reader(true, func() bool { return ro.Get() || a.Get() }) })
					if action == "unmount" || action == "readonly" || action == "pending" {
						reader(true, nil)
					}
					reader(false, func() bool { return action == "unlock" && ro.Get() })
				})
			}, testkit.WithSize(1240, 600), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			if action == "reset" {
				st.Reset(nil)
			}
			if err := st.Select(d, selected("first", 0, 4)); err != nil {
				t.Fatal(err)
			}
			st.SetDraft("precious")
			tt.Frame()
			switch action {
			case "unlock":
				ro.Set(false)
			case "unmount":
				show.Set(false)
			case "readonly":
				ro.Set(true)
			case "pending":
				src.SetPending()
			}
			tt.Frame()
			var editors []ui.AccessInfo
			for _, n := range tt.AccessAll() {
				if n.Name == "Annotation comment" {
					editors = append(editors, n)
				}
			}
			if len(editors) != 1 || editors[0].ReadOnly {
				t.Fatalf("editable draft expected, editors=%d", len(editors))
			}
			tt.ClickAt(editors[0].Bounds.Center())
			tt.Frame()
			if !st.HasSelection() || st.Draft() != "precious" {
				t.Fatalf("draft after transfer %q", st.Draft())
			}
			tt.Key(0, ui.KeyEnd)
			tt.Type("!")
			if st.Draft() != "precious!" {
				t.Fatalf("edit after transfer %q", st.Draft())
			}
		})
	}
}

func TestDraftPendingRecovery(t *testing.T) {
	for _, action := range []string{"unresolved", "pending"} {
		t.Run(action, func(t *testing.T) {
			d := document(t, "v1")
			var st annotation.State
			swap := ui.NewSignal(false)
			var source *ui.AsyncSource[bool]
			tt := testkit.New(t, func() {
				ui.Button("Outside")
				a, src := ui.NewAsyncSource[bool]()
				source = src
				if action == "pending" {
					src.Resolve(false)
				}
				annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: true, ReadOnly: func() bool { return (swap.Get() || action == "pending") && a.Get() }})
			}, testkit.WithSize(480, 500))
			tt.SetLocale("en")
			tt.Frame()
			if err := st.Select(d, selected("first", 0, 4)); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Type("draft")
			if err := tt.Click("Outside"); err != nil {
				t.Fatal(err)
			}
			if action == "pending" {
				source.SetPending()
			} else {
				swap.Set(true)
			}
			tt.Frame()
			if n, ok := tt.AccessNamed("Annotation comment"); !ok || !n.ReadOnly {
				t.Error("pending editor is not read-only")
			}
			if err := st.Select(d, selected("second", 0, 4)); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			source.Resolve(false)
			tt.Frame()
			if tt.Focused("Annotation comment") {
				t.Error("resuming stole focus")
			}
			if err := tt.Focus("Annotation comment"); err != nil {
				t.Fatal(err)
			}
			tt.Type("hello")
			if st.Draft() != "hello" {
				t.Fatalf("resumed draft %q", st.Draft())
			}
		})
	}
}

func TestFeedbackWaitsForSources(t *testing.T) {
	for _, field := range []string{"document", "readonly", "busy"} {
		t.Run(field, func(t *testing.T) {
			d := document(t, "v1")
			var st annotation.State
			st.Reset(d)
			st.SetMessage("feedback")
			pending := ui.NewSignal(false)
			sent := 0
			tt := testkit.New(t, func() {
				a, _ := ui.NewAsyncSource[bool]()
				doc, _ := ui.NewAsyncSource[*annotation.Document]()
				annotation.Review(&st, func() *annotation.Document {
					if field == "document" && pending.Get() {
						return doc.Get()
					}
					return d
				}, annotation.ReviewOptions{
					ReadOnly: func() bool { return field == "readonly" && pending.Get() && a.Get() },
					Busy:     func() bool { return field == "busy" && pending.Get() && a.Get() },
					OnSubmit: func(annotation.Feedback) { sent++ },
				})
			}, testkit.WithSize(480, 500))
			tt.SetLocale("en")
			tt.Frame()
			pending.Set(true)
			tt.Frame()
			if !tt.MustAccessByRole(ui.RoleButton, "Submit feedback").Disabled {
				t.Error("pending submit enabled")
			}
			if err := tt.Click("Submit feedback"); err != nil {
				t.Fatal(err)
			}
			if sent != 0 {
				t.Fatal("submitted pending feedback")
			}
			pending.Set(false)
			tt.Frame()
			if err := tt.Click("Submit feedback"); err != nil || sent != 1 {
				t.Fatalf("submit after recovery: sent=%d err=%v", sent, err)
			}
		})
	}
}

func TestPendingDraftDocument(t *testing.T) {
	d := document(t, "v1")
	next, err := annotation.NewDocument("document", "v2", []annotation.Paragraph{{ID: "first", Spans: []ui.Span{{Text: "Changed"}}}})
	if err != nil {
		t.Fatal(err)
	}
	doc := ui.NewSignal(d)
	var st annotation.State
	var src *ui.AsyncSource[bool]
	tt := testkit.New(t, func() {
		a, source := ui.NewAsyncSource[bool]()
		src = source
		source.Resolve(false)
		annotation.Reader(&st, doc.Get, annotation.ReaderOptions{Embedded: true, ReadOnly: a.Get})
	}, testkit.WithSize(480, 560))
	tt.SetLocale("en")
	tt.Frame()
	if err := st.Select(d, selected("first", 0, 4)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Type("private")
	src.SetPending()
	tt.Frame()
	for _, name := range []string{"Cancel", "Add annotation"} {
		if !tt.MustAccessByRole(ui.RoleButton, name).Disabled {
			t.Errorf("%s enabled", name)
		}
	}
	doc.Set(next)
	tt.Frame()
	if _, ok := tt.AccessNamed("Annotation comment"); ok || st.Draft() != "private" {
		t.Errorf("mismatched editor visible=%t draft=%q", ok, st.Draft())
	}
}

func TestPreselectedDraftFocus(t *testing.T) {
	for _, mode := range []string{"locked", "suspended sibling"} {
		t.Run(mode, func(t *testing.T) {
			d := document(t, "v1")
			var st annotation.State
			if err := st.Select(d, selected("first", 0, 4)); err != nil {
				t.Fatal(err)
			}
			locked := ui.NewSignal(mode == "locked")
			search := ui.NewSignal("")
			tt := testkit.New(t, func() {
				ui.TextInput(search).Label("Search")
				if mode == "suspended sibling" {
					a, _ := ui.NewAsyncSource[*annotation.Document]()
					annotation.Reader(&st, a.Get, annotation.ReaderOptions{Embedded: true})
				}
				annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: true, ReadOnly: locked.Get})
			}, testkit.WithSize(480, 560))
			tt.SetLocale("en")
			tt.SettleFrames(2)
			if mode == "locked" {
				if err := tt.Focus("Search"); err != nil {
					t.Fatal(err)
				}
				tt.Type("a")
				locked.Set(false)
				tt.Frame()
				tt.Type("b")
				if search.Peek() != "ab" {
					t.Errorf("search=%q draft=%q", search.Peek(), st.Draft())
				}
			} else if !tt.Focused("Annotation comment") {
				t.Error("ready sibling missed focus")
			}
		})
	}
}

func TestSharedDraftPendingOwner(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	var src *ui.AsyncSource[bool]
	tt := testkit.New(t, func() {
		a, source := ui.NewAsyncSource[bool]()
		src = source
		source.Resolve(false)
		ui.Row().Style(s.Size(s.Fill)).Children(func() {
			for range 2 {
				ui.Column().Style(s.Width(400)).Children(func() { annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: true, ReadOnly: a.Get}) })
			}
		})
	}, testkit.WithSize(850, 560))
	tt.SetLocale("en")
	tt.Frame()
	r, ok := tt.Find("Same text.")
	if !ok {
		t.Fatal("missing text")
	}
	r.X += 400
	tt.Press(ui.Point{X: r.X + 1, Y: r.Center().Y}, 0)
	tt.MoveTo(r.Center())
	tt.Release(r.Center())
	tt.Frame()
	tt.Type("abc")
	if st.Draft() != "abc" {
		t.Fatal("missing draft")
	}
	src.SetPending()
	tt.Frame()
	if n, ok := tt.AccessNamed("Annotation comment"); !ok || n.Bounds.X < 400 || !n.ReadOnly {
		t.Error("pending draft lost its owner")
	}
	src.Resolve(false)
	tt.Frame()
	tt.Type("d")
	if st.Draft() != "abcd" {
		t.Errorf("resumed draft=%q", st.Draft())
	}
}

func scrollDocument(t *testing.T) *annotation.Document {
	t.Helper()
	paras := make([]annotation.Paragraph, 20)
	for i := range paras {
		paras[i] = annotation.Paragraph{ID: fmt.Sprint(i), Spans: []ui.Span{{Text: "Select this passage."}}}
	}
	d, err := annotation.NewDocument("doc", "v1", paras)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestSharedDraftVisibleAnchor(t *testing.T) {
	d := scrollDocument(t)
	var st annotation.State
	right := ui.NewScrollState()
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Size(s.Fill)).Children(func() {
			for _, scroll := range []*ui.ScrollState{ui.NewScrollState(), right} {
				ui.ScrollView().Style(s.Size(420, 300)).TrackScroll(scroll).Children(func() { annotation.Reader(&st, d, annotation.ReaderOptions{}) })
			}
		})
	}, testkit.WithSize(900, 560), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SettleFrames(2)
	right.ScrollTo(0, right.MaxY())
	tt.SettleFrames(2)
	if err := st.Select(d, selected("18", 0, 6)); err != nil {
		t.Fatal(err)
	}
	tt.SettleFrames(3)
	tt.Type("abc")
	if n, ok := tt.AccessNamed("Annotation comment"); !ok || n.Bounds.Center().X < 420 || st.Draft() != "abc" {
		t.Errorf("editor visible=%t x=%v draft=%q", ok, n.Bounds.X, st.Draft())
	}
}

func TestOffscreenDraftDoesNotTakeFocusOnScroll(t *testing.T) {
	for _, count := range []int{1, 2} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			d := scrollDocument(t)
			var st annotation.State
			scroll := ui.NewScrollState()
			search := ui.NewSignal("")
			h := testkit.New(t, func() {
				ui.TextInput(search).Label("Search")
				ui.Row().Style(s.Size(s.Fill)).Children(func() {
					for i := range count {
						pos := scroll
						if i > 0 {
							pos = ui.NewScrollState()
						}
						ui.ScrollView().Style(s.Size(420, 300)).TrackScroll(pos).Children(func() { annotation.Reader(&st, d, annotation.ReaderOptions{}) })
					}
				})
			}, testkit.WithSize(900, 560), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)
			if err := st.Select(d, selected("18", 0, 6)); err != nil {
				t.Fatal(err)
			}
			h.SettleFrames(2)
			if _, ok := h.AccessNamed("Annotation comment"); ok {
				t.Fatal("offscreen editor opened")
			}
			h.MustFocus("Search")
			h.Type("a")
			scroll.ScrollTo(0, scroll.MaxY())
			h.SettleFrames(3)
			if _, ok := h.AccessNamed("Annotation comment"); !ok {
				t.Fatal("draft did not appear")
			}
			h.Type("b")
			if search.Peek() != "ab" || st.Draft() != "" {
				t.Errorf("search=%q draft=%q", search.Peek(), st.Draft())
			}
		})
	}
}

func TestInitialDraftPermissionFocus(t *testing.T) {
	for _, order := range []string{"single", "pending first", "locked first"} {
		for _, mode := range []string{"free", "button", "locked then editable", "ready sibling", "sibling unlock"} {
			if order == "single" && (mode == "ready sibling" || mode == "sibling unlock") {
				continue
			}
			t.Run(order+"/"+mode, func(t *testing.T) {
				d := document(t, "v1")
				var st annotation.State
				if err := st.Select(d, selected("first", 0, 4)); err != nil {
					t.Fatal(err)
				}
				locked := ui.NewSignal(mode != "ready sibling")
				var src *ui.AsyncSource[bool]
				h := testkit.New(t, func() {
					a, source := ui.NewAsyncSource[bool]()
					src = source
					ui.Button("Outside")
					ui.Row().Style(s.Size(s.Fill)).Children(func() {
						mount := func(readOnly func() bool) {
							ui.Column().Style(s.Width(400)).Children(func() { annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: true, ReadOnly: readOnly}) })
						}

						if order == "locked first" {
							mount(locked.Get)
						}
						mount(a.Get)
						if order == "pending first" {
							mount(locked.Get)
						}
					})
				}, testkit.WithSize(860, 550))
				h.SetLocale("en")
				h.Frame()
				if mode == "ready sibling" {
					h.Type("a")
					if st.Draft() != "a" {
						t.Fatal("ready sibling missed first frame focus")
					}
					return
				}
				if mode == "sibling unlock" {
					h.MustFocus("Outside")
					locked.Set(false)
					h.Frame()
					if !h.Focused("Outside") {
						t.Fatal("unlock stole pending permission focus")
					}
					return
				}
				if mode == "button" {
					h.MustFocus("Outside")
				}
				if mode == "locked then editable" {
					src.Resolve(true)
					h.Frame()
				}
				src.Resolve(false)
				h.Frame()
				if _, ok := h.AccessNamed("Annotation comment"); !ok {
					t.Fatal("missing editable draft")
				}
				if mode == "button" && !h.Focused("Outside") {
					t.Error("permission stole button focus")
				}
				h.Type("x")
				if (st.Draft() == "x") != (mode == "free") {
					t.Errorf("draft=%q", st.Draft())
				}
			})
		}
	}
}

func TestReadOnlyDuringDocumentRefresh(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	var src *ui.AsyncSource[*annotation.Document]
	locked := ui.NewSignal(false)
	h := testkit.New(t, func() {
		a, source := ui.NewAsyncSource[*annotation.Document]()
		src = source
		source.Resolve(d)
		annotation.Reader(&st, a.Get, annotation.ReaderOptions{Embedded: true, ReadOnly: locked.Get})
	}, testkit.WithSize(460, 550))
	h.SetLocale("en")
	h.Frame()
	if err := st.Select(d, selected("first", 0, 4)); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	h.Type("draft")
	src.SetPending()
	h.Frame()
	locked.Set(true)
	h.Frame()
	if _, ok := h.AccessNamed("Annotation comment"); ok || st.Draft() != "draft" {
		t.Fatalf("locked editor visible=%t draft=%q", ok, st.Draft())
	}
}

func TestRefreshingDraftKeepsVisibleOwner(t *testing.T) {
	d := scrollDocument(t)
	var st annotation.State
	var src *ui.AsyncSource[bool]
	left := ui.NewScrollState()
	h := testkit.New(t, func() {
		a, source := ui.NewAsyncSource[bool]()
		src = source
		source.Resolve(false)
		ui.Row().Style(s.Size(s.Fill)).Children(func() {
			ui.ScrollView().Style(s.Size(420, 300)).TrackScroll(left).Children(func() { annotation.Reader(&st, d, annotation.ReaderOptions{ReadOnly: a.Get}) })
			ui.ScrollView().Style(s.Size(420, 300)).Children(func() { annotation.Reader(&st, d, annotation.ReaderOptions{}) })
		})
	}, testkit.WithSize(900, 560), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)
	left.ScrollTo(0, left.MaxY())
	h.SettleFrames(2)
	if err := st.Select(d, selected("18", 0, 6)); err != nil {
		t.Fatal(err)
	}
	h.SettleFrames(3)
	h.Type("abc")
	if st.Draft() != "abc" {
		t.Fatal("missing initial draft")
	}
	src.SetPending()
	h.SettleFrames(2)
	if n, ok := h.AccessNamed("Annotation comment"); !ok || !n.ReadOnly || n.Bounds.Center().X >= 420 {
		t.Error("refresh hid the visible draft")
	}
	src.Resolve(false)
	h.SettleFrames(2)
	h.Type("d")
	if st.Draft() != "abcd" {
		t.Errorf("resumed draft=%q", st.Draft())
	}
}

func TestSharedInitialPermissionFocus(t *testing.T) {
	for _, hide := range []bool{false, true} {
		t.Run(fmt.Sprintf("unmount=%t", hide), func(t *testing.T) {
			d := document(t, "v1")
			var st annotation.State
			if err := st.Select(d, selected("first", 0, 4)); err != nil {
				t.Fatal(err)
			}
			show := ui.NewSignal(true)
			var src *ui.AsyncSource[int]
			h := testkit.New(t, func() {
				editable, source := ui.NewAsyncSource[int]()
				src = source
				ui.Row().Style(s.Size(s.Fill)).Children(func() {
					for i := range 2 {
						ui.Column().Style(s.Width(400)).Children(func() {
							ui.Show(func() bool { return i == 1 || show.Get() }, func() {
								annotation.Reader(&st, d, annotation.ReaderOptions{
									Embedded: true, ReadOnly: func() bool { return editable.Get() != i },
								})
							})
						})
					}
				})
			}, testkit.WithSize(860, 550))
			h.SetLocale("en")
			h.SettleFrames(2)
			show.Set(!hide)
			h.Frame()
			src.Resolve(1)
			h.SettleFrames(2)
			n := h.MustAccessNamed("Annotation comment")
			h.Type("abc")
			if n.ReadOnly || n.Bounds.X < 400 || st.Draft() != "abc" {
				t.Fatalf("right editor x=%v focused=%t draft=%q", n.Bounds.X, n.Focused, st.Draft())
			}
		})
	}
}

func TestInitialDraftWaiterPriority(t *testing.T) {
	for _, mode := range []string{"unlock", "resolve", "unmount"} {
		t.Run(mode, func(t *testing.T) {
			d := document(t, "v1")
			var st annotation.State
			if err := st.Select(d, selected("first", 0, 4)); err != nil {
				t.Fatal(err)
			}
			var left, right *ui.AsyncSource[bool]
			show := ui.NewSignal(true)
			locked := ui.NewSignal(true)
			h := testkit.New(t, func() {
				a, l := ui.NewAsyncSource[bool]()
				b, r := ui.NewAsyncSource[bool]()
				left, right = l, r
				ui.Shortcut(ui.Ctrl, ui.KeyK, func() { right.Resolve(false); locked.Set(false) })
				ui.Row().Style(s.Size(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(400)).Children(func() {
						ui.Show(show.Get, func() {
							read := a.Get
							if mode == "unlock" {
								read = locked.Get
							}
							annotation.Reader(&st, d, annotation.ReaderOptions{ReadOnly: read})
						})
					})
					ui.Column().Style(s.Width(400)).Children(func() {
						annotation.Reader(&st, d, annotation.ReaderOptions{ReadOnly: b.Get})
					})
				})
			}, testkit.WithSize(860, 550))
			h.SetLocale("en")
			h.SettleFrames(3)
			if mode == "unlock" {
				h.Key(ui.Ctrl, ui.KeyK)
			} else {
				right.Resolve(false)
				ui.Flush()
				if mode == "resolve" {
					left.Resolve(true)
				} else {
					show.Set(false)
				}
			}
			h.SettleFrames(4)
			n := h.MustAccessNamed("Annotation comment")
			h.Type("x")
			if n.Bounds.Center().X < 400 || st.Draft() != "x" {
				t.Fatalf("editor=%v focused=%t draft=%q", n.Bounds, n.Focused, st.Draft())
			}
		})
	}
}
