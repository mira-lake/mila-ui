package gallery

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestComposerSettingsGalleryAndLivePreferences(t *testing.T) {
	// Part A: Verify Composer-02 mounts shared Card 2 (Command palette & completion) right on the page.
	s2 := New()
	t.Cleanup(s2.Close)
	s2.ComponentsOnly = true
	tt2 := newGalleryTester(t, func() { s2.View() }, 1280, 1800)
	tt2.SetLocale("en")
	s2.RestoreBrowserLocation("#components/Composer-02")
	tt2.Frame()
	if err := tt2.Click("Folders first"); err != nil {
		t.Fatalf("Composer-02 switch mention order to Folders first: %v", err)
	}
	s2.Composers.CompletionModule.seed()
	if s2.Composers.CompletionForm.MentionOrder.Peek() != "folder" || s2.Composers.CompletionModule.MentionOrder.Peek() == "folder" {
		t.Fatalf("Composer-02 mention order not isolated: form=%q module=%q", s2.Composers.CompletionForm.MentionOrder.Peek(), s2.Composers.CompletionModule.MentionOrder.Peek())
	}
	if sw, ok := tt2.AccessByRole(ui.RoleSwitch, "Include hidden dotfiles"); !ok {
		t.Fatal("Composer-02 missing Include hidden dotfiles switch")
	} else {
		tt2.ClickAt(ui.Point{X: sw.Bounds.X + sw.Bounds.W/2, Y: sw.Bounds.Y + sw.Bounds.H/2})
	}
	if err := tt2.Click("Message composer"); err != nil {
		t.Fatalf("focus Composer-02 editor: %v", err)
	}
	tt2.Type("@.gitignore")
	if _, ok := tt2.AccessNamed(".gitignore"); !ok {
		t.Fatal("expected .gitignore in Composer-02 @ suggestions after enabling Include hidden dotfiles")
	}
	tt2.Key(0, ui.KeyEnter)
	if s2.Composers.CompletionForm.LastPicked != "@.gitignore" {
		t.Fatalf("expected Composer-02 MRU LastPicked=@.gitignore, got %q", s2.Composers.CompletionForm.LastPicked)
	}
	if sw, ok := tt2.AccessByRole(ui.RoleSwitch, "Tab opens folders (Enter selects folder)"); !ok {
		t.Fatal("Composer-02 missing Tab opens folders switch")
	} else {
		tt2.ClickAt(ui.Point{X: sw.Bounds.X + sw.Bounds.W/2, Y: sw.Bounds.Y + sw.Bounds.H/2})
	}
	s2.Composers.CompletionForm.Composer.ClearDraft()
	tt2.Frame()
	if err := tt2.Click("Message composer"); err != nil {
		t.Fatalf("refocus Composer-02 editor: %v", err)
	}
	tt2.Type("@tests")
	tt2.Key(0, ui.KeyTab)
	if s2.Composers.CompletionForm.Composer.Text != "@tests/ " {
		t.Fatalf("with drill-down disabled on Composer-02, Tab should commit folder directly: got %q", s2.Composers.CompletionForm.Composer.Text)
	}
	if err := tt2.Click("Reset"); err != nil {
		t.Fatalf("Composer-02 click Reset: %v", err)
	}
	if !s2.Composers.CompletionForm.isCompletionDefault() {
		t.Fatalf("Composer-02 Reset did not restore default completion preferences: %+v", s2.Composers.CompletionForm)
	}

	// Part B: Verify Composer-08 (AI Composer Settings Overview) mounts all 3 shared ui/settings cards.
	entry, ok := LookupCatalogCode("Composer-08")
	if !ok {
		t.Fatal("Composer-08 not registered")
	}
	if entry.key != "composer-settings" || entry.Topic != "composer" || !entry.LivePreview {
		t.Fatalf("unexpected Composer-08 identity: %+v", entry)
	}
	if entry.NavigationGroup != "AI 对话与执行" || entry.NavigationModule != "AI 输入框" {
		t.Fatalf("unexpected Composer-08 navigation: %s / %s", entry.NavigationGroup, entry.NavigationModule)
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	tt := newGalleryTester(t, func() { s.View() }, 1280, 5200)
	tt.SetLocale("en")

	s.RestoreBrowserLocation("#components/Composer-08")
	tt.Frame()
	editor := originalSizeBounds(t, tt, "Message composer")
	inputCard := originalSizeBounds(t, tt, "Input & submission")
	if inputCard.Y < editor.Y+editor.H {
		t.Fatal("Card 1 (Input & submission) must follow the live preview composer on Composer-08")
	}
	for _, cardTitle := range []string{
		"Input & submission",
		"Multi-slot draft box",
		"Command palette & completion",
		"Attachments & long paste",
		"WorkingBar & top utility rail",
		"Orchestration queue & batches",
	} {
		if !tt.HasText(cardTitle) {
			t.Fatalf("Composer-08 overview did not mount settings card %q", cardTitle)
		}
	}

	// Toggle Card 6 follow-up mode and verify owner isolation + live shortcut guide popover.
	if err := tt.Click("Steer now"); err != nil {
		t.Fatalf("switch follow-up mode to Steer now: %v", err)
	}
	s.Composers.SettingsModule.seedDemo("en")
	if s.Composers.SettingsForm.FollowUpMode.Peek() != "steer" || s.Composers.SettingsModule.FollowUpMode.Peek() == "steer" {
		t.Fatalf("SettingsForm FollowUpMode not isolated: form=%q module=%q", s.Composers.SettingsForm.FollowUpMode.Peek(), s.Composers.SettingsModule.FollowUpMode.Peek())
	}
	if err := tt.Click("Keyboard shortcuts"); err != nil {
		t.Fatalf("open Keyboard shortcuts popover on Composer-08: %v", err)
	}
	if !tt.HasText("Queue follow-up") {
		t.Fatal("Keyboard shortcuts popover did not dynamically reflect Steer->Queue override")
	}
	tt.Key(0, ui.KeyEscape)

	// Insert screenshot button inserts an inline anchor when InlineAnchors is enabled.
	if err := tt.Click("Insert screenshot"); err != nil {
		t.Fatalf("click Insert screenshot on Composer-08: %v", err)
	}
	tt.Frame()
	if !strings.Contains(s.Composers.SettingsForm.Composer.Text, "[Image 1]") {
		t.Fatalf("Insert screenshot did not insert [Image 1] anchor: text=%q", s.Composers.SettingsForm.Composer.Text)
	}

	// Toggle Card 1 usage border mode and Plan card tint, then verify Reset all restores them.
	if err := tt.Click("Green / Amber / Red"); err != nil {
		t.Fatalf("switch Usage border mode to semantic on Composer-08: %v", err)
	}
	if s.Composers.SettingsForm.UsageBorderMode.Peek() != "semantic" {
		t.Fatalf("UsageBorderMode = %q, want semantic", s.Composers.SettingsForm.UsageBorderMode.Peek())
	}
	planTintSwitch, ok := tt.AccessByRole(ui.RoleSwitch, "Plan mode card tint")
	if !ok {
		t.Fatal("missing Plan mode card tint switch on Composer-08")
	}
	tt.ClickAt(ui.Point{X: planTintSwitch.Bounds.X + planTintSwitch.Bounds.W/2, Y: planTintSwitch.Bounds.Y + planTintSwitch.Bounds.H/2})
	if !s.Composers.SettingsForm.PlanCardTint.Peek() {
		t.Fatal("PlanCardTint should be true after toggling on")
	}

	// Reset all restores defaults cleanly.
	if err := tt.Click("Reset all"); err != nil {
		t.Fatalf("click Reset all: %v", err)
	}
	if !s.Composers.SettingsForm.isDefault() {
		t.Fatalf("Reset all did not restore default preferences: %+v", s.Composers.SettingsForm)
	}
	if s.Composers.SettingsForm.UsageBorderMode.Peek() != "monochrome" || s.Composers.SettingsForm.PlanCardTint.Peek() || s.Composers.SettingsForm.UsageRemaining.Peek() != 78 {
		t.Fatalf("Reset all did not restore usage border defaults: mode=%q tint=%v rem=%.0f",
			s.Composers.SettingsForm.UsageBorderMode.Peek(), s.Composers.SettingsForm.PlanCardTint.Peek(), s.Composers.SettingsForm.UsageRemaining.Peek())
	}

	// Verify independent Preview owner renders cleanly in browserPreview.
	previewTester := newGalleryTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		s.browserPreview(entry)
	}, 720, 720)
	previewTester.SetLocale("en")
	previewTester.Frame()
	if !previewTester.HasText("Input & submission") {
		t.Fatal("Composer-08 browserPreview did not render Card 1 settings")
	}
}

