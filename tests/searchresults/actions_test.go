package searchresults_test

import (
	"testing"

	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/searchresults"
)

type actionPanel struct {
	state   searchresults.State
	request searchresults.Request
	tester  *testkit.Harness
	before  func()
	after   func()
	opened  []searchresults.Result
}

func newActionPanel(t *testing.T, width float32, rows []searchresults.Result) *actionPanel {
	t.Helper()
	p := new(actionPanel)
	p.request = p.state.Begin("hit")
	if !p.state.Apply(p.request, searchresults.Batch{Results: rows}) || !p.state.Select(rows[1].ID()) {
		t.Fatal("could not select the middle hit")
	}
	p.tester = testkit.New(t, func() {
		ui.Column().Style(style.Size(style.Fill)).ObserveInput(func(ui.InputEvent) {
			if f := p.before; f != nil {
				p.before = nil
				f()
			}
		}).Children(func() {
			searchresults.Panel(&p.state, searchresults.Options{
				Width:  width,
				OnOpen: func(r searchresults.Result) { p.opened = append(p.opened, r) },
				Preview: func(_ searchresults.Preview) ui.Element {
					return ui.Box().Style(style.Size(style.Fill)).Label("Reader").TabStop(true)
				},
			}).ObserveInput(func(ui.InputEvent) {
				// The host can adopt a receipt during input capture before
				// MyGo runs the button or shortcut action.
				if f := p.after; f != nil {
					p.after = nil
					f()
				}
			})
		})
	}, testkit.WithSize(900, 520), testkit.WithReduceMotion(true))
	p.tester.SetLocale("en")
	return p
}

func TestOpenShortcutUsesTheDisplayedHit(t *testing.T) {
	rows := hits(t, searchresults.NewDocument("notes", "1", "Notes", "notes.txt", "hit hit hit"), "hit")
	replacement := hits(t, searchresults.NewDocument("notes", "2", "Notes", "notes.txt", "hit hit hit"), "hit")
	for _, focus := range []string{"Text matches", "Reader"} {
		t.Run(focus, func(t *testing.T) {
			p := newActionPanel(t, 430, rows)
			p.focus(t, focus)
			p.before = func() {
				if !p.state.Apply(p.request, searchresults.Batch{Results: replacement}) {
					t.Fatal("replacement rejected")
				}
			}
			p.tester.Key(ui.Alt, ui.KeyEnter)
			if len(p.opened) != 0 || !p.tester.Focused(focus) {
				t.Fatal("shortcut opened a replacement or moved focus")
			}
			p.tester.Key(ui.Alt, ui.KeyEnter)
			if len(p.opened) != 1 {
				t.Fatal("fresh shortcut did not open the displayed replacement")
			}
			checkHit(t, p.opened[0], replacement[1])
		})
	}
}

func (p *actionPanel) focus(t *testing.T, label string) {
	t.Helper()
	if err := p.tester.Click("Search files"); err != nil {
		t.Fatal(err)
	}
	if label != "Search files" {
		p.tester.Key(0, ui.KeyDown)
	}
	if label == "Reader" {
		p.tester.Key(0, ui.KeyEnter)
	}
	if !p.tester.Focused(label) {
		t.Fatalf("could not focus %q", label)
	}
}

func (p *actionPanel) pressButton(t *testing.T, name string) func() {
	t.Helper()
	b, ok := p.tester.AccessByRole(ui.RoleButton, name)
	if !ok || b.Disabled || b.Bounds.W <= 0 || b.Bounds.H <= 0 {
		t.Fatalf("button %q unavailable: %+v", name, b)
	}
	x, y := b.Bounds.X+b.Bounds.W/2, b.Bounds.Y+b.Bounds.H/2
	p.tester.Press(ui.Point{X: x, Y: y}, 0)
	return func() { p.tester.Release(ui.Point{X: x, Y: y}) }
}

func (p *actionPanel) tabTo(t *testing.T, name string) {
	t.Helper()
	for range p.tester.AccessAll() {
		if p.tester.Focused(name) {
			return
		}
		p.tester.Key(0, ui.KeyTab)
	}
	t.Fatalf("could not tab to %q", name)
}

func checkHit(t *testing.T, got, want searchresults.Result) {
	t.Helper()
	if got.ID() != want.ID() || got.Document() != want.Document() || got.Match() != want.Match() {
		t.Fatalf("hit = %q %p %+v, want %q %p %+v", got.ID(), got.Document(), got.Match(), want.ID(), want.Document(), want.Match())
	}
}

