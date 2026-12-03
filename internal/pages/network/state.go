package network

import (
	"github.com/rudraditya21/dockui/internal/docker/network"
	"github.com/rudraditya21/dockui/internal/types"
)

type State struct {
	Selected         int
	SelectedIdentity string
	Busy             bool
	PendingRemove    bool
	LastAction       string
	LastError        string
	InspectOpen      bool
	InspectNetwork   string
	InspectScroll    int
	InspectSection   int
	InspectCollapsed map[string]bool
	Details          types.NetworkDetails
	Search           SearchState
	TypeFilter       string
	SortMode         string
	Prompt           PromptState
}

type SearchState struct {
	Active bool
	Query  string
}

type PromptState struct {
	Active bool
	Action network.NetworkAction
	Value  string
}
