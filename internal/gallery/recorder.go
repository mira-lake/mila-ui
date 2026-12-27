package gallery

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sendbutton"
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
	Phase                        *ui.Signal[uint8]
	Started, DoneAt              time.Time
	Elapsed                      *ui.Signal[time.Duration]
	Samples                      *ui.Signal[*[56]float32]
	Soft, Disabled, Reduced      *ui.Signal[bool]
	Muted, Microphone            *ui.Signal[bool]
	input                        *recorderInput
	Sliding, InPlace             bool
	Placement, Direction         *ui.Signal[string]
	AppearanceKey, SizeKey, Last *ui.Signal[string]
}

type recorderFamily struct {
	Forms, Modules, Previews [3]recorderDemo
	open                     microphoneOpener
}

func recorderExample(examples *[3]recorderDemo, index int) *recorderDemo {
	d := &examples[index]
	d.Sliding, d.InPlace = index == 1, index == 2
	d.seed()
	return d
}

func (d *recorderDemo) seed() {
	if d.Phase != nil {
		return
	}
	d.Phase = ui.NewSignal(uint8(recorder.Idle))
	d.Elapsed = ui.NewSignal(time.Duration(0))
	d.Samples = ui.NewSignalFunc(&[56]float32{}, func(a, b *[56]float32) bool { return *a == *b })
	d.Soft, d.Disabled, d.Reduced = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	d.Muted, d.Microphone = ui.NewSignal(false), ui.NewSignal(false)
	d.Placement, d.Direction = ui.NewSignal("right"), ui.NewSignal("auto")
	d.AppearanceKey, d.SizeKey = ui.NewSignal("quiet"), ui.NewSignal("small")
	d.Last = ui.NewSignal("")
}

func (d *recorderDemo) phase() recorder.Phase {
	if d.Phase == nil {
		return recorder.Idle
	}
	return recorder.Phase(d.Phase.Get())
}

func recorderCopy(language, key string) string { return galleryText(language, "recorder"+key) }

func (d *recorderDemo) pending() bool { return d.input != nil && d.input.pending.Get() }

func (d *recorderDemo) cancel() {
	if d.Microphone.Peek() {
		d.stopMicrophone()
	} else {
		d.Last.Set("Canceled")
		d.Phase.Set(uint8(recorder.Idle))
	}
}

func (d *recorderDemo) mountRecorder(slideBounds func() ui.Rect) {
	type recCfg struct {
		appearance recorder.Appearance
		size       recorder.Size
		expansion  recorder.Expansion
	}
	ui.DynamicOn(func() recCfg {
		return recCfg{appearance: d.appearance(), size: d.size(), expansion: d.expansion()}
	}, func(cfg recCfg) {
		recorder.Recorder(recorder.Options{
			Appearance:  cfg.appearance,
			Size:        cfg.size,
			Expansion:   cfg.expansion,
			Phase:       d.phase,
			Elapsed:     d.Elapsed.Get,
			SlideBounds: slideBounds,
			Samples: func() []float32 {
				if d.InPlace && !d.Microphone.Get() {
					return nil
				}
				samples := *d.Samples.Get()
				return samples[:]
			},
			OnStart: func() {
				if d.Microphone.Peek() && d.input != nil {
					d.startMicrophone()
					return
				}
				d.Started = ui.Current().Now()
				d.Elapsed.Set(0)
				d.Samples.Set(&[56]float32{})
				d.Last.Set("Listening")
				d.Phase.Set(uint8(recorder.Recording))
			},
			OnConfirm: func() {
				if d.Microphone.Peek() {
					d.stopMicrophone()
					return
				}
				now := ui.Current().Now()
				d.Elapsed.Set(max(0, now.Sub(d.Started)))
				d.DoneAt = now.Add(700 * time.Millisecond)
				d.Last.Set("Processing")
				d.Phase.Set(uint8(recorder.Processing))
			},
			OnCancel: d.cancel,
		}).Disabled(func() bool { return d.Disabled.Get() || d.pending() }).Key("voice-recorder")
	})
}

