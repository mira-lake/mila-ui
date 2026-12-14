package pathpicker_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestBrowserSubmitRevalidatesAfterSynchronousLoad(t *testing.T) {
	for _, change := range []string{"state", "nil", "ancestor", "control"} {
		t.Run(change, func(t *testing.T) {
			a, b := pathpicker.NewState("/initial"), pathpicker.NewState("/next")
			defer a.Close()
			defer b.Close()
			state := ui.NewSignal(a)
			var parent ui.Element
			var ctx *ui.Context
			var confirms []string
			var loading, insideSubmit bool
			h := newEnTester(t, func() {
				ctx = ui.Current()
				parent = ui.Column().Style(s.Size(s.Fill))
				parent.Children(func() {
					ui.DynamicOn(state.Get, func(cur *pathpicker.State) {
						if cur == nil {
							return
						}
						pathpicker.Browser(cur, pathpicker.Options{
							OnConfirm: func(e pathpicker.ConfirmEvent) { confirms = append(confirms, e.Path) },
							OnLoadDirectory: func(r pathpicker.LoadRequest) {
								if !cur.ApplyDirectoryResult(pathpicker.DirectoryResult{RequestID: r.RequestID, Status: pathpicker.LoadReady}) {
									t.Error("ready response rejected")
								}
								if r.Path != "/typed" {
									return
								}
								loading = true
								if !insideSubmit {
									t.Error("load outside Enter dispatch")
								}
								switch change {
								case "state":
									state.Set(b)
								case "nil":
									state.Set(nil)
								case "ancestor":
									parent.Disabled(true)
								}
							},
						})
					})
				})
			}, 800, 600)
			focusOmnibar(t, h)
			h.Key(ui.Cmd, ui.KeyA)
			// Commit text and press Enter in a single host callback, before the
			// reactive view can pick up the replacement text.
			ctx.Post(func() {
				h.TextInputState().Client.ReplaceText(nil, "/typed/")
				insideSubmit = true
				h.Key(0, ui.KeyEnter)
				insideSubmit = false
			})
			h.Frame()
			if !loading {
				t.Fatal("missing synchronous directory load")
			}
			if change == "control" {
				if len(confirms) != 1 || confirms[0] != "/typed" {
					t.Fatalf("control confirmations %q", confirms)
				}
				return
			}
			if len(confirms) != 0 || b.SelectedPath() != "/next" {
				t.Fatalf("retired submit confirmed %q, next selection %q", confirms, b.SelectedPath())
			}
			parent.Disabled(false)
			state.Set(b)
			h.Frame()
			h.Frame()
			focusOmnibar(t, h)
			h.Key(0, ui.KeyEnter)
			if len(confirms) != 1 || confirms[0] != "/next" {
				t.Fatalf("replacement confirmations %q", confirms)
			}
		})
	}
}

func TestPathInputConfirmAfterHostChange(t *testing.T) {
	for _, gesture := range []string{"enter", "completion", "browse"} {
		for _, change := range []string{"normalize", "value", "state", "disable"} {
			t.Run(gesture+"/"+change, func(t *testing.T) {
				a, b := pathpicker.NewState("~/workspaces"), pathpicker.NewState("~/workspaces/empty-sandbox")
				defer a.Close()
				defer b.Close()
				first, second := ui.NewSignal("~/workspaces/mila"), ui.NewSignal("~/documents/")
				active := ui.NewSignal(0)
				disabled := ui.NewSignal(false)
				const selected = "~/workspaces/mila-ui"
				var changes, confirms []string
				h := newEnTester(t, func() {
					ui.DynamicOn(active.Get, func(which int) {
						st := a
						val := first
						if which == 1 {
							val = second
						} else if which == 2 {
							st = b
						}
						pathpicker.PathInput(val, st, pathpicker.InputOptions{
							Options: pathpicker.Options{
								ConfirmLabel:    prop.Str("Choose"),
								OnLoadDirectory: func(r pathpicker.LoadRequest) { newFakeFS().deliver(st, r) },
								OnConfirm:       func(e pathpicker.ConfirmEvent) { confirms = append(confirms, e.Path) },
							},
							OnChange: func(path string) {
								changes = append(changes, path)
								if first.Peek() != path {
									t.Errorf("change arrived before value %q", first.Peek())
								}
								switch change {
								case "normalize":
									first.Set(path + "/")
								case "value":
									active.Set(1)
								case "state":
									active.Set(2)
								case "disable":
									disabled.Set(true)
								}
							},
						}).Disabled(disabled)
					})
				}, 800, 600)
				switch gesture {
				case "enter":
					focusOmnibar(t, h)
					h.Key(0, ui.KeyEnter)
				case "completion":
					focusOmnibar(t, h)
					h.ClickAt(centerOf(t, h, ui.RoleListItem, "mila-ui"))
				case "browse":
					h.ClickAt(centerOf(t, h, ui.RoleButton, "Browse"))
					h.ClickAt(centerOf(t, h, ui.RoleButton, "Choose"))
				}
				h.Frame()
				if len(changes) != 1 || changes[0] != selected {
					t.Fatalf("changes %q", changes)
				}
				if change == "normalize" {
					if len(confirms) != 1 || confirms[0] != selected || first.Peek() != selected+"/" {
						t.Fatalf("confirms %q, stored %q", confirms, first.Peek())
					}
				} else if len(confirms) != 0 || second.Peek() != "~/documents/" {
					t.Fatalf("stale confirms %q, replacement %q", confirms, second.Peek())
				}
			})
		}
	}
}

