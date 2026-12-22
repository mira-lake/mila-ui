package gallery

import (
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sendbutton"
)

const sendButtonID = "send-button-standard"

type sendButtonDemo struct {
	Status                          *ui.Signal[int]
	Disabled, Stopped, ReduceMotion *ui.Signal[bool]
	Draft                           *ui.Signal[string]
	until                           *ui.Signal[time.Time]
}

type sendButtonFamily struct{ Form, Module sendButtonDemo }

func sendButtonCopy(locale, key string) string { return galleryText(locale, "sendButton"+key) }

func (d *sendButtonDemo) init(locale string) {
	if d.Status != nil {
		return
	}
	d.Status = ui.NewSignal(int(sendbutton.Idle))
	d.Draft = ui.NewSignal(sendButtonCopy(locale, "Draft"))
	d.Stopped, d.Disabled, d.ReduceMotion = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	d.until = ui.NewSignal(time.Time{})
}

func (d *sendButtonDemo) reset(locale string) {
	d.until.Set(time.Time{})
	d.Status.Set(int(sendbutton.Idle))
	d.Draft.Set(sendButtonCopy(locale, "Draft"))
	d.Stopped.Set(false)
	d.Disabled.Set(false)
}

func (d *sendButtonDemo) empty() bool { return strings.TrimSpace(d.Draft.Get()) == "" }

func (d *sendButtonDemo) hint(locale string) string {
	switch {
	case d.Disabled.Get():
		return sendButtonCopy(locale, "DisabledHint")
	case sendbutton.Status(d.Status.Get()) == sendbutton.Submitting:
		return sendButtonCopy(locale, "SubmittingHint")
	case sendbutton.Status(d.Status.Get()) == sendbutton.Streaming:
		return sendButtonCopy(locale, "StreamingHint")
	case d.Stopped.Get():
		return sendButtonCopy(locale, "StoppedHint")
	case d.empty():
		return sendButtonCopy(locale, "EmptyHint")
	default:
		return sendButtonCopy(locale, "ReadyHint")
	}
}

func renderSendButtonComposer(d *sendButtonDemo) {
	c := ui.Current()
	d.init(c.Locale())
	revision := ui.NewSignal(uint64(0))
	submit := func() {
		if d.Disabled.Peek() || d.Status.Peek() != int(sendbutton.Idle) || d.empty() {
			return
		}
		revision.Set(revision.Peek() + 1)
		d.Status.Set(int(sendbutton.Submitting))
		d.Stopped.Set(false)
		d.until.Set(c.Now().Add(650 * time.Millisecond))
	}

	theme.WithReducedMotion(d.ReduceMotion, func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(10)).Children(func() {
			ui.TextInput(d.Draft).OnChange(setFlag(d.Stopped, false)).OnSubmit(submit).
				Placeholder(sendButtonCopy(c.Locale(), "Placeholder")).Label(sendButtonCopy(c.Locale(), "ComposerLabel")).
				Disabled(d.Disabled).Style(style.Width(style.Fill))
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.End), style.Gap(theme.SpaceTight)).Children(func() {
				ui.Text(func() string { return d.hint(c.Locale()) }).Role(ui.RoleStatus).
					Style(style.Shrink(1), style.MinWidth(0), style.TextAlign(style.End), buttonCaptionSize(), style.TextColor(style.Palette.TextMuted))
				send := sendbutton.Button(sendbutton.Options{
					Status: func() sendbutton.Status { return sendbutton.Status(d.Status.Get()) }, Empty: d.empty,
					SendRevision: revision.Get,
					OnSend:       submit,
					OnStop: func() {
						d.until.Set(time.Time{})
						d.Status.Set(int(sendbutton.Idle))
						d.Stopped.Set(true)
					},
				}).Disabled(d.Disabled.Get)
				bindButtonDeadline(send, d.until, func() {
					d.until.Set(time.Time{})
					d.Status.Set(int(sendbutton.Streaming))
				})
			})
		})
	}).Style(style.Width(style.Fill))
}

func sendButtonShapeWord(locale string, shape sendbutton.Shape) string {
	if shape == sendbutton.Round {
		return sendButtonCopy(locale, "Round")
	}
	return sendButtonCopy(locale, "Square")
}

func sendButtonSizeWord(locale string, size button.Size) string {
	switch size {
	case button.Small:
		return sendButtonCopy(locale, "Small")
	case button.Large:
		return sendButtonCopy(locale, "Large")
	default:
		return sendButtonCopy(locale, "Medium")
	}
}

