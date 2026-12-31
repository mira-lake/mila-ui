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
	locale                          string
	Status                          *ui.Signal[int]
	Disabled, Stopped, ReduceMotion *ui.Signal[bool]
	Draft                           *ui.Signal[string]
	until                           *ui.Signal[time.Time]
}

type sendButtonFamily struct{ Form, Module sendButtonDemo }

func sendButtonCopy(locale, key string) string { return galleryText(locale, "sendButton"+key) }

func (d *sendButtonDemo) init(locale string) {
	if d.Status == nil {
		d.locale = locale
		d.Status = ui.NewSignal(int(sendbutton.Idle))
		d.Draft = ui.NewSignal(sendButtonCopy(locale, "Draft")).OwnedWrite()
		d.Stopped, d.Disabled, d.ReduceMotion = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		d.until = ui.NewSignal(time.Time{})
		return
	}
	if locale == "" || d.locale == locale {
		return
	}
	if d.Draft.Peek() == sendButtonCopy(d.locale, "Draft") {
		d.Draft.Set(sendButtonCopy(locale, "Draft"))
	}
	d.locale = locale
}

func (d *sendButtonDemo) reset(locale string) {
	d.locale = locale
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
	ui.Watch(c.Locale, func(locale, _ string) { d.init(locale) })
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
			// Re-entering the draft arms the next send. Repeated activations at
			// the stop target cannot dispatch the retained text.
			ui.TextInput(d.Draft).OnChange(setFlag(d.Stopped, false)).OnSubmit(submit).
				Placeholder(liveText(sendButtonCopy, "Placeholder")).Label(liveText(sendButtonCopy, "ComposerLabel")).
				Disabled(d.Disabled).Style(style.Width(style.Fill)).OnFocus(func(focused bool) {
				if focused {
					d.Stopped.Set(false)
				}
			})
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.End), style.Gap(theme.SpaceTight)).Children(func() {
				ui.Text(func() string { return d.hint(c.Locale()) }).Role(ui.RoleStatus).
					Style(style.Shrink(1), style.MinWidth(0), style.TextAlign(style.End), buttonCaptionSize(), style.TextColor(style.Palette.TextMuted))
				send := sendbutton.Button(sendbutton.Options{
					Status: func() sendbutton.Status { return sendbutton.Status(d.Status.Get()) },
					Empty:  func() bool { return d.Stopped.Get() || d.empty() },
					Labels: sendbutton.Labels{Empty: func() string {
						if d.Stopped.Get() {
							return sendButtonCopy(c.Locale(), "StoppedHint")
						}
						return ""
					}},
					SendRevision: revision.Get,
					OnSend:       submit,
					OnStop: func() {
						d.until.Set(time.Time{})
						d.Status.Set(int(sendbutton.Idle))
						d.Stopped.Set(true)
					},
				}).Disabled(d.Disabled.Get).TooltipPlacement(ui.Placement{Side: ui.SideBottom, Align: style.Center, Offset: theme.SpaceInline})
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
	ui.Column().Style(style.Gap(14)).Children(func() {
		ui.Column().Style(style.Gap(6)).Children(func() {
			ui.Text(liveText(sendButtonCopy, "Shapes")).Style(buttonCaptionSize(), style.TextColor(style.Palette.TextMuted))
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
			ui.Text(liveText(sendButtonCopy, "Sizes")).Style(buttonCaptionSize(), style.TextColor(style.Palette.TextMuted))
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
			ui.Text(liveText(sendButtonCopy, "States")).Style(buttonCaptionSize(), style.TextColor(style.Palette.TextMuted))
			ui.Row().Style(style.Wrap(true), style.Gap(10), style.Align(style.Center)).Children(func() {
				for _, state := range []struct {
					status sendbutton.Status
					empty  bool
					key    string
				}{
					{sendbutton.Idle, true, "StateEmpty"},
					{sendbutton.Idle, false, "StateReady"},
					{sendbutton.Submitting, false, "StateSubmitting"},
					{sendbutton.Streaming, false, "StateStreaming"},
				} {
					state := state
					wordKey := "SendWord"
					if state.status == sendbutton.Streaming {
						wordKey = "StopWord"
					}
					label := func() string {
						locale := c.Locale()
						return sendButtonCopy(locale, state.key) + " " + sendButtonCopy(locale, wordKey)
					}
					sendbutton.Button(sendbutton.Options{
						Status: func() sendbutton.Status { return state.status }, Empty: prop.Flag(state.empty),
						Labels: sendbutton.Labels{
							Send:       label,
							Stop:       label,
							Submitting: label,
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
	ui.Watch(c.Locale, func(locale, _ string) { d.init(locale) })
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(16)).Children(func() {
		checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: liveText(sendButtonCopy, "ReduceMotion")})
		checkbox.Checkbox(d.Disabled, checkbox.Options{Label: liveText(sendButtonCopy, "Disabled")})
		button.Button(liveText(sendButtonCopy, "Reset"), button.Options{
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
	return CatalogEntry{key: sendButtonID, Name: sendButtonCopy("zh-Hans", "Name"), ShortName: sendButtonCopy("zh-Hans", "Name"), Purpose: sendButtonCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "按钮", Category: "基础与动作", Topic: "send-button", Guide: "send-button", sourceFile: "send_button.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.sendButtonDetail() }}
}
