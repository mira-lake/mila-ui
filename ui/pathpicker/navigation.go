package pathpicker

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderOmnibar(h *binding, autoFocus bool, kind listingKind) {
	c, state := h.c, h.state
	tokens := h.gate.tokens
	bar := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(6))
	if kind == browserList {
		bar.Style(s.Grow(1), s.Gap(8))
	}
	bar.Children(func() {
		// Up to parent directory.
		upLabel := i18n.Live(c, "pathPickerUp")
		upDisabled := ui.NewMemo(func() bool {
			v := h.view.Get()
			_, canGoUp := pathcore.Parent(v.sess.parts.Dir, v.sess.style)
			return v.disabled || !state.canActivate() || !canGoUp
		})
		up := button.IconButton(upLabel, icons.ArrowUp(), button.Style{
			Variant: button.Quiet,
			Size:    button.Small,
		}).Disabled(upDisabled.Get).Tooltip(upLabel)
		h.clickTarget(up, func() func() bool {
			v := h.view.Peek()
			dir, style := v.sess.parts.Dir, v.sess.style
			if _, canGoUp := pathcore.Parent(dir, style); !canGoUp {
				return readers.False
			}
			return func() bool {
				cur := h.view.Peek()
				return cur.sess.style == style && pathcore.EqualPath(cur.sess.parts.Dir, dir, style)
			}
		}, func() {
			v := h.view.Peek()
			if !state.canActivate() {
				return
			}
			if parentPath, canGoUp := pathcore.Parent(v.sess.parts.Dir, v.sess.style); canGoUp {
				h.jumpUp(parentPath, v.sess.parts.Dir, v.sess.style)
				h.focusAfterAction()
			}
		})

		// Home shortcut when configured.
		ui.Show(func() bool { return h.view.Get().homePath != "" }, func() {
			homeLabel := i18n.Live(c, "pathPickerHome")
			homeDisabled := ui.NewMemo(func() bool {
				v := h.view.Get()
				return v.disabled || !state.canActivate() || v.homePath == "" || pathcore.EqualPath(v.sess.parts.Dir, v.homePath, v.sess.style)
			})
			home := button.IconButton(homeLabel, icons.Home(), button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			}).Disabled(homeDisabled.Get).Tooltip(homeLabel)
			h.clickTarget(home, func() func() bool {
				v := h.view.Peek()
				homePath, style := v.homePath, v.sess.style
				if homePath == "" || pathcore.EqualPath(v.sess.parts.Dir, homePath, style) {
					return readers.False
				}
				return func() bool {
					cur := h.view.Peek()
					return cur.sess.style == style &&
						cur.homePath != "" &&
						pathcore.EqualPath(cur.homePath, homePath, style) &&
						!pathcore.EqualPath(cur.sess.parts.Dir, cur.homePath, style)
				}
			}, func() {
				v := h.view.Peek()
				if v.homePath != "" {
					h.jump(v.homePath, v.sess.style)
					h.focusAfterAction()
				}
			})
		})

		frame := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Height(theme.ControlHeightMedium), s.Padding(s.Pad(0, 6, 0, 10).Logical()), s.Align(s.Center), s.Gap(8))
		h.control(frame)
		frame.Children(func() {
			type pathStatus struct{ disabled, create, missing, filter bool }
			var current pathStatus
			statusVersion := readers.VersionMemo(func() bool {
				v := h.view.Get()
				sess := &v.sess
				next := pathStatus{v.disabled, v.creationHint(), v.pathMissing(), sess.parts.Query != ""}
				if next == current {
					return false
				}
				current = next
				return true
			})
			mount.KeyedUint64(statusVersion.Get, func(uint64) {
				status := current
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
			// Reserve space for the editor before adding a clear button.
			size := frame.Size()
			const minClearWidth = 16 + 15 + 2*8 + 2*theme.ControlHeightMini
			ui.Show(func() bool {
				v := h.view.Get()
				width := size.Get().Width
				return v.sess.parts.Query != "" && !v.disabled && (width == 0 || width >= minClearWidth)
			}, func() {
				clearBtn := button.IconButton(i18n.Live(c, "pathPickerClearFilter"), icons.X(), button.Style{
					Variant: button.Quiet, Size: button.Mini, NoTabStop: true,
				}).KeepFocus()
				h.clickTarget(clearBtn, func() func() bool {
					v := h.view.Peek()
					dir, style := v.sess.parts.Dir, v.sess.style
					if v.sess.parts.Query == "" {
						return readers.False
					}
					return func() bool {
						cur := h.view.Peek()
						return cur.sess.style == style &&
							cur.sess.buildText == v.sess.buildText &&
							pathcore.EqualPath(cur.sess.parts.Dir, dir, style)
					}
				}, func() {
					v := h.view.Peek()
					next := pathcore.WithTrailingSep(v.sess.parts.Dir, v.sess.style)
					state.relativeBaseDir = relativeBaseFor(next, v.sess.style)
					state.inputText = next
					state.lastInputText = next
					state.activeRowPath = ""
					state.activeRowKey = ""
					state.activeListing = nil
					state.activeRowManual = false
					state.setCaretToEnd(next)
					h.focus()
				})
			})
		})
	})
}

