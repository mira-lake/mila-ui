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

const recorderSamplePeriod = 70 * time.Millisecond

var (
	recorderIDs   = [...]string{recorderID, "recorder-sliding", "recorder-inplace"}
	recorderPages = [...]int{448, 449, 782}
)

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
	} else if index == 2 {
		key = "InPlace" + key
	}
	return recorderCopy(language, key)
}

type recorderDemo struct {
	Phase                          recorder.Phase
	Started, DoneAt                time.Time
	Elapsed                        time.Duration
	Samples                        [56]float32
	Soft, Disabled, Reduced, Muted bool
	Microphone                     bool
	input                          *recorderInput
	Sliding, InPlace               bool
	Placement, Direction           string
	AppearanceKey, SizeKey         string
	Last                           string
	code                           exampleCodeCache[recorderCodeKey]
}

type recorderFamily struct {
	Forms, Modules, Previews [3]recorderDemo
	open                     microphoneOpener
}

func recorderExample(examples *[3]recorderDemo, index int) *recorderDemo {
	d := &examples[index]
	d.Sliding = index == 1
	d.InPlace = index == 2
	if d.Placement == "" {
		d.Placement = "right"
	}
	if d.Direction == "" {
		d.Direction = "auto"
	}
	if d.AppearanceKey == "" {
		d.AppearanceKey = "quiet"
	}
	if d.SizeKey == "" {
		d.SizeKey = "small"
	}
	return d
}

type recorderCodeKey struct {
	Soft, Disabled, Reduced, Sliding, InPlace bool
	Placement, Direction                      string
	AppearanceKey, SizeKey                    string
}

func recorderCopy(language, key string) string { return galleryText(language, "recorder"+key) }

func (d *recorderDemo) options(c *ui.Context) recorder.Options {
	now := c.Now()
	if d.Phase == recorder.Recording {
		if d.Started.IsZero() {
			d.Started = now
		}
		d.Elapsed = max(0, now.Sub(d.Started))
		if !d.Microphone && !d.InPlace {
			tick := int64(d.Elapsed / recorderSamplePeriod)
			for i := range d.Samples {
				at := tick - int64(len(d.Samples)-1-i)
				d.Samples[i] = 0
				if at >= 0 && !d.Muted {
					d.Samples[i] = recorderDemoLevel(float64(at) * .07)
				}
			}
		}
	}
	if d.Phase == recorder.Processing && !now.Before(d.DoneAt) {
		d.Phase, d.Last = recorder.Idle, "Done"
	}
	appearance, _ := d.appearance()
	size, _ := d.size()
	expansion, _ := d.expansion()
	var samples []float32
	if !d.InPlace || d.Microphone {
		samples = d.Samples[:]
	}
	return recorder.Options{
		Phase: d.Phase, Elapsed: d.Elapsed, Samples: samples,
		Appearance: appearance, Expansion: expansion, Size: size,
		Disabled: d.Disabled || d.input != nil && d.input.pending, ReduceMotion: d.Reduced,
		OnStart: func() {
			if d.Microphone && d.input != nil {
				d.startMicrophone()
				return
			}
			d.Phase, d.Started, d.Elapsed = recorder.Recording, c.Now(), 0
			d.Samples, d.Last = [56]float32{}, "Listening"
		},
		OnConfirm: func() {
			if d.Microphone {
				d.stopMicrophone()
				return
			}
			d.Elapsed = max(0, c.Now().Sub(d.Started))
			d.Phase, d.DoneAt, d.Last = recorder.Processing, c.Now().Add(700*time.Millisecond), "Processing"
		},
		OnCancel: func() {
			if d.Microphone {
				d.stopMicrophone()
			} else {
				d.Phase, d.Last = recorder.Idle, "Canceled"
			}
		},
	}
}

