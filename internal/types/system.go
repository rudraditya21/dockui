package types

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
