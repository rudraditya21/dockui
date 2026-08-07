package network

import (
	"github.com/rudraditya21/dockui/internal/docker/shared"
	"github.com/rudraditya21/dockui/internal/types"
)

func (s *Service) List() ([]types.Network, string) {
	type networkRow struct {
		ID     string `json:"ID"`
		Name   string `json:"Name"`
		Driver string `json:"Driver"`
		Scope  string `json:"Scope"`
	}

	rows, err := shared.DecodeJSONLines[networkRow]("network", "ls", "--format", "{{json .}}")
	if err != "" {
		return nil, err
	}

	networks := make([]types.Network, 0, len(rows))
	for _, row := range rows {
		networks = append(networks, types.Network{
			ID:     row.ID,
			Name:   row.Name,
			Driver: row.Driver,
			Scope:  row.Scope,
		})
	}

	return networks, ""
}