// The showroom supplies either local microphone levels or a synthetic signal.
// The public control has no capture, clock or completion policy of its own.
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
		if d.InPlace {
			tok := theme.TokensFor(c.Theme())
			size, _ := d.size()
			barHeight := float32(44)
			sendSize := button.Small
			if size == recorder.SizeMedium {
				barHeight = 48
				sendSize = button.Medium
			} else if size == recorder.SizeDefault {
				barHeight = 52
				sendSize = button.Medium
			}
			bar := ui.Row(c).FillWidth().MinWidth(0).Height(barHeight).Padding(0, 10).Gap(6).
				AlignItems(ui.Center).Radius(12).Background(tok.Surface.Raised).Border(theme.BorderWidthBase, tok.Border.Control)
			bar.Children(func() {
				c.Key("toolbar-tools")
				ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
					c.Key("toolbar-add")
					button.IconButton(c, recorderCopy(c.Locale(), "ToolbarAdd"), icons.Plus(), button.Style{
						Variant: button.Quiet, Size: button.Small,
					}).Size(28, 28).Radius(14)
					if stage.Bounds().W >= 400 {
						c.Key("toolbar-model")
						button.Button(c, recorderCopy(c.Locale(), "ToolbarModel"), button.Options{
							Style: button.Style{Variant: button.Quiet, Size: button.Small},
						})
					}
				})
				ui.Box(c).Grow(1).MinWidth(0)
				c.Key("voice-recorder")
				recorder.Recorder(c, d.options(c))
				c.Key("toolbar-send")
				send := button.SendButton(c, button.SendButtonOptions{
					Status:       button.SendIdle,
					Empty:        false,
					ReduceMotion: d.Reduced,
					Size:         sendSize,
					Shape:        button.SendRound,
					Labels:       button.SendButtonLabels{Send: recorderCopy(c.Locale(), "ToolbarSend")},
					OnSend:       func() {},
				})
				if size == recorder.SizeDefault {
					send.Size(40, 40).Radius(20)
				}
			})
			return
		}
		if !d.Sliding {
			c.Key("voice-recorder")
			recorder.Recorder(c, d.options(c))
			return
		}
		t := c.Theme()
		ui.Row(c).FillWidth().MinWidth(0).Height(48).Padding(4, 0).Gap(8).
			AlignItems(ui.Center).Radius(12).Background(t.Surface).Children(func() {
			tools := func() {
				c.Key("toolbar-tools")
				ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
					c.Key("toolbar-add")
					button.IconButton(c, recorderCopy(c.Locale(), "ToolbarAdd"), icons.Plus(), button.Style{Variant: button.Quiet}).Size(32, 32).Radius(16)
					if stage.Bounds().W >= 400 {
						c.Key("toolbar-model")
						button.Button(c, recorderCopy(c.Locale(), "ToolbarModel"), button.Options{Style: button.Style{Variant: button.Quiet}})
					}
				})
			}
			recording := func() {
				c.Key("recording-area")
				alignment, _ := recorderAlignment(d.Placement)
				area := ui.Row(c).Grow(1).MinWidth(120).Height(40).AlignItems(ui.Center).Justify(alignment)
				area.Children(func() {
					o := d.options(c)
					o.SlideBounds = area.Bounds()
					c.Key("voice-recorder")
					recorder.Recorder(c, o)
				})
			}
			if d.Placement == "left" {
				recording()
				tools()
			} else {
				tools()
				recording()
			}
			c.Key("toolbar-send")
			button.IconButton(c, recorderCopy(c.Locale(), "ToolbarSend"), icons.ArrowUp(), button.Style{Variant: button.Neutral}).Size(40, 40)
		})
	})
	if !c.WindowHidden() && stage.InView() {
		if d.Phase == recorder.Recording && !d.Microphone {
			if d.InPlace {
				c.After(time.Second - d.Elapsed%time.Second)
			} else {
				c.After(recorderSamplePeriod - d.Elapsed%recorderSamplePeriod)
			}
		} else if d.Phase == recorder.Processing {
			c.After(max(0, d.DoneAt.Sub(c.Now())))
		}
	}
}

func (d *recorderDemo) appearance() (recorder.Appearance, string) {
	if d.InPlace {
		switch d.AppearanceKey {
		case "outline":
			return recorder.Outline, "Outline"
		case "soft":
			return recorder.Soft, "Soft"
		default:
			return recorder.Quiet, "Quiet"
		}
	}
	if d.Soft {
		return recorder.Soft, "Soft"
	}
	return recorder.Outline, "Outline"
}

func (d *recorderDemo) size() (recorder.Size, string) {
	if !d.InPlace {
		return recorder.SizeDefault, "SizeDefault"
	}
	switch d.SizeKey {
	case "medium":
		return recorder.SizeMedium, "SizeMedium"
	case "default":
		return recorder.SizeDefault, "SizeDefault"
	default:
		return recorder.SizeSmall, "SizeSmall"
	}
}

func (d *recorderDemo) expansion() (recorder.Expansion, string) {
	if d.InPlace {
		return recorder.InPlace, "InPlace"
	}
	if !d.Sliding {
		return recorder.Centered, "Centered"
	}
	switch d.Direction {
	case "left":
		return recorder.SlideLeft, "SlideLeft"
	case "right":
		return recorder.SlideRight, "SlideRight"
	default:
		return recorder.SlideAuto, "SlideAuto"
	}
}

