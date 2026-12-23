package working_test

import (
	"strings"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/working"
)

func TestWorkingDetailsRoundHeadingOpaqueAndOrdinal(t *testing.T) {
	opaqueIDs := []struct {
		name  string
		round string
	}{
		{"title", "title"},
		{"active", "active"},
		{"uuid", "550e8400-e29b-41d4-a716-446655440000"},
		{"empty", ""},
		{"spaces", "   "},
		{"zero", "0"},
		{"leading-zero", "04"},
		{"negative", "-2"},
		{"prefixed-digits", "turn-9"},
		{"timestamp-ms", "1766518911000"},
		{"overlong-digits", strings.Repeat("9", 24)},
	}

	for _, locale := range []struct {
		tag            string
		detailsBtn     string
		wantCurrent    string
		wantOutcome    string
		outcomeText    string
		wantOrdinal9   string
		wantOrdinal12  string
		wantOrdinalOut string
	}{
		{
			tag: "zh-Hans", detailsBtn: "详情",
			wantCurrent: "本轮", wantOutcome: "本轮 · 已完成", outcomeText: "已完成",
			wantOrdinal9: "第 9 轮", wantOrdinal12: "第 12 轮", wantOrdinalOut: "第 12 轮 · 已完成",
		},
		{
			tag: "en", detailsBtn: "Details",
			wantCurrent: "This turn", wantOutcome: "This turn · Completed", outcomeText: "Completed",
			wantOrdinal9: "Round 9", wantOrdinal12: "Round 12", wantOrdinalOut: "Round 12 · Completed",
		},
	} {
		t.Run(locale.tag, func(t *testing.T) {
			for _, tc := range opaqueIDs {
				t.Run("bar/"+tc.name, func(t *testing.T) {
					ref := working.MetricsRef{Session: "s", Thread: "th", Round: tc.round, Window: "win-bar"}
					snap := working.MetricsSnapshot{
						Ref:      ref,
						Terminal: true,
						Outcome:  locale.outcomeText,
						Metrics:  []working.Metric{{ID: "total", Label: "Total", Value: "567", Known: true}},
					}
					var settingsRef working.MetricsRef
					tt := newWindow(t, func() {
						working.Bar(barData(working.BarData{
							Visible:  true,
							Status:   "Ready",
							Slot:     ref,
							Snapshot: snap,
						}), working.BarOptions{
							MetricsOptions: working.MetricsOptions{
								IDs: []string{},
								OnSettings: func(r working.MetricsRef, _ string) {
									settingsRef = r
								},
							},
						})
					}, 640, 360, testkit.WithReduceMotion(true))
					tt.SetLocale(locale.tag)
					tt.Frame()

					tt.MustClick(locale.detailsBtn)
					if !tt.HasText(locale.wantOutcome) {
						t.Fatalf("bar grouped details for round=%q missing %q; texts=%v", tc.round, locale.wantOutcome, tt.Texts())
					}
					if tc.round != "" && strings.TrimSpace(tc.round) != "" && tt.HasText(tc.round) {
						t.Fatalf("bar grouped details leaked raw opaque round %q; texts=%v", tc.round, tt.Texts())
					}
					if tc.round == "turn-9" && (tt.HasText("第 9 轮") || tt.HasText("Round 9")) {
						t.Fatalf("bar grouped details guessed ordinal from %q; texts=%v", tc.round, tt.Texts())
					}
					settingsLabel := "Displayed metrics"
					if locale.tag == "zh-Hans" {
						settingsLabel = "显示项目"
					}
					tt.MustClick(settingsLabel)
					if settingsRef != ref {
						t.Fatalf("OnSettings lost original opaque ref: got %+v want %+v", settingsRef, ref)
					}
				})

				t.Run("round-structured/"+tc.name, func(t *testing.T) {
					ref := working.MetricsRef{Session: "s", Thread: "th", Round: tc.round, Window: "win-round"}
					snap := working.MetricsSnapshot{
						Ref:      ref,
						Terminal: true,
						Outcome:  locale.outcomeText,
						Metrics:  []working.Metric{{ID: "total", Label: "Total", Value: "567", Known: true}},
					}
					tt := newWindow(t, func() {
						working.RoundMetrics(snapOf(snap), refOf(ref), working.MetricsOptions{IDs: []string{}})
					}, 640, 360, testkit.WithReduceMotion(true))
					tt.SetLocale(locale.tag)
					tt.Frame()

					tt.MustClick(locale.detailsBtn)
					if !tt.HasText(locale.wantCurrent) {
						t.Fatalf("structured details for round=%q missing %q; texts=%v", tc.round, locale.wantCurrent, tt.Texts())
					}
					if !tt.HasText(locale.outcomeText) {
						t.Fatalf("structured details dropped terminal outcome %q; texts=%v", locale.outcomeText, tt.Texts())
					}
					if tc.round != "" && strings.TrimSpace(tc.round) != "" && tt.HasText(tc.round) {
						t.Fatalf("structured details leaked raw opaque round %q; texts=%v", tc.round, tt.Texts())
					}
					if tc.round == "turn-9" && (tt.HasText("第 9 轮") || tt.HasText("Round 9")) {
						t.Fatalf("structured details guessed ordinal from %q; texts=%v", tc.round, tt.Texts())
					}
				})
			}

			// Positive integer ordinals preserve existing localized numbering.
			t.Run("ordinals-9-and-12", func(t *testing.T) {
				ref := working.MetricsRef{Session: "s", Thread: "th", Round: "9", Window: "win-ord"}
				snap := working.MetricsSnapshot{
					Ref:     ref,
					Metrics: []working.Metric{{ID: "total", Label: "Total", Value: "50", Known: true}},
				}
				barSig := ui.NewSignalFunc(working.BarData{Visible: true, Status: "Working", Slot: ref, Snapshot: snap}, nil)
				tt := newWindow(t, func() {
					ui.Current().SetTheme(theme.Theme(true))
					ui.Column().Style(st.Size(st.Fill)).Children(func() {
						working.Bar(barSig.Get, working.BarOptions{MetricsOptions: working.MetricsOptions{IDs: []string{}}})
					})
				}, 640, 360, testkit.WithReduceMotion(true))
				tt.SetLocale(locale.tag)
				tt.Frame()

				tt.MustClick(locale.detailsBtn)
				if !tt.HasText(locale.wantOrdinal9) {
					t.Fatalf("ongoing ordinal round 9 missing %q; texts=%v", locale.wantOrdinal9, tt.Texts())
				}

				ref12 := working.MetricsRef{Session: "s", Thread: "th", Round: "12", Window: "win-ord"}
				snap12 := working.MetricsSnapshot{
					Ref:      ref12,
					Terminal: true,
					Outcome:  locale.outcomeText,
					Metrics:  []working.Metric{{ID: "total", Label: "Total", Value: "80", Known: true}},
				}
				barSig.Set(working.BarData{Visible: true, Status: locale.outcomeText, Slot: ref12, Snapshot: snap12})
				tt.Frame()
				// Switching round dismisses open details popover.
				if tt.HasText(locale.wantOrdinal9) {
					t.Fatal("details remained open across round switch")
				}
				tt.MustClick(locale.detailsBtn)
				if !tt.HasText(locale.wantOrdinalOut) {
					t.Fatalf("terminal ordinal round 12 missing %q; texts=%v", locale.wantOrdinalOut, tt.Texts())
				}
			})
		})
	}
}

