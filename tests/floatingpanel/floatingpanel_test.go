package floatingpanel_test

import (
	"errors"
	"image/color"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func constSource(src floatingpanel.Source) func() floatingpanel.Source {
	return func() floatingpanel.Source { return src }
}

type renameFixture struct {
	state        floatingpanel.State
	rowAnchor    floatingpanel.Anchor
	source       *ui.Signal[floatingpanel.Source]
	changes      []floatingpanel.Change
	closedCount  int
	busy         *ui.Signal[bool]
	busyText     *ui.Signal[string]
	multiline    bool
	placement    *ui.Signal[floatingpanel.Placement]
	backdrop     *ui.Signal[floatingpanel.BackdropStyle]
	reduceMotion *ui.Signal[bool]
	adopt        bool
}

func newRenameFixture(t *testing.T, multiline bool) (*renameFixture, *testkit.Harness) {
	t.Helper()
	initSrc := floatingpanel.Source{
		ID:       "session-42/title",
		Revision: 3,
		Value:    "Fix login timeout",
	}
	f := &renameFixture{
		source:       ui.NewSignal(initSrc),
		multiline:    multiline,
		busy:         ui.NewSignal(false),
		busyText:     ui.NewSignal(""),
		placement:    ui.NewSignal(floatingpanel.PlacementAuto),
		backdrop:     ui.NewSignal(floatingpanel.BackdropScrim),
		reduceMotion: ui.NewSignal(true),
		adopt:        true,
	}
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() {
			floatingpanel.Trigger(&f.state, "Rename session", floatingpanel.TriggerOptions{
				OnOpen: func() {
					f.state.OpenDraft(f.state.Anchor(), f.source.Peek())
				},
			}).Key("row-trigger")

			f.rowAnchor.Bind(ui.Button("Session row").Key("custom-row").Style(s.Width(240)).OnClick(func() {
				f.state.OpenDraft(&f.rowAnchor, f.source.Peek())
			}))

			theme.WithReducedMotion(f.reduceMotion, func() {
				ui.DynamicOn(func() [2]uint8 {
					return [2]uint8{uint8(f.placement.Get()), uint8(f.backdrop.Get())}
				}, func(cfg [2]uint8) {
					floatingpanel.TextPanel(&f.state, f.source.Get, floatingpanel.TextPanelOptions{
						PanelOptions: floatingpanel.PanelOptions{
							Title:     prop.Str("Rename session"),
							Subtitle:  prop.Str("Atlas Workspace"),
							Placement: floatingpanel.Placement(cfg[0]),
							Backdrop:  floatingpanel.BackdropStyle(cfg[1]),
							OnClose: func() {
								f.closedCount++
							},
						},
						Label:       prop.Str("Session name"),
						Placeholder: prop.Str("Enter session name"),
						Multiline:   f.multiline,
						Busy:        f.busy.Get,
						BusyText:    f.busyText.Get,
						Actions: func() {
							button.Button("Insert prefix", button.Options{
								Style: button.Style{Variant: button.Neutral, Size: button.Small},
							}).Disabled(f.busy.Get).Key("insert-prefix").OnClick(func() {
								draft := f.state.Draft()
								if !strings.HasPrefix(draft, "atlas-") {
									f.state.ReplaceDraft(f.source.Peek().ID, "atlas-"+draft)
								}
							})
						},
						OnConfirm: func(ch floatingpanel.Change) error {
							if strings.TrimSpace(ch.Value) == "" {
								return errors.New("Name is required")
							}
							f.changes = append(f.changes, ch)
							if f.adopt {
								cur := f.source.Peek()
								cur.Value = ch.Value
								cur.Revision++
								f.source.Set(cur)
							}
							return nil
						},
					}).Key("rename-panel")
				})
			})
		})
	}, testkit.WithSize(840, 560), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	return f, tt
}

