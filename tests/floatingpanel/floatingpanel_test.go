package floatingpanel_test

import (
	"errors"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type renameFixture struct {
	state        floatingpanel.State
	rowAnchor    ui.Handle
	source       floatingpanel.Source
	changes      []floatingpanel.Change
	closedCount  int
	busy         bool
	busyText     string
	multiline    bool
	placement    floatingpanel.Placement
	backdrop     floatingpanel.BackdropStyle
	reduceMotion bool
	adopt        bool
	builds       int
}

func newRenameFixture(multiline bool) (*renameFixture, *ui.Tester) {
	f := &renameFixture{
		source: floatingpanel.Source{
			ID:       "session-42/title",
			Revision: 3,
			Value:    "Fix login timeout",
		},
		multiline:    multiline,
		reduceMotion: true,
		adopt:        true,
	}
	tt := ui.NewTester(func(c *ui.Context) {
		f.builds++
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(24).Gap(16).Children(func() {
			c.Key("row-trigger")
			floatingpanel.Trigger(c, &f.state, "Rename session", floatingpanel.TriggerOptions{
				OnOpen: func() {
					f.state.OpenDraft(f.state.Anchor(), f.source)
				},
			})

			c.Key("custom-row")
			ui.Button(c, "Session row").Width(240).Bind(&f.rowAnchor).OnClick(func() {
				f.state.OpenDraft(&f.rowAnchor, f.source)
			})

			c.Key("rename-panel")
			floatingpanel.TextPanel(c, &f.state, f.source, floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:        "Rename session",
					Subtitle:     "Atlas Workspace",
					Placement:    f.placement,
					Backdrop:     f.backdrop,
					ReduceMotion: f.reduceMotion,
					OnClose: func() {
						f.closedCount++
					},
				},
				Label:       "Session name",
				Placeholder: "Enter session name",
				Multiline:   f.multiline,
				Busy:        f.busy,
				BusyText:    f.busyText,
				Actions: func() {
					c.Key("insert-prefix")
					button.Button(c, "Insert prefix", button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small, Disabled: f.busy},
					}).OnClick(func() {
						draft := f.state.Draft()
						if !strings.HasPrefix(draft, "atlas-") {
							f.state.ReplaceDraft(f.source.ID, "atlas-"+draft)
						}
					})
				},
				OnConfirm: func(ch floatingpanel.Change) error {
					if strings.TrimSpace(ch.Value) == "" {
						return errors.New("Name is required")
					}
					f.changes = append(f.changes, ch)
					if f.adopt {
						f.source.Value = ch.Value
						f.source.Revision++
					}
					return nil
				},
			})
		})
	}, 840, 560)
	tt.SetLocale("en")
	return f, tt
}

