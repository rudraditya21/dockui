package pages

type State struct {
	System     SystemState
	Containers ContainerState
	Images     ImageState
	Volumes    VolumeState
}

type SystemState struct {
	DockerLoaded bool
}

type ContainerState struct {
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

type ImageState struct {
	Selected int
	Search   SearchState
}

type SearchState struct {
	Active bool
	Query  string
}

type VolumeState struct {
	Selected      int
	Busy          bool
	PendingRemove bool
	LastAction    string
	LastError     string
}
