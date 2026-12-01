package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The projection keeps the proposed prompt and its decision in separate records.
type commandApproval struct {
	Prompt, Reason, Decision string
}

// Empty outcome displays the original decision. Replay disclosures and choices
// are separate from the original record shared by the reference views.
type commandApprovalReplay struct {
	outcome            string
	request, execution sessionRowState
}

func (r *commandApprovalReplay) render(c *ui.Context, width float32, m inventoryMaterial, original *sessionRowState, prefs *toolCallIconSettings) {
	r.renderRequest(c, width, m, original, true, prefs)
	if r.outcome == "approved" {
		r.renderExecution(c, width, m, prefs)
	}
}

func (r *commandApprovalReplay) renderRequest(c *ui.Context, width float32, m inventoryMaterial, original *sessionRowState, allowReplay bool, prefs *toolCallIconSettings) {
	text := func(key string) string { return galleryText(c.Locale(), key) }
	outcome, row := m.Status, original
	if r.outcome != "" {
		outcome, row = r.outcome, &r.request
	}
	view := m
	view.Status = outcome
	statusKey := inventoryStatus(view)
	o := card.ToolCallOptions{
		Style:     prefs.selectedCardStyle(),
		NameWidth: width, Name: text("callHeadPermissionName"), Icon: icons.Shield(), IconColor: prefs.colorForCategory(c, "interaction"), BusyIconAccent: prefs.busyIconAccentEnabled(),
		Summary: m.headerSummary(c.Locale()), Status: text(statusKey), CompactStatus: toolCallCompactStatus(c.Locale(), statusKey),
		Detail: func() {
			description := m.approval.Reason
			if description == "" {
				description = text("callApprovalDescription")
			}
			proposal := permissionProposal{
				description: description, targetLabel: text("callApprovalDirectory"), target: m.Execution.Item.Cwd,
				title: text("callApprovalCommandBlock"), language: "sh", body: m.approval.Prompt, wrap: true,
			}
			proposal.render(c, row)
		},
	}
	applyToolCallOutcome(c, &o, outcome)
	if row.open && (outcome == "pending" || allowReplay) {
		o.Actions = func() {
			if outcome == "pending" {
				permissionDecisions(c, func(allow bool) {
					if r.outcome != "pending" {
						return
					}
					r.outcome = "denied"
					if allow {
						r.outcome = "approved"
					}
					r.request.open = false
				})
				return
			}
			toolCallFooter(c, func() {
				button.Button(c.Key("replay"), text("callApprovalReplay"), button.Options{Icon: icons.RotateCcw(), Style: button.Style{Variant: button.Quiet, Size: button.Small}}).OnClick(func() {
					*r = commandApprovalReplay{outcome: "pending", request: sessionRowState{open: true}}
				})
			})
		}
	}
	card.ToolCall(c.Key("command-approval"), &row.open, o)
}

func (r *commandApprovalReplay) renderExecution(c *ui.Context, width float32, m inventoryMaterial, prefs *toolCallIconSettings) {
	entry := m.Execution
	exec := entry.header(c.Locale())
	exec.Style = prefs.selectedCardStyle()
	exec.IconColor = entry.iconColor(c, prefs)
	exec.BusyIconAccent = prefs.busyIconAccentEnabled()
	exec.NameWidth, exec.Summary = width, m.headerSummary(c.Locale())
	exec.Detail = func() { entry.Item.detail(c, &r.execution) }
	card.ToolCall(c.Key("approved-execution"), &r.execution.open, exec)
}

type permissionProposal struct {
	description, targetLabel, target string
	title, language, body            string
	wrap                             bool
}

func (p permissionProposal) render(c *ui.Context, row *sessionRowState) {
	t := c.Theme()
	ui.Text(c, p.description).FontSize(14).FontWeight(550).LineHeight(1.45).FillWidth().MinWidth(0)
	ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, p.targetLabel).FontSize(11).FontWeight(500).TextColor(t.TextMuted).Shrink(0)
		ui.Row(c).Padding(1.5, 6).Radius(4).Background(t.Text.Alpha(.055)).Border(1, t.Border.Alpha(.45)).MinWidth(0).Children(func() {
			ui.Text(c, p.target).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(11.5).MinWidth(0).SingleLine().Ellipsis("…")
		})
	})
	row.block(c, "proposal", p.title, p.language, p.body, p.wrap)
}

func toolCallFooter(c *ui.Context, body func()) {
	ui.Row(c).FillWidth().MinWidth(0).Wrap().Justify(ui.End).Gap(6).Children(body)
}

func permissionDecisions(c *ui.Context, choose func(bool)) {
	toolCallFooter(c, func() {
		button.Button(c.Key("deny"), galleryText(c.Locale(), "callDeny"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).OnClick(func() { choose(false) })
		button.Button(c.Key("allow"), galleryText(c.Locale(), "callApprovalOnce"), button.Options{Icon: icons.Check(), Style: button.Style{Variant: button.Primary, Size: button.Small}}).OnClick(func() { choose(true) })
	})
}