func TestSingleLineRenameLifecycleAndHelpers(t *testing.T) {
	f, tt := newRenameFixture(t, false)

	if f.state.IsOpen() {
		t.Fatal("panel should start closed")
	}
	if tt.MotionPending() {
		t.Fatal("closed idle panel must not request frames")
	}

	if err := tt.Click("Rename session"); err != nil {
		t.Fatal(err)
	}
	if !f.state.IsOpen() {
		t.Fatal("clicking trigger did not open panel")
	}
	if !tt.Focused("Session name") {
		t.Fatal("opening TextPanel did not focus input")
	}

	// Single-line open selects all text, so typing replaces it cleanly.
	tt.Type("Migrate auth tokens")
	if got := f.state.Draft(); got != "Migrate auth tokens" {
		t.Fatalf("expected replaced draft, got %q", got)
	}

	// Auxiliary helper button updates draft safely and returns focus to the input.
	if err := tt.Click("Insert prefix"); err != nil {
		t.Fatal(err)
	}
	if got := f.state.Draft(); got != "atlas-Migrate auth tokens" {
		t.Fatalf("expected prefixed draft, got %q", got)
	}
	if !tt.Focused("Session name") {
		t.Fatal("ReplaceDraft did not return focus to the input")
	}

	// Confirm with Enter.
	tt.Key(0, ui.KeyEnter)
	if f.state.IsOpen() {
		t.Fatal("Enter did not close panel after accepted confirmation")
	}
	if len(f.changes) != 1 {
		t.Fatalf("expected 1 change, got %d", len(f.changes))
	}
	want := floatingpanel.Change{ID: "session-42/title", Revision: 3, Value: "atlas-Migrate auth tokens"}
	if f.changes[0] != want {
		t.Fatalf("unexpected change: got %+v, want %+v", f.changes[0], want)
	}
	if !tt.Focused("Rename session") {
		t.Fatal("closing panel did not return focus to trigger")
	}

	// Reopen and confirm unchanged value: closes without invoking OnConfirm again.
	if err := tt.Click("Rename session"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if f.state.IsOpen() {
		t.Fatal("unchanged Enter did not close panel")
	}
	if len(f.changes) != 1 {
		t.Fatalf("unchanged confirmation should not emit request; got %d", len(f.changes))
	}
}

func TestValidationErrorRetainsDraftAndClearsOnEdit(t *testing.T) {
	f, tt := newRenameFixture(t, false)

	if err := tt.Click("Rename session"); err != nil {
		t.Fatal(err)
	}
	tt.Type("   ")
	tt.Key(0, ui.KeyEnter)

	if !f.state.IsOpen() {
		t.Fatal("validation error must keep panel open")
	}
	if f.state.Error() != "Name is required" {
		t.Fatalf("expected error message, got %q", f.state.Error())
	}
	if _, ok := tt.AccessNamed("Name is required"); !ok {
		t.Fatal("error alert should be visible in accessibility tree")
	}
	if !tt.Focused("Session name") {
		t.Fatal("validation error should refocus the input")
	}

	// Typing clears stale validation error.
	tt.Type("Valid title")
	if f.state.Error() != "" {
		t.Fatalf("typing should clear stale error, got %q", f.state.Error())
	}
	src := f.source.Peek()
	want := floatingpanel.Change{ID: src.ID, Revision: src.Revision, Value: "   Valid title"}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if f.state.IsOpen() || f.closedCount != 1 || len(f.changes) != 1 || f.changes[0] != want || !tt.Focused("Rename session") {
		t.Fatalf("retry: open=%v closes=%d changes=%+v anchor focused=%v", f.state.IsOpen(), f.closedCount, f.changes, tt.Focused("Rename session"))
	}
}

func TestReplaceDraftRejectsStaleSourceID(t *testing.T) {
	f, tt := newRenameFixture(t, false)

	if err := tt.Click("Session row"); err != nil {
		t.Fatal(err)
	}
	if ok := f.state.ReplaceDraft("other-session/title", "Wrong target"); ok {
		t.Fatal("ReplaceDraft must reject a mismatched source ID")
	}
	if got := f.state.Draft(); got != "Fix login timeout" {
		t.Fatalf("draft should remain intact after stale replacement, got %q", got)
	}
	if ok := f.state.ReplaceDraft("session-42/title", "Context summary title"); !ok {
		t.Fatal("ReplaceDraft should accept matching source ID")
	}
	if got := f.state.Draft(); got != "Context summary title" {
		t.Fatalf("unexpected draft after matching replacement: %q", got)
	}
}

func TestMultilineEnterAndShortcutConfirm(t *testing.T) {
	f, tt := newRenameFixture(t, true)

	if err := tt.Click("Rename session"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Type("Second line")
	if !f.state.IsOpen() {
		t.Fatal("plain Enter in multiline mode must not submit")
	}
	if !strings.Contains(f.state.Draft(), "\n") {
		t.Fatalf("expected newline in draft, got %q", f.state.Draft())
	}

	tt.Key(ui.Ctrl, ui.KeyEnter)
	if f.state.IsOpen() {
		t.Fatal("Ctrl+Enter did not submit multiline panel")
	}
	if len(f.changes) != 1 || !strings.Contains(f.changes[0].Value, "Second line") {
		t.Fatalf("unexpected multiline submission: %+v", f.changes)
	}
}

func TestEscapeDismissalAndBusyGuardsSubmit(t *testing.T) {
	f, tt := newRenameFixture(t, false)

	if err := tt.Click("Session row"); err != nil {
		t.Fatal(err)
	}
	f.busy.Set(true)
	f.busyText.Set("Generating title...")
	tt.Frame()

	tt.Key(0, ui.KeyEnter)
	if !f.state.IsOpen() {
		t.Fatal("Enter while Busy must not confirm or close")
	}
	if len(f.changes) != 0 {
		t.Fatal("Busy state must block submission")
	}

	tt.Key(0, ui.KeyEscape)
	if f.state.IsOpen() {
		t.Fatal("Escape did not close panel")
	}
	if f.closedCount != 1 {
		t.Fatalf("expected OnClose once, got %d", f.closedCount)
	}
	if !tt.Focused("Session row") {
		t.Fatal("Escape did not return focus to custom row anchor")
	}
}

func TestPlacementEndAndPurePaintAnimatedSettle(t *testing.T) {
	f, tt := newRenameFixture(t, false)
	f.placement.Set(floatingpanel.PlacementEnd)
	f.reduceMotion.Set(false)
	tt.Frame()

	row, ok := tt.AccessNamed("Session row")
	if !ok {
		t.Fatal("missing custom row anchor")
	}
	if err := tt.Click("Session row"); err != nil {
		t.Fatal(err)
	}
	// Let the initial layout frame commit, then verify pure-paint entrance motion.
	tt.Frame()
	tt.AssertBudget("pure-paint entrance glide", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		tt.Advance(200 * time.Millisecond)
	})
	tt.Advance(400 * time.Millisecond)
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Rename session")
	if !ok {
		t.Fatal("missing open dialog panel")
	}
	if panel.Bounds.X < row.Bounds.X+row.Bounds.W-1 {
		t.Fatalf("PlacementEnd panel should open to the right of anchor: panel=%+v row=%+v", panel.Bounds, row.Bounds)
	}

	// Close and verify pure-paint exit glide (before unmount) and clean settle.
	f.state.Dismiss()
	tt.Frame()
	tt.AssertBudget("pure-paint exit glide", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		tt.Advance(60 * time.Millisecond)
	})
	tt.Advance(400 * time.Millisecond)
	if tt.MotionPending() {
		t.Fatalf("animated panel must settle with zero pending frames after closing: anim=%t req=%t timers=%d", tt.Animating(), tt.FrameRequested(), tt.Timers())
	}
}

