package gallery

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const recorderID = "recorder-expanding"

var recorderIDs = [...]string{recorderID, "recorder-sliding"}

func recorderIndex(id string) int {
	for i, candidate := range recorderIDs {
		if id == candidate {
			return i
		}
	}
	return -1
}

func recorderFormCopy(language string, index int, key string) string {
	if index == 1 {
		key = "Slide" + key
	}
	return recorderCopy(language, key)
}

type recorderDemo struct {
	Phase                          recorder.Phase
	Started, DoneAt                time.Time
	Elapsed                        time.Duration
	Samples                        [56]float32
	Soft, Disabled, Reduced, Muted bool
	Sliding                        bool
	Placement, Direction           string
	Last                           string
	code                           exampleCodeCache[recorderCodeKey]
}

type recorderFamily struct{ Forms, Modules, Previews [2]recorderDemo }

func recorderExample(examples *[2]recorderDemo, index int) *recorderDemo {
	d := &examples[index]
	d.Sliding = index == 1
	if d.Placement == "" {
		d.Placement = "right"
	}
	if d.Direction == "" {
		d.Direction = "auto"
	}
	return d
}

type recorderCodeKey struct {
	Soft, Disabled, Reduced, Sliding bool
	Placement, Direction             string
}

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
	expansion := recorder.Centered
	if d.Sliding {
		expansion = recorder.SlideAuto
		if d.Direction == "left" {
			expansion = recorder.SlideLeft
		} else if d.Direction == "right" {
			expansion = recorder.SlideRight
		}
	}
	return recorder.RecorderOptions{
		Phase: d.Phase, Elapsed: d.Elapsed, Samples: d.Samples[:],
		Expansion: expansion, Appearance: appearance, Disabled: d.Disabled, ReduceMotion: d.Reduced,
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
		if !d.Sliding {
			c.Key("voice-recorder")
			recorder.Recorder(c, d.options(c))
			return
		}
		ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
			lane := ui.Row(c).Grow(1).MinWidth(40).Height(40).AlignItems(ui.Center).Justify(recorderAlignment(d.Placement))
			lane.Children(func() {
				c.Key("toolbar-add")
				add := button.IconButton(c, recorderCopy(c.Locale(), "ToolbarAdd"), icons.Plus(), button.ButtonStyle{Variant: button.Quiet}).Size(32, 32).Radius(16).Absolute().Top(4)
				if d.Placement == "left" {
					add.Right(0)
				} else {
					add.Left(0)
				}
				if lane.Bounds().W >= 400 {
					c.Key("toolbar-model")
					model := button.Button(c, recorderCopy(c.Locale(), "ToolbarModel"), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet}}).Absolute().Top(2)
					if d.Placement == "left" {
						model.Right(36)
					} else {
						model.Left(36)
					}
				}
				o := d.options(c)
				o.SlideBounds = lane.Bounds()
				c.Key("voice-recorder")
				recorder.Recorder(c, o)
			})
			c.Key("toolbar-send")
			button.IconButton(c, recorderCopy(c.Locale(), "ToolbarSend"), icons.ArrowUp(), button.ButtonStyle{Variant: button.Neutral}).Size(40, 40)
		})
	})
	if !c.WindowHidden() && stage.InView() {
		if d.Phase == recorder.Recording {
			c.After(70 * time.Millisecond)
		} else if d.Phase == recorder.Processing {
			c.After(max(0, d.DoneAt.Sub(c.Now())))
		}
	}
}

func recorderAlignment(placement string) ui.Align {
	if placement == "left" {
		return ui.Start
	}
	if placement == "center" {
		return ui.Center
	}
	return ui.End
}

