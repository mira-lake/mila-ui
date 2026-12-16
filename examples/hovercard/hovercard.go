// Package hovercardexamples contains canonical, compilable Mila UI hover card usage examples.
package hovercardexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Item describes one list row rendered in HoverCard02.
type Item struct {
	ID       string
	Title    string
	Subtitle string
	Summary  string
	Updated  string
	Icon     *ui.SVG
}

// HoverCard01 demonstrates an inline reference chip paired with a rich read-only hover summary.
//
//mila:example HoverCard-01
func HoverCard01(scope *hovercard.Scope, openFile func(string)) {
	// Retain scope (*hovercard.Scope) on the owning model and call scope.Dismiss() to close active previews.
	chip := button.Button("internal/http/router.go", button.Options{})
	chip.OnClick(func() { openFile("internal/http/router.go") })
	hovercard.HoverCard(chip, hovercard.Options{
		ID:       "ref-file",
		Scope:    scope,
		Disabled: prop.False,
	}, func() {
		hovercard.Summary(hovercard.SummaryOptions{
			Icon:       icons.Must("file-code"),
			Title:      prop.Str("HTTP routing and timeout middleware"),
			Subtitle:   prop.Str("internal/http/router.go"),
			Monospace:  true,
			Body:       prop.Str("Registers health probes, static bundle handlers, and session dispatch routes with unified read/write deadlines."),
			Metrics:    []hovercard.Metric{{Value: "324 lines", Label: "Source size"}},
			FooterIcon: icons.Must("clock"),
			Footer:     prop.Str("Updated 18m ago · main"),
		})
	})
}

// HoverCard02 demonstrates sibling list triggers sharing a hovercard.Scope for warm handoff.
//
//mila:example HoverCard-02
func HoverCard02(scope *hovercard.Scope, items []Item, selected *ui.Signal[string]) {
	// Retain scope (*hovercard.Scope) on the owning model and call scope.Dismiss() to close active previews.
	for _, item := range items {
		row := button.Button(item.Title, button.Options{}).Key(item.ID)
		row.OnClick(func() { selected.Set(item.ID) })
		hovercard.HoverCard(row, hovercard.Options{
			ID:        item.ID,
			Scope:     scope,
			Placement: hovercard.EndStart,
		}, func() {
			hovercard.Summary(hovercard.SummaryOptions{
				Icon:      item.Icon,
				Title:     prop.Str(item.Title),
				Subtitle:  prop.Str(item.Subtitle),
				Monospace: true,
				Body:      prop.Str(item.Summary),
				Footer:    prop.Str(item.Updated),
			})
		})
	}
}

// HoverCard03 demonstrates explicit placement and bounded internal scrolling for long read-only content.
//
//mila:example HoverCard-03
func HoverCard03(logLines []string) {
	trigger := button.Button("verification.log (scrollable card)", button.Options{})
	hovercard.HoverCard(trigger, hovercard.Options{
		ID:        "verification-log",
		Placement: hovercard.BottomStart,
		MaxHeight: 208,
	}, func() {
		hovercard.Summary(hovercard.SummaryOptions{
			Icon:      icons.Must("scroll-text"),
			Title:     prop.Str("Build and regression summary"),
			Subtitle:  prop.Str("logs/verification.log · bounded read-only log"),
			Monospace: true,
			Extra: func() {
				for _, line := range logLines {
					ui.Text(line).
						Style(style.FontSize(12), theme.Style(func(t *theme.Tokens) style.Attr { return style.Font(t.Typography.MonoFont) })).
						Selectable()
				}
			},
		})
	})
}
