package dropzone

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ListPlacement controls whether selected file rows appear below or inside the drop target.
type ListPlacement uint8

const (
	// ListBelow renders the file list beneath the drop target.
	ListBelow ListPlacement = iota
	// ListInside renders the file list inside the drop target border below the prompt.
	ListInside
)

// PickerRequest describes a native file-selection dialog request initiated from the drop target.
type PickerRequest struct {
	// Title is the suggested dialog title.
	Title string
	// Accept is the raw accept string configured on the dropzone.
	Accept string
	// Filter holds parsed extensions and MIME patterns from Accept.
	Filter FilterSpec
	// Multiple reports whether selecting multiple files is allowed.
	Multiple bool
}

// PickerFunc opens a platform file picker for req.
// Selected local file paths should be prepared via PreparePaths off the UI thread
// (or delivered via State.AddPaths on the UI thread).
type PickerFunc func(req PickerRequest)

// Options configures the visual presentation, constraints, and host hooks of a FileDropzone.
type Options struct {
	// Label overrides the primary prompt heading.
	Label string
	// Description overrides the secondary prompt guidance line.
	Description string
	// Note overrides the tertiary constraints caption shown when expanded.
	Note string
	// DropLabel overrides the primary prompt heading while a file hovers over the target.
	DropLabel string
	// Accept restricts accepted extensions and media types (for example, ".pdf,image/*").
	Accept string
	// SingleFile restricts selection to one file and replaces any prior file on a new selection.
	SingleFile bool
	// MaxFiles caps selection size in multi-file mode. Zero and negative values default to 5.
	MaxFiles int
	// MaxSize caps individual file size in bytes. Files above a positive limit
	// appear as StatusFailed. Zero and negative values disable this limit.
	MaxSize int64
	// ListPlacement places selected rows below or inside the drop target border.
	ListPlacement ListPlacement
	// CompactAt folds the prompt into a slim horizontal strip once at least CompactAt files are present (when > 0).
	CompactAt int
	// Accent overrides the active drag/progress emphasis color; zero uses the window action tokens.
	Accent ui.Color
	// Disabled blocks click, drag-drop, paste, retry, and remove interactions.
	Disabled bool
	// ReduceMotion disables spring travel, shake cues, and progress smoothing in addition to system preferences.
	ReduceMotion bool
	// OnPickFiles opens a native file dialog when the user activates the prompt button.
	// When nil, activating the prompt surfaces PickerUnavailableMessage instead of faking selection.
	OnPickFiles PickerFunc
	// PickerUnavailableMessage overrides the boundary message shown when OnPickFiles is nil.
	PickerUnavailableMessage string
	// OnUpload starts host-owned upload execution for newly added or retried files.
	// When nil, added files remain plain local selections (StatusNone).
	OnUpload UploadHandler
	// OnChange runs when the selection list changes or an upload attempt starts, completes, or fails.
	// It receives detached metadata without file bytes. Intermediate SetProgress ticks are silent.
	OnChange func([]ItemSummary)
	// OnRemove runs for a successful State.Remove, including removal from the view.
	// Clear and Replace do not call it. The callback receives a borrowed Thumbnail
	// pointer. Removal can release its owned pixels before the callback runs.
	OnRemove func(Item)
}

type viewLocal struct {
	pool            *handlepool.Pool
	owner           *State
	ownerGen        uint64
	fallback        *State
	scope           ui.Handle
	trigger         ui.Handle
	rows            map[string]*rowHandles
	itemsGen        uint64
	dashPath        ui.Path
	hovered         bool
	focusInside     bool
	lateDisabled    bool
	pointerNorm     [2]float32
	pending, ready  []viewAction
	liveAnnounceSeq uint64
	seenAnnounceSeq uint64
	liveErrorSeq    uint64
	seenErrorSeq    uint64
	skippedShake    uint64
}

// Close returns view and row handles when the dropzone unmounts.
func (l *viewLocal) Close() error {
	l.resetRows()
	l.pool.Put(l.scope)
	l.pool.Put(l.trigger)
	if l.fallback != nil {
		l.fallback.Close()
	}
	return nil
}

func (l *viewLocal) resetRows() {
	for _, row := range l.rows {
		l.pool.Put(row.retry)
		l.pool.Put(row.remove)
	}
	clear(l.rows)
}

func (l *viewLocal) syncRows(s *State) {
	if l.owner != s {
		l.resetRows()
		l.owner = s
		l.ownerGen++
		l.pending, l.ready = nil, nil
		l.hovered, l.focusInside = false, false
		l.liveAnnounceSeq = 0
		l.seenAnnounceSeq = 0
		l.liveErrorSeq = 0
		l.seenErrorSeq = 0
		l.skippedShake = 0
	}
	if l.itemsGen == s.core.Gen() {
		return
	}
	l.itemsGen = s.core.Gen()
	if len(l.rows) == 0 {
		return
	}
	items := s.core.LiveItems()
	active := make(map[string]struct{}, len(items))
	for i := range items {
		active[items[i].ID] = struct{}{}
	}
	for id, row := range l.rows {
		if _, ok := active[id]; !ok {
			l.pool.Put(row.retry)
			l.pool.Put(row.remove)
			delete(l.rows, id)
		}
	}
}

type view struct {
	state                   *State
	local                   *viewLocal
	options                 Options
	accent                  ui.Color
	available, reduced, rtl bool
	inside, compact         bool
	prompt                  promptText
}

