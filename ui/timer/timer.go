package timer

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/icons"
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
// Countdown rounds a positive Clock/Hours reading up to the next second so it
// does not show zero prematurely. Decimal retains hundredth-second precision.
// Status is never inferred from Duration. Unknown and invalid statuses show a
// dash. Disabled dims the reading; it does not pause an application clock.
// Optional *Func fields override their static counterparts reactively when non-nil.
type Options struct {
	Duration      time.Duration
	DurationFunc  func() time.Duration
	Format        Format
	FormatFunc    func() Format
	Status        Status
	StatusFunc    func() Status
	Variant       Variant
	VariantFunc   func() Variant
	Size          Size
	SizeFunc      func() Size
	Label         string
	LabelFunc     func() string
	Caption       string
	CaptionFunc   func() string
	Countdown     bool
	CountdownFunc func() bool
	HideIcon      bool
	HideIconFunc  func() bool
	Disabled      bool
	DisabledFunc  func() bool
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

func presentation(tok theme.Tokens, status Status) (string, *ui.SVG, theme.Tone) {
	switch status {
	case Idle:
		return "timerIdle", icons.Timer(), tok.Status.Neutral
	case Running:
		return "timerRunning", icons.Timer(), tok.Status.Info
	case Paused:
		return "timerPaused", icons.Pause(), tok.Status.Neutral
	case Ending:
		return "timerEnding", icons.Timer(), tok.Status.Warning
	case Finished:
		return "timerFinished", icons.Check(), tok.Status.Success
	case Overdue:
		return "timerOverdue", icons.TimerOff(), tok.Status.Danger
	default:
		return "timerUnknown", icons.CircleHelp(), tok.Status.Neutral
	}
}

func readingFor(duration time.Duration, format Format, status Status, countdown bool) string {
	if status >= Unknown {
		return "—"
	}
	value := max(0, duration)
	var text string
	if countdown && format != Decimal && value%time.Second != 0 {
		text = formatParts(int64(value/time.Second)+1, 0, format)
	} else {
		text = FormatDuration(value, format)
	}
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
// Changes are available on inspection rather than announced as a live status.
// No clock, goroutine or animation is created.
func Timer(o Options) ui.Element {
	c := ui.Current()
	readDuration, _, _ := readers.Initial(o.Duration, o.DurationFunc)
	readFormat, _, _ := readers.Initial(o.Format, o.FormatFunc)
	readStatus, statusDyn, initStatus := readers.Initial(o.Status, o.StatusFunc)
	readVariant, _, _ := readers.Initial(o.Variant, o.VariantFunc)
	readSize, _, _ := readers.Initial(o.Size, o.SizeFunc)
	readLabel, labelDyn, initLabel := readers.InitialString(o.Label, o.LabelFunc)
	readCaption, captionDyn, initCaption := readers.InitialString(o.Caption, o.CaptionFunc)
	readCountdown, _, _ := readers.InitialBool(o.Countdown, o.CountdownFunc)
	readHideIcon, hideIconDyn, initHideIcon := readers.InitialBool(o.HideIcon, o.HideIconFunc)
	readDisabled, disabledDyn, initDisabled := readers.InitialBool(o.Disabled, o.DisabledFunc)

	textMemo := ui.NewMemo(func() string {
		return readingFor(readDuration(), readFormat(), readStatus(), readCountdown())
	})
	patternMemo := ui.NewMemo(func() string {
		return digitPattern(textMemo.Get())
	})

	row := ui.Row().
		Role(ui.RoleTimer).
		DimDisabled(false)

	if disabledDyn {
		row.Disabled(readDisabled)
	} else if initDisabled {
		row.Disabled(true)
	}

	probe := paintutil.NewHostProbe(false, nil, nil)
	probe.AttachLeaf(row)
	tokens := probe.Tokens()

	if labelDyn {
		row.Label(func() string {
			if l := readLabel(); l != "" {
				return l
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "timerLabel", nil)
		})
	} else if initLabel != "" {
		row.Label(initLabel)
	} else {
		row.Label(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "timerLabel", nil)
		})
	}

	row.Value(textMemo.Get)
	row.Description(func() string {
		tok := tokens.Get()
		stateKey, _, _ := presentation(*tok, readStatus())
		return i18n.TextFor(i18n.ResolveLocaleIn(c), stateKey, nil)
	})

	row.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		height, _, _ := metrics(readSize(), tok.Typography)
		status := readStatus()
		_, _, tone := presentation(*tok, status)
		bg, border := tone.Surface, tone.Border
		outline := tok.Border.Base
		if tok.Traits.FlatRestingSurfaces {
			bg = tok.Surface.Canvas.Mix(tok.Text.Primary, .10)
		}
		if tok.Traits.StrokeElevation {
			if tok.HighContrast {
				border = tok.Border.Subtle
			} else {
				border = tok.Border.Hairline
			}
		}

		base := s.Of(
			s.Direction(s.Horizontal),
			s.Height(height),
			s.NoShrink(true),
			s.Gap(theme.SpaceInline),
			s.Align(s.Center),
			s.Radius(height/2),
		)

		switch readVariant() {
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
		_, font, _ := metrics(readSize(), tok.Typography)
		return measureCache.MeasureIn(c, textmeasure.Key{
			Text:     patternMemo.Get(),
			Font:     tok.Typography.UIFont,
			Size:     font,
			Weight:   s.Semibold,
			Features: "tnum",
		})
	})

	row.Children(func() {
		buildIcon := func() {
			var iconEl ui.Element
			if statusDyn {
				iconEl = ui.Icon(func() *ui.SVG {
					tok := tokens.Get()
					_, glyph, _ := presentation(*tok, readStatus())
					return glyph
				})
			} else {
				_, glyph, _ := presentation(*tokens.Peek(), initStatus)
				iconEl = ui.Icon(glyph)
			}
			iconEl.Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				_, _, iconSize := metrics(readSize(), tok.Typography)
				_, _, tone := presentation(*tok, readStatus())
				return s.Of(
					s.Width(iconSize),
					s.Height(iconSize),
					s.TextColor(tone.Text),
					s.NoShrink(true),
					s.Disabled(s.TextColor(tok.Disabled.Icon)),
				)
			})).AccessHidden(true).DimDisabled(false)
		}
		if hideIconDyn {
			showIcon := ui.NewMemo(func() bool { return !readHideIcon() })
			ui.Show(showIcon, buildIcon)
		} else if !initHideIcon {
			buildIcon()
		}

		captionStyle := s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			_, _, tone := presentation(*tok, readStatus())
			return s.Of(
				s.FontSize(tok.Typography.Caption),
				s.TextColor(tone.Text),
				s.SingleLine(true),
				s.Disabled(s.TextColor(tok.Disabled.Icon)),
			)
		})
		if captionDyn {
			hasCaption := ui.NewMemo(func() bool { return readCaption() != "" })
			ui.Show(hasCaption, func() {
				ui.Text(readCaption).Style(captionStyle).AccessHidden(true).DimDisabled(false)
			})
		} else if initCaption != "" {
			ui.Text(initCaption).Style(captionStyle).AccessHidden(true).DimDisabled(false)
		}

		ui.Text(textMemo.Get).Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			_, font, _ := metrics(readSize(), tok.Typography)
			status := readStatus()
			_, _, tone := presentation(*tok, status)
			foreground := tok.Text.Primary
			if status == Ending || status == Finished || status == Overdue {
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
	})

	return row
}
