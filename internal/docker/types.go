package docker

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
