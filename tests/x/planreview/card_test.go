package planreview_test

import (
	"image"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/approval"
	"github.com/mira-lake/mila-ui/x/planreview"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestCardMatchesToolAndApproval(t *testing.T) {
	// Identical glyphs and labels let the rendered tool card serve as a live
	// reference for icon geometry, corner radii and the complete action strip.
	const detail = "Resume from the last checkpoint."
	name, title, status := prop.Str("Plan"), prop.Str("Review"), prop.Str("Your decision")
	type layout struct {
		header, footer      *image.RGBA
		head                ui.Rect
		titleX, left, right float32
	}
	measure := func(render func() ui.Element) layout {
		t.Helper()
		var card ui.Element
		h := testkit.New(t, func() {
			card = render()
		}, testkit.WithSize(480, 460), testkit.WithReduceMotion(true), testkit.WithMode(theme.AppearanceLight))
		h.SetLocale("en")
		h.SettleFrames(5)
		box := card.LayoutBounds()
		head := h.MustAccessByRole(ui.RoleDisclosure, "Plan Review Your decision").Bounds
		body := h.MustFind(detail)
		run := h.MustAccessByRole(ui.RoleButton, "Run plan").Bounds
		img := h.Image()
		header := box
		header.H = head.Y + head.H - box.Y
		// Text line heights leave fractional origins. Compare at the painted pixel boundary.
		footer := box
		footer.Y = float32(math.Round(float64(run.Y))) - 12
		footer.H = float32(math.Round(float64(box.Y+box.H))) - footer.Y
		return layout{
			header: testkit.CropRGBA(img, header), footer: testkit.CropRGBA(img, footer),
			head: head, titleX: h.MustFind("Plan").X,
			left: body.X - box.X, right: box.X + box.W - body.X - body.W,
		}
	}
	want := measure(func() ui.Element {
		return toolcall.ToolCall(ui.NewSignal(true), toolcall.Options{
			Style: toolcall.Outlined, Name: name, Summary: title, Status: status,
			Icon: icons.FileText(), IconTone: toolcall.IconThink,
			Detail: func() { ui.Text(detail).Style(s.Width(s.Fill)) },
			Actions: func() {
				button.ActionGroup().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					button.Button("Ask AI to revise", button.Options{Style: button.Style{Size: button.Small, Variant: button.Neutral}})
					button.Button("Run plan", button.Options{Style: button.Style{Size: button.Small, Variant: button.Primary}})
				})
			},
		})
	})
	check := func(kind string, got layout) {
		t.Helper()
		if got.head != want.head || got.titleX != want.titleX || !testkit.ImagesEqual(got.header, want.header) {
			t.Errorf("%s header, icon, title or outline differs: %+v, want %+v", kind, got, want)
		}
		if got.left != want.left || got.right != want.right {
			t.Errorf("%s body padding (%g, %g), want (%g, %g)", kind, got.left, got.right, want.left, want.right)
		}
		if !testkit.ImagesEqual(got.footer, want.footer) {
			t.Errorf("%s action strip padding or outline differs: %v, want %v", kind, got.footer.Bounds(), want.footer.Bounds())
		}
	}
	check("approval", measure(func() ui.Element {
		var st approval.State
		st.SetOpen(true)
		return approval.Card(&st, approval.Options{
			Name: name, Summary: title, Status: status, Icon: icons.FileText(), IconTone: toolcall.IconThink,
			Command: &approval.Command{Text: "go test ./export", CWD: "transfer-service"}, Note: prop.Str(detail),
			Actions: []approval.Action{{Label: "Ask AI to revise", OnClick: func() {}}, {Label: "Run plan", Primary: true, OnClick: func() {}}},
		})
	}))
	check("plan", measure(func() ui.Element {
		p := ready(detail)
		return planreview.Card(&planreview.State{}, planreview.CardOptions{
			Plan: func() *planreview.Plan { return p }, OnDecide: func(planreview.Decision) {},
		})
	}))
}

func TestPlanDisclosureAndLinks(t *testing.T) {
	p := ready("Summary")
	live := ui.NewSignal(p)
	var st planreview.State
	var opens int
	h := testkit.New(t, func() {
		planreview.Card(&st, planreview.CardOptions{Plan: live.Get, OnOpen: func() { opens++ }})
	}, testkit.WithSize(460, 340), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(4)
	const header = "Plan Review Your decision"
	h.MustClick("Open plan · Review")
	h.MustClick("Open plan")
	if opens != 2 || !h.MustAccessByRole(ui.RoleDisclosure, header).Expanded {
		t.Fatal("open actions toggled disclosure or missed a click")
	}
	h.MustClick(header)
	h.SettleFrames(4)
	if h.HasExactText("Summary") {
		t.Fatal("detail still mounted")
	}
	h.MustClick(header)
	h.SettleFrames(4)
	history := *p
	history.Phase = planreview.Replaced
	live.Set(&history)
	h.SettleFrames(4)
	if !h.MustAccessByRole(ui.RoleDisclosure, "Plan Review Revision requested").Expanded {
		t.Fatal("manual expansion was lost")
	}
	history2 := history
	history2.Version = "2"
	live.Set(&history2)
	h.SettleFrames(4)
	if h.MustAccessByRole(ui.RoleDisclosure, "Plan Review Revision requested").Expanded {
		t.Fatal("manual expansion leaked to a different version")
	}
}

func TestWritingUpdatesKeepDisclosureAndPress(t *testing.T) {
	p := ready("First")
	p.Phase = planreview.Writing
	live := ui.NewSignal(p)
	var st planreview.State
	var opens int
	h := testkit.New(t, func() {
		planreview.Card(&st, planreview.CardOptions{Plan: live.Get, OnOpen: func() { opens++ }})
	}, testkit.WithSize(460, 340), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)
	pt := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Open plan"))
	h.Press(pt, 0)
	next := *p
	next.Markdown += " paragraph"
	live.Set(&next)
	h.Frame()
	h.Release(pt)
	h.SettleFrames(3)
	if opens != 1 || !h.HasText("First paragraph") {
		t.Fatal("a streaming update interrupted the open action or left stale text")
	}
	h.MustClick("Plan Review Writing")
	h.SettleFrames(3)
	done := next
	done.Phase = planreview.Ready
	live.Set(&done)
	h.SettleFrames(3)
	if h.MustAccessByRole(ui.RoleDisclosure, "Plan Review Your decision").Expanded {
		t.Fatal("finishing the plan discarded the user's disclosure preference")
	}
}
