package gallery

import (
	_ "embed"
	"encoding/json"
	"math"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/progressring"
)

type recordedToolHead struct {
	key  string
	icon func() *ui.SVG
}

var recordedToolHeads = [...]recordedToolHead{
	{"callHeadApproach", icons.Sparkles},
	{"callHeadPlanMode", icons.Map},
	{"callHeadTask", icons.ListTodo},
	{"callPlanName", icons.ListTodo},
	{"callHeadAsk", icons.MessageCircle},
	{"callHeadWorktree", icons.GitBranch},
	{"callHeadSkill", icons.BookOpen},
	{"callHeadList", icons.Folder},
	{"callHeadGlob", icons.FolderSearch},
	{"callTraceRead", icons.FileText},
	{"callCommand", icons.Terminal},
	{"callHeadLookup", icons.Search},
	{"callHeadDirectory", icons.Users},
	{"callHeadDelegate", icons.Users},
	{"callHeadAgent", icons.Users},
	{"callHeadMessage", icons.Send},
	{"callHeadWebSearch", icons.Globe},
	{"callHeadFetch", icons.Link},
	{"callHeadResources", icons.Database},
	{"callHeadMcp", icons.Plug},
	{"callHeadUnrecognized", icons.Box},
	{"callHeadCompact", icons.Layers},
	{"callHeadProposal", icons.Lightbulb},
	{"callHeadPermission", icons.Shield},
	{"callHeadEdit", icons.FilePenLine},
	{"callHeadWrite", icons.FilePenLine},
	{"callHeadDelete", icons.Trash2},
	{"callHeadNotebook", icons.BookOpen},
	{"callHeadDesign", icons.PanelsTopLeft},
	{"callHeadImageGen", icons.Image},
	{"callHeadImageView", icons.Image},
	{"callHeadBrowser", icons.Globe},
	{"callHeadSecret", icons.KeyRound},
	{"callHeadWorkflow", icons.Workflow},
	{"callHeadTime", icons.Clock},
	{"callHeadSchedule", icons.Clock},
	{"callHeadMonitor", icons.Activity},
	{"callHeadWait", icons.Clock},
	{"callHeadMode", icons.Repeat},
	{"callHeadArtifact", icons.Package},
	{"callHeadReport", icons.ClipboardList},
	{"callHeadChannel", icons.Bell},
	{"callHeadNotify", icons.Bell},
}

//go:embed recordings/inventory.json
var inventoryJSON []byte

//go:embed recordings/tool-run-view.png
var toolRunViewPNG []byte

var capturedToolImage = sync.OnceValue(func() ui.ImageSource {
	img, err := ui.DecodeImage(toolRunViewPNG)
	if err != nil {
		panic(err)
	}
	return img
})

type inventoryMaterial struct {
	Origin, Provider, Session, Event, Tool string
	Summary, Input, Output, Status         string
	StartedAt, CompletedAt                 string
	Equivalent                             bool
	Plan                                   *struct{ Completed, Total int }
	Related                                *inventoryMaterial
}

var inventoryMaterials = func() map[string]inventoryMaterial {
	var materials map[string]inventoryMaterial
	if err := json.Unmarshal(inventoryJSON, &materials); err != nil {
		panic(err)
	}
	return materials
}()

func (r recordedToolHead) nameKey() string {
	if strings.HasPrefix(r.key, "callHead") {
		return r.key + "Name"
	}
	return r.key
}

// These interaction forms also have product-specific examples to compare
// with the recorded calls, even when the provider has a native source.
func (r recordedToolHead) customInteraction() bool {
	switch r.key {
	case "callHeadPermission", "callHeadSecret", "callHeadAsk", "callPlanName":
		return true
	}
	return false
}

func (h recordedToolHead) inCustomView(m inventoryMaterial) bool {
	return h.customInteraction() || m.Related != nil || m.Equivalent || m.Origin == "capture" || m.Origin == "probe"
}

func (m inventoryMaterial) headerSummary(locale string) string {
	if m.Origin == "capture" {
		return galleryText(locale, " · ") + " · " + m.Summary
	}
	return m.Summary
}

func inventoryStatus(m inventoryMaterial) string {
	switch m.Status {
	case "completed", "succeeded":
		return "callDone"
	case "failed":
		return "callSessionFailure"
	case "approved":
		return "callAllowed"
	case "denied":
		return "callDenied"
	case "canceled", "cancelled":
		return "callHeadDeleteStatus"
	case "submitted":
		return "callInventorySubmitted"
	case "waiting", "pending":
		return "callWaiting"
	default:
		return "callInventoryRecorded"
	}
}

