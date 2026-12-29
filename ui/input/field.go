package input

import (
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type fieldRowEntry struct {
	editor ui.Element
	attach func(*ui.Memo[bool])
	next   *fieldRowEntry
}

type fieldRowScope struct {
	c       *ui.Context
	entries *fieldRowEntry
	prev    *fieldRowScope
}

var (
	bindFieldRowEntry func(*ui.Context, ui.Reader[bool], bool) (ui.Reader[bool], func(ui.Element))
	fieldRowMu        sync.Mutex
	fieldRowHead      *fieldRowScope
)

func pushFieldRowScope(sc *fieldRowScope) func() {
	if sc == nil || sc.c == nil {
		return func() {}
	}
	fieldRowMu.Lock()
	bindFieldRowEntry = resolveFieldRowEntry
	sc.prev = fieldRowHead
	fieldRowHead = sc
	fieldRowMu.Unlock()
	return func() {
		fieldRowMu.Lock()
		for cur := &fieldRowHead; *cur != nil; cur = &(*cur).prev {
			if *cur == sc {
				*cur = sc.prev
				sc.prev = nil
				break
			}
		}
		fieldRowMu.Unlock()
	}
}

func resolveFieldRowEntry(c *ui.Context, own ui.Reader[bool], hasOwn bool) (ui.Reader[bool], func(ui.Element)) {
	if c == nil {
		return own, nil
	}
	fieldRowMu.Lock()
	var sc *fieldRowScope
	for cur := fieldRowHead; cur != nil; cur = cur.prev {
		if cur.c == c {
			sc = cur
			break
		}
	}
	fieldRowMu.Unlock()
	if sc == nil {
		return own, nil
	}
	var rowSrc *ui.Memo[bool]
	rowAttached := ui.NewSignal(false).OwnedWrite()
	merged := ui.NewMemo(func() bool {
		if hasOwn && own.Get() {
			return true
		}
		return rowAttached.Get() && rowSrc != nil && rowSrc.Get()
	})
	register := func(ed ui.Element) {
		sc.entries = &fieldRowEntry{
			editor: ed,
			attach: func(src *ui.Memo[bool]) {
				rowSrc = src
				rowAttached.Set(true)
				if !hasOwn && ed.Valid() {
					ed.Invalid(merged.Get)
				}
			},
			next: sc.entries,
		}
	}
	return merged, register
}

// FieldOptions describes one labelled control. Stacked and FullWidth always
// place the label above the control. Otherwise the label and control share a
// line when 220 DIP for the label, 160 DIP for the control and the gap fit.
// Help and Error are read with the control.
type FieldOptions struct {
	// Label sets the visible caption associated with the control via LabelledBy.
	Label prop.Text
	// Help supplies optional supporting text bound to the control via DescribedBy.
	Help prop.Text
	// Error supplies optional validation error text bound via ErrorMessage; non-empty text marks the control invalid.
	Error prop.Text
	// Stacked always places the label above the control instead of sharing a horizontal row.
	Stacked bool
	// FullWidth stacks the label above a full-width control, matching Stacked.
	FullWidth bool
}

// SettingRow builds a labelled control with shared spacing and associated help
// and error text. build must return the actual focusable control or choice
// group; it is called once on mount.
func SettingRow(o FieldOptions, build func() ui.Element) ui.Element {
	const labelWidth, controlBasis = 220, 160

	vertical := o.Stacked || o.FullWidth
	pick := func(v, h s.Attr) s.Attr {
		if vertical {
			return v
		}
		return h
	}

	row := ui.Box().Style(pick(
		s.Of(s.Direction(s.Vertical), s.Align(s.Stretch), s.Gap(theme.SpaceInline), s.Wrap(false)),
		s.Of(s.Direction(s.Horizontal), s.Align(s.Start), s.MinWidth(0), s.Wrap(true),
			s.GapX(theme.SpaceControl), s.GapY(theme.SpaceInline)),
	))
	tokens := paintutil.ObserveTheme(row)
	row.Children(func() {
		var caption ui.Element
		if o.Label != nil {
			caption = ui.Text(o.Label)
		} else {
			caption = ui.Text("")
		}
		caption.Style(s.FontWeight(s.Medium), s.LineHeight(1.5),
			pick(s.Attr{}, s.Of(s.Width(labelWidth), s.MaxWidth(s.Percent(100)), s.NoShrink(true), s.Padding(8, 0))))
		// Reserve a usable width before wrapping, then grow across the row.
		field := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceMicro),
			pick(s.Attr{}, s.Of(s.Basis(controlBasis), s.MaxWidth(s.Percent(100)))))

		field.Children(func() {
			var rowScope *fieldRowScope
			if o.Error != nil {
				rowScope = &fieldRowScope{c: ui.Current()}
			}
			var control ui.Element
			if build != nil {
				func() {
					pop := pushFieldRowScope(rowScope)
					defer pop()
					control = build()
				}()
			}
			if control.Valid() {
				control.LabelledBy(caption)
			}

			if o.Error != nil {
				errFn, _, _ := readers.InitialString("", o.Error)
				hasErr := ui.NewMemo(func() bool { return errFn() != "" })
				errText := ui.Text(errFn).Hidden(func() bool { return !hasErr.Get() }).
					Style(paintutil.DangerCaption(tokens), s.LineHeight(1.55))
				if control.Valid() {
					control.ErrorMessage(errText)
					matched := false
					if rowScope != nil {
						for entry := rowScope.entries; entry != nil; entry = entry.next {
							if entry.editor == control {
								entry.attach(hasErr)
								matched = true
								break
							}
						}
					}
					if !matched {
						control.Invalid(hasErr.Get)
						control.Style(s.Dynamic(func() s.Attr {
							if !hasErr.Get() {
								return s.Attr{}
							}
							return s.BorderColor(tokens.Get().Status.Danger.Mark)
						}))
						readers.WatchAny(func() any {
							tok := tokens.Get()
							if hasErr.Get() {
								return tok.Focus.InvalidRing
							}
							return tok.Focus.Ring
						}, func(next, _ any) {
							if control.Valid() {
								control.FocusRingColor(next.(s.Color))
							}
						})
					}
				}
			}
			if o.Help != nil {
				helpFn, _, _ := readers.InitialString("", o.Help)
				text := ui.Text(helpFn).Hidden(func() bool { return helpFn() == "" }).
					Style(paintutil.CaptionSize(tokens), s.LineHeight(1.55), paintutil.MutedText(tokens))
				if control.Valid() {
					control.DescribedBy(text)
				}
			}
		})
	})

	return row
}

