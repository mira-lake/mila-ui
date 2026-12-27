package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/taskcard"
)

func TestDispatchRoutesEachTaskToItsOwnConversation(t *testing.T) {
	h := newDispatchHost("en", taskcard.Sent)
	first, second := h.Records[0].Envelope, h.Records[1].Envelope
	if first.TargetID == second.TargetID || first.SourceID != second.SourceID {
		t.Fatal("fixture is not two separately addressed dispatches")
	}
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { renderDispatchHost(&h) })
	}, 1000, 1300)
	tt.SetLocale("en")
	tt.Frame()
	assertCards := func(nav, icons bool) {
		t.Helper()
		if tt.HasText(first.Title) != nav || tt.HasText(second.Title) != icons {
			t.Fatalf("session %s exposed the wrong task cards", h.Session)
		}
	}
	assertCards(true, true)
	if err := tt.Click("Open target ↗"); err != nil {
		t.Fatal(err)
	}
	if h.Session != first.TargetID || h.Location != first.ID {
		t.Fatal("first session link chose another task")
	}
	assertCards(true, false)
	if err := tt.Click("Original message"); err != nil {
		t.Fatal(err)
	}
	if h.Session != planningSession || h.Location != first.ID {
		t.Fatal("origin did not locate the original task")
	}
	assertCards(true, true)
	h.adopt(taskcard.Intent{TaskID: second.TaskID, AttemptID: second.ID, Kind: taskcard.OpenSession})
	tt.Frame()
	if h.Session != second.TargetID || h.Location != second.ID {
		t.Fatal("second dispatch reused the first worker")
	}
	assertCards(false, true)
	if err := tt.Click("Dispatch details"); err != nil {
		t.Fatal(err)
	}
	if h.Detail.Peek() != second.ID || !tt.HasText(second.Instruction) || tt.HasText(first.Instruction) {
		t.Fatal("details did not belong to the selected dispatch")
	}
	if err := tt.Click("Copy instructions"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != second.Instruction {
		t.Fatal("worker copied another task's instructions")
	}
}

func TestDispatchStatusAdoptionPreservesEnvelopeAndOtherTask(t *testing.T) {
	h := newDispatchHost("en", taskcard.Sent)
	original := h.Records[0].Envelope
	other := h.Records[1].Fact
	fact := taskcard.Observation{Phase: taskcard.Failed, Attention: true, Unread: true}
	if !h.apply(original.TaskID, original.ID, 2, fact) {
		t.Fatal("fresh status rejected")
	}
	if h.apply(original.TaskID, original.ID, 1, taskcard.Observation{Phase: taskcard.Running}) || h.apply("wrong", original.ID, 3, fact) || h.apply(original.TaskID, "wrong-attempt", 3, fact) {
		t.Fatal("foreign/stale status adopted")
	}
	if h.apply(original.TaskID, original.ID, 3, taskcard.Observation{Phase: taskcard.Running}) {
		t.Fatal("terminal task restarted")
	}
	if h.Records[0].Envelope != original || h.Records[1].Fact != other {
		t.Fatal("status changed dispatch details or another task")
	}
	// A hidden worker's stale navigation intent must not redirect this worker.
	h.navigate(iconsSession, "")
	h.adopt(taskcard.Intent{TaskID: original.TaskID, AttemptID: original.ID, Kind: taskcard.OpenSession})
	if h.Session != iconsSession {
		t.Fatal("unrelated conversation accepted stale navigation")
	}
}

func TestTaskcardRoutesAndHiddenIdle(t *testing.T) {
	for _, code := range []string{"TaskCard-01", "TaskCard-02"} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + code)
		builds := 0
		tt := newGalleryTester(t, func() { builds++; s.View() }, 1280, 1000)
		tt.SetLocale("en")
		tt.Frame()
		tt.Advance(time.Second)
		if !tt.HasText(taskCopy("en", "Task")) && !tt.HasText(taskCopy("zh-Hans", "Task")) {
			t.Fatal("missing task card")
		}
		n, stats := builds, tt.Stats()
		tt.Advance(time.Second)
		if n != builds || stats.Made != tt.Stats().Made || stats.Arranged != tt.Stats().Arranged {
			t.Fatal("task view rebuilt at idle")
		}
		s.RestoreBrowserLocation("#components/DesignFoundation-01")
		tt.Frame()
		tt.Advance(time.Second)
		n, stats = builds, tt.Stats()
		tt.Advance(time.Second)
		if n != builds || stats.Made != tt.Stats().Made || stats.Arranged != tt.Stats().Arranged {
			t.Fatal("hidden task view rebuilt")
		}
		s.Close()
	}
}