func (d *recorderDemo) source() string {
	return d.code.get(recorderCodeKey{d.Soft, d.Disabled, d.Reduced, d.Sliding, d.Placement, d.Direction}, func() string {
		appearance := "Outline"
		if d.Soft {
			appearance = "Soft"
		}
		expansion := ""
		if d.Sliding {
			direction := "SlideAuto"
			if d.Direction == "left" {
				direction = "SlideLeft"
			} else if d.Direction == "right" {
				direction = "SlideRight"
			}
			expansion = "\n    Expansion: recorder." + direction + ", SlideBounds: area.Bounds(),"
		}
		code := fmt.Sprintf(`// Retain phase, elapsed and samples in the host model per object/window.
// Capture callbacks update that model; finishCapture may show Processing.
// Replace the showroom's simulated signal with your audio input.
c.Key("voice-recorder")
recorder.Recorder(c, recorder.RecorderOptions{
    Phase: phase, Elapsed: elapsed, Samples: samples,%s
    Appearance: recorder.%s, Disabled: %t, ReduceMotion: %t,
    OnStart: startCapture, OnConfirm: finishCapture, OnCancel: cancelCapture,
})`, expansion, appearance, d.Disabled, d.Reduced)
		if d.Sliding {
			alignment := "End"
			if d.Placement == "left" {
				alignment = "Start"
			} else if d.Placement == "center" {
				alignment = "Center"
			}
			code = `// Bound the reveal to its recording area, excluding persistent actions.
area := ui.Row(c).FillWidth().MinWidth(160).Height(96).
    Justify(ui.` + alignment + `).AlignItems(ui.Center)
area.Children(func() {
` + "    " + strings.ReplaceAll(code, "\n", "\n    ") + "\n})"
		}
		return code
	})
}

func (s *State) recorderSections(index int) []documentSection {
	examples := &s.Recorders.Forms
	if s.Browser.ModuleStageOnly {
		examples = &s.Recorders.Modules
	}
	d := recorderExample(examples, index)
	return []documentSection{
		{ID: "usage", Title: recorderFormCopy(s.locale, index, "Title"), Body: func(c *ui.Context, _ float32) {
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = d.source()
				ui.Text(c, recorderFormCopy(c.Locale(), index, "Description")).FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{ID: recorderIDs[index], Label: recorderFormCopy(c.Locale(), index, "Title"), Code: code,
				Preview: func() { renderRecorder(c, d) },
				Settings: func() {
					if index == 1 {
						for _, setting := range []struct {
							key     string
							value   *string
							choices []segmented.SegmentOption
						}{
							{"Placement", &d.Placement, []segmented.SegmentOption{{ID: "left", Label: recorderCopy(c.Locale(), "PlaceLeft")}, {ID: "center", Label: recorderCopy(c.Locale(), "PlaceCenter")}, {ID: "right", Label: recorderCopy(c.Locale(), "PlaceRight")}}},
							{"Direction", &d.Direction, []segmented.SegmentOption{{ID: "auto", Label: recorderCopy(c.Locale(), "Auto")}, {ID: "left", Label: recorderCopy(c.Locale(), "ToLeft")}, {ID: "right", Label: recorderCopy(c.Locale(), "ToRight")}}},
						} {
							c.Key(setting.key)
							ui.Column(c).FillWidth().Gap(6).Children(func() {
								ui.Text(c, recorderCopy(c.Locale(), setting.key)).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
								segmented.Segmented(c, setting.value, setting.choices, segmented.SegmentedOptions{Label: recorderCopy(c.Locale(), setting.key), Size: button.Small, OnChange: func(string) { c.After(0) }})
							})
						}
					}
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

func recorderCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 421 + index, ID: recorderIDs[index], Name: recorderFormCopy("zh-Hans", index, "Title"), ShortName: recorderFormCopy("zh-Hans", index, "Title"), Purpose: recorderFormCopy("zh-Hans", index, "Description"),
		NavigationGroup: "基础控件", NavigationModule: "录音", Category: "基础与动作", Doc: "docs/components/recorder.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.recorderSections(index) },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.recorderSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
