package timer

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Status is an explicit fact supplied by the application, independent of time.
type Status uint8

const (
	// Idle is ready to start.
	Idle Status = iota
	// Running marks an active clock.
	Running
	// Paused marks a clock stopped temporarily.
	Paused
	// Ending marks a running countdown requiring attention.
	Ending
	// Finished marks a completed clock, including an explicitly completed zero.
	Finished
	// Overdue marks positive time past a deadline, prefixed with a plus sign.
	Overdue
	// Unknown marks an unavailable reading, displayed as a dash.
	Unknown
)

// Variant selects readout emphasis without changing timer semantics.
type Variant uint8

const (
	// Soft uses a quiet filled capsule.
	Soft Variant = iota
	// Outline uses a transparent capsule with a fine border.
	Outline
	// Plain omits the capsule for inline use.
	Plain
)

// Size selects a readout height and its typography.
type Size = theme.ControlSize

const (
	// Medium uses a 36-DIP capsule and 16-DIP figures.
	Medium Size = theme.ControlMedium
	// Small uses a 28-DIP capsule and 14-DIP figures.
	Small Size = theme.ControlSmall
	// Large uses a 44-DIP capsule and 20-DIP figures.
	Large Size = theme.ControlLarge
)

// Options describes one observed duration. Label names its purpose for
// accessibility; Caption optionally shows a caller-localized inline label.
// Countdown uses FormatCountdown so Clock, Hours, and Compact round positive
// remaining time up to their display unit, while Decimal keeps FormatDuration's
// hundredth-second truncation (readings below 10ms display 00.00).
// Status is never inferred from Duration; nil defaults to Idle. Unknown and
// invalid statuses show a dash. Disable the readout by chaining .Disabled(...)
// on the returned element or an ancestor container; disabling dims the reading
// without pausing an application clock.
type Options struct {
	// Format selects the duration display precision. The default is Clock.
	Format Format
	// Variant selects the capsule presentation (Soft, Outline, or Plain).
	Variant Variant
	// Size selects the readout height and typography scale (Medium, Small, or Large).
	Size Size
	// Countdown rounds remaining time as described by FormatCountdown.
	Countdown bool
	// HideIcon omits the leading status icon when true.
	HideIcon bool
	// Label names the timer for accessibility; empty falls back to a localized default.
	Label prop.Text
	// Caption optionally displays a caller-localized inline label before the numeric figures.
	Caption prop.Text
	// Status returns the caller-owned timer state; nil defaults to Idle.
	Status func() Status
}

func metrics(size Size, typography theme.TypographyTokens) (height, font, icon float32) {
	switch size {
	case Small:
		return theme.ControlHeightSmall, typography.Body, theme.IconSmall
	case Large:
		return theme.ControlHeightLarge, typography.Heading, 18
	default:
		return theme.ControlHeightMedium, typography.Subheading, theme.IconDefault
	}
}

func statusMeta(st Status) (string, *ui.SVG) {
	switch st {
	case Idle:
		return "timerIdle", icons.Timer()
	case Running:
		return "timerRunning", icons.Timer()
	case Paused:
		return "timerPaused", icons.Pause()
	case Ending:
		return "timerEnding", icons.Timer()
	case Finished:
		return "timerFinished", icons.Check()
	case Overdue:
		return "timerOverdue", icons.TimerOff()
	default:
		return "timerUnknown", icons.CircleHelp()
	}
}

func statusTone(tok *theme.Tokens, st Status) theme.Tone {
	switch st {
	case Running:
		return tok.Status.Info
	case Ending:
		return tok.Status.Warning
	case Finished:
		return tok.Status.Success
	case Overdue:
		return tok.Status.Danger
	default:
		return tok.Status.Neutral
	}
}

func statusReader(fn func() Status) func() Status {
	if fn != nil {
		return fn
	}
	return func() Status { return Idle }
}

func durationReader(fn func() time.Duration) func() time.Duration {
	if fn != nil {
		return fn
	}
	return func() time.Duration { return 0 }
}

func readingFor(duration time.Duration, format Format, status Status, countdown bool) string {
	if status >= Unknown {
		return "—"
	}
	render := FormatDuration
	if countdown {
		render = FormatCountdown
	}
	text := render(duration, format)
	if status == Overdue {
		text = "+" + text
	}
	return text
}

func digitPattern(text string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return '8'
		}
		return r
	}, text)
}