func TestSingleLineRenameLifecycleAndHelpers(t *testing.T) {
	f, tt := newRenameFixture(false)

	if f.state.IsOpen() {
		t.Fatal("panel should start closed")
	}
	if tt.FramePending() {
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
	f, tt := newRenameFixture(false)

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
	if _, ok := tt.Access("Name is required"); !ok {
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
	want := floatingpanel.Change{ID: f.source.ID, Revision: f.source.Revision, Value: "   Valid title"}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if f.state.IsOpen() || f.closedCount != 1 || len(f.changes) != 1 || f.changes[0] != want || !tt.Focused("Rename session") {
		t.Fatalf("retry: open=%v closes=%d changes=%+v anchor focused=%v", f.state.IsOpen(), f.closedCount, f.changes, tt.Focused("Rename session"))
	}
}

func TestReplaceDraftRejectsStaleSourceID(t *testing.T) {
	f, tt := newRenameFixture(false)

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
	f, tt := newRenameFixture(true)

	if err := tt.Click("Rename session"); err != nil {
		t.Fatal(err)
	}
	// Plain Enter inserts a newline rather than submitting.
	tt.Key(0, ui.KeyEnter)
	tt.Type("Second line")
	if !f.state.IsOpen() {
		t.Fatal("plain Enter in multiline mode must not submit")
	}
	if !strings.Contains(f.state.Draft(), "\n") {
		t.Fatalf("expected newline in draft, got %q", f.state.Draft())
	}

	// Ctrl+Enter submits.
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if f.state.IsOpen() {
		t.Fatal("Ctrl+Enter did not submit multiline panel")
	}
	if len(f.changes) != 1 || !strings.Contains(f.changes[0].Value, "Second line") {
		t.Fatalf("unexpected multiline submission: %+v", f.changes)
	}
}

func TestEscapeDismissalAndBusyGuardsSubmit(t *testing.T) {
	f, tt := newRenameFixture(false)

	if err := tt.Click("Session row"); err != nil {
		t.Fatal(err)
	}
	f.busy = true
	f.busyText = "Generating title..."
	tt.Frame()

	tt.Key(0, ui.KeyEnter)
	if !f.state.IsOpen() {
		t.Fatal("Enter while Busy must not confirm or close")
	}
	if len(f.changes) != 0 {
		t.Fatal("Busy state must block submission")
	}

	// Escape cancels even while Busy and returns focus to the custom anchor row.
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

func TestPlacementRightAndAnimatedSettle(t *testing.T) {
	f, tt := newRenameFixture(false)
	f.placement = floatingpanel.PlacementRight
	f.reduceMotion = false
	tt.Frame()

	row, ok := tt.Access("Session row")
	if !ok {
		t.Fatal("missing custom row anchor")
	}
	if err := tt.Click("Session row"); err != nil {
		t.Fatal(err)
	}
	buildsAfterClick := f.builds
	// Step animation past open spring duration; paint-only AnimatePose should
	// rebuild at most once (to seed the target pose), never on every frame.
	for range 20 {
		tt.Advance(30 * time.Millisecond)
	}
	if delta := f.builds - buildsAfterClick; delta > 2 {
		t.Fatalf("animated entrance triggered %d view rebuilds over 20 frames; want <= 2 (paint-only motion)", delta)
	}
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Rename session")
	if !ok {
		t.Fatal("missing open dialog panel")
	}
	if panel.Bounds.X < row.Bounds.X+row.Bounds.W-1 {
		t.Fatalf("PlacementRight panel should open to the right of anchor: panel=%+v row=%+v", panel.Bounds, row.Bounds)
	}

	// Close and step past exit duration; AnimatePose exit runs paint-only with
	// at most 2 builds (unmount at closingUntil + focus-return frame), never per frame.
	f.state.Close()
	tt.Frame()
	buildsAfterClose := f.builds
	for range 12 {
		tt.Advance(30 * time.Millisecond)
	}
	if delta := f.builds - buildsAfterClose; delta > 2 {
		t.Fatalf("animated exit triggered %d view rebuilds; want <= 2 (paint-only exit + unmount/focus)", delta)
	}
	if tt.FramePending() {
		t.Fatal("animated panel must settle with zero pending frames after closing")
	}
}

func TestIMECompositionGuardsEscapeAndSubmit(t *testing.T) {
	// Single-line: Escape and Enter during active IME composition must neither
	// confirm nor close the panel.
	f, tt := newRenameFixture(false)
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

	// Multiline: Escape, Ctrl+Enter, and Super+Enter during active IME composition
	// must neither confirm nor close the panel.
	fm, ttm := newRenameFixture(true)
	if err := ttm.Click("Rename session"); err != nil {
		t.Fatal(err)
	}
	ttm.Type(" note")
	ttm.Compose("nihao", 5)
	ttm.Key(0, ui.KeyEscape)
	// The input method forwards modified keys to the editor while composing.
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
		t.Fatal("Ctrl+Enter after IME composition ends should submit and close multiline panel")
	}
	if len(fm.changes) != 1 || fm.changes[0].Value != "Fix login timeout note你好" {
		t.Fatalf("unexpected multiline change after composition commit: %+v", fm.changes)
	}
}

func TestExitReleasesModalScopeFocusTabAndAllowsSecondModalAndReopen(t *testing.T) {
	var state floatingpanel.State
	var anchorA, anchorB ui.Handle
	secondModalOpen := false
	src := floatingpanel.Source{ID: "item-1", Revision: 1, Value: "Alpha"}

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(24).Gap(16).Children(func() {
			c.Key("btn-a")
			ui.Button(c, "Anchor A").Width(140).Bind(&anchorA).OnClick(func() {
				state.OpenDraft(&anchorA, src)
			})
			c.Key("btn-next")
			ui.Button(c, "Next Control").Width(140)
			c.Key("btn-b")
			ui.Button(c, "Anchor B").Width(140).Bind(&anchorB).OnClick(func() {
				state.OpenDraft(&anchorB, src)
			})

			// Second modal built BEFORE floatingpanel.Panel in build order:
			// an exiting floatingpanel must NEVER mask it.
			c.Key("second-modal")
			ui.DialogBase(c, &secondModalOpen, func(back, dlg ui.Element) {
				back.Background(ui.RGBA(0, 0, 0, 0.2))
				dlg.Width(240).Padding(12).Background(c.Theme().Surface).Label("Second Modal")
			}).Children(func() {
				ui.Button(c, "Second Modal Action").AutoFocus()
			})

			c.Key("fp")
			floatingpanel.TextPanel(c, &state, src, floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:        "Edit item",
					ReduceMotion: false,
				},
				Label: "Item name",
			})
		})
	}, 840, 560)
	tt.SetLocale("en")

	if err := tt.Click("Anchor A"); err != nil {
		t.Fatal(err)
	}
	for range 10 {
		tt.Advance(30 * time.Millisecond)
	}
	// While open, underlying controls are excluded from accessibility by modal scope.
	if _, ok := tt.Access("Next Control"); ok {
		t.Fatal("open modal floating panel should hide underlying window from accessibility")
	}

	// Trigger close with Escape; exit animation lasts 115ms.
	tt.Key(0, ui.KeyEscape)
	if state.IsOpen() {
		t.Fatal("Escape should immediately close state")
	}
	// Advance only 30ms (still mid-exit!).
	tt.Advance(30 * time.Millisecond)

	// 1. Focus must ALREADY be restored to Anchor A during exit.
	if !tt.Focused("Anchor A") {
		t.Fatal("focus should return to Anchor A immediately when close begins, not after exit finishes")
	}
	// 2. Accessibility tree must IMMEDIATELY expose underlying window controls and hide the exiting dialog.
	if _, ok := tt.Access("Next Control"); !ok {
		t.Fatal("underlying window must be accessible immediately while exit glide plays")
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Edit item"); ok {
		t.Fatal("exiting panel must not remain in accessibility tree as a dialog")
	}
	// 3. Tab must immediately move through underlying window controls.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next Control") {
		t.Fatal("Tab during exit glide should move focus to Next Control")
	}

	// 4. Opening a second modal earlier in build order while exiting must NOT be masked.
	secondModalOpen = true
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Second Modal"); !ok {
		t.Fatal("second modal opened during exit must remain accessible and unmasked")
	}
	if !tt.Focused("Second Modal Action") {
		t.Fatal("second modal opened during exit must receive focus")
	}
	secondModalOpen = false
	tt.Frame()
	for range 6 {
		tt.Advance(30 * time.Millisecond)
	}

	// 5. Reopen on the SAME anchor partway through exit.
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

	// 6. Reopen on a DIFFERENT anchor partway through exit.
	tt.Key(0, ui.KeyEscape)
	tt.Advance(30 * time.Millisecond)
	if err := tt.Click("Anchor B"); err != nil {
		t.Fatal(err)
	}
	if !state.IsOpen() || !tt.Focused("Item name") {
		t.Fatal("reopening on different anchor during exit failed")
	}
	anchorBRect, _ := tt.Access("Anchor B")
	// Finish closing and verify focus returns to Anchor B (not Anchor A).
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Anchor B") {
		t.Fatalf("closing after reopen on Anchor B should return focus to Anchor B (rect=%+v)", anchorBRect.Bounds)
	}
}