func TestReceivingConversationDoesNotRepeatSourceReply(t *testing.T) {
	h := newDispatchHost("en", taskcard.Received)
	tt := newGalleryTester(t, func() { renderDispatchHost(&h) }, 1000, 1000)
	tt.SetLocale("en")
	tt.Frame()
	if tt.HasText(taskCopy("en", "Reply")) || tt.HasText(taskCopy("en", "Message")) || tt.HasText(h.Records[1].Envelope.Title) {
		t.Fatal("receiver inherited the coordinator's message list")
	}
	if !tt.HasText(taskCopy("en", "ReceivedReply")) {
		t.Fatal("missing receiver acknowledgement")
	}
}

func TestTaskcardFormSwitchDoesNotReuseOtherEndpointHost(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TaskCard-01")
	tt := newGalleryTester(t, func() { s.View() }, 1280, 1000)
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText(taskCopy("en", "Reply")) {
		t.Fatal("source form started elsewhere")
	}
	if err := tt.Click("Received Task Card"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText(taskCopy("en", "ReceivedReply")) || tt.HasText(taskCopy("en", "Reply")) {
		t.Fatal("receiver reused source host")
	}
	if err := tt.Click("Sent Task Card"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText(taskCopy("en", "Reply")) {
		t.Fatal("source reused receiving host")
	}
}

func TestDispatchAlignmentUsesTheWholeConversationColumn(t *testing.T) {
	for _, compact := range []bool{false, true} {
		h := newDispatchHost("en", taskcard.Sent)
		h.Narrow.Set(compact)
		tt := newGalleryTester(t, func() {
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Children(func() { renderDispatchHost(&h) })
		}, 1000, 1200)
		tt.SetLocale("en")
		tt.Frame()
		sent, ok := tt.Find("Open target ↗")
		if !ok {
			t.Fatal("missing sent details")
		}
		h.navigate(navigationSession, "")
		tt.Frame()
		received, ok := tt.Find("Dispatch details")
		if !ok {
			t.Fatal("missing received details")
		}
		if received.X+received.W < 964 || received.X+received.W > 980 || received.X-sent.X < 300 {
			t.Fatalf("compact=%v sent=%+v received=%+v", compact, sent, received)
		}
	}
	s := New()
	defer s.Close()
	for i, code := range []string{"TaskCard-01", "TaskCard-02"} {
		if detail := s.taskcardSections(i); detail.BuildCode != nil || detail.resolveCode() != compiledExample(code) {
			t.Fatalf("%s expected static compiled example, dynamic=%v", code, detail.BuildCode != nil)
		}
	}
}

func TestToolCallDispatchOpensRecordedReceiverAndReturnsToOriginal(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		d := toolCallDemo{page: "host"}
		tt := newGalleryTester(t, d.render, 360, 740)
		tt.SetLocale(locale)
		for _, key := range []string{"callHeadTask", "callHeadDelegate"} {
			m := inventoryMaterials[key]
			a := m.Dispatch
			r := d.dispatch.record(a.ID)
			if a.SourceID != m.Session || a.ID == "" || a.TargetID == "" || a.TargetID == a.TaskID || a.TargetID == a.SourceID {
				t.Fatal("missing independent thread identity", key)
			}
			status := galleryText(locale, "callTaskAccepted")
			if r.Fact.Phase == taskcard.Running {
				status = taskCopy(locale, "Running")
			}
			head := galleryText(locale, key+"Name") + " " + a.Title + " " + status
			mustClick(t, tt, head)
			if !r.Reading[taskcard.Sent].IsExpanded() || d.dispatch.side() != taskcard.Sent || !tt.HasText(a.Instruction) {
				t.Fatal("disclosure navigated or lost instructions", key)
			}
			title, visible := tt.Find(a.Title)
			if !visible || title.X < 0 || title.X+title.W > 361 || !tt.HasText(r.Envelope.DispatchedAt) {
				t.Fatal("expanded task lost its readable title or dispatch time", key, title)
			}
			shot(t, tt, "dispatch-"+key+"-"+locale)
			jump := taskCopy(locale, "OpenTarget") + " · " + a.Target
			link, ok := tt.Find(jump)
			summary, found := tt.Find(head)
			tt.MoveTo(ui.Point{X: summary.X + 12, Y: summary.Y + summary.H/2})
			tt.Advance(200 * time.Millisecond)
			if !ok || !found || link.X < summary.X || link.X+link.W > summary.X+summary.W || link.H < 22 {
				t.Fatal("session target outside disclosure", summary, link)
			}
			mustClick(t, tt, jump)
			if d.dispatch.Session != a.TargetID || d.dispatch.Location != a.ID || !r.Reading[taskcard.Sent].IsExpanded() || r.Reading[taskcard.Received].IsExpanded() {
				t.Fatal("wrong receiver or shared reading", key)
			}
			for i := range d.dispatch.Records {
				other := &d.dispatch.Records[i]
				if other.Envelope.ID != a.ID && tt.HasText(other.Envelope.Title) {
					t.Fatal("receiver includes an unrelated task")
				}
			}
			mustClick(t, tt, a.Title)
			mustClick(t, tt, galleryText(locale, "callCopyExcerpt"))
			if tt.Clipboard() != a.Instruction {
				t.Fatal("received instruction changed", key)
			}
			mustClick(t, tt, taskCopy(locale, "Origin"))
			if d.dispatch.Session != a.SourceID || d.dispatch.Location != a.ID || !tt.HasText(a.Instruction) {
				t.Fatal("original dispatch was not restored", key)
			}
			mustClick(t, tt, head)
		}
	}
}

func TestDispatchMountedStatusAndIndependentControls(t *testing.T) {
	h := newDispatchHost("en", taskcard.Sent)
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() { renderDispatchHost(&h); h.controls() })
	}, 920, 1200)
	tt.SetLocale("en")
	a := h.Records[0].Envelope
	if !h.apply(a.TaskID, a.ID, 2, taskcard.Observation{Phase: taskcard.Returned, Unread: true}) {
		t.Fatal("fresh receipt rejected")
	}
	tt.Frame()
	checked := func(key string) bool {
		t.Helper()
		box, ok := tt.AccessByRole(ui.RoleCheckBox, taskCopy("en", key))
		if !ok {
			t.Fatalf("missing checkbox %s", key)
		}
		return box.Checked
	}
	if !checked("Unread") || !tt.HasText(taskCopy("en", "Returned")) {
		t.Fatalf("mounted controls unread=%v, returned=%v", checked("Unread"), tt.HasText(taskCopy("en", "Returned")))
	}
	mustClick(t, tt, taskCopy("en", "Attention"))
	if !h.Records[0].Fact.Attention || !h.Records[0].Fact.Unread {
		t.Fatal("attention edit lost independent unread status")
	}
	mustClick(t, tt, taskCopy("en", "TaskSelection"))
	next := h.Records[1].Envelope
	row, ok := tt.AccessByRole(ui.RoleListItem, next.Title)
	if !ok {
		t.Fatal("the second task is missing from the picker")
	}
	tt.ClickAt(row.Bounds.Center())
	tt.Advance(time.Second)
	if h.Selected != next.ID || h.current() != &h.Records[1] || checked("Unread") || checked("Attention") {
		t.Fatal("next task reused the previous receipt")
	}
	mustClick(t, tt, taskCopy("en", "Unread"))
	if !h.Records[1].Fact.Unread || !h.Records[0].Fact.Unread {
		t.Fatal("change reached the wrong task")
	}
}

