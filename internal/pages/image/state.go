package image

import "github.com/rudraditya21/dockui/internal/docker"

type State struct {
	Selected           int
	Busy               bool
	Marked             map[string]bool
	PendingRemove      bool
	PendingBulkRemove  bool
	PendingPrune       bool
	PendingPruneUnused bool
	LastAction         string
	LastError          string
	InspectOpen        bool
	InspectScroll      int
	InspectSection     int
	InspectCollapsed   map[string]bool
	Inspect            docker.ImageDetails
	HistoryOpen        bool
	HistoryScroll      int
	History            []docker.ImageHistoryEntry
	Prompt             PromptState
	Search             SearchState
}

type SearchState struct {
	Active bool
	Query  string
}

type PromptState struct {
	Active bool
	Action docker.ImageAction
	Value  string
}
