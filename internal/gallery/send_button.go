package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const sendButtonID = "send-button-standard"

type sendButtonCodeKey struct {
	Locale                   string
	Status                   button.SendStatus
	Empty, Reduced, Disabled bool
}

type sendButtonDemo struct {
	Status           button.SendStatus
	Disabled         bool
	Draft, lastDraft string
	Stopped          bool
	ReduceMotion     bool
	until            time.Time
	initialized      bool
	code             exampleCodeCache[sendButtonCodeKey]
}

type sendButtonFamily struct{ Form, Module, Preview sendButtonDemo }

func sendButtonCopy(locale, key string) string { return galleryText(locale, "sendButton"+key) }

func (d *sendButtonDemo) init(locale string) {
	if d.initialized {
		return
	}
	d.Status = button.SendIdle
	d.Draft = sendButtonCopy(locale, "Draft")
	d.lastDraft = d.Draft
	d.initialized = true
}

func (d *sendButtonDemo) reset(locale string) {
	d.Status = button.SendIdle
	d.Draft = sendButtonCopy(locale, "Draft")
	d.lastDraft = d.Draft
	d.Stopped = false
	d.Disabled = false
	d.until = time.Time{}
}

func (d *sendButtonDemo) advance(c *ui.Context) {
	d.init(c.Locale())
	if d.Draft != d.lastDraft {
		d.lastDraft = d.Draft
		d.Stopped = false
	}
	if d.Status == button.SendSubmitting && !d.until.IsZero() {
		if !c.Now().Before(d.until) {
			d.Status = button.SendStreaming
			d.until = time.Time{}
		} else {
			c.After(d.until.Sub(c.Now()))
		}
	}
}

func (d *sendButtonDemo) hint(locale string) string {
	switch {
	case d.Disabled:
		return sendButtonCopy(locale, "DisabledHint")
	case d.Status == button.SendSubmitting:
		return sendButtonCopy(locale, "SubmittingHint")
	case d.Status == button.SendStreaming:
		return sendButtonCopy(locale, "StreamingHint")
	case d.Stopped:
		return sendButtonCopy(locale, "StoppedHint")
	case strings.TrimSpace(d.Draft) == "":
		return sendButtonCopy(locale, "EmptyHint")
	default:
		return sendButtonCopy(locale, "ReadyHint")
	}
}

func (d *sendButtonDemo) source(locale string) string {
	empty := strings.TrimSpace(d.Draft) == ""
	return d.code.get(sendButtonCodeKey{locale, d.Status, empty, d.ReduceMotion, d.Disabled}, func() string {
		status := "button.SendIdle"
		switch d.Status {
		case button.SendSubmitting:
			status = "button.SendSubmitting"
		case button.SendStreaming:
			status = "button.SendStreaming"
		}
		return fmt.Sprintf(`button.SendButton(c, button.SendButtonOptions{
    Status:       %s,
    Empty:        %t, // the host owns the draft
    Disabled:     %t,
    ReduceMotion: %t,
    Size:         button.Medium,
    Shape:        button.SendRound,
    OnSend: func() {
        status = button.SendSubmitting
        startRequest() // the host owns the request
    },
    OnStop: func() {
        cancelRequest()
        status = button.SendIdle // after the real cancellation receipt
    },
})`, status, empty, d.Disabled, d.ReduceMotion)
	})
}

func renderSendButtonComposer(c *ui.Context, d *sendButtonDemo) {
	d.advance(c)
	t := c.Theme()
	ui.Column(c).FillWidth().Gap(10).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.End).Gap(8).Children(func() {
			c.Key("draft")
			textarea.TextArea(c, &d.Draft, textarea.TextAreaOptions{
				Label:       sendButtonCopy(c.Locale(), "ComposerLabel"),
				Placeholder: sendButtonCopy(c.Locale(), "Placeholder"),
				MinLines:    2,
				MaxLines:    4,
				Disabled:    d.Disabled,
			}).Grow(1).MinWidth(0)
			c.Key("send")
			button.SendButton(c, button.SendButtonOptions{
				Status:       d.Status,
				Empty:        strings.TrimSpace(d.Draft) == "",
				Disabled:     d.Disabled,
				ReduceMotion: d.ReduceMotion,
				OnSend: func() {
					d.Status = button.SendSubmitting
					d.Stopped = false
					d.until = c.Now().Add(650 * time.Millisecond)
				},
				OnStop: func() {
					d.Status = button.SendIdle
					d.Stopped = true
					d.until = time.Time{}
				},
			})
		})
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, d.hint(c.Locale())).Grow(1).MinWidth(0).FontSize(theme.FontCaption).TextColor(t.TextMuted)
			button.Button(c, sendButtonCopy(c.Locale(), "Reset"), button.ButtonOptions{
				Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet},
			}).OnClick(func() { d.reset(c.Locale()) })
		})
	})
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

