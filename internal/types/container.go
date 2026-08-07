package types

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

type ContainerLogsOptions struct {
	Tail       int
	Timestamps bool
}

type ContainerInspect struct {
	CreatedUnix int64
	PID         int
	Networks    string
}

type ContainerStat struct {
	CPU           string
	Memory        string
	MemoryPercent string
	DiskIO        string
	NetworkIO     string
}
