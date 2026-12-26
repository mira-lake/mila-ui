package searchresults_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/searchresults"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSynchronousSearchMayReplaceOrCloseOwner(t *testing.T) {
	var st searchresults.State
	st.SetQuery("hit")
	st.FocusQuery()
	rows := hits(t, searchresults.NewDocument("doc", "initial", "Title", "", "hit hit"), "hit")
	var calls int
	var superseded searchresults.Request
	tt := testkit.New(t, func() {
		searchresults.Panel(&st, searchresults.Options{Width: 800, OnSearch: func(r searchresults.Request) {
			calls++
			if !st.Loading() || r.Query() != st.Query() || !st.Apply(r, searchresults.Batch{Results: rows[:1]}) {
				t.Fatal("submission did not own its immediate receipt")
			}
			superseded = r
			if calls == 1 {
				next := st.Begin(r.Query())
				if !st.Apply(next, searchresults.Batch{Results: rows, Complete: true}) || !st.Select(rows[1].ID()) {
					t.Fatal("could not replace the submission")
				}
			} else {
				st.Reset()
			}
		}})
	})
	tt.SetLocale("en")
	tt.Key(0, ui.KeyEnter)
	if calls != 1 || st.Loading() || st.Apply(superseded, searchresults.Batch{Error: "late"}) {
		t.Fatal("outer search changed the nested result")
	}
	r, _ := st.Selected()
	checkHit(t, r, rows[1])
	tt.Key(0, ui.KeyEnter)
	// The native text caret has its own blink timer while focused.
	tt.SetFocused(false)
	if calls != 2 || st.Loading() || len(st.Results()) != 0 || st.Apply(superseded, searchresults.Batch{Results: rows}) || tt.Timers() != 0 {
		t.Fatalf("close during submission retained work, calls=%d timers=%d", calls, tt.Timers())
	}
}

