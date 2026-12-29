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