func TestViewportPlacementScrollableBodyAndFooterReachable(t *testing.T) {
	var state floatingpanel.State
	var anchor ui.Handle
	placement := floatingpanel.PlacementAbove
	src := floatingpanel.Source{ID: "item-1", Revision: 1, Value: "Initial"}
	anchorTop := float32(420)
	extraHelpers := 0

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Box(c).Fill().Children(func() {
			c.Key("anchor")
			ui.Button(c, "Target Row").Absolute().Left(24).Top(anchorTop).Width(180).Height(34).
				Bind(&anchor).OnClick(func() {
				state.OpenDraft(&anchor, src)
			})

			c.Key("panel")
			floatingpanel.TextPanel(c, &state, src, floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:        "Rename item",
					Subtitle:     "Workspace",
					Placement:    placement,
					ReduceMotion: true,
				},
				Label: "Item title",
				Actions: func() {
					for i := range extraHelpers {
						c.Key(i)
						button.Button(c, "Helper Action", button.Options{
							Style: button.Style{Variant: button.Neutral, Size: button.Small},
						})
					}
				},
				OnConfirm: func(ch floatingpanel.Change) error {
					if strings.TrimSpace(ch.Value) == "" {
						return errors.New("A very detailed validation message explaining why the session name cannot be left empty")
					}
					src.Value = ch.Value
					src.Revision++
					return nil
				},
			})
		})
	}, 640, 500)
	tt.SetLocale("en")

	// 1. PlacementAbove near bottom-edge anchor.
	rowNode, ok := tt.Access("Target Row")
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

	// 2. Bottom-edge anchor with PlacementAuto + validation growth must stay inside viewport.
	state.Close()
	tt.Frame()
	placement = floatingpanel.PlacementAuto
	anchorTop = 445
	tt.Frame()
	if err := tt.Click("Target Row"); err != nil {
		t.Fatal(err)
	}
	tt.Type("   ")
	tt.Key(0, ui.KeyEnter) // triggers validation message growth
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
	saveBtn, ok := tt.Access("Save")
	if !ok || saveBtn.Bounds.Y+saveBtn.Bounds.H > 500-11 {
		t.Fatalf("footer Save button unreachable after validation growth: ok=%v bounds=%+v", ok, saveBtn.Bounds)
	}

	// 3. Short and narrow window with many wrapped helpers: body scrolls, footer remains reachable and clickable.
	extraHelpers = 14
	tt.SetSize(290, 220)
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
	cancelBtn, ok := tt.Access("Cancel")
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
	f, tt := newRenameFixture(false)

	if err := tt.Click("Session row"); err != nil {
		t.Fatal(err)
	}
	tokA := f.state.DraftToken()
	if !tokA.Valid() {
		t.Fatal("expected valid DraftToken while TextPanel is open")
	}

	// Case 1: Close and reopen the SAME item -> old token must be rejected.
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

	// Case 2: Same item advances from Revision 3 -> 4 while open -> old token must be rejected.
	tokB := f.state.DraftToken()
	f.source.Revision++
	f.source.Value = "Externally updated title"
	tt.Frame()
	if ok := f.state.ReplaceDraftForToken(tokB, "Stale from rev 3"); ok {
		t.Fatal("ReplaceDraftForToken must reject token from earlier revision of same item")
	}
	if got := f.state.Draft(); got != "Externally updated title" {
		t.Fatalf("draft should reflect rev 4 value, got %q", got)
	}

	// Case 3: Current token for rev 4 succeeds.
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
	var anchorA, anchorB, fallback ui.Handle
	showB := false

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Box(c).Fill().Children(func() {
			c.Key("trig-a")
			floatingpanel.Trigger(c, &state, "Trigger A", floatingpanel.TriggerOptions{
				Anchor: &anchorA,
			}).Absolute().Left(24).Top(40).Width(120).Height(32)

			c.Key("fallback")
			ui.Button(c, "Fallback Button").Absolute().Left(24).Top(90).Width(140).Height(32).Bind(&fallback)

			if showB {
				c.Key("trig-b")
				floatingpanel.Trigger(c, &state, "Trigger B", floatingpanel.TriggerOptions{
					Anchor: &anchorB,
				}).Absolute().Left(420).Top(280).Width(120).Height(32)
			}

			c.Key("panel")
			floatingpanel.Panel(c, &state, floatingpanel.PanelOptions{
				Title:         "Multi-trigger panel",
				Placement:     floatingpanel.PlacementBelow,
				ReduceMotion:  true,
				FallbackFocus: &fallback,
			}, func() {
				ui.Button(c, "Inside Action").AutoFocus()
			}, nil)
		})
	}, 720, 480)
	tt.SetLocale("en")

	// Open beside A (left=24, top=40), caching A's rect.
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

	// Reopen with B BEFORE B has ever been mounted/committed: must NOT reuse A's cached rect!
	state.Open(&anchorB)
	tt.Frame()
	dlgUnmountedB, ok := tt.AccessByRole(ui.RoleDialog, "Multi-trigger panel")
	if !ok {
		t.Fatal("missing panel for unmounted anchor B")
	}
	if dlgUnmountedB.Bounds.X < 100 {
		t.Fatalf("opening beside unmounted B must not reuse A's cached rect: dlgA=%+v dlgB=%+v", dlgA.Bounds, dlgUnmountedB.Bounds)
	}
	state.Close()
	tt.Frame()

	// Mount B (verifying two keyed Triggers sharing one State with distinct Anchor handles do not panic).
	showB = true
	tt.Frame()
	if err := tt.Click("Trigger B"); err != nil {
		t.Fatal(err)
	}
	if !state.IsOpen() {
		t.Fatal("clicking Trigger B did not open panel")
	}

	// Unmount B while panel is open, then close -> focus must land on Fallback Button,
	// and later remounting B must NOT steal focus!
	showB = false
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Fallback Button") {
		t.Fatal("closing after anchor B disappears should focus FallbackFocus")
	}
	showB = true
	tt.Frame()
	if !tt.Focused("Fallback Button") || tt.Focused("Trigger B") {
		t.Fatal("remounting absent anchor B must not steal focus via a dangling focus request")
	}
}

