package image

type State struct {
	Selected int
	Search   SearchState
}

type SearchState struct {
	Active bool
	Query  string
}
