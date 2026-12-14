package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const sendButtonID = "send-button-standard"

type sendButtonCodeKey struct {
	Locale                   string
	Status                   button.SendStatus
	Empty, Reduced, Disabled bool
}

type sendButtonDemo struct {
	Status                          *ui.Signal[int]
	Disabled, Stopped, ReduceMotion *ui.Signal[bool]
	Draft                           *ui.Signal[string]
	until                           *ui.Signal[time.Time]
	code                            exampleCodeCache
}

type sendButtonFamily struct{ Form, Module sendButtonDemo }

func sendButtonCopy(locale, key string) string { return galleryText(locale, "sendButton"+key) }

func (d *sendButtonDemo) init(locale string) {
	if d.Status != nil {
		return
	}
	d.Status = ui.NewSignal(int(button.SendIdle))
	d.Draft = ui.NewSignal(sendButtonCopy(locale, "Draft"))
	d.Stopped, d.Disabled, d.ReduceMotion = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	d.until = ui.NewSignal(time.Time{})
}

func (d *sendButtonDemo) reset(locale string) {
	d.until.Set(time.Time{})
	d.Status.Set(int(button.SendIdle))
	d.Draft.Set(sendButtonCopy(locale, "Draft"))
	d.Stopped.Set(false)
	d.Disabled.Set(false)
}

func (d *sendButtonDemo) empty() bool { return strings.TrimSpace(d.Draft.Get()) == "" }

func (d *sendButtonDemo) hint(locale string) string {
	switch {
	case d.Disabled.Get():
		return sendButtonCopy(locale, "DisabledHint")
	case button.SendStatus(d.Status.Get()) == button.SendSubmitting:
		return sendButtonCopy(locale, "SubmittingHint")
	case button.SendStatus(d.Status.Get()) == button.SendStreaming:
		return sendButtonCopy(locale, "StreamingHint")
	case d.Stopped.Get():
		return sendButtonCopy(locale, "StoppedHint")
	case d.empty():
		return sendButtonCopy(locale, "EmptyHint")
	default:
		return sendButtonCopy(locale, "ReadyHint")
	}
}

func (d *sendButtonDemo) source(locale string) string {
	d.init(locale)
	key := sendButtonCodeKey{locale, button.SendStatus(d.Status.Get()), d.empty(), d.ReduceMotion.Get(), d.Disabled.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		status := "button.SendIdle"
		switch key.Status {
		case button.SendSubmitting:
			status = "button.SendSubmitting"
		case button.SendStreaming:
			status = "button.SendStreaming"
		}
		return fmt.Sprintf(`sendStatus := ui.NewSignal(%s)
theme.WithReducedMotion(ui.NewSignal(%t), func() {
    button.SendButton(button.SendButtonOptions{
        Status: sendStatus.Get,
        Empty:  func() bool { return strings.TrimSpace(draft.Get()) == "" }, // empty now: %t
        Size:   button.Medium,
        Shape:  button.SendRound,
        OnSend: func() {
            sendStatus.Set(button.SendSubmitting)
            startRequest() // the host owns the request
        },
        OnStop: func() {
            cancelRequest()
            sendStatus.Set(button.SendIdle) // after the real cancellation receipt
        },
    }).Disabled(%t)
})`, status, key.Reduced, key.Empty, key.Disabled)
	})
}

func renderSendButtonComposer(d *sendButtonDemo) {
	c := ui.Current()
	d.init(c.Locale())

	theme.WithReducedMotion(d.ReduceMotion, func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(10)).Children(func() {
			ui.TextInput(d.Draft).OnChange(setFlag(d.Stopped, false)).
				Placeholder(sendButtonCopy(c.Locale(), "Placeholder")).Label(sendButtonCopy(c.Locale(), "ComposerLabel")).
				Disabled(d.Disabled).Style(style.Width(style.Fill))
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
				ui.Text(func() string { return d.hint(c.Locale()) }).Style(style.Grow(1), style.MinWidth(0), buttonCaptionSize(), style.TextColor(style.Palette.TextMuted))
				button.Button(sendButtonCopy(c.Locale(), "Reset"), button.Options{
					Style: button.Style{Size: button.Small, Variant: button.Quiet},
				}).OnClick(func() { d.reset(c.Locale()) })
				send := button.SendButton(button.SendButtonOptions{
					Status: func() button.SendStatus { return button.SendStatus(d.Status.Get()) }, Empty: d.empty,
					OnSend: func() {
						d.Status.Set(int(button.SendSubmitting))
						d.Stopped.Set(false)
						d.until.Set(c.Now().Add(650 * time.Millisecond))
					},
					OnStop: func() {
						d.until.Set(time.Time{})
						d.Status.Set(int(button.SendIdle))
						d.Stopped.Set(true)
					},
				}).Disabled(d.Disabled.Get)
				bindButtonDeadline(send, d.until, func() {
					d.until.Set(time.Time{})
					d.Status.Set(int(button.SendStreaming))
				})
			})
		})
	}).Style(style.Width(style.Fill))
}