// Timer renders a noninteractive tabular duration with native timer semantics.
// A nil duration reader yields zero. Changes are available on inspection rather
// than announced as a live status. No clock, goroutine or animation is created.
func Timer(duration func() time.Duration, o Options) ui.Element {
	c := ui.Current()
	readDuration := durationReader(duration)
	readStatus := statusReader(o.Status)

	textMemo := ui.NewMemo(func() string {
		return readingFor(readDuration(), o.Format, readStatus(), o.Countdown)
	})
	patternMemo := ui.NewMemo(func() string {
		return digitPattern(textMemo.Get())
	})

	row := ui.Row().
		Role(ui.RoleTimer).
		DimDisabled(false)

	tokens := paintutil.ObserveTheme(row)

	if o.Label != nil {
		row.Label(func() string {
			if l := o.Label(); l != "" {
				return l
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "timerLabel", nil)
		})
	} else {
		row.Label(i18n.Live(c, "timerLabel"))
	}

	row.Value(func() string {
		text := textMemo.Get()
		if o.Format == Decimal && text != "—" {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "timerDecimalValue", map[string]any{"value": text})
		}
		return text
	})
	row.Description(func() string {
		stateKey, _ := statusMeta(readStatus())
		return i18n.TextFor(i18n.ResolveLocaleIn(c), stateKey, nil)
	})

	row.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		height, _, _ := metrics(o.Size, tok.Typography)
		tone := statusTone(tok, readStatus())
		bg, border := tone.Surface, tone.Border
		outline := tok.Border.Base
		if tok.Traits.FlatRestingSurfaces {
			bg = tok.Surface.ActivePill
			border = tok.Border.Frame
		}

		base := s.Of(
			s.Direction(s.Horizontal),
			s.Height(height),
			s.NoShrink(true),
			s.Gap(theme.SpaceInline),
			s.Align(s.Center),
			s.Radius(height/2),
		)

		switch o.Variant {
		case Outline:
			return s.Of(
				base,
				s.Padding(0, 12),
				s.Background(s.Transparent),
				s.BorderWidth(1),
				s.BorderColor(outline),
				s.Disabled(
					s.Background(s.Transparent),
					s.BorderColor(tok.Disabled.Border),
				),
			)
		case Plain:
			return s.Of(
				base,
				s.Padding(0),
				s.Background(s.Transparent),
				s.BorderWidth(0),
				s.Disabled(
					s.Background(s.Transparent),
					s.BorderWidth(0),
				),
			)
		default:
			return s.Of(
				base,
				s.Padding(0, 12),
				s.Background(bg),
				s.BorderWidth(1),
				s.BorderColor(border),
				s.Disabled(
					s.Background(tok.Disabled.Surface),
					s.BorderColor(tok.Disabled.Border),
				),
			)
		}
	}))

	// Cache a digit-shaped reservation so ordinary ticks do not measure or resize
	// the capsule, while a wider hour field can grow without clipping.
	var measureCache textmeasure.Single
	minWidthMemo := ui.NewMemo(func() float32 {
		tok := tokens.Get()
		_, font, _ := metrics(o.Size, tok.Typography)
		return measureCache.MeasureIn(c, textmeasure.Key{
			Text:     patternMemo.Get(),
			Font:     tok.Typography.UIFont,
			Size:     font,
			Weight:   s.Semibold,
			Features: "tnum",
		})
	})

	row.Children(func() {
		if !o.HideIcon {
			var iconEl ui.Element
			if o.Status != nil {
				iconEl = ui.Icon(func() *ui.SVG {
					_, glyph := statusMeta(readStatus())
					return glyph
				})
			} else {
				_, glyph := statusMeta(Idle)
				iconEl = ui.Icon(glyph)
			}
			iconEl.Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				_, _, iconSize := metrics(o.Size, tok.Typography)
				tone := statusTone(tok, readStatus())
				return s.Of(
					s.Width(iconSize),
					s.Height(iconSize),
					s.TextColor(tone.Text),
					s.NoShrink(true),
					s.Disabled(s.TextColor(tok.Disabled.Icon)),
				)
			})).AccessHidden(true).DimDisabled(false)
		}

		if o.Caption != nil {
			captionStyle := s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				tone := statusTone(tok, readStatus())
				return s.Of(
					s.FontSize(tok.Typography.Caption),
					s.TextColor(tone.Text),
					s.SingleLine(true),
					s.Disabled(s.TextColor(tok.Disabled.Icon)),
				)
			})
			hasCaption := ui.NewMemo(func() bool { return o.Caption() != "" })
			ui.Show(hasCaption, func() {
				ui.Text(o.Caption).Style(captionStyle).AccessHidden(true).DimDisabled(false)
			})
		}

		figures := func() {
			ui.Text(textMemo.Get).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				_, font, _ := metrics(o.Size, tok.Typography)
				st := readStatus()
				tone := statusTone(tok, st)
				foreground := tok.Text.Primary
				if st == Ending || st == Finished || st == Overdue {
					foreground = tone.Text
				}
				return s.Of(
					s.Font(tok.Typography.UIFont),
					s.FontSize(font),
					s.FontWeight(s.Semibold),
					s.FontFeatures("tnum"),
					s.LineHeight(1),
					s.MinWidth(minWidthMemo.Get()),
					s.TextColor(foreground),
					s.SingleLine(true),
					s.NoShrink(true),
					s.Disabled(s.TextColor(tok.Disabled.Text)),
				)
			})).AccessHidden(true).DimDisabled(false)
		}

		if o.Format == Decimal {
			showUnit := ui.NewMemo(func() bool { return textMemo.Get() != "—" })
			ui.Row().Style(s.Align(s.Center), s.Gap(2), s.NoShrink(true)).Children(func() {
				figures()
				ui.Show(showUnit, func() {
					ui.Text("s").Style(s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						st := readStatus()
						tone := statusTone(tok, st)
						unitSize := tok.Typography.Caption
						if o.Size == Large {
							unitSize = tok.Typography.Body
						}
						unitColor := tok.Text.Secondary
						if st == Ending || st == Finished || st == Overdue {
							unitColor = tone.Text
						}
						return s.Of(
							s.Font(tok.Typography.UIFont),
							s.FontSize(unitSize),
							s.FontWeight(s.Medium),
							s.LineHeight(1),
							s.TextColor(unitColor),
							s.SingleLine(true),
							s.NoShrink(true),
							s.Disabled(s.TextColor(tok.Disabled.Text)),
						)
					})).AccessHidden(true).DimDisabled(false)
				})
			})
		} else {
			figures()
		}
	})

	return row
}