func TestPreviewRetainsVisitedNativeReadersAndEvictsOldSnapshots(t *testing.T) {
	var st searchresults.State
	doc := func(id, version string) *searchresults.Document {
		return searchresults.NewDocument(id, version, "source.go", id, "hit one\nhit two")
	}
	a, b, replacement := doc("first", "initial"), doc("second", "initial"), doc("first", "revised")
	rows := append(hits(t, a, "hit"), hits(t, b, "hit")...)
	req := st.Begin("hit")
	mounted := map[*searchresults.Document]ui.Element{}
	readers := map[*searchresults.Document]*editor.State{}
	reveals := map[*searchresults.Document]int{}
	width := ui.NewSignal(float32(880))
	height := ui.NewSignal(float32(460))
	phase := "mount"
	hide := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		searchresults.Panel(&st, searchresults.Options{
			Preview: func(p searchresults.Preview) ui.Element {
				d := p.Document
				if _, seen := mounted[d]; seen {
					t.Fatalf("reader remounted for %s during %s", d.ID(), phase)
				}
				r := &editor.State{Buffer: editor.NewBuffer(d.Text()), ReadOnly: true}
				readers[d] = r
				p.OnReveal(func(hit searchresults.Result) {
					if hit.Document() != d || !p.Active() {
						t.Fatal("wrong document received reveal")
					}
					reveals[d]++
					m := hit.Match()
					r.Select(m.Start, m.End)
					r.Refresh()
				})
				el := codeeditor.CodeEditor(r, codeeditor.Options{Label: prop.Str(d.ID())}).Style(s.Height(func() s.Length { return s.Px(p.Height() - 62) }))
				mounted[d] = el
				return el
			},
		}).Style(s.Width(width.Get), s.Height(height.Get)).Hidden(hide)
	}, testkit.WithSize(900, 530), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	st.Apply(req, searchresults.Batch{Results: rows})
	tt.Frame()
	phase = "switch"
	if len(mounted) != 1 || reveals[a] != 1 {
		t.Fatalf("initial mounts=%d reveals=%v", len(mounted), reveals)
	}
	st.Select(rows[2].ID())
	st.Select(rows[1].ID())
	tt.Frame()
	if !mounted[a].Valid() || !mounted[b].Valid() || reveals[a] != 2 || reveals[b] != 1 || readers[a].Selection().Anchor != rows[1].Match().Start {
		t.Fatal("switch lost a reader or revealed the wrong hit")
	}
	phase = "resize"
	readers[a].Select(4, 7)
	readers[a].Refresh()
	width.Set(420)
	height.Set(500)
	tt.Frame()
	tt.MustFocus("Text matches")
	tt.Key(0, ui.KeyEnter)
	if !tt.Focused(a.ID()) || readers[a].SelectedText() != "one" || reveals[a] != 2 {
		t.Fatal("re-entering the reader reset the manual selection")
	}
	tt.Key(0, ui.KeyEscape)
	width.Set(880)
	tt.Frame()
	phase = "theme"
	tt.SetMode(theme.AppearanceBlack)
	tt.SetDirection(ui.RightToLeft)
	if readers[a].SelectedText() != "one" || reveals[a] != 2 {
		t.Fatal("geometry or theme change replayed reveal")
	}
	hide.Set(true)
	tt.Frame()
	newRows := hits(t, replacement, "hit")
	if !st.Apply(req, searchresults.Batch{Results: newRows, Complete: true}) || st.Apply(req, searchresults.Batch{Results: rows}) {
		t.Fatal("hidden panel accepted a stale batch or dropped the final receipt")
	}
	tt.Frame()
	if mounted[a].Valid() || mounted[b].Valid() || reveals[replacement] != 0 {
		t.Fatal("hidden panel retained obsolete readers or revealed hidden content")
	}
	hide.Set(false)
	tt.Frame()
	if reveals[replacement] != 1 || readers[replacement].Selection().Anchor != newRows[1].Match().Start {
		t.Fatal("replacement did not reveal the original hit on return")
	}
	st.Reset()
	tt.Frame()
	if mounted[replacement].Valid() || tt.Timers() != 0 {
		delay, _ := tt.NextTimer()
		t.Fatalf("after close valid=%v timers=%d delay=%v input=%v", mounted[replacement].Valid(), tt.Timers(), delay, tt.Focused("Search files"))
	}
}

func TestReceiptsKeepQueryCursorUndoAndComposition(t *testing.T) {
	var st searchresults.State
	req := st.Begin("hit")
	rows := hits(t, searchresults.NewDocument("note", "initial", "Notes", "", "hit hit"), "hit")
	width := ui.NewSignal(float32(800))
	tt := testkit.New(t, func() { searchresults.Panel(&st, searchresults.Options{}).Style(s.Width(width.Get)) })
	tt.SetLocale("en")
	tt.MustClick("Search files")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	if !st.Apply(req, searchresults.Batch{Results: rows[:1]}) {
		t.Fatal("partial")
	}
	width.Set(430)
	tt.Frame()
	tt.Compose("wen", 3)
	if !st.Apply(req, searchresults.Batch{Results: rows, Complete: true}) {
		t.Fatal("completion")
	}
	width.Set(800)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Search files") {
		t.Fatal("active composition lost to panel navigation")
	}
	tt.Type("文")
	if st.Query() != "h文it" {
		t.Fatalf("commit lost the insertion point: %q", st.Query())
	}
	st.Begin(st.Query())
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyZ)
	if st.Query() != "hit" || st.Loading() {
		t.Fatalf("same-text submission lost undo or kept the request, text=%q", st.Query())
	}
}

