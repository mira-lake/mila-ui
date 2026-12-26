package turnchanges

import (
	"maps"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	headerMinHeight float32 = 38
	footerMinHeight float32 = 36
)

var (
	disclosureMotion = ui.Animation{Duration: theme.DurationNormal, Ease: ui.CubicBezier(.22, .68, .28, 1)}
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
	// ID uniquely identifies this entry across updates; Path is used when empty.
	ID string
	// Path is the current file path displayed in the row.
	Path string
	// PreviousPath holds the prior path when Kind is FileRenamed.
	PreviousPath string
	// Kind classifies how the file changed during the turn.
	Kind FileChangeKind
	// Stats supplies observed line counts or non-text status for this file.
	Stats diffviewer.DiffCounts
	// Diff optionally supplies a caller-retained DiffState mirrored read-only in preview.
	Diff *editor.DiffState
}

// State retains one summary card's disclosure choices across updates.
// Keep one state per original turn and window. Its zero value starts collapsed
// as a single-line summary bar with all inline file previews closed.
type State struct {
	// Expanded controls whether the card body is currently disclosed.
	Expanded bool
	// ShowAll reveals all rows when VisibleLimit otherwise folds trailing rows.
	ShowAll bool
	// ExpandedFile tracks which individual file previews are open by resolved row key.
	ExpandedFile map[string]bool
	revision     *ui.Signal[uint64]
}

// FileExpanded reports whether the inline preview for file id is open.
func (s *State) FileExpanded(id string) bool {
	if s == nil {
		return false
	}
	return diffviewercore.FileExpanded(s.ExpandedFile, id)
}

// SetFileExpanded sets the inline preview disclosure state for file id.
func (s *State) SetFileExpanded(id string, open bool) {
	if s == nil {
		return
	}
	if s.FileExpanded(id) != open {
		diffviewercore.SetFileExpanded(&s.ExpandedFile, id, open)
		s.Refresh()
	}
}

// ToggleFile flips the inline preview disclosure state for file id.
func (s *State) ToggleFile(id string) {
	if s == nil {
		return
	}
	diffviewercore.ToggleFile(&s.ExpandedFile, id)
	s.Refresh()
}

// CollapseFiles closes every open inline file preview in the card.
func (s *State) CollapseFiles() {
	if s != nil {
		diffviewercore.CollapseFiles(s.ExpandedFile)
		s.Refresh()
	}
}

// Refresh publishes direct field changes to mounted cards. The file
// disclosure methods publish automatically.
func (s *State) Refresh() {
	if s != nil && s.revision != nil {
		s.revision.Set(s.revision.Peek() + 1)
	}
}

// Options configures a read-only turn changes summary card.
// Zero values use localized defaults, display file-type icons, and show all
// files when expanded. Disable the card using native Element.Disabled on the
// returned element or an ancestor container, and configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
//
// VisibleLimit <= 0 shows all files when the card expands; a positive value
// shows the first VisibleLimit rows and adds an inline show-more toggle when
// state is non-nil (a nil state always renders all files open so entries are
// never permanently hidden without a toggle). Clicking a file row expands its
// inline read-only quick-diff preview when FileChange.Diff or RenderPreview is
// supplied; otherwise clicking falls back to OnOpenDiff (or OnOpenFile when
// OnOpenDiff is nil). Callers providing a custom RenderPreview are responsible
// for keeping that preview read-only to match the card's view-only contract.
type Options struct {
	// Title overrides the localized card header title.
	Title prop.Text
	// Total optionally supplies an authoritative aggregate count override;
	// nil (or returning nil) derives the total from files.
	Total func() *diffviewer.DiffCounts
	// VisibleLimit caps initially visible rows when positive and state is non-nil.
	VisibleLimit int
	// HideFileIcons omits leading file-type icons from rows.
	HideFileIcons bool
	// IconTint scales color concentration for file-type icons.
	IconTint theme.Tint
	// HideKindBadges omits trailing A / D / R status markers.
	HideKindBadges bool
	// BadgeTint scales semantic color concentration for trailing A / D / R
	// status markers from 0% monochrome through 100% vivid. Zero value uses
	// theme.DefaultTintAmount (40%).
	BadgeTint theme.Tint
	// PreviewHeight sets the inline diff preview viewport height in DIPs.
	PreviewHeight float32
	// Style selects the syntax palette for embedded inline diff previews.
	Style codeblock.CodeStyle
	// ColorMode pins light or dark mode for embedded inline diff previews.
	ColorMode codeblock.CodeColorMode
	// Theme optionally overrides the native syntax theme for embedded previews.
	Theme *editor.Theme
	// OnOpenDiff opens the full diff view for a file.
	OnOpenDiff func(FileChange)
	// OnOpenFile opens the source file.
	OnOpenFile func(FileChange)
	// OnOpenAll opens the full multi-file change set from the card footer.
	OnOpenAll func()
	// RenderPreview optionally renders custom read-only preview content for a row.
	RenderPreview func(FileChange)
	// Revision signals changes to the presentation or buffers of a
	// FileChange.Diff. It also retires outstanding presses.
	Revision func() uint64
	// OnStateChange receives an independent proposal. When supplied, the
	// caller owns acceptance and calls Refresh after writing the shared state.
	OnStateChange func(State)
}