func TestComposerUtilityRailWorkingSettings(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-05")
	tt := newGalleryTester(t, s.View, 390, 844)
	tt.SetLocale("en")
	tt.Frame()

	heading, ok := tt.AccessByRole(ui.RoleHeading, "Interactive example")
	if !ok {
		t.Fatalf("Composer-05 stage heading is missing: %v", heading.Bounds)
	}
	previousBottom := heading.Bounds.Y + heading.Bounds.H
	code, ok := tt.AccessByRole(ui.RoleButton, "Copy: Composer-05 · Go")
	if !ok || code.Bounds.Y < previousBottom {
		t.Fatal("Composer-05 usage code must follow the interactive stage and settings")
	}

	clickOriginalSize(t, tt, "Details")
	if !tt.HasText("Token breakdown") || !tt.HasText("Cache hit rate") {
		t.Fatal("the narrow WorkingBar lost its full round details")
	}
	tt.Key(0, ui.KeyEscape)
	clickOriginalSize(t, tt, "Paused")
	d := &s.Composers.UtilityRailForm
	if d.WorkingExecKey != "paused" || d.GoalStatusKey != "active" {
		t.Fatal("execution controls should pause WorkingBar independently of Goal")
	}
	clickOriginalSize(t, tt, "Working")
	scrollTo := func(label string) {
		box := originalSizeBounds(t, tt, label)
		tt.Scroll(ui.Point{X: 373, Y: 645}, 0, box.Y-330)
		tt.Frame()
	}
	scrollTo("Elapsed, item 1 of 12")
	clickOriginalSize(t, tt, "Elapsed, item 1 of 12")
	tt.Key(0, ui.KeyDown)
	clickOriginalSize(t, tt, "On the bar · Output speed")
	settings := d.WorkingSettings
	options := settings.metrics("en", settings.snapshot("en").Ref, false, "", false)
	if len(options.IDs) != 3 || options.IDs[0] != "total" || options.IDs[1] != "elapsed" || options.IDs[2] != "speed" {
		t.Fatalf("reading settings did not reach the bar: %v", options.IDs)
	}
	if !slices.Equal(options.DetailIDs, workingMetricIDs) {
		t.Fatal("inline reading choices removed data from Details")
	}

	const groupGrip = "Model settings, item 1 of 4"
	scrollTo(groupGrip)
	clickOriginalSize(t, tt, groupGrip)
	tt.Key(0, ui.KeyDown)
	const cacheHit = "Quality · Cache hit rate"
	scrollTo(cacheHit)
	clickOriginalSize(t, tt, cacheHit)

	const todoGrip = "Todo checklist, item 1 of 5"
	scrollTo(todoGrip)
	first := originalSizeBounds(t, tt, todoGrip)
	second := originalSizeBounds(t, tt, "Goal status, item 2 of 5")
	if first.H != 32 {
		t.Fatalf("tool sorting grip = %.0f DIP, want the 32-DIP compact grip", first.H)
	}
	x, y := first.X+first.W/2, first.Y+first.H/2
	toY := second.Y + second.H - 1
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x, Y: toY})
	tt.Release(ui.Point{X: x, Y: toY})
	tt.Frame()
	if d.RailItems[0].ID != "goal" {
		t.Fatalf("compact tool drag did not change the toolbar order: %v", d.RailItems)
	}
	clickComposerSelect(t, tt, "Todo checklist · Visibility")
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	if d.RailItems[1].Mode != "off" {
		t.Fatalf("tool mode did not reach the reordered item: %v", d.RailItems)
	}

	s.documentState().jump("preview")
	tt.Frame()
	clickOriginalSize(t, tt, "Details")
	options = settings.metrics("en", options.Slot, false, "", false)
	if len(options.DetailIDs) == 0 || options.DetailIDs[0] != "elapsed" ||
		slices.Contains(options.DetailIDs, "hit") || tt.HasText("85.7") {
		t.Fatal("the Details popover did not adopt the new group order and reading visibility")
	}
	if !slices.Equal(options.IDs, []string{"total", "elapsed", "speed"}) {
		t.Fatal("changing Details also changed the inline readings")
	}
}

