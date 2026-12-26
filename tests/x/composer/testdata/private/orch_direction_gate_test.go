package composer

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/composerface"
)

func TestElementGateWithoutThemeOmitsDirectionWatch(t *testing.T) {
	ui.TakeTurn(t)
	var hostGateObs, elemGateObs *composerface.HostGate
	tt := ui.NewTester(func() {
		host := ui.Column()
		hostGateObs = composerface.ObserveHostGate(host)
		track := ui.Row()
		elemGateObs = composerface.ObserveElementGate(track, false)
	}, 320, 120)
	defer tt.Close()
	tt.Frame()

	if hostGateObs == nil || hostGateObs.Dir == nil || hostGateObs.RTL == nil {
		t.Fatalf("composerface.ObserveHostGate must populate dir and rtl readers: %+v", hostGateObs)
	}
	if elemGateObs == nil {
		t.Fatal("composerface.ObserveElementGate returned nil")
	}
	if elemGateObs.Dir != nil || elemGateObs.RTL != nil {
		t.Fatalf("composerface.ObserveElementGate(track, false) registered duplicate WatchDirection/rtl observers (dir=%v rtl=%v)", elemGateObs.Dir, elemGateObs.RTL)
	}
}