// SettingsGroup supplies the common surface and four-sided padding for a local
// group of settings. It has no navigation, persistence or page ownership.
func SettingsGroup[S1, S2 ui.StringValue](title S1, description S2, build func()) ui.Element {
	return mountSettingsGroup(groupLabelFor(title), groupLabelFor(description), build)
}

func mountSettingsGroup(title, description groupLabel, build func()) ui.Element {
	root := ui.Column().Style(s.Gap(theme.SpaceControl))
	tokens := paintutil.ObserveTheme(root)
	root.Children(func() {
		title.element().Style(s.FontSize(func() float32 { return tokens.Get().Typography.Section }), s.FontWeight(s.Semibold))
		if description.dynamic || description.read() != "" {
			description.optional().Style(s.LineHeight(1.55), paintutil.MutedText(tokens))
		}

		panel := ui.Column().Style(
			s.Padding(20),
			s.Gap(theme.SpaceSection),
			paintutil.CardRadius(tokens),
			paintutil.SurfaceBase(tokens),
		)
		borderCanvas, _ := paintutil.PassiveCanvas(panel, paintutil.CanvasStyle)
		borderTokens := paintutil.Bind(tokens.Get, borderCanvas)
		if borderCanvas.Valid() {
			borderCanvas.DrawOver(func(p *ui.Painter, r ui.Rect) {
				tok := paintutil.PaintTokens(borderTokens(), p.Theme())
				if edge := themerecipe.GroupEdge(tok); edge.Width > 0 {
					p.Border(r, edge.Color, edge.Width, tok.Radius.Card)
				}
			})
		}
		if build != nil {
			panel.Children(build)
		}
	})

	return root
}