func TestIMECompositionGuardsEscapeAndSubmit(t *testing.T) {
	f, tt := newRenameFixture(t, false)
	if err := tt.Click("Rename session"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Draft")
	tt.Compose("zhongwen", 8)
	tt.Key(0, ui.KeyEscape)
	if !f.state.IsOpen() {
		t.Fatal("Escape during active IME composition must not close single-line panel")
	}
	tt.Key(0, ui.KeyEnter)
	if !f.state.IsOpen() {
		t.Fatal("Enter during active IME composition must not close single-line panel")
	}
	if len(f.changes) != 0 {
		t.Fatalf("Enter during active IME composition must not call OnConfirm; got %+v", f.changes)
	}
	tt.Compose("", 0)
	tt.Key(0, ui.KeyEnter)
	if f.state.IsOpen() {
		t.Fatal("Enter after IME composition ends should submit and close single-line panel")
	}
	if len(f.changes) != 1 {
		t.Fatalf("expected 1 confirmed change after composition ends, got %d", len(f.changes))
	}

	fm, ttm := newRenameFixture(t, true)
	if err := ttm.Click("Rename session"); err != nil {
		t.Fatal(err)
	}
	ttm.Type(" note")
	ttm.Compose("nihao", 5)
	ttm.Key(0, ui.KeyEscape)
	ttm.Key(ui.Ctrl, ui.KeyEscape)
	if !fm.state.IsOpen() {
		t.Fatal("Escape during active IME composition must not close multiline panel")
	}
	ttm.Key(ui.Ctrl, ui.KeyEnter)
	ttm.Key(ui.Super, ui.KeyEnter)
	if !fm.state.IsOpen() {
		t.Fatal("Ctrl/Super+Enter during active IME composition must not close multiline panel")
	}
	if len(fm.changes) != 0 {
		t.Fatalf("multiline submit chord during active IME composition must not call OnConfirm; got %+v", fm.changes)
	}
	ttm.Type("你好")
	ttm.Key(ui.Ctrl, ui.KeyEnter)
	if fm.state.IsOpen() {
		t.Fatalf("Ctrl+Enter after IME composition ends should submit and close multiline panel: draft=%q err=%q changes=%+v focused=%v", fm.state.Draft(), fm.state.Error(), fm.changes, ttm.Focused("Session name"))
	}
	if len(fm.changes) != 1 || fm.changes[0].Value != "Fix login timeout note你好" {
		t.Fatalf("unexpected multiline change after composition commit: %+v", fm.changes)
	}
}

func TestExitReleasesModalScopeFocusTabAndAllowsSecondModalAndReopen(t *testing.T) {
	var state floatingpanel.State
	var anchorA, anchorB floatingpanel.Anchor
	secondModalOpen := ui.NewSignal(false)
	src := floatingpanel.Source{ID: "item-1", Revision: 1, Value: "Alpha"}

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() {
			anchorA.Bind(ui.Button("Anchor A").Key("btn-a").Style(s.Width(140)).OnClick(func() {
				state.OpenDraft(&anchorA, src)
			}))
			ui.Button("Next Control").Key("btn-next").Style(s.Width(140))
			anchorB.Bind(ui.Button("Anchor B").Key("btn-b").Style(s.Width(140)).OnClick(func() {
				state.OpenDraft(&anchorB, src)
			}))

			// Second modal mounted BEFORE floatingpanel.Panel: an exiting
			// floatingpanel must never mask it.
			ui.DialogBase(secondModalOpen, func(back, dlg ui.Element) {
				back.Style(s.Background(s.RGBA(0, 0, 0, 0.2)))
				dlg.Style(s.Width(240), s.Padding(12), s.Background(s.Palette.Surface)).Label("Second Modal").Children(func() {
					ui.Button("Second Modal Action").AutoFocus()
				})
			})

			floatingpanel.TextPanel(&state, constSource(src), floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title: prop.Str("Edit item"),
				},
				Label: prop.Str("Item name"),
			}).Key("fp")
		})
	}, testkit.WithSize(840, 560), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")

	if err := tt.Click("Anchor A"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if _, ok := tt.AccessNamed("Next Control"); ok {
		t.Fatal("open modal floating panel should hide underlying window from accessibility")
	}

	tt.Key(0, ui.KeyEscape)
	if state.IsOpen() {
		t.Fatal("Escape should immediately close state")
	}
	tt.Advance(30 * time.Millisecond)

	if !tt.Focused("Anchor A") {
		t.Fatal("focus should return to Anchor A immediately when close begins, not after exit finishes")
	}
	if _, ok := tt.AccessNamed("Next Control"); !ok {
		t.Fatal("underlying window must be accessible immediately while exit glide plays")
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Edit item"); ok {
		t.Fatal("exiting panel must not remain in accessibility tree as a dialog")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next Control") {
		t.Fatal("Tab during exit glide should move focus to Next Control")
	}

	secondModalOpen.Set(true)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Second Modal"); !ok {
		t.Fatal("second modal opened during exit must remain accessible and unmasked")
	}
	if !tt.Focused("Second Modal Action") {
		t.Fatal("second modal opened during exit must receive focus")
	}
	secondModalOpen.Set(false)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)

	if err := tt.Click("Anchor A"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(60 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(30 * time.Millisecond)
	if err := tt.Click("Anchor A"); err != nil {
		t.Fatal(err)
	}
	if !state.IsOpen() || !tt.Focused("Item name") {
		t.Fatal("reopening on same anchor during exit failed")
	}

	tt.Key(0, ui.KeyEscape)
	tt.Advance(30 * time.Millisecond)
	if err := tt.Click("Anchor B"); err != nil {
		t.Fatal(err)
	}
	if !state.IsOpen() || !tt.Focused("Item name") {
		t.Fatal("reopening on different anchor during exit failed")
	}
	anchorBRect, _ := tt.AccessNamed("Anchor B")
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Anchor B") {
		t.Fatalf("closing after reopen on Anchor B should return focus to Anchor B (rect=%+v)", anchorBRect.Bounds)
	}
}

