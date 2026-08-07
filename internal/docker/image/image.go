package image

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	dockershared "github.com/rudraditya21/dockui/internal/docker/shared"
	"github.com/rudraditya21/dockui/internal/types"
	"github.com/rudraditya21/dockui/internal/utils"
)

func (s *Service) RunImageInspect(image string) (types.ImageDetails, string) {
	stdout, stderr, err := dockershared.RunDocker("image", "inspect", image)
	if err != nil {
		return types.ImageDetails{}, dockershared.FormatCommandError("docker image inspect", stderr, err)
	}

	var inspections []struct {
		ID           string   `json:"Id"`
		RepoTags     []string `json:"RepoTags"`
		RepoDigests  []string `json:"RepoDigests"`
		Created      string   `json:"Created"`
		Architecture string   `json:"Architecture"`
		Os           string   `json:"Os"`
		Size         int64    `json:"Size"`
		VirtualSize  int64    `json:"VirtualSize"`
		Config       struct {
			User         string            `json:"User"`
			WorkingDir   string            `json:"WorkingDir"`
			Entrypoint   []string          `json:"Entrypoint"`
			Cmd          []string          `json:"Cmd"`
			Env          []string          `json:"Env"`
			ExposedPorts map[string]any    `json:"ExposedPorts"`
			Labels       map[string]string `json:"Labels"`
		} `json:"Config"`
		Metadata *struct {
			LastTagTime string `json:"LastTagTime"`
		} `json:"Metadata"`
	}

	if parseErr := json.Unmarshal([]byte(stdout), &inspections); parseErr != nil {
		return types.ImageDetails{}, fmt.Sprintf("parse docker image inspect output: %v", parseErr)
	}
	if len(inspections) == 0 {
		return types.ImageDetails{}, "image inspect returned no data"
	}

	inspection := inspections[0]
	exposedPorts := make([]string, 0, len(inspection.Config.ExposedPorts))
	for port := range inspection.Config.ExposedPorts {
		exposedPorts = append(exposedPorts, port)
	}
	sort.Strings(exposedPorts)

	env := append([]string(nil), inspection.Config.Env...)
	sort.Strings(env)

	details := types.ImageDetails{
		ID:           dockershared.ShortContainerID(inspection.ID),
		RepoTags:     sortedCopy(inspection.RepoTags),
		RepoDigests:  sortedCopy(inspection.RepoDigests),
		CreatedAt:    dockershared.FormatCreatedAt(inspection.Created),
		Size:         utils.HumanBytes(inspection.Size),
		VirtualSize:  utils.HumanBytes(inspection.VirtualSize),
		Architecture: dockershared.FallbackSystemField(inspection.Architecture),
		OS:           dockershared.FallbackSystemField(inspection.Os),
		User:         dockershared.FallbackSystemField(inspection.Config.User),
		WorkingDir:   dockershared.FallbackSystemField(inspection.Config.WorkingDir),
		Entrypoint:   dockershared.JoinCommand(inspection.Config.Entrypoint),
		Command:      dockershared.JoinCommand(inspection.Config.Cmd),
		Env:          env,
		ExposedPorts: exposedPorts,
		Labels:       dockershared.SortedLabelPairs(inspection.Config.Labels),
	}

	if inspection.VirtualSize > inspection.Size {
		details.SharedSize = utils.HumanBytes(inspection.VirtualSize - inspection.Size)
	}
	if inspection.Size > 0 {
		details.UniqueSize = utils.HumanBytes(inspection.Size)
	}
	if details.SharedSize == "" {
		details.SharedSize = "-"
	}
	if details.UniqueSize == "" {
		details.UniqueSize = "-"
	}

	return details, ""
}

func (s *Service) RunImageHistory(image string) ([]types.ImageHistoryEntry, string) {
	type historyRow struct {
		ID           string `json:"ID"`
		CreatedSince string `json:"CreatedSince"`
		CreatedBy    string `json:"CreatedBy"`
		Size         string `json:"Size"`
		Comment      string `json:"Comment"`
	}

	rows, err := dockershared.DecodeJSONLines[historyRow]("history", "--no-trunc", "--format", "{{json .}}", image)
	if err != "" {
		return nil, err
	}

	history := make([]types.ImageHistoryEntry, 0, len(rows))
	for _, row := range rows {
		history = append(history, types.ImageHistoryEntry{
			ID:           dockershared.FallbackSystemField(strings.TrimSpace(row.ID)),
			CreatedSince: dockershared.FallbackSystemField(row.CreatedSince),
			CreatedBy:    dockershared.FallbackSystemField(row.CreatedBy),
			Size:         dockershared.FallbackSystemField(row.Size),
			Comment:      dockershared.FallbackSystemField(row.Comment),
		})
	}

	return history, ""
}