func TestOnCloseConsistentAcrossAllClosePaths(t *testing.T) {
	f, tt := newRenameFixture(false)
	f.adopt = true
	// Also test header close button by rendering a fixture with ShowCloseButton.
	var state floatingpanel.State
	src := floatingpanel.Source{ID: "doc-1", Revision: 1, Value: "Alpha"}
	closedCount := 0

	tt2 := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(24).Children(func() {
			c.Key("trig")
			floatingpanel.Trigger(c, &state, "Open", floatingpanel.TriggerOptions{
				OnOpen: func() { state.OpenDraft(state.Anchor(), src) },
			})
			c.Key("panel")
			floatingpanel.TextPanel(c, &state, src, floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:           "Edit doc",
					ShowCloseButton: true,
					ReduceMotion:    true,
					OnClose:         func() { closedCount++ },
				},
				Label: "Doc name",
				OnConfirm: func(ch floatingpanel.Change) error {
					if strings.TrimSpace(ch.Value) == "" {
						return errors.New("Required")
					}
					src.Value = ch.Value
					src.Revision++
					return nil
				},
			})
		})
	}, 720, 480)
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

	// 1. Cancel button.
	mustClick("Open")
	mustClick("Cancel")
	expectClosed("cancel button", 1)

	// 2. Header close button.
	mustClick("Open")
	mustClick("Close panel")
	expectClosed("header close", 2)

	// 3. Escape key.
	mustClick("Open")
	tt2.Key(0, ui.KeyEscape)
	expectClosed("escape", 3)

	// 4. Backdrop click.
	mustClick("Open")
	tt2.ClickAt(700, 460)
	expectClosed("backdrop click", 4)

	// 5. Validation error keeps panel open and MUST NOT call OnClose.
	mustClick("Open")
	tt2.Type("   ")
	tt2.Key(0, ui.KeyEnter)
	if !state.IsOpen() || closedCount != 4 {
		t.Fatalf("validation error must keep panel open without calling OnClose: open=%v count=%d", state.IsOpen(), closedCount)
	}

	// 6. Accepted confirmation.
	tt2.Type("Beta")
	tt2.Key(0, ui.KeyEnter)
	expectClosed("accepted confirm", 5)

	// 7. Unchanged confirmation.
	mustClick("Open")
	tt2.Key(0, ui.KeyEnter)
	expectClosed("unchanged confirm", 6)

	// 8. Programmatic state.Close().
	mustClick("Open")
	state.Close()
	tt2.Frame()
	expectClosed("host Close()", 7)

	// 9. Source.ID replacement while open.
	mustClick("Open")
	src = floatingpanel.Source{ID: "doc-2", Revision: 1, Value: "Gamma"}
	tt2.Frame()
	expectClosed("Source.ID replacement", 8)

	_ = f
	_ = tt
}

