package theme

import "github.com/egoist/mygo/ui"

// FontReading is the comfortable 16 DIP body for continuous reading surfaces.
// FontBody remains the compact UI and default reader body.
const FontReading float32 = 16

// Supplemental font size stops complete the interface and metric ramp alongside
// FontCaption (12), FontBody (14), FontReading (16), FontSection (18) and FontTitle (28).
const (
	// FontMicro is an 11 DIP technical floor reserved for monospace token codes,
	// keycaps and dense tabular metadata—never ordinary body prose.
	FontMicro float32 = 11
	// FontLabel is a 13 DIP dense interface label for compact rows and card summaries.
	FontLabel float32 = 13
	// FontSubheading is a 16 DIP card and subsection heading size.
	FontSubheading float32 = 16
	// FontHeading is a 20 DIP intermediate heading size for settings pages and prominent cards.
	FontHeading float32 = 20
	// FontDisplay is a 32 DIP display size for hero headings and primary KPI readouts.
	FontDisplay float32 = 32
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

// TextStyle pairs font size, line-height multiplier, weight and monospace flag
// into one reusable typographic role.
type TextStyle struct {
	Size       float32
	LineHeight float32
	Weight     int
	Mono       bool
}

// Apply configures el with this typographic role's size, line height, weight and
// monospace family when requested.
func (s TextStyle) Apply(el ui.Element) ui.Element {
	if s.Size > 0 {
		el.FontSize(s.Size)
	}
	if s.LineHeight > 0 {
		el.LineHeight(s.LineHeight)
	}
	if s.Weight > 0 {
		el.FontWeight(s.Weight)
	}
	if s.Mono {
		el.Font("monospace")
	}
	return el
}

// Named typographic roles forming the complete Mila UI type ramp. Treat these
// package-level presets as read-only values; copy to a local TextStyle before
// modifying fields for a window-specific override.
var (
	// TypeDisplay styles prominent numeric metrics and top-level hero headings (32 / 1.2 / 600).
	TypeDisplay = TextStyle{Size: FontDisplay, LineHeight: LineHeightDisplay, Weight: 600}
	// TypeTitle styles primary page headings (28 / 1.3 / 600).
	TypeTitle = TextStyle{Size: FontTitle, LineHeight: LineHeightHeading, Weight: 600}
	// TypeHeading styles intermediate page/settings headings bridging Title and Section (20 / 1.3 / 600).
	TypeHeading = TextStyle{Size: FontHeading, LineHeight: LineHeightHeading, Weight: 600}
	// TypeSection styles major section headings inside a page or workbench (18 / 1.3 / 600).
	TypeSection = TextStyle{Size: FontSection, LineHeight: LineHeightHeading, Weight: 600}
	// TypeSubheading styles card titles and subsection headers (16 / 1.4 / 600).
	TypeSubheading = TextStyle{Size: FontSubheading, LineHeight: LineHeightCompact, Weight: 600}
	// TypeReading styles continuous long-form prose (16 / 1.7 / 400).
	TypeReading = TextStyle{Size: FontReading, LineHeight: LineHeightReading, Weight: 400}
	// TypeBody styles standard interface copy and explanations (14 / 1.6 / 400).
	TypeBody = TextStyle{Size: FontBody, LineHeight: LineHeightBody, Weight: 400}
	// TypeLabel styles compact control labels, dense rows and summaries (13 / 1.5 / 500).
	TypeLabel = TextStyle{Size: FontLabel, LineHeight: LineHeightCaption, Weight: 500}
	// TypeCaption styles metadata, timestamps and helper descriptions (12 / 1.5 / 400).
	TypeCaption = TextStyle{Size: FontCaption, LineHeight: LineHeightCaption, Weight: 400}
	// TypeCode styles inline technical identifiers and code readouts (12 / 1.4 / 400 / mono).
	TypeCode = TextStyle{Size: FontCaption, LineHeight: LineHeightCompact, Weight: 400, Mono: true}
	// TypeMono styles compact token names, hex values and keyboard legends (11 / 1.4 / 400 / mono).
	TypeMono = TextStyle{Size: FontMicro, LineHeight: LineHeightCompact, Weight: 400, Mono: true}
)
