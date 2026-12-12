package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestToolCallRecordedCommandOutputPlayback(t *testing.T) {
	for _, tc := range []struct {
		locale, latest, copy string
		width                int
	}{
		{"en", "Latest output · Output", "Copy original source · Output", 360},
		{"zh-Hans", "最新输出 · Output", "复制原文 · Output", 780},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			var d toolCallDemo
			var now func() time.Time
			tt := newGalleryTester(t, func() { now = ui.Current().Now; d.render() }, float32(tc.width), 1400)
			tt.SetLocale(tc.locale)
			r := &d.commandOutput
			label := func(key string) string { return galleryText(tc.locale, key) }
			header := func(status, elapsed string) string {
				return strings.Join([]string{label("callCommand"), label("callStreamCommand"), label(status), elapsed}, " ")
			}
			completed := header("callDone", "12.8 s")
			if tt.HasText(label("callReplayCommand")) {
				t.Fatal("folded command exposed the replay footer")
			}
			mustClick(t, tt, completed)
			reader := r.row.blocks["out"]
			if !r.row.open.Peek() || reader.Source() != commandStream.FinalOutput ||
				r.row.blocks["cmd"].Source() != commandStream.Command || !tt.HasText("exit 0") {
				t.Fatal("opening the completed command lost its source or exit receipt")
			}
			tt.Advance(time.Minute)
			mustClick(t, tt, label("callReplayCommand"))
			at := func(ms int64) {
				tt.Advance(r.started.Add(time.Duration(ms)*time.Millisecond).Sub(now()) - 16*time.Millisecond)
			}
			at(62)
			if reader.Source() != "" || tt.HasText("exit 0") || tt.HasText(label("callReplayCommand")) {
				t.Fatal("replay exposed output or completion before the first recorded delta")
			}
			// A refresh advances the tester by 16 ms. Sample each side of
			// the split newline and completion in live readers at exact times.
			for _, delta := range []struct {
				ms   int64
				want string
			}{{63, "A_001"}, {64, "A_001\n"}, {12877, commandStream.FinalOutput}} {
				t.Run(fmt.Sprintf("%dms", delta.ms), func(t *testing.T) {
					probe := commandOutputReplay{restart: true}
					probe.row.open = ui.NewSignal(true)
					var clock toolReplayClock
					var probeNow func() time.Time
					sample := newGalleryTester(t, func() {
						frame := clock.toolFrame(true)
						probeNow = frame.now
						probe.render(92, nil, frame)
					}, float32(tc.width), 700)
					sample.SetLocale(tc.locale)
					sample.Advance(time.Duration(delta.ms)*time.Millisecond - probeNow().Sub(probe.started) - 16*time.Millisecond)
					if got := probe.row.blocks["out"].Source(); got != delta.want || sample.HasText("exit 0") != (delta.ms == 12877) {
						t.Fatalf("recorded delta at %dms: %q", delta.ms, got)
					}
				})
			}
			at(5500)
			output, found := tt.AccessByRole(ui.RoleTextField, "Output")
			if !found || reader.Editor().ScrollY() <= 0 {
				t.Fatal("bounded Output reader did not follow the live stream")
			}
			bounds := output.Bounds
			tt.Scroll(ui.Point{X: bounds.X + bounds.W/2, Y: bounds.Y + bounds.H/2}, 0, -600)
			tt.Frame() // publish the reader position after the scroll
			if _, found := tt.AccessByRole(ui.RoleButton, tc.latest); !found {
				t.Fatal("manual scroll did not expose the latest-output action")
			}
			mustClick(t, tt, header("callBusy", "5.5 s"))
			applied := r.applied
			at(7000)
			if r.row.open.Peek() || r.applied <= applied {
				t.Fatal("folding the command interrupted playback")
			}
			mustClick(t, tt, header("callBusy", "7.0 s"))
			if r.row.blocks["out"] != reader || reader.Source() != r.output || reader.Editor().ScrollY() > 1 {
				t.Fatal("reopening the active command changed the reader or its reading position")
			}
			mustClick(t, tt, tc.latest)
			if reader.Editor().ScrollY() <= 0 {
				t.Fatal("the latest-output action did not return to the end")
			}

			at(12870)
			want, ok := strings.CutPrefix(commandStream.FinalOutput, "A_000\n")
			if !ok || reader.Source() != want || !strings.HasSuffix(reader.Source(), "A_END\n") || tt.HasText("exit 0") {
				t.Fatal("the final delta changed the recorded snapshot or exposed completion early")
			}
			// The completion is seven milliseconds later, inside one refresh.
			tt.Frame()
			if r.row.blocks["out"] != reader || reader.Source() != commandStream.FinalOutput || !tt.HasText("exit 0") || !tt.HasText(completed) {
				t.Fatal("the authoritative snapshot and exit receipt did not replace the provisional stream")
			}
			mustClick(t, tt, tc.copy)
			if tt.Clipboard() != commandStream.FinalOutput {
				t.Fatal("Output copy lost the leading line or changed the recorded snapshot")
			}
		})
	}
}

func TestToolCallCommandOutputPrefixes(t *testing.T) {
	var replay commandOutputReplay
	var want strings.Builder
	if commandStream.InitialOutput != nil {
		want.WriteString(*commandStream.InitialOutput)
	}
	for i, delta := range commandStream.Deltas {
		want.WriteString(delta.Text)
		if i+1 < len(commandStream.Deltas) && delta.AtMS == commandStream.Deltas[i+1].AtMS {
			continue // all deltas at one timestamp arrive together
		}
		due := time.Duration(delta.AtMS) * time.Millisecond
		next := replay.advance(due)
		if replay.output != want.String() || replay.applied != i+1 || next <= due {
			t.Fatalf("delta %d: applied %d, next %v, output %q", i, replay.applied, next, replay.output)
		}
	}
	last := time.Duration(commandStream.Deltas[len(commandStream.Deltas)-1].AtMS) * time.Millisecond
	allocs := testing.AllocsPerRun(100, func() {
		replay = commandOutputReplay{}
		replay.advance(last)
	})
	t.Logf("catching up %d deltas took %.0f allocations", len(commandStream.Deltas), allocs)
	if replay.output != want.String() || allocs != 0 {
		t.Fatalf("catch-up produced %d bytes with %.0f allocations, want %d bytes with no allocations", len(replay.output), allocs, want.Len())
	}
}
