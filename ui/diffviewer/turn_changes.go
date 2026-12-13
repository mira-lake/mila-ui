package diffviewer

import (
	"maps"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	turnChangesHeaderMinHeight float32 = 38
	turnChangesFooterMinHeight float32 = 36
)

var (
	turnChangesDisclosureMotion = ui.Animation{Duration: theme.DurationNormal, Ease: ui.CubicBezier(.22, .68, .28, 1)}
)

// FileChangeKind classifies how a file was affected during a turn.
type FileChangeKind uint8

const (
	// FileModified represents a regular modification to an existing file (zero value).
	// Modified rows leave the trailing status column blank to keep lists quiet.
	FileModified FileChangeKind = iota
	// FileAdded marks a newly created file.
	FileAdded
	// FileDeleted marks a removed file.
	FileDeleted
	// FileRenamed marks a moved or renamed file; PreviousPath carries its prior path.
	FileRenamed
)

// FileChange describes one host-observed file entry in a turn changes summary.
// ID uniquely identifies the entry across updates; when empty, Path is used.
// Duplicate IDs or paths are disambiguated internally so rows do not share
// disclosure state, while anonymous entries (empty ID and Path) fall back to
// positional keys that never collide with caller IDs.
// Entries render in caller order so hosts can place the most recently updated
// files first. Stats supplies caller-observed counts or non-text statuses.
// Diff optionally supplies a caller-retained *editor.DiffState (typically
// configured with Layout: editor.DiffUnified) whose Old and New buffers and
// read-only presentation options are mirrored into an isolated read-only inline
// preview without mutating the caller's DiffState.
type FileChange struct {
	ID           string
	Path         string
	PreviousPath string
	Kind         FileChangeKind
	Stats        DiffStatsOptions
	Diff         *editor.DiffState
}

// TurnChangesState retains one summary card's disclosure choices across updates.
// Keep one state per original turn and window. Its zero value starts collapsed
// as a single-line summary bar with all inline file previews closed.
type TurnChangesState struct {
	Expanded     bool
	ShowAll      bool
	ExpandedFile map[string]bool
	revision     *ui.Signal[uint64]
}

// FileExpanded reports whether the inline preview for file id is open.
func (s *TurnChangesState) FileExpanded(id string) bool {
	if s == nil {
		return false
	}
	return diffviewercore.FileExpanded(s.ExpandedFile, id)
}

// SetFileExpanded sets the inline preview disclosure state for file id.
func (s *TurnChangesState) SetFileExpanded(id string, open bool) {
	if s == nil {
		return
	}
	if s.FileExpanded(id) != open {
		diffviewercore.SetFileExpanded(&s.ExpandedFile, id, open)
		s.Refresh()
	}
}

// ToggleFile flips the inline preview disclosure state for file id.
func (s *TurnChangesState) ToggleFile(id string) {
	if s == nil {
		return
	}
	diffviewercore.ToggleFile(&s.ExpandedFile, id)
	s.Refresh()
}

// CollapseFiles closes every open inline file preview in the card.
func (s *TurnChangesState) CollapseFiles() {
	if s != nil {
		diffviewercore.CollapseFiles(s.ExpandedFile)
		s.Refresh()
	}
}

