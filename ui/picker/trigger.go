package picker

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The field owns the surface and focus outline across the trigger, clear
// action and disclosure. Pressing any part leaves the value at its full size.
func selectTrigger(ro *resolvedSelectOpts, writable bool, open *ui.Signal[bool], popup ui.Popup, tokens ui.Reader[*theme.Tokens], content func()) ui.Element {
	opts := button.Options{
		Style:   button.Style{Variant: button.Quiet},
		Content: content,
	}
	var trigger ui.Element
	if ro.label != nil {
		trigger = button.Button(ro.label, opts)
	} else {
		trigger = button.Button("", opts)
	}
	trigger.Role(ui.RolePopUpButton).HasPopup(popup).Expanded(open)
	if !writable {
		trigger.Disabled(true)
	}
	if ro.invalid != nil || ro.errText != nil {
		trigger.Invalid(func() bool { return ro.isInvalid() })
	}
	if ro.loading != nil {
		trigger.Busy(ro.loading)
	}
	trigger.Style(
		s.MinWidth(0), s.Grow(1), s.Padding(0), s.Gap(0),
		s.FontWeight(s.Regular), s.BorderWidth(0),
		s.Background(s.Transparent),
		s.Hover(s.Background(s.Transparent)),
		s.Pressed(s.Background(s.Transparent)),
		s.Disabled(s.Background(s.Transparent)),
	)
	// Button refreshes its ring when the theme changes.
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	trigger.FocusRing(false)
	readers.WatchAny(func() any {
		return tokens.Get()
	}, func(_, prev any) {
		if prev == nil {
			return
		}
		if trigger.Valid() {
			trigger.FocusRing(false)
		}
		c.Post(func() {
			if alive && trigger.Valid() {
				trigger.FocusRing(false)
			}
		})
	})
	return trigger
}

func selectValueTrigger(ro *resolvedSelectOpts, writable bool, dis *pickerDisabled, open *ui.Signal[bool], tokens ui.Reader[*theme.Tokens], hasSelection ui.Reader[bool], value func() selectValueLabel) ui.Element {
	c := ui.Current()
	iconSz := float32(16)
	height := button.Medium.Height() - 2
	start, end := float32(12), float32(12)
	if ro.variant == SelectMinimal {
		iconSz = 14
		height, start, end = 24, 8, 6
		if ro.flushLeading {
			start = 0
		}
	}
	trigger := selectTrigger(ro, writable, open, ui.PopupListBox, tokens, func() {
		ui.Show(func() bool { return value().icon != nil }, func() {
			ui.Icon(func() *ui.SVG { return value().icon }).
				Style(s.Size(s.Px(iconSz), s.Px(iconSz)), s.NoShrink(true)).
				AccessHidden(true)
		})
		ui.Text(func() string {
			if !hasSelection.Get() {
				return ro.placeholderText(c)
			}
			return value().text
		}).Style(
			s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"),
			s.TextColor(func() s.Color {
				tok := tokens.Get()
				if !writable || dis.Get() {
					return tok.Disabled.Text
				}
				if !hasSelection.Get() {
					return tok.Text.Muted
				}
				return tok.Text.Primary
			}),
		).AccessHidden(true)
	})
	text := func() string { return value().text }
	fontSizeAttr := paintutil.BodySize(tokens)
	if ro.variant == SelectMinimal {
		fontSizeAttr = paintutil.LabelSize(tokens)
	}
	return trigger.Value(text).TooltipTruncated().Style(
		s.Height(height), s.PaddingStart(start), s.PaddingEnd(end), s.Gap(6),
		fontSizeAttr,
		s.TextColor(func() s.Color {
			tok := tokens.Get()
			if !writable || dis.Get() {
				return tok.Disabled.Text
			}
			return tok.Text.Primary
		}),
	)
}

func selectLabel(s *selectSnapshot, id string, missing map[string]string, popup bool) selectValueLabel {
	text, i := s.index.Label(id, missing, popup)
	v := selectValueLabel{text: text}
	if i >= 0 {
		v.icon = s.list[i].Icon
	}
	return v
}

func (s optionSnapshot[T]) option(id string) (T, bool) {
	if i, ok := s.index.Position(id, true); ok {
		return s.list[i], true
	}
	var none T
	return none, false
}

func selectRowChoice(choices *ui.Memo[*selectSnapshot], id string) func() SelectOption {
	return func() SelectOption {
		if choice, ok := choices.Get().option(id); ok {
			return choice
		}
		return SelectOption{ID: id, Disabled: true}
	}
}

// Each row subscribes only to its own membership, even when the host
// reorders a multi-selection without changing any checked state.
func selectionReader(single *ui.Signal[string], multiple *ui.Signal[[]string]) func(string) func() bool {
	if multiple != nil {
		var lookup pickercore.SelectedLookup
		selected := ui.NewMemoFunc(func() *pickercore.SelectedLookup {
			lookup.Reset(multiple.Get())
			return &lookup
		}, nil)
		return func(id string) func() bool {
			return ui.NewMemo(func() bool { return selected.Get().Contains(id) }).Get
		}
	}
	if single == nil {
		return func(string) func() bool { return readers.False }
	}
	selected := ui.NewSelector(single)
	return func(id string) func() bool {
		return func() bool { return selected.Is(id) }
	}
}

type selectSummary struct {
	value  selectValueLabel
	tagIDs []string
}

func sameSelectSummary(a, b *selectSummary) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.value == b.value && slices.Equal(a.tagIDs, b.tagIDs)
}

