package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SearchOptions configures a clearable search field built on Input.
// The host owns value; SearchInput mutates value only on typing, clear button
// activation, or Escape while non-empty (unless DisableEscapeClear is set).
// Optional *Func fields override their static counterparts reactively when non-nil.
type SearchOptions struct {
	Label           string
	LabelFunc       func() string
	Placeholder     string
	PlaceholderFunc func() string
	ClearLabel      string
	ClearLabelFunc  func() string
	Size            theme.ControlSize
	SizeFunc        func() theme.ControlSize
	Appearance      Appearance
	AppearanceFunc  func() Appearance
	// Pill rounds the field ends into a capsule radius for collection headers.
	Pill     bool
	PillFunc func() bool
	// HideIcon omits the leading magnifying-glass icon for compact find bars.
	HideIcon     bool
	HideIconFunc func() bool
	// DisableEscapeClear disables the Escape-to-clear shortcut so an enclosing
	// popover or dialog can handle Escape directly while keeping the inline
	// clear button and OnClear active.
	DisableEscapeClear     bool
	DisableEscapeClearFunc func() bool
	Disabled               bool
	DisabledFunc           func() bool
	ReadOnly               bool
	ReadOnlyFunc           func() bool
	ReduceMotion           bool
	ReduceMotionFunc       func() bool
	MaxLength              int
	MaxLengthFunc          func() int
	// ValueFunc selects the text signal as in [Options]. A source
	// notification in the same batch discards a TextKey.SetText rewrite.
	ValueFunc func() *ui.Signal[string]
	// OnClear runs after the inline clear control or Escape resets a non-empty query.
	OnClear func()
}

