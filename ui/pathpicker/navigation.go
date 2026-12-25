package pathpicker

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func peekDirection(c *ui.Context) (dir ui.Direction) {
	readers.Untrack(func() { dir = c.Direction() })
	return dir
}

func renderOmnibar(h *binding, autoFocus bool, kind listingKind, nav ui.Reader[*view]) {
	c, state := h.c, h.state
	tokens := h.gate.tokens
	bar := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(6))
	if kind == browserList {
		bar.Style(s.Grow(1), s.Gap(8))
	}
	bar.Children(func() {
		ui.DynamicOn(nav.Get, func(v *view) {
			sess := &v.sess
			parentPath, canGoUp := pathcore.Parent(sess.parts.Dir, sess.style)
			hasHome := v.homePath != "" && !pathcore.EqualPath(sess.parts.Dir, v.homePath, sess.style)

			// Up to parent directory.
			upLabel := i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerUp", nil)
			up := button.IconButton(upLabel, icons.ArrowUp(), button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			}).Disabled(v.disabled || !canGoUp).Tooltip(upLabel)
			h.click(up, func() {
				if canGoUp {
					state.navigateUp(parentPath, sess.parts.Dir, sess.style, true, h.opts.OnLoadDirectory)
					h.focus()
				}
			})

			// Home shortcut when configured.
			if v.homePath != "" {
				homePath := v.homePath
				homeLabel := i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerHome", nil)
				home := button.IconButton(homeLabel, icons.Home(), button.Style{
					Variant: button.Quiet,
					Size:    button.Small,
				}).Disabled(v.disabled || !hasHome).Tooltip(homeLabel)
				h.click(home, func() {
					state.navigateTo(homePath, sess.style, true, false, h.opts.OnLoadDirectory)
					h.focus()
				})
			}
		})
		frame := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Height(theme.ControlHeightMedium), s.Padding(0, 6, 0, 10), s.Align(s.Center), s.Gap(8))
		h.control(frame)
		frame.Children(func() {
			type pathStatus struct{ disabled, create, missing, filter bool }
			ui.DynamicOn(func() pathStatus {
				v := h.view.Get()
				sess := &v.sess
				return pathStatus{v.disabled, sess.target.WillCreate, sess.target.NotFound, sess.parts.Query != ""}
			}, func(status pathStatus) {
				leadIcon := icons.FolderOpen()
				switch {
				case status.create:
					leadIcon = icons.FolderPlus()
				case status.missing:
					leadIcon = icons.FolderX()
				case status.filter:
					leadIcon = icons.Search()
				default:
					if kind == browserList {
						leadIcon = icons.Terminal()
					}
				}
				ui.Icon(leadIcon).Style(s.Width(15), s.Height(15), s.TextColor(func() s.Color {
					tok := tokens.Get()
					switch {
					case status.disabled:
						return tok.Disabled.Icon
					case status.create:
						return tok.Status.Info.Mark
					case status.missing:
						return tok.Status.Warning.Mark
					case status.filter:
						return tok.Selection.Mark
					default:
						return tok.Text.Muted
					}
				}), s.Shrink(0)).AccessHidden(true)
			})
			h.mountEditor(autoFocus)
			ui.DynamicOn(nav.Get, func(v *view) {
				sess := &v.sess
				// Clear only the query tail. Escape belongs to the enclosing picker.
				if sess.parts.Query != "" && !v.disabled {
					clearBtn := button.IconButton(i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerClearFilter", nil), icons.X(), button.Style{
						Variant: button.Quiet, Size: button.Mini, NoTabStop: true,
					}).KeepFocus()
					h.click(clearBtn, func() {
						next := pathcore.WithTrailingSep(sess.parts.Dir, sess.style)
						state.relativeBaseDir = ""
						state.inputText = next
						state.lastInputText = next
						state.activeRowPath = ""
						state.activeRowManual = false
						state.setCaretToEnd(next)
						h.focus()
					})
				}
			})
		})
	})
}