func clickComposerSelect(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	trigger, ok := tt.AccessByRole(ui.RolePopUpButton, label)
	if !ok {
		t.Fatalf("missing picker %q", label)
	}
	b := trigger.Bounds
	tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
}

func TestComposerOrchestrationGalleryAndLiveWorkflow(t *testing.T) {
	entry, ok := LookupCatalogCode("Composer-06")
	if !ok {
		t.Fatal("Composer-06 not registered")
	}
	if entry.key != "composer-orchestration" || entry.Topic != "composer" || !entry.LivePreview {
		t.Fatalf("unexpected Composer-06 identity: %+v", entry)
	}
	if entry.NavigationGroup != "AI 对话与执行" || entry.NavigationModule != "AI 输入框" || sidebarBadge(entry) != "06" {
		t.Fatalf("unexpected Composer-06 navigation: %s / %s / %s", entry.NavigationGroup, entry.NavigationModule, sidebarBadge(entry))
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	tt := newGalleryTester(t, func() { s.View() }, 1280, 1000)
	tt.SetLocale("en")

	s.RestoreBrowserLocation("#components/Composer-06")
	tt.Frame()

	// Verify default above-TopTray placement renders rail, WorkingBar, /compact barrier, and merged turn badge.
	if !tt.HasText("Queue") || !tt.HasText("Working") || !tt.HasText("/compact") || !tt.HasText("2 msg") {
		t.Fatal("Composer-06 did not render seeded orchestration rail and WorkingBar")
	}
	if tt.HasText("WorkingBar settings") {
		t.Fatal("Composer-06 should use the WorkingBar without duplicating the Composer-05 settings section")
	}
	controls, ok := tt.Find("Inside Card")
	usage, hasUsage := tt.Find(galleryText("en", "documentCodeCopy"))
	if !ok || !hasUsage || controls.Y >= usage.Y {
		t.Fatal("Composer-06 controls must appear before the Go code footer")
	}
	for _, label := range []string{"Send to this chat", "Queue message"} {
		if err := tt.Click("Custom send label"); err != nil {
			t.Fatal(err)
		}
		if b, ok := tt.AccessByRole(ui.RoleButton, label); !ok || b.Description != label+" (Enter)" {
			t.Fatalf("send label after toggle = %q, want %q with shortcut", b.Description, label)
		}
		if tt.HasExactText("Send") != (label == "Send to this chat") {
			t.Fatalf("send caption did not follow toggle for %q", label)
		}
	}
	pill := originalSizeBounds(t, tt, composerOrchCopy("en", "SeedTurn1"))
	for _, disabled := range []bool{true, false} {
		if err := tt.Click("Allow immediate send"); err != nil {
			t.Fatal(err)
		}
		tt.MoveTo(pill.Center())
		b, ok := tt.AccessByRole(ui.RoleButton, "Send immediately")
		if !ok || b.Disabled != disabled || disabled && b.Description != "Immediate send is turned off" {
			t.Fatalf("immediate send after toggle = %+v, want disabled=%v", b, disabled)
		}
	}
	clickOriginalSize(t, tt, "Details")
	if !tt.HasText("Token breakdown") {
		t.Fatal("Composer-06 should use the same full WorkingBar details as Composer-05")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// Switch placement to Inside Card and verify Form owner stays isolated from Module owner.
	if err := tt.Click("Inside Card"); err != nil {
		t.Fatalf("switch to Inside Card: %v", err)
	}
	s.Composers.OrchestrationModule.seed("en")
	if s.Composers.OrchestrationForm.PlacementKey.Peek() != "card" || s.Composers.OrchestrationModule.PlacementKey.Peek() == "card" {
		t.Fatalf("Composer-06 placement not isolated: form=%q module=%q",
			s.Composers.OrchestrationForm.PlacementKey.Peek(), s.Composers.OrchestrationModule.PlacementKey.Peek())
	}

	// Seeded head is a protected system callback; checkout must reject it.
	blocks := s.Composers.OrchestrationForm.Composer.OrchestrationBlocks()
	if len(blocks) < 2 || blocks[0].Source != composer.TurnSourceAgentCallback {
		t.Fatalf("expected seeded front callback in Composer-06, got %+v", blocks)
	}
	if s.Composers.OrchestrationForm.Composer.CheckoutBlock(blocks[0].ID) {
		t.Fatal("seeded front system callback must not allow checkout")
	}
	// Dispatch the front callback, then check out user turn #1 -> dispatch must pause safely.
	if _, ok := s.Composers.OrchestrationForm.Composer.PopNextBlock(); !ok {
		t.Fatal("failed to pop seeded front callback")
	}
	blocks = s.Composers.OrchestrationForm.Composer.OrchestrationBlocks()
	if len(blocks) == 0 || !s.Composers.OrchestrationForm.Composer.CheckoutBlock(blocks[0].ID) {
		t.Fatal("failed to checkout seeded turn #1")
	}
	tt.Frame()
	if err := tt.Click("Complete Turn"); err != nil {
		t.Fatalf("click Complete Turn while checked out: %v", err)
	}
	if s.Composers.OrchestrationForm.LastAction != "dispatch-paused" {
		t.Fatalf("expected dispatch-paused when head block is checked out, got %q", s.Composers.OrchestrationForm.LastAction)
	}

	// Verify independent Preview owner renders cleanly in browserPreview.
	previewTester := newGalleryTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		s.browserPreview(entry)
	}, 720, 560)
	previewTester.SetLocale("en")
	previewTester.Frame()
	if !previewTester.HasText("Queue") {
		t.Fatal("Composer-06 browserPreview did not render orchestration rail")
	}
}

