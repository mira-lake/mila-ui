package mount

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHandoffOnRemoval(t *testing.T) {
	for _, mode := range []string{"replacement", "disabled", "redirect", "host", "resolve", "inactive", "blur", "unfocused", "overlay"} {
		t.Run(mode, func(t *testing.T) {
			visible := ui.NewSignal(true)
			dialog := ui.NewSignal(false)
			var source, host, peer, fallback, other ui.Element
			var c *ui.Context
			var resolved bool
			tt := newTester(t, func() {
				c = ui.Current()
				ui.Column().Children(func() {
					host = ui.Button("Host")
					fallback = ui.Button("Fallback")
					ui.Show(visible, func() {
						source = ui.Button("Source")
						h := HandoffOnRemoval{Candidates: func() []ui.Element {
							resolved = true
							if mode == "resolve" {
								host.Focus()
							}
							return []ui.Element{source, peer, fallback}
						}}
						h.Watch(source)
					}, func() {
						peer = ui.Button("Peer").Disabled(mode == "disabled")
						if mode == "redirect" {
							peer.OnFocus(func(on bool) {
								if on {
									host.Focus()
								}
							})
						}
					})
					ui.DialogBase(dialog, func(_, panel ui.Element) { other = ui.Button("Other") })
				})
			})
			if mode != "unfocused" {
				source.Focus(ui.FocusOptions{FocusVisible: true})
			}
			if mode == "blur" {
				host.Focus()
				c.Blur()
			}
			visible.Set(false)
			ui.Flush()
			switch mode {
			case "host":
				host.Focus()
			case "inactive":
				tt.SetWindowActive(false)
			case "overlay":
				dialog.Set(true)
				ui.Flush()
				other.Focus()
			}
			tt.Frame()
			tt.Frame()
			switch mode {
			case "inactive", "unfocused", "blur":
				if resolved || peer.Focused() {
					t.Fatal("unexpected handoff")
				}
			case "host", "resolve", "redirect":
				if !host.Focused() {
					t.Fatal("overrode host focus")
				}
			case "overlay":
				if resolved || !other.Focused() {
					t.Fatal("overrode dialog focus")
				}
			case "disabled":
				if !fallback.Focused() {
					t.Fatal("did not skip disabled target")
				}
			case "replacement":
				if !peer.FocusVisible() {
					t.Fatal("replacement lost keyboard focus ring")
				}
			}
		})
	}
}

func TestHandoffWithinRemoval(t *testing.T) {
	for _, mode := range []string{"remove", "blur", "move", "whole", "hidden"} {
		t.Run(mode, func(t *testing.T) {
			var c *ui.Context
			var child, host, target ui.Element
			visible := ui.NewSignal(true)
			whole := ui.NewSignal(true)
			tt := newTester(t, func() {
				c = ui.Current()
				host = ui.Button("Host")
				ui.Show(whole, func() {
					var h HandoffOnRemoval
					target = ui.Button("Target")
					h.Bind(target)
					ui.Show(visible, func() {
						wrapper := ui.Column()
						h.WatchWithin(wrapper)
						wrapper.Children(func() {
							child = ui.Button("Child").OnClick(func() {
								switch mode {
								case "blur":
									c.Blur()
								case "move":
									host.Focus()
								case "whole":
									whole.Set(false)
								}
								visible.Set(false)
							})
						})
					})
				})
			})
			child.Focus()
			tt.Frame()
			if mode == "hidden" {
				tt.SetWindowHidden(true)
				visible.Set(false)
			} else {
				tt.Key(0, ui.KeyEnter)
			}
			tt.Frame()
			tt.Frame()
			if target.Focused() != (mode == "remove") || host.Focused() != (mode == "move") {
				t.Fatalf("target=%v host=%v", target.Focused(), host.Focused())
			}
			if mode == "whole" && target.Valid() {
				t.Fatal("target not removed")
			}
		})
	}
}

func TestHandoffBindRejectsInheritedRepeat(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		var source, target, other ui.Element
		visible := ui.NewSignal(true)
		clicks := 0
		tt := newTester(t, func() {
			var h HandoffOnRemoval
			other = ui.Button("Other")
			target = ui.Button("Target").OnClick(func() { clicks++ })
			h.Bind(target)
			ui.Show(visible, func() { source = ui.Button("Source"); h.Watch(source) })
		})
		source.Focus()
		tt.KeyPress(0, key)
		visible.Set(false)
		tt.Frame()
		tt.Frame()
		if source.Valid() || !target.Focused() {
			t.Fatal("expected removal and focus handoff")
		}
		tt.KeyRepeat(0, key)
		tt.KeyRelease(0, key)
		if clicks != 0 {
			t.Fatal("inherited press activated target")
		}
		tt.Key(0, key)
		if clicks != 1 {
			t.Fatal("fresh press was lost")
		}
		other.Focus()
		target.Focus()
		tt.KeyRepeat(0, key)
		tt.KeyRelease(0, key)
		if clicks != 1 {
			t.Fatal("repeat activated a refocused target")
		}
		tt.SetWindowActive(false)
		tt.SetWindowActive(true)
		next := ui.KeyEnter
		if key == ui.KeyEnter {
			next = ui.KeySpace
		}
		tt.Key(0, next)
		if clicks != 2 {
			t.Fatal("new key was lost after window reactivation")
		}
		if err := tt.Click("Target"); err != nil || clicks != 3 {
			t.Fatalf("click after handoff: clicks=%d err=%v", clicks, err)
		}
	}
}