func renderBreadcrumbBar(h *binding, v *view, kind listingKind) {
	c, state, sess := h.c, h.state, &v.sess
	tokens := h.gate.tokens
	// A full prefix for every segment can cost quadratic space on long
	// paths. Resolve only the visible tail above the normal depth limit.
	segs := visibleBreadcrumbs(sess.parts.Dir, v.homePath, sess.style)
	bar := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(6), s.Padding(4, 0, 2, 0))
	if kind == browserList {
		bar.Style(
			s.Height(40), s.Shrink(0), s.Padding(0, 10, 0, 6),
			s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
			s.BorderColor(func() s.Color { return tokens.Get().Border.Separator }),
		)
	}
	bar.Children(func() {
		// Horizontal scrollable interactive breadcrumb trail.
		sc := ui.ScrollView().Style(s.Overflow(s.ScrollX), s.Grow(1), s.MinWidth(0)).Scrollbars(false).TrackScroll(h.crumbs)
		sc.Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(2)).
				Role(ui.RoleNavigation).Label(i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerBreadcrumbLabel", nil)).Children(func() {
				// Fold very deep paths (> 5 segments) keeping root/home + last 3 segments.
				display := segs
				folded := false
				if len(segs) > 5 {
					display = append([]pathcore.Segment{segs[0]}, segs[len(segs)-3:]...)
					folded = true
				}
				for i, seg := range display {
					segCopy := seg
					isLast := i == len(display)-1
					if i > 0 {
						ui.Icon(forwardChevron(peekDirection(c))).Style(s.Width(11), s.Height(11), paintutil.TertiaryText(tokens), s.Shrink(0)).AccessHidden(true)
					}
					if folded && i == 1 {
						parentTarget := segs[len(segs)-4].Path
						elBtn := button.IconButton("…", icons.Ellipsis(), button.Style{
							Variant: button.Quiet, Size: button.Compact, NoTabStop: true,
						}).Disabled(v.disabled).Tooltip(parentTarget).KeepFocus()
						h.click(elBtn, func() {
							state.navigateTo(parentTarget, sess.style, true, false, h.opts.OnLoadDirectory)
							h.focus()
						})
						ui.Icon(forwardChevron(peekDirection(c))).Style(s.Width(11), s.Height(11), paintutil.TertiaryText(tokens), s.Shrink(0)).AccessHidden(true)
					}

					var glyph *ui.SVG
					if segCopy.IsHome {
						glyph = icons.Home()
					}
					btn := button.Button(segCopy.Label, button.Options{Icon: func() *ui.SVG { return glyph }, Style: button.Style{
						Variant: button.Quiet, Size: button.Compact, NoTabStop: true,
					}}).Disabled(v.disabled || isLast).Tooltip(segCopy.Path).KeepFocus()
					if kind == browserList {
						btn.Style(s.Padding(0, 6), paintutil.LabelSize(tokens), paintutil.MutedText(tokens))
					}
					if isLast {
						btn.Current(ui.CurrentPage).Style(paintutil.PrimaryText(tokens), s.FontWeight(600))
						if !v.disabled {
							btn.Style(s.Disabled(s.TextColor(tokens.Peek().Text.Primary)))
						}
					}
					if !isLast {
						h.click(btn, func() {
							state.navigateTo(segCopy.Path, sess.style, true, false, h.opts.OnLoadDirectory)
							h.focus()
						})
					}
				}
			})
		})

		if kind == draftList {
			renderDirectoryTools(h, v, kind, false)
		} else if state.dir.Status == pathcore.LoadReady {
			summaryKey := ui.NewMemo(func() dirSummaryKey {
				cur := h.view.Get()
				folder := cur.sess.activeFolder()
				name := ""
				if folder != "" {
					name = cur.sess.items[cur.sess.activeIdx].Entry.Name
				}
				return dirSummaryKey{
					folder:   folder,
					name:     name,
					count:    len(cur.sess.items),
					style:    cur.sess.style,
					disabled: cur.disabled,
					pending:  state.create.Pending,
					locale:   i18n.ResolveLocaleIn(h.c),
					dir:      h.c.Direction(),
				}
			})
			ui.DynamicOn(summaryKey.Get, func(k dirSummaryKey) { renderDirectorySummary(h, k) })
		}
	})
}