func TestComposerUtilityRailGallery(t *testing.T) {
	entry, ok := LookupCatalogCode("Composer-05")
	if !ok {
		t.Fatal("Composer-05 not registered")
	}
	if entry.key != composerUtilityRailID || entry.Topic != "composer" || !entry.LivePreview {
		t.Fatalf("unexpected Composer-05 identity: %+v", entry)
	}
	if sidebarBadge(entry) != "05" {
		t.Fatalf("Composer-05 sidebar badge = %q, want 05", sidebarBadge(entry))
	}

	s := New()
	t.Cleanup(s.Close)
	s.locale = "en"

	tt := newGalleryTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		detail := entry.sections(s)
		ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Padding(16), style.Gap(12)).Children(func() {
				s.renderDocumentDetail(detail, 720)
			})
		})
	}, 780, 960)
	tt.SetLocale("en")
	tt.Frame()

	// Goal starts active, then clicking "Goal off" hides the Goal trigger cleanly.
	if _, ok := tt.Find("Goal"); !ok {
		t.Fatal("expected active Goal trigger in Composer-05")
	}
	if err := tt.Click("Goal off"); err != nil {
		t.Fatalf("click Goal off: %v", err)
	}
	if _, ok := tt.Find("Goal"); ok {
		t.Fatal("expected Goal trigger to hide when switched to Goal off")
	}
	if s.Composers.UtilityRailModule.GoalStatusKey == "inactive" {
		t.Fatal("expected UtilityRailForm and UtilityRailModule owners to stay isolated")
	}
	// Verify independent Preview owner renders cleanly in browserPreview.
	previewTester := newGalleryTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		s.browserPreview(entry)
	}, 720, 420)
	previewTester.SetLocale("en")
	previewTester.Frame()
	if _, ok := previewTester.Find("Goal"); !ok {
		t.Fatal("Composer-05 browserPreview did not render Goal trigger")
	}
}

