package annotation_test

import (
	"errors"
	"fmt"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAnnotationStateOffWindowNilZeroAndFirstReadReactive(t *testing.T) {
	var nilState *annotation.State
	if nilState.Draft() != "" || nilState.Message() != "" || nilState.Notes() != nil || nilState.SelectedID() != 0 || nilState.HasSelection() {
		t.Fatal("nil State returned non-zero values")
	}
	nilState.SetDraft("ignored")
	nilState.SetMessage("ignored")
	nilState.Reset(nil)
	nilState.Cancel()
	if nilState.Update(1, "x") || nilState.Remove(1) || nilState.LocateSource(1) || nilState.LocateNote(1) {
		t.Fatal("nil State mutations must return false")
	}
	if _, err := nilState.Add(selected("first", 0, 1), "x"); err == nil {
		t.Fatal("nil State.Add must fail")
	}
	if _, err := nilState.Collect(); err == nil {
		t.Fatal("nil State.Collect must fail")
	}
	if _, err := nilState.Feedback(nil); err == nil {
		t.Fatal("nil State.Feedback must fail")
	}

	var nilDoc *annotation.Document
	if nilDoc.ID() != "" || nilDoc.Revision() != "" {
		t.Fatal("nil Document returned non-empty identity")
	}
	if _, err := nilDoc.Quote(selected("first", 0, 1)); err == nil {
		t.Fatal("nil Document.Quote must fail")
	}

	// Zero-value off-window safety + first-read reactive subscriptions.
	d := document(t, "v1")
	var st annotation.State
	var gotDraft, gotMsg string
	var gotCount int
	var gotSel uint64
	var gotHasSel bool
	tt := testkit.New(t, func() {
		ui.Effect(func() {
			gotDraft = st.Draft()
			gotMsg = st.Message()
			gotCount = len(st.Notes())
			gotSel = st.SelectedID()
			gotHasSel = st.HasSelection()
		})
	}, testkit.WithSize(320, 200))

	if err := st.Select(d, selected("first", 0, 4)); err != nil {
		t.Fatal(err)
	}
	st.SetDraft("Draft text")
	st.SetMessage("Overall text")
	tt.Frame()
	if gotDraft != "Draft text" || gotMsg != "Overall text" || !gotHasSel || gotCount != 0 {
		t.Fatalf("first-read effect missed Select/SetDraft/SetMessage: draft=%q msg=%q hasSel=%t count=%d", gotDraft, gotMsg, gotHasSel, gotCount)
	}

	note, err := st.Collect()
	if err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if gotDraft != "" || gotHasSel || gotCount != 1 || gotSel != note.ID {
		t.Fatalf("first-read effect missed Collect: draft=%q hasSel=%t count=%d sel=%d", gotDraft, gotHasSel, gotCount, gotSel)
	}
}

func TestAnnotationConstantFuncClosuresZeroStaticEffects(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	_, _ = st.Add(selected("first", 0, 4), "Static note")

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
			annotation.Reader(&st, func() *annotation.Document { return d }, annotation.ReaderOptions{
				Label:      prop.Str("Doc"),
				FontSize:   14,
				LineHeight: 1.6,
				Embedded:   true,
				ReadOnly:   prop.False,
			})
			annotation.Review(&st, func() *annotation.Document { return d }, annotation.ReviewOptions{
				Title:    prop.Str("Review"),
				Busy:     prop.False,
				ReadOnly: prop.False,
			})
		})
	}, testkit.WithSize(460, 640), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText("Static note") {
		t.Fatal("constant options did not render annotation review")
	}
}