type dirSummaryKey struct {
	folder   string
	name     string
	count    int
	style    pathcore.Style
	disabled bool
	pending  bool
	locale   string
	dir      ui.Direction
}

func renderDirectorySummary(h *binding, k dirSummaryKey) {
	tokens := h.gate.tokens
	if k.folder != "" {
		folder := k.folder
		style := k.style
		name := k.name
		label := i18n.TextFor(k.locale, "pathPickerOpenFolder", nil)
		btn := button.Button(label+" "+name, button.Options{
			Style: button.Style{Variant: button.Quiet, Size: button.Small, NoTabStop: true},
			Content: func() {
				arrow := icons.CornerDownRight()
				if k.dir == ui.RightToLeft {
					arrow = icons.CornerDownLeft()
				}
				blueInk := func() s.Color { return tokens.Get().Accent.Blue.Text }
				ui.Icon(arrow).Style(s.Size(14), s.Shrink(0), s.TextColor(blueInk)).AccessHidden(true)
				ui.Text(name).Style(paintutil.LabelSize(tokens), s.FontWeight(500), s.TextColor(blueInk), s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"))
				shortcut.Kbd("Tab", shortcut.KbdOptions{Size: shortcut.CapSmall})
			},
		}).Disabled(k.disabled || k.pending).Style(s.MaxWidth(s.Percent(50)), s.MinWidth(0), s.Padding(0, 6), s.Gap(6)).Tooltip(folder).KeepFocus()
		h.click(btn, func() {
			if h.state.create.Pending || h.state.activeRowPath != folder {
				return
			}
			h.state.navigateTo(folder, style, true, false, h.opts.OnLoadDirectory)
			h.focus()
		})
		return
	}
	ui.Text(strconv.Itoa(k.count)).Style(paintutil.CaptionSize(tokens), s.FontFeatures("tnum"), paintutil.MutedText(tokens), s.SingleLine(true), s.Shrink(0))
}

func renderDirectoryTools(h *binding, v *view, kind listingKind, narrow bool) {
	c, state, o, sess := h.c, h.state, h.opts.Options, &v.sess
	autoRevealed := !state.showHidden && pathcore.ShouldRevealHidden(false, sess.parts.Query)
	ui.Row().Style(s.Shrink(0), s.Align(s.Center), s.Gap(4)).Children(func() {
		// Dotfiles visibility toggle.
		hBtn := renderDotfilesToggle(h, autoRevealed, v.disabled, false)
		h.click(hBtn, func() {
			state.showHidden = !state.showHidden
		})

		// Explicit "New Folder" button (present under CreateExplicit and CreateAuto;
		// omitted completely under CreateForbidden).
		if o.CreatePolicy != CreateForbidden {
			canNew := !v.disabled && state.dir.Status == pathcore.LoadReady && o.OnCreateDirectory != nil

			label := i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerNewFolder", nil)
			style := button.Style{Variant: button.Quiet, Size: button.Compact, Selected: prop.Flag(state.create.Open), NoTabStop: true}
			if kind == browserList {
				style.Variant, style.Size, style.IconOnly = button.Neutral, button.Small, narrow
			}
			nfBtn := button.Button(label, button.Options{Icon: icons.FolderPlus, Style: style}).Disabled(!canNew).Tooltip(label).KeepFocus()
			h.click(nfBtn, func() {
				if state.create.Open {
					state.CancelCreateFolder()
					h.focus()
				} else {
					state.BeginCreateFolder("")
				}
			})
		}

		// Refresh button when host provides a loader.
		if o.OnLoadDirectory != nil {
			refreshLabel := i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerRefresh", nil)
			refresh := button.IconButton(refreshLabel, icons.RefreshCw(), button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			}).Disabled(v.disabled || state.dir.Status == pathcore.LoadLoading).Style(s.Width(24), s.Height(24)).Tooltip(refreshLabel)
			h.click(refresh, func() {
				needHidden := pathcore.ShouldRevealHidden(state.showHidden, sess.parts.Query)
				state.requestDirectory(sess.parts.Dir, sess.style, needHidden, true, o.OnLoadDirectory)
			})
		}
	})
}