func TestDefaultTriggerResetsCanceledDraftAndMultilineSelectDraft(t *testing.T) {
	// Part 1: Default Trigger (no custom OnOpen) paired with TextPanel must not
	// revive a canceled invalid draft or stale error on reopen.
	var state floatingpanel.State
	src := floatingpanel.Source{ID: "proj-1", Revision: 1, Value: "Original"}

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(24).Children(func() {
			c.Key("trig")
			floatingpanel.Trigger(c, &state, "Edit", floatingpanel.TriggerOptions{})
			c.Key("panel")
			floatingpanel.TextPanel(c, &state, src, floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:        "Edit project",
					ReduceMotion: true,
				},
				Label: "Project title",
				OnConfirm: func(ch floatingpanel.Change) error {
					if strings.TrimSpace(ch.Value) == "" {
						return errors.New("Cannot be blank")
					}
					return nil
				},
			})
		})
	}, 640, 420)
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

	// Reopen via default Trigger: must start fresh with original value and empty error.
	if err := tt.Click("Edit"); err != nil {
		t.Fatal(err)
	}
	if state.Draft() != "Original" {
		t.Fatalf("reopening via default Trigger revived canceled draft: %q", state.Draft())
	}
	if state.Error() != "" {
		t.Fatalf("reopening via default Trigger revived stale error: %q", state.Error())
	}

	// Part 2: Explicit SelectDraft() selects all text in multiline mode too.
	fm, ttm := newRenameFixture(true)
	if err := ttm.Click("Rename session"); err != nil {
		t.Fatal(err)
	}
	// On open, multiline puts caret at end (typing appends).
	ttm.Type(" v2")
	if got := fm.state.Draft(); got != "Fix login timeout v2" {
		t.Fatalf("multiline open should append at caret end, got %q", got)
	}
	// Explicit SelectDraft() must select entire multiline draft so typing replaces it.
	fm.state.SelectDraft()
	ttm.Frame()
	ttm.Type("Replaced all")
	if got := fm.state.Draft(); got != "Replaced all" {
		t.Fatalf("explicit SelectDraft in multiline mode did not select full draft; got %q", got)
	}
}

