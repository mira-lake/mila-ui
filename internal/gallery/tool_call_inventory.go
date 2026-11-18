package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
)

type recordedToolHead struct {
	key           string
	icon          func() *ui.SVG
	intro, status string
}

var recordedToolHeads = [...]recordedToolHead{
	{"callHeadApproach", icons.Sparkles, "callHeadApproachIntro", "callHeadApproachStatus"},
	{"callHeadPlanMode", icons.Map, "", ""},
	{"callHeadTask", icons.ListTodo, "", ""},
	{"callHeadAsk", icons.MessageCircle, "", "callHeadAskStatus"},
	{"callHeadWorktree", icons.GitBranch, "", ""},
	{"callHeadSkill", icons.BookOpen, "", ""},
	{"callHeadList", icons.Folder, "callHeadListIntro", ""},
	{"callHeadGlob", icons.FolderSearch, "", ""},
	{"callHeadLookup", icons.Search, "", "callHeadLookupStatus"},
	{"callHeadDirectory", icons.Users, "", ""},
	{"callHeadDelegate", icons.Users, "", ""},
	{"callHeadAgent", icons.Users, "", ""},
	{"callHeadMessage", icons.Send, "", ""},
	{"callHeadWebSearch", icons.Globe, "", ""},
	{"callHeadFetch", icons.Link, "", ""},
	{"callHeadResources", icons.Database, "", ""},
	{"callHeadMcp", icons.Plug, "", ""},
	{"callHeadUnrecognized", icons.Box, "", "callHeadUnrecognizedStatus"},
	{"callHeadCompact", icons.Layers, "", ""},
	{"callHeadProposal", icons.Lightbulb, "callHeadProposalIntro", "callHeadProposalStatus"},
	{"callHeadPermission", icons.Shield, "", "callHeadPermissionStatus"},
	{"callHeadEdit", icons.FilePenLine, "", ""},
	{"callHeadWrite", icons.FilePenLine, "", ""},
	{"callHeadDelete", icons.Trash2, "", "callHeadDeleteStatus"},
	{"callHeadNotebook", icons.BookOpen, "", ""},
	{"callHeadDesign", icons.PanelsTopLeft, "", ""},
	{"callHeadImageGen", icons.Image, "", ""},
	{"callHeadImageView", icons.Image, "", ""},
	{"callHeadBrowser", icons.Globe, "", ""},
	{"callHeadSecret", icons.KeyRound, "callHeadSecretIntro", "callHeadSecretStatus"},
	{"callHeadWorkflow", icons.Workflow, "", ""},
	{"callHeadTime", icons.Clock, "", ""},
	{"callHeadSchedule", icons.Clock, "", ""},
	{"callHeadMonitor", icons.Activity, "", ""},
	{"callHeadWait", icons.Clock, "", ""},
	{"callHeadMode", icons.Repeat, "", ""},
	{"callHeadArtifact", icons.Package, "", ""},
	{"callHeadReport", icons.ClipboardList, "", ""},
	{"callHeadChannel", icons.Bell, "", ""},
	{"callHeadNotify", icons.Bell, "", ""},
}

func (d *toolCallDemo) renderRecordedHead(c *ui.Context, i int, nameWidth float32) {
	text := func(k string) string { return galleryText(c.Locale(), k) }
	row := recordedToolHeads[i]
	if row.intro != "" {
		ui.Text(c, text(row.intro)).FontSize(15).LineHeight(1.5).Padding(8, 0, 2)
	}
	o := card.ToolCallOptions{NameWidth: nameWidth, Name: text(row.key + "Name"), Summary: text(row.key + "Target"), Icon: row.icon(), Status: text("callDone"), Succeeded: true,
		Detail: func() { ui.Text(c, text(row.key+"Detail")).FontSize(12).TextColor(c.Theme().TextMuted) },
	}
	if row.status != "" {
		o.Succeeded = false
		o.Status = text(row.status)
		switch row.key {
		case "callHeadPermission":
			o.StatusColor = c.Theme().Success.Mix(c.Theme().TextMuted, .18)
			o.StatusIcon = icons.CircleCheck()
		case "callHeadDelete":
			o.StatusIcon = icons.Ban()
		case "callHeadUnrecognized":
			o.StatusIcon = icons.CircleQuestionMark()
		}
	}
	card.ToolCall(c.Key(row.key), &d.recordedOpen[i], o)
}

func (d *toolCallDemo) renderRecordedStage(c *ui.Context, first string, nameWidth float32) {
	ui.Column(c).FillWidth().Gap(5).Children(func() {
		active := false
		for i, row := range recordedToolHeads {
			if row.intro != "" {
				active = row.key == first
			}
			if active {
				d.renderRecordedHead(c, i, nameWidth)
			}
		}
	})
}