func renderPathPickerHelpTip(h *binding, triggerSize float32) ui.Element {
	state := h.state
	state.ensureHelpContent(h.c)
	return helptip.HelpTip(helptip.Options{
		Variant:      helptip.VariantHelp,
		Trigger:      helptip.TriggerClick,
		Placement:    helptip.PlacementBelowEnd,
		Label:        prop.Str(state.helpTitle),
		Tooltip:      prop.Str(state.helpTitle),
		Title:        prop.Str(state.helpTitle),
		Markdown:     prop.Str(state.helpSummary),
		TriggerSize:  triggerSize,
		Width:        268,
		KeepFocus:    true,
		Open:         h.help,
		Sections:     state.helpSections,
		OnOpenChange: func(open bool) { state.helpOpen = open },
	}).Disabled(func() bool { return h.view.Get().disabled })
}

func renderDotfilesToggle(h *binding, autoRevealed, disabled, compact bool) ui.Element {
	c, state := h.c, h.state
	tokens := h.gate.tokens
	size := button.Compact
	if compact {
		size = button.Mini
	}
	hiddenIcon := icons.EyeOff()
	hiddenTip := i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerShowHidden", nil)
	if state.showHidden {
		hiddenIcon = icons.Eye()
		hiddenTip = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerHideHidden", nil)
	} else if autoRevealed {
		hiddenIcon = icons.Eye()
		hiddenTip = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerHiddenAuto", nil)
	}
	hBtn := button.Button(".", button.Options{Icon: func() *ui.SVG { return hiddenIcon }, Style: button.Style{
		Variant: button.Quiet, Size: size, Selected: prop.Flag(state.showHidden), NoTabStop: true,
	}}).Disabled(disabled).AccessSelected(state.showHidden).Label(hiddenTip).Tooltip(hiddenTip).KeepFocus()
	if autoRevealed {
		hBtn.Style(
			s.TextColor(func() s.Color { return tokens.Get().Status.Info.Text }),
			s.Background(func() s.Color { return tokens.Get().Status.Info.Surface }),
			s.BorderColor(func() s.Color { return tokens.Get().Status.Info.Border }),
		)
	}
	return hBtn
}

func visibleBreadcrumbs(dir, home string, style pathcore.Style) []pathcore.Segment {
	const depthLimit = 128
	sep := pathcore.Separator(style)
	if strings.Count(dir, sep) <= depthLimit {
		return pathcore.Breadcrumbs(dir, home, style)
	}
	var tail [4]pathcore.Segment
	for i := len(tail) - 1; i >= 0; i-- {
		tail[i] = pathcore.Segment{Path: dir, Label: pathcore.BaseName(dir, style)}
		parent, ok := pathcore.Parent(dir, style)
		if !ok {
			return tail[i:]
		}
		dir = parent
	}
	root := dir
	if home != "" && strings.HasPrefix(pathcore.CompactHome(dir, home, style), "~") {
		root = home
	} else {
		// Preserve an absolute drive or share root without walking each parent.
		if style == pathcore.StyleWindows && strings.HasPrefix(dir, sep+sep) {
			parts := strings.SplitN(dir[2:], sep, 3)
			if len(parts) < 2 {
				return tail[:]
			}
			root = sep + sep + parts[0] + sep + parts[1]
		} else if i := strings.Index(dir, sep); i >= 0 {
			root = dir[:i+1]
		}
	}
	first := pathcore.Breadcrumbs(root, home, style)
	if len(first) == 0 {
		return tail[:]
	}
	return append([]pathcore.Segment{first[0], {}}, tail[:]...)
}