func TestInactiveAndStolenReleasesCannotActivate(t *testing.T) {
	rows := hits(t, searchresults.NewDocument("note", "initial", "Notes", "file", "hit\nhit\nhit"), "hit")
	for _, mode := range []string{"ancestor", "chain", "hidden", "secondary", "middle"} {
		t.Run(mode, func(t *testing.T) {
			var st searchresults.State
			st.Apply(st.Begin("hit"), searchresults.Batch{Results: rows, Complete: true})
			ancestor, chain, hidden := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
			calls := 0
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Translate(14, 10)).Disabled(ancestor).Hidden(hidden).Children(func() {
					searchresults.Panel(&st, searchresults.Options{Width: 800, OnSearch: func(searchresults.Request) { calls++ }, OnOpen: func(searchresults.Result) { calls++ }}).Disabled(chain)
				})
			}, testkit.WithSize(860, 510), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			source := tt.MustFind("Search files").Center()
			for _, label := range []string{"Search", "Next match", "Open source ↗", "Notes · file · 2:1"} {
				target := tt.MustFind(label).Center()
				switch mode {
				case "secondary", "middle":
					button := 1
					if mode == "middle" {
						button = 2
					}
					tt.Press(source, 0)
					tt.PressButton(target, button, 1)
					tt.ReleaseButton(target, 0)
					tt.ReleaseButton(target, button)
				default:
					disabled := map[string]*ui.Signal[bool]{"ancestor": ancestor, "chain": chain, "hidden": hidden}[mode]
					tt.Press(target, 0)
					disabled.Set(true)
					tt.Release(target)
					disabled.Set(false)
					tt.Frame()
				}
				got, ok := st.Selected()
				if !ok || got.ID() != rows[0].ID() || calls != 0 {
					t.Fatalf("invalid release activated %q: calls=%d selected=%q", label, calls, got.ID())
				}
			}
			tt.ClickAt(tt.MustFind("Open source ↗").Center())
			if calls != 1 {
				t.Fatal("fresh primary click did not open the source")
			}
		})
	}
}

func TestVirtualViewportAndIdleCost(t *testing.T) {
	for _, n := range []int{30, 5000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			var st searchresults.State
			rows := hits(t, searchresults.NewDocument("doc", "initial", "notes", "file", strings.Repeat("hit\n", n)), "hit")
			if !st.Apply(st.Begin("hit"), searchresults.Batch{Results: rows, Complete: true}) {
				t.Fatal("rejected rows")
			}
			tt := testkit.New(t, func() { searchresults.Panel(&st, searchresults.Options{Width: 820}) }, testkit.WithSize(860, 510), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.SetDirection(ui.RightToLeft)
			tt.MustClick("Search files")
			tt.Key(0, ui.KeyDown)
			before := tt.Stats()
			tt.Key(0, ui.KeyEnd)
			after := tt.Stats()
			r, _ := st.Selected()
			checkHit(t, r, rows[n-1])
			last := tt.MustFind(fmt.Sprintf("notes · file · %d:1", n))
			list := tt.MustFind("Text matches")
			if last.Y < list.Y || last.Y+last.H > list.Y+list.H+1 || list.X < 400 {
				t.Fatalf("RTL end row=%v list=%v", last, list)
			}
			t.Logf("mount nodes=%d end nodes=%d", before.Made, after.Made-before.Made)
			if before.Made > 600 || after.Made-before.Made > 250 {
				t.Fatal("list constructed more than its viewport")
			}
			tt.Advance(time.Second)
			if tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("idle timers=%d", tt.Timers())
			}
		})
	}
}

func TestRevealSurvivesNativeLanguageRemount(t *testing.T) {
	var st searchresults.State
	doc := searchresults.NewDocument("doc", "initial", "Title", "", "hit and hit")
	rows := hits(t, doc, "hit")
	st.Apply(st.Begin("hit"), searchresults.Batch{Results: rows, Complete: true})
	reader := editor.State{Buffer: editor.NewBuffer(doc.Text()), ReadOnly: true}
	reveals := 0
	tt := testkit.New(t, func() {
		searchresults.Panel(&st, searchresults.Options{Width: 800, Preview: func(p searchresults.Preview) ui.Element {
			p.OnReveal(func(hit searchresults.Result) {
				reveals++
				m := hit.Match()
				reader.Select(m.Start, m.End)
				reader.Refresh()
			})
			return codeeditor.CodeEditor(&reader, codeeditor.Options{Label: prop.Str("reader"), Height: 240})
		}})
	})
	tt.Frame()
	reader.Select(4, 7)
	reader.Refresh()
	tt.SetLocale("zh-Hans")
	tt.SetLocale("en")
	if reveals != 1 || reader.SelectedText() != "and" {
		t.Fatalf("language changes replayed selection, reveals=%d text=%q", reveals, reader.SelectedText())
	}
}

