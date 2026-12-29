package changespanel

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/textdiffcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func toggleChangesWrapLines(prefs *Prefs, onPrefsChange func(Prefs)) {
	if prefs == nil {
		return
	}
	prefs.WrapLines = !prefs.WrapLines
	notifyPrefsChange(onPrefsChange, prefs)
}

func computeChangesTopBarFit(
	c *ui.Context,
	widths *textmeasure.Table,
	tok *theme.Tokens,
	panelW float32,
	scopeText string,
	hasFiles bool,
	compactReviewed string,
	fullReviewed string,
	canDockIndex bool,
	hasExpand bool,
) (showWrapButton, showFullReviewed bool) {
	if !isFinitePositive(panelW) {
		return true, false
	}
	const (
		minScopeKeepWidth float32 = 92
		spacerSlack       float32 = 4
	)
	btnSz := button.Compact.Height()
	gap := theme.SpaceMicro
	outerPad := 2 * theme.SpaceTight

	pad, btnGap := buttonface.SizeSpacing(button.Compact, tok)
	fontSize := buttonface.FontSize(tok, buttonface.Style{Size: button.Compact})
	scopeTextW := float32(math.Ceil(float64(buttonface.MeasureLabelWidth(c, tok, scopeText, fontSize))))
	scopeFullW := 2*pad + 2*theme.BorderWidthBase + scopeTextW + btnGap + button.Compact.IconSize() + 2
	minScopeW := min(scopeFullW, minScopeKeepWidth)

	var compactRevSlot, fullRevSlot float32
	if hasFiles {
		compactW := float32(math.Ceil(float64(textmeasure.WidthIn(c, widths, compactReviewed, tok.Typography.UIFont, tok.Typography.Caption, 0, "tnum")))) + 2
		fullW := float32(math.Ceil(float64(textmeasure.WidthIn(c, widths, fullReviewed, tok.Typography.UIFont, tok.Typography.Caption, 0, "tnum")))) + 2
		compactRevSlot = gap + compactW
		fullRevSlot = gap + fullW
	}

	baseRightBtns := 2 // jump + options
	if canDockIndex {
		baseRightBtns++
	}
	if hasExpand {
		baseRightBtns++
	}
	rightWidth := func(count int) float32 {
		return float32(count)*btnSz + float32(max(0, count-1))*gap
	}

	// Preserve scope, reviewed counter, navigation, and options first; drop the
	// direct wrap button only at ultra-narrow widths (wrap stays in the options menu).
	wrapNeed := outerPad + minScopeW + compactRevSlot + 2*gap + rightWidth(baseRightBtns+1) + spacerSlack
	showWrapButton = wrapNeed <= panelW

	actualRightBtns := baseRightBtns
	if showWrapButton {
		actualRightBtns++
	}
	if hasFiles {
		fullNeed := outerPad + scopeFullW + fullRevSlot + 2*gap + rightWidth(actualRightBtns) + spacerSlack
		showFullReviewed = fullNeed <= panelW
	}
	return showWrapButton, showFullReviewed
}

func renderChangeViewedButton(
	filePath string,
	viewedTip prop.Text,
	viewed bool,
) ui.Element {
	iconSize := button.Compact.IconSize()
	btnLabel := func() string { return prop.ReadText(viewedTip) + ": " + filePath }
	onSig := ui.NewSignal(viewed).OwnedWrite()

	opts := button.Options{
		Style: button.Style{
			Variant:  button.Quiet,
			Size:     button.Compact,
			IconOnly: true,
		},
	}
	if !viewed {
		opts.Icon = icons.Circle
	} else {
		opts.Content = func() {
			discBox := ui.Box().Key("viewed-disc").Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true)).AccessHidden(true).DimDisabled(false)
			discTokens := paintutil.ObserveTheme(discBox)
			paintutil.Bind(func() uint64 { return paintutil.TokenStamp(discTokens.Get()) }, discBox)
			discBox.Draw(func(p *ui.Painter, r ui.Rect) {
				if r.W <= 0 || r.H <= 0 {
					return
				}
				tok := paintutil.PainterTokens(p.Theme(), discTokens.Peek())
				// Match Circle's outer radius (10/12 of half-box) so toggling
				// between hollow and solid produces zero optical size jump.
				inset := r.W / 12
				disc := ui.Rect{
					X: r.X + inset,
					Y: r.Y + inset,
					W: max(0, r.W-2*inset),
					H: max(0, r.H-2*inset),
				}
				fill := paintutil.PainterColor(p, tok, tok.Text.Primary)
				if p.Disabled() {
					fill = paintutil.PainterColor(p, tok, tok.Disabled.Icon)
				}
				p.Fill(disc, fill, disc.W/2)
				choiceface.PaintCheckmark(p, disc, 1, paintutil.PainterColor(p, tok, changesHeaderBg(tok)))
			})
		}
	}

	btn := button.ToggleButton(onSig, btnLabel, opts).
		Key("viewed").
		KeepFocus().
		Style(s.NoShrink(true)).
		Tooltip(viewedTip)
	if !viewed {
		btn.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
			hot := s.TextColor(tok.Text.Primary)
			return s.Of(
				s.TextColor(tok.Text.Muted),
				s.Hover(hot),
				s.FocusVisible(hot),
				s.Disabled(s.TextColor(tok.Disabled.Icon)),
			)
		}))
		return btn
	}
	btn.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
		return s.Of(
			tok.Recipes.ButtonQuietIconOnly,
			s.Radius(tok.Radius.Small),
		)
	}))
	return btn
}

