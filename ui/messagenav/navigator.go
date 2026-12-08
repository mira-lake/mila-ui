package messagenav

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var directoryEnterAnim = ui.Animation{Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: .04}}

// NavigatorPrefs stores persistent user preferences for Navigator:
// pinned panel mode and reverted-turn inclusion. Its zero value marshals to "{}".
type NavigatorPrefs struct {
	Pinned          bool `json:"pinned,omitempty"`
	IncludeReverted bool `json:"include_reverted,omitempty"`
}

// NavigatorState retains the unified rail and anchored directory. Closing
// preserves the query and preferences. Use one state per window and conversation.
type NavigatorState struct {
	Open            bool
	Rail, Directory State
	fallbackPrefs   NavigatorPrefs
	trigger         ui.Handle
	wasOpen         bool
	returnFocus     bool
	history         []Entry
}

func (s *NavigatorState) retire() {
	s.Open, s.wasOpen, s.returnFocus = false, false, false
	s.history = nil
	s.Rail.resetPreview()
	s.Directory.centerActive = false
	s.Directory.directory = directoryProjection{}
}

// NavigatorOptions configures the compact conversation navigator. TotalTurns
// and SavedTurns are independent host facts; negative means unknown. Refresh,
// loading, failure and latest-source navigation remain with the host.
// Prefs supplies persistent user preferences (pinned mode and reverted-turn
// inclusion); when nil, NavigatorState retains local fallback preferences.
// OnPrefsChange fires only when a user action toggles Pinned or IncludeReverted.
// Width and PanelHeight bound the popup, defaulting to 380 and 500 DIPs.
type NavigatorOptions struct {
	Options
	Width, PanelHeight     float32
	TotalTurns, SavedTurns int
	Incomplete, Refreshing bool
	Error                  string
	Prefs                  *NavigatorPrefs
	OnPrefsChange          func(NavigatorPrefs)
	OnRefresh, OnLatest    func()
}

