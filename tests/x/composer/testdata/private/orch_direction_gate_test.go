package composer

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestElementGateWithoutThemeOmitsDirectionWatch(t *testing.T) {
	ui.TakeTurn(t)
	var hostGateObs, elemGateObs *hostGate
	tt := ui.NewTester(func() {
		host := ui.Column()
		hostGateObs = observeHostGate(host)
		track := ui.Row()
		elemGateObs = observeElementGate(track, false)
	}, 320, 120)
	defer tt.Close()
	tt.Frame()

	if hostGateObs == nil || hostGateObs.dir == nil || hostGateObs.rtl == nil {
		t.Fatalf("observeHostGate must populate dir and rtl readers: %+v", hostGateObs)
	}
	if elemGateObs == nil {
		t.Fatal("observeElementGate returned nil")
	}
	if elemGateObs.dir != nil || elemGateObs.rtl != nil {
		t.Fatalf("observeElementGate(track, false) registered duplicate WatchDirection/rtl observers (dir=%v rtl=%v)", elemGateObs.dir, elemGateObs.rtl)
	}
}
