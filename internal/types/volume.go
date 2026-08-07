package types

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

type VolumeInspect struct {
	CreatedAt   string
	Size        string
	Mountpoint  string
	Labels      string
	UsageSource string
}
