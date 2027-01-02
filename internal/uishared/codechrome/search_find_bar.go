package codechrome

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SearchFindBarOptions configures a standalone in-document search bar with a
// query field, tabular match counter, and previous/next/close actions.
type SearchFindBarOptions struct {
	// Query binds the search text input. When nil, a local empty signal is used.
	Query *ui.Signal[string]
	// CaptureStep checks whether a pending navigation still targets the same search.
	CaptureStep func() func() bool
	// Count returns the total number of matches.
	Count func() int
	// Active returns the 1-based active match index (0 when no match is active).
	Active func() int
	// NoMatches optionally replaces the counter for a nonempty query with no results.
	NoMatches prop.Text
	// Busy optionally reports whether search indexing is in progress, disabling
	// previous/next navigation while active.
	Busy prop.Bool
	// Label optionally overrides the query input accessible label.
	Label prop.Text
	// AutoFocus focuses the query input upon mount.
	AutoFocus bool
	// OnNext steps to the next match (invoked on Enter or the next button).
	OnNext func()
	// OnPrev steps to the previous match (invoked on Shift+Enter or previous button).
	OnPrev func()
	// OnEscape overrides OnClose for a fresh Escape press.
	OnEscape func()
	// OnClose dismisses the search bar on Escape or a close button click.
	OnClose func()
	// OnFieldMount optionally receives the mounted text input element.
	OnFieldMount func(*ui.TextInputElement)
}

// SearchFindBar builds the shared in-document find bar surface with IME-aware
// Enter/Shift+Enter/Escape navigation and tabular match count reporting.
func SearchFindBar(o SearchFindBarOptions) ui.Element {
	c := ui.Current()
	winHidden := c.WindowHidden()
	tokens := theme.TokensOf()
	query := o.Query
	if query == nil {
		query = ui.NewSignal("")
	}
	countFn := o.Count
	if countFn == nil {
		countFn = func() int { return 0 }
	}
	activeFn := o.Active
	if activeFn == nil {
		activeFn = func() int { return 0 }
	}

	inputHub := overlay.NewInputHub()
	alive := true
	var field *ui.TextInputElement
	ui.OnCleanup(func() {
		alive = false
		if field != nil && field.Valid() {
			field.SetTextSelection(0, 0)
		}
	})

	queryLabel := i18n.Live(c, "codeBlockQuery")
	if o.Label != nil {
		customLabel := o.Label
		queryLabel = func() string {
			if v := customLabel(); v != "" {
				return v
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "codeBlockQuery", nil)
		}
	}

	navDisabled := func() bool {
		return countFn() <= 0 || prop.ReadBool(o.Busy)
	}

	smallIcon := func(key string, glyph *ui.SVG) ui.Element {
		return button.IconButton(
			i18n.Live(c, key),
			glyph,
			button.Style{Variant: button.Quiet, Size: button.Small},
		).Style(s.Width(24), s.Height(24)).KeepFocus()
	}

	panel := findSurface(ui.Column()).Style(s.Width(s.Fill))
	panel.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4), s.Align(s.Center)).Children(func() {
			querySlot := ui.Column().Style(s.Grow(1), s.MinWidth(0))
			mount.ObserveInput(querySlot, func(ev ui.InputEvent) {
				inputHub.Dispatch(ev)
			})
			querySlot.Children(func() {
				field = input.Input(query, input.Options{
					Size:  theme.ControlSmall,
					Label: queryLabel,
				})
				field.Style(
					s.Grow(1),
					s.Padding(0, 6),
					paintutil.LabelSize(tokens),
				)
			})
			preedit := overlay.TrackPreedit(field, inputHub)
			if o.OnFieldMount != nil {
				o.OnFieldMount(field)
			}
			if field != nil && field.Valid() {
				field.OnKey(func(k ui.KeyEvent) bool {
					if !alive {
						return false
					}
					if winHidden.Peek() {
						return true
					}
					composing := preedit.Marked() || ui.Untrack(field.Composing)
					if k.Key == ui.KeyEscape && k.Mods == 0 {
						if composing || k.Repeat {
							return true
						}
						if o.OnEscape != nil {
							o.OnEscape()
						} else if o.OnClose != nil {
							o.OnClose()
						}
						return true
					}
					if k.Key == ui.KeyEnter && (k.Mods == 0 || k.Mods == ui.Shift) {
						if composing {
							return true
						}
						if ui.Untrack(navDisabled) {
							return true
						}
						if k.Mods == ui.Shift {
							if o.OnPrev != nil {
								o.OnPrev()
							}
						} else if o.OnNext != nil {
							o.OnNext()
						}
						return true
					}
					return false
				})
				mount.IgnoreInheritedRepeat(field.Element)
				if o.AutoFocus && alive && !winHidden.Peek() {
					field.Focus()
				}
			}

			closeBtn := smallIcon("codeBlockCloseFind", icons.X())
			mount.BindAvailableClick(closeBtn, func() bool { return winHidden.Get() || !alive }, func() {
				if o.OnClose != nil {
					o.OnClose()
				}
			})
		})

		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(2), s.Align(s.Center)).Children(func() {
			statusText := ui.NewMemo(func() string {
				count := countFn()
				if count == 0 && o.NoMatches != nil && query.Get() != "" && !prop.ReadBool(o.Busy) {
					return o.NoMatches()
				}
				return fmt.Sprintf("%d/%d", activeFn(), count)
			})
			ui.Text(statusText).
				Role(ui.RoleStatus).
				Label(statusText).
				Style(
					s.Grow(1),
					s.FontFeatures("tnum"),
					paintutil.Caption(tokens),
				)

			var hideEpoch uint64
			ui.Watch(winHidden.Get, func(hidden, _ bool) {
				if hidden {
					hideEpoch++
				}
			})
			captureStep := func() func() bool {
				if !alive || winHidden.Peek() {
					return func() bool { return false }
				}
				epoch := hideEpoch
				var checkTarget func() bool
				if o.CaptureStep != nil {
					checkTarget = o.CaptureStep()
				}
				return func() bool {
					return alive && !winHidden.Peek() && hideEpoch == epoch && (checkTarget == nil || checkTarget())
				}
			}
			stepButton := func(key string, glyph *ui.SVG, run func()) {
				btn := smallIcon(key, glyph)
				ui.Watch(navDisabled, func(off, _ bool) {
					if off && alive && !winHidden.Peek() && ui.Untrack(btn.Focused) && field != nil && field.Valid() {
						field.Focus(ui.FocusOptions{PreventScroll: true})
					}
				})
				btn.Disabled(navDisabled)
				blocked := mount.GuardTargetRelease(btn, captureStep)
				btn.OnClick(func() {
					if !blocked() && alive && !winHidden.Peek() && !ui.Untrack(navDisabled) && run != nil {
						run()
					}
				})
			}
			stepButton("codeBlockPrevious", icons.ArrowUp(), o.OnPrev)
			stepButton("codeBlockNext", icons.ArrowDown(), o.OnNext)
		})
	})
	return panel
}
