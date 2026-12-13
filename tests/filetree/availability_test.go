package filetree_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestUnavailableMenuReturnsEscape(t *testing.T) {
	for _, mode := range []string{"hidden", "disabled", "late-disabled", "clipped", "window"} {
		for _, entry := range []string{"row", "toolbar", "embedded"} {
			t.Run(mode+"/"+entry, func(t *testing.T) {
				st := outlineTestTree()
				route := newTreeRoute(mode, false)
				escapes := 0
				h := testkit.New(t, func() {
					route.build(func() {
						filetree.FileTree(&st, filetree.Options{Height: 240, HideHeader: entry == "embedded"})
					})
					ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
				}, testkit.WithSize(440, 600))
				h.SetLocale("en")
				open := func() {
					if entry == "row" {
						if err := h.RightClick("one.go"); err != nil {
							t.Fatal(err)
						}
					} else {
						clickControl(t, h, "one.go")
						h.Key(ui.Shift, ui.KeyF10)
					}
					if !h.HasText("Copy") {
						t.Fatal("menu did not open")
					}
				}
				open()
				route.set(h, true)
				if mode != "window" {
					h.Key(0, ui.KeyEscape)
					if escapes != 1 {
						t.Fatal("unavailable menu kept the host Escape")
					}
				}
				route.set(h, false)
				if h.HasText("Copy") {
					t.Fatal("menu returned with the tree")
				}
				open()
				clickControl(t, h, "Copy")
				clickControl(t, h, "Absolute Path")
				if got := h.Clipboard(); got != "/src/one.go" {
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
				st := outlineTestTree()
				route := newTreeRoute(mode, false)
				requests, escapes := 0, 0
				h := testkit.New(t, func() {
					route.build(func() {
						filetree.FileTree(&st, filetree.Options{Height: 240, OnAction: func(filetree.FileTreeActionRequest) { requests++ }})
					})
					ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
				}, testkit.WithSize(440, 600))
				h.SetLocale("en")
				clickControl(t, h, "src")
				start := func() {
					if action == filetree.FileTreeRename {
						h.Key(0, ui.KeyF2)
					} else {
						clickControl(t, h, "New file")
					}
					h.Frame()
					if !h.Focused("Name") {
						t.Fatal("name editor did not receive focus")
					}
				}
				start()
				h.Type("new")
				route.set(h, true)
				if mode != "window" {
					h.Key(0, ui.KeyEnter)
					h.Key(0, ui.KeyEscape)
					if escapes != 1 {
						t.Errorf("host received %d Escapes", escapes)
					}
				}
				route.set(h, false)
				retained := action == filetree.FileTreeRename && (mode == "hidden" || mode == "clipped")
				if h.HasText("Name") != retained || requests != 0 || st.Nodes[0].Name != "src" {
					t.Fatalf("unexpected draft across %s: retained=%t requests=%d", mode, h.HasText("Name"), requests)
				}
				if retained {
					clickControl(t, h, "Name")
					h.Key(ui.Ctrl, ui.KeyA)
					h.Key(ui.Ctrl, ui.KeyC)
					if h.Clipboard() != "new" {
						t.Fatalf("restored name %q", h.Clipboard())
					}
					h.Key(ui.Ctrl, ui.KeyZ)
					h.Key(ui.Ctrl, ui.KeyA)
					h.Key(ui.Ctrl, ui.KeyC)
					if h.Clipboard() != "src" {
						t.Fatalf("restored undo produced %q", h.Clipboard())
					}
					h.Key(0, ui.KeyEscape)
				}
				clickControl(t, h, "src")
				start()
				h.Type("fresh")
				h.Key(0, ui.KeyEnter)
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
			st := outlineTestTree()
			st.Nodes[1].Loaded = false
			route := newTreeRoute(mode, false)
			type payload interface{ IsValid() bool }
			var active payload
			reads, moves, drops := 0, 0, 0
			h := testkit.New(t, func() {
				route.build(func() {
					filetree.FileTree(&st, filetree.Options{
						Height: 240, AllowExternalDrag: prop.True,
						Read:     func(filetree.FileTreeRead) { reads++ },
						OnAction: func(filetree.FileTreeActionRequest) { moves++ },
					})
				})
				target := ui.Box().Style(s.Width(200), s.Height(40)).Label("Drop here")
				target.OnDragOver(func(p payload, over bool) {
					if over && p.IsValid() {
						active = p
					}
				}).OnDrop(func(p payload, _ ui.Point) {
					if p.IsValid() {
						drops++
					}
				})
			}, testkit.WithSize(500, 430))
			point := func(label string) (float32, float32) {
				r, ok := h.Find(label)
				if !ok {
					t.Fatalf("missing %s", label)
				}
				return r.X + 40, r.Y + r.H/2
			}
			x, y := point("one.go")
			dx, dy := point("Drop here")
			hx, hy := point("docs")
			begin := func() {
				pressAt(h, x, y)
				moveAt(h, x+12, y)
				moveAt(h, dx, dy)
				if active == nil || !active.IsValid() {
					t.Fatal("external target did not receive a live row")
				}
			}
			begin()
			moveAt(h, hx, hy)
			h.Advance(300 * time.Millisecond)
			route.set(h, true)
			if active.IsValid() {
				t.Error("original payload remained valid")
			}
			h.Advance(time.Second)
			route.set(h, false)
			moveAt(h, hx, hy)
			h.Advance(700 * time.Millisecond)
			moveAt(h, dx, dy)
			releaseAt(h, dx, dy)
			if active.IsValid() || reads != 0 || moves != 0 || drops != 0 || st.Nodes[1].Expanded {
				t.Fatalf("revoked drag resumed: reads=%d moves=%d drops=%d", reads, moves, drops)
			}
			active = nil
			begin()
			releaseAt(h, dx, dy)
			if drops != 1 {
				t.Fatal("external target rejected the fresh drag")
			}
		})
	}
}

func TestDragPressCannotCrossUnavailableRoute(t *testing.T) {
	for _, mode := range []string{"hidden", "disabled", "clipped", "window"} {
		t.Run(mode, func(t *testing.T) {
			st := outlineTestTree()
			route := newTreeRoute(mode, false)
			moves := 0
			h := testkit.New(t, func() {
				route.build(func() {
					filetree.FileTree(&st, filetree.Options{Height: 240, OnAction: func(filetree.FileTreeActionRequest) { moves++ }})
				})
			}, testkit.WithSize(500, 430))
			from, ok := h.Find("one.go")
			to, okTo := h.Find("docs")
			if !ok || !okTo {
				t.Fatal("missing drag endpoint")
			}
			x, y := from.X+40, from.Y+from.H/2
			dx, dy := to.X+40, to.Y+to.H/2
			pressAt(h, x, y)
			route.set(h, true)
			route.set(h, false)
			moveAt(h, x+10, y)
			moveAt(h, dx, dy)
			releaseAt(h, dx, dy)
			if moves != 0 {
				t.Fatal("old pointer press started a drag on the restored tree")
			}
			pressAt(h, x, y)
			moveAt(h, x+10, y)
			moveAt(h, dx, dy)
			releaseAt(h, dx, dy)
			if moves != 1 {
				t.Fatal("restored tree rejected a fresh drag")
			}
		})
	}
}

func TestEditorVisibilityBeforeMountAndAfterSubmit(t *testing.T) {
	for _, hidden := range []bool{true, false} {
		t.Run("hidden="+map[bool]string{true: "true", false: "false"}[hidden], func(t *testing.T) {
			st := outlineTestTree()
			if !st.Edit(st.Item(st.Nodes[0]), filetree.FileTreeRename) {
				t.Fatal("pre-mount draft refused")
			}
			route := newTreeRoute("hidden", hidden)
			var request filetree.FileTreeActionRequest
			h := testkit.New(t, func() {
				route.build(func() {
					filetree.FileTree(&st, filetree.Options{Height: 240, OnAction: func(q filetree.FileTreeActionRequest) { request = q }})
				})
			}, testkit.WithSize(500, 400))
			h.SetLocale("en")
			h.Frame()
			route.set(h, false)
			if hidden {
				if h.HasText("Name") {
					t.Fatal("draft prepared for a hidden first mount appeared on return")
				}
				return
			}
			if !h.Focused("Name") {
				t.Fatal("first visible layout lost its requested draft")
			}
			h.Type("changed")
			h.Key(0, ui.KeyEnter)
			route.set(h, true)
			if request.Name != "changed" || !st.ResolveAction(request, "") {
				t.Fatal("hiding a submitted edit dropped its matching receipt")
			}
			route.set(h, false)
			if h.HasText("Name") || h.HasText("Waiting for the operation…") {
				t.Fatal("settled draft or pending message returned")
			}
		})
	}
}

func TestDragPressCannotFollowReorderedRows(t *testing.T) {
	st := outlineTestTree()
	moves := 0
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{OnAction: func(filetree.FileTreeActionRequest) { moves++ }})
	}, testkit.WithSize(500, 400))
	point := func(label string) (float32, float32) {
		r, ok := h.Find(label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		return r.X + 40, r.Y + r.H/2
	}
	x, y := point("one.go")
	pressAt(h, x, y)
	st.SetSort(filetree.FileTreeSortName)
	h.Frame()
	tx, ty := point("docs")
	moveAt(h, x+12, y)
	moveAt(h, tx, ty)
	releaseAt(h, tx, ty)
	if moves != 0 {
		t.Fatal("old press moved a row in the reordered projection")
	}
	x, y = point("one.go")
	pressAt(h, x, y)
	moveAt(h, x+12, y)
	moveAt(h, tx, ty)
	releaseAt(h, tx, ty)
	if moves != 1 {
		t.Fatal("fresh press could not move the original item")
	}
}

