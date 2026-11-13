package gallery

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const recorderID = "recorder-expanding"

type recorderDemo struct {
	Phase                          recorder.Phase
	Started, DoneAt                time.Time
	Elapsed                        time.Duration
	Samples                        [56]float32
	Soft, Disabled, Reduced, Muted bool
	Last                           string
	code                           exampleCodeCache[recorderCodeKey]
}

type recorderFamily struct{ Form, Module, Preview recorderDemo }
type recorderCodeKey struct{ Soft, Disabled, Reduced bool }

func recorderCopy(language, key string) string { return galleryText(language, "recorder"+key) }

func (d *recorderDemo) options(c *ui.Context) recorder.RecorderOptions {
	now := c.Now()
	if d.Phase == recorder.Recording {
		d.Elapsed = max(0, now.Sub(d.Started))
		tick := int64(d.Elapsed / (70 * time.Millisecond))
		for i := range d.Samples {
			at := tick - int64(len(d.Samples)-1-i)
			d.Samples[i] = 0
			if at >= 0 && !d.Muted {
				d.Samples[i] = recorderDemoLevel(float64(at) * .07)
			}
		}
	}
	if d.Phase == recorder.Processing && !now.Before(d.DoneAt) {
		d.Phase, d.Last = recorder.Idle, "Done"
	}
	appearance := recorder.Outline
	if d.Soft {
		appearance = recorder.Soft
	}
	return recorder.RecorderOptions{
		Phase: d.Phase, Elapsed: d.Elapsed, Samples: d.Samples[:],
		Appearance: appearance, Disabled: d.Disabled, ReduceMotion: d.Reduced,
		OnStart: func() {
			d.Phase, d.Started, d.Elapsed = recorder.Recording, c.Now(), 0
			d.Samples, d.Last = [56]float32{}, "Listening"
		},
		OnConfirm: func() {
			d.Elapsed = max(0, c.Now().Sub(d.Started))
			d.Phase, d.DoneAt, d.Last = recorder.Processing, c.Now().Add(700*time.Millisecond), "Processing"
		},
		OnCancel: func() { d.Phase, d.Last = recorder.Idle, "Canceled" },
	}
}

// Only the showroom synthesizes amplitudes and a processing receipt. The
// public control has no microphone, clock or completion policy of its own.
func recorderDemoLevel(seconds float64) float32 {
	phrase := math.Mod(seconds, 6)
	if phrase < .3 || phrase > 4.9 || phrase > 2.1 && phrase < 2.8 {
		return .025
	}
	envelope := .45 + .2*math.Sin(seconds*2.9)
	detail := .55 + .25*math.Sin(seconds*37) + .2*math.Sin(seconds*59)
	return float32(min(1, max(.07, envelope*detail*1.7)))
}

func renderRecorder(c *ui.Context, d *recorderDemo) {
	stage := ui.Row(c).FillWidth().MinWidth(0).Height(96).Center()
	stage.Children(func() {
		c.Key("voice-recorder")
		recorder.Recorder(c, d.options(c))
	})
	if !c.WindowHidden() && stage.InView() {
		if d.Phase == recorder.Recording {
			c.After(70 * time.Millisecond)
		} else if d.Phase == recorder.Processing {
			c.After(max(0, d.DoneAt.Sub(c.Now())))
		}
	}
}

func (d *recorderDemo) source() string {
	return d.code.get(recorderCodeKey{d.Soft, d.Disabled, d.Reduced}, func() string {
		appearance := "Outline"
		if d.Soft {
			appearance = "Soft"
		}
		return fmt.Sprintf(`// Retain phase, elapsed and samples in the host model per object/window.
// Capture callbacks update that model; finishCapture may show Processing.
// Replace the showroom's simulated signal with your audio input.
c.Key("voice-recorder")
recorder.Recorder(c, recorder.RecorderOptions{
    Phase: phase, Elapsed: elapsed, Samples: samples,
    Appearance: recorder.%s, Disabled: %t, ReduceMotion: %t,
    OnStart: startCapture, OnConfirm: finishCapture, OnCancel: cancelCapture,
})`, appearance, d.Disabled, d.Reduced)
	})
}

func (s *State) recorderSections() []documentSection {
	d := &s.Recorders.Form
	if s.Browser.ModuleStageOnly {
		d = &s.Recorders.Module
	}
	return []documentSection{
		{ID: "usage", Title: recorderCopy(s.locale, "Title"), Body: func(c *ui.Context, _ float32) {
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = d.source()
				ui.Text(c, recorderCopy(c.Locale(), "Description")).FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{ID: recorderID, Label: recorderCopy(c.Locale(), "Title"), Code: code,
				Preview: func() { renderRecorder(c, d) },
				Settings: func() {
					ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
						checkbox.Checkbox(c, &d.Soft, checkbox.CheckboxOptions{Label: recorderCopy(c.Locale(), "Soft")})
						checkbox.Checkbox(c, &d.Muted, checkbox.CheckboxOptions{Label: recorderCopy(c.Locale(), "Muted")})
						checkbox.Checkbox(c, &d.Reduced, checkbox.CheckboxOptions{Label: recorderCopy(c.Locale(), "Reduced")})
						checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: recorderCopy(c.Locale(), "Disabled")})
					})
				},
				Feedback: func() {
					key := d.Last
					if key == "" {
						key = "Ready"
					}
					ui.Text(c, recorderCopy(c.Locale(), key)).Role(ui.RoleStatus).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				},
			})
		}},
		{ID: "contract", Title: recorderCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, recorderCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}

func recorderCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 421, ID: recorderID, Name: recorderCopy("zh-Hans", "Title"), ShortName: recorderCopy("zh-Hans", "Title"), Purpose: recorderCopy("zh-Hans", "Description"),
		NavigationGroup: "基础控件", NavigationModule: "录音", Category: "基础与动作", Doc: "docs/components/recorder.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.recorderSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.recorderSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
