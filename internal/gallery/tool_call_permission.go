package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/toolcall"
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
	r.requestCard(width, m, original, allowReplay, prefs, nil)
}

func (r *commandApprovalReplay) requestCard(width float32, m inventoryMaterial, original *sessionRowState, allowReplay bool, prefs *toolCallIconSettings, approvedLabel prop.Text) ui.Element {
	c := ui.Current()
	row := original
	status := r.status()
	if status.Peek() != "" {
		row = &r.request
	}
	open := toolOpen(&row.open)
	o := toolReceipt(func() toolcall.Options {
		locale := c.Locale()
		outcome := status.Get()
		if outcome == "" {
			outcome = m.Status
		}
		view := m
		view.Status = outcome
		statusKey := inventoryStatus(view)
		o := toolcall.Options{
			NameWidth: width, Name: prop.Str(galleryText(locale, "callHeadPermissionName")), Icon: icons.Shield(), BusyIconAccent: prefs.readBusyAccent,
			Summary: prop.Str(m.headerSummary(locale)), Status: prop.Str(galleryText(locale, statusKey)), CompactStatus: prop.Str(toolCallCompactStatus(locale, statusKey)),
		}
		if approvedLabel != nil && outcome == "approved" {
			// Keep the scope of a one-time grant even on a compact card.
			o.Status, o.CompactStatus = approvedLabel, approvedLabel
		}
		applyToolCallOutcome(&o, outcome)
		return o
	})
	o.Detail = func() {
		var description prop.Text = prop.Str(m.approval.Reason)
		recorded := inventoryMaterials["callHeadPermission"]
		if m.approval.Reason == "" || (m.Session == recorded.Session && m.Event == recorded.Event && m.approval.Reason == recorded.approval.Reason) {
			description = liveGallery("callApprovalDescription")
		}
		proposal := permissionProposal{
			description: description, targetLabel: liveGallery("callApprovalDirectory"), target: m.Execution.Item.Cwd,
			title: liveGallery("callApprovalCommandBlock"), language: "sh", body: m.approval.Prompt, wrap: true,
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
				button.Button(liveGallery("callApprovalReplay"), button.Options{Icon: icons.RotateCcw, Style: button.Style{Variant: button.Quiet, Size: button.Small}}).OnClick(func() {
					if status == r.decision && status.Peek() == outcome {
						r.requestApproval()
					}
				})
			})
		})
	}
	return prefs.mountToolCall("interaction", open, o)
}

func (r *commandApprovalReplay) renderExecution(width float32, m inventoryMaterial, prefs *toolCallIconSettings) {
	r.execution.renderApprovedCommand(width, m, prefs, func() sessionEntry { return *m.Execution })
}

// Keep the proposal's batch summary while the receipt streams its own input and output.
func (row *sessionRowState) renderApprovedCommand(width float32, m inventoryMaterial, prefs *toolCallIconSettings, read func() sessionEntry) ui.Element {
	c := ui.Current()
	exec := toolReceipt(func() toolcall.Options {
		entry := read()
		return entry.header(c.Locale())
	})
	exec.BusyIconAccent = prefs.readBusyAccent
	exec.NameWidth, exec.Summary = width, func() string { return m.headerSummary(c.Locale()) }
	exec.Detail = func() { row.liveDetail(func() sessionItem { return read().Item }, nil) }
	return prefs.mountToolCall(m.Execution.categoryID(), toolOpen(&row.open), exec)
}

type permissionProposal struct {
	description, targetLabel prop.Text
	target                   string
	title                    prop.Text
	language, body           string
	wrap                     bool
}

func (p permissionProposal) render(row *sessionRowState) {
	ui.Text(p.description).Style(s.FontSize(14), s.FontWeight(550), s.LineHeight(1.45), s.Width(s.Fill), s.MinWidth(0))
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text(p.targetLabel).Style(s.FontSize(11), s.FontWeight(500), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		ui.Row().Style(s.Padding(1.5, 6), s.Radius(4), s.Background(s.Palette.Text.Alpha(.055)), s.BorderWidth(1), s.BorderColor(s.Palette.Border.Alpha(.45)), s.MinWidth(0)).Children(func() {
			ui.Text(p.target).Style(s.Font(theme.TokensOf().Peek().Typography.MonoFont), s.FontSize(11.5), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
		})
	})
	row.blockText("proposal", p.title, p.language, p.body, p.wrap)
}

func toolCallFooter(body func()) {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Justify(s.End), s.Gap(6)).Children(body)
}

func permissionDecisions(choose func(bool)) {
	toolCallFooter(func() {
		button.Button(liveGallery("callDeny"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).OnClick(func() { choose(false) })
		button.Button(liveGallery("callApprovalOnce"), button.Options{Icon: icons.Check, Style: button.Style{Variant: button.Primary, Size: button.Small}}).OnClick(func() { choose(true) })
	})
}
