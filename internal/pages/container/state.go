package container

type State struct {
	Selected          int
	Busy              bool
	Marked            map[string]bool
	PendingRemove     bool
	PendingBulkRemove bool
	LastAction        string
	LastError         string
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