func TestAnnotationOuterDisabledLayerPreservedAcrossInternalToggle(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	_, _ = st.Add(selected("first", 0, 4), "Locked note")

	readOnly := ui.NewSignal(true)
	busy := ui.NewSignal(true)
	submits := 0
	locates := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
			annotation.Reader(&st, d, annotation.ReaderOptions{
				ReadOnly: readOnly.Get,
				OnLocate: func(annotation.Note) { locates++ },
			}).Disabled(true)
			annotation.Review(&st, d, annotation.ReviewOptions{
				ReadOnly: readOnly.Get,
				Busy:     busy.Get,
				OnSubmit: func(annotation.Feedback) { submits++ },
			}).Disabled(true)
		})
	}, testkit.WithSize(460, 640), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	// Flipping internal ReadOnly/Busy true -> false must NOT overwrite caller .Disabled(true).
	readOnly.Set(false)
	busy.Set(false)
	tt.Frame()
	if r, ok := tt.Find("Open annotation 1"); ok {
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	}
	if r, ok := tt.Find("Submit feedback"); ok {
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	}
	if locates != 0 || submits != 0 {
		t.Fatalf("internal toggle clobbered caller .Disabled(true): locates=%d submits=%d", locates, submits)
	}
}

func TestAnnotationDisabledContract(t *testing.T) {
	t.Run("Reader", func(t *testing.T) {
		d := document(t, "v1")
		var states [2]annotation.State
		for i := range states {
			states[i].Reset(d)
			if _, err := states[i].Add(selected("first", 0, 4), "Contract note"); err != nil {
				t.Fatal(err)
			}
		}
		readOnly := ui.NewSignal(false)
		phase := 0
		locates := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				st := &states[phase]
				phase++
				return annotation.Reader(st, d, annotation.ReaderOptions{
					Embedded: true,
					ReadOnly: readOnly.Get,
					OnLocate: func(annotation.Note) { locates++ },
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				readOnly.Set(true)
				h.Frame()
				readOnly.Set(false)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				for _, n := range h.Access().Nodes {
					if n.Role == ui.RoleButton && n.Bounds.W > 0 && n.Bounds.H > 0 {
						h.ClickAt(ui.Point{X: float32(n.Bounds.X + n.Bounds.W/2), Y: float32(n.Bounds.Y + n.Bounds.H/2)})
						h.Frame()
						return
					}
				}
			},
			Fires: func() int { return locates },
		})
	})

	t.Run("Review", func(t *testing.T) {
		d := document(t, "v1")
		var states [2]annotation.State
		for i := range states {
			states[i].Reset(d)
			if _, err := states[i].Add(selected("first", 0, 4), "Contract comment"); err != nil {
				t.Fatal(err)
			}
		}
		busy := ui.NewSignal(false)
		phase := 0
		locates := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				st := &states[phase]
				phase++
				return annotation.Review(st, d, annotation.ReviewOptions{
					Busy:     busy.Get,
					OnLocate: func(annotation.Note) { locates++ },
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				busy.Set(true)
				h.Frame()
				busy.Set(false)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				for _, n := range h.Access().Nodes {
					if n.Role == ui.RoleButton && n.Bounds.W > 0 && n.Bounds.H > 0 {
						h.ClickAt(ui.Point{X: float32(n.Bounds.X + n.Bounds.W/2), Y: float32(n.Bounds.Y + n.Bounds.H/2)})
						h.Frame()
						return
					}
				}
			},
			Fires: func() int { return locates },
		})
	})
}

func TestAnnotationZeroFrameAncestorDisableBlocksHeldSubmit(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	_, _ = st.Add(selected("first", 0, 4), "Ready comment")

	ancestorDis := ui.NewSignal(false)
	submits := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(420)).Disabled(ancestorDis).Children(func() {
			annotation.Review(&st, d, annotation.ReviewOptions{
				OnSubmit: func(annotation.Feedback) { submits++ },
			})
		})
	}, testkit.WithSize(460, 520), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	r, ok := tt.Find("Submit feedback")
	if !ok {
		t.Fatal("missing Submit feedback button")
	}
	pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.Press(pt, 0)
	ancestorDis.Set(true) // Zero-frame disable before release (no Frame in between).
	tt.Release(pt)
	tt.Frame()
	if submits != 0 {
		t.Fatalf("zero-frame ancestor disable allowed held submit: submits=%d", submits)
	}
}

