package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SearchOptions configures a clearable search field built on Input.
// The host owns value; SearchInput mutates value only on typing, clear button
// activation, or Escape while non-empty (unless DisableEscapeClear is set).
// Disable the field by chaining Disabled on the returned editor or an ancestor.
type SearchOptions struct {
	// Label sets the accessible name for the search input; falls back to Placeholder or a localized default.
	Label prop.Text
	// Placeholder sets hint text shown while the search query is empty.
	Placeholder prop.Text
	// ClearLabel overrides the accessible label of the inline clear button; falls back to a localized default.
	ClearLabel prop.Text
	// Size selects the control height and typography density; zero defaults to theme.ControlMedium.
	Size theme.ControlSize
	// Appearance selects the resting field surface style; zero defaults to Outlined.
	Appearance Appearance
	// Pill rounds the field ends into a capsule radius for collection headers.
	Pill bool
	// HideIcon omits the leading magnifying-glass icon for compact find bars.
	HideIcon bool
	// DisableEscapeClear disables the Escape-to-clear shortcut so an enclosing
	// popover or dialog can handle Escape directly while keeping the inline
	// clear button and OnClear active.
	DisableEscapeClear bool
	// ReadOnly prevents editing and hides the inline clear action while allowing focus and selection.
	// Use this option rather than chaining ReadOnly on the returned editor so the inline clear action and Escape shortcut stay in sync.
	ReadOnly prop.Bool
	// MaxLength caps editable text length in UTF-16 code units (matching native
	// TextInputElement.MaxLength: supplementary-plane characters count as 2, and
	// host Signal.Set values are not truncated); nonpositive leaves length unbounded.
	MaxLength int
	// OnClear runs after the inline clear control or Escape resets a non-empty query
	// and restores focus to the editor, so the callback has final focus authority.
	OnClear func()
}

// SearchInput renders a native text input with a leading search glyph, an
// inline clear button whenever value is non-empty, and Escape-to-clear.
// It returns the underlying editor element. Chaining ReadOnly on the returned
// editor affects only the native editor; pass SearchOptions.ReadOnly to lock
// the clear button and Escape shortcut together.
func SearchInput(value *ui.Signal[string], o SearchOptions) *ui.TextInputElement {
	c := ui.Current()

	labelFn := func() string {
		if l := prop.ReadText(o.Label); l != "" {
			return l
		}
		if p := prop.ReadText(o.Placeholder); p != "" {
			return p
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "inputSearchLabel", nil)
	}
	clearLabelFn := func() string {
		if l := prop.ReadText(o.ClearLabel); l != "" {
			return l
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "inputSearchClear", nil)
	}

	opts := Options{
		Label:       labelFn,
		Placeholder: o.Placeholder,
		Size:        o.Size,
		Appearance:  o.Appearance,
		ReadOnly:    o.ReadOnly,
		MaxLength:   o.MaxLength,
	}
	if !o.HideIcon {
		opts.Icon = icons.Search
	}

	var hub *overlay.InputHub
	if !o.DisableEscapeClear {
		hub = overlay.NewInputHub()
	}
	clearQuery := func(ctx *inputSlotCtx, fromKey bool) {
		if fromKey && !mount.FocusedEnabled(ctx.editor.Element, ctx.Disabled) {
			return
		}
		if ctx.disabledNow() || ctx.ReadOnly.Peek() || ctx.value.Peek() == "" {
			return
		}
		ctx.value.Set("")
		if ctx.editor.Valid() {
			ctx.editor.Focus()
		}
		if o.OnClear != nil {
			o.OnClear()
		}
	}

	canClear := func(ctx *inputSlotCtx) bool {
		return !ctx.Disabled.Get() && !ctx.ReadOnly.Get() && ctx.value.Get() != ""
	}

	_, editor := inputControl(value, opts, inputControlCfg{
		pill:             o.Pill,
		hub:              hub,
		needDisabledSync: true,
		onEditor: func(ed *ui.TextInputElement, ctx *inputSlotCtx) {
			ed.Search()
			if o.DisableEscapeClear {
				return
			}
			keys := overlay.TrackPreedit(ed, hub)
			var cancelEsc func()
			ui.OnCleanup(func() {
				if cancelEsc != nil {
					cancelEsc()
					cancelEsc = nil
				}
			})
			readers.WatchBool(func() bool { return canClear(ctx) }, func(on, _ bool) {
				if cancelEsc != nil {
					cancelEsc()
					cancelEsc = nil
				}
				if on && ed.Valid() {
					cancelEsc = keys.OnShortcut(ed.Element, 0, ui.KeyEscape, func() {
						clearQuery(ctx, true)
					})
				}
			})
		},
		after: func(ctx *inputSlotCtx) {
			visible := func() bool { return canClear(ctx) }
			retiring := func() bool { return !visible() }
			locked := func() bool { return ctx.Disabled.Get() || ctx.ReadOnly.Get() }
			enter := ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationNormal, Bounce: 0.22, Precision: 0.004}}
			progress := choiceface.MarkProgress(ctx.editor.Element, visible, locked, enter, choiceface.MarkStrokeExitSpring)
			ui.Show(func() bool { return visible() || !progress.Settled() }, func() {
				clearBtn := button.IconButton(clearLabelFn, icons.X(), button.Style{
					Variant: button.Quiet,
					Size:    button.Mini,
					Pill:    o.Pill,
				}).Disabled(retiring).IgnoreInput(retiring).PassThrough(retiring).AccessHidden(retiring).DimDisabled(false).Style(
					ui.LiveOpacity(func() float32 { return min(1, max(0, progress.Get())) }),
					ui.LivePose(func() s.Transform { return s.Transform{Scale: 0.95 + 0.05*progress.Get()} }),
					s.Margin(s.Pad(0, 3, 0, 2).Logical()),
					s.BorderWidth(0),
					s.BorderColor(s.Transparent),
				)
				if o.Size == button.Mini {
					clearBtn.Style(s.Width(16), s.Height(16))
				}
				if o.Pill {
					clearBtn.Style(s.Radius(func() float32 { return ctx.Tokens.Get().Radius.Pill }))
				}
				mount.BindGuardedClick(clearBtn, nil, func() {
					clearQuery(ctx, false)
				})
			})
		},
	})

	return editor
}