func renderBreadcrumbBar(h *binding, v *view, kind listingKind) {
	c, state, sess := h.c, h.state, &v.sess
	tokens := h.gate.tokens
	// A full prefix for every segment can cost quadratic space on long
	// paths. Resolve only the visible tail above the normal depth limit.
	var segs []pathcore.Segment
	if strings.Count(sess.parts.Dir, pathcore.Separator(sess.style)) <= 4 {
		segs = pathcore.Breadcrumbs(sess.parts.Dir, v.homePath, sess.style)
	} else {
		segs = pathcore.CompactBreadcrumbs(sess.parts.Dir, v.homePath, sess.style)
	}
	bar := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(6), s.Padding(4, 0, 2, 0))
	if kind == browserList {
		bar.Style(
			s.Height(40), s.Shrink(0), s.Padding(s.Pad(0, 10, 0, 6).Logical()),
			s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
			s.BorderColor(func() s.Color { return tokens.Get().Border.Separator }),
		)
	}
	bar.Children(func() {
		// Horizontal scrollable interactive breadcrumb trail.
		sc := ui.ScrollView().Style(s.Overflow(s.ScrollX), s.Grow(1), s.MinWidth(0)).Scrollbars(false).TrackScroll(h.crumbs)
		sc.Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(2)).
				Role(ui.RoleNavigation).Label(i18n.Live(c, "pathPickerBreadcrumbLabel")).Children(func() {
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
						ui.Icon(forwardChevron(h.gate.dir.Peek())).Style(s.Width(11), s.Height(11), paintutil.TertiaryText(tokens), s.Shrink(0)).AccessHidden(true)
					}
					if folded && i == 1 {
						parentTarget := segs[len(segs)-4].Path
						elBtn := button.IconButton("…", icons.Ellipsis(), button.Style{
							Variant: button.Quiet, Size: button.Compact, NoTabStop: true,
						}).Disabled(func() bool { return h.navigationDisabled() }).Tooltip(parentTarget).KeepFocus()
						h.click(elBtn, func() {
							h.focusAndJump(parentTarget, sess.style, elBtn.Valid)
						})
						ui.Icon(forwardChevron(h.gate.dir.Peek())).Style(s.Width(11), s.Height(11), paintutil.TertiaryText(tokens), s.Shrink(0)).AccessHidden(true)
					}

					var glyph *ui.SVG
					if segCopy.IsHome {
						glyph = icons.Home()
					}
					btn := button.Button(segCopy.Label, button.Options{Icon: func() *ui.SVG { return glyph }, Style: button.Style{
						Variant: button.Quiet, Size: button.Compact, NoTabStop: true,
					}}).Disabled(func() bool { return isLast || h.navigationDisabled() }).Tooltip(segCopy.Path).KeepFocus()
					if kind == browserList {
						btn.Style(s.Padding(0, 6), paintutil.LabelSize(tokens), paintutil.MutedText(tokens))
					}
					if isLast {
						btn.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.End, NearestContainer: true})
						btn.Current(ui.CurrentPage).Style(
							paintutil.PrimaryText(tokens),
							s.FontWeight(600),
							s.Dynamic(func() s.Attr {
								if h.view.Get().disabled {
									return s.Attr{}
								}
								return s.Disabled(s.TextColor(tokens.Get().Text.Primary))
							}),
						)
					}
					if !isLast {
						h.click(btn, func() {
							h.focusAndJump(segCopy.Path, sess.style, btn.Valid)
						})
					}
				}
			})
		})

		if kind == draftList {
			renderDirectoryTools(h, kind, nil)
		} else {
			ready := ui.NewMemo(func() bool {
				h.view.Get()
				return state.dir.Status == pathcore.LoadReady
			})
			ui.Show(ready.Get, func() {
				var summary dirSummaryKey
				summaryKey := readers.VersionMemo(func() bool {
					cur := h.view.Get()
					folder := cur.sess.activeFolder()
					name := ""
					if folder != "" {
						name = cur.sess.itemAt(cur.sess.activeIdx).Entry.Name
					}
					next := dirSummaryKey{
						folder:   folder,
						name:     name,
						count:    len(cur.sess.items),
						style:    cur.sess.style,
						disabled: cur.disabled,
						pending:  !state.canActivate(),
						dir:      h.gate.dir.Get(),
					}
					if next == summary {
						return false
					}
					summary = next
					return true
				})
				mount.KeyedUint64(summaryKey.Get, func(uint64) { renderDirectorySummary(h, summary) })
			})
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
	dir      ui.Direction
}

