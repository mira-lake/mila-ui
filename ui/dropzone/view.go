package dropzone

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
// Return selected paths to the UI thread and call State.EnqueuePickedPaths
// to prepare them under the shared budget while the request remains current.
type PickerFunc func(req PickerRequest)

// Options configures the visual presentation, constraints, and host hooks of a FileDropzone.
// Whenever a *Func field is non-nil, it overrides its static counterpart reactively.
type Options struct {
	// StateFunc optionally overrides the State parameter reactively.
	StateFunc func() *State
	// Label overrides the primary prompt heading.
	Label     string
	LabelFunc func() string
	// Description overrides the secondary prompt guidance line.
	Description     string
	DescriptionFunc func() string
	// Note overrides the tertiary constraints caption shown when expanded.
	Note     string
	NoteFunc func() string
	// DropLabel overrides the primary prompt heading while a file hovers over the target.
	DropLabel     string
	DropLabelFunc func() string
	// Accept restricts accepted extensions and media types (for example, ".pdf,image/*").
	Accept     string
	AcceptFunc func() string
	// SingleFile restricts selection to one file and replaces any prior file on a new selection.
	SingleFile     bool
	SingleFileFunc func() bool
	// MaxFiles caps selection size in multi-file mode. Zero and negative values default to 5.
	MaxFiles     int
	MaxFilesFunc func() int
	// MaxSize caps individual file size in bytes. Files above a positive limit
	// appear as StatusFailed. Zero and negative values disable this limit.
	MaxSize     int64
	MaxSizeFunc func() int64
	// ListPlacement places selected rows below or inside the drop target border.
	ListPlacement     ListPlacement
	ListPlacementFunc func() ListPlacement
	// CompactAt folds the prompt into a slim horizontal strip once at least CompactAt files are present (when > 0).
	CompactAt     int
	CompactAtFunc func() int
	// Accent overrides the active drag/progress emphasis color; zero uses the window action tokens.
	Accent     s.Color
	AccentFunc func() s.Color
	// Disabled blocks click, drag-drop, paste, retry, and remove interactions.
	Disabled     bool
	DisabledFunc func() bool
	// ReduceMotion disables spring travel, shake cues, and progress smoothing in addition to system preferences.
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	// OnPickFiles opens a native file dialog when the user activates the prompt button.
	// When nil, activating the prompt surfaces PickerUnavailableMessage instead of faking selection.
	OnPickFiles PickerFunc
	// PickerUnavailableMessage overrides the boundary message shown when OnPickFiles is nil.
	PickerUnavailableMessage     string
	PickerUnavailableMessageFunc func() string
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

var (
	dropzoneRootBase = s.Of(
		s.Width(s.Fill),
		s.MinWidth(0),
	)
	dropzoneZoneBase = s.Of(
		s.Width(s.Fill),
		s.MinWidth(0),
	)
	dropzoneErrorRowBase = s.Of(
		s.Direction(s.Horizontal),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(10, 2, 0, 2),
		s.Gap(6),
		s.Align(s.Start),
	)
	dropzoneErrorIconWrapBase = s.Of(
		s.Padding(2, 0, 0, 0),
		s.NoShrink(true),
	)
	dropzoneErrorTextBase = s.Of(
		s.Grow(1),
		s.MinWidth(0),
		s.LineHeight(1.45),
	)
)

type dropzoneView struct {
	c       *ui.Context
	options Options

	// Resolved reactive option readers.
	activeState   *ui.Memo[*State]
	labelRead     func() string
	descRead      func() string
	noteRead      func() string
	dropLabelRead func() string
	acceptRead    func() string
	singleRead    func() bool
	maxFilesRead  func() int
	maxSizeRead   func() int64
	placementRead func() ListPlacement
	compactAtRead func() int
	accentRead    func() s.Color
	ownDisRead    func() bool
	pickerMsgRead func() string

	// Reactive environment & derived state.
	probe          *paintutil.HostProbe
	tokReader      ui.Reader[*theme.Tokens]
	rtlReader      ui.Reader[bool]
	winHidden      ui.Reader[bool]
	winActive      ui.Reader[bool]
	inView         ui.Reader[bool]
	stateClosed    *ui.Memo[bool]
	ownDisabled    *ui.Memo[bool]
	effDisabled    *ui.Memo[bool]
	available      *ui.Memo[bool]
	effReduced     *ui.Memo[bool]
	inside         *ui.Memo[bool]
	compact        *ui.Memo[bool]
	itemCount      *ui.Memo[int]
	errorMsg       *ui.Memo[string]
	errorSeq       *ui.Memo[uint64]
	promptMemo     *ui.Memo[*promptText]
	listSnapMemo   *ui.Memo[*listSnap]
	feedbackCanvas ui.Element

	// Interactive signals.
	dragging      *ui.Signal[bool]
	zoneHovered   *ui.Signal[bool]
	promptHovered *ui.Signal[bool]
	pointerNormX  *ui.Signal[float32]
	pointerNormY  *ui.Signal[float32]
	liveErrorSeq  *ui.Signal[uint64]

	// Elements, focus slots, and paint state.
	root        ui.Element
	inner       ui.Element
	zone        ui.Element
	triggerSlot handlepool.Slot
	retrySlots  handlepool.Slots[string]
	removeSlots handlepool.Slots[string]
	dashPath    ui.Path

	// Feedback & focus restoration bookkeeping (UI-thread only).
	fallback              *State
	owner                 *State
	ownerGen              uint64
	seenAnnounceSeq       uint64
	seenErrorSeq          uint64
	hadFocus              bool
	firstFrameDone        bool
	alive                 bool
	userActivating        bool
	userActionRev         uint64
	paintSeq              uint64
	lastLocalX            float32
	lastLocalY            float32
	hasLastLocal          bool
	pendingToken          uint64
	pendingGotFrame       bool
	pendingFrameTime      time.Time
	pendingVerified       bool
	pendingFlushScheduled bool
	pendingAnnSeq         uint64
	pendingAnnText        string
	pendingErrSeq         uint64
	pendingFocus          bool
	pendingFocusID        string
	pendingFocusGen       uint64
}

func resolveAccentColor(override s.Color, tok *theme.Tokens) s.Color {
	if override.A != 0 || override.Themed() {
		return override
	}
	if tok.Mode != theme.AppearanceLight {
		return tok.Action.InlineText
	}
	return tok.Action.Primary
}

// View renders a FileDropzone bound to s with options o.
// If s is nil (and Options.StateFunc returns nil), the view owns a fallback
// State for the lifetime of the mounted element.
// When both State and Options.OnUpload are nil, Options.OnChange delivers only
// []ItemSummary metadata. To access in-memory pasted bytes, retain a State or
// supply Options.OnUpload.
func View(s *State, o Options) ui.Element {
	c := ui.Current()
	v := &dropzoneView{
		c:             c,
		options:       o,
		winHidden:     c.WindowHidden(),
		winActive:     c.WindowActive(),
		dragging:      ui.NewSignal(false).OwnedWrite(),
		zoneHovered:   ui.NewSignal(false).OwnedWrite(),
		promptHovered: ui.NewSignal(false).OwnedWrite(),
		pointerNormX:  ui.NewSignal(float32(0.5)).OwnedWrite(),
		pointerNormY:  ui.NewSignal(float32(0.35)).OwnedWrite(),
		liveErrorSeq:  ui.NewSignal(uint64(0)).OwnedWrite(),
		alive:         true,
	}

	var stateRead func() *State
	if o.StateFunc != nil {
		m := ui.NewMemo(o.StateFunc)
		stateRead = m.Get
	} else {
		stateRead = func() *State { return s }
	}
	v.activeState = ui.NewMemo(func() *State {
		cur := stateRead()
		if cur == nil {
			if v.fallback == nil {
				v.fallback = NewState()
			}
			return v.fallback
		}
		if v.fallback != nil {
			v.fallback.Close()
			v.fallback = nil
		}
		return cur
	})
	ui.OnCleanup(func() {
		v.alive = false
		v.triggerSlot.Release()
		v.retrySlots.Clear()
		v.removeSlots.Clear()
		if v.fallback != nil {
			v.fallback.Close()
			v.fallback = nil
		}
	})

	v.labelRead = readers.Value(o.Label, o.LabelFunc)
	v.descRead = readers.Value(o.Description, o.DescriptionFunc)
	v.noteRead = readers.Value(o.Note, o.NoteFunc)
	v.dropLabelRead = readers.Value(o.DropLabel, o.DropLabelFunc)
	v.acceptRead = readers.Value(o.Accept, o.AcceptFunc)
	v.singleRead = readers.Value(o.SingleFile, o.SingleFileFunc)
	v.maxFilesRead = readers.Value(o.MaxFiles, o.MaxFilesFunc)
	v.maxSizeRead = readers.Value(o.MaxSize, o.MaxSizeFunc)
	v.placementRead = readers.Live(o.ListPlacement, o.ListPlacementFunc)
	v.compactAtRead = readers.Value(o.CompactAt, o.CompactAtFunc)
	v.accentRead = readers.Live(o.Accent, o.AccentFunc)
	v.ownDisRead = readers.Value(o.Disabled, o.DisabledFunc)
	v.pickerMsgRead = readers.Value(o.PickerUnavailableMessage, o.PickerUnavailableMessageFunc)
	reduceBase := mount.LiveReduced(o.ReduceMotion, o.ReduceMotionFunc)

	// Root never sets Disabled, Draw, DrawOver, OnHover, OnPointer, or
	// ObserveInput so caller-owned slots and Disabled bindings stay intact.
	root := ui.Column().BaseStyle(dropzoneRootBase).Role(ui.RoleGroup).DimDisabled(false)
	v.root = root
	v.probe = paintutil.ObserveHost(root)
	v.feedbackCanvas, _ = paintutil.PassiveCanvas(root, paintutil.ProbeStyle)
	v.feedbackCanvas.Draw(v.observeFeedback)
	v.tokReader = v.probe.Tokens()
	v.rtlReader = mount.WatchRTL(c, root)
	v.inView = root.InView(ui.InViewOptions{})

	v.stateClosed = ui.NewMemo(func() bool {
		st := v.activeState.Get()
		_ = st.version()
		return st.core.Closed()
	})
	v.ownDisabled = ui.NewMemo(func() bool {
		dis := v.ownDisRead()
		closed := v.stateClosed.Get()
		return dis || closed
	})
	v.effDisabled = ui.NewMemo(func() bool {
		own := v.ownDisabled.Get()
		inh := v.probe.Get()
		return own || inh
	})
	v.available = ui.NewMemo(func() bool {
		dis := v.effDisabled.Get()
		hid := v.winHidden.Get()
		vis := v.inView.Get()
		return !dis && !hid && vis
	})
	v.effReduced = ui.NewMemo(func() bool {
		red := reduceBase.Get()
		avail := v.available.Get()
		active := v.winActive.Get()
		return red || !avail || !active
	})

	v.itemCount = ui.NewMemo(func() int {
		st := v.activeState.Get()
		_ = st.version()
		return st.core.Len()
	})
	v.inside = ui.NewMemo(func() bool {
		return v.placementRead() == ListInside
	})
	v.compact = ui.NewMemo(func() bool {
		at := v.compactAtRead()
		n := v.itemCount.Get()
		return at > 0 && n >= at
	})
	v.errorMsg = ui.NewMemo(func() string {
		st := v.activeState.Get()
		_ = st.version()
		if st.core.Closed() {
			return ""
		}
		return st.core.Error()
	})
	v.errorSeq = ui.NewMemo(func() uint64 {
		st := v.activeState.Get()
		_ = st.version()
		return st.core.ErrorSeq()
	})
	v.promptMemo = ui.NewMemoFunc(func() *promptText {
		locale := i18n.ResolveLocaleIn(c)
		label := v.labelRead()
		desc := v.descRead()
		dropCopy := v.dropLabelRead()
		noteCopy := v.noteRead()
		accept := v.acceptRead()
		single := v.singleRead()
		maxFiles := dropzonecore.EffectiveMaxFiles(single, v.maxFilesRead())
		value := computePromptLabels(locale, label, desc, dropCopy, noteCopy, accept, single, maxFiles, o.OnUpload != nil)

		return &value
	}, func(a, b *promptText) bool { return *a == *b })

	root.Label(func() string { return v.promptMemo.Get().heading })

	// Sync State rules and locale reactively whenever options, locale, or State change.
	v.watchRulesSync()

	// Build shared O(1) row snapshot memo.
	v.initListSnap()

	root.Children(func() {
		inner := ui.Column().BaseStyle(dropzoneRootBase).Disabled(v.ownDisabled).DimDisabled(false)
		v.inner = inner
		inner.OnHover(func(over bool) {
			v.zoneHovered.Set(over && v.availableNow())
		})
		inner.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods == ui.Cmd && ev.Key == ui.KeyV && !ev.Repeat {
				if !v.availableNow() || c.FocusTakesText() {
					return false
				}
				return v.pasteFiles()
			}
			return false
		})
		inner.Children(func() {
			v.mountZone()
			v.mountErrorRow()
			ui.Show(func() bool {
				in := v.inside.Get()
				cnt := v.itemCount.Get()
				return !in && cnt > 0
			}, func() {
				v.mountList(false)
			})
			v.mountPasteShortcut()
		})
	})

	// Wire focus, availability reset, and one-shot feedback/focus coordinator.
	v.watchLifecycleAndFeedback()

	return root
}

