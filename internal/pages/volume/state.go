package volume

type State struct {
	Selected      int
	Busy          bool
	PendingRemove bool
	LastAction    string
	LastError     string
}