func renderDirectorySummary(h *binding, k dirSummaryKey) {
	c := h.c
	tokens := h.gate.tokens
	if k.folder != "" {
		folder := k.folder
		style := k.style
		name := k.name
		label := func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerOpenFolder", nil) + " " + name
		}
		btn := button.Button(label, button.Options{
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
			if !h.state.canActivate() || h.state.activeRowPath != folder {
				return
			}
			beforeListing := h.state.listing
			h.focusAndJump(folder, style, func() bool {
				return btn.Valid() && h.state.activeRowPath == folder &&
					h.dirEntryStillSelectable(folder, style, beforeListing)
			})
		})
		return
	}
	ui.Text(strconv.Itoa(k.count)).Style(paintutil.CaptionSize(tokens), s.FontFeatures("tnum"), paintutil.MutedText(tokens), s.SingleLine(true), s.Shrink(0))
}

func renderDirectoryTools(h *binding, kind listingKind, narrow ui.Reader[bool]) {
	c, state, o := h.c, h.state, h.opts.Options
	disabled := func() bool { return h.view.Get().disabled }
	dotMode := ui.NewMemo(func() uint8 {
		v := h.view.Get()
		if state.showHidden {
			return 1
		}
		if pathcore.ShouldRevealHidden(false, v.sess.parts.Query) {
			return 2
		}
		return 0
	})
	ui.Row().Style(s.Shrink(0), s.Align(s.Center), s.Gap(4)).Children(func() {
		// Dotfiles visibility toggle.
		ui.DynamicOn(dotMode.Get, func(mode uint8) {
			hBtn := renderDotfilesToggle(h, mode == 2, disabled, false)
			hBtn.OnKey(mount.RepeatActivation)
			h.click(hBtn, func() {
				state.showHidden = !state.showHidden
			})
		})

		// Explicit "New Folder" button (present under CreateExplicit and CreateAuto;
		// omitted completely under CreateForbidden).
		if o.CreatePolicy != CreateForbidden {
			canNew := ui.NewMemo(func() bool {
				h.view.Get()
				return h.canCreate()
			})
			creating := func() bool { h.view.Get(); return state.create.Open }
			renderNewFolder := func(isNarrow bool) {
				label := i18n.Live(c, "pathPickerNewFolder")
				style := button.Style{Variant: button.Quiet, Size: button.Compact, Selected: creating}
				if kind == browserList {
					style.Variant, style.Size, style.IconOnly = button.Neutral, button.Small, isNarrow
				}
				nfBtn := button.Button(label, button.Options{Icon: icons.FolderPlus, Style: style}).Disabled(func() bool { return !canNew.Get() }).Tooltip(label).KeepFocus()
				nfBtn.OnKey(mount.RepeatActivation)
				h.clickTarget(nfBtn, func() func() bool {
					v := h.view.Peek()
					dir, style := v.sess.parts.Dir, v.sess.style
					open := state.create.Open
					if !h.canCreate() {
						return readers.False
					}
					return func() bool {
						cur := h.view.Peek()
						return cur.sess.style == style &&
							h.canCreate() &&
							state.create.Open == open &&
							pathcore.EqualPath(cur.sess.parts.Dir, dir, style)
					}
				}, func() {
					if !h.canCreate() {
						return
					}
					if state.create.Open {
						state.CancelCreateFolder()
						h.focus()
					} else {
						state.BeginCreateFolder(h.folderDraftName(h.view.Peek()))
					}
				})
			}
			if kind == browserList && narrow != nil {
				ui.DynamicOn(narrow.Get, renderNewFolder)
			} else {
				renderNewFolder(false)
			}
		}

		// Refresh button when host provides a loader.
		if o.OnLoadDirectory != nil {
			refreshLabel := i18n.Live(c, "pathPickerRefresh")
			refreshDisabled := ui.NewMemo(func() bool {
				v := h.view.Get()
				return v.disabled || state.dir.Status == pathcore.LoadLoading
			})
			refresh := button.IconButton(refreshLabel, icons.RefreshCw(), button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			}).Disabled(refreshDisabled.Get).Style(s.Width(24), s.Height(24)).Tooltip(refreshLabel)
			h.clickTarget(refresh, func() func() bool {
				v := h.view.Peek()
				dir, style := v.sess.parts.Dir, v.sess.style
				if state.dir.Status == pathcore.LoadLoading {
					return readers.False
				}
				return func() bool {
					cur := h.view.Peek()
					return cur.sess.style == style &&
						state.dir.Status != pathcore.LoadLoading &&
						pathcore.EqualPath(cur.sess.parts.Dir, dir, style)
				}
			}, func() {
				v := h.view.Peek()
				needHidden := pathcore.ShouldRevealHidden(state.showHidden, v.sess.parts.Query)
				h.focus()
				state.requestDirectory(v.sess.parts.Dir, v.sess.style, needHidden, true, o.OnLoadDirectory)
			})
		}
	})
}