// The clock belongs to this mount. A new mount catches up to the original
// start time without scheduling work while the stage is offscreen.
func (d *recorderDemo) bindClock(stage ui.Element) {
	c := ui.Current()
	gate := overlay.TrackAvailability(stage, nil, nil)
	type clock struct {
		phase       recorder.Phase
		live, muted bool
	}
	readers.WatchInt(func() int {
		if !stageVisible(gate.Get()) {
			return 0
		}
		v := int(d.Phase.Get()) << 2
		if d.Microphone.Get() {
			v |= 2
		}
		if d.Muted.Get() {
			v |= 1
		}
		return v
	}, func(bits, _ int) {
		now := clock{phase: recorder.Phase(bits >> 2), live: bits&2 != 0, muted: bits&1 != 0}
		switch now.phase {
		case recorder.Processing:
			finish := func() {
				d.Last.Set("Done")
				d.Phase.Set(uint8(recorder.Idle))
			}
			if delay := d.DoneAt.Sub(c.Now()); delay > 0 {
				ui.OnCleanup(c.After(delay, finish))
			} else {
				finish()
			}
		case recorder.Recording:
			if d.Started.IsZero() {
				d.Started = c.Now()
			}
			period := recorderSamplePeriod
			if now.live || d.InPlace {
				period = time.Second
			}
			var cancel, tick func()
			tick = func() {
				elapsed := max(0, c.Now().Sub(d.Started))
				d.Elapsed.Set(elapsed)
				if !now.live && !d.InPlace {
					var samples [56]float32
					if !now.muted {
						for i := range samples {
							at := int64(elapsed/period) - int64(len(samples)-1-i)
							if at >= 0 {
								samples[i] = recorderDemoLevel(float64(at) * period.Seconds())
							}
						}
					}
					d.Samples.Set(new(samples))
				}
				cancel = c.After(period-elapsed%period, tick)
			}
			tick()
			ui.OnCleanup(func() { cancel() })
		}
	})
	if d.input != nil {
		ui.Watch(c.WindowHidden().Get, func(hide, _ bool) {
			if hide {
				d.stopMicrophone()
			}
		})
		ui.OnCleanup(d.stopMicrophone)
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

func renderRecorder(d *recorderDemo) {
	d.seed()
	galleryWithReduced(d.Reduced.Get, func() {
		stage := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Height(96), style.Align(style.Center), style.Justify(style.Center))
		d.bindClock(stage)
		space := stage.Size()
		tools := func() {
			size, side := button.Medium, float32(32)
			if d.InPlace {
				size, side = button.Small, 28
			}
			ui.Row().Key("toolbar-tools").Style(style.Gap(4), style.Align(style.Center), style.Shrink(0)).Children(func() {
				button.IconButton(liveText(recorderCopy, "ToolbarAdd"), icons.Plus(), button.Style{Variant: button.Quiet, Size: size}).Key("toolbar-add").Style(style.Size(side), style.Radius(side/2))
				ui.Show(func() bool { return space.Get().Width >= 400 }, func() {
					button.Button(liveText(recorderCopy, "ToolbarModel"), button.Options{Style: button.Style{Variant: button.Quiet, Size: size}}).Key("toolbar-model")
				})
			})
		}
		stage.Children(func() {
			if d.InPlace {
				d.renderInPlace(tools)
				return
			}
			if !d.Sliding {
				d.mountRecorder(nil)
				return
			}
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Height(48), style.Padding(4, 0), style.Gap(8), style.Align(style.Center), style.Radius(12), style.Background(style.Palette.Surface)).Children(func() {
				left := textEquals(d.Placement, "left")
				ui.Show(func() bool { return !left() }, tools)
				area := ui.Row().Key("recording-area").Style(style.Grow(1), style.MinWidth(120), style.Height(40), style.Align(style.Center), style.Justify(func() style.Alignment {
					return recorderAlignment(d.Placement.Get())
				}))
				size := area.Size()
				area.Children(func() {
					d.mountRecorder(func() ui.Rect {
						size.Get()
						d.Placement.Get()
						return area.Bounds()
					})
				})
				ui.Show(left, tools)
				button.IconButton(liveText(recorderCopy, "ToolbarSend"), icons.ArrowUp(), button.Style{Variant: button.Neutral}).Key("toolbar-send").Style(style.Size(40))
			})
		})
	}, style.Width(style.Fill), style.MinWidth(0))
}