func buildChangeFileMenu(
	c *ui.Context,
	o Options,
	file File,
	viewedTip string,
	allowStaging, allowRevert, showFull bool,
) []menu.MenuGroup {
	var openItems []menu.Entry
	if o.OnOpenInWorkspace != nil || o.OnOpenFileInTab != nil {
		openItems = append(openItems, menu.Entry{
			ID:    "open-file",
			Label: panelchrome.TextIn(c, "threadPanelOpenInWorkspace", nil),
			Icon:  icons.SquareArrowOutUpLeft(),
		})
	}
	if o.OnOpenExternal != nil {
		openItems = append(openItems, menu.Entry{
			ID:    "open-external",
			Label: panelchrome.TextIn(c, "threadPanelChangesOpenExternal", nil),
			Icon:  icons.FolderOpen(),
		})
	}

	var contextItems []menu.Entry
	if o.OnAttachToChat != nil {
		contextItems = append(contextItems, menu.Entry{
			ID:    "attach-chat",
			Label: panelchrome.TextIn(c, "threadPanelChangesAttachToChat", nil),
			Icon:  icons.Paperclip(),
		})
	}
	contextItems = append(contextItems, panelchrome.CopyPathMenuEntry(c, file.Path, false))

	viewItems := []menu.Entry{
		{
			ID:       "show-whole",
			Label:    panelchrome.TextIn(c, "threadPanelChangesShowWholeFile", nil),
			Control:  menu.ControlSwitch,
			Checked:  ui.NewSignal(showFull),
			Disabled: file.Kind == FileBinary,
		},
		{
			ID:    "toggle-viewed",
			Label: viewedTip,
			Icon:  icons.Check(),
		},
	}

	var actionItems []menu.Entry
	if allowStaging {
		if file.Staged && o.OnUnstageFile != nil {
			actionItems = append(actionItems, menu.Entry{
				ID:    "unstage",
				Label: panelchrome.TextIn(c, "threadPanelChangesUnstage", nil),
				Icon:  icons.Minus(),
			})
		} else if !file.Staged && o.OnStageFile != nil {
			actionItems = append(actionItems, menu.Entry{
				ID:    "stage",
				Label: panelchrome.TextIn(c, "threadPanelChangesStage", nil),
				Icon:  icons.Plus(),
			})
		}
	}
	if allowRevert && o.OnRevertFile != nil {
		actionItems = append(actionItems, menu.Entry{
			ID:     "revert",
			Label:  panelchrome.TextIn(c, "threadPanelChangesRevert", nil),
			Icon:   icons.Undo2(),
			Danger: true,
		})
	}

	var groups []menu.MenuGroup
	if len(openItems) > 0 {
		groups = append(groups, menu.MenuGroup{ID: "open", Items: openItems})
	}
	groups = append(groups,
		menu.MenuGroup{ID: "context", Items: contextItems},
		menu.MenuGroup{ID: "view", Items: viewItems},
	)
	if len(actionItems) > 0 {
		groups = append(groups, menu.MenuGroup{ID: "actions", Items: actionItems})
	}

	return groups
}

