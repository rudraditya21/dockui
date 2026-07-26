package volume

import "github.com/rudraditya21/dockui/internal/docker"

type State struct {
	Selected          int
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
	Details           docker.VolumeDetails
	Search            SearchState
	ScopeFilter       string
	SortMode          string
}

type SearchState struct {
	Active bool
	Query  string
}
