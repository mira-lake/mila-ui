package input

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SearchOptions configures a clearable search field built on Input.
// The host owns value; SearchInput mutates *value only on typing, clear button
// activation, or Escape while non-empty.
type SearchOptions struct {
	Label       string
	Placeholder string
	ClearLabel  string
	Size        button.Size
	Appearance  InputAppearance
	// Pill rounds the field ends into a capsule radius for collection headers.
	Pill bool
	// HideIcon omits the leading magnifying-glass icon for compact find bars.
	HideIcon     bool
	Disabled     bool
	ReadOnly     bool
	ReduceMotion bool
	MaxLength    int
	// OnClear runs after the inline clear control or Escape resets a non-empty query.
	OnClear func()
}

// SearchInput renders a native text input with a leading search glyph, an
// inline clear button whenever *value is non-empty, and Escape-to-clear.
// It returns the underlying editor element. Key before calling.
func SearchInput(c *ui.Context, value *string, o SearchOptions) ui.Element {
	tok := theme.TokensOf(c)
	label := o.Label
	if label == "" {
		label = o.Placeholder
	}
	if label == "" {
		label = i18n.Text(c, "inputSearchLabel", nil)
	}
	clearLabel := o.ClearLabel
	if clearLabel == "" {
		clearLabel = i18n.Text(c, "inputSearchClear", nil)
	}

	var editor ui.Element
	clearQuery := func() {
		if value == nil || *value == "" {
			return
		}
		*value = ""
		if o.OnClear != nil {
			o.OnClear()
		}
		if editor.Valid() {
			editor.Focus()
		}
	}

	canClear := value != nil && *value != "" && !o.Disabled && !o.ReadOnly
	var leadingIcon *ui.SVG
	if !o.HideIcon {
		leadingIcon = icons.Search()
	}

	frame, ed := inputControl(c, value, Options{
		Label:       label,
		Placeholder: o.Placeholder,
		Icon:        leadingIcon,
		Size:        o.Size,
		Appearance:  o.Appearance,
		Disabled:    o.Disabled,
		ReadOnly:    o.ReadOnly,
		MaxLength:   o.MaxLength,
	}, nil, func() {
		if !canClear {
			return
		}
		c.Key("clear")
		clearBtn := button.IconButton(c, clearLabel, icons.X(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Mini,
			Pill:         o.Pill,
			Disabled:     o.Disabled,
			ReduceMotion: o.ReduceMotion,
		}).Margin(0, 3, 0, 2).DimDisabled(false).Border(0, ui.Transparent).OnClick(clearQuery)
		if o.Size == button.Mini {
			clearBtn.Size(16, 16)
		}
	})
	editor = ed
	if o.Pill && o.Appearance != InputUnderlined && o.Appearance != InputBorderless {
		frame.Radius(tok.Radius.Pill)
	}
	if canClear {
		editor.OnShortcut(0, ui.KeyEscape, clearQuery)
	}
	return editor
}
