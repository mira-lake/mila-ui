package filetree_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

type treeRoute struct {
	mode string
	away bool
}

func (r *treeRoute) build(c *ui.Context, build func()) {
	host := ui.Column(c).FillWidth().Height(300)
	switch r.mode {
	case "hidden":
		host.Hidden(r.away)
	case "disabled":
		host.Disabled(r.away)
	case "clipped":
		if r.away {
			host.Translate(0, 600)
		}
	case "unmounted":
		if r.away {
			return
		}
	}
	host.Children(build)
	if r.mode == "late-disabled" {
		host.Disabled(r.away)
	}
}

func (r *treeRoute) set(tt *ui.Tester, away bool) {
	r.away = away
	if r.mode == "window" {
		tt.SetWindowHidden(away)
	}
	tt.Frame()
}

func clickFileControl(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatal(err)
	}
}

func TestUnavailableMenuReturnsEscape(t *testing.T) {
	for _, mode := range []string{"hidden", "disabled", "late-disabled", "clipped", "window"} {
		for _, entry := range []string{"row", "toolbar", "embedded"} {
			t.Run(mode+"/"+entry, func(t *testing.T) {
				s := outlineTestTree()
				route := treeRoute{mode: mode}
				escapes := 0
				tt := ui.NewTester(func(c *ui.Context) {
					route.build(c, func() {
						filetree.FileTree(c, &s, filetree.Options{Height: 240, HideHeader: entry == "embedded"})
					})
					c.OnWindowShortcut(0, ui.KeyEscape, func() { escapes++ })
				}, 440, 600)
				tt.SetLocale("en")
				open := func() {
					if entry == "row" {
						if err := tt.RightClick("one.go"); err != nil {
							t.Fatal(err)
						}
					} else {
						clickFileControl(t, tt, "one.go")
						tt.Key(ui.Shift, ui.KeyF10)
					}
					if !tt.HasText("Copy") {
						t.Fatal("menu did not open")
					}
				}
				open()
				route.set(tt, true)
				if mode != "window" {
					tt.Key(0, ui.KeyEscape)
					if escapes != 1 {
						t.Fatal("unavailable menu kept the host Escape")
					}
				}
				route.set(tt, false)
				if tt.HasText("Copy") {
					t.Fatal("menu returned with the tree")
				}
				open()
				clickFileControl(t, tt, "Copy")
				clickFileControl(t, tt, "Absolute Path")
				if got := tt.Clipboard(); got != "/src/one.go" {
					t.Fatalf("reopened menu copied %q", got)
				}
			})
		}
	}
}

