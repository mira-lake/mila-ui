package timer

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
type Size uint8

const (
	// Medium uses a 36-DIP capsule and 16-DIP figures.
	Medium Size = iota
	// Small uses a 28-DIP capsule and 14-DIP figures.
	Small
	// Large uses a 44-DIP capsule and 20-DIP figures.
	Large
)

// TimerOptions describes one observed duration. Label names its purpose for
// accessibility; Caption optionally shows a caller-localized inline label.
// Countdown rounds a positive Clock/Hours reading up to the next second so it
// does not show zero prematurely. Decimal retains hundredth-second precision.
// Status is never inferred from Duration. Unknown and invalid statuses show a
// dash. Disabled dims the reading; it does not pause an application clock.
type TimerOptions struct {
	Duration  time.Duration
	Format    Format
	Status    Status
	Variant   Variant
	Size      Size
	Label     string
	Caption   string
	Countdown bool
	HideIcon  bool
	Disabled  bool
}

func metrics(size Size) (height, font, icon float32) {
	switch size {
	case Small:
		return 28, 14, 14
	case Large:
		return 44, 20, 18
	default:
		return 36, 16, 16
	}
}

func presentation(c *ui.Context, status Status) (string, *ui.SVG, ui.Color) {
	t := c.Theme()
	switch status {
	case Idle:
		return "timerIdle", icons.Timer(), t.TextMuted
	case Running:
		return "timerRunning", icons.Timer(), t.Focus
	case Paused:
		return "timerPaused", icons.Pause(), t.TextMuted
	case Ending:
		return "timerEnding", icons.Timer(), t.Warning
	case Finished:
		return "timerFinished", icons.Check(), t.Success
	case Overdue:
		return "timerOverdue", icons.TimerOff(), t.Danger
	default:
		return "timerUnknown", icons.CircleHelp(), t.TextMuted
	}
}

func reading(o TimerOptions) string {
	if o.Status >= Unknown {
		return "—"
	}
	value := max(0, o.Duration)
	var text string
	if o.Countdown && o.Format != Decimal && value%time.Second != 0 {
		text = formatParts(int64(value/time.Second)+1, 0, o.Format)
	} else {
		text = FormatDuration(value, o.Format)
	}
	if o.Status == Overdue {
		text = "+" + text
	}
	return text
}

type widthKey struct {
	pattern, font string
	size          float32
}
type widthCache struct {
	key   widthKey
	width float32
}

// Timer renders a noninteractive tabular duration with native timer semantics.
// Changes are available on inspection rather than announced as a live status.
// No clock, goroutine or animation is created. Keep a stable Context key for
// each instance and retain no returned element beyond the current build.
func Timer(c *ui.Context, o TimerOptions) ui.Element {
	t := c.Theme()
	height, font, iconSize := metrics(o.Size)
	stateKey, glyph, ink := presentation(c, o.Status)
	text := reading(o)
	label := o.Label
	if label == "" {
		label = i18n.Text(c, "timerLabel", nil)
	}
	stateText := i18n.Text(c, stateKey, nil)
	bg := t.Surface
	if o.Status == Running || o.Status == Ending || o.Status == Finished || o.Status == Overdue {
		bg = ink.Alpha(.10)
	}
	foreground := t.Text
	if o.Status == Ending || o.Status == Finished || o.Status == Overdue {
		foreground = ink
	}
	if o.Disabled {
		foreground = theme.ScaleAlpha(foreground, .45)
		ink = theme.ScaleAlpha(ink, .45)
	}
	row := ui.Row(c).Height(height).Shrink(0).Gap(theme.SpaceInline).AlignItems(ui.Center).
		Padding(0, 12).Radius(height / 2).Role(ui.RoleTimer).Label(label).Value(text).Description(stateText).Disabled(o.Disabled)
	switch o.Variant {
	case Outline:
		row.Border(1, t.Border)
	case Plain:
		row.Padding(0)
	default:
		row.Background(bg).Border(1, ink.Alpha(.12))
	}
	// Cache a digit-shaped reservation: ordinary ticks do not measure or resize
	// the capsule, while a wider hour field can grow without clipping.
	pattern := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return '8'
		}
		return r
	}, text)
	key := widthKey{pattern, t.Font, font}
	cache := ui.Local(row, "reading-width", func() widthCache { return widthCache{} })
	if cache.key != key {
		cache.key = key
		cache.width, _ = c.MeasureText(0, ui.Span{Text: pattern, Font: t.Font, Size: font, Weight: 600, Features: "tnum"})
	}
	row.Children(func() {
		if !o.HideIcon {
			ui.Icon(c, glyph).Size(iconSize, iconSize).TextColor(ink).Shrink(0).AccessHidden(true)
		}
		if o.Caption != "" {
			ui.Text(c, o.Caption).FontSize(theme.FontCaption).TextColor(ink).SingleLine().AccessHidden(true)
		}
		ui.Text(c, text).Font(t.Font).FontSize(font).FontWeight(600).FontFeatures("tnum").LineHeight(1).
			MinWidth(cache.width).TextColor(foreground).SingleLine().Shrink(0).AccessHidden(true)
	})
	return row
}