func (d *recorderDemo) renderInPlace(tools func()) {
	size := d.size
	ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Height(func() float32 {
		switch size() {
		case recorder.SizeMedium:
			return 48
		case recorder.SizeDefault:
			return 52
		default:
			return 44
		}
	}), style.Padding(0, 10), style.Gap(6), style.Align(style.Center), style.Radius(12), theme.Style(func(t *theme.Tokens) style.Attr {
		return style.Of(style.Background(t.Surface.Raised), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(t.Border.Control))
	})).Children(func() {
		tools()
		ui.Spacer().Style(style.MinWidth(0))
		d.mountRecorder(nil)
		mount.KeyedInt(func() int { return int(size()) }, func(rawSize int) {
			size := recorder.Size(rawSize)
			sendSize := button.Small
			if size != recorder.SizeSmall {
				sendSize = button.Medium
			}
			send := sendbutton.Button(sendbutton.Options{Status: func() sendbutton.Status { return sendbutton.Idle }, Size: sendSize, Shape: sendbutton.Round,
				Labels: sendbutton.Labels{Send: liveText(recorderCopy, "ToolbarSend")}, OnSend: func() {},
			}).Key("toolbar-send")
			if size == recorder.SizeDefault {
				send.Style(style.Size(40), style.Radius(20))
			}
		})
	})
}

func (d *recorderDemo) appearance() recorder.Appearance {
	if d.InPlace {
		switch d.AppearanceKey.Get() {
		case "outline":
			return recorder.Outline
		case "soft":
			return recorder.Soft
		default:
			return recorder.Quiet
		}
	}
	if d.Soft.Get() {
		return recorder.Soft
	}
	return recorder.Outline
}

func (d *recorderDemo) size() recorder.Size {
	if !d.InPlace {
		return recorder.SizeDefault
	}
	switch d.SizeKey.Get() {
	case "medium":
		return recorder.SizeMedium
	case "default":
		return recorder.SizeDefault
	default:
		return recorder.SizeSmall
	}
}

func (d *recorderDemo) expansion() recorder.Expansion {
	if d.InPlace {
		return recorder.InPlace
	}
	if !d.Sliding {
		return recorder.Centered
	}
	switch d.Direction.Get() {
	case "left":
		return recorder.SlideLeft
	case "right":
		return recorder.SlideRight
	default:
		return recorder.SlideAuto
	}
}

func recorderAlignment(placement string) style.Alignment {
	switch placement {
	case "left":
		return style.Start
	case "center":
		return style.Center
	default:
		return style.End
	}
}

func (d *recorderDemo) renderStatus() {
	c := ui.Current()
	statusText := func() string {
		if d.InPlace && recorder.Phase(d.Phase.Get()) == recorder.Recording && !d.Microphone.Get() {
			seconds := int64(max(0, d.Elapsed.Get()) / time.Second)
			reading := fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
			return galleryText(c.Locale(), "recorderInPlaceListening", map[string]any{"elapsed": reading})
		}
		key := d.Last.Get()
		if key == "" {
			key = "Ready"
			if d.Microphone.Get() {
				key = "MicReady"
			}
		}
		return recorderCopy(c.Locale(), key)
	}
	ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(theme.ControlHeightSmall), style.Wrap(true), style.Align(style.Center), style.Justify(style.Center), style.Gap(theme.SpaceControl)).Children(func() {
		ui.Text(statusText).Role(ui.RoleStatus).Style(mediaCaption())
		if d.input != nil {
			ui.Show(d.input.pending, func() {
				button.Button(liveText(recorderCopy, "MicCancelWait"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).OnClick(d.stopMicrophone)
			})
		}
		if d.InPlace {
			ui.Show(func() bool { return recorder.Phase(d.Phase.Get()) != recorder.Idle && !d.pending() }, func() {
				button.Button(liveText(recorderCopy, "InPlaceCancel"), button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
				}).Disabled(d.Disabled.Get).Key("inplace-demo-cancel").OnClick(d.cancel)
			})
		}
	})
}

