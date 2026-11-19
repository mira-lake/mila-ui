package gallery

import (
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
			tt := ui.NewTester(d.render, tc.width, 1400)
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
			if !r.row.open || reader.Source() != commandStream.FinalOutput ||
				r.row.blocks["cmd"].Source() != commandStream.Command || !tt.HasText("exit 0") {
				t.Fatal("opening the completed command lost its source or exit receipt")
			}
			tt.Advance(time.Minute)
			mustClick(t, tt, label("callReplayCommand"))
			at := func(ms int64) {
				tt.Advance(r.started.Add(time.Duration(ms) * time.Millisecond).Sub(tt.Now()))
			}
			at(62)
			if reader.Source() != "" || tt.HasText("exit 0") || tt.HasText(label("callReplayCommand")) {
				t.Fatal("replay exposed output or completion before the first recorded delta")
			}
			at(63)
			if reader.Source() != "A_001" {
				t.Fatalf("first recorded delta: %q", reader.Source())
			}
			at(64)
			if reader.Source() != "A_001\n" {
				t.Fatalf("split newline arrived out of order: %q", reader.Source())
			}

			at(5500)
			output, found := tt.AccessByRole(ui.RoleTextField, "Output")
			if !found || reader.Editor().ScrollY() <= 0 {
				t.Fatal("bounded Output reader did not follow the live stream")
			}
			bounds := output.Bounds
			tt.Scroll(bounds.X+bounds.W/2, bounds.Y+bounds.H/2, 0, -600)
			if _, found := tt.AccessByRole(ui.RoleButton, tc.latest); !found {
				t.Fatal("manual scroll did not expose the latest-output action")
			}
			mustClick(t, tt, header("callBusy", "5.5 s"))
			applied := r.applied
			at(7000)
			if r.row.open || r.applied <= applied {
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
			at(12877)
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