func changeFileMenuAction(state *State, rootPath string, o Options, file File, allowStaging, allowRevert bool, toggleViewed func()) func(string) {
	return func(id string) {
		if panelchrome.HandleCopyPathAction(id, rootPath, file.Path, nil) {
			return
		}
		switch id {
		case "attach-chat":
			if o.OnAttachToChat != nil {
				o.OnAttachToChat(SelectionRef{
					Path: file.Path,
					Side: editor.DiffNew,
				})
			}
		case "show-whole":
			state.setShowFullFile(file.Path, !state.ShowFullFile[file.Path])
			state.Refresh()
		case "toggle-viewed":
			toggleViewed()
		case "open-file":
			if onOpen := changesOpenFileCallback(o); onOpen != nil {
				onOpen(file.Path)
			}
		case "open-external":
			if o.OnOpenExternal != nil {
				o.OnOpenExternal(file.Path)
			}
		case "stage":
			if allowStaging && !file.Staged && o.OnStageFile != nil {
				o.OnStageFile(file.Path)
			}
		case "unstage":
			if allowStaging && file.Staged && o.OnUnstageFile != nil {
				o.OnUnstageFile(file.Path)
			}
		case "revert":
			if allowRevert && o.OnRevertFile != nil {
				o.OnRevertFile(file.Path)
			}
		}
	}
}

func renderFileActionsMenu(
	openSig *ui.Signal[bool],
	filePath string,
	groups func() []menu.MenuGroup,
	onAction func(string),
) {
	c := ui.Current()
	menuTip := i18n.Live(c, "threadPanelChangesFileMenu")

	menu.DropdownMenu(openSig, groups, menu.Options{
		Label:     func() string { return menuTip() + ": " + filePath },
		Placement: menu.BelowEnd,
		MaxHeight: 480,
		Trigger: button.Options{
			Icon: icons.Ellipsis,
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				IconOnly: true,
			},
		},
		OnAction: onAction,
	}).Key("file-menu").Tooltip(menuTip)
}

func changesOpenFileCallback(o Options) func(string) {
	if o.OnOpenFileInTab != nil {
		return o.OnOpenFileInTab
	}
	return o.OnOpenInWorkspace
}

func renderFileNoticeRow(message prop.Text, filePath string, onOpen func(string)) {
	c := ui.Current()
	var actions func()
	if onOpen != nil {
		actions = func() {
			openLabel := i18n.Live(c, "threadPanelOpenInWorkspace")
			panelchrome.BindClick(button.Button(openLabel, button.Options{
				Icon: icons.SquareArrowOutUpLeft,
				Style: button.Style{
					Variant: button.Quiet,
					Size:    button.Mini,
				},
			}).Key("notice-open"), func() {
				onOpen(filePath)
			})
		}
	}
	surface.Banner(surface.BannerOptions{
		Tone:       func() surface.BannerTone { return surface.BannerNeutral },
		HideIcon:   true,
		Borderless: true,
		Message:    message,
		Actions:    actions,
	}).Key("notice").Style(
		s.Width(s.Fill),
		s.Height(changesNoticeRowHeight),
		s.Justify(s.SpaceBetween),
		s.Padding(0, theme.SpaceGroup),
		s.Gap(theme.SpaceInline),
		s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas })),
	)
}

func changeFileDiffCounts(file File) diffviewer.DiffCounts {
	if file.Kind == FileBinary {
		return diffviewer.DiffCounts{Status: diffviewer.StatsBinary}
	}
	return diffviewer.DiffCounts{
		Added:   file.Added,
		Deleted: file.Deleted,
		Status:  diffviewer.StatsComplete,
	}
}

func changeFileStatsOptions() diffviewer.DiffStatsOptions {
	return diffviewer.DiffStatsOptions{
		Variant:  diffviewer.StatsNumbers,
		OmitZero: true,
	}
}