func TestComposerOrchestrationChineseActionsAvoidDemoWording(t *testing.T) {
	if got := galleryText("zh-Hans", "composerOrchBtnDispatch"); got != "完成本轮" {
		t.Fatalf("composerOrchBtnDispatch(zh-Hans) = %q, want %q", got, "完成本轮")
	}
	if got := galleryText("zh-Hans", "composerOrchBtnReset"); got != "重置" {
		t.Fatalf("composerOrchBtnReset(zh-Hans) = %q, want %q", got, "重置")
	}
}

func TestComposerPickerRejectsPreviousDraft(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ConfigureHost(func(fn func()) { fn() })
	var pending []func(HostFileSelection)
	s.ConfigureFilePicker(func(_ dropzone.PickerRequest, deliver func(HostFileSelection)) {
		pending = append(pending, deliver)
	})
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-04")
	tt := newGalleryTester(t, s.View, 1280, 1050)
	tt.SetLocale("en")
	if !tt.HasExactText(composerToolbarCopy("en", "UsageBorderNote")) {
		t.Fatal("missing border and context explanation")
	}
	d := &s.Composers.ToolbarForm
	pick := func(want int) {
		t.Helper()
		mustClick(t, tt, "More actions")
		mustClick(t, tt, "Add images or files")
		if len(pending) != want {
			t.Fatalf("picker opened %d times, want %d", len(pending), want)
		}
	}
	deliver := func(index int, name string) {
		pending[index](HostFileSelection{Candidates: []dropzone.Candidate{{Name: name, Size: 1, Data: []byte("x")}}})
		tt.Frame()
	}
	switchDraft := func(key ui.Key, want int) {
		t.Helper()
		mustClick(t, tt, "Message composer")
		tt.Key(ui.Alt, key)
		if d.Composer.DraftSlotIndex() != want {
			t.Fatalf("draft = %d, want %d", d.Composer.DraftSlotIndex(), want)
		}
	}
	mustClick(t, tt, "Message composer")
	tt.Type("first")
	pick(1)
	switchDraft(ui.KeyDown, 1)
	deliver(0, "stale.txt")
	if d.Files.Len() != 0 || d.Composer.Text != "" {
		t.Fatal("picker result crossed into the next draft")
	}
	tt.Type("second")
	pick(2)
	switchDraft(ui.KeyUp, 0)
	switchDraft(ui.KeyDown, 1)
	pick(3)
	deliver(1, "previous.txt")
	if d.Files.Len() != 0 {
		t.Fatal("returning to a slot revived its earlier picker")
	}
	deliver(2, "current.txt")
	deliver(2, "duplicate.txt")
	if items := d.Files.Items(); len(items) != 1 || items[0].Name != "current.txt" || d.Composer.Text != "second" {
		t.Fatalf("current draft files = %+v, text = %q", items, d.Composer.Text)
	}
	switchDraft(ui.KeyUp, 0)
	if d.Files.Len() != 0 || d.Composer.Text != "first" {
		t.Fatal("the first draft was changed by another picker")
	}
	pick(4)
	s.RestoreBrowserLocation("#components/Composer-01")
	tt.Frame()
	s.RestoreBrowserLocation("#components/Composer-04")
	tt.Frame()
	pick(5)
	deliver(3, "detached.txt")
	deliver(4, "restored.txt")
	if items := d.Files.Items(); len(items) != 1 || items[0].Name != "restored.txt" {
		t.Fatalf("remounted picker files = %+v", items)
	}
	switchDraft(ui.KeyDown, 1)
	if items := d.Files.Items(); len(items) != 1 || items[0].Name != "current.txt" || d.Composer.Text != "second" {
		t.Fatalf("second draft lost its files across mounts: %+v", items)
	}
}

