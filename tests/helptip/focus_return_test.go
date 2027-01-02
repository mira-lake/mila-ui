package helptip_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestHelpTipFooterOpensDialogRestoresTriggerFocus(t *testing.T) {
	for _, tc := range []struct {
		name         string
		reduceMotion bool
		key          ui.Key
	}{
		{name: "reduced_motion/enter", reduceMotion: true, key: ui.KeyEnter},
		{name: "reduced_motion/space", reduceMotion: true, key: ui.KeySpace},
		{name: "normal_motion/enter", reduceMotion: false, key: ui.KeyEnter},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tipOpen := ui.NewSignal(false)
			dlgOpen := ui.NewSignal(false)
			tt := newEnTester(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(24), s.Gap(12)).Children(func() {
					helptip.HelpTip(helptip.Options{
						Label:    prop.Str("Help trigger"),
						Title:    prop.Str("Details"),
						Markdown: prop.Str("Press footer to open dialog."),
						Open:     tipOpen,
						Footer: &helptip.Action{
							Label: "Open dialog",
							OnClick: func() {
								dlgOpen.Set(true)
							},
						},
					})
					ui.Button("Next control")
				})
				surface.Dialog(dlgOpen, surface.DialogOptions{
					Title: prop.Str("Follow-up Dialog"),
				}, func() {
					ui.Button("Dialog action").Focus()
				}, nil, nil)
			}, 640, 440, testkit.WithReduceMotion(tc.reduceMotion))

			tt.Key(0, ui.KeyTab)
			tt.Frame()
			if !tt.Focused("Help trigger") {
				t.Fatal("setup: Help trigger did not receive Tab focus")
			}

			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if !tipOpen.Peek() {
				t.Fatal("setup: HelpTip did not open")
			}

			tt.Key(0, ui.KeyTab)
			tt.Frame()
			if !tt.Focused("Open dialog") {
				t.Fatal("setup: footer button did not receive Tab focus")
			}

			tt.Key(0, tc.key)
			tt.Frame()
			if tipOpen.Peek() {
				t.Fatal("HelpTip did not close after footer activation")
			}
			if !dlgOpen.Peek() || !tt.Focused("Dialog action") {
				t.Fatalf("follow-up dialog did not open and take focus: dlgOpen=%t focused=%t", dlgOpen.Peek(), tt.Focused("Dialog action"))
			}

			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if dlgOpen.Peek() {
				t.Fatal("follow-up dialog did not close on Escape")
			}
			if !tt.Focused("Help trigger") {
				t.Fatalf("closing follow-up dialog lost return focus to Help trigger: triggerFocused=%t nextFocused=%t",
					tt.Focused("Help trigger"), tt.Focused("Next control"))
			}
		})
	}
}

func TestHelpTipFooterSyncReopenAndHostFocusTransfer(t *testing.T) {
	t.Run("sync_reopen", func(t *testing.T) {
		open := ui.NewSignal(false)
		clicks := 0
		tt := newEnTester(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
				helptip.HelpTip(helptip.Options{
					Label:    prop.Str("Reopen help"),
					Title:    prop.Str("Reopen Details"),
					Markdown: prop.Str("Reopens synchronously."),
					Open:     open,
					Footer: &helptip.Action{
						Label: "Refresh",
						OnClick: func() {
							clicks++
							open.Set(true)
						},
					},
				})
			})
		}, 520, 420, testkit.WithReduceMotion(true))

		tt.MustClick("Reopen help")
		tt.MustClick("Refresh")
		tt.Frame()
		if clicks != 1 || !open.Peek() || !tt.HasText("Reopen Details") {
			t.Fatalf("footer sync reopen failed: clicks=%d open=%t visible=%t", clicks, open.Peek(), tt.HasText("Reopen Details"))
		}
	})

	t.Run("host_focus_transfer", func(t *testing.T) {
		open := ui.NewSignal(false)
		var dest ui.Element
		tt := newEnTester(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24), s.Gap(12)).Children(func() {
				helptip.HelpTip(helptip.Options{
					Label:    prop.Str("Transfer help"),
					Title:    prop.Str("Transfer Details"),
					Markdown: prop.Str("Moves focus on footer click."),
					Open:     open,
					Footer: &helptip.Action{
						Label: "Go to destination",
						OnClick: func() {
							dest.Focus()
						},
					},
				})
				dest = ui.Button("Destination")
			})
		}, 520, 420, testkit.WithReduceMotion(true))

		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Go to destination") {
			t.Fatal("setup: footer button not focused")
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if open.Peek() || !dest.Focused() {
			t.Fatalf("footer focus transfer failed: open=%t destFocused=%t", open.Peek(), dest.Focused())
		}
	})
}

func TestHelpTipFooterDoesNotRunAfterOnOpenChangeUnmountsHost(t *testing.T) {
	mounted := ui.NewSignal(true)
	open := ui.NewSignal(false)
	cleaned := false
	footerCalls := 0
	sawCleaned := false

	tt := newEnTester(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			ui.Show(mounted, func() {
				ui.OnCleanup(func() { cleaned = true })
				helptip.HelpTip(helptip.Options{
					Label:    prop.Str("Unmount help"),
					Title:    prop.Str("Unmount Details"),
					Markdown: prop.Str("Unmounts on close notification."),
					Open:     open,
					OnOpenChange: func(next bool) {
						if !next {
							mounted.Set(false)
						}
					},
					Footer: &helptip.Action{
						Label: "Run footer",
						OnClick: func() {
							footerCalls++
							sawCleaned = cleaned
							open.Set(true)
						},
					},
				})
			})
		})
	}, 520, 420, testkit.WithReduceMotion(true))

	tt.MustClick("Unmount help")
	if !open.Peek() {
		t.Fatal("setup: HelpTip did not open")
	}

	tt.MustClick("Run footer")
	tt.Frame()
	if !cleaned {
		t.Fatal("setup: OnOpenChange(false) did not unmount host")
	}
	if sawCleaned || footerCalls != 0 {
		t.Fatalf("stale footer OnClick ran after host cleanup: calls=%d sawCleaned=%t", footerCalls, sawCleaned)
	}
	if open.Peek() {
		t.Fatal("stale footer OnClick reopened disposed binding")
	}
}
