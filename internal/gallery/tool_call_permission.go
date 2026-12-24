package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	decision           *ui.Signal[string]
	request, execution sessionRowState
}

func (r *commandApprovalReplay) status() *ui.Signal[string] {
	if r.decision == nil {
		r.decision = ui.NewSignal(r.outcome)
	}
	return r.decision
}
func (r *commandApprovalReplay) requestApproval() {
	r.request = sessionRowState{open: ui.NewSignal(true)}
	r.execution = sessionRowState{}
	r.outcome = "pending"
	r.status().Set(r.outcome)
}
func (r *commandApprovalReplay) render(width float32, m inventoryMaterial, original *sessionRowState, prefs *toolCallIconSettings) {
	status := r.status()
	ui.DynamicOn(func() *ui.Signal[bool] {
		if status.Get() == "" {
			return toolOpen(&original.open)
		}
		return toolOpen(&r.request.open)
	}, func(_ *ui.Signal[bool]) {
		r.renderRequest(width, m, original, true, prefs)
	})
	ui.Show(textEquals(status, "approved"), func() { r.renderExecution(width, m, prefs) })
}

func (r *commandApprovalReplay) renderRequest(width float32, m inventoryMaterial, original *sessionRowState, allowReplay bool, prefs *toolCallIconSettings) {
	c := ui.Current()
	text := func(key string) string { return galleryText(c.Locale(), key) }
	row := original
	status := r.status()
	if status.Peek() != "" {
		row = &r.request
	}
	open := toolOpen(&row.open)
	o := toolReceipt(func() card.ToolCallOptions {
		outcome := status.Get()
		if outcome == "" {
			outcome = m.Status
		}
		view := m
		view.Status = outcome
		statusKey := inventoryStatus(view)
		o := card.ToolCallOptions{
			NameWidth: width, Name: prop.Str(text("callHeadPermissionName")), Icon: icons.Shield(), BusyIconAccent: prefs.readBusyAccent,
			Summary: prop.Str(m.headerSummary(c.Locale())), Status: prop.Str(text(statusKey)), CompactStatus: prop.Str(toolCallCompactStatus(c.Locale(), statusKey)),
		}
		applyToolCallOutcome(&o, outcome)
		return o
	})
	o.Detail = func() {
		description := m.approval.Reason
		recorded := inventoryMaterials["callHeadPermission"]
		if description == "" || (m.Session == recorded.Session && m.Event == recorded.Event && description == recorded.approval.Reason) {
			description = text("callApprovalDescription")
		}
		proposal := permissionProposal{
			description: description, targetLabel: text("callApprovalDirectory"), target: m.Execution.Item.Cwd,
			title: text("callApprovalCommandBlock"), language: "sh", body: m.approval.Prompt, wrap: true,
		}
		proposal.render(row)
		ui.DynamicOn(status.Get, func(outcome string) {
			if outcome != "pending" && !allowReplay {
				return
			}
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border.Alpha(.44))).AccessHidden(true)
			if outcome == "pending" {
				permissionDecisions(func(allow bool) {
					if status != r.decision || open != r.request.open || r.outcome != "pending" {
						return
					}
					r.outcome = ternaryStr(allow, "approved", "denied")
					open.Set(false)
					status.Set(r.outcome)
				})
				return
			}
			toolCallFooter(func() {
				button.Button(text("callApprovalReplay"), button.Options{Icon: icons.RotateCcw, Style: button.Style{Variant: button.Quiet, Size: button.Small}}).OnClick(func() {
					if status == r.decision && status.Peek() == outcome {
						r.requestApproval()
					}
				})
			})
		})
	}
	prefs.mountToolCall("interaction", open, o)
}

func (r *commandApprovalReplay) renderExecution(width float32, m inventoryMaterial, prefs *toolCallIconSettings) {
	r.execution.renderApprovedCommand(width, m, prefs, func() sessionEntry { return *m.Execution })
}

// Keep the proposal's batch summary while the receipt streams its own input and output.
func (row *sessionRowState) renderApprovedCommand(width float32, m inventoryMaterial, prefs *toolCallIconSettings, read func() sessionEntry) ui.Element {
	locale := ui.Current().Locale()
	exec := toolReceipt(func() card.ToolCallOptions {
		entry := read()
		return entry.header(locale)
	})
	exec.BusyIconAccent = prefs.readBusyAccent
	exec.NameWidth, exec.Summary = width, prop.Str(m.headerSummary(locale))
	exec.Detail = func() { row.liveDetail(func() sessionItem { return read().Item }, nil) }
	return prefs.mountToolCall(m.Execution.categoryID(), toolOpen(&row.open), exec)
}

type permissionProposal struct {
	description, targetLabel, target string
	title, language, body            string
	wrap                             bool
}

func (p permissionProposal) render(row *sessionRowState) {
	ui.Text(p.description).Style(s.FontSize(14), s.FontWeight(550), s.LineHeight(1.45), s.Width(s.Fill), s.MinWidth(0))
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text(p.targetLabel).Style(s.FontSize(11), s.FontWeight(500), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		ui.Row().Style(s.Padding(1.5, 6), s.Radius(4), s.Background(s.Palette.Text.Alpha(.055)), s.BorderWidth(1), s.BorderColor(s.Palette.Border.Alpha(.45)), s.MinWidth(0)).Children(func() {
			ui.Text(p.target).Style(s.Font(theme.TokensOf().Peek().Typography.MonoFont), s.FontSize(11.5), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
		})
	})
	row.block("proposal", p.title, p.language, p.body, p.wrap)
}

func toolCallFooter(body func()) {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Justify(s.End), s.Gap(6)).Children(body)
}

func permissionDecisions(choose func(bool)) {
	c := ui.Current()
	toolCallFooter(func() {
		button.Button(galleryText(c.Locale(), "callDeny"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).OnClick(func() { choose(false) })
		button.Button(galleryText(c.Locale(), "callApprovalOnce"), button.Options{Icon: icons.Check, Style: button.Style{Variant: button.Primary, Size: button.Small}}).OnClick(func() { choose(true) })
	})
}