func TestViewportPlacementScrollableBodyAndFooterReachable(t *testing.T) {
	var state floatingpanel.State
	var anchor floatingpanel.Anchor
	placement := ui.NewSignal(floatingpanel.PlacementAbove)
	initSrc := floatingpanel.Source{ID: "item-1", Revision: 1, Value: "Initial"}
	srcSig := ui.NewSignal(initSrc)
	anchorTop := ui.NewSignal(float32(420))
	extraHelpers := ui.NewSignal(0)

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			anchor.Bind(ui.Button("Target Row").Key("anchor").Style(
				s.Position(s.Absolute),
				s.Left(24),
				s.Width(180),
				s.Height(34),
				s.Dynamic(func() s.Attr { return s.Top(anchorTop.Get()) }),
			).OnClick(func() {
				state.OpenDraft(&anchor, srcSig.Peek())
			}))

			ui.DynamicOn(placement.Get, func(pl floatingpanel.Placement) {
				floatingpanel.TextPanel(&state, srcSig.Get, floatingpanel.TextPanelOptions{
					PanelOptions: floatingpanel.PanelOptions{
						Title:     prop.Str("Rename item"),
						Subtitle:  prop.Str("Workspace"),
						Placement: pl,
					},
					Label: prop.Str("Item title"),
					Actions: func() {
						ui.DynamicOn(extraHelpers.Get, func(n int) {
							for i := range n {
								button.Button("Helper Action", button.Options{
									Style: button.Style{Variant: button.Neutral, Size: button.Small},
								}).Key(i)
							}
						})
					},
					OnConfirm: func(ch floatingpanel.Change) error {
						if strings.TrimSpace(ch.Value) == "" {
							return errors.New("A very detailed validation message explaining why the session name cannot be left empty")
						}
						cur := srcSig.Peek()
						cur.Value = ch.Value
						cur.Revision++
						srcSig.Set(cur)
						return nil
					},
				}).Key("panel")
			})
		})
	}, testkit.WithSize(640, 500), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	rowNode, ok := tt.AccessNamed("Target Row")
	if !ok {
		t.Fatal("missing Target Row anchor")
	}
	if err := tt.Click("Target Row"); err != nil {
		t.Fatal(err)
	}
	dlg, ok := tt.AccessByRole(ui.RoleDialog, "Rename item")
	if !ok {
		t.Fatal("missing dialog for PlacementAbove")
	}
	if dlg.Bounds.Y+dlg.Bounds.H > rowNode.Bounds.Y+1 {
		t.Fatalf("PlacementAbove should sit above anchor: dlg=%+v anchor=%+v", dlg.Bounds, rowNode.Bounds)
	}

	state.Dismiss()
	tt.Frame()
	placement.Set(floatingpanel.PlacementAuto)
	anchorTop.Set(445)
	tt.Frame()
	if err := tt.Click("Target Row"); err != nil {
		t.Fatal(err)
	}
	tt.Type("   ")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !state.IsOpen() || state.Error() == "" {
		t.Fatal("expected validation error keeping panel open")
	}
	dlg, ok = tt.AccessByRole(ui.RoleDialog, "Rename item")
	if !ok {
		t.Fatal("missing dialog after validation growth")
	}
	if dlg.Bounds.Y < 11 || dlg.Bounds.Y+dlg.Bounds.H > 500-11 {
		t.Fatalf("panel overflowed viewport after validation growth: dlg=%+v winH=500", dlg.Bounds)
	}
	saveBtn, ok := tt.AccessNamed("Save")
	if !ok || saveBtn.Bounds.Y+saveBtn.Bounds.H > 500-11 {
		t.Fatalf("footer Save button unreachable after validation growth: ok=%v bounds=%+v", ok, saveBtn.Bounds)
	}

	extraHelpers.Set(14)
	tt.Resize(290, 220)
	tt.Frame()
	dlg, ok = tt.AccessByRole(ui.RoleDialog, "Rename item")
	if !ok {
		t.Fatal("missing dialog on short/narrow window")
	}
	if dlg.Bounds.X < 11 || dlg.Bounds.X+dlg.Bounds.W > 290-11 {
		t.Fatalf("panel overflowed narrow window width: dlg=%+v winW=290", dlg.Bounds)
	}
	if dlg.Bounds.Y < 11 || dlg.Bounds.Y+dlg.Bounds.H > 220-11 {
		t.Fatalf("panel overflowed short window height: dlg=%+v winH=220", dlg.Bounds)
	}
	cancelBtn, ok := tt.AccessNamed("Cancel")
	if !ok || cancelBtn.Bounds.Y+cancelBtn.Bounds.H > 220-11 {
		t.Fatalf("footer Cancel button unreachable on short window: ok=%v bounds=%+v", ok, cancelBtn.Bounds)
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatalf("footer Cancel button not clickable on short window: %v", err)
	}
	if state.IsOpen() {
		t.Fatal("clicking reachable footer Cancel button did not close panel")
	}
}

func TestDraftTokenRejectsStaleSessionAndRevision(t *testing.T) {
	f, tt := newRenameFixture(t, false)

	if err := tt.Click("Session row"); err != nil {
		t.Fatal(err)
	}
	tokA := f.state.DraftToken()
	if !tokA.Valid() {
		t.Fatal("expected valid DraftToken while TextPanel is open")
	}

	tt.Key(0, ui.KeyEscape)
	if err := tt.Click("Session row"); err != nil {
		t.Fatal(err)
	}
	if ok := f.state.ReplaceDraftForToken(tokA, "Stale from previous session"); ok {
		t.Fatal("ReplaceDraftForToken must reject token from closed/reopened session of same item")
	}
	if got := f.state.Draft(); got != "Fix login timeout" {
		t.Fatalf("draft should remain intact after stale-session token, got %q", got)
	}

	tokB := f.state.DraftToken()
	cur := f.source.Peek()
	cur.Revision++
	cur.Value = "Externally updated title"
	f.source.Set(cur)
	tt.Frame()
	if ok := f.state.ReplaceDraftForToken(tokB, "Stale from rev 3"); ok {
		t.Fatal("ReplaceDraftForToken must reject token from earlier revision of same item")
	}
	if got := f.state.Draft(); got != "Externally updated title" {
		t.Fatalf("draft should reflect rev 4 value, got %q", got)
	}

	tokC := f.state.DraftToken()
	if ok := f.state.ReplaceDraftForToken(tokC, "Fresh AI title"); !ok {
		t.Fatal("ReplaceDraftForToken should accept matching active token")
	}
	if got := f.state.Draft(); got != "Fresh AI title" {
		t.Fatalf("unexpected draft after valid token replacement: %q", got)
	}
}