// View renders a FileDropzone bound to s with options o.
// Set c.Key before calling when multiple dropzones can appear under the same parent.
// If s is nil, the view owns its state for the lifetime of the mounted element.
// When both s and Options.OnUpload are nil, Options.OnChange delivers only
// []ItemSummary metadata. To access in-memory pasted bytes, retain a State or
// supply Options.OnUpload.
func View(c *ui.Context, s *State, o Options) ui.Element {
	root := ui.Column(c).FillWidth().MinWidth(0).Role(ui.RoleGroup)
	local := ui.Local(root, "dropzone-local", func() viewLocal {
		p := handlepool.For(c)
		return viewLocal{
			pool:        p,
			scope:       p.Take(),
			trigger:     p.Take(),
			rows:        make(map[string]*rowHandles),
			pointerNorm: [2]float32{0.5, 0.35},
		}
	})
	if s == nil {
		if local.fallback == nil {
			local.fallback = NewState()
		}
		s = local.fallback
	} else if local.fallback != nil {
		local.fallback.Close()
		local.fallback = nil
	}
	s.Sync(c, o)
	local.syncRows(s)
	root.Disabled(o.Disabled || s.core.Closed()).DimDisabled(false).Bind(&local.scope)
	disabledAtBuild := root.IsDisabled()
	if disabledAtBuild {
		local.lateDisabled = false
	}
	o.Disabled = disabledAtBuild || local.lateDisabled
	available := targetAvailable(c, root, o.Disabled)
	tok := theme.TokensOf(c)
	accent := o.Accent
	if accent.A == 0 {
		accent = tok.Action.Primary
		if tok.Mode != theme.AppearanceLight {
			accent = tok.Action.InlineText
		}
	}
	v := view{
		state: s, local: local, options: o, accent: accent,
		available: available,
		reduced:   motion.Reduced(c, o.ReduceMotion) || !available,
		rtl:       c.Direction() == ui.RightToLeft,
		inside:    o.ListPlacement == ListInside,
		compact:   o.CompactAt > 0 && s.Len() >= o.CompactAt,
		prompt:    promptLabels(c, s, o),
	}
	root.Label(v.prompt.heading)
	focused := available && root.FocusWithin()
	if available && (local.hovered || focused) && !c.FocusTakesText() &&
		c.Shortcut(ui.Cmd, ui.KeyV) && !c.ShortcutRepeated() {
		v.queue(viewAction{kind: pasteFiles})
	}
	root.Children(func() {
		zoneHovered := v.renderZone(c, disabledAtBuild, tok)
		local.hovered = available && (zoneHovered || root.Hovered())
		if errMsg := s.Error(); errMsg != "" && !s.core.Closed() {
			c.Key("error-row")
			row := ui.Row(c).FillWidth().MinWidth(0).Padding(10, 2, 0, 2).Gap(6).AlignItems(ui.Start)
			if available && local.liveErrorSeq == s.core.ErrorSeq() {
				row.Role(ui.RoleAlert)
			}
			row.Children(func() {
				ui.Box(c).Padding(2, 0, 0, 0).Shrink(0).Children(func() {
					ui.Icon(c, icons.CircleAlert()).Size(14, 14).TextColor(tok.Status.Danger.Text).AccessHidden(true)
				})
				ui.Text(c, errMsg).Grow(1).MinWidth(0).
					FontSize(tok.Typography.Body).LineHeight(1.45).TextColor(tok.Status.Danger.Text)
			})
		}

		if !v.inside && s.Len() > 0 {
			v.renderList(c.Key("list-below"), tok)
		}
		if ann := s.Announcement(); ann != "" && !s.core.Closed() {
			status := ui.Box(c.Key("live-status")).Size(1, 1).Clip().Opacity(0)
			if available && local.liveAnnounceSeq == s.core.AnnounceSeq() {
				status.Role(ui.RoleStatus).Label(ann)
			} else {
				status.AccessHidden(true)
			}
		}
	})
	v.collectFeedback(focused || local.focusInside)
	local.focusInside = focused
	v.dispatch(c, root)
	return root
}

func (v *view) renderZone(c *ui.Context, disabledAtBuild bool, tok theme.Tokens) bool {
	zone := ui.Column(c.Key("zone")).FillWidth().MinWidth(0)
	if !disabledAtBuild {
		v.watchInheritedDisable(c, zone)
	}
	dragging := v.available && zone.FileDragOver()
	hovered := v.available && zone.Hovered()
	if v.available {
		if dropped := zone.DroppedFiles(); len(dropped) > 0 {
			// One extra path is sufficient for EnqueuePaths to report overflow.
			paths := dropped[:min(len(dropped), maxPreparationPaths+1)]
			v.queue(viewAction{kind: dropFiles, paths: slices.Clone(paths)})
		}
		v.trackPointer(zone)
	}
	targetRadius := theme.OuterRadius(tok.Radius.Panel, 12)
	if v.compact {
		targetRadius = tok.Radius.Panel
	}
	radius := dropzoneMotion(zone, "zone-radius", targetRadius, smoothSpring, v.reduced)
	zone.Radius(radius)
	applyRefusalNudge(zone, v.state.core.ErrorSeq(), &v.local.skippedShake, v.reduced, v.rtl)
	var promptHover bool
	zone.Children(func() {
		rowsInside := v.inside && v.state.Len() > 0
		promptHover = v.renderPrompt(c, radius, dragging, rowsInside, tok)
		if rowsInside {
			v.renderList(c.Key("list-inside"), tok)
		}
	})
	v.drawTarget(zone, radius, dragging, promptHover, tok)
	return hovered
}

func (v *view) trackPointer(zone ui.Element) {
	if px, py, ok := zone.PointerPosition(); ok {
		zb := zone.Bounds()
		if zb.W > 0 && zb.H > 0 {
			v.local.pointerNorm = [2]float32{uimath.Clamp[float32](px/zb.W, 0, 1), uimath.Clamp[float32](py/zb.H, 0, 1)}
		}
	}
}
