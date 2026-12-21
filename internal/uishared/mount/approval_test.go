package mount_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/approval"
)

func TestApprovalReleaseInHitSlop(t *testing.T) {
	ui.TakeTurn(t)
	var c *ui.Context
	var st approval.State
	st.SetOpen(true)
	var clicks int
	tt := ui.NewTester(func() {
		c = ui.Current()
		approval.Card(&st, approval.Options{
			Name:    prop.Str("Review"),
			Command: &approval.Command{Text: "echo ok"},
			Actions: []approval.Action{{Label: "Approve", OnClick: func() { clicks++ }}},
		})
	}, 520, 480)
	defer tt.Close()
	if err := tt.Focus("Approve"); err != nil {
		t.Fatal(err)
	}
	for _, host := range mount.ReleaseHosts(c) {
		if ui.Untrack(host.Focused) {
			host.Style(s.HitSlop(8))
			tt.Frame()
			r := host.Bounds()
			pt := r.Center()
			tt.Press(pt, 0)
			pt.X = r.X - 3
			tt.Release(pt)
			if clicks != 1 {
				t.Fatalf("release in hit slop activated %d times", clicks)
			}
			return
		}
	}
	t.Fatal("approval button has no release guard")
}
