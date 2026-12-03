package container

import "github.com/rudraditya21/dockui/internal/types"

type State struct {
	Selected          int
	SelectedIdentity  string
	Busy              bool
	Marked            map[string]bool
	PendingRemove     bool
	PendingBulkRemove bool
	LastAction        string
	LastError         string
	DetailsOpen       bool
	DetailsContainer  string
	DetailsScroll     int
	Details           types.ContainerDetails
	ExecPrompt        PromptState
	ExecOpen          bool
	ExecContainer     string
	ExecCommand       string
	ExecOutput        string
	ExecScroll        int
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

type PromptState struct {
	Active bool
	Value  string
}
