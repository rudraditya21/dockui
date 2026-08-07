package docker

type ContainerAction string

const (
	StartContainerAction   ContainerAction = "start"
	StopContainerAction    ContainerAction = "stop"
	RestartContainerAction ContainerAction = "restart"
	RemoveContainerAction  ContainerAction = "remove"
	LogsContainerAction    ContainerAction = "logs"
	InspectContainerAction ContainerAction = "inspect"
	ExecContainerAction    ContainerAction = "exec"
)

type ContainerLogsOptions struct {
	Tail       int
	Timestamps bool
}

type ImageAction string

const (
	RemoveImageAction      ImageAction = "remove"
	PruneImageAction       ImageAction = "prune"
	PruneUnusedImageAction ImageAction = "prune-unused"
	InspectImageAction     ImageAction = "inspect"
	HistoryImageAction     ImageAction = "history"
	TagImageAction         ImageAction = "tag"
)

type VolumeAction string

const (
	InspectVolumeAction VolumeAction = "inspect"
	RemoveVolumeAction  VolumeAction = "remove"
)

type CleanupAction string

const (
	PruneStoppedContainersAction CleanupAction = "prune-stopped-containers"
	PruneUnusedVolumesAction     CleanupAction = "prune-unused-volumes"
	PruneUnusedNetworksAction    CleanupAction = "prune-unused-networks"
	PruneBuildCacheAction        CleanupAction = "prune-build-cache"
)

type NetworkAction string

const (
	CreateNetworkAction     NetworkAction = "create"
	InspectNetworkAction    NetworkAction = "inspect"
	RemoveNetworkAction     NetworkAction = "remove"
	ConnectNetworkAction    NetworkAction = "connect"
	DisconnectNetworkAction NetworkAction = "disconnect"
)

type ComposeAction string

const (
	UpComposeAction      ComposeAction = "up"
	DownComposeAction    ComposeAction = "down"
	RestartComposeAction ComposeAction = "restart"
	LogsComposeAction    ComposeAction = "logs"
	PullComposeAction    ComposeAction = "pull"
	InspectComposeAction ComposeAction = "inspect"
)

type ComposeLogsOptions struct {
	Tail int
}
