package compose

import (
	"encoding/json"
	"fmt"

	"github.com/rudraditya21/dockui/internal/docker/shared"
	"github.com/rudraditya21/dockui/internal/types"
)

func (s *Service) List() ([]types.Project, string) {
	stdout, stderr, err := shared.RunDocker("compose", "ls", "--format", "json")
	if err != nil {
		return nil, shared.FormatCommandError("docker compose ls", stderr, err)
	}

	projects, parseErr := composeProjectsFromOutput(stdout)
	if parseErr != "" {
		return nil, fmt.Sprintf("parse docker compose ls output: %s", parseErr)
	}

	return projects, ""
}

func composeProjectsFromOutput(stdout string) ([]types.Project, string) {
	var projects []types.Project
	if parseErr := json.Unmarshal([]byte(stdout), &projects); parseErr == nil {
		return projects, ""
	}

	return shared.DecodeJSONLinesFromOutput[types.Project](stdout)
}
