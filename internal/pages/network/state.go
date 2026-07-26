package network

import "github.com/rudraditya21/dockui/internal/docker"

type State struct {
	Selected       int
	Busy           bool
	PendingRemove  bool
	LastAction     string
	LastError      string
	InspectOpen    bool
	InspectNetwork string
	InspectScroll  int
	Details        docker.NetworkDetails
	Prompt         PromptState
}

type PromptState struct {
	Active bool
	Action docker.NetworkAction
	Value  string
}