func TestComposerCompletionReferenceFeedback(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-02")
	tt := newGalleryTester(t, s.View, 1280, 2400)
	tt.SetLocale("en")
	d := &s.Composers.CompletionForm
	pick := func() string {
		t.Helper()
		mustClick(t, tt, "Message composer")
		tt.Type("@scripts")
		tt.Key(0, ui.KeyEnter)
		refs := d.Composer.References()
		if len(refs) != 1 {
			t.Fatalf("selected references = %+v", refs)
		}
		line := formatStructuredRefLine(refs[0])
		if !tt.HasText(line) {
			t.Fatalf("missing active reference %q", line)
		}
		return line
	}
	line := pick()
	d.ShowDockRefs.Set(true)
	tt.Frame()
	mustClick(t, tt, "Remove scripts/")
	if len(d.Composer.References()) != 0 || tt.HasText(line) {
		t.Fatalf("removed reference remains in feedback: %q", line)
	}
	line = pick()
	tt.Key(ui.Alt, ui.KeyDown)
	if d.Composer.DraftSlotIndex() != 1 || tt.HasText(line) {
		t.Fatal("empty draft shows the previous references")
	}
	tt.Key(ui.Alt, ui.KeyUp)
	if !tt.HasText(line) {
		t.Fatal("switching back did not restore the active reference")
	}
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(d.LastEvent.References) != 1 || !tt.HasText(line) || !tt.HasText(composerCompletionCopy("en", "LastPayloadLabel")) {
		t.Fatal("submitted reference missing")
	}
	// Submitted rows are a snapshot, even if the source metadata later changes.
	d.LastEvent.References[0].Meta = map[string]string{"path": "renamed"}
	tt.Type("new draft")
	if !tt.HasText(line) || tt.HasText(composerCompletionCopy("en", "ActiveRefsLabel")) {
		t.Fatal("new input changed the submitted references")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("/plan")
	tt.Key(0, ui.KeyEnter)
	if d.LastAction != "command" || tt.HasText(line) || tt.HasText(composerCompletionCopy("en", "LastPayloadLabel")) {
		t.Fatal("running a command retained the previous payload")
	}
	tt.Type("@tests")
	tt.Key(0, ui.KeyTab)
	tt.Type("com")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	refs := d.Composer.References()
	if len(refs) != 1 || refs[0].Token == refs[0].FullToken {
		t.Fatalf("expected a short file reference, got %+v", refs)
	}
	short := formatStructuredRefLine(refs[0])
	if !tt.HasText(short) {
		t.Fatal("short reference missing from feedback")
	}
	d.ShortRefs.Set(false)
	tt.Frame()
	refs = d.Composer.References()
	if len(refs) != 1 || refs[0].Token != refs[0].FullToken || !tt.HasText(formatStructuredRefLine(refs[0])) || tt.HasText(short) {
		t.Fatalf("full reference missing after token rewrite: %+v", refs)
	}
}

func TestComposerAttachmentsDraftFeedbackAndLocale(t *testing.T) {
	for _, action := range []string{"switch", "locale", "locale-files", "clear", "reset"} {
		t.Run(action, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Composer-03")
			tt := newGalleryTester(t, s.View, 1280, 1300)
			tt.SetLocale("en")
			d := &s.Composers.AttachmentsForm
			d.InlineAnchors.Set(false)
			tt.Frame()
			click := func(key string) { t.Helper(); mustClick(t, tt, composerAttachmentsCopy("en", key)) }
			if action == "switch" {
				click("ClearAll")
				click("InsertLog")
				mustClick(t, tt, "Message composer")
				for _, slot := range []int{0, 1, 0} {
					if slot == 1 {
						tt.Key(ui.Alt, ui.KeyDown)
					} else if d.Composer.DraftSlotIndex() != 0 {
						tt.Key(ui.Alt, ui.KeyUp)
					}
					if d.Composer.DraftSlotIndex() != slot || len(d.Composer.PastedSnippets()) != 1-slot || !tt.HasText(d.feedback("en")) {
						t.Fatalf("draft %d missing current counts %q", slot, d.feedback("en"))
					}
				}
				return
			}
			click("Reset")
			mustClick(t, tt, "Message composer")
			text := strings.Repeat("pasted log entry\n", 70)
			tt.SetClipboard(text)
			tt.Key(ui.Cmd, ui.KeyV)
			snippets := d.Composer.PastedSnippets()
			if len(snippets) != 2 || d.Composer.Text != "" || snippets[1].Text != text {
				t.Fatalf("unexpected pasted draft, %d snippets and text %q", len(snippets), d.Composer.Text)
			}
			if action == "locale" || action == "locale-files" {
				if action == "locale-files" {
					click("InsertImage")
					if d.Files.Len() != 3 {
						t.Fatal("failed to add the user's image")
					}
				}
				files := d.Files.Items()
				if len(files) < 2 {
					t.Fatal("reset did not restore the sample files")
				}
				tt.SetLocale("zh-Hans")
				s.RestoreBrowserLocation("#components/Composer-01")
				tt.Frame()
				s.RestoreBrowserLocation("#components/Composer-03")
				tt.Frame()
				if got := d.Composer.PastedSnippets(); len(got) != 2 || got[1].Text != text || got[1].ID != snippets[1].ID {
					t.Fatal("relocalizing the example replaced a pasted card")
				}
				if !slices.EqualFunc(d.Files.Items(), files, func(a, b dropzone.Item) bool { return a.ID == b.ID && a.Name == b.Name && slices.Equal(a.Data, b.Data) }) {
					t.Fatal("relocalizing the example replaced attached files")
				}
				return
			}
			tt.Key(ui.Ctrl, ui.KeyEnter)
			if d.LastAction != "submitted" || len(d.LastEvent.PastedSnippets) != 2 || !tt.HasText(d.feedback("en")) {
				t.Fatal("missing submission summary")
			}
			for i, sn := range d.LastEvent.PastedSnippets {
				if sn.Text != "" || sn.LineCount != snippets[i].LineCount {
					t.Fatal("submitted cards should retain their line counts without the pasted text")
				}
			}
			if action == "reset" {
				click("Reset")
			} else {
				click("ClearAll")
			}
			for _, sn := range d.LastEvent.PastedSnippets {
				if sn.Text != "" {
					t.Fatal("cleared feedback retained pasted content")
				}
			}
		})
	}
}