func renderPathPickerHelpTip(h *binding, triggerSize float32) ui.Element {
	slotOpen := ui.NewSignal(h.help.Peek())
	slotAlive := true
	ui.Watch(h.help.Get, func(open, _ bool) {
		if slotAlive && slotOpen.Peek() != open {
			slotOpen.Set(open)
		}
	})
	opts := helpTipOptions(h.c, h.gate.tokens)
	opts.Variant = helptip.VariantHelp
	opts.Trigger = helptip.TriggerClick
	opts.Placement = helptip.PlacementBelowEnd
	opts.TriggerSize = triggerSize
	opts.Width = 268
	opts.KeepFocus = true
	opts.Open = slotOpen
	opts.OnOpenChange = func(open bool) {
		if !slotAlive {
			return
		}
		h.state.helpOpen = open
		if h.help.Peek() != open {
			h.help.Set(open)
		}
	}
	el := helptip.HelpTip(opts).Disabled(func() bool { return h.view.Get().disabled })
	// Mark this slot retired before HelpTip's cleanup runs (LIFO) so moving
	// the help trigger between the header and omnibar rows preserves h.help.
	ui.OnCleanup(func() { slotAlive = false })
	return el
}

func renderDotfilesToggle(h *binding, autoRevealed bool, disabled func() bool, popover bool) ui.Element {
	c, state := h.c, h.state
	tokens := h.gate.tokens
	size := button.Compact
	if popover {
		size = button.Mini
	}
	hiddenIcon := icons.EyeOff()
	tipKey := "pathPickerShowHidden"
	if state.showHidden {
		hiddenIcon = icons.Eye()
		tipKey = "pathPickerHideHidden"
	} else if autoRevealed {
		hiddenIcon = icons.Eye()
		tipKey = "pathPickerHiddenAuto"
	}
	hiddenTip := i18n.Live(c, tipKey)
	hBtn := button.Button(".", button.Options{Icon: func() *ui.SVG { return hiddenIcon }, Style: button.Style{
		Variant: button.Quiet, Size: size, Selected: prop.Flag(state.showHidden), NoTabStop: popover,
	}}).AccessSelected(state.showHidden).Label(hiddenTip).Tooltip(hiddenTip).KeepFocus()
	if disabled != nil {
		hBtn.Disabled(disabled)
	}
	if autoRevealed {
		hBtn.Style(
			s.TextColor(func() s.Color { return tokens.Get().Status.Info.Text }),
			s.Background(func() s.Color { return tokens.Get().Status.Info.Surface }),
			s.BorderColor(func() s.Color { return tokens.Get().Status.Info.Border }),
		)
	}
	return hBtn
}
