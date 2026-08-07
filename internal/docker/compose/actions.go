package compose

type ComposeAction string

const (
	UpComposeAction      ComposeAction = "up"
	DownComposeAction    ComposeAction = "down"
	RestartComposeAction ComposeAction = "restart"
	LogsComposeAction    ComposeAction = "logs"
	PullComposeAction    ComposeAction = "pull"
	InspectComposeAction ComposeAction = "inspect"
)