// SearchInput renders a native text input with a leading search glyph, an
// inline clear button whenever value is non-empty, and Escape-to-clear.
// It returns the underlying editor element.
func SearchInput(value *ui.Signal[string], o SearchOptions) *ui.TextInputElement {
	c := ui.Current()
	readLabelOpt, _ := readers.Option(o.Label, o.LabelFunc)
	readPlaceholder, placeholderDyn := readers.Option(o.Placeholder, o.PlaceholderFunc)
	readClearLabelOpt, _ := readers.Option(o.ClearLabel, o.ClearLabelFunc)
	readPill, _ := readers.Option(o.Pill, o.PillFunc)
	readHideIcon, hideIconDyn := readers.Option(o.HideIcon, o.HideIconFunc)
	readDisableEsc, _ := readers.Option(o.DisableEscapeClear, o.DisableEscapeClearFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	labelFn := func() string {
		if l := readLabelOpt(); l != "" {
			return l
		}
		if p := readPlaceholder(); p != "" {
			return p
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "inputSearchLabel", nil)
	}
	clearLabelFn := func() string {
		if l := readClearLabelOpt(); l != "" {
			return l
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "inputSearchClear", nil)
	}

	opts := Options{
		LabelFunc:      labelFn,
		Size:           o.Size,
		SizeFunc:       o.SizeFunc,
		Appearance:     o.Appearance,
		AppearanceFunc: o.AppearanceFunc,
		Disabled:       o.Disabled,
		DisabledFunc:   o.DisabledFunc,
		ReadOnly:       o.ReadOnly,
		ReadOnlyFunc:   o.ReadOnlyFunc,
		MaxLength:      o.MaxLength,
		MaxLengthFunc:  o.MaxLengthFunc,
		ValueFunc:      o.ValueFunc,
	}
	if placeholderDyn {
		opts.PlaceholderFunc = readPlaceholder
	} else {
		opts.Placeholder = o.Placeholder
	}
	if hideIconDyn {
		opts.IconFunc = func() *ui.SVG {
			if readHideIcon() {
				return nil
			}
			return icons.Search()
		}
	} else if !o.HideIcon {
		opts.Icon = icons.Search()
	}

	hub := overlay.NewInputHub()
	var ctxRef *inputSlotCtx

	clearQuery := func(expectedGen uint64, fromKey bool) {
		if ctxRef == nil {
			return
		}
		if expectedGen != 0 && ctxRef.ownerGen.Peek() != expectedGen {
			return
		}
		if ctxRef.disabled.Peek() || ctxRef.probe.Peek() || ctxRef.readOnly.Peek() {
			return
		}
		ed := ctxRef.editorRef()
		if fromKey {
			if ed == nil || !mount.FocusedEnabled(ed.Element, ctxRef.probe) {
				return
			}
		} else {
			ui.Flush()
			if ctxRef.disabled.Peek() || ctxRef.probe.Peek() || ctxRef.readOnly.Peek() {
				return
			}
		}
		sig := ui.Untrack(ctxRef.readValue)
		if sig == nil || sig.Peek() == "" {
			return
		}
		sig.Set("")
		if o.OnClear != nil {
			o.OnClear()
		}
		if ed != nil && ed.Valid() {
			ed.Focus()
		}
	}

	_, editor := inputControl(value, opts, inputControlCfg{
		pill: readPill,
		hub:  hub,
		onEditor: func(ed *ui.TextInputElement) {
			ed.Search()
			keys := overlay.TrackPreedit(ed, hub)
			var cancelEsc func()
			ui.OnCleanup(func() {
				if cancelEsc != nil {
					cancelEsc()
					cancelEsc = nil
				}
			})
			canEscMemo := ui.NewMemo(func() bool {
				if ctxRef == nil {
					return false
				}
				if readDisableEsc() || ctxRef.disabled.Get() || ctxRef.readOnly.Get() {
					return false
				}
				sig := ctxRef.readValue()
				return sig != nil && sig.Get() != ""
			})
			ui.Watch(canEscMemo.Get, func(on, _ bool) {
				if cancelEsc != nil {
					cancelEsc()
					cancelEsc = nil
				}
				if on && ed.Valid() {
					cancelEsc = keys.OnShortcut(ed.Element, 0, ui.KeyEscape, func() {
						if ctxRef != nil {
							clearQuery(ctxRef.ownerGen.Peek(), true)
						}
					})
				}
			})
		},
		before: func(ctx *inputSlotCtx) {
			ctxRef = ctx
		},
		after: func(ctx *inputSlotCtx) {
			ctxRef = ctx
			canClearMemo := ui.NewMemo(func() bool {
				if ctx.disabled.Get() || ctx.readOnly.Get() {
					return false
				}
				sig := ctx.readValue()
				return sig != nil && sig.Get() != ""
			})
			ui.Show(canClearMemo, func() {
				clearBtn := button.IconButton(clearLabelFn, icons.X(), button.Style{
					Variant:          button.Quiet,
					Size:             button.Mini,
					Pill:             ui.Untrack(readPill),
					DisabledFunc:     ctx.ownDisabled,
					ReduceMotionFunc: reduced.Get,
				}).DimDisabled(false).Style(
					s.Margin(s.Pad(0, 3, 0, 2).Logical()),
					s.BorderWidth(0),
					s.BorderColor(s.Transparent),
					s.Dynamic(func() s.Attr {
						var attrs []s.Attr
						if ctx.size() == button.Mini {
							attrs = append(attrs, s.Width(16), s.Height(16))
						}
						if readPill() {
							attrs = append(attrs, s.Radius(ctx.tokens.Get().Radius.Pill))
						}
						return s.Of(attrs...)
					}),
				)
				guard := attachPressReleaseGuard(clearBtn, ctx.ownerGen.Peek, ctx.probe, func() bool {
					return ui.Untrack(ctx.ownDisabled) || ctx.probe.Peek() || ctx.readOnly.Peek()
				})
				ui.Watch(ctx.ownerGen.Get, func(_, _ uint64) {
					guard.Invalidate()
				})
				clearBtn.OnClick(func() {
					if !guard.AllowClick() {
						return
					}
					clearQuery(ctx.ownerGen.Peek(), false)
				})
			})
		},
	})

	return editor
}
