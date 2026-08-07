package types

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