// TurnChangesOptions configures a read-only turn changes summary card.
// Zero values use localized defaults, display file-type icons, and show all
// files when expanded.
//
// VisibleLimit <= 0 shows all files when the card expands; a positive value
// shows the first VisibleLimit rows and adds an inline show-more toggle when
// state is non-nil (a nil state always renders all files open so entries are
// never permanently hidden without a toggle). Clicking a file row expands its
// inline read-only quick-diff preview when FileChange.Diff or RenderPreview is
// supplied; otherwise clicking falls back to OnOpenDiff (or OnOpenFile when
// OnOpenDiff is nil). Callers providing a custom RenderPreview are responsible
// for keeping that preview read-only to match the card's view-only contract.
type TurnChangesOptions struct {
	Title          string
	Total          *DiffStatsOptions
	VisibleLimit   int
	HideFileIcons  bool
	IconTint       theme.Tint
	HideKindBadges bool
	// BadgeTint scales semantic color concentration for trailing A / D / R
	// status markers from 0% monochrome through 100% vivid. Zero value uses
	// theme.DefaultTintAmount (40%).
	BadgeTint     theme.Tint
	PreviewHeight float32
	Style         codeblock.CodeStyle
	ColorMode     codeblock.CodeColorMode
	Theme         *editor.Theme
	ReduceMotion  bool
	OnOpenDiff    func(FileChange)
	OnOpenFile    func(FileChange)
	OnOpenAll     func()
	RenderPreview func(FileChange)
	// Non-nil readers supply live values, taking precedence over static input.
	FilesFunc                      func() []FileChange
	TitleFunc                      func() string
	TotalFunc                      func() *DiffStatsOptions
	VisibleLimitFunc               func() int
	PreviewHeightFunc              func() float32
	StyleFunc                      func() codeblock.CodeStyle
	ColorModeFunc                  func() codeblock.CodeColorMode
	ThemeFunc                      func() *editor.Theme
	ReduceMotionFunc, DisabledFunc func() bool
	Disabled                       bool
	// RevisionFunc signals changes to the presentation or buffers of a
	// FileChange.Diff. It also retires outstanding presses.
	RevisionFunc func() uint64
	// OnStateChange receives an independent proposal. When supplied, the
	// caller owns acceptance and calls Refresh after writing the shared state.
	OnStateChange func(TurnChangesState)
}

func resolveTurnChangesTotal(files []FileChange, override *DiffStatsOptions) (DiffStatsOptions, bool) {
	if override != nil {
		return *override, true
	}
	var agg diffviewercore.StatsAggregator
	for i := range files {
		agg.Add(files[i].Stats.Added, files[i].Stats.Deleted, diffviewercore.StatsStatus(files[i].Stats.Status))
	}
	added, deleted, st, ok := agg.Result()
	if !ok {
		return DiffStatsOptions{}, false
	}
	return DiffStatsOptions{Added: added, Deleted: deleted, Status: StatsStatus(st), Variant: StatsNumbers}, true
}

// Refresh publishes direct field changes to mounted cards. The file
// disclosure methods publish automatically.
func (t *TurnChangesState) Refresh() {
	if t != nil && t.revision != nil {
		t.revision.Set(t.revision.Peek() + 1)
	}
}

type fileSnapshot struct {
	files []FileChange
	keys  []string
	index map[string]int
}

type turnCard struct {
	tokens                     ui.Reader[*theme.Tokens]
	c                          *ui.Context
	o                          TurnChangesOptions
	state                      *TurnChangesState
	snapshot                   *ui.Memo[*fileSnapshot]
	vis                        *ui.Memo[*diffviewercore.TurnVisibility]
	title                      *ui.Memo[string]
	countWidth                 *ui.Memo[float32]
	kindColumn                 *ui.Memo[bool]
	root, header, body, toggle ui.Element
	disabled                   func() bool
	focused                    string
	trailing                   int
	fallback                   func(FileChange)
}

func (t *turnCard) reduced() bool    { return readers.Resolve(t.o.ReduceMotion, t.o.ReduceMotionFunc) }
func (t *turnCard) revision() uint64 { return readers.Resolve(0, t.o.RevisionFunc) }
func (t *turnCard) expanded() bool   { return t.vis.Get().Expanded }
func (t *turnCard) change(edit func(*TurnChangesState)) {
	if t.state == nil || t.disabled() || readers.Resolve(t.o.Disabled, t.o.DisabledFunc) {
		return
	}
	st := t.state
	if t.o.OnStateChange != nil {
		next := TurnChangesState{Expanded: st.Expanded, ShowAll: st.ShowAll, ExpandedFile: maps.Clone(st.ExpandedFile)}
		edit(&next)
		// Assigning the accepted proposal back to *state keeps the card's
		// subscription, while the proposal's disclosure map stays separate.
		next.revision = st.revision
		t.o.OnStateChange(next)
		return
	}
	edit(st)
	st.Refresh()
}