func label(key string) prop.Text {
	return i18n.Live(ui.Current(), key)
}

type disabledTracker struct {
	avail *overlay.AvailabilityGate
	now   func() bool
	gen   uint64
}

func trackDisabled(host ui.Element) *disabledTracker {
	eff, syncDisabled := mount.ObserveHostDisabled(host)
	tr := &disabledTracker{now: syncDisabled, avail: overlay.TrackAvailability(host, eff, nil)}
	readers.WatchBool(eff.Get, func(dis, prev bool) {
		if dis && !prev {
			tr.gen++
		}
	})
	return tr
}

func (t *disabledTracker) isDisabled() bool {
	if t == nil || t.now == nil {
		return false
	}
	return t.now()
}

func allowAction[T comparable](b ui.Element, dis *disabledTracker, owner func() T) func() bool {
	blocked := mount.GuardTargetRelease(b, func() func() bool {
		atPress := owner()
		var atGen uint64
		if dis != nil {
			atGen = dis.gen
		}
		return func() bool {
			ui.Flush()
			if dis != nil && (dis.gen != atGen || dis.isDisabled()) {
				return false
			}
			return atPress == owner()
		}
	})
	return func() bool {
		return !blocked() && b.Valid() && !dis.avail.Peek().Hidden && !dis.isDisabled()
	}
}

func bindAction[T comparable](b ui.Element, dis *disabledTracker, owner func() T, run func()) {
	allow := allowAction(b, dis, owner)
	act := func() {
		if allow() {
			run()
		}
	}
	b.OnClick(act).OnShortcut(0, ui.KeyEnter, act)
}

func resolveTotal(files []FileChange, override *diffviewer.DiffCounts) (diffviewer.DiffCounts, bool) {
	if override != nil {
		return *override, true
	}
	var agg diffviewercore.StatsAggregator
	for i := range files {
		agg.Add(files[i].Stats.Added, files[i].Stats.Deleted, diffviewercore.StatsStatus(files[i].Stats.Status))
	}
	added, deleted, st, ok := agg.Result()
	if !ok {
		return diffviewer.DiffCounts{}, false
	}
	return diffviewer.DiffCounts{Added: added, Deleted: deleted, Status: diffviewer.StatsStatus(st)}, true
}

func formatStatsPrefixed(c *ui.Context, counts diffviewer.DiffCounts) string {
	st := diffviewercore.NormalizeStatsStatus(diffviewercore.StatsStatus(counts.Status))
	status := i18n.TextFor(i18n.ResolveLocaleIn(c), diffviewercore.StatsStatusKey(st), nil)
	return diffviewercore.FormatStatsValue(counts.Added, counts.Deleted, st, status).PrefixedValue
}

type totalSummary struct {
	counts   diffviewer.DiffCounts
	prefixed string
	ok       bool
}

type fileSnapshot struct {
	files []FileChange
	keys  []string
	index map[string]int
}

type turnCard struct {
	tokens                     ui.Reader[*theme.Tokens]
	dis                        *disabledTracker
	c                          *ui.Context
	o                          Options
	state                      *State
	snapshot                   *ui.Memo[*fileSnapshot]
	vis                        *ui.Memo[*diffviewercore.TurnVisibility]
	title                      *ui.Memo[string]
	countWidth                 *ui.Memo[float32]
	kindColumn                 *ui.Memo[bool]
	root, header, body, toggle ui.Element
	focused                    string
	hostOpen, projected        map[string]bool
	hostRevision               uint64
	trailing                   int
	fallback                   func(FileChange)
}

func (t *turnCard) revision() uint64 {
	if t.o.Revision != nil {
		return ui.Untrack(t.o.Revision)
	}
	return 0
}