func TestFixedHandoffRespectsFocusOwner(t *testing.T) {
	for _, mode := range []string{"host", "cleanup", "inactive", "overlay"} {
		t.Run(mode, func(t *testing.T) {
			visible, dialog := ui.NewSignal(true), ui.NewSignal(false)
			var source, host, other ui.Element
			var received bool
			tt := newTester(t, func() {
				host = ui.Button("Host")
				target := ui.Button("Target").OnFocus(func(on bool) { received = received || on })
				h := HandoffOnRemoval{Target: target}
				ui.Show(visible, func() {
					source = ui.Button("Source").OnClick(func() {
						switch mode {
						case "host":
							host.Focus()
						case "overlay":
							dialog.Set(true)
							ui.Flush()
							other.Focus()
						}
						visible.Set(false)
					})
					h.Watch(source)
					if mode == "cleanup" {
						// The source is retired before the host takes focus.
						ui.OnCleanup(func() { host.Focus() })
					}
				})
				ui.DialogBase(dialog, func(_, panel ui.Element) { other = ui.Button("Other") })
			})
			source.Focus()
			tt.Frame()
			if mode == "inactive" {
				tt.SetWindowActive(false)
				visible.Set(false)
			} else {
				tt.Key(0, ui.KeyEnter)
			}
			tt.Frame()
			tt.Frame()
			if source.Valid() || received || (mode == "host" || mode == "cleanup") && !host.Focused() || mode == "overlay" && !other.Focused() {
				t.Fatalf("source valid=%t target received focus=%t host=%t overlay=%t", source.Valid(), received, host.Focused(), other.Focused())
			}
		})
	}
}

func TestIgnoreInheritedRepeatPreservesModifiedKeys(t *testing.T) {
	var target ui.Element
	shiftRepeats := 0
	plainRepeats := 0
	tt := newTester(t, func() {
		target = ui.Button("Target")
		target.OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEnter && k.Mods == ui.Shift && k.Repeat {
				shiftRepeats++
				return true
			}
			if k.Key == ui.KeyEnter && k.Mods == 0 && k.Repeat {
				plainRepeats++
				return true
			}
			return false
		})
		IgnoreInheritedRepeat(target)
	})
	target.Focus()
	tt.Frame()

	// Modified repeat keys must pass through to the target.
	tt.KeyRepeat(ui.Shift, ui.KeyEnter)
	if shiftRepeats != 1 {
		t.Fatalf("Shift+Enter repeat swallowed: got %d, want 1", shiftRepeats)
	}

	// Non-repeat modified activation must not disarm the plain Enter repeat guard.
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.KeyRepeat(0, ui.KeyEnter)
	if plainRepeats != 0 {
		t.Fatalf("non-repeat Cmd+Enter disarmed inherited plain Enter repeat guard: got %d, want 0", plainRepeats)
	}
}

func TestEscapePressHandleIgnoresModifiedEscape(t *testing.T) {
	var esc EscapePress
	esc.Take()

	if esc.Handle(ui.KeyEvent{Key: ui.KeyEscape, Mods: ui.Shift, Repeat: false}) {
		t.Fatal("Shift+Escape should not be consumed by EscapePress.Handle")
	}
	if !esc.Handle(ui.KeyEvent{Key: ui.KeyEscape, Mods: 0, Repeat: true}) {
		t.Fatal("modified Escape cleared taken flag, allowing plain repeat Escape through")
	}
	if esc.Handle(ui.KeyEvent{Key: ui.KeyEscape, Mods: 0, Repeat: false}) {
		t.Fatal("fresh plain Escape should not be consumed")
	}
	if esc.Handle(ui.KeyEvent{Key: ui.KeyEscape, Mods: 0, Repeat: true}) {
		t.Fatal("fresh plain Escape should have cleared taken flag")
	}
}

func TestHandoffWithinSameEventBatchFocusAndHide(t *testing.T) {
	t.Run("same-batch focus then hide hands off to target", func(t *testing.T) {
		visible := ui.NewSignal(true)
		var trigger, target, child ui.Element
		tt := newTester(t, func() {
			var h HandoffOnRemoval
			target = ui.Button("Target")
			h.Bind(target)
			trigger = ui.Button("Trigger").OnClick(func() {
				child.Focus()
				visible.Set(false)
			})
			ui.Show(visible, func() {
				wrapper := ui.Column()
				h.WatchWithin(wrapper)
				wrapper.Children(func() {
					child = ui.Button("Child")
				})
			})
		})
		trigger.Focus()
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Frame()
		if !target.Focused() {
			t.Fatalf("same-batch Focus()+hide missed handoff: target=%v trigger=%v", target.Focused(), trigger.Focused())
		}
	})

	t.Run("same-batch focus then blur then hide respects blur", func(t *testing.T) {
		visible := ui.NewSignal(true)
		var c *ui.Context
		var trigger, target, child ui.Element
		tt := newTester(t, func() {
			c = ui.Current()
			var h HandoffOnRemoval
			target = ui.Button("Target")
			h.Bind(target)
			trigger = ui.Button("Trigger").OnClick(func() {
				child.Focus()
				c.Blur()
				visible.Set(false)
			})
			ui.Show(visible, func() {
				wrapper := ui.Column()
				h.WatchWithin(wrapper)
				wrapper.Children(func() {
					child = ui.Button("Child")
				})
			})
		})
		trigger.Focus()
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Frame()
		if target.Focused() || trigger.Focused() {
			t.Fatalf("same-batch Focus()+Blur()+hide overrode blur: target=%v trigger=%v", target.Focused(), trigger.Focused())
		}
	})
}