func TestRetainedRenameLeavesFocusWithHost(t *testing.T) {
	for _, mode := range []string{"hidden", "clipped"} {
		t.Run(mode, func(t *testing.T) {
			st := outlineTestTree()
			route := newTreeRoute(mode, false)
			outside := ui.NewSignal("")
			h := testkit.New(t, func() {
				route.build(func() {
					filetree.FileTree(&st, filetree.Options{Height: 240, OnAction: func(filetree.FileTreeActionRequest) {}})
				})
				ui.TextInput(outside).Label("Host field")
			}, testkit.WithSize(500, 430))
			h.SetLocale("en")
			clickControl(t, h, "one.go")
			h.Key(0, ui.KeyF2)
			h.Frame()
			h.Type("draft")
			route.set(h, true)
			clickControl(t, h, "Host field")
			h.Type("outside")
			route.set(h, false)
			if outside.Peek() != "outside" || !h.Focused("Host field") || !h.HasText("Name") {
				t.Fatal("restored editor moved focus away from the host")
			}
		})
	}
}

func TestRetainedRenameEndsOnAuthorityChange(t *testing.T) {
	for _, revoke := range []string{"read-only", "disabled", "window", "source", "state"} {
		t.Run(revoke, func(t *testing.T) {
			a, b := outlineTestTree(), outlineTestTree()
			current := ui.NewSignal(&a)
			route := newTreeRoute("hidden", false)
			readOnly := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			requests := 0
			h := testkit.New(t, func() {
				outer := ui.Column().Style(s.Width(s.Fill))
				outer.Children(func() {
					route.build(func() {
						ui.DynamicOn(current.Get, func(st *filetree.State) {
							filetree.FileTree(st, filetree.Options{
								Height:   240,
								ReadOnly: readOnly.Get,
								OnAction: func(filetree.FileTreeActionRequest) { requests++ },
							})
						})
					})
				})
				outer.Disabled(disabled.Get)
			}, testkit.WithSize(500, 430))
			h.SetLocale("en")
			clickControl(t, h, "one.go")
			h.Key(0, ui.KeyF2)
			h.Frame()
			h.Type("draft")
			route.set(h, true)
			switch revoke {
			case "read-only":
				readOnly.Set(true)
			case "disabled":
				disabled.Set(true)
			case "window":
				h.SetWindowHidden(true)
			case "source":
				a.Ref.Session = "second"
				a.Replace(outlineTestTree().Nodes)
			case "state":
				current.Set(&b)
			}
			h.Frame()
			if revoke == "disabled" {
				route.set(h, false)
				h.SettleFrames(2)
			}
			current.Set(&a)
			readOnly.Set(false)
			disabled.Set(false)
			h.SetWindowHidden(false)
			route.set(h, false)
			if h.HasText("Name") || requests != 0 {
				t.Fatal("old draft survived the loss of editing authority")
			}
			clickControl(t, h, "one.go")
			h.Key(0, ui.KeyF2)
			h.Frame()
			h.Type("fresh")
			h.Key(0, ui.KeyEnter)
			if requests != 1 {
				t.Fatal("fresh edit failed")
			}
		})
	}
}

func TestUnshownDraftCannotTakeHostFocus(t *testing.T) {
	for _, mode := range []string{"hidden", "clipped"} {
		t.Run(mode, func(t *testing.T) {
			st := outlineTestTree()
			route := newTreeRoute(mode, false)
			outside := ui.NewSignal("")
			h := testkit.New(t, func() {
				route.build(func() {
					filetree.FileTree(&st, filetree.Options{Height: 240, OnAction: func(filetree.FileTreeActionRequest) {}})
				})
				ui.TextInput(outside).Label("Host field")
			}, testkit.WithSize(500, 430))
			h.SetLocale("en")
			clickControl(t, h, "Host field")
			if !st.Edit(st.Item(st.Nodes[0]), filetree.FileTreeRename) {
				t.Fatal("draft refused")
			}
			route.set(h, true)
			h.Type("outside")
			route.set(h, false)
			if h.HasText("Name") || outside.Peek() != "outside" || !h.Focused("Host field") {
				t.Fatal("a draft hidden before it was shown took the host's focus")
			}
		})
	}
}