func TestDispatchDetailsRevealSameTaskAgain(t *testing.T) {
	h := newDispatchHost("en", taskcard.Received)
	scroll := ui.NewScrollState()
	tt := newGalleryTester(t, func() {
		ui.ScrollView().TrackScroll(scroll).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { renderDispatchHost(&h) })
	}, 720, 204)
	tt.SetLocale("en")
	details := taskCopy("en", "Details")
	copyLabel := taskCopy("en", "Copy")
	closeLabel := taskCopy("en", "Close")
	for attempt := 1; attempt <= 2; attempt++ {
		mustClick(t, tt, details)
		action, ok := tt.AccessByRole(ui.RoleButton, closeLabel)
		if !ok || action.Offscreen || scroll.Y() <= 0 || h.Reveal || h.Detail.Peek() != h.Records[0].Envelope.ID {
			t.Fatalf("attempt %d: detail=%q scroll=%g close=%+v pending=%v", attempt, h.Detail.Peek(), scroll.Y(), action.Bounds, h.Reveal)
		}
		if attempt == 1 {
			tt.Scroll(ui.Point{X: 32, Y: 90}, 0, -1000)
			tt.Advance(time.Second)
			action, ok = tt.AccessByRole(ui.RoleButton, closeLabel)
			if !ok || !action.Offscreen || scroll.Y() != 0 {
				t.Fatalf("scrolling away lost the mounted panel or left its action visible: y=%g close=%+v", scroll.Y(), action.Bounds)
			}
		}
	}
	// The panel is taller than the viewport. Scroll past its header to its own copy action.
	tt.Scroll(ui.Point{X: 4, Y: 90}, 0, 1000)
	mustClick(t, tt, copyLabel)
	if tt.Clipboard() != h.Records[0].Envelope.Instruction {
		t.Fatal("the revealed panel copied a different dispatch")
	}
}

