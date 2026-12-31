package tabs_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestClosableTabCloseButtonsExposedInAccessTreeAndSteadyEmptyHeight(t *testing.T) {
	for _, variant := range []tabs.Variant{tabs.Card, tabs.Deck} {
		t.Run(string(rune('0'+variant)), func(t *testing.T) {
			items := ui.NewSignalFunc([]tabs.Item{
				{ID: "a", Label: "Alpha", Closable: true},
				{ID: "b", Label: "Beta", Closable: true},
			}, nil)
			active := ui.NewSignal("a")
			var rootEl ui.Element

			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Padding(16),
					s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
				).Children(func() {
					rootEl = tabs.Tabs(active, items, tabs.Options{
						Variant: variant,
						OnClose: func(id string) {
							cur := slices.Clone(items.Peek())
							for i, it := range cur {
								if it.ID == id {
									cur = append(cur[:i], cur[i+1:]...)
									break
								}
							}
							items.Set(cur)
							if len(cur) > 0 {
								active.Set(cur[0].ID)
							} else {
								active.Set("")
							}
						},
					})
				})
			}, testkit.WithSize(520, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			closeAlpha, ok := h.AccessByRole(ui.RoleButton, "Close Alpha")
			if !ok || closeAlpha.Offscreen {
				t.Fatalf("close button for Alpha missing from access tree: ok=%v %+v", ok, closeAlpha)
			}
			clickAccess(h, closeAlpha)
			h.Frame()
			if len(items.Peek()) != 1 || items.Peek()[0].ID != "b" {
				t.Fatalf("clicking Close Alpha did not close Alpha: items=%+v", items.Peek())
			}

			closeBeta, ok := h.AccessByRole(ui.RoleButton, "Close Beta")
			if !ok || closeBeta.Offscreen {
				t.Fatalf("close button for Beta missing from access tree: ok=%v %+v", ok, closeBeta)
			}
			clickAccess(h, closeBeta)
			h.Frame()
			if len(items.Peek()) != 0 {
				t.Fatalf("clicking Close Beta did not close Beta: items=%+v", items.Peek())
			}
			if rootEl.Bounds().H < 32 {
				t.Fatalf("closing last tab collapsed tab strip height to %.1f", rootEl.Bounds().H)
			}
		})
	}
}

func TestDeckClippedCloseCannotDiscardTab(t *testing.T) {
	closed := ""
	h := testkit.New(t, func() {
		tabs.Tabs(ui.NewSignal("a"), []tabs.Item{
			{ID: "a", Label: "Overview", Closable: true},
			{ID: "b", Label: "Planning document", Closable: true},
			{ID: "c", Label: "Another document", Closable: true},
		}, tabs.Options{Variant: tabs.Deck, OnClose: func(id string) { closed = id }})
	}, testkit.WithSize(240, 120), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)
	close := h.MustFind("Close Overview")
	y := close.Y + close.H/2
	h.SendScroll(pt(110, y), ui.ScrollEvent{DY: close.X + close.W - 7})
	h.SettleFrames(3)
	edge := h.MustFind("Close Overview")
	if edge.X >= 0 || edge.X+edge.W <= 0 {
		t.Fatalf("expected clipped close button, got %v", edge)
	}
	h.ClickAt(pt(edge.X+edge.W-3, y))
	if closed != "" {
		t.Fatalf("closed %q through clipped hit area", closed)
	}
}

func TestDeckFullyVisibleCloseAtFractionalOffset(t *testing.T) {
	for _, pad := range []float32{3.43, 0} {
		var closed []string
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.PaddingLeft(pad)).Children(func() {
				tabs.Tabs(ui.NewSignal("a"), []tabs.Item{
					{ID: "a", Label: "Overview", Closable: true},
					{ID: "b", Label: "Planning document", Closable: true},
					{ID: "c", Label: "Another document", Closable: true},
				}, tabs.Options{Variant: tabs.Deck, OnClose: func(id string) { closed = append(closed, id) }})
			})
		}, testkit.WithSize(400, 120), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(3)
		if pad == 0 {
			h.SendScroll(h.MustFind("Overview").Center(), ui.ScrollEvent{DY: 40.3})
			h.SettleFrames(3)
		}
		r := h.MustFind("Close Overview")
		h.ClickAt(r.Center())
		if !slices.Equal(closed, []string{"a"}) {
			t.Errorf("fully visible close at %v delivered %v", r, closed)
		}
	}
}
