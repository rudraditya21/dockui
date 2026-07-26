package compose

type State struct {
	Selected     int
	Busy         bool
	PendingDown  bool
	LastAction   string
	LastError    string
	LogsOpen     bool
	LogsProject  string
	LogsOutput   string
	LogScroll    int
	LogTailLines int
}
