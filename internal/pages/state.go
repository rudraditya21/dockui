package pages

type State struct {
	Containers ContainerState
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
}
