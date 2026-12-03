package pages

import (
	"strings"
	"testing"

	settingspage "github.com/rudraditya21/dockui/internal/pages/settings"
	"github.com/rudraditya21/dockui/internal/types"
)

func TestDockerUnavailableMessage(t *testing.T) {
	tests := []struct {
		name string
		err  string
		want string
	}{
		{
			name: "missing CLI",
			err:  "docker version: Docker CLI not found in PATH",
			want: "Install Docker Desktop or the Docker CLI",
		},
		{
			name: "unreachable daemon",
			err:  "docker version: Cannot connect to the Docker daemon",
			want: "Start Docker Desktop or the Docker daemon",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			message := dockerUnavailableMessage(types.Snapshot{Errors: types.Errors{General: test.err}})
			if !strings.Contains(message, test.want) {
				t.Errorf("message %q does not contain %q", message, test.want)
			}
			if !strings.Contains(message, test.err) {
				t.Errorf("message %q does not preserve the error", message)
			}
		})
	}
}

func TestComposeUnavailableLeavesContainerPageAvailable(t *testing.T) {
	snapshot := types.Snapshot{
		Info:       types.Info{Connected: true},
		Containers: []types.Container{{Name: "example"}},
		Errors:     types.Errors{Projects: "docker compose ls: command unavailable"},
		System: types.System{
			Compose: types.FeatureStatus{Error: "docker compose version: plugin missing"},
		},
	}
	state := State{System: settingspage.State{DockerLoaded: true}}

	compose := Render(ComposePage, 100, 30, snapshot, state)
	if !strings.Contains(compose, "Install or enable the Docker Compose v2 plugin") {
		t.Fatalf("Compose page lacks plugin guidance: %q", compose)
	}
	if !strings.Contains(compose, "other Docker pages remain available") {
		t.Fatalf("Compose page does not explain independent page availability: %q", compose)
	}

	containers := Render(ContainersPage, 100, 30, snapshot, state)
	if strings.Contains(containers, "Docker Unavailable") || !strings.Contains(containers, "example") {
		t.Fatalf("container page was blocked by Compose availability: %q", containers)
	}
}