type rulesSyncKey struct {
	state      *State
	locale     string
	accept     string
	singleFile bool
	maxFiles   int
	maxSize    int64
}

func (v *dropzoneView) watchRulesSync() {
	readers.WatchSnapshot(func() rulesSyncKey {
		st := v.activeState.Get()
		loc := i18n.ResolveLocaleIn(v.c)
		acc := v.acceptRead()
		single := v.singleRead()
		mf := v.maxFilesRead()
		ms := v.maxSizeRead()
		return rulesSyncKey{
			state:      st,
			locale:     loc,
			accept:     acc,
			singleFile: single,
			maxFiles:   mf,
			maxSize:    ms,
		}
	}, func(next, _ rulesSyncKey) {
		if next.state == nil || next.state.core.Closed() {
			return
		}
		next.state.Configure(Rules{
			Accept:     next.accept,
			SingleFile: next.singleFile,
			MaxFiles:   next.maxFiles,
			MaxSize:    next.maxSize,
			Locale:     next.locale,
			OnUpload:   v.options.OnUpload,
			OnChange:   v.options.OnChange,
			OnRemove:   v.options.OnRemove,
		})
		next.state.drainAsync()
	})
}

func (v *dropzoneView) mountZone() {
	zone := ui.Column().BaseStyle(dropzoneZoneBase).Disabled(v.ownDisabled).DimDisabled(false)
	v.zone = zone

	initRadius := ui.Untrack(func() float32 {
		tok := v.tokReader.Peek()
		if v.compact.Peek() {
			return tok.Radius.Panel
		}
		return theme.OuterRadius(tok.Radius.Panel, 12)
	})
	zoneRadius := newTrackedAnimated(initRadius, smoothSpring, func() float32 {
		tok := v.tokReader.Get()
		if v.compact.Get() {
			return tok.Radius.Panel
		}
		return theme.OuterRadius(tok.Radius.Panel, 12)
	}, v.effReduced.Get)

	zoneNudge := newRefusalNudge(v.errorSeq.Get, v.effReduced.Get, v.rtlReader.Get, false)

	zone.Style(
		s.Radius(func() float32 { return zoneRadius.Get() }),
		s.Dynamic(func() s.Attr {
			tok := v.tokReader.Get()
			dis := v.effDisabled.Get()
			drag := v.dragging.Get()
			hov := v.promptHovered.Get()
			bg := tok.Surface.Base
			if dis {
				bg = tok.Disabled.Surface
			} else if drag {
				bg = tok.Selection.Surface
			} else if hov {
				bg = tok.Action.SecondaryHover
			}
			return s.Of(
				s.Background(bg),
				s.Disabled(s.Background(tok.Disabled.Surface)),
			)
		}),
		ui.LivePose(ui.AnimatedPose{X: zoneNudge}),
	)

	// Record plain local pointer coordinates on ordinary hover moves without
	// writing reactive signals (zero repaints when idle); seed glow coordinates
	// on file drag enter and update reactively only while dragging.
	zone.OnPointerMove(func(lx, ly float32) {
		v.lastLocalX = lx
		v.lastLocalY = ly
		v.hasLastLocal = true
	})
	zone.OnFileDragOver(func(over bool) {
		if !v.availableNow() {
			v.dragging.Set(false)
			return
		}
		if over && v.hasLastLocal {
			v.updatePointerNormLocal(v.lastLocalX, v.lastLocalY)
		}
		v.dragging.Set(over)
	})
	zone.OnFileDragMove(func(at ui.Point) {
		if !v.availableNow() {
			return
		}
		if lx, ly, ok := zone.WindowToLocal(at.X, at.Y); ok {
			v.lastLocalX = lx
			v.lastLocalY = ly
			v.hasLastLocal = true
			v.updatePointerNormLocal(lx, ly)
		}
	})

	// Register/unregister OnFileDrop live with availability so drops are rejected
	// across all unavailability causes (option, ancestor, late ancestor, route,
	// scroll offscreen, window hidden) without marking the prompt button disabled
	// when merely scrolled out of view.
	ui.Watch(v.available.Get, func(avail, _ bool) {
		if avail {
			zone.OnFileDrop(v.handleFileDrop)
		} else {
			zone.OnFileDrop(nil)
			v.dragging.Set(false)
			v.zoneHovered.Set(false)
			v.promptHovered.Set(false)
		}
	})

	zone.Children(func() {
		v.mountPrompt(zoneRadius)
		ui.Show(func() bool {
			in := v.inside.Get()
			cnt := v.itemCount.Get()
			return in && cnt > 0
		}, func() {
			v.mountList(true)
		})
	})

	v.attachTargetOverlay(zone, zoneRadius)
}