func TestPanelActionsAfterRefresh(t *testing.T) {
	doc := func(id, version string) *searchresults.Document {
		return searchresults.NewDocument(id, version, id, id, "hit hit")
	}
	hit := func(id string, d *searchresults.Document, at int) searchresults.Result {
		t.Helper()
		r, err := searchresults.NewResult(id, d, searchresults.Range{Start: at, End: at + 3})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	a, b, c := hit("a", doc("a", "1"), 0), hit("b", doc("b", "1"), 0), hit("c", doc("c", "1"), 0)
	d := hit("d", doc("d", "1"), 0)
	other := hit("b", d.Document(), 0)
	newer := hit("b", doc("b", "2"), 0)
	moved := hit("b", b.Document(), 4)
	rows := []searchresults.Result{a, b, c}
	batch := func(rows ...searchresults.Result) func(*actionPanel) bool {
		return func(p *actionPanel) bool {
			return p.state.Apply(p.request, searchresults.Batch{Results: rows, Complete: true})
		}
	}
	var none searchresults.Result
	for _, tc := range []struct {
		name       string
		update     func(*actionPanel) bool
		selected   searchresults.Result // after the host update
		prev, next searchresults.Result // zero when the step must do nothing
		open       bool
	}{
		{"stable", nil, b, a, c, true},
		{"append", batch(a, b, c, d), b, a, c, true},
		{"reorder", batch(d, c, b, a), b, c, a, true},
		{"first of two", batch(b, a), b, none, a, true},
		{"last of two", batch(c, b), b, c, none, true},
		{"only", batch(b), b, none, none, true},
		{"fallback", batch(a, c, d), c, none, none, false},
		{"new source", batch(a, other, c), other, none, none, false},
		{"new version", batch(a, newer, c), newer, none, none, false},
		{"new range", batch(a, moved, c), moved, none, none, false},
		{"invalid receipt", func(p *actionPanel) bool { return !batch(b, b)(p) }, b, a, c, true},
		{"empty", batch(), none, none, none, false},
		{"failure", func(p *actionPanel) bool {
			return p.state.Apply(p.request, searchresults.Batch{Error: "Unavailable", Results: rows})
		}, none, none, none, false},
		{"edit", func(p *actionPanel) bool { p.state.SetQuery("changed"); return true }, none, none, none, false},
		{"begin", func(p *actionPanel) bool { p.state.Begin("hit"); return true }, none, none, none, false},
		{"close", func(p *actionPanel) bool { p.state.Reset(); return true }, none, none, none, false},
		{"resubmit", func(p *actionPanel) bool {
			p.request = p.state.Begin("hit")
			return batch(b, a, c)(p)
		}, b, none, none, false},
	} {
		for _, input := range []struct{ action, method string }{
			{"Previous match", "click"}, {"Next match", "click"}, {"Open source ↗", "click"},
			{"Previous match", "Space"}, {"Next match", "Space"}, {"Open source ↗", "Space"},
			{"Text matches", "Alt+Enter"}, {"Reader", "Alt+Enter"},
		} {
			action := input.action
			t.Run(tc.name+"/"+action+"/"+input.method, func(t *testing.T) {
				width := float32(900)
				if action == "Next match" || action == "Reader" {
					width = 430
				}
				p := newActionPanel(t, width, rows)
				if width < 700 && input.method != "Alt+Enter" {
					p.focus(t, "Reader")
				}
				var run func()
				want, focus := tc.selected, action
				switch input.method {
				case "Alt+Enter":
					p.focus(t, action)
					run = func() { p.tester.Key(ui.Alt, ui.KeyEnter) }
				case "Space":
					p.tabTo(t, action)
					run = func() { p.tester.Key(0, ui.KeySpace) }
				case "click":
					if action != "Open source ↗" {
						focus = "Search files"
						p.focus(t, focus)
					}
					run = p.pressButton(t, action)
				}
				isStep := action == "Next match" || action == "Previous match"
				if isStep {
					step := tc.prev
					if action == "Next match" {
						step = tc.next
					}
					if step.ID() != "" {
						want, focus = step, "Reader"
					}
				}
				p.after = func() {
					if tc.update != nil && !tc.update(p) {
						t.Fatal("unexpected receipt disposition")
					}
				}
				run()
				if p.after != nil {
					t.Fatal("host update did not run")
				}
				got, ok := p.state.Selected()
				if ok != (want.ID() != "") {
					t.Fatalf("selected = %q, available = %t", got.ID(), ok)
				}
				checkHit(t, got, want)
				if !isStep && tc.open {
					if len(p.opened) != 1 {
						t.Fatalf("open count = %d, want 1", len(p.opened))
					}
					checkHit(t, p.opened[0], b)
				} else if len(p.opened) != 0 {
					r := p.opened[0]
					t.Fatalf("unexpected open of %s@%s %+v", r.Document().ID(), r.Document().Version(), r.Match())
				}
				if !ok {
					focus = "Search files"
				}
				if tc.name == "resubmit" && width < 700 && focus != "Search files" {
					// Begin returns the narrow panel to its list.
					if _, visible := p.tester.AccessNamed("Text matches"); !visible || p.tester.Focused("Reader") {
						t.Fatal("retired shortcut reentered the reader")
					}
				} else if !p.tester.Focused(focus) {
					b, found := p.tester.AccessByRole(ui.RoleButton, focus)
					if !found || !b.Disabled || p.tester.Focused("Reader") {
						t.Fatalf("expected focus on %q", focus)
					}
				}
			})
		}
	}
}

func TestHeldResultButtonAndFreshClicks(t *testing.T) {
	rows := hits(t, searchresults.NewDocument("notes", "1", "Notes", "notes.txt", "hit hit hit"), "hit")
	for _, action := range []string{"Previous match", "Next match", "Open source ↗"} {
		t.Run(action, func(t *testing.T) {
			p := newActionPanel(t, 900, rows)
			p.focus(t, "Search files")
			release := p.pressButton(t, action)
			newRows := hits(t, searchresults.NewDocument("notes", "2", "Notes", "notes.txt", "hit hit hit"), "hit")
			if !p.state.Apply(p.request, searchresults.Batch{Results: newRows}) {
				t.Fatal("new version rejected")
			}
			p.tester.Frame()
			p.tester.Frame()
			release()
			got, _ := p.state.Selected()
			checkHit(t, got, newRows[1])
			if len(p.opened) != 0 || p.tester.Focused("Reader") {
				t.Fatal("held button acted on the replacement")
			}
			p.tabTo(t, action)
			p.tester.Key(0, ui.KeySpace)
			got, _ = p.state.Selected()
			switch action {
			case "Open source ↗":
				p.tester.Key(0, ui.KeyEnter)
				if len(p.opened) != 2 {
					t.Fatalf("two fresh activations opened %d sources", len(p.opened))
				}
				for _, opened := range p.opened {
					checkHit(t, opened, newRows[1])
				}
			case "Previous match":
				checkHit(t, got, newRows[0])
			case "Next match":
				checkHit(t, got, newRows[2])
			}
		})
	}
}

func TestHeldResultButtonsAcrossCompatibleBatches(t *testing.T) {
	rows := hits(t, searchresults.NewDocument("notes", "1", "Notes", "notes.txt", "hit hit hit hit"), "hit")
	for _, tc := range []struct {
		name  string
		batch []searchresults.Result
		at    int // position of the original middle hit in this batch
	}{
		{"unchanged", rows[:3], 1},
		{"append", rows, 1},
		{"reorder", []searchresults.Result{rows[3], rows[2], rows[1], rows[0]}, 2},
	} {
		for i, button := range []string{"Previous match", "Open source ↗", "Next match"} {
			step := i - 1
			t.Run(tc.name+"/"+button, func(t *testing.T) {
				p := newActionPanel(t, 900, rows[:3])
				release := p.pressButton(t, button)
				if !p.state.Apply(p.request, searchresults.Batch{Results: tc.batch, Complete: true}) {
					t.Fatal("compatible final batch rejected")
				}
				p.tester.Frame()
				p.tester.Frame()
				release()
				for activation := 1; activation <= 2; activation++ {
					if activation == 2 {
						p.state.Select(rows[1].ID())
						p.tester.Frame()
						p.pressButton(t, button)()
					}
					got, _ := p.state.Selected()
					checkHit(t, got, tc.batch[tc.at+step])
					if step == 0 {
						if len(p.opened) != activation {
							t.Fatalf("open count = %d, want %d", len(p.opened), activation)
						}
						checkHit(t, p.opened[activation-1], rows[1])
						if !p.tester.Focused(button) {
							t.Fatal("open moved focus away from the button")
						}
					} else if len(p.opened) > 0 || !p.tester.Focused("Reader") {
						t.Fatal("step did not focus the reader without opening")
					}
				}
			})
		}
	}
}

func TestPreviewEntryAfterReplacement(t *testing.T) {
	rows := hits(t, searchresults.NewDocument("notes", "1", "Notes", "notes.txt", "hit\nhit\nhit"), "hit")
	replacement := hits(t, searchresults.NewDocument("notes", "2", "Notes", "notes.txt", "hit\nhit\nhit"), "hit")
	for _, action := range []string{"row click", "list submit"} {
		t.Run(action, func(t *testing.T) {
			p := newActionPanel(t, 430, rows)
			p.focus(t, "Text matches")
			run := func() { p.tester.Key(0, ui.KeyEnter) }
			if action == "row click" {
				r, ok := p.tester.Find("Notes · notes.txt · 3:1")
				if !ok {
					t.Fatal("third row not found")
				}
				x, y := r.X+20, r.Y+20
				p.tester.Press(ui.Point{X: x, Y: y}, 0)
				run = func() { p.tester.Release(ui.Point{X: x, Y: y}) }
			}
			p.after = func() {
				if !p.state.Apply(p.request, searchresults.Batch{Results: replacement}) {
					t.Fatal("replacement rejected")
				}
			}
			run()
			got, _ := p.state.Selected()
			checkHit(t, got, replacement[1])
			if !p.tester.Focused("Text matches") {
				t.Fatal("stale entry moved focus out of the results")
			}
		})
	}
}

func TestHeldStepAcrossEmptyBatch(t *testing.T) {
	rows := hits(t, searchresults.NewDocument("notes", "1", "Notes", "notes.txt", "hit hit hit"), "hit")
	p := newActionPanel(t, 900, rows)
	p.focus(t, "Search files")
	release := p.pressButton(t, "Next match")
	if !p.state.Apply(p.request, searchresults.Batch{}) {
		t.Fatal("empty partial batch rejected")
	}
	p.tester.Frame()
	if !p.state.Apply(p.request, searchresults.Batch{Results: rows}) {
		t.Fatal("subsequent batch rejected")
	}
	p.tester.Frame()
	release()
	got, _ := p.state.Selected()
	checkHit(t, got, rows[0])
	if !p.tester.Focused("Search files") {
		t.Fatal("retired press took focus")
	}
}

func TestRowClickFollowsItsHitWithinTheSearch(t *testing.T) {
	rows := hits(t, searchresults.NewDocument("notes", "1", "Notes", "notes.txt", "hit\nhit\nhit"), "hit")
	for _, tc := range []struct {
		name    string
		restart bool
		batch   []searchresults.Result
		want    searchresults.Result
		focus   string
	}{
		{"other selection removed", false, []searchresults.Result{rows[2], rows[0]}, rows[2], "Reader"},
		{"new search reuses hit", true, []searchresults.Result{rows[0], rows[2]}, rows[0], "Text matches"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newActionPanel(t, 430, rows)
			p.focus(t, "Text matches")
			r, ok := p.tester.Find("Notes · notes.txt · 3:1")
			if !ok {
				t.Fatal("third row not found")
			}
			x, y := r.X+20, r.Y+20
			p.tester.Press(ui.Point{X: x, Y: y}, 0)
			p.after = func() {
				if tc.restart {
					p.request = p.state.Begin("hit")
				}
				if !p.state.Apply(p.request, searchresults.Batch{Results: tc.batch, Complete: true}) {
					t.Fatal("replacement rejected")
				}
			}
			p.tester.Release(ui.Point{X: x, Y: y})
			got, _ := p.state.Selected()
			checkHit(t, got, tc.want)
			if !p.tester.Focused(tc.focus) {
				t.Fatalf("expected focus on %q", tc.focus)
			}
		})
	}
}

func TestSpacePressWhileBlockedDoesNotFireOnRelease(t *testing.T) {
	rows := hits(t, searchresults.NewDocument("notes", "1", "Notes", "notes.txt", "hit hit hit"), "hit")
	replacement := hits(t, searchresults.NewDocument("notes", "2", "Notes", "notes.txt", "hit hit hit"), "hit")

	p := newActionPanel(t, 900, rows)
	p.tabTo(t, "Open source ↗")
	p.before = func() {
		if !p.state.Apply(p.request, searchresults.Batch{Results: replacement}) {
			t.Fatal("replacement rejected")
		}
	}
	p.tester.KeyPress(0, ui.KeySpace)
	p.tester.KeyUp(0, ui.KeySpace)

	if len(p.opened) != 0 {
		t.Fatalf("Space pressed while blocked fired OnOpen on release: opened=%+v", p.opened)
	}
}