func TestReduceMotionToggleWhileOpenAndDuringExit(t *testing.T) {
	var state floatingpanel.State
	reduceMotion := true
	builds := 0
	var transitioning bool

	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(24).Children(func() {
			c.Key("trig")
			floatingpanel.Trigger(c, &state, "Open panel", floatingpanel.TriggerOptions{
				Style: button.Style{ReduceMotion: true},
			})
			c.Key("panel")
			dlg := floatingpanel.Panel(c, &state, floatingpanel.PanelOptions{
				Title:        "Motion panel",
				ReduceMotion: reduceMotion,
			}, func() {
				ui.Button(c, "Panel Action").AutoFocus()
			}, nil)
			transitioning = dlg.Valid() && dlg.Transitioning()
		})
	}, 640, 420)
	tt.SetLocale("en")

	// Open with ReduceMotion enabled.
	if err := tt.Click("Open panel"); err != nil {
		t.Fatal(err)
	}
	if !state.IsOpen() {
		t.Fatal("panel did not open")
	}

	// Disable ReduceMotion while already open: must NOT replay entrance animation.
	reduceMotion = false
	buildsBefore := builds
	tt.Frame()
	if transitioning {
		t.Fatal("disabling ReduceMotion on an already-open panel must not start entrance transition")
	}
	if tt.FramePending() {
		t.Fatal("disabling ReduceMotion on an already-open panel must not schedule entrance frames")
	}
	if delta := builds - buildsBefore; delta > 1 {
		t.Fatalf("disabling ReduceMotion while open triggered %d rebuilds; want 1", delta)
	}

	// Close with ReduceMotion disabled (starts 115ms exit glide), advance 30ms,
	// then enable ReduceMotion mid-exit: must immediately settle with zero pending frames.
	state.Close()
	tt.Frame()
	tt.Advance(30 * time.Millisecond)
	reduceMotion = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("enabling ReduceMotion partway through exit must immediately settle with zero pending frames")
	}

	// Repeat using OS preference (c.Preferences().ReduceMotion) while open and mid-exit.
	reduceMotion = false
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if err := tt.Click("Open panel"); err != nil {
		t.Fatal(err)
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: false})
	if transitioning || tt.FramePending() {
		t.Fatal("disabling OS ReduceMotion preference on an already-open panel must not replay entrance")
	}
	state.Close()
	tt.Frame()
	tt.Advance(30 * time.Millisecond)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if tt.FramePending() {
		t.Fatal("enabling OS ReduceMotion preference partway through exit must immediately settle")
	}
}