func (t *turnCard) expanded() bool { return t.vis.Get().Expanded }

// Controlled cards project key changes locally until the host publishes
// a changed disclosure map. Proposals always use the currently displayed keys.
func (t *turnCard) disclosures() map[string]bool {
	if t.state == nil {
		return nil
	}
	current := t.state.ExpandedFile
	if t.o.OnStateChange == nil {
		return current
	}
	rev := t.state.revision.Peek()
	if t.hostRevision == rev && t.hostOpen != nil {
		return t.projected
	}
	t.hostRevision = rev
	if !maps.Equal(t.hostOpen, current) {
		t.hostOpen = maps.Clone(current)
		t.projected = maps.Clone(current)
	}
	return t.projected
}

func (t *turnCard) change(edit func(*State)) {
	if t.state == nil || t.dis.isDisabled() || t.dis.avail.Peek().Hidden {
		return
	}
	st := t.state
	if t.o.OnStateChange != nil {
		next := State{Expanded: st.Expanded, ShowAll: st.ShowAll, ExpandedFile: maps.Clone(t.disclosures())}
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

// Card renders a retained summary card over static or reactive files.
// Use one state per turn and window. Nil state displays all rows without
// disclosure controls. Rows retain identity across reordering, count updates,
// and equivalent snapshots.
func Card[L ui.ListValue[FileChange]](state *State, files L, o Options) ui.Element {
	return mountCard(state, readers.ListOf[FileChange](files), o)
}

func mountCard(state *State, files readers.List[FileChange], o Options) ui.Element {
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
	readFiles := files.Getter()
	var ids diffviewercore.IdentityCache
	t.snapshot = ui.NewMemoFunc(func() *fileSnapshot {
		rows := slices.Clone(readFiles())
		keys := slices.Clone(ids.Sync(len(rows), func(i int) diffviewercore.IdentityInput {
			f := rows[i]
			return diffviewercore.IdentityInput{ID: f.ID, Path: f.Path, PreviousPath: f.PreviousPath, Kind: diffviewercore.FileChangeKind(f.Kind)}
		}, t.disclosures()))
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
		return new(diffviewercore.ResolveTurnVisibility(len(t.snapshot.Get().files), o.VisibleLimit, state != nil, expanded, all, 0))
	}, func(a, b *diffviewercore.TurnVisibility) bool { return *a == *b })
	t.title = ui.NewMemo(func() string {
		n := len(t.snapshot.Get().files)
		spec := diffviewercore.ResolveTurnTitle(n, prop.ReadText(o.Title))
		if spec.Literal != "" {
			return spec.Literal
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), spec.Key, map[string]any{"count": n})
	})
	t.root = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			base := s.Of(tok.PanelStyle(), tok.Shadow.Subtle.Attr())
			if t.expanded() {
				return s.Of(base, s.BorderColor(tok.Border.FrameFocus), s.Disabled(s.BorderColor(tok.Border.Frame)))
			}
			return s.Of(base, s.BorderColor(tok.Border.Frame), s.Hover(s.BorderColor(tok.Border.FrameHover)))
		}))
	t.tokens = paintutil.ObserveTheme(t.root)
	t.dis = trackDisabled(t.root)
	t.root.Children(func() {
		mount.KeyedBool(func() bool { return t.vis.Get().Disclosable }, func(disclosable bool) {
			t.mountHeader(disclosable)
		})
		ui.Watch(func() bool { return t.expanded() }, func(on, was bool) {
			if !on && was && t.body.Valid() && t.body.FocusWithin() && !t.dis.isDisabled() {
				t.header.Focus()
			}
		})
		ui.Show(func() bool { return t.expanded() }, func() { t.mountBody() })
	})
	return t.root
}

