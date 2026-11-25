package taskmonitor

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Panel renders a collapsible background task list built on card.ExpandableCard.
// Set Flat to true for hairline sidebar stacks (such as an inspector pane) or
// leave Flat false for a framed surface card. A zero-value State starts expanded;
// call State.SetExpanded(false) beforehand to start collapsed.
func Panel(c *ui.Context, state *State, opts Options) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	state.ensureExpanded()

	tok := theme.TokensFor(c.Theme())
	title := resolveTitle(c, opts)
	counts := countTasks(opts.Tasks)
	reduced := opts.ReduceMotion || c.Preferences().ReduceMotion
	tasks := orderedTasks(opts.Tasks)

	cardOpts := card.ExpandableCardOptions{
		Title:             title,
		Flat:              opts.Flat,
		LeadingDisclosure: opts.Flat,
		Summary: func() {
			renderPanelSummary(c, counts, reduced, opts.Flat, tok)
		},
	}
	if !opts.Flat {
		if counts.running > 0 {
			cardOpts.Leading = func() {
				spinner.Spinner(c, spinner.Options{
					Size:         spinner.XSmall,
					Color:        tok.Status.Info.Mark,
					ReduceMotion: reduced,
				}).AccessHidden(true)
			}
		} else {
			cardOpts.Icon = icons.Activity()
		}
	}

	return card.ExpandableCard(c, &state.Expanded, cardOpts, func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(4).Children(func() {
			renderTaskList(c, opts, tasks, title, tok, nil)
			if counts.finished > 0 && opts.OnClearFinished != nil {
				renderTaskFooter(c, opts, false, tok, nil)
			}
		})
	})
}

func renderPanelSummary(c *ui.Context, counts taskCounts, reduced, showSpinner bool, tok theme.Tokens) {
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(5).Children(func() {
		switch {
		case counts.running > 0:
			if showSpinner {
				spinner.Spinner(c, spinner.Options{
					Size:         spinner.XSmall,
					Color:        tok.Status.Info.Mark,
					ReduceMotion: reduced,
				}).AccessHidden(true)
			}
			label := fmt.Sprint(counts.running)
			if counts.running < counts.total {
				label = fmt.Sprintf("%d/%d", counts.running, counts.total)
			}
			ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(500).
				FontFeatures("tnum").TextColor(tok.Text.Primary).SingleLine()
		case counts.failed > 0:
			statusDot(c, tok.Status.Danger.Mark)
			ui.Text(c, fmt.Sprint(counts.total)).FontSize(theme.FontCaption).
				FontFeatures("tnum").TextColor(tok.Status.Danger.Text).SingleLine()
		case counts.waiting > 0:
			statusDot(c, tok.Status.Warning.Mark)
			ui.Text(c, fmt.Sprint(counts.total)).FontSize(theme.FontCaption).
				FontFeatures("tnum").TextColor(tok.Status.Warning.Text).SingleLine()
		default:
			ui.Text(c, fmt.Sprint(counts.total)).FontSize(theme.FontCaption).
				FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
		}
	})
}