func TestComposablePanelCustomForm(t *testing.T) {
	var state floatingpanel.State
	name := "Atlas"
	prefix := "atlas-"
	saved := false

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(20).Children(func() {
			c.Key("edit-project")
			floatingpanel.Trigger(c, &state, "Edit project", floatingpanel.TriggerOptions{})

			c.Key("project-panel")
			floatingpanel.Panel(c, &state, floatingpanel.PanelOptions{
				Title:           "Project settings",
				Subtitle:        "Name and prefix",
				ShowCloseButton: true,
				ReduceMotion:    true,
			}, func() {
				ui.TextInputBase(c, &name).Label("Project name")
				ui.TextInputBase(c, &prefix).Label("Session prefix")
			}, func() {
				button.Button(c, "Close", button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
				}).OnClick(func() { state.Close() })
				button.Button(c, "Apply", button.Options{
					Style: button.Style{Variant: button.Primary, Size: button.Small},
				}).OnClick(func() {
					saved = true
					state.Close()
				})
			})
		})
	}, 720, 480)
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
		window := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
		state.OpenDraft(nil, source)
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(window)
			ui.Box(c).Fill().Background(window.Background)
			floatingpanel.TextPanel(c, &state, source, floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{Title: "Edit", Backdrop: backdrop, ReduceMotion: true},
				Label:        "Title",
			})
		}, 640, 480)
		editor, ok := tt.AccessByRole(ui.RoleTextField, "Title")
		if !ok {
			t.Fatal("missing open editor")
		}
		b := editor.Bounds
		pixels := tt.Image()
		for _, px := range [][2]int{{5, 240}, {int(b.X+b.W) - 8, int(b.Y + b.H/2)}} {
			if color := pixels.RGBAAt(px[0], px[1]); color.R != 0 || color.G != 0 || color.B != 0 {
				t.Errorf("backdrop %v at %v = %v, want black", backdrop, px, color)
			}
		}
	}
}

func TestAnchoredPanelKeepsTriggerLegibleThroughBackdrop(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := theme.TokensForAppearance(app)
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
					var anchor ui.Handle
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(app.Theme)
						ui.Box(c).Fill().Background(tok.Surface.Canvas)
						ui.Box(c).Absolute().Left(24).Top(24).Size(80, 40).Background(anchorFill).Bind(&anchor)
						floatingpanel.Panel(c, &state, floatingpanel.PanelOptions{
							Title: "Rename", Backdrop: tc.backdrop, ReduceMotion: true, Appearance: app,
						}, func() { ui.Text(c, "Name") }, nil)
					}, 520, 340)
					for _, tc := range []struct {
						name   string
						anchor *ui.Handle
						scrim  ui.Color
					}{
						{"Anchored", &anchor, tok.Surface.ScrimSubtle},
						{"Centered", nil, tok.Surface.Scrim},
					} {
						t.Run(tc.name, func(t *testing.T) {
							state.Open(tc.anchor)
							tt.Frame()
							if _, ok := tt.AccessByRole(ui.RoleDialog, "Rename"); !ok {
								t.Fatal("missing floating panel")
							}
							composited := tc.scrim.Over(anchorFill)
							want := color.RGBA{R: composited.R, G: composited.G, B: composited.B, A: composited.A}
							if got := tt.Image().RGBAAt(64, 44); got != want {
								t.Fatalf("trigger under backdrop = %v, want %v", got, want)
							}
							state.Close()
							tt.Frame()
						})
					}
				})
			}
		})
	}
}