// measureChangesStatsColumnWidth returns a uniform right-aligned slot width for
// DiffStats across all visible rows so hover-revealed row actions stay aligned
// on one vertical rail whether a row shows "+14 −4", "+16", or a binary tag.
func measureChangesStatsColumnWidth(c *ui.Context, state *State, tok theme.Tokens, locale string, files []File) float32 {
	if len(files) == 0 {
		return 0
	}
	ext := threadcore.ComputeDiffStatsExtremes(len(files), func(i int) (string, threadcore.ChangeFileKind, uint64, uint64) {
		f := files[i]
		return f.Path, threadcore.ChangeFileKind(f.Kind), f.Added, f.Deleted
	})

	var widths *textmeasure.Table
	if state != nil {
		widths = &state.statWidths
	}
	measureStat := func(text string) float32 {
		w := ui.Untrack(func() float32 {
			return widths.MeasureIn(c, textmeasure.Key{Text: text, Font: tok.Typography.UIFont, Size: tok.Typography.Caption, Features: "tnum"})
		})
		return w
	}

	var maxW float32
	if ext.HasBoth {
		addW := measureStat("+" + strconv.FormatUint(ext.BestBothA, 10))
		delW := measureStat("−" + strconv.FormatUint(ext.BestBothD, 10))
		maxW = max(maxW, addW+4+delW)
	}
	if ext.HasOnlyA {
		maxW = max(maxW, measureStat("+"+strconv.FormatUint(ext.MaxOnlyA, 10)))
	}
	if ext.HasOnlyD {
		maxW = max(maxW, measureStat("−"+strconv.FormatUint(ext.MaxOnlyD, 10)))
	}
	if ext.HasBinary {
		binW := ui.Untrack(func() float32 {
			return widths.MeasureIn(c, textmeasure.Key{Text: i18n.TextFor(locale, "inlineStatsBinary", nil), Font: tok.Typography.UIFont, Size: tok.Typography.Micro, Weight: 500})
		})
		// DiffStats renders binary tag with Padding(1, 4) and 1-DIP border on each side.
		maxW = max(maxW, binW+10)
	}
	if maxW <= 0 {
		return 0
	}
	return float32(math.Ceil(float64(maxW)))
}

func syncChangeDiffEntry(entry *changeDiffEntry, file File, source threadcore.ChangeFileIdentity, large bool, layout editor.DiffLayout, state *State, prefs *Prefs) (float32, bool) {
	ignoreWS := prefs != nil && prefs.IgnoreWhitespace
	wrapLines := prefs != nil && prefs.WrapLines
	changed := false
	key := makeChangesDiffKey(file, ignoreWS)
	// A revision invalidates selections, but resetting identical buffers
	// would remount the draft editor and interrupt composition.
	replace := !entry.synced || !entry.source.SameContent(source, false, false)
	if replace || entry.diffKey.ContentChanged(key) {
		entry.source = source
		entry.state.SetSelectedLines(editor.DiffLineRange{}, false)
		if state.pendingScrollLine > 0 && state.pendingScrollFileKey == entry.key && !state.pendingScrollSource.SameContent(source, false, false) {
			state.cancelJump()
		}
	}
	if replace || entry.diffKey.IgnoreWhitespace != ignoreWS {
		oldSrc := file.OldText
		if ignoreWS {
			oldSrc, _ = textdiffcore.AlignIgnoreWhitespace(oldSrc, file.NewText)
		}
		if replace {
			panelchrome.SyncReadOnlyDiffBuffers(&entry.state, file.Path, file.Language, oldSrc, file.NewText)
		} else {
			// Alignment preserves line numbers. Keep the native viewer and its selection.
			entry.state.Old.Reset(oldSrc)
		}
		changed = true
	}
	if !replace && entry.diffKey.Language != key.Language {
		setDiffLanguage(&entry.state, file.Path, file.Language)
		changed = true
	}
	entry.diffKey = key
	entry.synced = true
	if entry.state.Editable {
		entry.state.Editable = false
		changed = true
	}
	if entry.state.Wrap != wrapLines {
		entry.state.Wrap = wrapLines
		changed = true
	}
	if !entry.state.LineSelection {
		entry.state.LineSelection = true
		changed = true
	}
	if entry.state.Layout != layout {
		entry.state.Layout = layout
		changed = true
	}

	wantContext := 0
	d := state.draft
	if state.ShowFullFile[file.Path] || (d != nil && d.revealContext && !d.stale && d.ChangeFileIdentity == source) {
		wantContext = max(entry.state.Old.LineCount(), entry.state.New.LineCount()) + 1
	}
	if entry.state.ContextLines != wantContext {
		entry.state.ContextLines = wantContext
		changed = true
	}

	if large {
		if entry.state.FitContent || entry.state.NoScrollbars {
			entry.state.FitContent = false
			entry.state.NoScrollbars = false
			changed = true
		}
		return changesLargeDiffHeight, changed
	}
	if !entry.state.FitContent || !entry.state.NoScrollbars {
		entry.state.FitContent = true
		entry.state.NoScrollbars = true
		changed = true
	}
	return 0, changed
}
