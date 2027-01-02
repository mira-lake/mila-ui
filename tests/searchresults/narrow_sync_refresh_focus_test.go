package searchresults_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/searchresults"
)

func TestNarrowPreviewSyncBeginApplyFocus(t *testing.T) {
	alphaDoc := searchresults.NewDocument("alpha", "1", "alpha.txt", "alpha.txt", "alpha hit line")
	betaDoc := searchresults.NewDocument("beta", "1", "beta.txt", "beta.txt", "beta hit line")
	alphaDocV2 := searchresults.NewDocument("alpha", "2", "alpha.txt", "alpha.txt", "alpha refreshed line")

	for _, tc := range []struct {
		name        string
		withPreview bool
		focusBack   bool
		nextQuery   string
		nextDoc     *searchresults.Document
	}{
		{"reader-diff-query", true, false, "beta", betaDoc},
		{"reader-same-query", true, false, "alpha", alphaDocV2},
		{"back-button-diff-query", false, true, "beta", betaDoc},
		{"back-button-same-query", false, true, "alpha", alphaDocV2},
		{"back-button-with-preview-diff-query", true, true, "beta", betaDoc},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st searchresults.State
			st.Apply(st.Begin("alpha"), searchresults.Batch{
				Results:  hits(t, alphaDoc, "alpha"),
				Complete: true,
			})

			var ctx *ui.Context
			opts := searchresults.Options{Width: 430, Height: 360}
			if tc.withPreview {
				opts.Preview = func(p searchresults.Preview) ui.Element {
					return ui.ButtonBase().
						Label(p.Document.Title()).
						Style(s.Width(s.Fill), s.Height(p.Height))
				}
			}

			h := testkit.New(t, func() {
				ctx = ui.Current()
				ui.Column().Style(s.Size(s.Fill)).Children(func() {
					ui.Shortcut(ui.Ctrl, ui.KeyR, func() {
						req := st.Begin(tc.nextQuery)
						st.Apply(req, searchresults.Batch{
							Results:  hits(t, tc.nextDoc, tc.nextQuery),
							Complete: true,
						})
					})
					searchresults.Panel(&st, opts)
					button.Button("Outside", button.Options{})
				})
			}, testkit.WithSize(460, 440), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			// Enter narrow preview.
			h.MustFocus("Search files")
			h.Key(0, ui.KeyDown)
			h.Key(0, ui.KeyEnter)
			h.Frame()

			if tc.focusBack {
				h.MustFocus("← Search results")
			} else if !h.Focused("alpha.txt") {
				t.Fatalf("expected preview reader alpha.txt to be focused, back=%v list=%v",
					h.Focused("← Search results"), h.Focused("Text matches"))
			}

			// Trigger synchronous Begin + Apply in one event batch.
			h.Key(ui.Ctrl, ui.KeyR)
			h.SettleFrames(3)

			rootWithin := ui.Untrack(ctx.Root().FocusWithin)
			if !rootWithin {
				t.Fatalf("sync Begin+Apply dropped window focus: rootFocusWithin=%v list=%v query=%v back=%v",
					rootWithin, h.Focused("Text matches"), h.Focused("Search files"), h.Focused("← Search results"))
			}
			if !h.Focused("Text matches") && !h.Focused("Search files") {
				t.Fatalf("expected focus on results list or query, got list=%v query=%v back=%v",
					h.Focused("Text matches"), h.Focused("Search files"), h.Focused("← Search results"))
			}
		})
	}

	t.Run("preserves external button focus on sync Begin+Apply", func(t *testing.T) {
		var st searchresults.State
		st.Apply(st.Begin("alpha"), searchresults.Batch{
			Results:  hits(t, alphaDoc, "alpha"),
			Complete: true,
		})

		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Children(func() {
				searchresults.Panel(&st, searchresults.Options{
					Width:  430,
					Height: 360,
					Preview: func(p searchresults.Preview) ui.Element {
						return ui.ButtonBase().
							Label(p.Document.Title()).
							Style(s.Width(s.Fill), s.Height(p.Height))
					},
				})
				button.Button("Outside", button.Options{}).OnClick(func() {
					req := st.Begin("beta")
					st.Apply(req, searchresults.Batch{
						Results:  hits(t, betaDoc, "beta"),
						Complete: true,
					})
				})
			})
		}, testkit.WithSize(460, 440), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustFocus("Search files")
		h.Key(0, ui.KeyDown)
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if !h.Focused("alpha.txt") {
			t.Fatal("expected preview reader alpha.txt to be focused")
		}

		// Clicking Outside moves focus to Outside and runs synchronous Begin + Apply.
		h.MustClick("Outside")
		h.SettleFrames(3)

		if !h.Focused("Outside") {
			t.Fatalf("sync Begin+Apply stole focus from external button: outside=%v list=%v query=%v",
				h.Focused("Outside"), h.Focused("Text matches"), h.Focused("Search files"))
		}
	})
}
