package messagenav

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
)

// NavigatorState retains the unified rail and anchored directory. Pinned keeps
// the panel open across selections and outside presses; closing preserves the
// query and pin preference. Use one state per window and conversation.
type NavigatorState struct {
	Open, Pinned, IncludeReverted bool
	Rail, Directory               State
	trigger                       ui.Handle
	wasOpen                       bool
	returnFocus                   bool
}

type navigatorMount struct{ state *NavigatorState }

// Close dismisses the panel when its original trigger unmounts.
func (m *navigatorMount) Close() error {
	m.state.Open, m.state.wasOpen, m.state.returnFocus = false, false, false
	return nil
}

// NavigatorOptions configures the compact conversation navigator. TotalTurns
// and SavedTurns are independent host facts; negative means unknown. Refresh,
// loading, failure and latest-source navigation remain with the host.
// Width and PanelHeight bound the popup, defaulting to 380 and 500 DIPs.
type NavigatorOptions struct {
	Options
	Width, PanelHeight      float32
	TotalTurns, SavedTurns  int
	Incomplete, Refreshing  bool
	Error                   string
	OnRefresh, OnLatest     func()
	OnIncludeRevertedChange func(bool)
}

// Navigator combines a top directory trigger, wave rail and one searchable,
// numbered source panel. An unpinned selection closes it; a pinned selection
// keeps it available beside the reader. Escape closes and returns trigger focus.
// Native anchored overlay geometry handles window-edge flipping and clamping.
func Navigator(c *ui.Context, s *NavigatorState, entries []Entry, o NavigatorOptions) ui.Element {
	text := func(key string) string { return i18n.Text(c, "messageNav"+key, nil) }
	label := o.Label
	if label == "" {
		label = text("Title")
	}
	shown := make([]Entry, 0, len(entries))
	indexed := 0
	for _, e := range entries {
		if !e.Reverted && e.Kind == Turn {
			indexed++
		}
		if !e.Reverted || s.IncludeReverted {
			shown = append(shown, e)
		}
	}
	railWidth, _ := railDimensions(c)
	root := ui.Column(c).Width(railWidth).Shrink(0).Gap(6).AlignItems(ui.Center).Role(ui.RoleNavigation).Label(label)
	ui.Local(root, "navigator-mount", func() navigatorMount { return navigatorMount{s} })
	var anchor ui.Element
	root.Children(func() {
		triggerOptions := button.ButtonOptions{Icon: icons.ListTree(), Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: o.ReducedMotion}}
		triggerSize := float32(32)
		if c.Preferences().Pointer == ui.PointerCoarse {
			triggerSize = 44
		}
		anchor = button.StyleButton(c, ui.Button(c.Key("directory-trigger"), ""), triggerOptions.Style).Label(text("Open")).Bind(&s.trigger).Size(triggerSize, triggerSize).HasPopup(ui.PopupDialog).Expanded(s.Open)
		anchor.Justify(ui.Start).Padding(0, railInset-(railWidth-triggerSize)/2)
		anchor.TextColor(c.Theme().TextMuted)
		if s.Open || anchor.Hovered() {
			anchor.TextColor(c.Theme().Text)
		}
		button.RenderContent(c, anchor, text("Open"), triggerOptions)
		if !s.Open {
			anchor.Tooltip(text("Open"))
		}
		anchor.OnClick(func() { s.Open = !s.Open })
		railOptions := o.Options
		railOptions.Label = label
		if s.Open {
			s.Rail.preview = false
		}
		Rail(c.Key("rail"), &s.Rail, shown, railOptions)
	})
	if c.WindowHidden() {
		s.Open = false
	}
	if !s.Open {
		if s.returnFocus {
			s.trigger.Focus(c)
			s.returnFocus = false
		}
		s.wasOpen = false
		return root
	}
	opening := !s.wasOpen
	s.wasOpen = true
	closePanel := func(focus bool) {
		s.Open = false
		if focus {
			s.returnFocus = true
			s.trigger.Focus(c)
		}
	}
	w, h := c.Size()
	width, height := o.Width, o.PanelHeight
	if width <= 0 {
		width = 380
	}
	if height <= 0 {
		height = 500
	}
	width = min(width, max(1, w-24))
	height = min(height, max(120, h-24))
	ui.Overlay(c.Key("directory-overlay"), func() {
		// PopoverBase always dismisses outside presses. The same native overlay,
		// anchor and dismissal primitives let a pinned directory remain nonmodal.
		panel := ui.Column(c.Key("directory-panel")).Width(width).Height(height).MinWidth(0).Padding(0).Gap(0).Role(ui.RolePopup).Label(label).AttachTo(anchor, ui.AnchorTopEnd, ui.AnchorTopStart).MarginStart(10).AttachEdgeMargin(12).OnClick(func() {})
		bounds := anchor.Bounds()
		if bounds.X+bounds.W+10+width > w-12 && bounds.X-10-width < 12 {
			// Native placement flips beside an anchor but only slides along it.
			// An aligned attachment allows narrow windows to slide fully inside.
			panel.AttachTo(anchor, ui.AnchorTopStart, ui.AnchorTopStart).MarginStart(0)
		}
		surface.StyleFloating(c, panel, nil).Border(1, c.Theme().Border).Radius(10)
		transition := ui.ElementTransition{Duration: 150 * time.Millisecond, ExitDuration: 90 * time.Millisecond, Ease: ui.CubicBezier(.23, 1, .32, 1), Enter: &ui.Motion{Opacity: 0, Scale: .985}, Exit: &ui.Motion{Opacity: 0}}
		if o.ReducedMotion || c.Preferences().ReduceMotion {
			transition.Duration = -1
			transition.ExitDuration = -1
		}
		panel.Transition(transition)
		panel.Children(func() {
			ui.Row(c.Key("header")).FillWidth().Height(44).Shrink(0).Padding(8, 12).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, label).FontSize(13).FontWeight(600).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
				style := button.ButtonStyle{Variant: button.Quiet, Size: button.Small, ReduceMotion: o.ReducedMotion}
				if o.OnRefresh != nil {
					button.IconButton(c.Key("refresh"), text("Refresh"), icons.RefreshCw(), style).Size(24, 24).Busy(o.Refreshing).Disabled(o.Refreshing).OnClick(o.OnRefresh)
				}
				button.ToggleButton(c.Key("pin"), &s.Pinned, text("Pin"), button.ButtonOptions{Icon: icons.Pin(), Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: o.ReducedMotion}}).Size(24, 24)
				button.IconButton(c.Key("close"), text("Close"), icons.X(), style).Size(24, 24).OnClick(func() { closePanel(true) })
			})
			summary := i18n.Text(c, "messageNavIndex", map[string]any{"indexed": indexed, "total": o.TotalTurns, "saved": o.SavedTurns})
			if o.TotalTurns < 0 || o.SavedTurns < 0 {
				summary = i18n.Text(c, "messageNavIndexed", map[string]any{"indexed": indexed})
			}
			if o.Incomplete {
				summary = i18n.Text(c, "messageNavPartialIndex", map[string]any{"indexed": indexed})
			}
			if o.Refreshing {
				summary = text("Refreshing")
			}
			if o.Error != "" {
				summary = o.Error
			}
			directoryOptions := DirectoryOptions{Options: o.Options, Search: true, Numbered: true, Summary: summary}
			directoryOptions.OnDismiss = func() { closePanel(true) }
			directoryOptions.Label = label
			directoryOptions.OnNavigate = func(id string) {
				if o.OnNavigate != nil {
					o.OnNavigate(id)
				}
				if !s.Pinned {
					closePanel(true)
				}
			}
			ui.Column(c.Key("directory-body")).FillWidth().Grow(1).MinHeight(0).Padding(0, 12, 8).Clip().Children(func() {
				Directory(c.Key("source-directory"), &s.Directory, shown, directoryOptions).FillHeight().MinHeight(0)
				if opening {
					s.Directory.input.Focus(c)
				}
			})
			ui.Column(c.Key("footer")).FillWidth().Shrink(0).Padding(8, 12).Gap(6).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border.Alpha(.6)).Children(func() {
				checkbox.Checkbox(c.Key("reverted"), &s.IncludeReverted, checkbox.CheckboxOptions{Label: text("IncludeReverted")}).OnChange(func() {
					if o.OnIncludeRevertedChange != nil {
						o.OnIncludeRevertedChange(s.IncludeReverted)
					}
				})
				latest := button.StyleButton(c, ui.Button(c.Key("latest"), ""), button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: o.OnLatest == nil, ReduceMotion: o.ReducedMotion}).FillWidth().Label(text("Latest")).Justify(ui.Start).Padding(0, 8).Gap(8)
				latest.Children(func() {
					ui.Icon(c, icons.ArrowDown()).Size(14, 14).Shrink(0).AccessHidden(true)
					ui.Text(c, text("Latest")).FontSize(13).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
					ui.Icon(c, icons.ArrowRight()).Size(14, 14).Shrink(0).AccessHidden(true)
				})
				latest.OnClick(func() {
					if o.OnLatest != nil {
						o.OnLatest()
					}
					if !s.Pinned {
						closePanel(true)
					}
				})
			})
		})
		if panel.OverlayShortcut(0, ui.KeyEscape) {
			closePanel(true)
		} else if !s.Pinned && panel.PressedOutside() {
			closePanel(false)
		}
	})
	return root
}