func TestLoadingAndFadeStopOnHideOrClose(t *testing.T) {
	var st searchresults.State
	req := st.Begin("hit")
	hide := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		searchresults.Panel(&st, searchresults.Options{Width: 800}).Hidden(hide)
	})
	tt.Advance(200 * time.Millisecond)
	if tt.Timers() == 0 {
		t.Fatal("loading indicator was not scheduled")
	}
	hide.Set(true)
	tt.Frame()
	if tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatal("hidden loading indicator did not stop")
	}
	hide.Set(false)
	tt.Frame()
	if tt.Timers() == 0 {
		t.Fatal("loading indicator did not resume")
	}
	st.Reset()
	tt.Frame()
	if tt.Timers() != 0 || tt.FrameRequested() || st.Apply(req, searchresults.Batch{Complete: true}) {
		t.Fatal("close did not retire the pending request and animations")
	}
}

func TestRTLSelectionFollowsRawTheme(t *testing.T) {
	var st searchresults.State
	rows := hits(t, searchresults.NewDocument("note", "initial", "notes", "file", "hit\nhit"), "hit")
	st.Apply(st.Begin("hit"), searchresults.Batch{Results: rows, Complete: true})
	light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	raw := ui.NewSignal(light.Theme)
	tt := testkit.New(t, func() {
		ui.Themed(raw).Style(s.Size(s.Fill)).Children(func() {
			searchresults.Panel(&st, searchresults.Options{Width: 800})
		})
	}, testkit.WithSize(820, 510), testkit.WithReduceMotion(true))
	tt.SetDirection(ui.RightToLeft)
	for _, app := range []*theme.Appearance{black, dark, light} {
		raw.Set(app.Theme)
		tt.Frame()
		r := tt.MustFind("notes · file · 1:1")
		want := app.Tokens().Selection.Mark
		if got := tt.Image().RGBAAt(int(r.X+r.W)-5, int(r.Y+20)); got.R != want.R || got.G != want.G || got.B != want.B {
			t.Fatalf("leading mark=%v want=%v", got, want)
		}
		tt.Frame()
		base := app.Tokens().Surface.Canvas
		if app == dark {
			base = app.Tokens().Surface.Inset
		}
		fill := theme.Composite(app.Tokens().Selection.Surface, base)
		// The renderer rounds premultiplied channels during blending.
		near := func(a, b uint8) bool {
			return a == b || app.Tokens().Selection.Surface.A < 255 && max(a, b)-min(a, b) <= 1
		}
		if got := tt.Image().RGBAAt(int(r.X+20), int(r.Y+32)); !near(got.R, fill.R) || !near(got.G, fill.G) || !near(got.B, fill.B) {
			t.Fatalf("selected surface=%v want=%v", got, fill)
		}
	}
}

func TestHeldSpaceAcrossSelectionRoundTrip(t *testing.T) {
	rows := hits(t, searchresults.NewDocument("note", "initial", "Notes", "file", "hit hit hit"), "hit")
	p := newActionPanel(t, 900, rows)
	p.tabTo(t, "Open source ↗")
	p.tester.KeyPress(0, ui.KeySpace)
	p.state.Select(rows[0].ID())
	p.state.Select(rows[1].ID())
	p.tester.Frame()
	p.tester.KeyRelease(0, ui.KeySpace)
	if len(p.opened) != 0 {
		t.Fatal("old key release opened a reselected hit")
	}
	p.tester.Key(0, ui.KeySpace)
	if len(p.opened) != 1 {
		t.Fatal("fresh Space could not open the selection")
	}
}

