package theme

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TokenGroup classifies a semantic token in the live introspection catalog.
type TokenGroup string

// Semantic token groups exposed by Catalog.
const (
	// GroupSurface groups neutral surface, overlay, scrim, and well fills.
	GroupSurface TokenGroup = "surface"
	// GroupBorder groups neutral hairline, frame, separator, and control borders.
	GroupBorder TokenGroup = "border"
	// GroupText groups foreground ink roles across resting and filled backdrops.
	GroupText TokenGroup = "text"
	// GroupDisabled groups unavailable control text, icon, surface, and border roles.
	GroupDisabled TokenGroup = "disabled"
	// GroupBrand groups editorial brand accent roles.
	GroupBrand TokenGroup = "brand"
	// GroupAction groups primary, secondary, ghost, inline, and destructive action roles.
	GroupAction TokenGroup = "action"
	// GroupStatus groups semantic status tones (neutral, info, success, warning, danger).
	GroupStatus TokenGroup = "status"
	// GroupAccent groups categorical non-status accent tones.
	GroupAccent TokenGroup = "accent"
	// GroupFocus groups keyboard focus ring and invalid focus ring roles.
	GroupFocus TokenGroup = "focus"
	// GroupSelection groups selected row, text highlight, and active track roles.
	GroupSelection TokenGroup = "selection"
	// GroupChart groups structural chart chrome and categorical data series roles.
	GroupChart TokenGroup = "chart"
	// GroupDiff groups added, deleted, and modified diff ink and wash roles.
	GroupDiff TokenGroup = "diff"
	// GroupProgress groups progress track, active, and completion arc roles.
	GroupProgress TokenGroup = "progress"
)

// ContrastKind declares the WCAG contrast requirement audited for a token.
type ContrastKind int

const (
	// ContrastUnchecked marks surfaces, decorative washes and hairlines not subject
	// to a standalone foreground-contrast floor.
	ContrastUnchecked ContrastKind = iota
	// ContrastRequireText requires WCAG AA normal-text contrast (>= 4.5:1) against Against.
	ContrastRequireText
	// ContrastRequireNonText requires WCAG 1.4.11 UI/graphical contrast (>= 3.0:1) against Against.
	ContrastRequireNonText
	// ContrastRequireLargeText requires WCAG AA large-text contrast (>= 3.0:1) against Against.
	ContrastRequireLargeText
)

// MinRatio returns the numeric WCAG floor required by this ContrastKind.
func (k ContrastKind) MinRatio() float64 {
	switch k {
	case ContrastRequireText:
		return ContrastNormalText
	case ContrastRequireNonText:
		return ContrastNonText
	case ContrastRequireLargeText:
		return ContrastLargeText
	default:
		return 0
	}
}

// TokenSpec describes one live semantic token along with its Go expression,
// contrast backing color and audit floor.
type TokenSpec struct {
	// Group classifies the semantic family this token belongs to.
	Group TokenGroup
	// Name is the human-readable token path (for example "Surface.Base").
	Name string
	// GoExpr is the Go field expression referencing this token on tok.
	GoExpr string
	// Role describes the token's intended UI purpose.
	Role string
	// Color is the resolved RGBA value of this token.
	Color s.Color
	// Against is the backing color used when auditing Contrast.
	Against s.Color
	// AgainstName names the backing token corresponding to Against.
	AgainstName string
	// Contrast declares the minimum WCAG contrast requirement audited for Color against Against.
	Contrast ContrastKind
	// IsStroke reports whether this token represents a border or stroke rather than a fill or text ink.
	IsStroke bool
}

// Catalog enumerates the non-shadow semantic colors resolved from t in deterministic
// group order. Both automated WCAG verification and the Gallery design-system
// reference read from this single source so documentation cannot drift from code.
func Catalog(t *ui.Theme) []TokenSpec {
	return catalogFromTokens(TokensFor(t))
}

// Catalog enumerates the non-shadow semantic colors in tok in deterministic group order.
func (tok Tokens) Catalog() []TokenSpec {
	return catalogFromTokens(tok)
}

// Catalog returns the resolved color catalog for this appearance.
func (a *Appearance) Catalog() []TokenSpec { return catalogFromTokens(a.Tokens()) }

const catalogColorCount = 243

