package pages

type State struct {
	System     SystemState
	Containers ContainerState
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
}

type VolumeState struct {
	Selected      int
	Busy          bool
	PendingRemove bool
	LastAction    string
	LastError     string
}