func renderSendButtonVariants(d *sendButtonDemo) {
	c := ui.Current()
	labels := sendButtonCopy(c.Locale(), "SendWord")
	ui.Column().Style(style.Gap(14)).Children(func() {
		ui.Column().Style(style.Gap(6)).Children(func() {
			ui.Text(sendButtonCopy(c.Locale(), "Shapes")).Style(buttonCaptionSize(), style.TextColor(style.Palette.TextMuted))
			ui.Row().Style(style.Wrap(true), style.Gap(10), style.Align(style.Center)).Children(func() {
				for _, shape := range []sendbutton.Shape{sendbutton.Round, sendbutton.Square} {
					shape := shape
					sendbutton.Button(sendbutton.Options{
						Status: func() sendbutton.Status { return sendbutton.Idle }, Shape: shape,
						Labels: sendbutton.Labels{Send: func() string {
							return sendButtonShapeWord(c.Locale(), shape) + " " + sendButtonCopy(c.Locale(), "SendWord")
						}},
						OnSend: func() {},
					})
				}
			})
		})
		ui.Column().Style(style.Gap(6)).Children(func() {
			ui.Text(sendButtonCopy(c.Locale(), "Sizes")).Style(buttonCaptionSize(), style.TextColor(style.Palette.TextMuted))
			ui.Row().Style(style.Wrap(true), style.Gap(10), style.Align(style.Center)).Children(func() {
				for _, size := range []button.Size{button.Small, button.Medium, button.Large} {
					size := size
					sendbutton.Button(sendbutton.Options{
						Status: func() sendbutton.Status { return sendbutton.Idle }, Size: size,
						Labels: sendbutton.Labels{Send: func() string {
							return sendButtonSizeWord(c.Locale(), size) + " " + sendButtonCopy(c.Locale(), "SendWord")
						}},
						OnSend: func() {},
					})
				}
			})
		})
		ui.Column().Style(style.Gap(6)).Children(func() {
			ui.Text(sendButtonCopy(c.Locale(), "States")).Style(buttonCaptionSize(), style.TextColor(style.Palette.TextMuted))
			ui.Row().Style(style.Wrap(true), style.Gap(10), style.Align(style.Center)).Children(func() {
				for _, state := range []struct {
					status sendbutton.Status
					empty  bool
					label  string
				}{
					{sendbutton.Idle, true, sendButtonCopy(c.Locale(), "StateEmpty")},
					{sendbutton.Idle, false, sendButtonCopy(c.Locale(), "StateReady")},
					{sendbutton.Submitting, false, sendButtonCopy(c.Locale(), "StateSubmitting")},
					{sendbutton.Streaming, false, sendButtonCopy(c.Locale(), "StateStreaming")},
				} {
					word := labels
					if state.status == sendbutton.Streaming {
						word = sendButtonCopy(c.Locale(), "StopWord")
					}
					sendbutton.Button(sendbutton.Options{
						Status: func() sendbutton.Status { return state.status }, Empty: prop.Flag(state.empty),
						Labels: sendbutton.Labels{
							Send:       prop.Str(state.label + " " + word),
							Stop:       prop.Str(state.label + " " + word),
							Submitting: prop.Str(state.label + " " + word),
						},
						OnSend: func() {}, OnStop: func() {},
					})
				}
			})
		})
	})
}

func renderSendButtonSettings(d *sendButtonDemo) {
	c := ui.Current()
	d.init(c.Locale())
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(16)).Children(func() {
		checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: func() string { return sendButtonCopy(c.Locale(), "ReduceMotion") }})
		checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return sendButtonCopy(c.Locale(), "Disabled") }})
		button.Button(sendButtonCopy(c.Locale(), "Reset"), button.Options{
			Style: button.Style{Size: button.Small, Variant: button.Quiet},
		}).OnClick(func() { d.reset(c.Locale()) })
	})
}

func (s *State) sendButtonDetail() documentDetail {
	d := &s.SendButtons.Form
	if s.Browser.ModuleStageOnly {
		d = &s.SendButtons.Module
	}
	d.init(s.locale)
	return documentDetail{
		Stages: []documentStage{
			{
				ID:       "send-button-example",
				Title:    sendButtonCopy(s.locale, "ExampleTitle"),
				Preview:  func(_ float32) { renderSendButtonComposer(d) },
				Settings: func() { renderSendButtonSettings(d) },
			},
			{
				ID:      "send-button-variants",
				Title:   sendButtonCopy(s.locale, "VariantsTitle"),
				Preview: func(_ float32) { renderSendButtonVariants(d) },
			},
		},
		Code: compiledExample("SendButton-01"),
	}
}

func renderSendButtonPreview() {
	ui.Row().Style(style.Wrap(true), style.Gap(10), style.Align(style.Center)).Children(func() {
		for _, status := range []sendbutton.Status{sendbutton.Idle, sendbutton.Submitting, sendbutton.Streaming} {
			sendbutton.Button(sendbutton.Options{
				Status: func() sendbutton.Status { return status },
				OnSend: func() {}, OnStop: func() {},
			})
		}
	})
}

func sendButtonCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 735, ID: sendButtonID, Name: sendButtonCopy("zh-Hans", "Name"), ShortName: sendButtonCopy("zh-Hans", "Name"), Purpose: sendButtonCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "按钮", Category: "基础与动作", Topic: "send-button", Guide: "send-button", sourceFile: "send_button.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.sendButtonDetail() }}
}