func recorderAlignment(placement string) (ui.Align, string) {
	switch placement {
	case "left":
		return ui.Start, "Start"
	case "center":
		return ui.Center, "Center"
	default:
		return ui.End, "End"
	}
}

func (d *recorderDemo) source() string {
	return d.code.get(recorderCodeKey{
		d.Soft, d.Disabled, d.Reduced, d.Sliding, d.InPlace,
		d.Placement, d.Direction, d.AppearanceKey, d.SizeKey,
	}, func() string {
		_, appearance := d.appearance()
		size, sizeName := d.size()
		_, direction := d.expansion()
		if d.InPlace {
			sendSize := "Small"
			if size != recorder.SizeSmall {
				sendSize = "Medium"
			}
			return fmt.Sprintf(`// Keep phase and elapsed time in the host model per object/window.
// InPlace keeps a fixed square slot beside Send without sliding or shifting siblings.
ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
    c.Key("voice-recorder")
    recorder.Recorder(c, recorder.Options{
        Expansion: recorder.InPlace, Size: recorder.%s,
        Appearance: recorder.%s,
        Phase: phase, Elapsed: elapsed,
        Disabled: %t, ReduceMotion: %t,
        OnStart: startCapture, OnConfirm: finishCapture, OnCancel: cancelCapture,
    })
    c.Key("toolbar-send")
    button.SendButton(c, button.SendButtonOptions{
        Status: button.SendIdle, Size: button.%s, Shape: button.SendRound,
        OnSend: sendMessage,
    })
})`, sizeName, appearance, d.Disabled, d.Reduced, sendSize)
		}
		expansion := ""
		if d.Sliding {
			expansion = "\n    Expansion: recorder." + direction + ", SlideBounds: area.Bounds(),"
		}
		code := fmt.Sprintf(`// Retain phase, elapsed and samples in the host model per object/window.
// Capture callbacks update that model; finishCapture may show Processing.
// Supply microphone amplitudes or a simulated signal from the host.
c.Key("voice-recorder")
recorder.Recorder(c, recorder.Options{
    Phase: phase, Elapsed: elapsed, Samples: samples,%s
    Appearance: recorder.%s, Disabled: %t, ReduceMotion: %t,
    OnStart: startCapture, OnConfirm: finishCapture, OnCancel: cancelCapture,
})`, expansion, appearance, d.Disabled, d.Reduced)
		if !d.Sliding {
			return code
		}
		_, alignment := recorderAlignment(d.Placement)
		recording := `c.Key("recording-area")
area := ui.Row(c).Grow(1).MinWidth(120).Height(40).
    Justify(ui.` + alignment + `).AlignItems(ui.Center)
area.Children(func() {
` + "    " + strings.ReplaceAll(code, "\n", "\n    ") + "\n})"
		tools := `c.Key("toolbar-tools")
ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
    c.Key("toolbar-add")
    button.IconButton(c, "Add tool (example)", icons.Plus(), button.Style{
        Variant: button.Quiet,
    }).Size(32,32).Radius(16)
    if toolbar.Bounds().W >= 400 {
        c.Key("toolbar-model")
        button.Button(c, "Model ▾", button.Options{Style: button.Style{Variant:button.Quiet}})
    }
})`
		body := tools + "\n" + recording
		if d.Placement == "left" {
			body = recording + "\n" + tools
		}
		return `// Keep utility controls and Send outside the recording area's bounds.
t := c.Theme()
toolbar := ui.Row(c).FillWidth().MinWidth(0).Height(48).Padding(4,0).Gap(8).
    AlignItems(ui.Center).Radius(12).Background(t.Surface)
toolbar.Children(func() {
` + "    " + strings.ReplaceAll(body, "\n", "\n    ") + `
    c.Key("toolbar-send")
    button.IconButton(c, "Send button (example)", icons.ArrowUp(), button.Style{
        Variant: button.Neutral,
    }).Size(40,40)
})`
	})
}

