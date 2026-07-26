package container

import "github.com/rudraditya21/dockui/internal/docker"

type State struct {
	Selected          int
	Busy              bool
	Marked            map[string]bool
	PendingRemove     bool
	PendingBulkRemove bool
	LastAction        string
	LastError         string
	DetailsOpen       bool
	DetailsContainer  string
	DetailsScroll     int
	Details           docker.ContainerDetails
	LogsOpen          bool
	LogsContainer     string
	LogsOutput        string
	LogScroll         int
	LogTailIndex      int
	LogFollow         bool
	LogTimestamps     bool
	LogSearch         SearchState
	Search            SearchState
	StatusFilter      string
	SortMode          string
}

type SearchState struct {
	Active bool
	Query  string
}
