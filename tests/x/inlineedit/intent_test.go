package inlineedit_test

import (
	"math"
	"strconv"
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

func TestPresetReviewLayout(t *testing.T) {
	for _, width := range []int{250, 380, 600} {
		t.Run(strconv.Itoa(width), func(t *testing.T) {
			var s inlineedit.State
			selectText(t, &s, "He go.", 0, 6)
			var req inlineedit.Request
			h := testkit.New(t, func() {
				ui.Column().Style(st.Width(float32(width))).Children(func() {
					inlineedit.View(&s, "He go.", inlineedit.Options{
						Embedded:  true,
						OnRequest: func(r inlineedit.Request) { req = r },
						OnAccept:  func(inlineedit.Change) { t.Fatal("unexpected acceptance") },
					})
					ui.Button("Send")
				})
			}, testkit.WithSize(620, 680), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			top := func() float32 { h.SettleFrames(2); return h.MustAccessNamed("Send").Bounds.Y }
			prompt := top()
			last := h.MustAccessNamed("More formal").Bounds
			bottomInset := prompt - (last.Y + last.H)
			finish := func() float32 { resolve(t, &s, req, "He goes."); return top() }
			s.SetInstruction("Fix")
			h.Frame()
			h.Key(0, ui.KeyEnter)
			natural := finish()
			check := func(step string, got, want float32) {
				t.Helper()
				if math.Abs(float64(got-want)) > .5 {
					t.Errorf("%s: Send at %v, want %v", step, got, want)
				}
			}
			h.MustClick("Edit instruction")
			h.MustClick("Fix grammar")
			h.Advance(time.Second)
			check("slow review", finish(), natural)
			h.ClickCount(h.MustAccessNamed("Read revision").Bounds.Center(), 1)
			h.ClickCount(h.MustAccessNamed("Show edits").Bounds.Center(), 2)
			if !h.HasText("Read revision") {
				t.Error("second click did not restore comparison")
			}
			h.MustClick("Edit instruction")
			if err := h.Focus("Fix grammar"); err != nil {
				t.Fatal(err)
			}
			h.Key(0, ui.KeyEnter)
			check("keyboard", finish(), natural)
			h.MustClick("Edit instruction")
			h.MustClick("Fix grammar")
			check("fast review", finish(), prompt)
			h.MustClick("Try again")
			check("retry", finish(), natural)
			h.MustClick("Try again")
			if !s.Fail(req, "Please try later") {
				t.Fatal("request already retired")
			}
			h.Frame()
			preset := h.MustAccessNamed("Fix grammar").Bounds
			h.MustClick("Fix grammar")
			reserved := max(prompt, preset.Y+preset.H+bottomInset)
			check("generating after failure", top(), reserved)
			check("fast review after failure", finish(), reserved)
			h.MustClick("Try again")
			check("released after retry", finish(), natural)
		})
	}
}

func TestPresetClickCannotDismissNewReview(t *testing.T) {
	for _, embedded := range []bool{true, false} {
		var s inlineedit.State
		selectText(t, &s, "He go.", 0, 6)
		h := testkit.New(t, func() {
			ui.Column().Style(st.Width(250), st.PaddingTop(160)).Children(func() {
				inlineedit.View(&s, "He go.", inlineedit.Options{
					Embedded:  embedded,
					OnRequest: func(r inlineedit.Request) { resolve(t, &s, r, "He goes.") },
					OnAccept:  func(inlineedit.Change) { t.Fatal("unexpected acceptance") },
				})
			})
		}, testkit.WithSize(620, 680), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.ClickCount(h.MustAccessNamed("Make shorter").Bounds.Center(), 1)
		h.SettleFrames(2)
		h.ClickCount(h.MustAccessNamed("Discard").Bounds.Center(), 2)
		if s.Phase() != inlineedit.Review {
			t.Errorf("embedded=%t: repeat dismissed proposal", embedded)
		}
	}
}

func TestFailedPresetDoubleClickDoesNotSend(t *testing.T) {
	var s inlineedit.State
	selectText(t, &s, "He go.", 0, 6)
	var requests, sends int
	var req inlineedit.Request
	h := testkit.New(t, func() {
		ui.Column().Style(st.Width(250), st.Gap(8)).Children(func() {
			inlineedit.View(&s, "He go.", inlineedit.Options{
				Embedded: true,
				OnRequest: func(r inlineedit.Request) {
					requests++
					req = r
				},
				OnAccept: func(inlineedit.Change) { t.Fatal("unexpected acceptance") },
			})
			ui.Button("Send").Style(st.Width(st.Fill)).OnClick(func() { sends++ })
		})
	}, testkit.WithSize(620, 680), testkit.WithReduceMotion(false))
	h.SetLocale("en")
	h.MustClick("Fix grammar")
	h.Advance(time.Second)
	if !s.Fail(req, "Connection lost. Check your network and try again.") {
		t.Fatal("stale request")
	}
	h.Advance(time.Second)
	p := h.MustAccessNamed("More formal").Bounds.Center()
	h.ClickCount(p, 1)
	h.Advance(120 * time.Millisecond)
	h.ClickCount(p, 2)
	if requests != 2 || sends != 0 || s.Phase() != inlineedit.Generating {
		t.Fatalf("requests=%d sends=%d phase=%v", requests, sends, s.Phase())
	}
}
