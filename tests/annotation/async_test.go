package annotation_test

import (
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAsyncReaderInitialDocumentBinding(t *testing.T) {
	doc1, err := annotation.NewDocument("async-doc", "v1", []annotation.Paragraph{
		{ID: "p1", Spans: []ui.Span{{Text: "Alpha first sentence ready after load."}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	doc1Fmt, err := annotation.NewDocument("async-doc", "v1", []annotation.Paragraph{
		{ID: "p1", Heading: 2, Spans: []ui.Span{{Text: "Alpha first sentence ready after load."}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	doc2, err := annotation.NewDocument("async-doc", "v2", []annotation.Paragraph{
		{ID: "p1", Spans: []ui.Span{{Text: "Beta updated revision text."}}},
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("binds state on first resolve", func(t *testing.T) {
		var st annotation.State
		var docSrc *ui.AsyncSource[*annotation.Document]
		var submitted []annotation.Feedback

		tt := testkit.New(t, func() {
			docAsync, src := ui.NewAsyncSource[*annotation.Document]()
			docSrc = src
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(12)).Children(func() {
				annotation.Reader(&st, docAsync.Get, annotation.ReaderOptions{})
				annotation.Review(&st, docAsync.Get, annotation.ReviewOptions{
					OnSubmit: func(f annotation.Feedback) { submitted = append(submitted, f) },
				})
			})
		}, testkit.WithSize(720, 560), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.Frame()

		// While pending, state remains unbound and reader renders no document text.
		if strings.Contains(strings.Join(tt.Texts(), " "), "Alpha first sentence") {
			t.Fatalf("reader rendered document before async resolved: %v", tt.Texts())
		}

		// Resolving the first document must bind State so annotations and submission work.
		docSrc.Resolve(doc1)
		tt.Frame()

		if !strings.Contains(strings.Join(tt.Texts(), " "), "Alpha first sentence") {
			t.Fatalf("reader did not render resolved document: %v", tt.Texts())
		}
		rng := annotation.Range{
			Start: annotation.Position{Paragraph: "p1", Offset: 0},
			End:   annotation.Position{Paragraph: "p1", Offset: 5},
		}
		note, err := st.Add(rng, "Bound after async load")
		if err != nil {
			t.Fatalf("state was not bound on first async document resolve: %v", err)
		}
		tt.Frame()

		if note.DocumentID != "async-doc" || note.Revision != "v1" {
			t.Fatalf("unexpected note identity: %+v", note)
		}
		submitBtn, ok := tt.AccessByRole(ui.RoleButton, "Submit feedback")
		if !ok || submitBtn.Disabled {
			t.Fatalf("submit button should be enabled after async document resolves: ok=%v disabled=%v", ok, submitBtn.Disabled)
		}
		if err := tt.Click("Submit feedback"); err != nil {
			t.Fatalf("click submit failed: %v", err)
		}
		if len(submitted) != 1 || len(submitted[0].Notes) != 1 {
			t.Fatalf("unexpected submitted feedback: %+v", submitted)
		}

		// Subsequent formatting-only update and revision conflict continue to track.
		docSrc.Resolve(doc1Fmt)
		tt.Frame()
		if head, ok := tt.AccessByRole(ui.RoleHeading, "Alpha first sentence ready after load."); !ok || head.Level != 2 {
			t.Fatalf("formatting update after async bind did not apply heading: ok=%v node=%+v", ok, head)
		}

		docSrc.Resolve(doc2)
		tt.Frame()
		if !strings.Contains(strings.Join(tt.Texts(), " "), "Compare changes") {
			t.Fatalf("revision change after async bind did not show diff toggle: %v", tt.Texts())
		}
	})

	t.Run("nil then valid document binds cleanly", func(t *testing.T) {
		var st annotation.State
		var docSrc *ui.AsyncSource[*annotation.Document]

		tt := testkit.New(t, func() {
			docAsync, src := ui.NewAsyncSource[*annotation.Document]()
			docSrc = src
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				annotation.Reader(&st, docAsync.Get, annotation.ReaderOptions{})
			})
		}, testkit.WithSize(640, 400), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.Frame()

		docSrc.Resolve(nil)
		tt.Frame()
		docSrc.Resolve(doc1)
		tt.Frame()

		if _, err := st.Add(annotation.Range{
			Start: annotation.Position{Paragraph: "p1", Offset: 0},
			End:   annotation.Position{Paragraph: "p1", Offset: 5},
		}, "After nil resolve"); err != nil {
			t.Fatalf("state did not bind after nil then valid resolve: %v", err)
		}
	})

	t.Run("pre-selected draft opens without stealing focus and subsequent select focuses", func(t *testing.T) {
		var st annotation.State
		st.Reset(doc1)
		if err := st.Select(doc1, annotation.Range{
			Start: annotation.Position{Paragraph: "p1", Offset: 0},
			End:   annotation.Position{Paragraph: "p1", Offset: 5},
		}); err != nil {
			t.Fatal(err)
		}
		var docSrc *ui.AsyncSource[*annotation.Document]

		tt := testkit.New(t, func() {
			docAsync, src := ui.NewAsyncSource[*annotation.Document]()
			docSrc = src
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				ui.Button("Outside").Key("outside")
				annotation.Reader(&st, docAsync.Get, annotation.ReaderOptions{})
			})
		}, testkit.WithSize(640, 400), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		if err := tt.Click("Outside"); err != nil {
			t.Fatal(err)
		}

		docSrc.Resolve(doc1)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleTextField, "Annotation comment"); !ok {
			t.Fatal("pre-selected draft popover did not open after async document resolve")
		}
		if !tt.Focused("Outside") {
			t.Fatal("delayed async document resolve stole focus from host control")
		}

		if err := st.Select(doc1, annotation.Range{
			Start: annotation.Position{Paragraph: "p1", Offset: 6},
			End:   annotation.Position{Paragraph: "p1", Offset: 11},
		}); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.Focused("Annotation comment") {
			t.Fatal("Select after async document resolved did not focus draft editor")
		}
	})
}

func TestAsyncReaderFloatingPopoverPreopenOnReadOnlyResolve(t *testing.T) {
	doc, err := annotation.NewDocument("async-ro-doc", "v1", []annotation.Paragraph{
		{ID: "p1", Spans: []ui.Span{{Text: "Floating selection opens once read-only resolves."}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	rng := annotation.Range{
		Start: annotation.Position{Paragraph: "p1", Offset: 0},
		End:   annotation.Position{Paragraph: "p1", Offset: 8},
	}

	t.Run("pending read-only resolves editable and opens pre-selected floating popover", func(t *testing.T) {
		var st annotation.State
		st.Reset(doc)
		if err := st.Select(doc, rng); err != nil {
			t.Fatal(err)
		}
		var roSrc *ui.AsyncSource[bool]

		tt := testkit.New(t, func() {
			roAsync, src := ui.NewAsyncSource[bool]()
			roSrc = src
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				annotation.Reader(&st, doc, annotation.ReaderOptions{
					ReadOnly: roAsync.Get,
				})
			})
		}, testkit.WithSize(720, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		if _, ok := tt.AccessByRole(ui.RoleTextField, "Annotation comment"); ok {
			t.Fatal("floating popover should stay closed while ReadOnly is still pending")
		}

		// Resolving ReadOnly to false makes the reader editable; the open draft
		// must surface its floating popover immediately.
		roSrc.Resolve(false)
		tt.Frame()

		if _, ok := tt.AccessByRole(ui.RoleTextField, "Annotation comment"); !ok {
			t.Fatalf("floating popover stayed closed after async ReadOnly resolved false; access=%+v", tt.AccessAll())
		}
		tt.Type("Captured after async ready")
		tt.Frame()
		if err := tt.Click("Add annotation"); err != nil {
			t.Fatalf("collecting from opened floating popover failed: %v", err)
		}
		if notes := st.Notes(); len(notes) != 1 || notes[0].Comment != "Captured after async ready" {
			t.Fatalf("unexpected collected notes: %+v", notes)
		}
	})

	t.Run("pending read-only resolves true keeps popover closed until editable", func(t *testing.T) {
		var st annotation.State
		st.Reset(doc)
		if err := st.Select(doc, rng); err != nil {
			t.Fatal(err)
		}
		var roSrc *ui.AsyncSource[bool]

		tt := testkit.New(t, func() {
			roAsync, src := ui.NewAsyncSource[bool]()
			roSrc = src
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				annotation.Reader(&st, doc, annotation.ReaderOptions{
					ReadOnly: roAsync.Get,
				})
			})
		}, testkit.WithSize(720, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		roSrc.Resolve(true)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleTextField, "Annotation comment"); ok {
			t.Fatal("floating popover should remain closed when ReadOnly resolves true")
		}

		roSrc.Resolve(false)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleTextField, "Annotation comment"); !ok {
			t.Fatal("floating popover did not open after ReadOnly changed from true to false")
		}
	})
}

func TestAsyncReaderPendingReadOnlyExternalSelectDoesNotStealFocusOnResolve(t *testing.T) {
	doc, err := annotation.NewDocument("async-ro-focus-doc", "v1", []annotation.Paragraph{
		{ID: "p1", Spans: []ui.Span{{Text: "Mounted reader with pending ReadOnly must not steal host focus."}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	rng1 := annotation.Range{
		Start: annotation.Position{Paragraph: "p1", Offset: 0},
		End:   annotation.Position{Paragraph: "p1", Offset: 7},
	}
	rng2 := annotation.Range{
		Start: annotation.Position{Paragraph: "p1", Offset: 8},
		End:   annotation.Position{Paragraph: "p1", Offset: 14},
	}

	for _, embedded := range []bool{true, false} {
		mode := "floating"
		if embedded {
			mode = "embedded"
		}
		t.Run("pending_readonly_"+mode, func(t *testing.T) {
			var st annotation.State
			var roSrc *ui.AsyncSource[bool]

			tt := testkit.New(t, func() {
				roAsync, src := ui.NewAsyncSource[bool]()
				roSrc = src
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
					ui.Button("Outside").Key("outside")
					annotation.Reader(&st, doc, annotation.ReaderOptions{
						Embedded: embedded,
						ReadOnly: roAsync.Get,
					})
				})
			}, testkit.WithSize(720, 460), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			if err := tt.Click("Outside"); err != nil {
				t.Fatal(err)
			}
			if !tt.Focused("Outside") {
				t.Fatal("precondition: Outside not focused")
			}

			// External Select while ReadOnly is still pending must not queue a
			// deferred focus steal when ReadOnly later resolves editable.
			if err := st.Select(doc, rng1); err != nil {
				t.Fatal(err)
			}
			tt.Frame()

			roSrc.Resolve(false)
			tt.Frame()

			if _, ok := tt.AccessByRole(ui.RoleTextField, "Annotation comment"); !ok {
				t.Fatalf("%s: draft editor missing after ReadOnly resolved false", mode)
			}
			if !tt.Focused("Outside") {
				t.Fatalf("%s: resolving pending ReadOnly stole focus from Outside", mode)
			}

			// A fresh Select after recovery must focus the editor and accept input.
			if err := st.Select(doc, rng2); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !tt.Focused("Annotation comment") {
				t.Fatalf("%s: Select after recovery did not focus draft editor", mode)
			}
			tt.Type("typed-after-ready")
			tt.Frame()
			if st.Draft() != "typed-after-ready" {
				t.Fatalf("%s: draft after typing = %q, want %q", mode, st.Draft(), "typed-after-ready")
			}
		})
	}

	t.Run("same_event_select_before_sync_readonly_clear", func(t *testing.T) {
		var st annotation.State
		readOnly := ui.NewSignal(true)

		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
				ui.Button("Outside").Key("outside")
				ui.Button("Select then clear").Key("trigger").OnClick(func() {
					_ = st.Select(doc, rng1)
					readOnly.Set(false)
				})
				annotation.Reader(&st, doc, annotation.ReaderOptions{
					Embedded: true,
					ReadOnly: readOnly.Get,
				})
			})
		}, testkit.WithSize(720, 460), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("Select then clear"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()

		if _, ok := tt.AccessByRole(ui.RoleTextField, "Annotation comment"); !ok {
			t.Fatal("draft editor missing after Select followed by ReadOnly clear")
		}
		if tt.Focused("Annotation comment") {
			t.Fatal("Select while ReadOnly was still true stole focus once ReadOnly cleared in the same event")
		}
	})

	t.Run("ready_then_switch_to_pending_readonly_embedded", func(t *testing.T) {
		var st annotation.State
		usePending := ui.NewSignal(false)
		var roSrc *ui.AsyncSource[bool]

		tt := testkit.New(t, func() {
			roAsync, src := ui.NewAsyncSource[bool]()
			roSrc = src
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
				ui.Button("Outside").Key("outside")
				annotation.Reader(&st, doc, annotation.ReaderOptions{
					Embedded: true,
					ReadOnly: func() bool {
						if usePending.Get() {
							return roAsync.Get()
						}
						return false
					},
				})
			})
		}, testkit.WithSize(720, 460), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("Outside"); err != nil {
			t.Fatal(err)
		}
		if !tt.Focused("Outside") {
			t.Fatal("precondition: Outside not focused")
		}

		// Switch an already-available Reader onto a pending ReadOnly async source.
		usePending.Set(true)
		tt.Frame()

		if err := st.Select(doc, rng1); err != nil {
			t.Fatal(err)
		}
		tt.Frame()

		roSrc.Resolve(false)
		tt.Frame()

		if _, ok := tt.AccessByRole(ui.RoleTextField, "Annotation comment"); !ok {
			t.Fatal("draft editor missing after switched pending ReadOnly resolved false")
		}
		if !tt.Focused("Outside") {
			t.Fatal("switched pending ReadOnly stole focus from Outside upon resolving false")
		}

		if err := st.Select(doc, rng2); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.Focused("Annotation comment") {
			t.Fatal("Select after recovery did not focus draft editor")
		}
		tt.Type("typed-after-switch")
		tt.Frame()
		if st.Draft() != "typed-after-switch" {
			t.Fatalf("draft after typing = %q, want %q", st.Draft(), "typed-after-switch")
		}
	})

	t.Run("ready_then_switch_to_pending_document_embedded", func(t *testing.T) {
		var st annotation.State
		usePending := ui.NewSignal(false)
		var docSrc *ui.AsyncSource[*annotation.Document]

		tt := testkit.New(t, func() {
			docAsync, src := ui.NewAsyncSource[*annotation.Document]()
			docSrc = src
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
				ui.Button("Outside").Key("outside")
				annotation.Reader(&st, func() *annotation.Document {
					if usePending.Get() {
						return docAsync.Get()
					}
					return doc
				}, annotation.ReaderOptions{
					Embedded: true,
				})
			})
		}, testkit.WithSize(720, 460), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("Outside"); err != nil {
			t.Fatal(err)
		}
		if !tt.Focused("Outside") {
			t.Fatal("precondition: Outside not focused")
		}

		usePending.Set(true)
		tt.Frame()

		if err := st.Select(doc, rng1); err != nil {
			t.Fatal(err)
		}
		tt.Frame()

		docSrc.Resolve(doc)
		tt.Frame()

		if _, ok := tt.AccessByRole(ui.RoleTextField, "Annotation comment"); !ok {
			t.Fatal("draft editor missing after switched pending Document resolved")
		}
		if !tt.Focused("Outside") {
			t.Fatal("switched pending Document stole focus from Outside upon resolving")
		}

		if err := st.Select(doc, rng2); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.Focused("Annotation comment") {
			t.Fatal("Select after document recovery did not focus draft editor")
		}
		tt.Type("typed-after-doc-switch")
		tt.Frame()
		if st.Draft() != "typed-after-doc-switch" {
			t.Fatalf("draft after typing = %q, want %q", st.Draft(), "typed-after-doc-switch")
		}
	})
}

func TestAsyncParagraphDraftAnchorUnderPendingTheme(t *testing.T) {
	// Long paragraph wrapped across multiple lines with the draft on the final word
	// so an un-relayed-out (0,0,1,1) anchor differs visibly from the real draft rect.
	text := "First line filler words that wrap across multiple lines inside the narrow container before reaching the final phrase TAILWORD."
	startOff := strings.Index(text, "TAILWORD")
	endOff := startOff + len("TAILWORD")

	doc, err := annotation.NewDocument("async-theme-doc", "v1", []annotation.Paragraph{
		{ID: "p1", Spans: []ui.Span{{Text: text}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	rng := annotation.Range{
		Start: annotation.Position{Paragraph: "p1", Offset: startOff},
		End:   annotation.Position{Paragraph: "p1", Offset: endOff},
	}

	// Measure the synchronous reference popover bounds.
	var syncBounds ui.Rect
	{
		var st annotation.State
		st.Reset(doc)
		if err := st.Select(doc, rng); err != nil {
			t.Fatal(err)
		}
		tt := testkit.New(t, func() {
			modeSig := ui.NewSignal(theme.AppearanceLight)
			theme.Adopt(modeSig)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				annotation.Reader(&st, doc, annotation.ReaderOptions{})
			})
		}, testkit.WithSize(440, 460), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		field, ok := tt.AccessByRole(ui.RoleTextField, "Annotation comment")
		if !ok {
			t.Fatal("sync baseline popover missing")
		}
		syncBounds = field.Bounds
	}

	// Now mount with a pending async theme mode: Frame 1 must neither panic on
	// paraMemo.Peek() nor fail to relayout the draft anchor once theme resolves.
	var st annotation.State
	st.Reset(doc)
	if _, err := st.Add(annotation.Range{
		Start: annotation.Position{Paragraph: "p1", Offset: 0},
		End:   annotation.Position{Paragraph: "p1", Offset: 10},
	}, "Existing note for hit testing"); err != nil {
		t.Fatal(err)
	}
	if err := st.Select(doc, rng); err != nil {
		t.Fatal(err)
	}
	var modeSrc *ui.AsyncSource[theme.AppearanceMode]
	var readerEl ui.Element

	tt := testkit.New(t, func() {
		modeAsync, src := ui.NewAsyncSource[theme.AppearanceMode]()
		modeSrc = src
		theme.Adopt(modeAsync)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			readerEl = annotation.Reader(&st, doc, annotation.ReaderOptions{})
		})
	}, testkit.WithSize(440, 460), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// Pointer press while paraMemo is pending must not panic in hitNotes.
	if b := readerEl.Bounds(); b.W > 0 && b.H > 0 {
		pt := ui.Point{X: b.X + 10, Y: b.Y + 10}
		tt.Press(pt, 0)
		tt.Release(pt)
		tt.Frame()
	}

	modeSrc.Resolve(theme.AppearanceLight)
	tt.Frame()
	tt.Frame()

	field, ok := tt.AccessByRole(ui.RoleTextField, "Annotation comment")
	if !ok {
		t.Fatal("popover missing after async theme resolved")
	}
	if math.Abs(float64(field.Bounds.Y-syncBounds.Y)) > 4 || math.Abs(float64(field.Bounds.X-syncBounds.X)) > 4 {
		t.Fatalf("draft anchor did not relayout after async theme resolve: got=%+v want=%+v", field.Bounds, syncBounds)
	}
}

func TestAsyncHeadingAndLocationRevealVerification(t *testing.T) {
	docHeading, err := annotation.NewDocument("async-head-doc", "v1", []annotation.Paragraph{
		{ID: "p1", Heading: 2, Spans: []ui.Span{{Text: "Section Overview"}}},
		{ID: "p2", Spans: []ui.Span{{Text: "Body sentence with an existing note target."}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	docHeading3, err := annotation.NewDocument("async-head-doc", "v1", []annotation.Paragraph{
		{ID: "p1", Heading: 3, Spans: []ui.Span{{Text: "Section Overview"}}},
		{ID: "p2", Spans: []ui.Span{{Text: "Body sentence with an existing note target."}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	docBody, err := annotation.NewDocument("async-head-doc", "v1", []annotation.Paragraph{
		{ID: "p1", Heading: 0, Spans: []ui.Span{{Text: "Section Overview"}}},
		{ID: "p2", Spans: []ui.Span{{Text: "Body sentence with an existing note target."}}},
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("heading role applies on async first resolve and subsequent formatting updates", func(t *testing.T) {
		var st annotation.State
		st.Reset(docHeading)
		var docSrc *ui.AsyncSource[*annotation.Document]

		tt := testkit.New(t, func() {
			docAsync, src := ui.NewAsyncSource[*annotation.Document]()
			docSrc = src
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				annotation.Reader(&st, docAsync.Get, annotation.ReaderOptions{})
			})
		}, testkit.WithSize(640, 400), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.Frame()

		docSrc.Resolve(docHeading)
		tt.Frame()
		if h, ok := tt.AccessByRole(ui.RoleHeading, "Section Overview"); !ok || h.Level != 2 {
			t.Fatalf("heading level 2 missing after async resolve: ok=%v node=%+v", ok, h)
		}

		docSrc.Resolve(docHeading3)
		tt.Frame()
		if h, ok := tt.AccessByRole(ui.RoleHeading, "Section Overview"); !ok || h.Level != 3 {
			t.Fatalf("heading level 3 missing after formatting update: ok=%v node=%+v", ok, h)
		}

		docSrc.Resolve(docBody)
		tt.Frame()
		if n, ok := tt.AccessByRole(ui.RoleText, "Section Overview"); !ok || n.Level != 0 {
			t.Fatalf("downgraded heading did not restore RoleText: ok=%v node=%+v", ok, n)
		}
	})

	t.Run("pending LocateNote and LocateSource reveal targets after async document resolves", func(t *testing.T) {
		var st annotation.State
		st.Reset(docHeading)
		note, err := st.Add(annotation.Range{
			Start: annotation.Position{Paragraph: "p2", Offset: 0},
			End:   annotation.Position{Paragraph: "p2", Offset: 13},
		}, "Verify reveal")
		if err != nil {
			t.Fatal(err)
		}

		// Review LocateNote pending before async document resolves.
		if !st.LocateNote(note.ID) {
			t.Fatal("LocateNote failed")
		}
		var revSrc *ui.AsyncSource[*annotation.Document]
		ttRev := testkit.New(t, func() {
			docAsync, src := ui.NewAsyncSource[*annotation.Document]()
			revSrc = src
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				annotation.Review(&st, docAsync.Get, annotation.ReviewOptions{})
			})
		}, testkit.WithSize(640, 400), testkit.WithMode(theme.AppearanceLight))
		ttRev.SetLocale("en")
		ttRev.Frame()

		revSrc.Resolve(docHeading)
		ttRev.Frame()
		ttRev.Frame()
		if !ttRev.Focused("Locate source for annotation 1") {
			t.Fatalf("Review quote button did not receive focus after async resolve; access=%+v", ttRev.AccessAll())
		}

		// Reader LocateSource pending before async document resolves.
		if !st.LocateSource(note.ID) {
			t.Fatal("LocateSource failed")
		}
		var rdrSrc *ui.AsyncSource[*annotation.Document]
		ttRdr := testkit.New(t, func() {
			docAsync, src := ui.NewAsyncSource[*annotation.Document]()
			rdrSrc = src
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				annotation.Reader(&st, docAsync.Get, annotation.ReaderOptions{})
			})
		}, testkit.WithSize(640, 400), testkit.WithMode(theme.AppearanceLight))
		ttRdr.SetLocale("en")
		ttRdr.Frame()

		rdrSrc.Resolve(docHeading)
		ttRdr.Frame()
		ttRdr.Frame()
		if !ttRdr.Focused("Open annotation 1") {
			t.Fatalf("Reader marker button did not receive focus after async resolve; access=%+v", ttRdr.AccessAll())
		}
	})
}
