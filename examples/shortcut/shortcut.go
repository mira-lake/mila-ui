// Package shortcutexamples contains canonical, compilable Mila UI shortcut keycap and recorder examples.
package shortcutexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Row holds host-owned binding state for one shortcut recorder row.
type Row struct {
	ID      string
	Title   string
	Scope   string
	Default shortcut.Chord
	Chord   *ui.Signal[shortcut.Chord]
}

// SingleModel holds host-owned state for ShortcutRecorder01.
// Call Close when retiring the owning view model.
type SingleModel struct {
	Chord         *ui.Signal[shortcut.Chord]
	RecorderState shortcut.RecorderState
}

// Close releases retained recorder state.
func (m *SingleModel) Close() {
	m.RecorderState.Reset()
}

// Host manages binding rows, recorder states, and the shared BindingIndex.
// Call Close when retiring the owning view model.
type Host struct {
	rows   []Row
	states map[string]*shortcut.RecorderState
	index  *ui.Signal[*shortcut.BindingIndex]
	onEdit func(shortcut.ChangeDetail)
}

// NewHost initializes a Host with rows and builds its initial BindingIndex.
func NewHost(rows []Row, onEdit func(shortcut.ChangeDetail)) *Host {
	h := &Host{
		rows:   rows,
		states: make(map[string]*shortcut.RecorderState, len(rows)),
		onEdit: onEdit,
	}
	h.RebuildIndex()
	return h
}

// Close releases every retained RecorderState owned by this host.
func (h *Host) Close() {
	for _, st := range h.states {
		st.Reset()
	}
}

// CurrentBindings snapshots every row's current binding for indexing.
func (h *Host) CurrentBindings() []shortcut.Binding {
	out := make([]shortcut.Binding, len(h.rows))
	for i := range h.rows {
		r := &h.rows[i]
		out[i] = shortcut.Binding{
			ID:    r.ID,
			Label: r.Title,
			Scope: r.Scope,
			Chord: r.Chord.Peek(),
		}
	}
	return out
}

// RebuildIndex recomputes the shared binding index after a binding change.
func (h *Host) RebuildIndex() {
	idx := shortcut.IndexBindings(h.CurrentBindings(), nil)
	if h.index == nil {
		h.index = ui.NewSignal(idx)
	} else {
		h.index.Set(idx)
	}
}

// BindingIndex returns the shared reactive binding index signal.
func (h *Host) BindingIndex() *ui.Signal[*shortcut.BindingIndex] {
	return h.index
}

// RecorderState returns the retained RecorderState for id.
func (h *Host) RecorderState(id string) *shortcut.RecorderState {
	if h.states[id] == nil {
		h.states[id] = &shortcut.RecorderState{}
	}
	return h.states[id]
}

// ApplyShortcutChange handles single-recorder changes.
func (h *Host) ApplyShortcutChange(detail shortcut.ChangeDetail) {
	if h.onEdit != nil {
		h.onEdit(detail)
	}
}

// ResolveScopedChange updates the shared binding index after a scoped row changes.
func (h *Host) ResolveScopedChange(detail shortcut.ChangeDetail) {
	h.RebuildIndex()
	if h.onEdit != nil {
		h.onEdit(detail)
	}
}

// ShortcutKeys01 demonstrates standalone keycaps and live-pressed chord rendering.
//
//mila:example ShortcutKeys-01
func ShortcutKeys01() {
	chord := shortcut.NewChord(shortcut.PrimaryModifier(shortcut.PlatformAuto)|ui.Shift, ui.KeyF)
	ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
		shortcut.Kbd("Esc", shortcut.KbdOptions{
			Size:  shortcut.CapMedium,
			Muted: prop.False,
		}).Label("Escape")
		shortcut.Keys(chord, shortcut.KeysOptions{
			Platform:    shortcut.PlatformAuto,
			Size:        shortcut.CapMedium,
			LivePressed: true,
			Muted:       prop.False,
		})
	})
}

// ShortcutRecorder01 demonstrates a single shortcut recorder with clear and reset actions.
//
//mila:example ShortcutRecorder-01
func ShortcutRecorder01(model *SingleModel, host *Host) {
	// Retain model.Chord (ui.NewSignal(shortcut.MustParseChord("Ctrl+K"))) and model.RecorderState
	// on the owning model, and call model.RecorderState.Reset() to detach active capture.
	shortcut.Recorder(model.Chord, &model.RecorderState, shortcut.RecorderOptions{
		BindingID:      prop.Str("command.palette"),
		Label:          prop.Str("Command Palette: Toggle"),
		Platform:       shortcut.PlatformAuto,
		Clearable:      true,
		HasReset:       prop.True,
		ResetValue:     func() shortcut.Chord { return shortcut.NewChord(ui.Cmd, ui.KeyK) },
		AllowSingleKey: false,
		OnChange:       host.ApplyShortcutChange,
	})
}