func sendButtonShapeWord(locale string, shape button.SendShape) string {
	if shape == button.SendRound {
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
				for _, shape := range []button.SendShape{button.SendRound, button.SendSquare} {
					shape := shape
					button.SendButton(button.SendButtonOptions{
						Status: func() button.SendStatus { return button.SendIdle }, Shape: shape,
						Labels: button.SendButtonLabels{Send: func() string {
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
					button.SendButton(button.SendButtonOptions{
						Status: func() button.SendStatus { return button.SendIdle }, Size: size,
						Labels: button.SendButtonLabels{Send: func() string {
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
					status button.SendStatus
					empty  bool
					label  string
				}{
					{button.SendIdle, true, sendButtonCopy(c.Locale(), "StateEmpty")},
					{button.SendIdle, false, sendButtonCopy(c.Locale(), "StateReady")},
					{button.SendSubmitting, false, sendButtonCopy(c.Locale(), "StateSubmitting")},
					{button.SendStreaming, false, sendButtonCopy(c.Locale(), "StateStreaming")},
				} {
					word := labels
					if state.status == button.SendStreaming {
						word = sendButtonCopy(c.Locale(), "StopWord")
					}
					button.SendButton(button.SendButtonOptions{
						Status: func() button.SendStatus { return state.status }, Empty: prop.Flag(state.empty),
						Labels: button.SendButtonLabels{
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

func (s *State) sendButtonDetail() documentDetail {
	d := &s.SendButtons.Form
	if s.Browser.ModuleStageOnly {
		d = &s.SendButtons.Module
	}
	d.init(s.locale)
	build := func() string {
		return "// Interactive send and stop button\n" + d.source(s.locale) + "\n\n// Shape and size options\n" + `button.SendButton(button.SendButtonOptions{
    Status: func() button.SendStatus { return button.SendIdle },
    Empty:  func() bool { return strings.TrimSpace(draft.Get()) == "" },
    Size:   button.Large,     // Small, Medium or Large
    Shape:  button.SendRound, // or button.SendSquare
    OnSend: send,
    OnStop: stop,
})`
	}
	return documentDetail{
		Stages: []documentStage{
			{
				ID:      "send-button-example",
				Title:   sendButtonCopy(s.locale, "ExampleTitle"),
				Preview: func(_ float32) { renderSendButtonComposer(d) },
				Settings: func() {
					c := ui.Current()
					ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
						checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: func() string { return sendButtonCopy(c.Locale(), "ReduceMotion") }})
						checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return sendButtonCopy(c.Locale(), "Disabled") }})
					})
				},
			},
			{
				ID:      "send-button-variants",
				Title:   sendButtonCopy(s.locale, "VariantsTitle"),
				Preview: func(_ float32) { renderSendButtonVariants(d) },
			},
		},
		BuildCode: build,
	}
}

func renderSendButtonPreview() {
	ui.Row().Style(style.Wrap(true), style.Gap(10), style.Align(style.Center)).Children(func() {
		for _, status := range []button.SendStatus{button.SendIdle, button.SendSubmitting, button.SendStreaming} {
			button.SendButton(button.SendButtonOptions{
				Status: func() button.SendStatus { return status },
				OnSend: func() {}, OnStop: func() {},
			})
		}
	})
}

func sendButtonCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 735, ID: sendButtonID, Name: sendButtonCopy("zh-Hans", "Name"), ShortName: sendButtonCopy("zh-Hans", "Name"), Purpose: sendButtonCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "按钮", Category: "基础与动作", Topic: "send-button", Guide: "send-button", sourceFile: "send_button.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, size demoSize) {
		s.renderDocumentDetail(s.sendButtonDetail(), size.ContentWidth)
	}, sections: func(s *State) documentDetail { return s.sendButtonDetail() }}
}