func TestFadeStopsImmediatelyOnReducedMotion(t *testing.T) {
	reveal := ui.NewSignal(uint64(0))
	reduced := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			e := ui.Box().Style(s.Size(120, 60), s.Background(s.Palette.Text))
			searchresults.FadePreview(e, reveal.Get)
		})
	})
	settled := tt.Image().RGBAAt(20, 20)
	reveal.Set(1)
	tt.Frame()
	before := tt.Stats()
	tt.Frame()
	after := tt.Stats()
	if after.Made != before.Made || after.Measured != before.Measured || after.Arranged != before.Arranged || after.Restyled != before.Restyled || tt.Image().RGBAAt(20, 20) == settled {
		t.Fatalf("fade did work beyond painting or did not animate: %+v -> %+v", before, after)
	}
	reduced.Set(true)
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 || tt.Image().RGBAAt(20, 20) != settled {
		t.Fatal("motion reduction failed to stop the fade")
	}
	reveal.Set(2)
	reduced.Set(false)
	tt.Frame()
	if tt.FrameRequested() || tt.Image().RGBAAt(20, 20) != settled {
		t.Fatal("resumed motion replayed an earlier reveal")
	}
	reveal.Set(0)
	tt.Frame()
	reveal.Set(2)
	tt.Frame()
	if tt.FrameRequested() || tt.Image().RGBAAt(20, 20) != settled {
		t.Fatal("returning from a hidden preview replayed an earlier reveal")
	}
}