// ShortcutRecorder02 demonstrates scoped shortcut rows sharing a host-owned precomputed BindingIndex.
//
//mila:example ShortcutRecorder-02
func ShortcutRecorder02(rows []Row, host *Host) {
	// Bindings carry stable IDs and When scopes so disjoint contexts allow identical keys.
	// Call Reset() on each retained *shortcut.RecorderState (or host.Close()) to detach active capture.
	// The host owns and rebuilds this index via shortcut.IndexBindings(host.CurrentBindings(), nil)
	// on initialization and whenever a chord is recorded, cleared, reset, replaced on conflict, or rescoped.
	// row.Chord and the shared binding index are signals.
	bindingIndex := host.BindingIndex()
	for i := range rows {
		row := &rows[i]
		state := host.RecorderState(row.ID)
		opts := shortcut.RecorderOptions{
			BindingID:          prop.Str(row.ID),
			Scope:              prop.Str(row.Scope),
			Label:              prop.Str(row.Title),
			Platform:           shortcut.PlatformAuto,
			Compact:            true,
			AutoHideActions:    true,
			HideConflictBanner: true,
			Clearable:          true,
			HasReset:           prop.True,
			ResetValue:         func() shortcut.Chord { return row.Default },
			BindingIndex:       bindingIndex.Get,
			OnChange:           host.ResolveScopedChange,
		}
		ui.Column().Key(row.ID).Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center)).Children(func() {
				ui.Text(row.Title)
				shortcut.Recorder(row.Chord, state, opts)
			})
			ui.Show(state.HasConflict, func() {
				shortcut.ConflictBanner(row.Chord, state, opts)
			})
		})
	}
}

// ShortcutRecorder03 demonstrates compact single-line shortcut rows adapting to narrow parent widths.
//
//mila:example ShortcutRecorder-03
func ShortcutRecorder03(rows []Row, host *Host, parentWidth ui.Reader[float32]) {
	// Fit against the parent content width. Allow long chords to move to a second line.
	// Call Reset() on each retained *shortcut.RecorderState (or host.Close()) to detach active capture.
	// The host owns and rebuilds this index via shortcut.IndexBindings(host.CurrentBindings(), nil)
	// on initialization and whenever a chord is recorded, cleared, reset, replaced on conflict, or rescoped.
	// row.Chord and the shared binding index are signals.
	bindingIndex := host.BindingIndex()
	for i := range rows {
		row := &rows[i]
		state := host.RecorderState(row.ID)
		opts := shortcut.RecorderOptions{
			BindingID:          prop.Str(row.ID),
			Scope:              prop.Str(row.Scope),
			Label:              prop.Str(row.Title),
			Platform:           shortcut.PlatformAuto,
			Size:               theme.ControlSmall,
			Compact:            true,
			AutoHideActions:    true,
			HideConflictBanner: true,
			Clearable:          true,
			HasReset:           prop.True,
			ResetValue:         func() shortcut.Chord { return row.Default },
			BindingIndex:       bindingIndex.Get,
			OnChange:           host.ResolveScopedChange,
		}
		ui.Column().Key(row.ID).Style(style.Width(style.Fill), style.Gap(6), style.Padding(5, 12)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.GapX(10), style.GapY(4)).Children(func() {
				ui.Row().Style(style.Basis(116), style.Grow(1), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.GapX(8), style.GapY(3)).Children(func() {
					ui.Text(row.Title).Style(
						style.FontSize(13), style.FontWeight(500), style.SingleLine(true),
						style.Ellipsis("…"), style.MinWidth(0), style.MaxWidth(style.Percent(100)),
					).Tooltip(row.Title)
					ui.Show(func() bool { return row.Scope != "Always" || parentWidth.Get() > 330 }, func() {
						tokens := theme.TokensOf()
						ui.Text(row.Scope).Style(
							style.Font(func() string { return tokens.Get().Typography.MonoFont }),
							style.FontSize(11), style.SingleLine(true), style.Ellipsis("…"),
							style.MinWidth(0), style.MaxWidth(style.Percent(100)), style.NoShrink(true),
						)
					})
				})
				shortcut.Recorder(row.Chord, state, opts).Style(style.MarginStart(style.AutoMargin))
			})
			ui.Show(state.HasConflict, func() {
				shortcut.ConflictBanner(row.Chord, state, opts)
			})
		})
	}
}