func (t *turnCard) mountHeader(disclosable bool) {
	total := ui.NewMemoFunc(func() *totalSummary {
		var override *diffviewer.DiffCounts
		if t.o.Total != nil {
			override = t.o.Total()
		}
		counts, ok := resolveTotal(t.snapshot.Get().files, override)
		if !ok {
			return &totalSummary{}
		}
		return &totalSummary{
			counts:   counts,
			prefixed: formatStatsPrefixed(t.c, counts),
			ok:       true,
		}
	}, func(a, b *totalSummary) bool { return *a == *b })
	if disclosable {
		t.header = t.trigger(t.title.Get).Expanded(func() bool { return t.expanded() })
		bindAction(t.header, t.dis, func() uint64 { return t.revision() }, func() {
			t.change(func(st *State) { st.Expanded = !st.Expanded })
		})
	} else {
		t.header = ui.Row().Role(ui.RoleGroup).Label(t.title)
	}
	t.header.Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(headerMinHeight), s.Padding(7, theme.SpaceControl), s.Gap(theme.SpaceInline), s.Align(s.Center),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			bg := s.Background(tok.RestingSurface(tok.Surface.Base))
			if !disclosable {
				return bg
			}
			return s.Of(bg, s.Hover(s.Background(tok.Surface.Hover)), s.Pressed(s.Background(tok.Surface.Pressed)), s.Disabled(bg))
		}), motion.Animate(motion.ColorTransition(theme.DurationFast), false)).
		Value(func() string { return total.Get().prefixed }).Children(func() {
		if disclosable {
			t.chevron(func() bool { return t.expanded() })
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
		ui.Show(func() bool { return total.Get().ok }, func() {
			diffviewer.DiffStats(func() diffviewer.DiffCounts { return total.Get().counts }, diffviewer.DiffStatsOptions{
				Variant: diffviewer.StatsNumbers,
				Label:   t.title.Get,
			}).Style(s.Shrink(0)).AccessHidden(true)
		})
	})
}

func (t *turnCard) trigger(name func() string) ui.Element {
	return button.Button(name, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Compact}, Content: func() {}}).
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
				motion.Animate(motion.PoseTransition(disclosureMotion), false),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					if on() {
						return s.TextColor(tok.Text.Secondary)
					}
					return s.TextColor(tok.Text.Muted)
				}))
	})
}

func (t *turnCard) disclosure(preview bool) ui.Element {
	tr := &ui.Transition{Animation: disclosureMotion, Opacity: true, ClipInset: true}
	cut := s.ClipInset(s.Inset{Bottom: 100, Percent: true})
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Shrink(0), s.BorderWidth(theme.BorderWidthBase, 0, 0, 0),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			bg := tok.Surface.Subtle
			if preview {
				bg = tok.Surface.Inset
			}
			return s.Of(s.Background(tok.RestingSurface(bg)), s.BorderColor(tok.Border.Hairline))
		}), s.Enter(s.Opacity(0), cut), s.Exit(s.Opacity(0), cut), motion.Animate(tr, false))
}

func (t *turnCard) mountBody() {
	t.body = t.disclosure(false)
	t.focused = ""
	t.body.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || k.Key != ui.KeyEscape || !t.vis.Peek().Disclosable {
			return false
		}
		t.change(func(st *State) { st.Expanded = false })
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
			switch diffviewercore.ResolveTurnFocusRecovery(t.snapshot.Peek().keys, vis.VisibleCount, t.focused, vis.Expanded, t.dis.isDisabled(), true, false, vis.HasOverflow, t.state != nil, vis.Disclosable) {
			case diffviewercore.FocusRecoverHeader:
				t.header.Focus()
			case diffviewercore.FocusRecoverToggleMore:
				t.toggle.Focus()
			}
		}, slices.Equal[[]string])
		ui.For(keys, func(key string) string { return key }, func(key string) { t.row(key) })
		ui.Show(func() bool { return t.vis.Get().HasOverflow || t.o.OnOpenAll != nil }, func() { t.footer() })
	})
}

func (t *turnCard) action(text func() string, icon func() *ui.SVG) ui.Element {
	return button.Button(text, button.Options{Icon: icon, Style: button.Style{Variant: button.Quiet, Size: button.Small}}).
		Style(s.Height(diffviewercore.RowActionSize), s.Padding(0, theme.SpaceInline), theme.Style(func(tok *theme.Tokens) s.Attr { return s.FontSize(tok.Typography.Caption) })).FocusRingOffset(-1)
}

func (t *turnCard) footer() {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(footerMinHeight), s.Padding(theme.SpaceMicro, theme.SpaceControl), s.Gap(theme.SpaceInline), s.Align(s.Center),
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
			bindAction(t.toggle, t.dis, func() uint64 { return t.revision() }, func() {
				t.change(func(st *State) { st.ShowAll = !st.ShowAll })
			})
		})
		ui.Spacer()
		if t.o.OnOpenAll != nil {
			bindAction(t.action(label("turnChangesOpenAll"), icons.FileDiff), t.dis, func() uint64 { return t.revision() }, t.o.OnOpenAll)
		}
	})
}
