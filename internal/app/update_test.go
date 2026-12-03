package app

import (
	"reflect"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rudraditya21/dockui/internal/docker"
	dockercontainer "github.com/rudraditya21/dockui/internal/docker/container"
	"github.com/rudraditya21/dockui/internal/navigation"
	"github.com/rudraditya21/dockui/internal/types"
)

func TestCtrlCQuitsWhileSearchIsActive(t *testing.T) {
	model := Model{Docker: docker.NewService()}
	model.Navigation = navigation.New()
	model.Pages.Containers.Search.Active = true

	_, cmd := model.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("Ctrl+C was consumed by the active search input")
	}
}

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

func TestRetainLastGoodDataKeepsOnlyFailedPages(t *testing.T) {
	previous := types.Snapshot{
		System:     types.System{Name: "last-good-system"},
		Containers: []types.Container{{Name: "last-good-container"}},
		Images:     []types.Image{{ID: "last-good-image"}},
		Volumes:    []types.Volume{{Name: "last-good-volume"}},
		Networks:   []types.Network{{Name: "last-good-network"}},
		Projects:   []types.Project{{Name: "last-good-project"}},
	}
	current := types.Snapshot{
		Info:       types.Info{Connected: true},
		System:     types.System{Name: "partial-system"},
		Containers: []types.Container{{Name: "partial-container"}},
		Images:     []types.Image{{ID: "new-image"}},
		Volumes:    []types.Volume{{Name: "partial-volume"}},
		Networks:   []types.Network{{Name: "partial-network"}},
		Projects:   []types.Project{{Name: "partial-project"}},
		Errors: types.Errors{
			System:     "system update failed",
			Containers: "container update failed",
			Volumes:    "volume update failed",
			Networks:   "network update failed",
			Projects:   "compose update failed",
		},
	}

	got := retainLastGoodData(previous, current)
	if got.System.Name != "last-good-system" || !reflect.DeepEqual(got.Containers, previous.Containers) || !reflect.DeepEqual(got.Volumes, previous.Volumes) || !reflect.DeepEqual(got.Networks, previous.Networks) || !reflect.DeepEqual(got.Projects, previous.Projects) {
		t.Fatalf("failed page data was not retained: %#v", got)
	}
	if len(got.Images) != 1 || got.Images[0].ID != "new-image" {
		t.Fatalf("successful page data was not updated: %#v", got.Images)
	}
	if !got.Info.Connected || got.Errors.Containers == "" || got.Errors.Volumes == "" {
		t.Fatalf("current connection or errors were lost: %#v", got)
	}
}

func TestRetainLastGoodDataAllowsSuccessfulEmptyResults(t *testing.T) {
	previous := types.Snapshot{Images: []types.Image{{ID: "old-image"}}}
	current := types.Snapshot{Images: []types.Image{}}

	got := retainLastGoodData(previous, current)
	if got.Images == nil || len(got.Images) != 0 {
		t.Fatalf("successful empty image list = %#v, want empty slice", got.Images)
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