func (d *toolCallDemo) renderMaterial(c *ui.Context, head recordedToolHead, nameWidth float32) {
	text := func(k string) string { return galleryText(c.Locale(), k) }
	m := inventoryMaterials[head.key]
	key := "inventory/" + head.key
	state := d.replay[key]
	if state == nil {
		state = &sessionRowState{}
		d.replay[key] = state
	}
	o := card.ToolCallOptions{NameWidth: nameWidth, Name: text(head.nameKey()), Summary: m.headerSummary(c.Locale()), Icon: head.icon()}
	o.Status = text(inventoryStatus(m))
	o.Succeeded = m.Status == "completed" || m.Status == "succeeded"
	o.Failed = m.Status == "failed"
	if m.Plan != nil {
		o.ResultMark = func() {
			progressring.Ring(c, progressring.Options{Total: m.Plan.Total, Completed: m.Plan.Completed, Size: 16, Color: c.Theme().TextMuted, ReduceMotion: true})
		}
	}
	switch m.Status {
	case "submitted":
		o.StatusIcon = icons.CircleSmall()
	case "waiting", "pending":
		switch head.key {
		case "callHeadPermission", "callHeadAsk", "callHeadSecret":
			o.Attention = true
		default:
			o.StatusIcon = icons.CircleSmall()
		}
	case "approved":
		o.StatusColor = c.Theme().Success.Mix(c.Theme().TextMuted, .18)
	case "denied":
		o.StatusColor = c.Theme().Danger.Mix(c.Theme().TextMuted, .28)
	}
	o.Detail = func() {
		ui.Text(c, m.Provider+" · "+m.Tool).FontSize(12).FontWeight(600)
		if m.Equivalent {
			ui.Text(c, text("callInventoryEquivalent")).FontSize(11).TextColor(c.Theme().TextMuted)
		}
		if m.Origin == "probe" {
			ui.Text(c, text("callInventoryProtocol")).FontSize(11).TextColor(c.Theme().TextMuted)
		}
		ref := m.Session + " / " + m.Event
		ui.Text(c, ref).FontSize(11).TextColor(c.Theme().TextMuted).SingleLine().Ellipsis("…").Tooltip(ref)
		if m.Input != "" {
			state.block(c, "in", text("callInventoryInput"), "", m.Input)
		}
		if head.key == "callHeadApproach" {
			container := ui.Column(c.Key("thought")).FillWidth().MinWidth(0)
			reader := ui.Local(container, "reader", func() markdown.MarkdownState { return markdown.MarkdownState{} })
			container.Children(func() {
				markdown.MarkdownReader(c.Key("text"), reader, m.Output, markdown.MarkdownReaderOptions{HideHeader: true, Height: 300, BodySize: 13, Label: text(head.nameKey())})
			})
		} else {
			if head.key == "callHeadImageView" {
				ui.Image(c, capturedToolImage()).FillWidth().Height(240).Fit(ui.Contain).Label(m.Summary)
			}
			state.block(c, "out", text("callSessionReceipt"), "", m.Output)
		}
		if related := m.Related; related != nil {
			source := " · "
			if related.Origin == "probe" {
				source = "callInventoryProtocol"
			}
			ui.Text(c, text(source)+" · "+related.Provider+" · "+related.Tool).FontSize(12).FontWeight(600)
			reference := related.Session + " / " + related.Event
			ui.Text(c, reference).FontSize(11).TextColor(c.Theme().TextMuted).SingleLine().Ellipsis("…").Tooltip(reference)
			state.block(c, "related-in", text("callInventoryInput"), "", related.Input)
			state.block(c, "related-out", text("callSessionReceipt"), "", related.Output)
		}
		if head.customInteraction() {
			ui.Text(c, text("callInventoryAuthoredMark")).FontSize(11).TextColor(c.Theme().TextMuted)
			if head.key == "callPlanName" {
				ui.Text(c, text("callPlanTitle")+" · 2/5").FontSize(13).FontWeight(600)
				for _, task := range []string{"callTaskLocate", "callTaskOrder", "callTaskRace", "callTaskFuzz", "callTaskVerify"} {
					ui.Text(c, text(task)).FontSize(13)
				}
			} else {
				ui.Text(c, text(head.key+"Target")).FontSize(13).FontWeight(600)
				ui.Text(c, text(head.key+"Detail")).FontSize(13)
			}
		}
	}
	card.ToolCall(c.Key(head.key), &state.open, o)
}

func (d *toolCallDemo) renderInventory(c *ui.Context) {
	if d.replay == nil {
		d.replay = make(map[string]*sessionRowState)
	}
	text := func(k string) string { return galleryText(c.Locale(), k) }
	var width float32
	for _, h := range recordedToolHeads {
		w, _ := c.MeasureText(0, ui.Span{Text: text(h.nameKey()), Font: c.Theme().Font, Size: 13, Weight: 600})
		width = max(width, float32(math.Ceil(float64(w))))
	}
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(780).Padding(16).Gap(5).Children(func() {
		for _, h := range recordedToolHeads {
			if d.source == "authored" && !h.inCustomView(inventoryMaterials[h.key]) {
				continue
			}
			d.renderMaterial(c, h, width)
		}
	})
	ui.Text(c, text("callInventoryExercises")).Padding(16, 16, 0).FontSize(13).FontWeight(600)
	d.renderExercise(c.Key("exercises"))
}