func TestComposerOrchestrationGoalPauseAndReopen(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-06")
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.SetLocale("en")
	tt.Frame()

	mustClick(t, tt, "Goal")
	mustClick(t, tt, "Pause")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Resume"); !ok {
		t.Error("open goal panel did not switch to Resume after pause")
	}
	mustClick(t, tt, "Close goal panel")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Goal"); ok {
		t.Fatal("goal panel stayed open after clicking Close")
	}
	if trigger, ok := tt.AccessByRole(ui.RoleButton, "Goal"); !ok || !strings.Contains(trigger.Description, "Paused") {
		t.Errorf("goal trigger after pause: %q", trigger.Description)
	}
	mustClick(t, tt, "Goal")
	if _, ok := tt.AccessByRole(ui.RoleButton, "Resume"); !ok {
		t.Fatal("paused goal did not reopen with Resume")
	}
}

func TestComposerOrchestrationThinkingPause(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-06")
	tt := newGalleryTester(t, s.View, 1280, 1200)
	tt.SetLocale("en")
	d := &s.Composers.OrchestrationForm
	d.ShowBatchCards.Set(false)
	tt.Frame()
	for remaining := len(d.Composer.OrchestrationBlocks()); remaining > 0; remaining-- {
		if _, ok := d.Composer.NextDispatchableBlock(); !ok {
			break
		}
		mustClick(t, tt, composerOrchCopy("en", "BtnDispatch"))
	}
	if _, ok := d.Composer.NextDispatchableBlock(); ok {
		t.Fatal("dispatch left a queued message")
	}
	mustClick(t, tt, workCopy("en", "Thinking"))
	if d.WorkingExecKey != "thinking" || d.QueuePaused.Peek() {
		t.Fatal("expected thinking with automatic dispatch")
	}
	mustClick(t, tt, "Pause automatic queue dispatch")
	if !d.QueuePaused.Peek() {
		t.Fatal("thinking did not allow pausing dispatch")
	}
}