func TestFloatingPanelHighContrastGlassOpacityAndBackdropBlurTint(t *testing.T) {
	// Light High Contrast preserves the full border token.
	hc := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true})
	var stateHC floatingpanel.State
	stateHC.Open(nil)
	ttHC := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(hc.Theme)
		ui.Box(c).Fill().Background(hc.Theme.Background)
		floatingpanel.Panel(c, &stateHC, floatingpanel.PanelOptions{
			Title:        "HC Panel",
			Backdrop:     floatingpanel.BackdropNone,
			ReduceMotion: true,
			Appearance:   hc,
		}, func() { ui.Text(c, "Body") }, nil)
	}, 520, 360)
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

	// Translucent OverlayOpacity values must produce distinct panel pixels.
	samplePanel := func(opacity float32, backdrop floatingpanel.BackdropStyle) (panelPx, backPx color.RGBA) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, OverlayOpacity: opacity})
		var st floatingpanel.State
		st.Open(nil)
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(app.Theme)
			ui.Box(c).Fill().Background(ui.RGB(210, 120, 40))
			floatingpanel.Panel(c, &st, floatingpanel.PanelOptions{
				Title:        "Glass Panel",
				Backdrop:     backdrop,
				ReduceMotion: true,
				Appearance:   app,
			}, func() { ui.Box(c).Size(120, 60) }, nil)
		}, 520, 360)
		p, ok := tt.AccessByRole(ui.RoleDialog, "Glass Panel")
		if !ok {
			t.Fatal("missing translucent floating panel")
		}
		img := tt.Image()
		return img.RGBAAt(int(p.Bounds.X+p.Bounds.W/2), int(p.Bounds.Y+p.Bounds.H-16)), img.RGBAAt(8, 8)
	}
	lowPanel, _ := samplePanel(0.5, floatingpanel.BackdropNone)
	highPanel, _ := samplePanel(0.9, floatingpanel.BackdropNone)
	if lowPanel == highPanel {
		t.Fatalf("floating panel ignored OverlayOpacity: 0.5=%v 0.9=%v", lowPanel, highPanel)
	}
	_, blurBack := samplePanel(1.0, floatingpanel.BackdropBlur)
	_, noneBack := samplePanel(1.0, floatingpanel.BackdropNone)
	if blurBack == noneBack {
		t.Fatalf("BackdropBlur did not composite scrim tint over blur: blur=%v none=%v", blurBack, noneBack)
	}
}

func TestIndependentPanelsCanOpenTogetherAtTheirFirstGeneration(t *testing.T) {
	var first, second floatingpanel.State
	first.Open(nil)
	second.Open(nil)
	var ids [2]uint64
	tt := ui.NewTester(func(c *ui.Context) {
		ids[0] = floatingpanel.Panel(c, &first, floatingpanel.PanelOptions{
			Title: "First panel", ReduceMotion: true,
		}, nil, nil).ID()
		ids[1] = floatingpanel.Panel(c, &second, floatingpanel.PanelOptions{
			Title: "Second panel", ReduceMotion: true,
		}, nil, nil).ID()
	}, 640, 480)
	if ids[0] == 0 || ids[1] == 0 || ids[0] == ids[1] || !first.IsOpen() || !second.IsOpen() {
		t.Fatalf("two first-open panels collided: ids %v", ids)
	}
	second.Close()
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
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, OverlayOpacity: .5})
			tok := theme.TokensForAppearance(app)
			page := color.RGBA{R: 210, G: 120, B: 40, A: 255}
			var state floatingpanel.State
			state.Open(nil)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				ui.Box(c).Fill().Background(ui.RGB(page.R, page.G, page.B))
				floatingpanel.Panel(c, &state, floatingpanel.PanelOptions{
					Title: "Edit", Backdrop: floatingpanel.BackdropNone, ReduceMotion: true, Appearance: app,
				}, func() { ui.Box(c).Height(80) }, nil)
			}, 520, 360)
			tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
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
