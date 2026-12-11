package messagenav

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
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
	trigger         ui.Handle
	core            messagenavcore.NavigatorState
}

func (s *NavigatorState) retire() {
	s.core.Retire(&s.Open)
	s.Rail.core.ResetPreview()
	s.Directory.core.CenterActive = false
	s.Directory.core.Directory.Reset()
	s.Directory.core.TextScratch.Reset()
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
// Passing a nil state returns an empty element.
func Navigator(c *ui.Context, s *NavigatorState, entries []Entry, o NavigatorOptions) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	text := func(key string) string { return i18n.Text(c, "messageNav"+key, nil) }
	label := o.Label
	if label == "" {
		label = text("Title")
	}
	currentPrefs := func() messagenavcore.Prefs {
		if o.Prefs != nil {
			return messagenavcore.Prefs{Pinned: o.Prefs.Pinned, IncludeReverted: o.Prefs.IncludeReverted}
		}
		return s.core.FallbackPrefs
	}
	applyPrefs := func(next messagenavcore.Prefs) {
		if o.Prefs != nil {
			o.Prefs.Pinned = next.Pinned
			o.Prefs.IncludeReverted = next.IncludeReverted
		} else {
			s.core.FallbackPrefs = next
		}
		if o.OnPrefsChange != nil {
			o.OnPrefsChange(NavigatorPrefs{Pinned: next.Pinned, IncludeReverted: next.IncludeReverted})
		}
	}
	includeReverted := currentPrefs().IncludeReverted
	src := entryCatalog(entries)
	indices, filtered, indexed := s.core.FilterSources(&src, includeReverted)
	shown := entryView{
		entries:         entries,
		indices:         indices,
		filtered:        filtered,
		excludeReverted: !includeReverted,
	}
	coarse := c.Preferences().Pointer == ui.PointerCoarse
	railWidth, _, _ := messagenavcore.RailDimensions(coarse)
	gap := float32(6)
	if coarse {
		gap = 4
	}
	tok := theme.TokensOf(c)
	root := ui.Column(c).Width(railWidth).Shrink(0).Gap(gap).AlignItems(ui.Start).Role(ui.RoleNavigation).Label(label)
	mount.Bind(c, root, "navigator-mount", s, (*NavigatorState).retire)
	dismiss := func() {
		s.core.Dismiss(&s.Open)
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
			tooltipLabel := triggerLabel
			if s.Open {
				tooltipLabel = ""
			}
			anchor = button.Button(c, tooltipLabel, button.Options{
				Style: triggerStyle,
				Content: func() {
					iconSize := triggerStyle.Size.IconSize()
					ui.Box(c.Key("button-icon")).Size(iconSize, iconSize).Shrink(0).Center().AccessHidden(true).Children(func() {
						ui.Icon(c, triggerIcon).Size(iconSize, iconSize).Scale(-1, 1).AccessHidden(true)
					})
				},
			}).Label(triggerLabel)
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
			if tok.Traits.StrokeElevation {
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
			s.Rail.core.Preview = false
			dismissFromRail = dismiss
		}
		rail(c.Key("rail"), &s.Rail, shown, railOptions, s.Open, dismissFromRail)
	})
	if openAtBuild && available == nil {
		return root
	}
	layer := overlay.Owner(c, directoryOverlayKey(root.ID()))
	if !s.Open {
		if s.core.SyncClosed(c.WindowHidden(), layer.FocusWithin()) {
			s.trigger.Focus(c)
		}
		s.Directory.core.Directory.Reset()
		s.Directory.core.TextScratch.Reset()
		return root
	}
	opening := s.core.BeginOpen()
	if opening {
		s.Directory.core.CenterActive = true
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
	width, height := messagenavcore.PanelSize(o.Width, o.PanelHeight, w, h)
	layer.Children(func() {
		// PopoverBase always dismisses outside presses. The same native overlay,
		// anchor and dismissal primitives let a pinned directory remain nonmodal.
		panel := ui.Column(c.Key("panel")).Width(width).Height(height).MinWidth(0).Padding(0).Gap(0).Role(ui.RolePopup).Label(label).AttachTo(anchor, ui.AnchorTopEnd, ui.AnchorTopStart).MarginStart(10).AttachEdgeMargin(12).AttachedOrigin().Clip().OnClick(func() {})
		bounds := anchor.Bounds()
		if messagenavcore.PanelAlignStart(bounds.X, bounds.W, width, w) {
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
				pinned := currentPrefs().Pinned
				button.ToggleButton(c.Key("pin"), &pinned, text("Pin"), button.Options{Icon: icons.Pin(), Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: o.ReduceMotion}}).Size(26, 26).Radius(tok.Radius.Control).OnClick(guard(func() {
					if next, changed := messagenavcore.TogglePinned(currentPrefs(), pinned); changed {
						applyPrefs(next)
					}
				}))
				button.IconButton(c.Key("close"), text("Close"), icons.X(), style).Size(26, 26).Radius(tok.Radius.Control).OnClick(closePanel)
			})
			summary := formatNavigatorSummary(c, messagenavcore.ResolveSummary(indexed, o.TotalTurns, o.SavedTurns, o.Incomplete, o.Refreshing, o.Error))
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
				if !currentPrefs().Pinned {
					dismiss()
				}
			}
			ui.Column(c.Key("directory-body")).FillWidth().Grow(1).MinHeight(0).Padding(4, 14, 8, 14).Clip().Children(func() {
				s.Directory.sourceView = &shown
				defer func() { s.Directory.sourceView = nil }()
				Directory(c.Key("source-directory"), &s.Directory, nil, directoryOptions).FillHeight().MinHeight(0)
				if opening {
					s.Directory.input.Focus(c)
				}
			})
			ui.Column(c.Key("footer")).FillWidth().Shrink(0).Padding(8, 10, 10, 10).Gap(4).BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline).Children(func() {
				ui.Box(c).FillWidth().Padding(0, 4).Children(func() {
					include := currentPrefs().IncludeReverted
					checkbox.Checkbox(c.Key("reverted"), &include, checkbox.Options{Label: text("IncludeReverted")}).OnClick(guard(func() {
						if next, changed := messagenavcore.ToggleIncludeReverted(currentPrefs(), include); changed {
							applyPrefs(next)
						}
					}))
				})
				c.Key("latest")
				latest := button.Button(c, text("Latest"), button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small, Disabled: o.OnLatest == nil, ReduceMotion: o.ReduceMotion},
					Content: func() {
						ui.Icon(c, icons.ArrowDownToLine()).Size(14, 14).Shrink(0).AccessHidden(true)
						ui.Text(c, text("Latest")).FontSize(tok.Typography.Label).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
						arrow := icons.ArrowRight()
						if c.Direction() == ui.RightToLeft {
							arrow = icons.ArrowLeft()
						}
						ui.Icon(c, arrow).Size(14, 14).Shrink(0).AccessHidden(true)
					},
				}).FillWidth().Height(30).Radius(tok.Radius.Control).Justify(ui.Start).Padding(0, 6).Gap(8)
				latest.OnClick(guard(func() {
					if o.OnLatest != nil {
						o.OnLatest()
					}
					if !currentPrefs().Pinned {
						dismiss()
					}
				}))
			})
		})
		if panel.OverlayShortcut(0, ui.KeyEscape) {
			closePanel()
		} else if !currentPrefs().Pinned && panel.PressedOutside() {
			s.Open = false
		}
	})
	return root
}

func formatNavigatorSummary(c *ui.Context, spec messagenavcore.SummarySpec) string {
	switch spec.Kind {
	case messagenavcore.SummaryError:
		return spec.ErrorText
	case messagenavcore.SummaryRefreshing:
		return i18n.Text(c, "messageNavRefreshing", nil)
	case messagenavcore.SummaryPartial:
		return i18n.Text(c, "messageNavPartialIndex", map[string]any{"indexed": spec.Indexed})
	case messagenavcore.SummaryIndexed:
		return i18n.Text(c, "messageNavIndexed", map[string]any{"indexed": spec.Indexed})
	default:
		return i18n.Text(c, "messageNavIndex", map[string]any{"indexed": spec.Indexed, "total": spec.TotalTurns, "saved": spec.SavedTurns})
	}
}

type directoryOverlayKey uint64