func TestAnchorIdentityFallbackFocusAndMultipleTriggers(t *testing.T) {
	var state floatingpanel.State
	var anchorA, anchorB, fallback floatingpanel.Anchor
	showB := ui.NewSignal(false)

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			floatingpanel.Trigger(&state, "Trigger A", floatingpanel.TriggerOptions{
				Anchor: &anchorA,
			}).Key("trig-a").Style(s.Position(s.Absolute), s.Left(24), s.Top(40), s.Width(120), s.Height(32))

			fallback.Bind(ui.Button("Fallback Button").Key("fallback").Style(s.Position(s.Absolute), s.Left(24), s.Top(90), s.Width(140), s.Height(32)))

			ui.Show(showB.Get, func() {
				floatingpanel.Trigger(&state, "Trigger B", floatingpanel.TriggerOptions{
					Anchor: &anchorB,
				}).Key("trig-b").Style(s.Position(s.Absolute), s.Left(420), s.Top(280), s.Width(120), s.Height(32))
			})

			floatingpanel.Panel(&state, floatingpanel.PanelOptions{
				Title:         prop.Str("Multi-trigger panel"),
				Placement:     floatingpanel.PlacementBelow,
				FallbackFocus: &fallback,
			}, func() {
				ui.Button("Inside Action").AutoFocus()
			}, nil).Key("panel")
		})
	}, testkit.WithSize(720, 480), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	if err := tt.Click("Trigger A"); err != nil {
		t.Fatal(err)
	}
	dlgA, ok := tt.AccessByRole(ui.RoleDialog, "Multi-trigger panel")
	if !ok {
		t.Fatal("missing panel beside A")
	}
	if dlgA.Bounds.X > 60 {
		t.Fatalf("panel beside A should align near X=24, got %+v", dlgA.Bounds)
	}

	state.Open(&anchorB)
	tt.Frame()
	dlgUnmountedB, ok := tt.AccessByRole(ui.RoleDialog, "Multi-trigger panel")
	if !ok {
		t.Fatal("missing panel for unmounted anchor B")
	}
	if dlgUnmountedB.Bounds.X < 100 {
		t.Fatalf("opening beside unmounted B must not reuse A's cached rect: dlgA=%+v dlgB=%+v", dlgA.Bounds, dlgUnmountedB.Bounds)
	}
	state.Dismiss()
	tt.Frame()

	showB.Set(true)
	tt.Frame()
	if err := tt.Click("Trigger B"); err != nil {
		t.Fatal(err)
	}
	if !state.IsOpen() {
		t.Fatal("clicking Trigger B did not open panel")
	}

	showB.Set(false)
	tt.Frame()
	if state.IsOpen() {
		t.Fatal("unmounting anchor B should close panel immediately")
	}
	if !tt.Focused("Fallback Button") {
		t.Fatal("closing after anchor B disappears should focus FallbackFocus")
	}
	showB.Set(true)
	tt.Frame()
	if !tt.Focused("Fallback Button") || tt.Focused("Trigger B") {
		t.Fatal("remounting absent anchor B must not steal focus via a dangling focus request")
	}
}

func TestOnCloseConsistentAcrossAllClosePaths(t *testing.T) {
	var state floatingpanel.State
	initSrc := floatingpanel.Source{ID: "doc-1", Revision: 1, Value: "Alpha"}
	srcSig := ui.NewSignal(initSrc)
	closedCount := 0

	tt2 := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
			floatingpanel.Trigger(&state, "Open", floatingpanel.TriggerOptions{
				OnOpen: func() { state.OpenDraft(state.Anchor(), srcSig.Peek()) },
			}).Key("trig")
			floatingpanel.TextPanel(&state, srcSig.Get, floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:           prop.Str("Edit doc"),
					ShowCloseButton: true,
					OnClose:         func() { closedCount++ },
				},
				Label: prop.Str("Doc name"),
				OnConfirm: func(ch floatingpanel.Change) error {
					if strings.TrimSpace(ch.Value) == "" {
						return errors.New("Required")
					}
					cur := srcSig.Peek()
					cur.Value = ch.Value
					cur.Revision++
					srcSig.Set(cur)
					return nil
				},
			}).Key("panel")
		})
	}, testkit.WithSize(720, 480), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt2.SetLocale("en")

	expectClosed := func(step string, want int) {
		t.Helper()
		if state.IsOpen() {
			t.Fatalf("%s: expected panel closed", step)
		}
		if closedCount != want {
			t.Fatalf("%s: expected OnClose count %d, got %d", step, want, closedCount)
		}
	}

	mustClick := func(label string) {
		t.Helper()
		if err := tt2.Click(label); err != nil {
			t.Fatalf("Click(%q): %v", label, err)
		}
	}

	mustClick("Open")
	mustClick("Cancel")
	expectClosed("cancel button", 1)

	mustClick("Open")
	mustClick("Close panel")
	expectClosed("header close", 2)

	mustClick("Open")
	tt2.Key(0, ui.KeyEscape)
	expectClosed("escape", 3)

	mustClick("Open")
	dlg := tt2.MustAccessByRole(ui.RoleDialog, "Edit doc")
	tt2.ClickOutside(dlg.Bounds)
	expectClosed("backdrop click", 4)

	mustClick("Open")
	tt2.Type("   ")
	tt2.Key(0, ui.KeyEnter)
	if !state.IsOpen() || closedCount != 4 {
		t.Fatalf("validation error must keep panel open without calling OnClose: open=%v count=%d", state.IsOpen(), closedCount)
	}

	tt2.Type("Beta")
	tt2.Key(0, ui.KeyEnter)
	expectClosed("accepted confirm", 5)

	mustClick("Open")
	tt2.Key(0, ui.KeyEnter)
	expectClosed("unchanged confirm", 6)

	mustClick("Open")
	state.Dismiss()
	tt2.Frame()
	expectClosed("host Close()", 7)

	mustClick("Open")
	srcSig.Set(floatingpanel.Source{ID: "doc-2", Revision: 1, Value: "Gamma"})
	tt2.Frame()
	expectClosed("Source.ID replacement", 8)
}

func TestDefaultTriggerResetsCanceledDraftAndMultilineSelectDraft(t *testing.T) {
	var state floatingpanel.State
	src := floatingpanel.Source{ID: "proj-1", Revision: 1, Value: "Original"}

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
			floatingpanel.Trigger(&state, "Edit", floatingpanel.TriggerOptions{}).Key("trig")
			floatingpanel.TextPanel(&state, constSource(src), floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title: prop.Str("Edit project"),
				},
				Label: prop.Str("Project title"),
				OnConfirm: func(ch floatingpanel.Change) error {
					if strings.TrimSpace(ch.Value) == "" {
						return errors.New("Cannot be blank")
					}
					return nil
				},
			}).Key("panel")
		})
	}, testkit.WithSize(640, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	if err := tt.Click("Edit"); err != nil {
		t.Fatal(err)
	}
	tt.Type("   ")
	tt.Key(0, ui.KeyEnter)
	if state.Error() != "Cannot be blank" {
		t.Fatalf("expected validation error, got %q", state.Error())
	}
	tt.Key(0, ui.KeyEscape)

	if err := tt.Click("Edit"); err != nil {
		t.Fatal(err)
	}
	if state.Draft() != "Original" {
		t.Fatalf("reopening via default Trigger revived canceled draft: %q", state.Draft())
	}
	if state.Error() != "" {
		t.Fatalf("reopening via default Trigger revived stale error: %q", state.Error())
	}

	fm, ttm := newRenameFixture(t, true)
	if err := ttm.Click("Rename session"); err != nil {
		t.Fatal(err)
	}
	ttm.Type(" v2")
	if got := fm.state.Draft(); got != "Fix login timeout v2" {
		t.Fatalf("multiline open should append at caret end, got %q", got)
	}
	fm.state.SelectDraft()
	ttm.Frame()
	ttm.Type("Replaced all")
	if got := fm.state.Draft(); got != "Replaced all" {
		t.Fatalf("explicit SelectDraft in multiline mode did not select full draft; got %q", got)
	}
}