func TestSourceInvalidationDuringPress(t *testing.T) {
	for _, field := range []string{"state", "value", "open"} {
		t.Run(field, func(t *testing.T) {
			a, b := pathpicker.NewState("~/workspaces"), pathpicker.NewState("~/workspaces/empty-sandbox")
			defer a.Close()
			defer b.Close()
			first, second := ui.NewSignal("~/workspaces/"), ui.NewSignal("~/documents/")
			firstOpen, secondOpen := ui.NewSignal(true), ui.NewSignal(true)
			which := ui.NewSignal(0)
			var confirms, cancels, swaps int
			var ctx *ui.Context
			swap := func() {
				swaps++
				which.Set(1)
			}
			h := newEnTester(t, func() {
				ctx = ui.Current()
				root := ui.Column().Style(s.Size(s.Fill))
				root.Children(func() {
					ui.DynamicOn(which.Get, func(idx int) {
						st := a
						val := first
						op := firstOpen
						if idx == 1 {
							switch field {
							case "state":
								st = b
							case "value":
								val = second
							case "open":
								op = secondOpen
							}
						}
						o := pathpicker.Options{
							ConfirmLabel:    prop.Str("Choose"),
							OnLoadDirectory: func(r pathpicker.LoadRequest) { newFakeFS().deliver(st, r) },
							OnConfirm:       func(pathpicker.ConfirmEvent) { confirms++ },
							OnCancel:        func() { cancels++ },
						}
						switch field {
						case "value":
							pathpicker.PathInput(val, st, pathpicker.InputOptions{Options: o})
						case "state":
							pathpicker.Browser(st, o)
						case "open":
							pathpicker.PathPickerDialog(op, st, pathpicker.DialogOptions{Options: o})
						}
					})
				})
				root.ObserveInput(func(e ui.InputEvent) {
					if e.Kind == ui.InputPointerUp && swaps == 0 {
						swap()
					}
				})
			}, 800, 600)
			label := "Choose"
			if field == "value" {
				label = "Browse"
			}
			p := centerOf(t, h, ui.RoleButton, label)
			h.PressButton(p, 0, 1)
			if field == "open" {
				ctx.Post(func() { swap(); h.ReleaseButton(p, 0) })
				h.Frame()
			} else {
				h.ReleaseButton(p, 0)
			}
			h.Frame()
			if swaps != 1 || confirms != 0 || cancels != 0 || !secondOpen.Peek() {
				t.Fatalf("swaps %d, confirms %d, cancels %d, open %v/%v", swaps, confirms, cancels, firstOpen.Peek(), secondOpen.Peek())
			}
			if field == "value" && h.HasText("Select Directory") {
				t.Fatal("stale Browse press opened a dialog")
			}
			h.ClickAt(centerOf(t, h, ui.RoleButton, label))
			if field == "value" {
				if !h.HasText("Select Directory") {
					t.Fatal("fresh Browse press lost")
				}
			} else if confirms != 1 {
				t.Fatalf("fresh confirmations %d", confirms)
			}
			if field == "open" && secondOpen.Peek() {
				t.Fatal("new press did not close the replacement open signal")
			}
		})
	}
}

