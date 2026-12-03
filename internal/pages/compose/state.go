package compose

import "github.com/rudraditya21/dockui/internal/types"

type State struct {
	Selected         int
	SelectedIdentity string
	Busy             bool
	PendingDown      bool
	LastAction       string
	LastError        string
	DetailsOpen      bool
	DetailsProject   string
	DetailsScroll    int
	DetailsSection   int
	DetailsCollapsed map[string]bool
	Details          types.ComposeDetails
	LogsOpen         bool
	LogsProject      string
	LogsOutput       string
	LogScroll        int
	LogTailLines     int
	Search           SearchState
	StatusFilter     string
	SortMode         string
}

type SearchState struct {
	Active bool
	Query  string
}