func (v *dropzoneView) mountErrorRow() {
	ui.Show(func() bool {
		return v.errorMsg.Get() != ""
	}, func() {
		row := ui.Row().BaseStyle(dropzoneErrorRowBase)
		ui.Watch(func() bool {
			avail := v.available.Get()
			liveSeq := v.liveErrorSeq.Get()
			errSeq := v.errorSeq.Get()
			return avail && liveSeq != 0 && liveSeq == errSeq
		}, func(isAlert, _ bool) {
			if isAlert {
				row.Role(ui.RoleAlert)
			} else {
				row.Role(ui.RoleNone)
			}
			row.AccessHidden(false)
		})
		row.Children(func() {
			ui.Box().BaseStyle(dropzoneErrorIconWrapBase).Children(func() {
				ui.Icon(icons.CircleAlert()).Style(
					s.Size(14, 14),
					paintutil.DangerText(v.tokReader),
				).AccessHidden(true)
			})
			ui.Text(v.errorMsg).Style(
				dropzoneErrorTextBase,
				paintutil.BodySize(v.tokReader),
				paintutil.DangerText(v.tokReader),
			)
		})
	})
}

func (v *dropzoneView) sampleAccent() (color s.Color) {
	readers.Untrack(func() { color = v.accentRead() })
	return color
}