func TestAnnotationSiblingSecondaryPressDoesNotTriggerSubmit(t *testing.T) {
	center := func(t *testing.T, tt *testkit.Harness, label string) ui.Point {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing button %q", label)
		}
		return ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}
	}
	stealPress := func(tt *testkit.Harness, a, b ui.Point, nonPrimary int) {
		tt.PressButton(a, 0, 1)
		tt.PressButton(b, nonPrimary, 1)
		tt.ReleaseButton(b, 0)
		tt.ReleaseButton(b, nonPrimary)
		tt.Frame()
	}

	for _, nonPrimary := range []int{1, 2} {
		t.Run(fmt.Sprintf("button_%d", nonPrimary), func(t *testing.T) {
			type targetCase struct {
				name       string
				buttonA    string
				buttonB    string
				setup      func(t *testing.T, tt *testkit.Harness, st *annotation.State, d *annotation.Document)
				assertStay func(t *testing.T, tt *testkit.Harness, st *annotation.State, locates, submits *int)
				assertAct  func(t *testing.T, tt *testkit.Harness, st *annotation.State, locates, submits *int)
			}
			cases := []targetCase{
				{
					name:    "collect",
					buttonA: "Cancel",
					buttonB: "Add annotation",
					setup: func(t *testing.T, tt *testkit.Harness, st *annotation.State, d *annotation.Document) {
						if err := st.Select(d, selected("second", 0, 4)); err != nil {
							t.Fatal(err)
						}
						st.SetDraft("Pending draft")
						tt.Frame()
					},
					assertStay: func(t *testing.T, _ *testkit.Harness, st *annotation.State, _, _ *int) {
						if !st.HasSelection() || len(st.Notes()) != 1 {
							t.Fatalf("stolen capture fired Collect/Cancel: hasSel=%t notes=%d", st.HasSelection(), len(st.Notes()))
						}
					},
					assertAct: func(t *testing.T, _ *testkit.Harness, st *annotation.State, _, _ *int) {
						if st.HasSelection() || len(st.Notes()) != 2 {
							t.Fatalf("normal Collect click failed: hasSel=%t notes=%d", st.HasSelection(), len(st.Notes()))
						}
					},
				},
				{
					name:    "cancel",
					buttonA: "Add annotation",
					buttonB: "Cancel",
					setup: func(t *testing.T, tt *testkit.Harness, st *annotation.State, d *annotation.Document) {
						if err := st.Select(d, selected("second", 0, 4)); err != nil {
							t.Fatal(err)
						}
						st.SetDraft("Pending draft")
						tt.Frame()
					},
					assertStay: func(t *testing.T, _ *testkit.Harness, st *annotation.State, _, _ *int) {
						if !st.HasSelection() || len(st.Notes()) != 1 {
							t.Fatalf("stolen capture fired Cancel/Collect: hasSel=%t notes=%d", st.HasSelection(), len(st.Notes()))
						}
					},
					assertAct: func(t *testing.T, _ *testkit.Harness, st *annotation.State, _, _ *int) {
						if st.HasSelection() || len(st.Notes()) != 1 {
							t.Fatalf("normal Cancel click failed: hasSel=%t notes=%d", st.HasSelection(), len(st.Notes()))
						}
					},
				},
				{
					name:    "edit",
					buttonA: "Remove annotation",
					buttonB: "Annotation 1",
					assertStay: func(t *testing.T, tt *testkit.Harness, st *annotation.State, _, _ *int) {
						if tt.HasText("Done") || len(st.Notes()) != 1 {
							t.Fatalf("stolen capture fired Edit/Remove: editing=%t notes=%d", tt.HasText("Done"), len(st.Notes()))
						}
					},
					assertAct: func(t *testing.T, tt *testkit.Harness, _ *annotation.State, _, _ *int) {
						if !tt.HasText("Done") {
							t.Fatal("normal Edit click did not enter inline editing")
						}
					},
				},
				{
					name:    "done",
					buttonA: "Remove annotation",
					buttonB: "Done",
					setup: func(t *testing.T, tt *testkit.Harness, _ *annotation.State, _ *annotation.Document) {
						if err := tt.Click("Annotation 1"); err != nil {
							t.Fatal(err)
						}
						if !tt.HasText("Done") {
							t.Fatal("precondition: failed to enter inline editing")
						}
					},
					assertStay: func(t *testing.T, tt *testkit.Harness, st *annotation.State, _, _ *int) {
						if !tt.HasText("Done") || len(st.Notes()) != 1 {
							t.Fatalf("stolen capture fired Done/Remove: editing=%t notes=%d", tt.HasText("Done"), len(st.Notes()))
						}
					},
					assertAct: func(t *testing.T, tt *testkit.Harness, _ *annotation.State, _, _ *int) {
						if tt.HasText("Done") {
							t.Fatal("normal Done click did not finish inline editing")
						}
					},
				},
				{
					name:    "remove",
					buttonA: "Annotation 1",
					buttonB: "Remove annotation",
					assertStay: func(t *testing.T, tt *testkit.Harness, st *annotation.State, _, _ *int) {
						if len(st.Notes()) != 1 || tt.HasText("Done") {
							t.Fatalf("stolen capture fired Remove/Edit: notes=%d editing=%t", len(st.Notes()), tt.HasText("Done"))
						}
					},
					assertAct: func(t *testing.T, _ *testkit.Harness, st *annotation.State, _, _ *int) {
						if len(st.Notes()) != 0 {
							t.Fatalf("normal Remove click did not remove note: notes=%d", len(st.Notes()))
						}
					},
				},
				{
					name:    "locate_reader_marker",
					buttonA: "Remove annotation",
					buttonB: "Open annotation 1",
					assertStay: func(t *testing.T, _ *testkit.Harness, st *annotation.State, locates, _ *int) {
						if *locates != 0 || len(st.Notes()) != 1 {
							t.Fatalf("stolen capture fired reader marker Locate: locates=%d notes=%d", *locates, len(st.Notes()))
						}
					},
					assertAct: func(t *testing.T, _ *testkit.Harness, _ *annotation.State, locates, _ *int) {
						if *locates != 1 {
							t.Fatalf("normal reader marker click did not trigger OnLocate: locates=%d", *locates)
						}
					},
				},
				{
					name:    "locate_review_quote",
					buttonA: "Remove annotation",
					buttonB: "Locate source for annotation 1",
					assertStay: func(t *testing.T, _ *testkit.Harness, st *annotation.State, locates, _ *int) {
						if *locates != 0 || len(st.Notes()) != 1 {
							t.Fatalf("stolen capture fired review quote Locate: locates=%d notes=%d", *locates, len(st.Notes()))
						}
					},
					assertAct: func(t *testing.T, _ *testkit.Harness, _ *annotation.State, locates, _ *int) {
						if *locates != 1 {
							t.Fatalf("normal review quote click did not trigger OnLocate: locates=%d", *locates)
						}
					},
				},
				{
					name:    "submit_feedback",
					buttonA: "Remove annotation",
					buttonB: "Submit feedback",
					assertStay: func(t *testing.T, _ *testkit.Harness, st *annotation.State, _, submits *int) {
						if *submits != 0 || len(st.Notes()) != 1 {
							t.Fatalf("stolen capture fired Submit feedback: submits=%d notes=%d", *submits, len(st.Notes()))
						}
					},
					assertAct: func(t *testing.T, _ *testkit.Harness, _ *annotation.State, _, submits *int) {
						if *submits != 1 {
							t.Fatalf("normal Submit feedback click did not submit: submits=%d", *submits)
						}
					},
				},
			}

			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					d := document(t, "v1")
					var st annotation.State
					st.Reset(d)
					if _, err := st.Add(selected("first", 0, 4), "Ready comment"); err != nil {
						t.Fatal(err)
					}
					locates := 0
					submits := 0
					tt := testkit.New(t, func() {
						ui.Column().Style(s.Width(480), s.Gap(12)).Children(func() {
							annotation.Reader(&st, d, annotation.ReaderOptions{
								Embedded: true,
								OnLocate: func(annotation.Note) { locates++ },
							})
							annotation.Review(&st, d, annotation.ReviewOptions{
								OnLocate: func(annotation.Note) { locates++ },
								OnSubmit: func(annotation.Feedback) { submits++ },
							})
						})
					}, testkit.WithSize(520, 860), testkit.WithReduceMotion(true))
					tt.SetLocale("en")
					if tc.setup != nil {
						tc.setup(t, tt, &st, d)
					}
					stealPress(tt, center(t, tt, tc.buttonA), center(t, tt, tc.buttonB), nonPrimary)
					tc.assertStay(t, tt, &st, &locates, &submits)

					// Normal primary click afterward must activate cleanly.
					ptB := center(t, tt, tc.buttonB)
					tt.ClickAt(ptB)
					tt.Frame()
					tc.assertAct(t, tt, &st, &locates, &submits)
				})
			}
		})
	}
}

