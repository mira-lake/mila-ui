package threadpanel_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestArtifactCodeSelectionAndScrollFollowRevision(t *testing.T) {
	makeArt := func(id, rev, text string) threadpanel.Artifact {
		return threadpanel.Artifact{
			ID: id, Title: "File " + id, Kind: threadpanel.ArtifactKindData,
			Revisions: []threadpanel.ArtifactRevision{
				{ID: rev, Content: text},
			},
		}
	}

	for _, mode := range []string{"view", "panel"} {
		for _, tc := range []struct {
			name, id, rev  string
			scroll, retain bool
		}{
			{name: "artifact", id: "b", rev: "1"},
			{name: "revision", id: "a", rev: "2"},
			{name: "refresh", id: "a", rev: "1", retain: true},
			{name: "scroll", id: "b", rev: "1", scroll: true},
			{name: "scrollRefresh", id: "a", rev: "1", scroll: true, retain: true},
		} {
			t.Run(mode+"/"+tc.name, func(t *testing.T) {
				old, next := "abc", "xyz more"
				if tc.scroll {
					old, next = strings.Repeat("aa\n", 180), strings.Repeat("bb\n", 180)
				}
				a := makeArt("a", "1", old)
				b := makeArt(tc.id, tc.rev, next)
				art := ui.NewSignal(&a)
				items := []threadpanel.Artifact{a}
				if b.ID != a.ID {
					items = append(items, b)
				}
				data := ui.NewSignal(&threadpanel.ArtifactsData{Items: items})

				var v threadpanel.ArtifactViewState
				p := threadpanel.ArtifactsState{SelectedID: a.ID}
				code := &v.Code
				if mode == "panel" {
					code = &p.CodeState
				}

				h := testkit.New(t, func() {
					if mode == "view" {
						threadpanel.ArtifactView(&v, art, threadpanel.ArtifactViewOptions{})
					} else {
						threadpanel.ArtifactsPanel(&p, data, threadpanel.ArtifactsOptions{})
					}
				}, testkit.WithSize(960, 640))

				h.SettleFrames(3)

				if tc.scroll {
					code.Editor().SetScrollY(77)
					h.SettleFrames(2)
					if code.Editor().ScrollY() != 77 {
						t.Fatal("scroll setup")
					}
				} else {
					h.ClickRect(h.MustAccessByRole(ui.RoleTextField, a.Title).Bounds)
					h.Key(ui.Ctrl, ui.KeyA)

					if code.SelectedSource() != old {
						t.Fatal("select all failed")
					}
					h.SetClipboard("sentinel")
				}

				switch {
				case mode == "view":
					art.Set(&b)
				case b.ID != a.ID:
					p.SelectedID = b.ID
					p.Refresh()
				default:
					data.Set(&threadpanel.ArtifactsData{
						Items: []threadpanel.Artifact{b},
					})
				}

				h.SettleFrames(3)

				if code.Source() != next ||
					code.Editor().Buffer.String() != next {
					t.Fatal("wrong source")
				}

				if tc.scroll {
					want := 0.0
					if tc.retain {
						want = 77
					}
					if y := code.Editor().ScrollY(); y != want {
						t.Errorf("scroll 77 -> %v", y)
					}
					return
				}

				sel := code.SelectedSource()
				h.Key(ui.Ctrl, ui.KeyC)
				clip := h.Clipboard()

				if tc.retain {
					if sel != "xyz" || clip != "xyz" {
						t.Error("same revision lost range")
					}
				} else if sel != "" || clip == "xyz" {
					t.Errorf("abc -> %q, clipboard=%q", sel, clip)
				} else {
					if !code.Editor().Focused() {
						t.Fatal("editor lost focus")
					}
					h.Key(ui.Ctrl, ui.KeyA)
					h.Key(ui.Ctrl, ui.KeyC)
					if h.Clipboard() != next {
						t.Fatalf("fresh copy = %q", h.Clipboard())
					}
				}
			})
		}
	}
}

func TestArtifactViewCodePosition(t *testing.T) {
	for _, id := range []string{"", "v1"} {
		t.Run("revision="+id, func(t *testing.T) {
			text := strings.Repeat(strings.Repeat("hello ", 50)+"\n", 100)
			rev := threadpanel.ArtifactRevision{ID: id, Content: text}
			a := threadpanel.Artifact{ID: "a", Title: "File", Kind: threadpanel.ArtifactKindData, Revisions: []threadpanel.ArtifactRevision{rev}}
			art := ui.NewSignal(&a)
			current := ui.NewSignal(rev)
			show := ui.NewSignal(true)
			var state threadpanel.ArtifactViewState
			code := &state.Code
			code.SetSource(text)
			code.Select(0, 5)
			editor := code.Editor()
			editor.SetScrollY(77)
			h := testkit.New(t, func() {
				ui.Show(show, func() { threadpanel.ArtifactView(&state, art, threadpanel.ArtifactViewOptions{Revision: current.Get}) })
			}, testkit.WithSize(960, 640))
			check := func(sel string, x float32, y float64) {
				t.Helper()
				h.SettleFrames(3)
				if code.SelectedSource() != sel || editor.ScrollX() != x || editor.ScrollY() != y {
					t.Fatalf("selection = %q, scroll = %v,%v, want %q at %v,%v", code.SelectedSource(), editor.ScrollX(), editor.ScrollY(), sel, x, y)
				}
			}
			check("hello", 0, 77)
			h.ClickRect(h.MustAccessByRole(ui.RoleTextField, a.Title).Bounds)
			code.Select(0, 5)
			editor.SetScrollX(32)
			editor.SetScrollY(77)
			check("hello", 32, 77)
			rev.Content += "more"
			current.Set(rev)
			check("hello", 32, 77)
			if !editor.Focused() || code.Source() != rev.Content {
				t.Fatal("append lost focus or failed to refresh")
			}
			show.Set(false)
			h.Frame()
			show.Set(true)
			check("hello", 32, 77)
			show.Set(false)
			h.Frame()
			b := a
			b.ID = "b"
			art.Set(&b)
			show.Set(true)
			check("", 0, 0)
		})
	}
}

func TestArtifactVersionPreservesProvenanceFocus(t *testing.T) {
	a := threadpanel.Artifact{ID: "a", Title: "File", Kind: threadpanel.ArtifactKindData, SourceTurnID: "turn",
		Revisions: []threadpanel.ArtifactRevision{{ID: "1", Content: "one"}, {ID: "2", Content: "two"}}}
	data := ui.NewSignal(&threadpanel.ArtifactsData{Items: []threadpanel.Artifact{a}})
	state := threadpanel.ArtifactsState{SelectedID: a.ID}
	h := testkit.New(t, func() {
		threadpanel.ArtifactsPanel(&state, data, threadpanel.ArtifactsOptions{OnJumpToTurn: func(string, string) {}})
	}, testkit.WithSize(960, 760))
	h.SetLocale("en")
	h.SettleFrames(3)
	h.MustFocus("Show in conversation")
	state.SelectedVersions = map[string]string{"a": "1"}
	state.Refresh()
	h.SettleFrames(3)
	if !h.Focused("Show in conversation") || state.CodeState.Source() != "one" {
		t.Fatalf("provenance focus = %t, source = %q", h.Focused("Show in conversation"), state.CodeState.Source())
	}
}
