package annotation_test

import (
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