func (s *State) recorderSections(index int) documentDetail {
	examples := &s.Recorders.Forms
	if s.Browser.ModuleStageOnly {
		examples = &s.Recorders.Modules
	}
	d := recorderExample(examples, index)
	s.bindRecorderInput(d)

	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: recorderFormCopy(s.locale, index, "Try"),
			Preview: func(_ float32) {
				renderRecorder(d)
				if !s.Browser.ModuleStageOnly {
					d.renderStatus()
				}
			},
			Settings: func() {
				c := ui.Current()
				if index == 1 {
					mediaChoice("Placement", liveText(recorderCopy, "Placement"), d.Placement, func() []segmented.SegmentOption {
						locale := c.Locale()
						return []segmented.SegmentOption{
							{ID: "left", Label: recorderCopy(locale, "PlaceLeft")},
							{ID: "center", Label: recorderCopy(locale, "PlaceCenter")},
							{ID: "right", Label: recorderCopy(locale, "PlaceRight")},
						}
					})
					mediaChoice("Direction", liveText(recorderCopy, "Direction"), d.Direction, func() []segmented.SegmentOption {
						locale := c.Locale()
						return []segmented.SegmentOption{
							{ID: "auto", Label: recorderCopy(locale, "Auto")},
							{ID: "left", Label: recorderCopy(locale, "ToLeft")},
							{ID: "right", Label: recorderCopy(locale, "ToRight")},
						}
					})
				} else if index == 2 {
					mediaChoice("Appearance", liveText(recorderCopy, "Appearance"), d.AppearanceKey, func() []segmented.SegmentOption {
						locale := c.Locale()
						return []segmented.SegmentOption{
							{ID: "quiet", Label: recorderCopy(locale, "AppearanceQuiet")},
							{ID: "outline", Label: recorderCopy(locale, "AppearanceOutline")},
							{ID: "soft", Label: recorderCopy(locale, "AppearanceSoft")},
						}
					})
					mediaChoice("Size", liveText(recorderCopy, "Size"), d.SizeKey, func() []segmented.SegmentOption {
						locale := c.Locale()
						return []segmented.SegmentOption{
							{ID: "small", Label: recorderCopy(locale, "SizeSmall")},
							{ID: "medium", Label: recorderCopy(locale, "SizeMedium")},
							{ID: "default", Label: recorderCopy(locale, "SizeDefault")},
						}
					})
				}
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					if d.input != nil {
						checkbox.Checkbox(d.Microphone, checkbox.Options{Label: liveText(recorderCopy, "Microphone")}).OnChange(func() {
							d.stopMicrophone()
							d.Phase.Set(uint8(recorder.Idle))
							d.Last.Set("")
						})
					}
					if !d.InPlace {
						checkbox.Checkbox(d.Soft, checkbox.Options{Label: liveText(recorderCopy, "Soft")})
						checkbox.Checkbox(d.Muted, checkbox.Options{Label: liveText(recorderCopy, "Muted")}).Disabled(d.Microphone.Get)
					}
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: liveText(recorderCopy, "Reduced")})
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: liveText(recorderCopy, "Disabled")}).OnChange(func() {
						if d.Disabled.Peek() {
							d.stopMicrophone()
						}
					})
				})
			},
		}},
		Code: compiledExample(fmt.Sprintf("Recorder-%02d", index+1)),
	}
}

func recorderCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: recorderPages[index], ID: recorderIDs[index], Name: recorderFormCopy("zh-Hans", index, "Title"), ShortName: recorderFormCopy("zh-Hans", index, "Title"), Purpose: recorderFormCopy("zh-Hans", index, "Description"),
		NavigationGroup: "基础控件", NavigationModule: "录音", Category: "基础与动作", Topic: "recorder", Guide: "recorder", sourceFile: "recorder.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.recorderSections(index) },
	}
}
