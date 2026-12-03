package image

import (
	"github.com/rudraditya21/dockui/internal/docker/image"
	"github.com/rudraditya21/dockui/internal/types"
)

type State struct {
	Selected           int
	SelectedIdentity   string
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
	Inspect            types.ImageDetails
	HistoryOpen        bool
	HistoryScroll      int
	History            []types.ImageHistoryEntry
	Prompt             PromptState
	Search             SearchState
}

type SearchState struct {
	Active bool
	Query  string
}

type PromptState struct {
	Active bool
	Action image.ImageAction
	Value  string
}
