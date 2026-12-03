package app

import (
	"testing"

	"github.com/rudraditya21/dockui/internal/docker"
	dockercontainer "github.com/rudraditya21/dockui/internal/docker/container"
	"github.com/rudraditya21/dockui/internal/types"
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

func TestOlderSnapshotDoesNotReplaceCurrentData(t *testing.T) {
	model := Model{
		Docker:           docker.NewService(),
		snapshotRevision: 2,
		Snapshot:         types.Snapshot{Containers: []types.Container{{Name: "current"}}},
	}

	next, cmd := model.Update(docker.SnapshotMsg{
		Revision: 1,
		Periodic: true,
		Snapshot: types.Snapshot{Containers: []types.Container{{Name: "stale"}}},
	})
	got := next.(Model)
	if len(got.Snapshot.Containers) != 1 || got.Snapshot.Containers[0].Name != "current" {
		t.Fatalf("stale snapshot replaced current containers: %#v", got.Snapshot.Containers)
	}
	if cmd == nil {
		t.Fatal("discarded periodic snapshot did not continue the refresh chain")
	}
}

func TestStaleContainerInspectDoesNotReopenDetails(t *testing.T) {
	model := Model{
		Docker:   docker.NewService(),
		Snapshot: types.Snapshot{Containers: []types.Container{{Name: "new-selection"}}},
	}
	model.Pages.Containers.Busy = true

	cmd := model.applyContainerAction(dockercontainer.ContainerActionMsg{
		Action:    dockercontainer.InspectContainerAction,
		Container: "previous-selection",
		Details:   &types.ContainerDetails{Name: "previous-selection"},
	})
	if cmd != nil || model.Pages.Containers.Busy || model.Pages.Containers.DetailsOpen {
		t.Fatalf("stale inspect result: cmd=%v busy=%v details-open=%v", cmd != nil, model.Pages.Containers.Busy, model.Pages.Containers.DetailsOpen)
	}
}