func newSelectSummary(
	single *ui.Signal[string],
	multiple *ui.Signal[[]string],
	snapMemo *ui.Memo[*selectSnapshot],
	ro *resolvedSelectOpts,
	removable bool,
	popupOpen *ui.Signal[bool],
) (*ui.Memo[*selectSummary], *ui.Memo[bool]) {
	hasSelection := ui.NewMemo(func() bool {
		return single != nil && single.Get() != "" || multiple != nil && len(multiple.Get()) > 0
	})
	summary := ui.NewMemoFunc(func() *selectSummary {
		if !hasSelection.Get() {
			// Only the closed single-choice popup can show an empty-ID icon.
			if single != nil && popupOpen != nil && !popupOpen.Get() {
				return &selectSummary{value: selectValueLabel{icon: selectLabel(snapMemo.Get(), "", nil, false).icon}}
			}
			return &selectSummary{}
		}
		snap := snapMemo.Get()
		missing := ro.readMissing()
		if single != nil {
			return &selectSummary{value: selectLabel(snap, single.Get(), missing, false)}
		}
		ids := multiple.Get()
		popup := popupOpen != nil && slices.Contains(ids, "") && popupOpen.Get()
		text, visible := snap.index.Summary(ids, missing, popup, removable)
		return &selectSummary{value: selectValueLabel{text: text}, tagIDs: visible}
	}, sameSelectSummary)
	return summary, hasSelection
}

func mountSelectedChips(summary *ui.Memo[*selectSummary], choices *ui.Memo[*selectSnapshot], ro *resolvedSelectOpts, tokens ui.Reader[*theme.Tokens], popup *popupSearchCtrl) {
	ids := ui.NewMemoFunc(func() []string { return summary.Get().tagIDs }, slices.Equal)
	chipH := float32(28)
	if ro.variant == SelectMinimal {
		chipH = 24
	}
	mount.ForStrings(ids.Get, func(id string) {
		read := func() selectValueLabel {
			open := id == "" && popup != nil && popup.openSig.Get()
			return selectLabel(choices.Get(), id, ro.readMissing(), open)
		}
		chip := tag.Tag(func() string { return read().text }, tag.Options{
			Icon: func() *ui.SVG { return read().icon },
		})
		chip.Style(s.MinHeight(chipH), s.Padding(0, 8))
		if popup != nil {
			bindPickerClickSource(chip, popup.dis, true, nil, func(src pickerClickSource) {
				popup.toggle.handle(chip, false, src)
			})
		}
		styleSelectChip(chip, tokens)
	})
}

type popupTriggerToggle struct {
	c         *ui.Context
	alive     func() bool
	openSig   *ui.Signal[bool]
	dis       *pickerDisabled
	trigger   func() ui.Element
	openPopup func(pickerClickSource)
	close     func()
	deferGen  uint64
}

func (t *popupTriggerToggle) cancelDeferred() {
	t.deferGen++
}

func (t *popupTriggerToggle) handle(el ui.Element, isDisclosure bool, src pickerClickSource) {
	if !t.alive() || t.dis.Peek() {
		return
	}
	t.deferGen++
	if t.openSig.Peek() {
		if isDisclosure && el.Valid() && ui.Untrack(el.Focused) {
			if trig := t.trigger(); trig.Valid() && !t.dis.Peek() {
				trig.Focus()
			}
		}
		t.close()
		return
	}
	trig := t.trigger()
	// A touch tap from a focused text input defers focus transfer until
	// pointerUp finishes; open in the following Post so the layer captures
	// the settled return target for both normal and KeepFocus containers.
	if src == clickTouch && el.Valid() && !ui.Untrack(el.Focused) &&
		(!trig.Valid() || !ui.Untrack(trig.Focused)) &&
		(t.c.FocusTakesText() || t.c.FocusSelectsText()) {
		gen := t.deferGen
		t.c.Post(func() {
			if !t.alive() || t.deferGen != gen || t.openSig.Peek() || t.dis.Peek() || t.dis.syncNow() {
				return
			}
			if isDisclosure && el.Valid() && ui.Untrack(el.Focused) {
				if tr := t.trigger(); tr.Valid() && !t.dis.Peek() {
					tr.Focus()
				}
			}
			t.openPopup(src)
		})
		return
	}
	if src == clickKeyboardOrAccess {
		if trig.Valid() && !ui.Untrack(trig.Focused) && !t.dis.Peek() {
			trig.Focus()
		}
	} else if isDisclosure && el.Valid() && ui.Untrack(el.Focused) {
		if trig.Valid() && !t.dis.Peek() {
			trig.Focus()
		}
	}
	t.openPopup(src)
}

func windowHasFocus(c *ui.Context) bool {
	if c == nil {
		return false
	}
	root := c.Root()
	return (root.Valid() && ui.Untrack(root.FocusWithin)) || c.FocusInOverlay()
}

func finishPopupReturnFocus(c *ui.Context, trigger ui.Element, dis *pickerDisabled) bool {
	if dis.syncNow() {
		return false
	}
	if !windowHasFocus(c) && trigger.Valid() {
		trigger.Focus()
		if dis.syncNow() {
			return false
		}
	}
	return c == nil || !c.WindowHidden().Peek()
}

func releasePopupFocus(c *ui.Context, ownsFocus bool) {
	if c == nil {
		return
	}
	root := c.Root()
	if !root.Valid() {
		return
	}
	if ownsFocus || (!ui.Untrack(root.FocusWithin) && !c.FocusInOverlay()) {
		root.Focusable().TabStop(false).Focus(ui.FocusOptions{PreventScroll: true})
	}
}