func TestSourceReplacementCollapsesSelection(t *testing.T) {
	for _, field := range []string{"state", "value", "open"} {
		t.Run(field, func(t *testing.T) {
			a, b := pathpicker.NewState("/a"), pathpicker.NewState("/b")
			defer a.Close()
			defer b.Close()
			first, second := ui.NewSignal("/a/"), ui.NewSignal("/b/")
			firstOpen, secondOpen := ui.NewSignal(true), ui.NewSignal(true)
			which := ui.NewSignal(0)
			var ctx *ui.Context
			h := newEnTester(t, func() {
				ctx = ui.Current()
				ui.DynamicOn(which.Get, func(idx int) {
					st, val, op := a, first, firstOpen
					if idx == 1 {
						switch field {
						case "state":
							st = b
						case "value":
							val = second
						case "open":
							op = secondOpen
						}
					}
					if field == "open" {
						pathpicker.PathPickerDialog(op, st, pathpicker.DialogOptions{})
					} else {
						pathpicker.PathInput(val, st, pathpicker.InputOptions{})
					}
				})
			}, 800, 600)
			focusOmnibar(t, h)
			h.Key(ui.Cmd, ui.KeyA)
			old := h.TextInputState().Client
			if r := old.Selection().Range; r.Start == r.End {
				t.Fatal("expected selection before replacement")
			}
			ctx.Post(func() { which.Set(1) })
			h.Frame()
			if r := old.Selection().Range; r.Start != r.End {
				t.Fatalf("retired selection %+v", r)
			}
			if next := h.TextInputState().Client; next != nil {
				if r := next.Selection().Range; r.Start != r.End {
					t.Fatalf("inherited selection %+v", r)
				}
			}
		})
	}
}

func TestPathPickerDialogOuterDynamicSwapKeepsSameOpenSignalOpen(t *testing.T) {
	for _, swap := range []string{"state", "mode"} {
		t.Run(swap, func(t *testing.T) {
			a := pathpicker.NewState("~/workspaces")
			b := pathpicker.NewState("~/workspaces/empty-sandbox")
			defer a.Close()
			defer b.Close()
			open := ui.NewSignal(true)
			mounted := ui.NewSignal(true)
			which := ui.NewSignal(0)
			var confirms []string
			cancels := 0

			h := newEnTester(t, func() {
				ui.Show(mounted, func() {
					ui.DynamicOn(which.Get, func(idx int) {
						st := a
						mode := pathpicker.ModeDirectory
						if idx == 1 {
							if swap == "state" {
								st = b
							} else {
								mode = pathpicker.ModeFile
							}
						}
						pathpicker.PathPickerDialog(open, st, pathpicker.DialogOptions{
							Options: pathpicker.Options{
								Mode:            mode,
								ConfirmLabel:    prop.Str("Choose"),
								OnLoadDirectory: func(r pathpicker.LoadRequest) { newFakeFS().deliver(st, r) },
								OnConfirm:       func(ev pathpicker.ConfirmEvent) { confirms = append(confirms, ev.Path) },
								OnCancel:        func() { cancels++ },
							},
						})
					})
				})
			}, 800, 600)

			if !open.Peek() || !h.HasText("Select Directory") {
				t.Fatalf("initial dialog not open: open=%t texts=%v", open.Peek(), h.Texts())
			}

			which.Set(1)
			h.Frame()
			h.Frame()
			if !open.Peek() || cancels != 0 {
				t.Fatalf("outer DynamicOn %s swap closed shared open signal: open=%t cancels=%d", swap, open.Peek(), cancels)
			}
			if swap == "mode" {
				if !h.HasText("Select File") {
					t.Fatalf("mode swap did not render file dialog: %v", h.Texts())
				}
				mounted.Set(false)
				h.Frame()
				if open.Peek() || cancels != 0 {
					t.Fatalf("unmounting current dialog owner did not clear open: open=%t cancels=%d", open.Peek(), cancels)
				}
				return
			}

			if !h.HasText("Select Directory") {
				t.Fatalf("state swap lost dialog surface: %v", h.Texts())
			}
			h.ClickAt(centerOf(t, h, ui.RoleButton, "Choose"))
			h.Frame()
			if open.Peek() || cancels != 0 || len(confirms) != 1 || confirms[0] != "~/workspaces/empty-sandbox" {
				t.Fatalf("post-swap confirm failed: open=%t cancels=%d confirms=%q", open.Peek(), cancels, confirms)
			}
		})
	}
}
