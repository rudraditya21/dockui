package docker

type Info struct {
	Connected     bool
	Context       string
	ClientVersion string
	ServerVersion string
}

type Errors struct {
	General    string
	System     string
	Containers string
	Images     string
	Volumes    string
	Networks   string
	Projects   string
}

type FeatureStatus struct {
	Available bool
	Version   string
	Error     string
}

type DiskUsage struct {
	Type        string
	TotalCount  string
	Active      string
	Size        string
	Reclaimable string
}

type System struct {
	Name              string
	Driver            string
	DockerRootDir     string
	OperatingSystem   string
	OSVersion         string
	OSType            string
	Architecture      string
	KernelVersion     string
	LoggingDriver     string
	CgroupDriver      string
	DefaultRuntime    string
	Containers        int
	ContainersRunning int
	ContainersPaused  int
	ContainersStopped int
	Images            int
	CPUs              int
	MemoryTotal       int64
	Experimental      bool
	Warnings          []string
	Buildx            FeatureStatus
	Compose           FeatureStatus
	DiskUsage         []DiskUsage
}

type Container struct {
	ID            string
	Name          string
	Image         string
	Ports         string
	State         string
	Status        string
	CreatedUnix   int64
	PID           int
	Networks      string
	CPU           string
	Memory        string
	MemoryPercent string
	DiskIO        string
	NetworkIO     string
}

type ContainerLiveStats struct {
	ID            string
	CPU           string
	Memory        string
	MemoryPercent string
	DiskIO        string
	NetworkIO     string
}

type ContainerDetails struct {
	ID            string
	Name          string
	Image         string
	State         string
	Status        string
	Command       string
	Entrypoint    string
	WorkingDir    string
	User          string
	CreatedAt     string
	RestartPolicy string
	HealthStatus  string
	Healthcheck   string
	Env           []string
	Labels        []string
	Mounts        []string
	BindMounts    []string
	IPs           []string
	Networks      []string
}

type Image struct {
	ID         string
	Repository string
	Tag        string
	Size       string
}

type ImageDetails struct {
	ID           string
	RepoTags     []string
	RepoDigests  []string
	CreatedAt    string
	Size         string
	SharedSize   string
	UniqueSize   string
	VirtualSize  string
	Architecture string
	OS           string
	User         string
	WorkingDir   string
	Entrypoint   string
	Command      string
	Env          []string
	ExposedPorts []string
	Labels       []string
}

type ImageHistoryEntry struct {
	ID           string
	CreatedSince string
	CreatedBy    string
	Size         string
	Comment      string
}

type Volume struct {
	Name               string
	Driver             string
	Scope              string
	CreatedAt          string
	Size               string
	Mountpoint         string
	AttachedContainers string
	Labels             string
	UsageSource        string
}

type VolumeDetails struct {
	Name               string
	Driver             string
	Scope              string
	CreatedAt          string
	Mountpoint         string
	Size               string
	UsageSource        string
	AttachedContainers []string
	Labels             []string
	Options            []string
}

type Network struct {
	ID     string
	Name   string
	Driver string
	Scope  string
}

type NetworkDetails struct {
	ID         string
	Name       string
	Driver     string
	Scope      string
	CreatedAt  string
	Internal   bool
	Attachable bool
	Ingress    bool
	EnableIPv6 bool
	Labels     []string
	Options    []string
	Subnets    []string
	Gateways   []string
	Containers []string
	Peers      []string
}

type Project struct {
	Name        string
	Status      string
	ConfigFiles string
}

type ComposeService struct {
	Name      string
	Container string
	State     string
	Health    string
	ExitCode  int
	Ports     string
}

type ComposeDetails struct {
	Name         string
	Status       string
	ConfigFiles  []string
	RunningCount int
	StoppedCount int
	Services     []ComposeService
}

type Snapshot struct {
	Info       Info
	System     System
	Errors     Errors
	Containers []Container
	Images     []Image
	Volumes    []Volume
	Networks   []Network
	Projects   []Project
}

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
