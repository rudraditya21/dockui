package volume

import (
	"github.com/rudraditya21/dockui/internal/types"
)

type State struct {
	Selected          int
	SelectedIdentity  string
	Busy              bool
	Marked            map[string]bool
	PendingRemove     bool
	PendingBulkRemove bool
	LastAction        string
	LastError         string
	InspectOpen       bool
	InspectVolume     string
	InspectScroll     int
	InspectSection    int
	InspectCollapsed  map[string]bool
	Details           types.VolumeDetails
	Search            SearchState
	ScopeFilter       string
	SortMode          string
}

type SearchState struct {
	Active bool
	Query  string
}