// TurnChanges renders a retained summary. Use one state per turn and
// window. Nil state displays all rows without disclosure controls.
// FilesFunc supplies replacement snapshots. Rows retain identity across
// reordering, count updates and equivalent snapshots.
func TurnChanges(state *TurnChangesState, files []FileChange, o TurnChangesOptions) ui.Element {
	c := ui.Current()
	t := &turnCard{c: c, o: o, state: state, fallback: o.OnOpenDiff}
	if t.fallback == nil {
		t.fallback = o.OnOpenFile
	}
	if o.OnOpenDiff != nil {
		t.trailing++
	}
	if o.OnOpenFile != nil {
		t.trailing++
	}
	if state != nil && state.revision == nil {
		state.revision = ui.NewSignal(uint64(0))
	}
	if o.FilesFunc != nil {
		files = nil
	}
	var ids diffviewercore.IdentityCache
	t.snapshot = ui.NewMemoFunc(func() *fileSnapshot {
		rows := slices.Clone(readers.Resolve(files, o.FilesFunc))
		keys := slices.Clone(ids.Sync(len(rows), func(i int) diffviewercore.IdentityInput {
			f := rows[i]
			return diffviewercore.IdentityInput{ID: f.ID, Path: f.Path, PreviousPath: f.PreviousPath, Kind: diffviewercore.FileChangeKind(f.Kind)}
		}))
		index := make(map[string]int, len(keys))
		for i, key := range keys {
			index[key] = i
		}
		return &fileSnapshot{rows, keys, index}
	}, func(a, b *fileSnapshot) bool { return slices.Equal(a.files, b.files) })
	t.vis = ui.NewMemoFunc(func() *diffviewercore.TurnVisibility {
		expanded, all := false, false
		if state != nil {
			state.revision.Get()
			expanded, all = state.Expanded, state.ShowAll
		}
		return new(diffviewercore.ResolveTurnVisibility(len(t.snapshot.Get().files), readers.Resolve(o.VisibleLimit, o.VisibleLimitFunc), state != nil, expanded, all, 0))
	}, func(a, b *diffviewercore.TurnVisibility) bool { return *a == *b })
	t.title = ui.NewMemo(func() string {
		n := len(t.snapshot.Get().files)
		spec := diffviewercore.ResolveTurnTitle(n, readers.Resolve(o.Title, o.TitleFunc))
		if spec.Literal != "" {
			return spec.Literal
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), spec.Key, map[string]any{"count": n})
	})
	t.root = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			if tok.Traits.StrokeElevation {
				if t.expanded() {
					return s.Of(tok.OLEDFrameStyle(tok.Radius.Card, theme.OLEDFrameFocus), s.Disabled(s.BorderColor(tok.OLEDFrameBorder(theme.OLEDFrameRest))))
				}
				return s.Of(tok.OLEDFrameStyle(tok.Radius.Card, theme.OLEDFrameRest), s.Hover(s.BorderColor(tok.OLEDFrameBorder(theme.OLEDFrameHover))))
			}
			if tok.Traits.SuppressShadows {
				return tok.PanelStyle()
			}
			return s.Of(tok.PanelStyle(), tok.Shadow.Subtle.Attr())
		}))
	host := paintutil.ObserveHost(t.root)
	t.disabled = host.IsDisabledSync
	t.tokens = host.Tokens()
	hidden := c.WindowHidden()
	t.root.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Disabled(func() bool { return hidden.Get() || readers.Resolve(o.Disabled, o.DisabledFunc) }).Children(func() {
			ui.DynamicOn(func() bool { return t.vis.Get().Disclosable }, t.mountHeader)
			ui.Watch(t.expanded, func(on, was bool) {
				if !on && was && t.body.Valid() && t.body.FocusWithin() && !t.disabled() {
					t.header.Focus()
				}
			})
			ui.Show(t.expanded, t.mountBody)
		})
	})
	return t.root
}