func TestUnavailableTreeNameDraftLifetime(t *testing.T) {
	for _, mode := range []string{"hidden", "disabled", "late-disabled", "clipped", "window", "unmounted"} {
		for _, action := range []filetree.FileTreeAction{filetree.FileTreeRename, filetree.FileTreeNewFile} {
			t.Run(mode+"/"+string(action), func(t *testing.T) {
				s := outlineTestTree()
				route := treeRoute{mode: mode}
				requests, escapes := 0, 0
				tt := ui.NewTester(func(c *ui.Context) {
					route.build(c, func() {
						filetree.FileTree(c, &s, filetree.Options{Height: 240, OnAction: func(filetree.FileTreeActionRequest) { requests++ }})
					})
					c.OnWindowShortcut(0, ui.KeyEscape, func() { escapes++ })
				}, 440, 600)
				tt.SetLocale("en")
				clickFileControl(t, tt, "src")
				start := func() {
					if action == filetree.FileTreeRename {
						tt.Key(0, ui.KeyF2)
					} else {
						clickFileControl(t, tt, "New file")
					}
					if !tt.Focused("Name") {
						t.Fatal("name editor did not receive focus")
					}
				}
				start()
				tt.Type("new")
				route.set(tt, true)
				if mode != "window" {
					tt.Key(0, ui.KeyEnter)
					tt.Key(0, ui.KeyEscape)
					if escapes != 1 {
						t.Errorf("host received %d Escapes", escapes)
					}
				}
				route.set(tt, false)
				retained := action == filetree.FileTreeRename && (mode == "hidden" || mode == "clipped")
				if tt.HasText("Name") != retained || requests != 0 || s.Nodes[0].Name != "src" {
					t.Fatalf("unexpected draft across %s: retained=%t requests=%d", mode, tt.HasText("Name"), requests)
				}
				if retained {
					clickFileControl(t, tt, "Name")
					tt.Key(ui.Ctrl, ui.KeyA)
					tt.Key(ui.Ctrl, ui.KeyC)
					if tt.Clipboard() != "new" {
						t.Fatalf("restored name %q", tt.Clipboard())
					}
					tt.Key(ui.Ctrl, ui.KeyZ)
					tt.Key(ui.Ctrl, ui.KeyA)
					tt.Key(ui.Ctrl, ui.KeyC)
					if tt.Clipboard() != "src" {
						t.Fatalf("restored undo produced %q", tt.Clipboard())
					}
					tt.Key(0, ui.KeyEscape)
				}
				clickFileControl(t, tt, "src")
				start()
				tt.Type("fresh")
				tt.Key(0, ui.KeyEnter)
				if requests != 1 {
					t.Fatal("fresh draft did not submit")
				}
			})
		}
	}
}

func TestUnavailableTreeRevokesDragAndHover(t *testing.T) {
	for _, mode := range []string{"hidden", "disabled", "late-disabled", "clipped", "window", "unmounted"} {
		t.Run(mode, func(t *testing.T) {
			s := outlineTestTree()
			s.Nodes[1].Loaded = false
			route := treeRoute{mode: mode}
			type payload interface{ IsValid() bool }
			var active payload
			reads, moves, drops := 0, 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				route.build(c, func() {
					filetree.FileTree(c, &s, filetree.Options{
						Height: 240, AllowExternalDrag: true,
						Read:     func(filetree.FileTreeRead) { reads++ },
						OnAction: func(filetree.FileTreeActionRequest) { moves++ },
					})
				})
				target := ui.Box(c).Size(200, 40).Label("Drop here")
				if p, over := ui.DragOver[payload](target); over && p.IsValid() {
					active = p
				}
				if p, ok := ui.Drop[payload](target); ok && p.IsValid() {
					drops++
				}
			}, 500, 430)
			point := func(label string) (float32, float32) {
				r, ok := tt.Find(label)
				if !ok {
					t.Fatalf("missing %s", label)
				}
				return r.X + 40, r.Y + r.H/2
			}
			x, y := point("one.go")
			dx, dy := point("Drop here")
			hx, hy := point("docs")
			begin := func() {
				tt.Press(x, y)
				tt.Move(x+12, y)
				tt.Move(dx, dy)
				if active == nil || !active.IsValid() {
					t.Fatal("external target did not receive a live row")
				}
			}
			begin()
			tt.Move(hx, hy)
			tt.Advance(300 * time.Millisecond)
			route.set(tt, true)
			if active.IsValid() {
				t.Error("original payload remained valid")
			}
			tt.Advance(time.Second)
			route.set(tt, false)
			tt.Move(hx, hy)
			tt.Advance(700 * time.Millisecond)
			tt.Move(dx, dy)
			tt.Release(dx, dy)
			if active.IsValid() || reads != 0 || moves != 0 || drops != 0 || s.Nodes[1].Expanded {
				t.Fatalf("revoked drag resumed: reads=%d moves=%d drops=%d", reads, moves, drops)
			}
			active = nil
			begin()
			tt.Release(dx, dy)
			if drops != 1 {
				t.Fatal("external target rejected the fresh drag")
			}
		})
	}
}

