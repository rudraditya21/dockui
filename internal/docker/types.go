package docker

type Info struct {
	Connected     bool
	Context       string
	ClientVersion string
	ServerVersion string
}

type Errors struct {
	General    string
	Containers string
	Images     string
	Volumes    string
	Networks   string
	Projects   string
}

type Container struct {
	ID            string
	Name          string
	Image         string
	Ports         string
	State         string
	Status        string
	PID           int
	Networks      string
	CPU           string
	Memory        string
	MemoryPercent string
	DiskIO        string
	NetworkIO     string
}

type Image struct {
	ID         string
	Repository string
	Tag        string
	Size       string
}

type Volume struct {
	Name      string
	Driver    string
	Scope     string
	CreatedAt string
	Size      string
}

type Network struct {
	ID     string
	Name   string
	Driver string
	Scope  string
}

type Project struct {
	Name        string
	Status      string
	ConfigFiles string
}

type Snapshot struct {
	Info       Info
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
)

type VolumeAction string

const (
	RemoveVolumeAction VolumeAction = "remove"
)