func (s *State) recorderSections(index int) []documentSection {
	examples := &s.Recorders.Forms
	if s.Browser.ModuleStageOnly {
		examples = &s.Recorders.Modules
	}
	d := recorderExample(examples, index)
	s.bindRecorderInput(d)
	contractKey := "Contract"
	if index == 2 {
		contractKey = "InPlaceContract"
	}
	return []documentSection{
		{ID: "usage", Title: recorderFormCopy(s.locale, index, "Title"), Body: func(c *ui.Context, _ float32) {
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = d.source()
				ui.Text(c, recorderFormCopy(c.Locale(), index, "Description")).FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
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
								ui.Text(c, recorderCopy(c.Locale(), setting.key)).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
								segmented.Segmented(c, setting.value, setting.choices, segmented.Options{Label: recorderCopy(c.Locale(), setting.key), Size: button.Small, OnChange: func(string) { c.After(0) }})
							})
						}
					} else if index == 2 {
						for _, setting := range []struct {
							key     string
							value   *string
							choices []segmented.SegmentOption
						}{
							{"Appearance", &d.AppearanceKey, []segmented.SegmentOption{
								{ID: "quiet", Label: recorderCopy(c.Locale(), "AppearanceQuiet")},
								{ID: "outline", Label: recorderCopy(c.Locale(), "AppearanceOutline")},
								{ID: "soft", Label: recorderCopy(c.Locale(), "AppearanceSoft")},
							}},
							{"Size", &d.SizeKey, []segmented.SegmentOption{
								{ID: "small", Label: recorderCopy(c.Locale(), "SizeSmall")},
								{ID: "medium", Label: recorderCopy(c.Locale(), "SizeMedium")},
								{ID: "default", Label: recorderCopy(c.Locale(), "SizeDefault")},
							}},
						} {
							c.Key(setting.key)
							ui.Column(c).FillWidth().Gap(6).Children(func() {
								ui.Text(c, recorderCopy(c.Locale(), setting.key)).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
								segmented.Segmented(c, setting.value, setting.choices, segmented.Options{Label: recorderCopy(c.Locale(), setting.key), Size: button.Small, OnChange: func(string) { c.After(0) }})
							})
						}
					}
					ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
						if d.input != nil {
							checkbox.Checkbox(c, &d.Microphone, checkbox.Options{Label: recorderCopy(c.Locale(), "Microphone")}).OnChange(func() {
								d.stopMicrophone()
								d.Phase, d.Last = recorder.Idle, ""
							})
						}
						if !d.InPlace {
							checkbox.Checkbox(c, &d.Soft, checkbox.Options{Label: recorderCopy(c.Locale(), "Soft")})
							checkbox.Checkbox(c, &d.Muted, checkbox.Options{Label: recorderCopy(c.Locale(), "Muted"), Disabled: d.Microphone})
						}
						checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: recorderCopy(c.Locale(), "Reduced")})
						checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: recorderCopy(c.Locale(), "Disabled")}).OnChange(func() {
							if d.Disabled {
								d.stopMicrophone()
							}
						})
					})
				},
				Feedback: func() {
					var statusText string
					if d.InPlace && d.Phase == recorder.Recording && !d.Microphone {
						seconds := int64(max(0, d.Elapsed) / time.Second)
						reading := fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
						statusText = galleryText(c.Locale(), "recorderInPlaceListening", map[string]any{"elapsed": reading})
					} else {
						key := d.Last
						if key == "" {
							key = "Ready"
							if d.Microphone {
								key = "MicReady"
							}
						}
						statusText = recorderCopy(c.Locale(), key)
					}
					ui.Text(c, statusText).Role(ui.RoleStatus).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
					if d.input != nil && d.input.pending {
						button.Button(c, recorderCopy(c.Locale(), "MicCancelWait"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).OnClick(d.stopMicrophone)
					} else if d.InPlace && d.Phase != recorder.Idle {
						c.Key("inplace-demo-cancel")
						button.Button(c, recorderCopy(c.Locale(), "InPlaceCancel"), button.Options{
							Style: button.Style{Variant: button.Quiet, Size: button.Small, Disabled: d.Disabled},
						}).OnClick(func() {
							if d.Microphone {
								d.stopMicrophone()
							} else {
								d.Phase, d.Last = recorder.Idle, "Canceled"
							}
						})
					}
				},
			})
		}},
		{ID: "contract", Title: recorderCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, recorderCopy(c.Locale(), contractKey)).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func recorderCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: recorderPages[index], ID: recorderIDs[index], Name: recorderFormCopy("zh-Hans", index, "Title"), ShortName: recorderFormCopy("zh-Hans", index, "Title"), Purpose: recorderFormCopy("zh-Hans", index, "Description"),
		NavigationGroup: "基础控件", NavigationModule: "录音", Category: "基础与动作", Topic: "recorder", sourceFile: "recorder.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.recorderSections(index) },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.recorderSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