func TestAnnotationEmbeddedCommentFocusDoesNotRecaptureOrSwallowHostShortcut(t *testing.T) {
	d, err := annotation.NewDocument("embedded-focus", "v1", []annotation.Paragraph{
		{ID: "first", Spans: []ui.Span{{Text: "First paragraph text."}}},
		{ID: "second", Spans: []ui.Span{{Text: "Second paragraph text."}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var st annotation.State
	hostHits := 0

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(480), s.Gap(12)).Children(func() {
			annotation.Reader(&st, d, annotation.ReaderOptions{
				Embedded: true,
			})
		})
		ui.Shortcut(ui.Ctrl, ui.KeyK, func() { hostHits++ })
		ui.Shortcut(ui.Super, ui.KeyK, func() { hostHits++ })
	}, testkit.WithSize(520, 620), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	firstBox, ok := tt.Find("First paragraph text.")
	if !ok {
		t.Fatal("missing first paragraph")
	}
	secondBox, ok := tt.Find("Second paragraph text.")
	if !ok {
		t.Fatal("missing second paragraph")
	}

	// 1. With no native reading selection, Ctrl+K and Super+K on a focused paragraph
	// must NOT be swallowed and must reach host shortcuts.
	tt.ClickAt(ui.Point{X: firstBox.X + 8, Y: firstBox.Y + firstBox.H/2})
	tt.Frame()
	if st.HasSelection() {
		t.Fatal("single click unexpectedly opened a selection")
	}
	beforeHits := hostHits
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Key(ui.Super, ui.KeyK)
	if hostHits != beforeHits+2 || st.HasSelection() {
		t.Fatalf("empty-selection K shortcut was swallowed: hits %d->%d hasSel=%t", beforeHits, hostHits, st.HasSelection())
	}

	// 2. Drag across paragraphs to create a cross-paragraph native selection;
	// embedded comment input opens and focuses.
	startPt := ui.Point{X: firstBox.X + 4, Y: firstBox.Y + firstBox.H/2}
	endPt := ui.Point{X: secondBox.X + 80, Y: secondBox.Y + secondBox.H/2}
	tt.PressButton(startPt, 0, 1)
	tt.MoveTo(endPt)
	tt.ReleaseButton(endPt, 0)
	tt.Frame()
	tt.Frame()
	if !st.HasSelection() || !tt.Focused("Annotation comment") {
		t.Fatalf("cross-paragraph drag did not open and focus embedded comment: hasSel=%t focused=%t", st.HasSelection(), tt.Focused("Annotation comment"))
	}

	// Type uncommitted draft text.
	tt.Type("Keep this draft")
	if st.Draft() != "Keep this draft" {
		t.Fatalf("draft = %q, want %q", st.Draft(), "Keep this draft")
	}

	// 3. Click inside the embedded comment field (drain Post frames) and dispatch
	// an unclaimed K chord: draft must remain intact and host shortcut must fire.
	fieldRect, ok := tt.Find("Annotation comment")
	if !ok {
		t.Fatal("missing Annotation comment field")
	}
	tt.ClickAt(ui.Point{X: fieldRect.X + 20, Y: fieldRect.Y + fieldRect.H/2})
	tt.Frame()
	tt.Frame()
	if st.Draft() != "Keep this draft" {
		t.Fatalf("clicking embedded comment field recaptured residual selection and wiped draft: %q", st.Draft())
	}
	beforeHits = hostHits
	tt.Key(ui.Super, ui.KeyK)
	tt.Frame()
	if st.Draft() != "Keep this draft" {
		t.Fatalf("Super+K in embedded comment field wiped draft: %q", st.Draft())
	}
	if hostHits != beforeHits+1 {
		t.Fatalf("unclaimed Super+K in embedded comment field was swallowed: hits %d->%d", beforeHits, hostHits)
	}

	// 4. Cancel draft, return focus to a paragraph, make a keyboard selection,
	// and verify Ctrl+K still captures normally without reaching the host.
	st.Cancel()
	tt.Frame()
	tt.ClickAt(ui.Point{X: firstBox.X + 4, Y: firstBox.Y + firstBox.H/2})
	for range 4 {
		tt.Key(ui.Shift, ui.KeyRight)
	}
	beforeHits = hostHits
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Frame()
	if !st.HasSelection() || hostHits != beforeHits {
		t.Fatalf("paragraph-focused Ctrl+K capture failed: hasSel=%t hits %d->%d", st.HasSelection(), beforeHits, hostHits)
	}
}

func TestAnnotationHeldCollectAndCancelDoNotActOnReplacedSelection(t *testing.T) {
	for _, action := range []struct {
		name   string
		button string
	}{
		{"collect", "Add annotation"},
		{"cancel", "Cancel"},
	} {
		t.Run(action.name, func(t *testing.T) {
			d := document(t, "v1")
			var st annotation.State
			rangeA := selected("first", 0, 4)
			rangeB := selected("second", 0, 12)
			if err := st.Select(d, rangeA); err != nil {
				t.Fatal(err)
			}
			st.SetDraft("Draft A")

			tt := testkit.New(t, func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{
					Embedded: true,
				})
			}, testkit.WithSize(460, 520), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			btn, ok := tt.AccessByRole(ui.RoleButton, action.button)
			if !ok {
				t.Fatalf("missing %q button", action.button)
			}
			pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}

			// Press and hold button while range A is active.
			tt.PressButton(pt, 0, 1)

			// Replace with range B and new draft on the same State & Document before releasing.
			if err := st.Select(d, rangeB); err != nil {
				t.Fatal(err)
			}
			st.SetDraft("Draft B")
			tt.Frame()

			// Release on the original button: must NOT collect or cancel B!
			tt.ReleaseButton(pt, 0)
			tt.Frame()

			if !st.HasSelection() || st.Draft() != "Draft B" || len(st.Notes()) != 0 {
				t.Fatalf("releasing held %s acted on replaced selection B: hasSel=%t draft=%q notes=%+v",
					action.name, st.HasSelection(), st.Draft(), st.Notes())
			}

			// A fresh full click now acts cleanly on B.
			if err := tt.Click(action.button); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if action.name == "collect" {
				notes := st.Notes()
				if st.HasSelection() || len(notes) != 1 || notes[0].Comment != "Draft B" || notes[0].Range != rangeB {
					t.Fatalf("fresh Collect click failed on B: hasSel=%t notes=%+v", st.HasSelection(), notes)
				}
			} else {
				if st.HasSelection() || st.Draft() != "" || len(st.Notes()) != 0 {
					t.Fatalf("fresh Cancel click failed on B: hasSel=%t draft=%q notes=%+v", st.HasSelection(), st.Draft(), st.Notes())
				}
			}
		})
	}
}