func renderSendButtonVariants(c *ui.Context) {
	t := c.Theme()
	labels := sendButtonCopy(c.Locale(), "SendWord")
	ui.Column(c).FillWidth().Gap(14).Children(func() {
		ui.Column(c).Gap(6).Children(func() {
			ui.Text(c, sendButtonCopy(c.Locale(), "Shapes")).FontSize(theme.FontCaption).TextColor(t.TextMuted)
			ui.Row(c).Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
				for _, shape := range []button.SendShape{button.SendRound, button.SendSquare} {
					c.Key(shape)
					button.SendButton(c, button.SendButtonOptions{
						Status: button.SendIdle, Shape: shape, ReduceMotion: true,
						Labels: button.SendButtonLabels{Send: sendButtonShapeWord(c.Locale(), shape) + " " + labels},
						OnSend: func() {},
					})
				}
			})
		})
		ui.Column(c).Gap(6).Children(func() {
			ui.Text(c, sendButtonCopy(c.Locale(), "Sizes")).FontSize(theme.FontCaption).TextColor(t.TextMuted)
			ui.Row(c).Wrap().Gap(10).AlignItems(ui.End).Children(func() {
				for _, size := range []button.Size{button.Small, button.Medium, button.Large} {
					c.Key(size)
					button.SendButton(c, button.SendButtonOptions{
						Status: button.SendIdle, Size: size, ReduceMotion: true,
						Labels: button.SendButtonLabels{Send: sendButtonSizeWord(c.Locale(), size) + " " + labels},
						OnSend: func() {},
					})
				}
			})
		})
		ui.Column(c).Gap(6).Children(func() {
			ui.Text(c, sendButtonCopy(c.Locale(), "States")).FontSize(theme.FontCaption).TextColor(t.TextMuted)
			ui.Row(c).Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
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
					c.Key(state.label)
					word := labels
					if state.status == button.SendStreaming {
						word = sendButtonCopy(c.Locale(), "StopWord")
					}
					button.SendButton(c, button.SendButtonOptions{
						Status: state.status, Empty: state.empty, ReduceMotion: true,
						Labels: button.SendButtonLabels{
							Send:       state.label + " " + word,
							Stop:       state.label + " " + word,
							Submitting: state.label + " " + word,
						},
						OnSend: func() {}, OnStop: func() {},
					})
				}
			})
		})
	})
}

func (s *State) sendButtonSections() []documentSection {
	d := &s.SendButtons.Form
	if s.Browser.ModuleStageOnly {
		d = &s.SendButtons.Module
	}
	return []documentSection{
		{ID: "send-button-example", Title: sendButtonCopy(s.locale, "ExampleTitle"), Body: func(c *ui.Context, width float32) {
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, sendButtonCopy(c.Locale(), "Description")).FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{
				ID: sendButtonID, Label: sendButtonCopy(c.Locale(), "Name"),
				Code: d.source(c.Locale()), Preview: func() { renderSendButtonComposer(c, d) },
				Settings: func() {
					ui.Row(c).Wrap().Gap(16).Children(func() {
						checkbox.Checkbox(c, &d.ReduceMotion, checkbox.CheckboxOptions{Label: sendButtonCopy(c.Locale(), "ReduceMotion")})
						checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: sendButtonCopy(c.Locale(), "Disabled")})
					})
				},
			})
		}},
		{ID: "send-button-variants", Title: sendButtonCopy(s.locale, "VariantsTitle"), Body: func(c *ui.Context, width float32) {
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, sendButtonCopy(c.Locale(), "VariantsDescription")).FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{
				ID: "send-button-shapes-sizes", Label: sendButtonCopy(c.Locale(), "VariantsTitle"),
				Code: `button.SendButton(c, button.SendButtonOptions{
    Status: button.SendIdle,
    Empty:  strings.TrimSpace(draft) == "",
    Size:   button.Large, // Small, Medium or Large
    Shape:  button.SendRound, // or button.SendSquare
    OnSend: send,
    OnStop: stop,
})`,
				Preview: func() { renderSendButtonVariants(c) },
			})
		}},
		{ID: "send-button-contract", Title: sendButtonCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, sendButtonCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}

func renderSendButtonPreview(c *ui.Context) {
	ui.Row(c).Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
		for i, status := range []button.SendStatus{button.SendIdle, button.SendSubmitting, button.SendStreaming} {
			c.Key(i)
			button.SendButton(c, button.SendButtonOptions{
				Status: status, ReduceMotion: true,
				OnSend: func() {}, OnStop: func() {},
			})
		}
	})
}

func sendButtonCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 711, ID: sendButtonID, Name: sendButtonCopy("zh-Hans", "Name"), ShortName: sendButtonCopy("zh-Hans", "Name"), Purpose: sendButtonCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "按钮", Category: "基础与动作", Doc: "docs/components/send-button.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.sendButtonSections() {
			c.Key(section.ID)
			ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
				ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
				section.Body(c, size.ContentWidth)
			})
		}
	}, sections: func(s *State) []documentSection { return s.sendButtonSections() }}
}
