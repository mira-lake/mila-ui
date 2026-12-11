package theme

import (
	"math"
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

const (
	// LineHeightDisplay tightens leading on large display numerals and headings.
	LineHeightDisplay float32 = 1.2
	// LineHeightHeading gives wrapped UI headings room without loosening their group.
	LineHeightHeading float32 = 1.3
	// LineHeightCompact suits single-line dense labels and code token strips.
	LineHeightCompact float32 = 1.4
	// LineHeightBody is the line-height multiplier for explanatory UI prose.
	LineHeightBody float32 = 1.6
	// LineHeightReading is the line-height multiplier for continuous Markdown prose.
	LineHeightReading float32 = 1.7
	// LineHeightCaption is the line-height multiplier for wrapped supporting text.
	LineHeightCaption float32 = 1.5
)

// TextStyle specifies literal font size, line-height multiplier, weight and family.
type TextStyle struct {
	Size       float32
	LineHeight float32
	Weight     s.Weight
	Font       string
}

// DefaultMonoFont selects the platform monospace family.
const DefaultMonoFont = "monospace"
const (
	// BaseSizeMin is the smallest interface body size.
	BaseSizeMin float32 = 12
	// BaseSizeMax is the largest interface body size.
	BaseSizeMax float32 = 16
	// ReadingSizeMin is the smallest reading body size.
	ReadingSizeMin float32 = 12
	// ReadingSizeMax is the largest reading body size.
	ReadingSizeMax float32 = 24
)

// TypographyOptions configures interface, monospace and reading families and sizes.
type TypographyOptions struct {
	UIFont      string  `json:"ui_font,omitempty"`
	MonoFont    string  `json:"mono_font,omitempty"`
	ReadingFont string  `json:"reading_font,omitempty"`
	BaseSize    float32 `json:"base_size,omitempty"`
	ReadingSize float32 `json:"reading_size,omitempty"`
}

// TypographyTokens contains resolved font stacks and device-independent sizes.
type TypographyTokens struct {
	UIFont, MonoFont, ReadingFont                                                          string
	ReadingSize, Micro, Caption, Label, Body, Subheading, Section, Heading, Title, Display float32
}

// TextRole identifies an interface or reading text role.
type TextRole uint8

const (
	// TextBody selects the body role.
	TextBody TextRole = iota
	// TextDisplay selects the display role.
	TextDisplay
	// TextTitle selects the title role.
	TextTitle
	// TextHeading selects the heading role.
	TextHeading
	// TextSection selects the section role.
	TextSection
	// TextSubheading selects the subheading role.
	TextSubheading
	// TextReading selects the reading role.
	TextReading
	// TextLabel selects the label role.
	TextLabel
	// TextCaption selects the caption role.
	TextCaption
	// TextCode selects the code role.
	TextCode
	// TextMono selects the mono role.
	TextMono
)

func normalizeFontStack(raw string, mono bool) string {
	var items []string
	generic := false
	for item := range strings.SplitSeq(raw, ",") {
		name := strings.TrimSpace(strings.Map(func(r rune) rune {
			if unicode.IsControl(r) || r == ';' || r == '\'' || r == '"' {
				return -1
			}
			return r
		}, item))
		if name == "" {
			continue
		}
		switch strings.ToLower(name) {
		case "system-ui", "ui-sans-serif", "-apple-system", "blinkmacsystemfont", "sans-serif", "serif", "ui-serif":
			if mono {
				continue
			}
			generic = true
		case "monospace", "ui-monospace":
			if mono {
				continue
			}
			generic = true
		}
		items = append(items, name)
	}
	if mono {
		items = append(items, DefaultMonoFont)
	} else if len(items) > 0 && !generic {
		items = append(items, "system-ui")
	}
	return strings.Join(items, ", ")
}

func clampSize(v, d, lo, hi float32) float32 {
	if v <= 0 || !uimath.IsFinite(v) {
		return d
	}
	return max(lo, min(hi, v))
}

func (o TypographyOptions) normalized() TypographyOptions {
	o.UIFont = normalizeFontStack(o.UIFont, false)
	if o.MonoFont != "" {
		o.MonoFont = normalizeFontStack(o.MonoFont, true)
	}
	o.ReadingFont = normalizeFontStack(o.ReadingFont, false)

	return o
}

func (o TypographyOptions) tokens() TypographyTokens {
	base := clampSize(o.BaseSize, 14, BaseSizeMin, BaseSizeMax)
	delta := base - 14
	mono := o.MonoFont
	if mono == "" {
		mono = DefaultMonoFont
	}
	reading := o.ReadingFont
	if reading == "" {
		reading = o.UIFont
	}
	return TypographyTokens{
		UIFont: o.UIFont, MonoFont: mono, ReadingFont: reading,
		ReadingSize: clampSize(o.ReadingSize, base+2, ReadingSizeMin, ReadingSizeMax),
		Body:        base, Micro: 11 + delta*.5,
		Caption: float32(math.Round(float64(max(11, 12+delta*.75)*2))) / 2,
		Label:   13 + delta, Subheading: 16 + delta, Section: 18 + delta,
		Heading: 20 + delta, Title: 28 + delta, Display: 32 + delta,
	}
}

// Style resolves a semantic role into a literal style.
func (t TypographyTokens) Style(r TextRole) TextStyle {
	switch r {
	default:
		return TextStyle{Size: t.Body, LineHeight: LineHeightBody, Weight: s.Regular, Font: t.UIFont}
	case TextDisplay:
		return TextStyle{Size: t.Display, LineHeight: LineHeightDisplay, Weight: s.Semibold, Font: t.UIFont}
	case TextTitle:
		return TextStyle{Size: t.Title, LineHeight: LineHeightHeading, Weight: s.Semibold, Font: t.UIFont}
	case TextHeading:
		return TextStyle{Size: t.Heading, LineHeight: LineHeightHeading, Weight: s.Semibold, Font: t.UIFont}
	case TextSection:
		return TextStyle{Size: t.Section, LineHeight: LineHeightHeading, Weight: s.Semibold, Font: t.UIFont}
	case TextSubheading:
		return TextStyle{Size: t.Subheading, LineHeight: LineHeightCompact, Weight: s.Semibold, Font: t.UIFont}
	case TextReading:
		return TextStyle{Size: t.ReadingSize, LineHeight: LineHeightReading, Weight: s.Regular, Font: t.ReadingFont}
	case TextLabel:
		return TextStyle{Size: t.Label, LineHeight: LineHeightCaption, Weight: s.Medium, Font: t.UIFont}
	case TextCaption:
		return TextStyle{Size: t.Caption, LineHeight: LineHeightCaption, Weight: s.Regular, Font: t.UIFont}
	case TextCode:
		return TextStyle{Size: t.Caption, LineHeight: LineHeightCompact, Weight: s.Regular, Font: t.MonoFont}
	case TextMono:
		return TextStyle{Size: t.Micro, LineHeight: LineHeightCompact, Weight: s.Regular, Font: t.MonoFont}
	}
}

// Attr returns a style.Attr bundle setting the font size, line-height multiplier,
// weight, and font family specified by ts.
func (ts TextStyle) Attr() s.Attr {
	var attrs [4]s.Attr
	n := 0
	if ts.Size > 0 {
		attrs[n] = s.FontSize(ts.Size)
		n++
	}
	if ts.LineHeight > 0 {
		attrs[n] = s.LineHeight(ts.LineHeight)
		n++
	}
	if ts.Weight > 0 {
		attrs[n] = s.FontWeight(ts.Weight)
		n++
	}
	if ts.Font != "" {
		attrs[n] = s.Font(ts.Font)
		n++
	}
	return s.Of(attrs[:n]...)
}

// Attr returns the resolved style.Attr bundle for a semantic text role.
func (t TypographyTokens) Attr(r TextRole) s.Attr {
	return t.Style(r).Attr()
}