func (t *turnCard) mountHeader(disclosable bool) {
	total := statsMemo(func() *statsReading {
		o, ok := resolveTurnChangesTotal(t.snapshot.Get().files, readers.Resolve(t.o.Total, t.o.TotalFunc))
		if !ok {
			return &statsReading{}
		}
		o.Variant = StatsNumbers
		if o.Label == "" {
			o.Label = t.title.Get()
		}
		return reading(o, i18n.ResolveLocaleIn(t.c))
	})
	if disclosable {
		t.header = t.trigger(t.title.Get).Expanded(t.expanded)
		bindAction(t.header, t.revision, func() { t.change(func(st *TurnChangesState) { st.Expanded = !st.Expanded }) })
	} else {
		t.header = ui.Row().Role(ui.RoleGroup).Label(t.title)
	}
	t.header.Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(turnChangesHeaderMinHeight), s.Padding(7, theme.SpaceControl), s.Gap(theme.SpaceInline), s.Align(s.Center),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			bg := s.Background(tok.RestingSurface(tok.Surface.Base))
			if !disclosable {
				return bg
			}
			return s.Of(bg, s.Hover(s.Background(tok.Surface.Hover)), s.Pressed(s.Background(tok.Surface.Pressed)), s.Disabled(bg))
		}), motion.Animate(motion.ColorTransition(theme.DurationFast), t.reduced)).
		Value(func() string { return total.Get().summary.PrefixedValue }).Children(func() {
		if disclosable {
			t.chevron(t.expanded)
		}
		ui.Icon(icons.FileDiff()).AccessHidden(true).Style(s.Size(theme.IconSmall), s.Shrink(0), theme.Style(func(tok *theme.Tokens) s.Attr {
			if t.expanded() {
				return s.TextColor(tok.Text.Secondary)
			}
			return s.TextColor(tok.Text.Tertiary)
		}))
		ui.Text(t.title).AccessHidden(true).Style(s.FontWeight(500), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), theme.Style(func(tok *theme.Tokens) s.Attr {
			ink := tok.Text.Primary
			if len(t.snapshot.Get().files) == 0 {
				ink = tok.Text.Muted
			}
			return s.Of(s.FontSize(tok.Typography.Body), s.TextColor(ink))
		}))
		ui.Show(func() bool { return total.Get().label != "" }, func() { statsView(total, false, nil).Style(s.Shrink(0)).AccessHidden(true) })
	})
}

func (t *turnCard) trigger(name func() string) ui.Element {
	return button.Button(name, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Compact, ReduceMotionFunc: t.reduced}, Content: func() {}}).
		Style(s.Height(s.Auto), s.Direction(s.Horizontal), s.Justify(s.Start), s.BorderWidth(0), s.Radius(0), s.Padding(0), s.MinWidth(0)).FocusRingOffset(-3)
}

func (t *turnCard) chevron(on func() bool) {
	ui.Box().Style(s.Size(14), s.Shrink(0), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true).Children(func() {
		ui.Icon(func() *ui.SVG {
			if t.c.Direction() == ui.RightToLeft {
				return icons.ChevronLeft()
			}
			return icons.ChevronRight()
		}).
			Style(s.Size(12), s.Rotate(func() float32 {
				if !on() {
					return 0
				}
				if t.c.Direction() == ui.RightToLeft {
					return -90
				}
				return 90
			}),
				motion.Animate(motion.PoseTransition(turnChangesDisclosureMotion), t.reduced),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					if on() {
						return s.TextColor(tok.Text.Secondary)
					}
					return s.TextColor(tok.Text.Muted)
				}))
	})
}

func (t *turnCard) disclosure(preview bool) ui.Element {
	tr := &ui.Transition{Animation: turnChangesDisclosureMotion, Opacity: true, ClipInset: true}
	cut := s.ClipInset(s.Inset{Bottom: 100, Percent: true})
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Shrink(0), s.BorderWidth(theme.BorderWidthBase, 0, 0, 0),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			bg := tok.Surface.Subtle
			if preview {
				bg = tok.Surface.Inset
			}
			return s.Of(s.Background(tok.RestingSurface(bg)), s.BorderColor(tok.Border.Hairline))
		}), s.Enter(s.Opacity(0), cut), s.Exit(s.Opacity(0), cut), motion.Animate(tr, t.reduced))
}

