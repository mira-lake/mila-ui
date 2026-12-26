package menu_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func BenchmarkDropdownMenuClosedVsOpen(b *testing.B) {
	b.Run("20", func(b *testing.B) {
		const n = 20
		items := make([]menu.Entry, n)
		for i := range n {
			items[i] = menu.Entry{
				ID:          fmt.Sprintf("action-%02d", i),
				Label:       fmt.Sprintf("Command %02d", i+1),
				Description: fmt.Sprintf("Execute command %02d", i+1),
			}
		}
		groups := []menu.MenuGroup{
			{ID: "primary", Label: "Primary", Items: items[:10]},
			{ID: "secondary", Label: "Secondary", Items: items[10:]},
		}
		for _, tc := range []struct {
			name string
			open bool
		}{
			{name: "closed", open: false},
			{name: "open", open: true},
		} {
			b.Run(tc.name, func(b *testing.B) {
				open := ui.NewSignal(tc.open)
				h := testkit.New(b, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
						menu.DropdownMenu(open, groups, menu.Options{
							Label:    prop.Str("Actions"),
							OnAction: func(string) {},
						})
					})
				}, testkit.WithSize(560, 520), testkit.WithReduceMotion(true))
				tt := h.Tester
				tt.Frame()
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					tt.Frame()
				}
			})
		}
	})
}

func BenchmarkMenuUpdates(b *testing.B) {
	for _, mode := range []string{"hover", "labels", "search"} {
		b.Run(mode, func(b *testing.B) {
			rows := make([]menu.Entry, 24)
			for i := range rows {
				id := fmt.Sprintf("Action %d", i)
				rows[i] = menu.Entry{ID: id, Label: id, Prefix: "/command"}
			}
			rev := ui.NewSignal(false)
			h := testkit.New(b, func() {
				if mode == "hover" {
					ui.Column().Children(func() {
						for range 10 {
							menu.DropdownMenu(ui.NewSignal(false), menuChoices(), menu.Options{Label: prop.Str("Menu"), Hover: true})
						}
					})
					return
				}
				menu.DropdownMenu(ui.NewSignal(true), func() []menu.MenuGroup {
					list := append([]menu.Entry(nil), rows...)
					if rev.Get() {
						list[0].Label = "Changed"
					}
					g := []menu.MenuGroup{{Items: list}}
					if mode == "search" {
						g = []menu.MenuGroup{{Items: []menu.Entry{{ID: "sub", Label: "Sub", Children: g, SearchPlaceholder: "Find"}}}}
					}
					return g
				}, menu.Options{Label: prop.Str("Actions"), Width: 280, OnAction: func(string) {}})
			}, testkit.WithSize(960, 600), testkit.WithReduceMotion(true))
			tt := h.Tester
			tt.Frame()
			if mode == "search" {
				tt.Key(0, ui.KeyHome)
				tt.Key(0, ui.KeyRight)
				tt.Frame()
			}
			b.ReportAllocs()
			for b.Loop() {
				switch mode {
				case "hover":
					tt.Key(0, ui.KeyA)
				case "search":
					tt.Type("a")
					tt.Key(0, ui.KeyBackspace)
				default:
					rev.Set(!rev.Peek())
					tt.Frame()
				}
			}
		})
	}
}

func BenchmarkActionMenuMeasurement(b *testing.B) {
	list := placementActions(12)
	for i := range list {
		list[i].Command = fmt.Sprintf("/command-%d", i)
		list[i].Reason = "This command requires confirmation before it can be applied."
		list[i].Shortcut = &menu.MenuShortcut{Hint: "Ctrl+K"}
	}
	rev := ui.NewSignal(false)
	st := menu.NewActionMenuState()
	h := testkit.New(b, func() {
		menu.ActionMenu(st, menu.ActionMenuOptions{
			ObjectID: prop.Str("target"), TriggerLabel: prop.Str("Actions"),
			Actions: func() []menu.ActionItem {
				rev.Get()
				return list
			},
		}, ui.Element{})
	}, testkit.WithSize(900, 640), testkit.WithReduceMotion(true))
	h.MustClick("Actions")
	h.Frame()
	b.ReportAllocs()
	for b.Loop() {
		rev.Set(!rev.Peek())
		h.Frame()
	}
}
