package pathpicker_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func TestBrowserSubmitRevalidatesAfterSynchronousLoad(t *testing.T) {
	for _, change := range []string{"state", "nil", "ancestor", "round trip", "control"} {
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
					pathpicker.Browser(a, pathpicker.Options{
						StateFunc: state.Get,
						OnConfirm: func(e pathpicker.ConfirmEvent) { confirms = append(confirms, e.Path) },
						OnLoadDirectory: func(r pathpicker.LoadRequest) {
							if !state.Peek().ApplyDirectoryResult(pathpicker.DirectoryResult{RequestID: r.RequestID, Status: pathpicker.LoadReady}) {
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
							case "round trip":
								state.Set(nil)
								state.Set(a)
							}
						},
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
		for _, change := range []string{"normalize", "value", "state", "value round trip", "state round trip", "disable"} {
			t.Run(gesture+"/"+change, func(t *testing.T) {
				a, b := pathpicker.NewState("~/workspaces"), pathpicker.NewState("~/workspaces/empty-sandbox")
				defer a.Close()
				defer b.Close()
				first, second := ui.NewSignal("~/workspaces/mila"), ui.NewSignal("~/documents/")
				state, value := ui.NewSignal(a), ui.NewSignal(first)
				disabled := ui.NewSignal(false)
				const selected = "~/workspaces/mila-ui"
				var changes, confirms []string
				h := newEnTester(t, func() {
					pathpicker.PathInput(first, a, pathpicker.InputOptions{
						ValueFunc: value.Get,
						Options: pathpicker.Options{
							StateFunc: state.Get, DisabledFunc: disabled.Get, ConfirmLabel: "Choose",
							OnLoadDirectory: func(r pathpicker.LoadRequest) { newFakeFS().deliver(state.Peek(), r) },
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
								value.Set(second)
							case "state":
								state.Set(b)
							case "value round trip":
								value.Set(second)
								value.Set(first)
							case "state round trip":
								state.Set(nil)
								state.Set(a)
							case "disable":
								disabled.Set(true)
							}
						},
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

// Write both changes inside the caller's event. A permanent replacement
// and a round trip must both invalidate the outstanding input.
func switchSource[T any](source *ui.Signal[*T], other *T, via string) {
	previous := source.Peek()
	if via == "nil" {
		source.Set(nil)
	} else {
		source.Set(other)
	}
	if via != "replace" {
		source.Set(previous)
	}
}

func TestSourceInvalidationDuringPress(t *testing.T) {
	for _, field := range []string{"state", "value", "open"} {
		for _, via := range []string{"nil", "other", "replace"} {
			t.Run(field+"/"+via, func(t *testing.T) {
				a, b := pathpicker.NewState("~/workspaces"), pathpicker.NewState("~/workspaces/empty-sandbox")
				defer a.Close()
				defer b.Close()
				first, second := ui.NewSignal("~/workspaces/"), ui.NewSignal("~/documents/")
				firstOpen, secondOpen := ui.NewSignal(true), ui.NewSignal(true)
				state, value, open := ui.NewSignal(a), ui.NewSignal(first), ui.NewSignal(firstOpen)
				var confirms, cancels, swaps int
				var ctx *ui.Context
				swap := func() {
					swaps++
					switch field {
					case "state":
						switchSource(state, b, via)
					case "value":
						switchSource(value, second, via)
					case "open":
						switchSource(open, secondOpen, via)
					}
				}
				h := newEnTester(t, func() {
					ctx = ui.Current()
					o := pathpicker.Options{
						StateFunc: state.Get, ConfirmLabel: "Choose",
						OnLoadDirectory: func(r pathpicker.LoadRequest) { newFakeFS().deliver(state.Peek(), r) },
						OnConfirm:       func(pathpicker.ConfirmEvent) { confirms++ },
						OnCancel:        func() { cancels++ },
					}
					root := ui.Column().Style(s.Size(s.Fill))
					root.Children(func() {
						switch field {
						case "value":
							pathpicker.PathInput(first, a, pathpicker.InputOptions{Options: o, ValueFunc: value.Get})
						case "state":
							pathpicker.Browser(a, o)
						case "open":
							pathpicker.PathPickerDialog(firstOpen, a, pathpicker.DialogOptions{Options: o, OpenFunc: open.Get})
						}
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
					// The modal has a distinct input tree. Deliver the release within the
					// same host callback as both writes, without an intervening frame.
					ctx.Post(func() { swap(); h.ReleaseButton(p, 0) })
					h.Frame()
				} else {
					h.ReleaseButton(p, 0)
				}
				h.Frame()
				if swaps != 1 || confirms != 0 || cancels != 0 || !firstOpen.Peek() || !secondOpen.Peek() {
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
				if field == "open" && (open.Peek().Peek() || via == "replace" && !firstOpen.Peek()) {
					t.Fatal("new press closed the wrong open signal")
				}
			})
		}
	}
}

func TestSourceRoundTripCollapsesSelection(t *testing.T) {
	for _, field := range []string{"state", "value", "open"} {
		for _, via := range []string{"nil", "other"} {
			t.Run(field+"/"+via, func(t *testing.T) {
				a, b := pathpicker.NewState("/a"), pathpicker.NewState("/b")
				defer a.Close()
				defer b.Close()
				first, second := ui.NewSignal("/a/"), ui.NewSignal("/b/")
				firstOpen, secondOpen := ui.NewSignal(true), ui.NewSignal(true)
				state, value, open := ui.NewSignal(a), ui.NewSignal(first), ui.NewSignal(firstOpen)
				var ctx *ui.Context
				h := newEnTester(t, func() {
					ctx = ui.Current()
					o := pathpicker.Options{StateFunc: state.Get}
					if field == "open" {
						pathpicker.PathPickerDialog(firstOpen, a, pathpicker.DialogOptions{Options: o, OpenFunc: open.Get})
					} else {
						pathpicker.PathInput(first, a, pathpicker.InputOptions{Options: o, ValueFunc: value.Get})
					}
				}, 800, 600)
				focusOmnibar(t, h)
				h.Key(ui.Cmd, ui.KeyA)
				old := h.TextInputState().Client
				if r := old.Selection().Range; r.Start == r.End {
					t.Fatal("expected selection before replacement")
				}
				ctx.Post(func() {
					switch field {
					case "state":
						switchSource(state, b, via)
					case "value":
						switchSource(value, second, via)
					case "open":
						switchSource(open, secondOpen, via)
					}
				})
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
}