func (t *turnCard) mountBody() {
	t.body = t.disclosure(false)
	t.focused = ""
	t.body.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || k.Key != ui.KeyEscape || !t.vis.Peek().Disclosable {
			return false
		}
		t.change(func(st *TurnChangesState) { st.Expanded = false })
		return true
	})
	t.body.Children(func() {
		keys := func() []string {
			all := t.snapshot.Get().keys
			return all[:min(len(all), t.vis.Get().VisibleCount)]
		}
		var widths diffviewercore.CountWidthCache
		tok := theme.TokensOf()
		t.countWidth = ui.NewMemo(func() float32 {
			var b diffviewercore.CountBounds
			files := t.snapshot.Get().files
			for _, f := range files[:min(len(files), t.vis.Get().VisibleCount)] {
				b.Observe(f.Stats.Added, f.Stats.Deleted, diffviewercore.StatsStatus(f.Stats.Status))
			}
			ty := tok.Get().Typography
			return widths.Resolve(t.fontKey(ty.Caption), b, func(text string) float32 { return t.measure(text, ty.Caption, 400, "tnum") })
		})
		t.kindColumn = ui.NewMemo(func() bool {
			files := t.snapshot.Get().files
			if !t.o.HideKindBadges {
				for _, f := range files[:min(len(files), t.vis.Get().VisibleCount)] {
					if f.Kind != FileModified {
						return true
					}
				}
			}
			return false
		})
		readers.WatchFunc(keys, func(_, prev []string) {
			if prev == nil || t.focused == "" || !t.body.FocusWithin() {
				return
			}
			vis := t.vis.Peek()
			switch diffviewercore.ResolveTurnFocusRecovery(t.snapshot.Peek().keys, vis.VisibleCount, t.focused, vis.Expanded, t.disabled(), true, false, vis.HasOverflow, t.state != nil, vis.Disclosable) {
			case diffviewercore.FocusRecoverHeader:
				t.header.Focus()
			case diffviewercore.FocusRecoverToggleMore:
				t.toggle.Focus()
			}
		}, slices.Equal[[]string])
		ui.For(keys, func(key string) string { return key }, t.row)
		ui.Show(func() bool { return t.vis.Get().HasOverflow || t.o.OnOpenAll != nil }, t.footer)
	})
}

func (t *turnCard) action(text func() string, icon func() *ui.SVG) ui.Element {
	return button.Button(text, button.Options{IconFunc: icon, Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotionFunc: t.reduced}}).
		Style(s.Height(diffviewercore.RowActionSize), s.Padding(0, theme.SpaceInline), theme.Style(func(tok *theme.Tokens) s.Attr { return s.FontSize(tok.Typography.Caption) })).FocusRingOffset(-1)
}

func (t *turnCard) footer() {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(turnChangesFooterMinHeight), s.Padding(theme.SpaceMicro, theme.SpaceControl), s.Gap(theme.SpaceInline), s.Align(s.Center),
		s.BorderWidth(theme.BorderWidthBase, 0, 0, 0), theme.Style(func(tok *theme.Tokens) s.Attr { return s.BorderColor(tok.Border.Hairline) })).Children(func() {
		ui.Show(func() bool { return t.vis.Get().HasOverflow }, func() {
			t.toggle = t.action(func() string {
				vis := t.vis.Get()
				key := diffviewercore.ResolveShowMoreKey(vis.ShowingAll, vis.HiddenCount)
				return i18n.TextFor(i18n.ResolveLocaleIn(t.c), key, map[string]any{"count": vis.HiddenCount})
			}, func() *ui.SVG {
				if t.vis.Get().ShowingAll {
					return icons.ChevronUp()
				}
				return icons.ChevronDown()
			})
			bindAction(t.toggle, t.revision, func() { t.change(func(st *TurnChangesState) { st.ShowAll = !st.ShowAll }) })
		})
		ui.Spacer()
		if t.o.OnOpenAll != nil {
			bindAction(t.action(label("turnChangesOpenAll"), icons.FileDiff), t.revision, t.o.OnOpenAll)
		}
	})
}