func TestReduceMotionToggleWhileOpenAndDuringExit(t *testing.T) {
	var state floatingpanel.State
	reduceMotion := ui.NewSignal(true)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				floatingpanel.Trigger(&state, "Open panel", floatingpanel.TriggerOptions{}).Key("trig")
			})
			theme.WithReducedMotion(reduceMotion, func() {
				floatingpanel.Panel(&state, floatingpanel.PanelOptions{
					Title: prop.Str("Motion panel"),
				}, func() {
					ui.Button("Panel Action").AutoFocus()
				}, nil).Key("panel")
			})
		})
	}, testkit.WithSize(640, 420), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")

	if err := tt.Click("Open panel"); err != nil {
		t.Fatal(err)
	}
	if !state.IsOpen() {
		t.Fatal("panel did not open")
	}

	reduceMotion.Set(false)
	tt.Frame()
	if tt.MotionPending() {
		t.Fatalf("disabling ReduceMotion on an already-open panel must not start entrance frames: anim=%t req=%t timers=%d", tt.Animating(), tt.FrameRequested(), tt.Timers())
	}

	state.Dismiss()
	tt.Frame()
	tt.Advance(30 * time.Millisecond)
	reduceMotion.Set(true)
	tt.Frame()
	if tt.MotionPending() {
		t.Fatalf("enabling ReduceMotion partway through exit must immediately settle: anim=%t req=%t timers=%d", tt.Animating(), tt.FrameRequested(), tt.Timers())
	}

	reduceMotion.Set(false)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if err := tt.Click("Open panel"); err != nil {
		t.Fatal(err)
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: false})
	if tt.MotionPending() {
		t.Fatal("disabling OS ReduceMotion preference on an already-open panel must not replay entrance")
	}
	state.Dismiss()
	tt.Frame()
	tt.Advance(30 * time.Millisecond)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if tt.MotionPending() {
		t.Fatal("enabling OS ReduceMotion preference partway through exit must immediately settle")
	}

	// Inactive window must also settle an in-flight exit immediately with 0 pending frames.
	tt.SetPreferences(ui.Preferences{ReduceMotion: false})
	if err := tt.Click("Open panel"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	state.Dismiss()
	tt.Frame()
	tt.Advance(30 * time.Millisecond)
	tt.SetWindowActive(false)
	tt.Frame()
	if tt.MotionPending() {
		t.Fatal("deactivating window partway through exit must immediately settle")
	}
	tt.SetWindowActive(true)
}

func TestComposablePanelCustomForm(t *testing.T) {
	var state floatingpanel.State
	name := ui.NewSignal("Atlas")
	prefix := ui.NewSignal("atlas-")
	saved := false

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			floatingpanel.Trigger(&state, "Edit project", floatingpanel.TriggerOptions{}).Key("edit-project")
			floatingpanel.Panel(&state, floatingpanel.PanelOptions{
				Title:           prop.Str("Project settings"),
				Subtitle:        prop.Str("Name and prefix"),
				ShowCloseButton: true,
			}, func() {
				ui.TextInputBase(name).Label("Project name")
				ui.TextInputBase(prefix).Label("Session prefix")
			}, func() {
				button.Button("Close", button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
				}).OnClick(func() { state.Dismiss() })
				button.Button("Apply", button.Options{
					Style: button.Style{Variant: button.Primary, Size: button.Small},
				}).OnClick(func() {
					saved = true
					state.Dismiss()
				})
			}).Key("project-panel")
		})
	}, testkit.WithSize(720, 480), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	if err := tt.Click("Edit project"); err != nil {
		t.Fatal(err)
	}
	if !state.IsOpen() {
		t.Fatal("Trigger did not open composable Panel")
	}
	if err := tt.Click("Apply"); err != nil {
		t.Fatal(err)
	}
	if !saved || state.IsOpen() {
		t.Fatalf("Apply did not save and close: saved=%v open=%v", saved, state.IsOpen())
	}
}

func TestOLEDTextPanelPreservesBlackCanvasAndEditor(t *testing.T) {
	for _, backdrop := range []floatingpanel.BackdropStyle{floatingpanel.BackdropScrim, floatingpanel.BackdropBlur, floatingpanel.BackdropNone} {
		var state floatingpanel.State
		source := floatingpanel.Source{ID: "title", Value: "Draft"}
		state.OpenDraft(nil, source)
		tt := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Box().Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
			).Children(func() {
				floatingpanel.TextPanel(&state, constSource(source), floatingpanel.TextPanelOptions{
					PanelOptions: floatingpanel.PanelOptions{Title: prop.Str("Edit"), Backdrop: backdrop},
					Label:        prop.Str("Title"),
				})
			})
		}, testkit.WithSize(640, 480), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
		editor, ok := tt.AccessByRole(ui.RoleTextField, "Title")
		if !ok {
			t.Fatal("missing open editor")
		}
		b := editor.Bounds
		pixels := tt.Image()
		for _, px := range [][2]int{{5, 240}, {int(b.X+b.W) - 8, int(b.Y + b.H/2)}} {
			if c := pixels.RGBAAt(px[0], px[1]); c.R != 0 || c.G != 0 || c.B != 0 {
				t.Errorf("backdrop %v at %v = %v, want black", backdrop, px, c)
			}
		}
	}
}