func TestDragPressCannotCrossUnavailableRoute(t *testing.T) {
	for _, mode := range []string{"hidden", "disabled", "clipped", "window"} {
		t.Run(mode, func(t *testing.T) {
			s := outlineTestTree()
			route := treeRoute{mode: mode}
			moves := 0
			tt := ui.NewTester(func(c *ui.Context) {
				route.build(c, func() {
					filetree.FileTree(c, &s, filetree.Options{Height: 240, OnAction: func(filetree.FileTreeActionRequest) { moves++ }})
				})
			}, 500, 430)
			from, ok := tt.Find("one.go")
			to, okTo := tt.Find("docs")
			if !ok || !okTo {
				t.Fatal("missing drag endpoint")
			}
			x, y := from.X+40, from.Y+from.H/2
			dx, dy := to.X+40, to.Y+to.H/2
			tt.Press(x, y)
			route.set(tt, true)
			route.set(tt, false)
			tt.Move(x+10, y)
			tt.Move(dx, dy)
			tt.Release(dx, dy)
			if moves != 0 {
				t.Fatal("old pointer press started a drag on the restored tree")
			}
			tt.Press(x, y)
			tt.Move(x+10, y)
			tt.Move(dx, dy)
			tt.Release(dx, dy)
			if moves != 1 {
				t.Fatal("restored tree rejected a fresh drag")
			}
		})
	}
}

func TestEditorVisibilityBeforeMountAndAfterSubmit(t *testing.T) {
	for _, hidden := range []bool{true, false} {
		s := outlineTestTree()
		if !s.Edit(s.Item(s.Nodes[0]), filetree.FileTreeRename) {
			t.Fatal("pre-mount draft refused")
		}
		route := treeRoute{mode: "hidden", away: hidden}
		var request filetree.FileTreeActionRequest
		tt := ui.NewTester(func(c *ui.Context) {
			route.build(c, func() {
				filetree.FileTree(c, &s, filetree.Options{Height: 240, OnAction: func(q filetree.FileTreeActionRequest) { request = q }})
			})
		}, 500, 400)
		tt.SetLocale("en")
		route.set(tt, false)
		if hidden {
			if tt.HasText("Name") {
				t.Fatal("draft prepared for a hidden first mount appeared on return")
			}
			continue
		}
		if !tt.Focused("Name") {
			t.Fatal("first visible layout lost its requested draft")
		}
		tt.Type("changed")
		tt.Key(0, ui.KeyEnter)
		route.set(tt, true)
		if request.Name != "changed" || !s.ResolveAction(request, "") {
			t.Fatal("hiding a submitted edit dropped its matching receipt")
		}
		route.set(tt, false)
		if tt.HasText("Name") || tt.HasText("Waiting for the operation…") {
			t.Fatal("settled draft or pending message returned")
		}
	}
}

func TestDragPressCannotFollowReorderedRows(t *testing.T) {
	s := outlineTestTree()
	sortMode := filetree.FileTreeSortHost
	moves := 0
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.Options{Sort: sortMode, OnAction: func(filetree.FileTreeActionRequest) { moves++ }})
	}, 500, 400)
	point := func(label string) (float32, float32) {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		return r.X + 40, r.Y + r.H/2
	}
	x, y := point("one.go")
	tt.Press(x, y)
	sortMode = filetree.FileTreeSortName
	tt.Frame()
	tx, ty := point("docs")
	tt.Move(x+12, y)
	tt.Move(tx, ty)
	tt.Release(tx, ty)
	if moves != 0 {
		t.Fatal("old press moved a row in the reordered projection")
	}
	x, y = point("one.go")
	tt.Press(x, y)
	tt.Move(x+12, y)
	tt.Move(tx, ty)
	tt.Release(tx, ty)
	if moves != 1 {
		t.Fatal("fresh press could not move the original item")
	}
}