// FieldElement constrains native controls accepted by StyleInput and StyleFace.
type FieldElement interface {
	ui.Element | *ui.TextInputElement | *ui.TextAreaElement
}

func unwrapFieldElement(el any) ui.Element {
	switch x := el.(type) {
	case ui.Element:
		return x
	case *ui.TextInputElement:
		if x == nil {
			return ui.Element{}
		}
		return x.Element
	case *ui.TextAreaElement:
		if x == nil {
			return ui.Element{}
		}
		return x.Element
	default:
		return ui.Element{}
	}
}

// StyleInput gives a native TextInput, TextArea or Select the shared field face
// at standard Medium control height. It paints FieldSurface when editable and
// native Disabled surface and border colors when disabled, without changing
// editing, submission, focus, disabled or read-only policy. Because MyGo's
// native ReadOnly binding cannot be observed here, callers binding read-only
// state should chain a reactive Style returning s.Background(tok.Surface.Inset)
// while read-only and an empty s.Attr{} when editable so native disabled styling
// still takes precedence. Call before attaching overrides.
func StyleInput[E FieldElement](el E) E {
	mountStyleFace(unwrapFieldElement(el), true)
	return el
}

// StyleFace applies shared field width, padding, surface, border and typography
// without imposing height or changing native editing, focus or read-only policy.
// Like StyleInput, it paints FieldSurface when editable and native Disabled
// chrome when disabled; callers with a read-only signal should override the
// background to Surface.Inset while read-only.
func StyleFace[E FieldElement](el E) E {
	mountStyleFace(unwrapFieldElement(el), false)
	return el
}

func mountStyleFace(raw ui.Element, standardHeight bool) {
	if !raw.Valid() {
		return
	}
	tokens := paintutil.ObserveTheme(raw)
	raw.DimDisabled(false).Style(
		s.MinWidth(0),
		s.Width(s.Fill),
		s.Padding(8, 12),
		s.Background(func() s.Color { return tokens.Get().FieldSurface() }),
		s.BorderWidth(theme.BorderWidthBase),
		s.BorderColor(func() s.Color { return tokens.Get().Border.Control }),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Disabled(
				s.Background(tok.Disabled.Surface),
				s.BorderColor(tok.Disabled.Border),
			)
		}),
		paintutil.ControlRadius(tokens),
		paintutil.BodySize(tokens),
		paintutil.EditorInk(tokens),
	)
	readers.WatchAny(func() any { return tokens.Get() }, func(next, _ any) {
		if tok, _ := next.(*theme.Tokens); raw.Valid() && tok != nil {
			focusW := max(tok.Focus.Width, theme.BorderWidthStrong)
			raw.FocusRingColor(tok.Focus.Ring).FocusRingOffset(-focusW)
		}
	})
	if standardHeight {
		raw.Style(s.Height(button.Medium.Height()))
	}
}

// SecretIntent distinguishes leaving a saved secret alone, replacing it with
// a local new value, and explicitly removing it. Never load the saved value.
type SecretIntent int

const (
	// KeepSecret leaves the saved secret unchanged (empty input means unchanged, not removal).
	KeepSecret SecretIntent = iota
	// ReplaceSecret replaces the saved secret with SecretEdit.NewValue.
	ReplaceSecret
	// RemoveSecret explicitly removes the saved secret.
	RemoveSecret
)

// SecretEdit holds only a local new secret and explicit removal intent.
// Failed/unknown results must leave this model alone. Clear takes precedence;
// the draft stays available if removal is unchecked. On confirmed completion
// the caller clears NewValue and replaces the input instance to discard undo
// history. Never log this struct, its field or a replacement payload.
type SecretEdit struct {
	// NewValue holds the caller's unsaved replacement secret draft when non-empty.
	NewValue string
	// Clear explicitly requests removing the saved secret and takes precedence over NewValue.
	Clear bool
}

// Intent returns the edit's meaning without reading any saved credential.
func (s SecretEdit) Intent() SecretIntent {
	switch inputcore.ClassifySecretEdit(s.NewValue, s.Clear) {
	case inputcore.SecretRemove:
		return RemoveSecret
	case inputcore.SecretReplace:
		return ReplaceSecret
	default:
		return KeepSecret
	}
}