func TestAnchoredPanelKeepsTriggerLegibleThroughBackdrop(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			anchorFill := tok.Text.Primary
			for _, tc := range []struct {
				name     string
				backdrop floatingpanel.BackdropStyle
			}{
				{"Scrim", floatingpanel.BackdropScrim},
				{"Blur", floatingpanel.BackdropBlur},
			} {
				t.Run(tc.name, func(t *testing.T) {
					var state floatingpanel.State
					var anchor floatingpanel.Anchor
					tt := testkit.New(t, func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas)).Children(func() {
							anchor.Bind(ui.Box().Style(s.Position(s.Absolute), s.Left(24), s.Top(24), s.Width(80), s.Height(40), s.Background(anchorFill)))
							floatingpanel.Panel(&state, floatingpanel.PanelOptions{
								Title:    prop.Str("Rename"),
								Backdrop: tc.backdrop,
							}, func() { ui.Text("Name") }, nil)
						})
					}, testkit.WithSize(520, 340), testkit.WithMode(mode), testkit.WithReduceMotion(true))
					for _, sub := range []struct {
						name   string
						anchor *floatingpanel.Anchor
						scrim  s.Color
					}{
						{"Anchored", &anchor, tok.Surface.ScrimSubtle},
						{"Centered", nil, tok.Surface.Scrim},
					} {
						t.Run(sub.name, func(t *testing.T) {
							state.Open(sub.anchor)
							tt.Frame()
							if _, ok := tt.AccessByRole(ui.RoleDialog, "Rename"); !ok {
								t.Fatal("missing floating panel")
							}
							composited := sub.scrim.Over(anchorFill)
							want := color.RGBA{R: composited.R, G: composited.G, B: composited.B, A: composited.A}
							if got := tt.Image().RGBAAt(64, 44); got != want {
								t.Fatalf("trigger under backdrop = %v, want %v", got, want)
							}
							state.Dismiss()
							tt.Frame()
						})
					}
				})
			}
		})
	}
}

func TestFloatingPanelHighContrastGlassOpacityAndBackdropBlurTint(t *testing.T) {
	hc := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true})
	var stateHC floatingpanel.State
	stateHC.Open(nil)
	ttHC := testkit.New(t, func() {
		theme.WithAppearance(hc, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(hc.Theme.Background)).Children(func() {
				floatingpanel.Panel(&stateHC, floatingpanel.PanelOptions{
					Title:    prop.Str("HC Panel"),
					Backdrop: floatingpanel.BackdropNone,
				}, func() { ui.Text("Body") }, nil)
			})
		}).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, testkit.WithSize(520, 360), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	dlg, ok := ttHC.AccessByRole(ui.RoleDialog, "HC Panel")
	if !ok {
		t.Fatal("missing high-contrast floating panel")
	}
	wantEdge := color.RGBA{R: hc.Theme.Border.R, G: hc.Theme.Border.G, B: hc.Theme.Border.B, A: hc.Theme.Border.A}
	edgeX := int(dlg.Bounds.X + dlg.Bounds.W/2)
	imgHC := ttHC.Image()
	matchedEdge := false
	for dy := 0; dy <= 1; dy++ {
		if imgHC.RGBAAt(edgeX, int(dlg.Bounds.Y)+dy) == wantEdge {
			matchedEdge = true
			break
		}
	}
	if !matchedEdge {
		t.Fatalf("light high-contrast panel top border near y=%v = (%v, %v), want full border %v",
			dlg.Bounds.Y, imgHC.RGBAAt(edgeX, int(dlg.Bounds.Y)), imgHC.RGBAAt(edgeX, int(dlg.Bounds.Y)+1), wantEdge)
	}

	samplePanel := func(material theme.PanelMaterial, backdrop floatingpanel.BackdropStyle) (panelPx, backPx color.RGBA) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, PanelMaterial: material})
		var st floatingpanel.State
		st.Open(nil)
		tt := testkit.New(t, func() {
			theme.WithAppearance(app, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(210, 120, 40))).Children(func() {
					floatingpanel.Panel(&st, floatingpanel.PanelOptions{
						Title:    prop.Str("Glass Panel"),
						Backdrop: backdrop,
					}, func() { ui.Box().Style(s.Width(120), s.Height(60)) }, nil)
				})
			}).Style(s.Width(s.Fill), s.Height(s.Fill))
		}, testkit.WithSize(520, 360), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		p, ok := tt.AccessByRole(ui.RoleDialog, "Glass Panel")
		if !ok {
			t.Fatal("missing translucent floating panel")
		}
		img := tt.Image()
		return img.RGBAAt(int(p.Bounds.X+p.Bounds.W/2), int(p.Bounds.Y+p.Bounds.H-16)), img.RGBAAt(8, 8)
	}
	lowPanel, _ := samplePanel(theme.PanelTranslucent, floatingpanel.BackdropNone)
	highPanel, _ := samplePanel(theme.PanelSolid, floatingpanel.BackdropNone)
	if lowPanel == highPanel {
		t.Fatalf("floating panel ignored PanelMaterial: translucent=%v solid=%v", lowPanel, highPanel)
	}
	_, blurBack := samplePanel(theme.PanelSolid, floatingpanel.BackdropBlur)
	_, noneBack := samplePanel(theme.PanelSolid, floatingpanel.BackdropNone)
	if blurBack == noneBack {
		t.Fatalf("BackdropBlur did not composite scrim tint over blur: blur=%v none=%v", blurBack, noneBack)
	}
}

func TestFloatingPanelBackdropBlurRespectsSystemReduceTransparencyWithFixedTokens(t *testing.T) {
	fixed := theme.Resolve(theme.AppearanceDark, false)
	bg := s.RGB(210, 120, 40)
	var st floatingpanel.State
	st.Open(nil)
	tt := testkit.New(t, func() {
		theme.AdoptTokens(ui.NewSignal(fixed))
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(bg)).Children(func() {
			floatingpanel.Panel(&st, floatingpanel.PanelOptions{
				Title:    prop.Str("Blur Panel"),
				Backdrop: floatingpanel.BackdropBlur,
			}, func() { ui.Box().Style(s.Width(120), s.Height(60)) }, nil)
		})
	}, testkit.WithSize(520, 360), testkit.WithoutTheme(), testkit.WithReduceMotion(true))

	tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
	tt.Frame()

	got := tt.Image().RGBAAt(8, 8)
	opaqueBg := testkit.ColorFromStyle(fixed.Native.Background)
	if testkit.RGBANear(got, opaqueBg, 2) {
		t.Fatalf("BackdropBlur under system ReduceTransparency with fixed AdoptTokens occluded window with opaque background %v (got %v)", opaqueBg, got)
	}
	want := testkit.ColorFromStyle(theme.Composite(fixed.Surface.Scrim, bg))
	if !testkit.RGBANear(got, want, 2) {
		t.Fatalf("BackdropBlur backdrop pixel under ReduceTransparency = %v, want scrim-composited background %v", got, want)
	}
}

