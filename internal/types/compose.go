package types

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

type ComposeLogsOptions struct {
	Tail int
}