func TestWorkingDetailsOpaqueIdentitySwitchLocaleAndCrossWindow(t *testing.T) {
	refTitle := working.MetricsRef{Session: "s", Thread: "th", Round: "title", Window: "w1"}
	refActive := working.MetricsRef{Session: "s", Thread: "th", Round: "active", Window: "w1"}
	snapSig := ui.NewSignalFunc(working.MetricsSnapshot{
		Ref:      refTitle,
		Terminal: true,
		Outcome:  "Completed",
		Metrics:  []working.Metric{{ID: "total", Label: "Total", Value: "300", Known: true}},
	}, nil)
	slotSig := ui.NewSignal(refTitle)

	var settingsGot []working.MetricsRef
	tt1 := newWindow(t, func() {
		working.RoundMetrics(snapSig.Get, slotSig.Get, working.MetricsOptions{
			IDs:        []string{},
			OnSettings: func(r working.MetricsRef, _ string) { settingsGot = append(settingsGot, r) },
		})
	}, 640, 360, testkit.WithReduceMotion(true))
	tt1.SetLocale("zh-Hans")
	tt1.Frame()

	// Second window with distinct window ID keeps independent popover state.
	refW2 := working.MetricsRef{Session: "s", Thread: "th", Round: "title", Window: "w2"}
	snapW2 := working.MetricsSnapshot{
		Ref:      refW2,
		Terminal: true,
		Outcome:  "Completed",
		Metrics:  []working.Metric{{ID: "total", Label: "Total", Value: "777", Known: true}},
	}
	tt2 := newWindow(t, func() {
		working.RoundMetrics(snapOf(snapW2), refOf(refW2), working.MetricsOptions{IDs: []string{}})
	}, 640, 360, testkit.WithReduceMotion(true))
	tt2.SetLocale("zh-Hans")
	tt2.Frame()

	tt1.MustClick("详情")
	if !tt1.HasText("本轮") || tt1.HasText("title") {
		t.Fatalf("w1 opaque round title wrong heading: %v", tt1.Texts())
	}
	if tt2.HasText("本轮") {
		t.Fatal("opening opaque round details in w1 opened w2")
	}

	// Live locale switch updates heading while keeping popover open and identity intact.
	tt1.SetLocale("en")
	tt1.Frame()
	if !tt1.HasText("This turn") || tt1.HasText("title") {
		t.Fatalf("locale switch to en did not update heading: %v", tt1.Texts())
	}
	tt1.MustClick("Displayed metrics")
	if len(settingsGot) != 1 || settingsGot[0] != refTitle {
		t.Fatalf("OnSettings ref after locale switch = %+v, want [%+v]", settingsGot, refTitle)
	}

	// Delayed receipt for a different opaque round ("active") does not match slot "title".
	snapSig.Set(working.MetricsSnapshot{
		Ref:      refActive,
		Terminal: true,
		Outcome:  "Completed",
		Metrics:  []working.Metric{{ID: "total", Label: "Total", Value: "999", Known: true}},
	})
	tt1.Frame()
	if tt1.HasText("This turn") || tt1.HasText("999") {
		t.Fatalf("mismatched opaque round receipt rendered in previous slot: %v", tt1.Texts())
	}
	if _, ok := tt1.AccessByRole(ui.RoleButton, "Details"); ok {
		t.Fatal("mismatched opaque round left Details trigger active")
	}

	// Ongoing (non-terminal, empty outcome) opaque round in Bar opens and closes via keyboard.
	refOngoing := working.MetricsRef{Session: "s", Thread: "th", Round: "active", Window: "w-kb"}
	snapOngoing := working.MetricsSnapshot{
		Ref:     refOngoing,
		Metrics: []working.Metric{{ID: "total", Label: "Total", Value: "567", Known: true}},
	}
	ttKB := newWindow(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
		working.Bar(barData(working.BarData{
			Visible:   true,
			Execution: working.ExecutionWorking,
			Slot:      refOngoing,
			Snapshot:  snapOngoing,
		}), working.BarOptions{MetricsOptions: working.MetricsOptions{IDs: []string{}}})
	}, 640, 360, testkit.WithReduceMotion(true))
	ttKB.SetLocale("zh-Hans")
	ttKB.Frame()

	btn, ok := ttKB.AccessByRole(ui.RoleButton, "详情")
	if !ok {
		t.Fatal("missing Details button on ongoing opaque round")
	}
	ttKB.ClickAt(btn.Bounds.Center())
	ttKB.Frame()
	if !ttKB.HasText("本轮") || ttKB.HasText("active") || ttKB.HasText("本轮 ·") {
		t.Fatalf("ongoing opaque round grouped details unexpected heading: %v", ttKB.Texts())
	}
	ttKB.Key(0, ui.KeyEscape)
	ttKB.Frame()
	if ttKB.HasText("本轮") {
		t.Fatalf("Escape did not dismiss ongoing opaque round details: %v", ttKB.Texts())
	}
}