func TestIndependentPanelsCanOpenTogetherAtTheirFirstGeneration(t *testing.T) {
	var first, second floatingpanel.State
	first.Open(nil)
	second.Open(nil)
	var ids [2]uint64
	tt := testkit.New(t, func() {
		floatingpanel.Panel(&first, floatingpanel.PanelOptions{
			Title:     prop.Str("First panel"),
			Configure: func(p ui.Element) { ids[0] = p.ID() },
		}, nil, nil)
		floatingpanel.Panel(&second, floatingpanel.PanelOptions{
			Title:     prop.Str("Second panel"),
			Configure: func(p ui.Element) { ids[1] = p.ID() },
		}, nil, nil)
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	if ids[0] == 0 || ids[1] == 0 || ids[0] == ids[1] || !first.IsOpen() || !second.IsOpen() {
		t.Fatalf("two first-open panels collided: ids %v", ids)
	}
	second.Dismiss()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "First panel"); !ok || !first.IsOpen() {
		t.Fatal("closing the upper panel removed the first panel")
	}
}

func TestDraftTokenRejectsAnotherPanelWithSameSourceAndGeneration(t *testing.T) {
	src := floatingpanel.Source{ID: "shared", Revision: 3, Value: "Initial draft"}
	var first, second floatingpanel.State
	first.OpenDraft(nil, src)
	second.OpenDraft(nil, src)
	a, b := first.DraftToken(), second.DraftToken()
	if !a.Valid() || !b.Valid() {
		t.Fatal("both open editing sessions must issue valid tokens")
	}
	if second.ReplaceDraftForToken(a, "Wrong panel") || first.ReplaceDraftForToken(b, "Wrong panel") {
		t.Fatal("a panel accepted a token from another instance")
	}
	if first.Draft() != src.Value || second.Draft() != src.Value {
		t.Fatal("a foreign token changed an editing session")
	}
	if !first.ReplaceDraftForToken(a, "First draft") || !second.ReplaceDraftForToken(b, "Second draft") {
		t.Fatal("a panel rejected its own token")
	}
}

func TestFloatingPanelSemanticFaceAndElevation(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, PanelMaterial: theme.PanelTranslucent})
			tok := app.Tokens()
			page := color.RGBA{R: 210, G: 120, B: 40, A: 255}
			var state floatingpanel.State
			state.Open(nil)
			tt := testkit.New(t, func() {
				theme.WithAppearance(app, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(page.R, page.G, page.B))).Children(func() {
						floatingpanel.Panel(&state, floatingpanel.PanelOptions{
							Title:    prop.Str("Edit"),
							Backdrop: floatingpanel.BackdropNone,
						}, func() { ui.Box().Style(s.Height(80)) }, nil)
					})
				}).Style(s.Width(s.Fill), s.Height(s.Fill))
			}, testkit.WithSize(520, 360), testkit.WithMode(mode), testkit.WithPreferences(ui.Preferences{ReduceTransparency: true, ReduceMotion: true}))
			p, ok := tt.AccessByRole(ui.RoleDialog, "Edit")
			if !ok {
				t.Fatal("missing floating panel")
			}
			r := p.Bounds
			x, y := int(r.X+r.W/2), int(r.Y+r.H-18)
			img := tt.Image()
			fill := tok.Surface.Overlay
			want := color.RGBA{R: fill.R, G: fill.G, B: fill.B, A: 255}
			if got := img.RGBAAt(x, y); got != want {
				t.Errorf("opaque face = %v, want %v", got, want)
			}
			outside := img.RGBAAt(x, int(r.Y+r.H)+6)
			if (outside == page) != (mode == theme.AppearanceBlack) {
				t.Errorf("pixel below panel = %v, page = %v", outside, page)
			}
		})
	}
}

func TestAsyncTextPanel(t *testing.T) {
	var src *ui.AsyncSource[floatingpanel.Source]
	var st floatingpanel.State
	h := testkit.New(t, func() {
		input, supply := ui.NewAsyncSource[floatingpanel.Source]()
		src = supply
		floatingpanel.TextPanel(&st, input.Get, floatingpanel.TextPanelOptions{})
	})
	want := floatingpanel.Source{ID: "item", Value: "Ready"}
	src.Resolve(want)
	h.Frame()
	if st.Draft() != want.Value {
		t.Fatalf("first draft = %q", st.Draft())
	}
}

func TestAsyncTextPanelPendingConfirm(t *testing.T) {
	var src *ui.AsyncSource[floatingpanel.Source]
	var st floatingpanel.State
	var confirmed []floatingpanel.Change
	h := testkit.New(t, func() {
		input, supply := ui.NewAsyncSource[floatingpanel.Source]()
		src = supply
		floatingpanel.TextPanel(&st, input.Get, floatingpanel.TextPanelOptions{
			Label: prop.Str("Rename"),
			OnConfirm: func(change floatingpanel.Change) error {
				confirmed = append(confirmed, change)
				return nil
			},
		})
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
	st.Open(nil)
	h.Frame()
	if !h.Focused("Rename") {
		t.Fatal("pending editor not focused")
	}
	h.Key(0, ui.KeyEnter)
	if len(confirmed) != 0 || !st.IsOpen() {
		t.Fatal("pending confirmation closed or submitted the panel")
	}
	src.Resolve(floatingpanel.Source{ID: "item", Revision: 2, Value: "Ready"})
	h.Frame()
	if st.Draft() != "Ready" {
		t.Fatalf("resolved draft = %q", st.Draft())
	}
	h.Type("New")
	h.Key(0, ui.KeyEnter)
	if len(confirmed) != 1 || confirmed[0].ID != "item" || confirmed[0].Revision != 2 || confirmed[0].Value != "New" {
		t.Fatalf("unexpected confirmation: %+v", confirmed)
	}
}