func TestRetainedRenameLeavesFocusWithHost(t *testing.T) {
	for _, mode := range []string{"hidden", "clipped"} {
		t.Run(mode, func(t *testing.T) {
			s := outlineTestTree()
			route := treeRoute{mode: mode}
			outside := ""
			tt := ui.NewTester(func(c *ui.Context) {
				route.build(c, func() {
					filetree.FileTree(c, &s, filetree.Options{Height: 240, OnAction: func(filetree.FileTreeActionRequest) {}})
				})
				ui.TextInput(c, &outside).Label("Host field")
			}, 500, 430)
			tt.SetLocale("en")
			clickFileControl(t, tt, "one.go")
			tt.Key(0, ui.KeyF2)
			tt.Type("draft")
			route.set(tt, true)
			clickFileControl(t, tt, "Host field")
			tt.Type("outside")
			route.set(tt, false)
			if outside != "outside" || !tt.Focused("Host field") || !tt.HasText("Name") {
				t.Fatal("restored editor moved focus away from the host")
			}
		})
	}
}

func TestRetainedRenameEndsOnAuthorityChange(t *testing.T) {
	for _, revoke := range []string{"read-only", "no-action", "disabled", "window", "source", "state"} {
		t.Run(revoke, func(t *testing.T) {
			a, b := outlineTestTree(), outlineTestTree()
			current := &a
			route := treeRoute{mode: "hidden"}
			readOnly, disabled := false, false
			requests := 0
			submit := func(filetree.FileTreeActionRequest) { requests++ }
			action := submit
			tt := ui.NewTester(func(c *ui.Context) {
				outer := ui.Column(c).FillWidth()
				outer.Children(func() {
					route.build(c, func() {
						filetree.FileTree(c, current, filetree.Options{Height: 240, ReadOnly: readOnly, OnAction: action})
					})
				})
				outer.Disabled(disabled)
			}, 500, 430)
			tt.SetLocale("en")
			clickFileControl(t, tt, "one.go")
			tt.Key(0, ui.KeyF2)
			tt.Type("draft")
			route.set(tt, true)
			switch revoke {
			case "read-only":
				readOnly = true
			case "no-action":
				action = nil
			case "disabled":
				disabled = true
			case "window":
				tt.SetWindowHidden(true)
			case "source":
				a.Ref.Session = "second"
				a.Replace(outlineTestTree().Nodes)
			case "state":
				current = &b
			}
			tt.Frame()
			current, action, readOnly, disabled = &a, submit, false, false
			tt.SetWindowHidden(false)
			route.set(tt, false)
			if tt.HasText("Name") || requests != 0 {
				t.Fatal("old draft survived the loss of editing authority")
			}
			clickFileControl(t, tt, "one.go")
			tt.Key(0, ui.KeyF2)
			tt.Type("fresh")
			tt.Key(0, ui.KeyEnter)
			if requests != 1 {
				t.Fatal("fresh edit failed")
			}
		})
	}
}

func TestUnshownDraftCannotTakeHostFocus(t *testing.T) {
	for _, mode := range []string{"hidden", "clipped"} {
		t.Run(mode, func(t *testing.T) {
			s := outlineTestTree()
			route := treeRoute{mode: mode}
			outside := ""
			tt := ui.NewTester(func(c *ui.Context) {
				route.build(c, func() {
					filetree.FileTree(c, &s, filetree.Options{Height: 240, OnAction: func(filetree.FileTreeActionRequest) {}})
				})
				ui.TextInput(c, &outside).Label("Host field")
			}, 500, 430)
			tt.SetLocale("en")
			clickFileControl(t, tt, "Host field")
			if !s.Edit(s.Item(s.Nodes[0]), filetree.FileTreeRename) {
				t.Fatal("draft refused")
			}
			route.set(tt, true)
			tt.Type("outside")
			route.set(tt, false)
			if tt.HasText("Name") || outside != "outside" || !tt.Focused("Host field") {
				t.Fatal("a draft hidden before it was shown took the host's focus")
			}
		})
	}
}