func TestAnnotationFeedbackFirstReadReactiveMemo(t *testing.T) {
	d1 := document(t, "v1")
	d2 := document(t, "v2")
	var st annotation.State
	st.Reset(d1)

	type fbSnap struct {
		fb  annotation.Feedback
		err error
	}
	var latest fbSnap
	runs := 0
	tt := testkit.New(t, func() {
		fbMemo := ui.NewMemoFunc(func() fbSnap {
			fb, err := st.Feedback(d1)
			return fbSnap{fb: fb, err: err}
		}, nil)
		ui.Effect(func() {
			latest = fbMemo.Get()
			runs++
		})
	}, testkit.WithSize(320, 160))

	// 1. Initial empty feedback returns error.
	if latest.err == nil {
		t.Fatalf("expected initial empty feedback error, got %+v", latest.fb)
	}

	// 2. Modifying overall message updates memo synchronously.
	st.SetMessage("Overall note")
	tt.Frame()
	if latest.err != nil || latest.fb.Message != "Overall note" || len(latest.fb.Notes) != 0 {
		t.Fatalf("SetMessage did not update Feedback memo: %+v, %v", latest.fb, latest.err)
	}

	// 3. Clearing message returns empty error again.
	st.SetMessage("")
	tt.Frame()
	if latest.err == nil {
		t.Fatalf("clearing message did not invalidate Feedback memo: %+v", latest.fb)
	}

	// 4. Adding a note updates memo.
	note, err := st.Add(selected("first", 0, 4), "First comment")
	if err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if latest.err != nil || len(latest.fb.Notes) != 1 || latest.fb.Notes[0].Comment != "First comment" {
		t.Fatalf("Add did not update Feedback memo: %+v, %v", latest.fb, latest.err)
	}

	// 5. Updating comment to blank omits it and returns error; restoring brings it back.
	st.Update(note.ID, "   ")
	tt.Frame()
	if latest.err == nil {
		t.Fatalf("blank Update did not update Feedback memo to error: %+v", latest.fb)
	}
	st.Update(note.ID, "Updated comment")
	tt.Frame()
	if latest.err != nil || len(latest.fb.Notes) != 1 || latest.fb.Notes[0].Comment != "Updated comment" {
		t.Fatalf("nonblank Update did not update Feedback memo: %+v, %v", latest.fb, latest.err)
	}

	// 6. Removing the note updates memo back to empty error.
	st.Remove(note.ID)
	tt.Frame()
	if latest.err == nil {
		t.Fatalf("Remove did not update Feedback memo: %+v", latest.fb)
	}

	// 7. Resetting to a different document updates memo to ErrDocumentChanged.
	if _, err := st.Add(selected("first", 0, 4), "Re-added"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if latest.err != nil {
		t.Fatalf("re-add failed to produce valid feedback: %v", latest.err)
	}
	st.Reset(d2)
	tt.Frame()
	if !errors.Is(latest.err, annotation.ErrDocumentChanged) {
		t.Fatalf("Reset(d2) did not update Feedback memo to ErrDocumentChanged: %+v, %v", latest.fb, latest.err)
	}
	if runs < 7 {
		t.Fatalf("expected reactive Feedback memo updates, runs=%d", runs)
	}
}

func TestAnnotationSameIDClosureUpdatePreservesFocusedEditor(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	_, _ = st.Add(selected("first", 0, 4), "First")
	_, _ = st.Add(selected("second", 0, 4), "Second")

	version := ui.NewSignal(1)
	var seen []int
	tt := testkit.New(t, func() {
		annotation.Review(&st, d, annotation.ReviewOptions{
			Title: func() string { return fmt.Sprintf("Review v%d", version.Get()) },
			OnSubmit: func(annotation.Feedback) {
				seen = append(seen, version.Peek())
			},
		})
	}, testkit.WithSize(420, 720), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	if err := tt.Click("Annotation 1"); err != nil {
		t.Fatal(err)
	}
	tt.Type(" edited")
	version.Set(2)
	tt.Frame()
	if !tt.Focused("Annotation 1") {
		t.Fatal("updating reactive title remounted focused sibling inline editor")
	}
	if err := tt.Click("Submit feedback"); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 1 || seen[0] != 2 {
		t.Fatalf("OnSubmit did not observe latest version: seen=%v, want [2]", seen)
	}
}

func TestAnnotationDynamicThemedAndRTLOLEDCardBorder(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	note, err := st.Add(selected("first", 0, 4), "RTL note")
	if err != nil {
		t.Fatal(err)
	}
	st.LocateNote(note.ID)

	lightTheme := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	blackApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	blackTok := blackApp.Tokens()
	themeSig := ui.NewSignal(lightTheme)

	tt := testkit.New(t, func() {
		ui.Themed(themeSig).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
				annotation.Review(&st, d, annotation.ReviewOptions{})
			})
		})
	}, testkit.WithSize(460, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SetDirection(ui.RightToLeft)

	themeSig.Set(blackApp.Theme)
	tt.Frame()
	tt.Frame()

	card, ok := tt.AccessByRole(ui.RoleGroup, "Annotation card 1")
	if !ok {
		t.Fatal("missing Annotation card 1")
	}
	ring := color.RGBA{R: blackTok.Focus.Ring.R, G: blackTok.Focus.Ring.G, B: blackTok.Focus.Ring.B, A: 255}
	img := tt.Image()
	foundRightEdge := false
	rightX := int(card.Bounds.X + card.Bounds.W)
	for x := rightX - 4; x <= rightX; x++ {
		for y := int(card.Bounds.Y) + 12; y < int(card.Bounds.Y+card.Bounds.H)-12; y++ {
			if img.RGBAAt(x, y) == ring {
				foundRightEdge = true
				break
			}
		}
		if foundRightEdge {
			break
		}
	}
	if !foundRightEdge {
		t.Fatalf("RTL OLED selected review card missing right-edge focus accent %v on %+v", ring, card.Bounds)
	}
}