func TestComposerSettingsRecentSelectionReset(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-08")
	tt := newGalleryTester(t, s.View, 1280, 5200)
	tt.SetLocale("en")
	d := &s.Composers.SettingsForm
	check := func(modified bool) {
		t.Helper()
		reset, ok := tt.AccessByRole(ui.RoleButton, "Reset all")
		_, group := tt.AccessByRole(ui.RoleButton, "Reset")
		if !ok || reset.Disabled == modified || group != modified || (len(d.RecentRanks) > 0) != modified || (d.LastPicked != "") != modified {
			t.Fatalf("modified=%v, reset all disabled=%v, group reset=%v, recent=%d, picked=%q", modified, reset.Disabled, group, len(d.RecentRanks), d.LastPicked)
		}
	}
	check(false)
	for _, label := range []string{"Reset", "Reset all"} {
		mustClick(t, tt, "Message composer")
		tt.Type("@README")
		tt.Key(0, ui.KeyEnter)
		check(true)
		mustClick(t, tt, label)
		check(false)
	}
}

func TestComposerUntouchedAttachmentsFollowLocale(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-03")
	tt := newGalleryTester(t, s.View, 1280, 1100)
	tt.SetLocale("en")
	d := &s.Composers.AttachmentsForm
	initial := d.Composer.Text
	if d.SeededLocale != "en" || !strings.Contains(initial, "[Image 1]") {
		t.Fatalf("unexpected English sample %q", initial)
	}
	tt.SetLocale("zh-Hans")
	s.RestoreBrowserLocation("#components/Composer-01")
	tt.Frame()
	s.RestoreBrowserLocation("#components/Composer-03")
	tt.Frame()
	if d.SeededLocale != "zh-Hans" || d.Composer.Text == initial || d.Files.Len() != 2 || len(d.Composer.PastedSnippets()) != 1 {
		t.Fatalf("untouched sample did not follow the new locale, draft %q", d.Composer.Text)
	}
}

func TestComposerSettingsDockCollapsedToggleLiveAndPreservesManualState(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-08")
	tt := newGalleryTester(t, s.View, 1280, 5200)
	tt.SetLocale("en")
	tt.Frame()

	d := &s.Composers.SettingsForm
	// Ensure the dock has an item so expand/collapse controls are live.
	d.Composer.AddDraftAttachment(composer.QueuedAttachment{ID: "doc-1", Kind: "file", Name: "plan.md"})
	tt.Frame()

	// Toggling the DockCollapsed preference after mount updates DockCollapsed live.
	d.DockCollapsed.Set(true)
	tt.Frame()
	if !d.Composer.DockCollapsed {
		t.Fatal("DockCollapsed preference toggle to true did not collapse dock live")
	}

	// Manually expanding the dock must not be clobbered when another setting changes.
	d.Composer.SetDockCollapsed(false)
	tt.Frame()
	d.CollapseOnSubmit.Set(!d.CollapseOnSubmit.Peek())
	tt.Frame()
	if d.Composer.DockCollapsed {
		t.Fatal("changing another setting clobbered manual dock expand state")
	}

	// Toggling the preference back to false -> true still reacts live.
	d.DockCollapsed.Set(false)
	tt.Frame()
	d.DockCollapsed.Set(true)
	tt.Frame()
	if !d.Composer.DockCollapsed {
		t.Fatal("subsequent DockCollapsed preference toggle did not collapse dock live")
	}
}

func TestComposerToolbarChinesePlanTerminologyConsistent(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-04")
	tt := newGalleryTester(t, s.View, 1280, 1050)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// Settings switch must match the shared Chinese "规划模式" wording.
	if _, ok := tt.AccessByRole(ui.RoleSwitch, "规划模式卡片染色"); !ok {
		t.Fatalf("Composer-04 settings switch should use 规划模式卡片染色: texts=%v", tt.Texts())
	}
	// Opening the + menu must use 规划模式 consistently with the bottom toolbar 规划 pill.
	mustClick(t, tt, "更多操作")
	if !tt.HasText("规划模式") || tt.HasText("计划模式") {
		t.Fatalf("Composer-04 action menu should use 规划模式 consistently: texts=%v", tt.Texts())
	}
	mustClick(t, tt, "规划模式")
	if !tt.HasText("规划") {
		t.Fatalf("enabling Plan mode did not show 规划 pill: texts=%v", tt.Texts())
	}
}

func TestComposerDraftKeycaps(t *testing.T) {
	var d composerInputPreferences
	tt := newGalleryTester(t, func() { ui.Current().SetTheme(theme.Theme(false)); d.seed(); renderShortcutGuidePopover(&d, true) }, 720, 640)
	tt.Frame()
	d.ShortcutsPopoverOpen.Set(true)
	for _, locale := range []string{"en", "zh-Hans"} {
		tt.SetLocale(locale)
		tt.Frame()
		if !slices.Contains(tt.Texts(), "↑") || !slices.Contains(tt.Texts(), "↓") || !slices.Contains(tt.Texts(), "/") {
			t.Errorf("%s draft keycaps %v", locale, tt.Texts())
		}
	}
}