func catalogFromTokens(tok Tokens) []TokenSpec {
	canvas := tok.Surface.Canvas
	base := tok.Surface.Base
	floatingContrast := ContrastUnchecked
	if tok.HighContrast {
		floatingContrast = ContrastRequireNonText
	}
	strongContrast := ContrastUnchecked
	if tok.appearanceTraits().StrongBorders {
		strongContrast = ContrastRequireNonText
	}
	specs := make([]TokenSpec, 0, catalogColorCount)
	specs = append(specs,
		// Surfaces (16)
		TokenSpec{Group: GroupSurface, Name: "Surface.Canvas", GoExpr: "tok.Surface.Canvas", Role: "Window ground", Color: tok.Surface.Canvas},
		TokenSpec{Group: GroupSurface, Name: "Surface.Subtle", GoExpr: "tok.Surface.Subtle", Role: "Quiet band or header", Color: tok.Surface.Subtle},
		TokenSpec{Group: GroupSurface, Name: "Surface.Base", GoExpr: "tok.Surface.Base", Role: "Card and control face", Color: tok.Surface.Base},
		TokenSpec{Group: GroupSurface, Name: "Surface.Inset", GoExpr: "tok.Surface.Inset", Role: "Recessed well and code cavity", Color: tok.Surface.Inset},
		TokenSpec{Group: GroupSurface, Name: "Surface.Raised", GoExpr: "tok.Surface.Raised", Role: "Elevated container face", Color: tok.Surface.Raised},
		TokenSpec{Group: GroupSurface, Name: "Surface.Hover", GoExpr: "tok.Surface.Hover", Role: "Pointer hover fill", Color: tok.Surface.Hover},
		TokenSpec{Group: GroupSurface, Name: "Surface.Pressed", GoExpr: "tok.Surface.Pressed", Role: "Pointer pressed fill", Color: tok.Surface.Pressed},
		TokenSpec{Group: GroupSurface, Name: "Surface.Overlay", GoExpr: "tok.Surface.Overlay", Role: "Popover, menu and dialog face", Color: tok.Surface.Overlay},
		TokenSpec{Group: GroupSurface, Name: "Surface.Scrim", GoExpr: "tok.Surface.Scrim", Role: "Modal backdrop veil", Color: tok.Surface.Scrim},
		TokenSpec{Group: GroupSurface, Name: "Surface.ScrimSubtle", GoExpr: "tok.Surface.ScrimSubtle", Role: "Quiet anchored overlay backdrop", Color: tok.Surface.ScrimSubtle},
		TokenSpec{Group: GroupSurface, Name: "Surface.Inverse", GoExpr: "tok.Surface.Inverse", Role: "Tooltip and toast backing", Color: tok.Surface.Inverse},
		TokenSpec{Group: GroupSurface, Name: "Surface.Well", GoExpr: "tok.Surface.Well", Role: "Quiet track, trough, and skeleton backing", Color: tok.Surface.Well},
		TokenSpec{Group: GroupSurface, Name: "Surface.WellHighlight", GoExpr: "tok.Surface.WellHighlight", Role: "Skeleton shimmer peak and well highlight", Color: tok.Surface.WellHighlight},
		TokenSpec{Group: GroupSurface, Name: "Surface.Card", GoExpr: "tok.Surface.Card", Role: "Natural card and sheet surface", Color: tok.Surface.Card},
		TokenSpec{Group: GroupSurface, Name: "Surface.ActivePill", GoExpr: "tok.Surface.ActivePill", Role: "Active tab or segmented indicator fill", Color: tok.Surface.ActivePill},
		TokenSpec{Group: GroupSurface, Name: "Surface.OverlayOpaque", GoExpr: "tok.Surface.OverlayOpaque", Role: "Opaque floating overlay surface", Color: tok.Surface.OverlayOpaque},

		// Borders (13)
		TokenSpec{Group: GroupBorder, Name: "Border.Hairline", GoExpr: "tok.Border.Hairline", Role: "Quiet interior rule", Color: tok.Border.Hairline, Against: base, AgainstName: "Surface.Base", IsStroke: true},
		TokenSpec{Group: GroupBorder, Name: "Border.Subtle", GoExpr: "tok.Border.Subtle", Role: "Resting decorative card outline", Color: tok.Border.Subtle, Against: base, AgainstName: "Surface.Base", IsStroke: true},
		TokenSpec{Group: GroupBorder, Name: "Border.Base", GoExpr: "tok.Border.Base", Role: "Standard container outline", Color: tok.Border.Base, Against: base, AgainstName: "Surface.Base", IsStroke: true},
		TokenSpec{Group: GroupBorder, Name: "Border.Control", GoExpr: "tok.Border.Control", Role: "Interactive input and control boundary (>= 3:1)", Color: tok.Border.Control, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireNonText, IsStroke: true},
		TokenSpec{Group: GroupBorder, Name: "Border.Strong", GoExpr: "tok.Border.Strong", Role: "Emphasized boundary", Color: tok.Border.Strong, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireNonText, IsStroke: true},
		TokenSpec{Group: GroupBorder, Name: "Border.Floating", GoExpr: "tok.Border.Floating", Role: "Floating panel perimeter", Color: tok.Border.Floating, Against: canvas, AgainstName: "Surface.Canvas", Contrast: floatingContrast, IsStroke: true},
		TokenSpec{Group: GroupBorder, Name: "Border.Frame", GoExpr: "tok.Border.Frame", Role: "Resting container frame perimeter", Color: tok.Border.Frame, Against: canvas, AgainstName: "Surface.Canvas", Contrast: floatingContrast, IsStroke: true},
		TokenSpec{Group: GroupBorder, Name: "Border.FrameHover", GoExpr: "tok.Border.FrameHover", Role: "Hovered container frame perimeter", Color: tok.Border.FrameHover, Against: canvas, AgainstName: "Surface.Canvas", Contrast: floatingContrast, IsStroke: true},
		TokenSpec{Group: GroupBorder, Name: "Border.FrameFocus", GoExpr: "tok.Border.FrameFocus", Role: "Focused container frame perimeter (>= 3:1)", Color: tok.Border.FrameFocus, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireNonText, IsStroke: true},
		TokenSpec{Group: GroupBorder, Name: "Border.Separator", GoExpr: "tok.Border.Separator", Role: "Interior panel and footer divider", Color: tok.Border.Separator, Against: base, AgainstName: "Surface.Base", Contrast: strongContrast, IsStroke: true},
		TokenSpec{Group: GroupBorder, Name: "Border.Quiet", GoExpr: "tok.Border.Quiet", Role: "Quiet inset and decorative outline", Color: tok.Border.Quiet, Against: base, AgainstName: "Surface.Base", Contrast: strongContrast, IsStroke: true},
		TokenSpec{Group: GroupBorder, Name: "Border.ControlInset", GoExpr: "tok.Border.ControlInset", Role: "Recessed control track and badge outline", Color: tok.Border.ControlInset, Against: base, AgainstName: "Surface.Base", Contrast: strongContrast, IsStroke: true},
		TokenSpec{Group: GroupBorder, Name: "Border.TopHighlight", GoExpr: "tok.Border.TopHighlight", Role: "Dark-mode top inner rim highlight", Color: tok.Border.TopHighlight, Against: base, AgainstName: "Surface.Base", IsStroke: true},

		// Text (8)
		TokenSpec{Group: GroupText, Name: "Text.Primary", GoExpr: "tok.Text.Primary", Role: "Headings and primary body", Color: tok.Text.Primary, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireText},
		TokenSpec{Group: GroupText, Name: "Text.Secondary", GoExpr: "tok.Text.Secondary", Role: "Explanatory and helper copy", Color: tok.Text.Secondary, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireText},
		TokenSpec{Group: GroupText, Name: "Text.Tertiary", GoExpr: "tok.Text.Tertiary", Role: "Metadata, paths and timestamps", Color: tok.Text.Tertiary, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireText},
		TokenSpec{Group: GroupText, Name: "Text.Muted", GoExpr: "tok.Text.Muted", Role: "Lowest readable supporting cue (AA >= 4.5:1)", Color: tok.Text.Muted, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireText},
		TokenSpec{Group: GroupText, Name: "Text.Faint", GoExpr: "tok.Text.Faint", Role: "Quiet resting icons and low-weight chrome (>= 3:1)", Color: tok.Text.Faint, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireNonText},
		TokenSpec{Group: GroupText, Name: "Text.OnAccent", GoExpr: "tok.Text.OnAccent", Role: "Ink on primary action fill", Color: tok.Text.OnAccent, Against: tok.Action.Primary, AgainstName: "Action.Primary", Contrast: ContrastRequireText},
		TokenSpec{Group: GroupText, Name: "Text.OnInverse", GoExpr: "tok.Text.OnInverse", Role: "Ink on tooltip/toast surface", Color: tok.Text.OnInverse, Against: tok.Surface.Inverse, AgainstName: "Surface.Inverse", Contrast: ContrastRequireText},
		TokenSpec{Group: GroupText, Name: "Text.OnDestructive", GoExpr: "tok.Text.OnDestructive", Role: "Ink on solid destructive fill", Color: tok.Text.OnDestructive, Against: tok.Action.DangerFill, AgainstName: "Action.DangerFill", Contrast: ContrastRequireText},

		// Disabled (4)
		TokenSpec{Group: GroupDisabled, Name: "Disabled.Text", GoExpr: "tok.Disabled.Text", Role: "Unavailable control label", Color: tok.Disabled.Text, Against: tok.Disabled.Surface, AgainstName: "Disabled.Surface"},
		TokenSpec{Group: GroupDisabled, Name: "Disabled.Icon", GoExpr: "tok.Disabled.Icon", Role: "Unavailable control glyph", Color: tok.Disabled.Icon, Against: tok.Disabled.Surface, AgainstName: "Disabled.Surface"},
		TokenSpec{Group: GroupDisabled, Name: "Disabled.Surface", GoExpr: "tok.Disabled.Surface", Role: "Unavailable control backing", Color: tok.Disabled.Surface},
		TokenSpec{Group: GroupDisabled, Name: "Disabled.Border", GoExpr: "tok.Disabled.Border", Role: "Unavailable control outline", Color: tok.Disabled.Border, Against: base, AgainstName: "Surface.Base", IsStroke: true},

		// Brand (4)
		TokenSpec{Group: GroupBrand, Name: "Brand.Primary", GoExpr: "tok.Brand.Primary", Role: "Editorial accent", Color: tok.Brand.Primary, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireNonText},
		TokenSpec{Group: GroupBrand, Name: "Brand.Surface", GoExpr: "tok.Brand.Surface", Role: "Restrained editorial tint fill", Color: tok.Brand.Surface},
		TokenSpec{Group: GroupBrand, Name: "Brand.Border", GoExpr: "tok.Brand.Border", Role: "Restrained editorial outline", Color: tok.Brand.Border, IsStroke: true},
		TokenSpec{Group: GroupBrand, Name: "Brand.Text", GoExpr: "tok.Brand.Text", Role: "Legible editorial label ink", Color: tok.Brand.Text, Against: Composite(tok.Brand.Surface, base), AgainstName: "Brand.Surface/Base", Contrast: ContrastRequireText},

		// Actions (28)
		TokenSpec{Group: GroupAction, Name: "Action.Primary", GoExpr: "tok.Action.Primary", Role: "Primary task action fill", Color: tok.Action.Primary, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireNonText},
		TokenSpec{Group: GroupAction, Name: "Action.PrimaryHover", GoExpr: "tok.Action.PrimaryHover", Role: "Primary action hover fill", Color: tok.Action.PrimaryHover},
		TokenSpec{Group: GroupAction, Name: "Action.PrimaryPressed", GoExpr: "tok.Action.PrimaryPressed", Role: "Primary action pressed fill", Color: tok.Action.PrimaryPressed},
		TokenSpec{Group: GroupAction, Name: "Action.PrimaryBorder", GoExpr: "tok.Action.PrimaryBorder", Role: "Primary action resting border", Color: tok.Action.PrimaryBorder, IsStroke: true},
		TokenSpec{Group: GroupAction, Name: "Action.PrimaryBorderHover", GoExpr: "tok.Action.PrimaryBorderHover", Role: "Primary action hover border", Color: tok.Action.PrimaryBorderHover, IsStroke: true},
		TokenSpec{Group: GroupAction, Name: "Action.PrimaryBorderPressed", GoExpr: "tok.Action.PrimaryBorderPressed", Role: "Primary action pressed border", Color: tok.Action.PrimaryBorderPressed, IsStroke: true},
		TokenSpec{Group: GroupAction, Name: "Action.OnPrimary", GoExpr: "tok.Action.OnPrimary", Role: "Ink on primary action fill", Color: tok.Action.OnPrimary, Against: tok.Action.Primary, AgainstName: "Action.Primary", Contrast: ContrastRequireText},
		TokenSpec{Group: GroupAction, Name: "Action.InlineText", GoExpr: "tok.Action.InlineText", Role: "Inline link and quiet action ink", Color: tok.Action.InlineText, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireText},
		TokenSpec{Group: GroupAction, Name: "Action.InlineHover", GoExpr: "tok.Action.InlineHover", Role: "Inline link hover ink", Color: tok.Action.InlineHover, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireText},
		TokenSpec{Group: GroupAction, Name: "Action.Secondary", GoExpr: "tok.Action.Secondary", Role: "Ordinary action fill", Color: tok.Action.Secondary},
		TokenSpec{Group: GroupAction, Name: "Action.SecondaryHover", GoExpr: "tok.Action.SecondaryHover", Role: "Ordinary action hover fill", Color: tok.Action.SecondaryHover},
		TokenSpec{Group: GroupAction, Name: "Action.SecondaryPressed", GoExpr: "tok.Action.SecondaryPressed", Role: "Ordinary action pressed fill", Color: tok.Action.SecondaryPressed},
		TokenSpec{Group: GroupAction, Name: "Action.SecondaryBorder", GoExpr: "tok.Action.SecondaryBorder", Role: "Ordinary action resting border", Color: tok.Action.SecondaryBorder, Against: base, AgainstName: "Surface.Base", IsStroke: true},
		TokenSpec{Group: GroupAction, Name: "Action.SecondaryBorderHover", GoExpr: "tok.Action.SecondaryBorderHover", Role: "Ordinary action hover border", Color: tok.Action.SecondaryBorderHover, Against: base, AgainstName: "Surface.Base", IsStroke: true},
		TokenSpec{Group: GroupAction, Name: "Action.SecondaryBorderPressed", GoExpr: "tok.Action.SecondaryBorderPressed", Role: "Ordinary action pressed border", Color: tok.Action.SecondaryBorderPressed, Against: base, AgainstName: "Surface.Base", IsStroke: true},
		TokenSpec{Group: GroupAction, Name: "Action.OnSecondary", GoExpr: "tok.Action.OnSecondary", Role: "Ink on secondary action fill", Color: tok.Action.OnSecondary, Against: tok.Action.Secondary, AgainstName: "Action.Secondary", Contrast: ContrastRequireText},
		TokenSpec{Group: GroupAction, Name: "Action.GhostHover", GoExpr: "tok.Action.GhostHover", Role: "Ghost action hover fill", Color: tok.Action.GhostHover},
		TokenSpec{Group: GroupAction, Name: "Action.GhostPressed", GoExpr: "tok.Action.GhostPressed", Role: "Ghost action pressed fill", Color: tok.Action.GhostPressed},
		TokenSpec{Group: GroupAction, Name: "Action.GhostBorderHover", GoExpr: "tok.Action.GhostBorderHover", Role: "Ghost action hover border (OLED-safe)", Color: tok.Action.GhostBorderHover, Against: base, AgainstName: "Surface.Base", IsStroke: true},
		TokenSpec{Group: GroupAction, Name: "Action.GhostBorderPressed", GoExpr: "tok.Action.GhostBorderPressed", Role: "Ghost action pressed border (OLED-safe)", Color: tok.Action.GhostBorderPressed, Against: base, AgainstName: "Surface.Base", IsStroke: true},
		TokenSpec{Group: GroupAction, Name: "Action.OnGhost", GoExpr: "tok.Action.OnGhost", Role: "Ink on ghost action", Color: tok.Action.OnGhost, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireText},
		TokenSpec{Group: GroupAction, Name: "Action.DangerSurface", GoExpr: "tok.Action.DangerSurface", Role: "Quiet destructive fill", Color: tok.Action.DangerSurface},
		TokenSpec{Group: GroupAction, Name: "Action.DangerSurfaceHover", GoExpr: "tok.Action.DangerSurfaceHover", Role: "Quiet destructive hover fill", Color: tok.Action.DangerSurfaceHover},
		TokenSpec{Group: GroupAction, Name: "Action.DangerSurfacePressed", GoExpr: "tok.Action.DangerSurfacePressed", Role: "Quiet destructive pressed fill", Color: tok.Action.DangerSurfacePressed},
		TokenSpec{Group: GroupAction, Name: "Action.DangerBorder", GoExpr: "tok.Action.DangerBorder", Role: "Destructive control border", Color: tok.Action.DangerBorder, IsStroke: true},
		TokenSpec{Group: GroupAction, Name: "Action.DangerText", GoExpr: "tok.Action.DangerText", Role: "Destructive action ink", Color: tok.Action.DangerText, Against: Composite(tok.Action.DangerSurface, base), AgainstName: "Action.DangerSurface/Base", Contrast: ContrastRequireText},
		TokenSpec{Group: GroupAction, Name: "Action.DangerFill", GoExpr: "tok.Action.DangerFill", Role: "Confirmed destructive solid fill", Color: tok.Action.DangerFill},
		TokenSpec{Group: GroupAction, Name: "Action.OnDangerFill", GoExpr: "tok.Action.OnDangerFill", Role: "Ink on solid destructive fill", Color: tok.Action.OnDangerFill, Against: tok.Action.DangerFill, AgainstName: "Action.DangerFill", Contrast: ContrastRequireText},
	)

	appendToneGroup := func(group TokenGroup, ns string, entries []struct {
		name string
		tone Tone
	}) {
		for _, entry := range entries {
			prefix := ns + "." + entry.name
			expr := "tok." + prefix
			surfaceBacking := Composite(entry.tone.Surface, base)
			specs = append(specs,
				TokenSpec{Group: group, Name: prefix + ".Text", GoExpr: expr + ".Text", Role: entry.name + " label ink on quiet surface", Color: entry.tone.Text, Against: surfaceBacking, AgainstName: prefix + ".Surface/Base", Contrast: ContrastRequireText},
				TokenSpec{Group: group, Name: prefix + ".Mark", GoExpr: expr + ".Mark", Role: entry.name + " icon, dot or indicator", Color: entry.tone.Mark, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireNonText},
				TokenSpec{Group: group, Name: prefix + ".Surface", GoExpr: expr + ".Surface", Role: entry.name + " subtle container fill", Color: entry.tone.Surface},
				TokenSpec{Group: group, Name: prefix + ".SurfaceHover", GoExpr: expr + ".SurfaceHover", Role: entry.name + " subtle hover fill", Color: entry.tone.SurfaceHover},
				TokenSpec{Group: group, Name: prefix + ".SurfacePressed", GoExpr: expr + ".SurfacePressed", Role: entry.name + " subtle pressed fill", Color: entry.tone.SurfacePressed},
				TokenSpec{Group: group, Name: prefix + ".Border", GoExpr: expr + ".Border", Role: entry.name + " frame outline", Color: entry.tone.Border, IsStroke: true},
				TokenSpec{Group: group, Name: prefix + ".Fill", GoExpr: expr + ".Fill", Role: entry.name + " solid emphasis fill", Color: entry.tone.Fill},
				TokenSpec{Group: group, Name: prefix + ".FillHover", GoExpr: expr + ".FillHover", Role: entry.name + " solid hover fill", Color: entry.tone.FillHover},
				TokenSpec{Group: group, Name: prefix + ".FillPressed", GoExpr: expr + ".FillPressed", Role: entry.name + " solid pressed fill", Color: entry.tone.FillPressed},
				TokenSpec{Group: group, Name: prefix + ".OnFill", GoExpr: expr + ".OnFill", Role: entry.name + " ink on solid fill", Color: entry.tone.OnFill, Against: entry.tone.Fill, AgainstName: prefix + ".Fill", Contrast: ContrastRequireText},
			)
		}
	}

	// Status (5 * 10 = 50)
	appendToneGroup(GroupStatus, "Status", []struct {
		name string
		tone Tone
	}{
		{"Neutral", tok.Status.Neutral},
		{"Info", tok.Status.Info},
		{"Success", tok.Status.Success},
		{"Warning", tok.Status.Warning},
		{"Danger", tok.Status.Danger},
	})

	// Accent (8 * 10 = 80)
	appendToneGroup(GroupAccent, "Accent", []struct {
		name string
		tone Tone
	}{
		{"Brand", tok.Accent.Brand},
		{"Blue", tok.Accent.Blue},
		{"Indigo", tok.Accent.Indigo},
		{"Purple", tok.Accent.Purple},
		{"Teal", tok.Accent.Teal},
		{"Green", tok.Accent.Green},
		{"Amber", tok.Accent.Amber},
		{"Rose", tok.Accent.Rose},
	})

	// Focus and Selection
	specs = append(specs,
		TokenSpec{Group: GroupFocus, Name: "Focus.Ring", GoExpr: "tok.Focus.Ring", Role: "Keyboard focus outline", Color: tok.Focus.Ring, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireNonText, IsStroke: true},
		TokenSpec{Group: GroupFocus, Name: "Focus.Halo", GoExpr: "tok.Focus.Halo", Role: "Soft focus glow", Color: tok.Focus.Halo},
		TokenSpec{Group: GroupFocus, Name: "Focus.InvalidRing", GoExpr: "tok.Focus.InvalidRing", Role: "Invalid field focus outline", Color: tok.Focus.InvalidRing, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireNonText, IsStroke: true},
		TokenSpec{Group: GroupFocus, Name: "Focus.InvalidHalo", GoExpr: "tok.Focus.InvalidHalo", Role: "Invalid field soft glow", Color: tok.Focus.InvalidHalo},

		TokenSpec{Group: GroupSelection, Name: "Selection.TextSurface", GoExpr: "tok.Selection.TextSurface", Role: "Inline text selection highlight", Color: tok.Selection.TextSurface},
		TokenSpec{Group: GroupSelection, Name: "Selection.Surface", GoExpr: "tok.Selection.Surface", Role: "Selected row or item resting fill", Color: tok.Selection.Surface},
		TokenSpec{Group: GroupSelection, Name: "Selection.SurfaceHover", GoExpr: "tok.Selection.SurfaceHover", Role: "Selected row hover fill", Color: tok.Selection.SurfaceHover},
		TokenSpec{Group: GroupSelection, Name: "Selection.SurfacePressed", GoExpr: "tok.Selection.SurfacePressed", Role: "Selected row pressed fill", Color: tok.Selection.SurfacePressed},
		TokenSpec{Group: GroupSelection, Name: "Selection.Border", GoExpr: "tok.Selection.Border", Role: "Selected item perimeter (>= 3:1)", Color: tok.Selection.Border, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireNonText, IsStroke: true},
		TokenSpec{Group: GroupSelection, Name: "Selection.Mark", GoExpr: "tok.Selection.Mark", Role: "Selected check or leading bar", Color: tok.Selection.Mark, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireNonText},
		TokenSpec{Group: GroupSelection, Name: "Selection.Text", GoExpr: "tok.Selection.Text", Role: "Ink inside selected item", Color: tok.Selection.Text, Against: Composite(tok.Selection.Surface, base), AgainstName: "Selection.Surface/Base", Contrast: ContrastRequireText},
		TokenSpec{Group: GroupSelection, Name: "Selection.Track", GoExpr: "tok.Selection.Track", Role: "Active slider or switch track", Color: tok.Selection.Track, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireNonText},
		TokenSpec{Group: GroupSelection, Name: "Selection.Outline", GoExpr: "tok.Selection.Outline", Role: "Conditional selected item outline", Color: tok.Selection.Outline, Against: base, AgainstName: "Surface.Base", Contrast: strongContrast, IsStroke: true},
		TokenSpec{Group: GroupSelection, Name: "Selection.MatchSurface", GoExpr: "tok.Selection.MatchSurface", Role: "Inline search match and word highlight backing", Color: tok.Selection.MatchSurface},
		TokenSpec{Group: GroupSelection, Name: "Selection.ControlFill", GoExpr: "tok.Selection.ControlFill", Role: "Checked control and active track fill (>= 3:1)", Color: tok.Selection.ControlFill, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireNonText},
		TokenSpec{Group: GroupSelection, Name: "Selection.ControlInk", GoExpr: "tok.Selection.ControlInk", Role: "Foreground mark on checked control fill", Color: tok.Selection.ControlInk, Against: tok.Selection.ControlFill, AgainstName: "Selection.ControlFill", Contrast: ContrastRequireText},

		// Chart structural & series (6 + 8 = 14)
		TokenSpec{Group: GroupChart, Name: "Chart.Axis", GoExpr: "tok.Chart.Axis", Role: "Axis rule and tick labels (AA >= 4.5:1)", Color: tok.Chart.Axis, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireText},
		TokenSpec{Group: GroupChart, Name: "Chart.Grid", GoExpr: "tok.Chart.Grid", Role: "Background plot gridlines", Color: tok.Chart.Grid, IsStroke: true},
		TokenSpec{Group: GroupChart, Name: "Chart.Cursor", GoExpr: "tok.Chart.Cursor", Role: "Crosshair and hover guide", Color: tok.Chart.Cursor, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireNonText, IsStroke: true},
		TokenSpec{Group: GroupChart, Name: "Chart.Baseline", GoExpr: "tok.Chart.Baseline", Role: "Zero/baseline reference rule", Color: tok.Chart.Baseline, Against: base, AgainstName: "Surface.Base", IsStroke: true},
		TokenSpec{Group: GroupChart, Name: "Chart.Live", GoExpr: "tok.Chart.Live", Role: "Primary live data series", Color: tok.Chart.Live, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireNonText},
		TokenSpec{Group: GroupChart, Name: "Chart.Threshold", GoExpr: "tok.Chart.Threshold", Role: "Limit or warning line", Color: tok.Chart.Threshold, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireNonText},
	)
	for i, col := range tok.Chart.Series {
		specs = append(specs, TokenSpec{
			Group:       GroupChart,
			Name:        fmt.Sprintf("Chart.Series[%d]", i),
			GoExpr:      fmt.Sprintf("tok.Chart.Series[%d]", i),
			Role:        fmt.Sprintf("Categorical series %d", i+1),
			Color:       col,
			Against:     base,
			AgainstName: "Surface.Base",
			Contrast:    ContrastRequireNonText,
		})
	}

	// Diff tokens (6)
	specs = append(specs,
		TokenSpec{Group: GroupDiff, Name: "Diff.AddedText", GoExpr: "tok.Diff.AddedText", Role: "Added code or prose ink", Color: tok.Diff.AddedText, Against: Composite(tok.Diff.AddedSurface, base), AgainstName: "Diff.AddedSurface/Base", Contrast: ContrastRequireText},
		TokenSpec{Group: GroupDiff, Name: "Diff.AddedSurface", GoExpr: "tok.Diff.AddedSurface", Role: "Added line wash", Color: tok.Diff.AddedSurface},
		TokenSpec{Group: GroupDiff, Name: "Diff.DeletedText", GoExpr: "tok.Diff.DeletedText", Role: "Deleted code or prose ink", Color: tok.Diff.DeletedText, Against: Composite(tok.Diff.DeletedSurface, base), AgainstName: "Diff.DeletedSurface/Base", Contrast: ContrastRequireText},
		TokenSpec{Group: GroupDiff, Name: "Diff.DeletedSurface", GoExpr: "tok.Diff.DeletedSurface", Role: "Deleted line wash", Color: tok.Diff.DeletedSurface},
		TokenSpec{Group: GroupDiff, Name: "Diff.ModifiedText", GoExpr: "tok.Diff.ModifiedText", Role: "Modified code or prose ink", Color: tok.Diff.ModifiedText, Against: Composite(tok.Diff.ModifiedSurface, base), AgainstName: "Diff.ModifiedSurface/Base", Contrast: ContrastRequireText},
		TokenSpec{Group: GroupDiff, Name: "Diff.ModifiedSurface", GoExpr: "tok.Diff.ModifiedSurface", Role: "Modified line wash", Color: tok.Diff.ModifiedSurface},

		// Progress arcs (4)
		TokenSpec{Group: GroupProgress, Name: "Progress.Track", GoExpr: "tok.Progress.Track", Role: "Unfilled progress track", Color: tok.Progress.Track, Against: base, AgainstName: "Surface.Base", IsStroke: true},
		TokenSpec{Group: GroupProgress, Name: "Progress.Active", GoExpr: "tok.Progress.Active", Role: "Active progress arc peak", Color: tok.Progress.Active, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireNonText, IsStroke: true},
		TokenSpec{Group: GroupProgress, Name: "Progress.ActiveDim", GoExpr: "tok.Progress.ActiveDim", Role: "Active progress arc breathing trough", Color: tok.Progress.ActiveDim, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireNonText, IsStroke: true},
		TokenSpec{Group: GroupProgress, Name: "Progress.Complete", GoExpr: "tok.Progress.Complete", Role: "Completed progress arc", Color: tok.Progress.Complete, Against: base, AgainstName: "Surface.Base", Contrast: ContrastRequireNonText, IsStroke: true},
	)

	return specs
}
