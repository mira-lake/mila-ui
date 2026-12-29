package inlineedit_test

import (
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/x/inlineedit"
)

func TestEmbeddedPresetSecondClick(t *testing.T) {
	for _, tc := range []struct {
		width               float32
		end                 int
		preset, doc, result string
	}{
		{380, 6, "Fix grammar", "He go.", "He goes."},
		{250, 9, "Make shorter", "In fact, I agree.", ""},
	} {
		t.Run(tc.preset, func(t *testing.T) {
			var s inlineedit.State
			if err := s.Select(tc.doc, inlineedit.Selection{
				End: tc.end,
			}); err != nil {
				t.Fatal(err)
			}

			doc := ui.NewSignal(tc.doc)
			var req inlineedit.Request
			var requests, sends int

			h := testkit.New(t, func() {
				ui.Column().Style(
					st.Width(tc.width), st.Gap(8),
				).Children(func() {
					inlineedit.View(&s, doc, inlineedit.Options{
						Embedded: true,
						OnRequest: func(r inlineedit.Request) {
							req = r
							requests++
						},
						OnAccept: func(c inlineedit.Change) {
							if doc.Peek() == c.Before {
								doc.Set(c.After)
							}
						},
					})

					ui.Button("Send").
						Style(st.Width(st.Fill)).
						OnClick(func() { sends++ })
				})
			}, testkit.WithSize(620, 680),
				testkit.WithReduceMotion(false))

			h.SetLocale("en")
			p := h.MustAccessNamed(tc.preset).Bounds.Center()
			sendTop := h.MustAccessNamed("Send").Bounds.Y
			checkSend := func() {
				t.Helper()
				if y := h.MustAccessNamed("Send").Bounds.Y; y < sendTop-0.5 {
					t.Errorf("Send moved up from %v to %v", sendTop, y)
				}
			}

			// First click submits the preset request.
			h.ClickCount(p, 1)
			h.Advance(60 * time.Millisecond)
			checkSend()

			// Fast host resolution arrives between clicks.
			cmp, err := textdiff.Compare(
				req.Text, tc.result, textdiff.Words,
			)
			if err != nil {
				t.Fatal(err)
			}
			if err := s.Resolve(req, cmp); err != nil {
				t.Fatal(err)
			}

			h.Advance(220 * time.Millisecond)
			checkSend()
			if s.Phase() != inlineedit.Review || sends != 0 {
				t.Fatal("expected review")
			}

			// Second click of a double-click at the same pointer position.
			h.ClickCount(p, 2)

			if sends != 0 ||
				requests != 1 ||
				s.Phase() != inlineedit.Review ||
				s.Proposal() != cmp ||
				doc.Peek() != tc.doc {
				t.Fatalf(
					"sends=%d requests=%d phase=%v proposal=%t doc=%q",
					sends, requests, s.Phase(),
					s.Proposal() != nil, doc.Peek(),
				)
			}
		})
	}
}
