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
				} else if sel != "" || clip != "sentinel" {
					t.Errorf("abc -> %q, clipboard=%q", sel, clip)
				} else {
					h.ClickRect(h.MustAccessByRole(ui.RoleTextField, b.Title).Bounds)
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
