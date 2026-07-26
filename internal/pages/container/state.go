package container

type State struct {
	Selected      int
	Busy          bool
	PendingRemove bool
	LastAction    string
	LastError     string
	LogsOpen      bool
	LogsContainer string
	LogsOutput    string
	LogScroll     int
	Search        SearchState
	StatusFilter  string
	SortMode      string
}

type SearchState struct {
	Active bool
	Query  string
}