func TestAnnotationIdleZeroFrames(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	_, _ = st.Add(selected("first", 0, 4), "Idle check")

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
			annotation.Reader(&st, d, annotation.ReaderOptions{})
			annotation.Review(&st, d, annotation.ReviewOptions{})
		})
	}, testkit.WithSize(460, 640), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	tt.Advance(250 * time.Millisecond)

	before := tt.Stats()
	tt.Frame()
	after := tt.Stats()
	if tt.FrameRequested() {
		t.Fatal("idle annotation surfaces requested another frame")
	}
	if after.Made != before.Made || after.Measured != before.Measured {
		t.Fatalf("idle frame did unnecessary work: made %d->%d measured %d->%d", before.Made, after.Made, before.Measured, after.Measured)
	}
}

func TestAnnotationStateFuncSwapNilIsolationAndZeroLeak(t *testing.T) {
	docA := document(t, "v1")
	docB := document(t, "v1")
	var stA, stB annotation.State
	if err := stA.Select(docA, selected("first", 0, 4)); err != nil {
		t.Fatal(err)
	}
	stA.SetDraft("Draft A")
	if err := stB.Select(docB, selected("second", 0, 4)); err != nil {
		t.Fatal(err)
	}
	stB.SetDraft("Draft B")

	curState := ui.NewSignal[*annotation.State](&stA)
	curDoc := ui.NewSignal(docA)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
			ui.DynamicOn(curState.Get, func(st *annotation.State) {
				annotation.Reader(st, curDoc.Get, annotation.ReaderOptions{
					Embedded: true,
				})
				annotation.Review(st, curDoc.Get, annotation.ReviewOptions{})
			})
		})
	}, testkit.WithSize(460, 680), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	if err := tt.Click("Annotation comment"); err != nil {
		t.Fatal(err)
	}
	tt.Type("1")
	if stA.Draft() != "Draft A1" || stB.Draft() != "Draft B" {
		t.Fatalf("initial typing leaked across states: A=%q B=%q", stA.Draft(), stB.Draft())
	}

	// Swap A -> B: editing must bind exclusively to B without mutating A.
	curState.Set(&stB)
	curDoc.Set(docB)
	tt.Frame()
	if err := tt.Click("Annotation comment"); err != nil {
		t.Fatal(err)
	}
	tt.Type("2")
	if stA.Draft() != "Draft A1" || stB.Draft() != "Draft B2" {
		t.Fatalf("swap A->B leaked edits: A=%q B=%q", stA.Draft(), stB.Draft())
	}

	// Dynamic nil must NOT fall back to static stA; surfaces hide cleanly.
	curState.Set(nil)
	tt.Frame()
	if _, ok := tt.Find("Annotation comment"); ok {
		t.Fatal("nil StateFunc fell back to static State instead of hiding")
	}
	tt.Type("ignored")
	if stA.Draft() != "Draft A1" || stB.Draft() != "Draft B2" {
		t.Fatalf("typing while StateFunc==nil mutated detached state: A=%q B=%q", stA.Draft(), stB.Draft())
	}

	// Swap back nil -> A: recovers A cleanly.
	curState.Set(&stA)
	curDoc.Set(docA)
	tt.Frame()
	if err := tt.Click("Annotation comment"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(stA.Notes()) != 1 || stA.Notes()[0].Comment != "Draft A1" || len(stB.Notes()) != 0 {
		t.Fatalf("returning to A after nil failed isolation: notesA=%+v notesB=%+v", stA.Notes(), stB.Notes())
	}
}