// Navigator combines a top directory trigger, wave rail and one searchable,
// numbered source panel. An unpinned selection closes it; a pinned selection
// keeps it available beside the reader. Escape closes and returns trigger focus.
// Native anchored overlay geometry handles window-edge flipping and clamping.
func Navigator(c *ui.Context, s *NavigatorState, entries []Entry, o NavigatorOptions) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	text := func(key string) string { return i18n.Text(c, "messageNav"+key, nil) }
	label := o.Label
	if label == "" {
		label = text("Title")
	}
	prefs := o.Prefs
	if prefs == nil {
		prefs = &s.fallbackPrefs
	}
	shown, indexed := s.sources(entries, prefs.IncludeReverted)
	railWidth, _, _ := railDimensions(c)
	coarse := c.Preferences().Pointer == ui.PointerCoarse
	gap := float32(6)
	if coarse {
		gap = 4
	}
	tok := theme.TokensOf(c)
	root := ui.Column(c).Width(railWidth).Shrink(0).Gap(gap).AlignItems(ui.Start).Role(ui.RoleNavigation).Label(label)
	mount.Bind(c, root, "navigator-mount", s, (*NavigatorState).retire)
	dismiss := func() {
		s.Open = false
		s.returnFocus = true
		s.trigger.Focus(c)
	}
	var anchor ui.Element
	var available func() bool
	openAtBuild := s.Open
	root.Children(func() {
		triggerStyle := button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: o.ReduceMotion}
		triggerLabel := text("Open")
		triggerIcon := icons.ListTree()
		triggerSize := float32(28)
		if coarse {
			triggerSize = 44
		}
		c.Key("directory-trigger")
		if c.Direction() == ui.RightToLeft {
			anchor = button.StyleButton(c, ui.ButtonBase(c), triggerStyle).Label(triggerLabel)
			iconSize := triggerStyle.Size.IconSize()
			anchor.Children(func() {
				ui.Box(c.Key("button-icon")).Size(iconSize, iconSize).Shrink(0).Center().AccessHidden(true).Children(func() {
					ui.Icon(c, triggerIcon).Size(iconSize, iconSize).Scale(-1, 1).AccessHidden(true)
				})
			})
			if !s.Open {
				anchor.Tooltip(triggerLabel)
			}
		} else if s.Open {
			anchor = button.Button(c, "", button.Options{Style: triggerStyle, Icon: triggerIcon}).Label(triggerLabel)
		} else {
			anchor = button.IconButton(c, triggerLabel, triggerIcon, triggerStyle)
		}
		anchor.Bind(&s.trigger).Size(triggerSize, triggerSize).Radius(tok.Radius.Control).HasPopup(ui.PopupDialog)
		available = overlay.WatchAnchor(c, anchor, &s.Open, s.retire)
		anchor.Expanded(s.Open)
		anchor.TextColor(tok.Text.Muted)
		if s.Open {
			anchor.TextColor(tok.Text.Primary)
			if tok.Mode == theme.AppearanceBlack {
				anchor.Background(tok.Selection.Surface).Border(1, tok.Selection.Border)
			} else if !anchor.Pressed() {
				anchor.Background(tok.Selection.Surface)
			}
		} else if anchor.Hovered() {
			anchor.TextColor(tok.Text.Primary)
		}
		anchor.OnClick(func() { s.Open = !s.Open })
		railOptions := o.Options
		railOptions.Label = label
		var dismissFromRail func()
		if s.Open {
			s.Rail.preview = false
			dismissFromRail = dismiss
		}
		rail(c.Key("rail"), &s.Rail, shown, railOptions, s.Open, dismissFromRail)
	})
	if openAtBuild && available == nil {
		return root
	}
	layer := overlay.Owner(c, directoryOverlayKey(root.ID()))
	if !s.Open {
		if s.returnFocus || (s.wasOpen && !c.WindowHidden() && layer.FocusWithin()) {
			s.trigger.Focus(c)
			s.returnFocus = false
		}
		s.wasOpen = false
		s.Directory.directory = directoryProjection{}
		return root
	}
	opening := !s.wasOpen
	s.wasOpen = true
	if opening {
		s.Directory.centerActive = true
	}
	// The window overlay lives outside the trigger's disabled subtree.
	// Check its anchor after native input, including for bound toggles.
	guard := func(action func()) func() {
		return func() {
			if available() {
				action()
			}
		}
	}
	closePanel := guard(dismiss)
	w, h := c.Size()
	width, height := o.Width, o.PanelHeight
	if width <= 0 {
		width = 380
	}
	if height <= 0 {
		height = 500
	}
	width = min(width, max(1, w-24))
	height = min(height, max(1, h-24))
	layer.Children(func() {
		// PopoverBase always dismisses outside presses. The same native overlay,
		// anchor and dismissal primitives let a pinned directory remain nonmodal.
		panel := ui.Column(c.Key("panel")).Width(width).Height(height).MinWidth(0).Padding(0).Gap(0).Role(ui.RolePopup).Label(label).AttachTo(anchor, ui.AnchorTopEnd, ui.AnchorTopStart).MarginStart(10).AttachEdgeMargin(12).AttachedOrigin().Clip().OnClick(func() {})
		bounds := anchor.Bounds()
		if bounds.X+bounds.W+10+width > w-12 && bounds.X-10-width < 12 {
			// Native placement flips beside an anchor but only slides along it.
			// An aligned attachment allows narrow windows to slide fully inside.
			panel.AttachTo(anchor, ui.AnchorTopStart, ui.AnchorTopStart).MarginStart(0)
		}
		styleFloatingCard(panel, &tok, false)
		transition := ui.ElementTransition{
			Animation:    &directoryEnterAnim,
			ExitDuration: overlay.ExitDuration,
			ExitEase:     ui.EaseIn,
			Enter:        &ui.Motion{Opacity: 0, Scale: .96, X: -8, Flip: true},
			Exit:         &ui.Motion{Opacity: 0, Scale: .98, X: -4, Flip: true},
		}
		if motion.Reduced(c, o.ReduceMotion) {
			transition = ui.ElementTransition{Duration: -1, ExitDuration: -1}
		}
		panel.Transition(transition)
		panel.Children(func() {
			ui.Row(c.Key("header")).FillWidth().Height(42).Shrink(0).Padding(10, 12, 4, 14).Gap(4).AlignItems(ui.Center).Children(func() {
				ui.Text(c, label).FontSize(tok.Typography.Label).FontWeight(600).TextColor(tok.Text.Primary).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
				style := button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: o.ReduceMotion}
				if o.OnRefresh != nil {
					button.IconButton(c.Key("refresh"), text("Refresh"), icons.RefreshCw(), style).Size(26, 26).Radius(tok.Radius.Control).Busy(o.Refreshing).Disabled(o.Refreshing).OnClick(guard(o.OnRefresh))
				}
				pinned := prefs.Pinned
				button.ToggleButton(c.Key("pin"), &pinned, text("Pin"), button.Options{Icon: icons.Pin(), Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: o.ReduceMotion}}).Size(26, 26).Radius(tok.Radius.Control).OnClick(guard(func() {
					if prefs.Pinned == pinned {
						return
					}
					prefs.Pinned = pinned
					if o.OnPrefsChange != nil {
						o.OnPrefsChange(*prefs)
					}
				}))
				button.IconButton(c.Key("close"), text("Close"), icons.X(), style).Size(26, 26).Radius(tok.Radius.Control).OnClick(closePanel)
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
			directoryOptions.OnDismiss = closePanel
			directoryOptions.Label = label
			directoryOptions.OnNavigate = func(id string) {
				if !available() {
					return
				}
				if o.OnNavigate != nil {
					o.OnNavigate(id)
				}
				if !prefs.Pinned {
					dismiss()
				}
			}
			ui.Column(c.Key("directory-body")).FillWidth().Grow(1).MinHeight(0).Padding(4, 14, 8, 14).Clip().Children(func() {
				Directory(c.Key("source-directory"), &s.Directory, shown, directoryOptions).FillHeight().MinHeight(0)
				if opening {
					s.Directory.input.Focus(c)
				}
			})
			ui.Column(c.Key("footer")).FillWidth().Shrink(0).Padding(8, 10, 10, 10).Gap(4).BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline).Children(func() {
				ui.Box(c).FillWidth().Padding(0, 4).Children(func() {
					include := prefs.IncludeReverted
					checkbox.Checkbox(c.Key("reverted"), &include, checkbox.Options{Label: text("IncludeReverted")}).OnClick(guard(func() {
						if prefs.IncludeReverted == include {
							return
						}
						prefs.IncludeReverted = include
						if o.OnPrefsChange != nil {
							o.OnPrefsChange(*prefs)
						}
					}))
				})
				c.Key("latest")
				latest := button.StyleButton(c, ui.ButtonBase(c), button.Style{Variant: button.Quiet, Size: button.Small, Disabled: o.OnLatest == nil, ReduceMotion: o.ReduceMotion}).FillWidth().Height(30).Radius(tok.Radius.Control).Label(text("Latest")).Justify(ui.Start).Padding(0, 6).Gap(8)
				arrowColor := tok.Text.Muted
				if latest.IsDisabled() {
					arrowColor = tok.Disabled.Icon
				} else if latest.Hovered() {
					arrowColor = tok.Text.Primary
				}
				latest.Children(func() {
					ui.Icon(c, icons.ArrowDownToLine()).Size(14, 14).TextColor(arrowColor).Shrink(0).AccessHidden(true)
					ui.Text(c, text("Latest")).FontSize(tok.Typography.Label).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
					arrow := icons.ArrowRight()
					if c.Direction() == ui.RightToLeft {
						arrow = icons.ArrowLeft()
					}
					ui.Icon(c, arrow).Size(14, 14).TextColor(arrowColor).Shrink(0).AccessHidden(true)
				})
				latest.OnClick(guard(func() {
					if o.OnLatest != nil {
						o.OnLatest()
					}
					if !prefs.Pinned {
						dismiss()
					}
				}))
			})
		})
		if panel.OverlayShortcut(0, ui.KeyEscape) {
			closePanel()
		} else if !prefs.Pinned && panel.PressedOutside() {
			s.Open = false
		}
	})
	return root
}

type directoryOverlayKey uint64

func (s *NavigatorState) sources(entries []Entry, includeReverted bool) ([]Entry, int) {
	var filtered []Entry
	indexed := 0
	for i, e := range entries {
		if e.Reverted {
			if !includeReverted && filtered == nil {
				filtered = resizeSource(s.history, len(entries))[:i]
				copy(filtered, entries[:i])
			}
			continue
		}
		if e.Kind == Turn {
			indexed++
		}
		if filtered != nil {
			filtered = append(filtered, e)
		}
	}
	if len(filtered) < len(s.history) {
		clear(s.history[len(filtered):])
	}
	s.history = filtered
	if filtered == nil {
		return entries, indexed
	}
	return filtered, indexed
}
