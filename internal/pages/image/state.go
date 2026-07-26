package image

type State struct {
	Selected          int
	Busy              bool
	Marked            map[string]bool
	PendingRemove     bool
	PendingBulkRemove bool
	PendingPrune      bool
	LastAction        string
	LastError         string
	Search            SearchState
}

type SearchState struct {
	Active bool
	Query  string
}