func TestSearchPressCannotOutliveItsInput(t *testing.T) {
	for _, change := range []string{"close", "restore text", "new request"} {
		t.Run(change, func(t *testing.T) {
			var st searchresults.State
			st.SetQuery("hit")
			calls := 0
			tt := testkit.New(t, func() {
				searchresults.Panel(&st, searchresults.Options{
					Width: 800, OnSearch: func(searchresults.Request) { calls++ },
				})
			}, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			button := tt.MustFind("Search").Center()
			tt.Press(button, 0)
			switch change {
			case "close":
				st.Reset()
			case "restore text":
				st.SetQuery("other")
				st.SetQuery("hit")
			case "new request":
				st.Begin("hit")
			}
			tt.Release(button)
			if calls != 0 {
				t.Fatal("stale release submitted a query")
			}
			tt.ClickAt(button)
			if calls != 1 {
				t.Fatal("fresh search could not submit")
			}
		})
	}
}

func TestManyPreviewDocumentsReuseReadersUntilBatchReplacement(t *testing.T) {
	var st searchresults.State
	const count = 80
	var rows []searchresults.Result
	for i := range count {
		id := fmt.Sprint(i)
		rows = append(rows, hits(t, searchresults.NewDocument(id, "1", id, "", "hit"), "hit")...)
	}
	req := st.Begin("hit")
	if !st.Apply(req, searchresults.Batch{Results: rows}) {
		t.Fatal("rejected initial batch")
	}
	mounts, active := 0, 0
	tt := testkit.New(t, func() {
		searchresults.Panel(&st, searchresults.Options{
			Width: 880, Height: 460,
			Preview: func(p searchresults.Preview) ui.Element {
				mounts++
				active++
				ui.OnCleanup(func() { active-- })
				return ui.Text(p.Document.ID())
			},
		})
	}, testkit.WithSize(900, 530), testkit.WithReduceMotion(true))
	for _, row := range rows {
		st.Select(row.ID())
		tt.Frame()
	}
	for i := count - 1; i >= 0; i-- {
		st.Select(rows[i].ID())
		tt.Frame()
	}
	if mounts != count || active != count {
		t.Fatalf("revisited %d documents, mounted %d, retained %d", count, mounts, active)
	}
	if !st.Apply(req, searchresults.Batch{Results: rows[:2], Complete: true}) {
		t.Fatal("rejected replacement batch")
	}
	tt.Frame()
	if mounts != count || active != 2 {
		t.Fatalf("after eviction mounted %d, retained %d", mounts, active)
	}
}

func TestReplacementUnderSameAutomationKeys(t *testing.T) {
	var state searchresults.State
	request := state.Begin("hit")
	first := searchresults.NewDocument("a", "v1", "First", "a", "hit one")
	second := searchresults.NewDocument("a", "v1", "Second", "a", "hit two")
	state.Apply(request, searchresults.Batch{Results: hits(t, first, "hit")})
	var mounted []*searchresults.Document
	tt := testkit.New(t, func() {
		searchresults.Panel(&state, searchresults.Options{Width: 840, Preview: func(p searchresults.Preview) ui.Element {
			mounted = append(mounted, p.Document)
			return ui.Text(p.Document.Text())
		}})
	}, testkit.WithSize(860, 500), testkit.WithReduceMotion(true))
	if !state.Apply(request, searchresults.Batch{Results: hits(t, second, "hit")}) {
		t.Fatal("replacement rejected")
	}
	tt.Frame()
	if len(mounted) != 2 || mounted[0] != first || mounted[1] != second || !tt.HasText("Second") || tt.HasText("First") || tt.HasText("hit one") {
		t.Fatalf("stale hit or preview after replacement: mounts=%d text=%v", len(mounted), tt.Texts())
	}
}

func TestWideningWithMissingReader(t *testing.T) {
	var st searchresults.State
	rows := hits(t, searchresults.NewDocument("a", "1", "", "", "hit hit"), "hit")
	st.Apply(st.Begin("hit"), searchresults.Batch{Results: rows})
	h := testkit.New(t, func() {
		searchresults.Panel(&st, searchresults.Options{
			Preview: func(searchresults.Preview) ui.Element { return ui.Element{} },
		})
	}, testkit.WithSize(430, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	st.FocusQuery()
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if !h.Focused("← Search results") {
		t.Fatal("back not focused")
	}
	h.Resize(900, 520)
	h.Frame()
	if !h.Focused("Text matches") {
		t.Fatal("widening lost list focus without a reader")
	}
}

func TestRevealWaitsForAvailablePanel(t *testing.T) {
	for _, mode := range []string{"hidden", "disabled", "offscreen"} {
		t.Run(mode, func(t *testing.T) {
			var st searchresults.State
			rows := hits(t, searchresults.NewDocument("a", "1", "", "", "hit hit"), "hit")
			st.Apply(st.Begin("hit"), searchresults.Batch{Results: rows})
			blocked := ui.NewSignal(true)
			reveals := 0
			h := testkit.New(t, func() {
				panel := searchresults.Panel(&st, searchresults.Options{
					Preview: func(p searchresults.Preview) ui.Element {
						p.OnReveal(func(r searchresults.Result) { reveals++ })
						return ui.Box().TabStop(true)
					},
				})
				switch mode {
				case "hidden":
					panel.Hidden(blocked)
				case "disabled":
					panel.Disabled(blocked)
				case "offscreen":
					panel.Style(s.Position(s.Absolute), s.Width(860), s.Top(func() float32 {
						if blocked.Get() {
							return 600
						}
						return 0
					}))
				}
			}, testkit.WithSize(900, 520), testkit.WithReduceMotion(true))
			h.Frame()
			if reveals != 0 {
				t.Errorf("revealed %d times before availability", reveals)
			}
			blocked.Set(false)
			h.Frame()
			h.Frame()
			if reveals != 1 {
				t.Fatalf("reveals after becoming available = %d, want 1", reveals)
			}
			blocked.Set(true)
			h.Frame()
			blocked.Set(false)
			h.Frame()
			h.Frame()
			if reveals != 1 {
				t.Error("same selection was revealed again")
			}
		})
	}
}
