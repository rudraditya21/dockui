package app

import (
	"testing"

	"github.com/rudraditya21/dockui/internal/docker"
)

func TestSnapshotRefreshSchedulesOnePeriodicChain(t *testing.T) {
	model := Model{Docker: docker.NewService()}

	next, cmd := model.Update(docker.SnapshotMsg{})
	model = next.(Model)
	if cmd == nil || !model.snapshotTimerStarted {
		t.Fatal("initial snapshot did not start periodic refresh")
	}

	next, cmd = model.Update(docker.SnapshotMsg{})
	model = next.(Model)
	if cmd != nil || !model.snapshotTimerStarted {
		t.Fatal("action-triggered snapshot started a duplicate periodic refresh")
	}

	_, cmd = model.Update(docker.SnapshotMsg{Periodic: true})
	if cmd == nil {
		t.Fatal("periodic snapshot did not schedule the next refresh")
	}
}