func TestTaskcardDirectionUpdatesBesideTabsAcrossEndpoints(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run("TaskCard-01/"+locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/DesignFoundation-01")
			tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)
			tt.Frame()
			s.RestoreBrowserLocation("#components/TaskCard-01")
			tt.Frame()
			tt.Frame()

			sentTitle := taskCopy(locale, "SentTitle")
			if !tt.HasText(sentTitle) {
				t.Fatalf("missing main page title %q", sentTitle)
			}
			usageHeading := taskCopy(locale, "Usage")
			if _, ok := tt.AccessByRole(ui.RoleHeading, usageHeading); !ok {
				t.Fatalf("missing neutral stage heading %q", usageHeading)
			}
			sentBadge := taskCopy(locale, "SentUsage")
			receivedBadge := taskCopy(locale, "ReceivedUsage")
			toLabel := taskCopy(locale, "To")
			fromLabel := taskCopy(locale, "From")
			sourceName := taskCopy(locale, "Source")
			targetName := taskCopy(locale, "Target")
			iconsTarget := taskCopy(locale, "IconsTarget")

			// Initially on sending session: direction strip beside tabs shows Sent -> targets.
			if !tt.HasText(sentBadge) || !tt.HasText(toLabel) || !tt.HasText(targetName+" · "+iconsTarget) {
				t.Fatalf("initial sent direction missing: texts=%v", tt.Texts())
			}
			if tt.HasText(receivedBadge) {
				t.Fatalf("initial sent session unexpectedly showed %q", receivedBadge)
			}
			// Direction strip sits on the same horizontal row beside the last tab on desktop.
			lastTab, ok := tt.AccessByRole(ui.RoleButton, iconsTarget)
			if !ok {
				t.Fatalf("missing tab button %q", iconsTarget)
			}
			badgeRect, ok := tt.Find(sentBadge)
			if !ok {
				t.Fatalf("missing direction badge %q", sentBadge)
			}
			if badgeRect.X < lastTab.Bounds.X+lastTab.Bounds.W || badgeRect.Y > lastTab.Bounds.Y+lastTab.Bounds.H || badgeRect.Y+badgeRect.H < lastTab.Bounds.Y {
				t.Fatalf("sent direction badge not beside tabs: tab=%+v badge=%+v", lastTab.Bounds, badgeRect)
			}

			// Follow outbound arrow into the receiving session.
			mustClick(t, tt, taskCopy(locale, "OpenTarget"))
			tt.Frame()
			if s.BrowserLocation() != "#components/TaskCard-01" || !tt.HasText(sentTitle) {
				t.Fatalf("cross-session navigation altered page title or route: loc=%q", s.BrowserLocation())
			}
			if tt.HasText(sentBadge) {
				t.Fatalf("receiving endpoint still displayed stale %q", sentBadge)
			}
			if !tt.HasText(receivedBadge) || !tt.HasText(fromLabel) {
				t.Fatalf("receiving endpoint missing direction summary: texts=%v", tt.Texts())
			}
			// Active tab name must not be repeated as a redundant caption underneath the tabs.
			countTarget := 0
			for _, txt := range tt.Texts() {
				if txt == targetName {
					countTarget++
				}
			}
			if countTarget != 1 {
				t.Fatalf("expected active session name %q once (on tab), found %d times: %v", targetName, countTarget, tt.Texts())
			}
			recvBadgeRect, ok := tt.Find(receivedBadge)
			if !ok {
				t.Fatalf("missing received direction badge %q", receivedBadge)
			}
			if recvBadgeRect.X < lastTab.Bounds.X+lastTab.Bounds.W || recvBadgeRect.Y > lastTab.Bounds.Y+lastTab.Bounds.H || recvBadgeRect.Y+recvBadgeRect.H < lastTab.Bounds.Y {
				t.Fatalf("received direction badge not beside tabs: tab=%+v badge=%+v", lastTab.Bounds, recvBadgeRect)
			}

			// Return to the original sending session.
			mustClick(t, tt, taskCopy(locale, "Origin"))
			tt.Frame()
			if !tt.HasText(sentBadge) || tt.HasText(receivedBadge) {
				t.Fatalf("returning to origin did not restore sent direction: texts=%v", tt.Texts())
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, sourceName); !ok {
				t.Fatalf("missing source tab button %q", sourceName)
			}
			for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
				s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
				tt.Frame()
				if r, ok := tt.Find(sentBadge); !ok || r.W <= 0 || r.H <= 0 {
					t.Fatalf("mode %v lost sent direction badge: ok=%v rect=%+v", mode, ok, r)
				}
			}
		})

		t.Run("TaskCard-02/"+locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/DesignFoundation-01")
			tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)
			tt.Frame()
			s.RestoreBrowserLocation("#components/TaskCard-02")
			tt.Frame()
			tt.Frame()

			if !tt.HasText(taskCopy(locale, "ReceivedTitle")) {
				t.Fatalf("missing main page title on TaskCard-02")
			}
			if !tt.HasText(taskCopy(locale, "ReceivedUsage")) || !tt.HasText(taskCopy(locale, "From")) || tt.HasText(taskCopy(locale, "SentUsage")) {
				t.Fatalf("TaskCard-02 initial direction mismatch: texts=%v", tt.Texts())
			}
			// Switch via the source tab button to the sending session.
			sourceTab, ok := tt.AccessByRole(ui.RoleButton, taskCopy(locale, "Source"))
			if !ok {
				t.Fatal("missing source tab button")
			}
			tt.ClickAt(sourceTab.Bounds.Center())
			tt.Frame()
			if !tt.HasText(taskCopy(locale, "SentUsage")) || tt.HasText(taskCopy(locale, "ReceivedUsage")) {
				t.Fatalf("switching to source tab did not update direction: texts=%v", tt.Texts())
			}
		})
	}

	// Narrow host wraps the direction indicator cleanly below tabs without clipping.
	h := newDispatchHost("en", taskcard.Received)
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() {
			renderDispatchHost(&h)
		})
	}, 520, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	lastTab, ok := tt.AccessByRole(ui.RoleButton, taskCopy("en", "IconsTarget"))
	if !ok {
		t.Fatal("missing narrow tab button")
	}
	badgeRect, ok := tt.Find(taskCopy("en", "ReceivedUsage"))
	if !ok {
		t.Fatal("missing wrapped direction badge")
	}
	if badgeRect.X < 0 || badgeRect.X+badgeRect.W > 520 || badgeRect.Y < lastTab.Bounds.Y+lastTab.Bounds.H {
		t.Fatalf("narrow direction strip overlapped tabs or overflowed width: tab=%+v badge=%+v", lastTab.Bounds, badgeRect)
	}
}

func terminalDispatch(phase taskcard.Phase) bool {
	return phase == taskcard.Returned || phase == taskcard.Failed || phase == taskcard.Interrupted || phase == taskcard.Canceled
}

func (h *dispatchHost) apply(taskID, id string, version uint64, fact taskcard.Observation) bool {
	r := h.record(id)
	if r == nil || r.Envelope.TaskID != taskID || version <= r.Version || terminalDispatch(r.Fact.Phase) && fact.Phase != r.Fact.Phase {
		return false
	}
	r.Version = version
	r.publish(fact)
	return true
}

func (d *toolCallDemo) render() { d.renderStage(true) }
