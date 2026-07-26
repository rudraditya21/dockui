package pages

import (
	composepage "github.com/rudraditya21/dockui/internal/pages/compose"
	containerpage "github.com/rudraditya21/dockui/internal/pages/container"
	imagepage "github.com/rudraditya21/dockui/internal/pages/image"
	networkpage "github.com/rudraditya21/dockui/internal/pages/network"
	volumepage "github.com/rudraditya21/dockui/internal/pages/volume"
)

type State struct {
	System     SystemState
	Containers containerpage.State
	Images     imagepage.State
	Volumes    volumepage.State
	Networks   networkpage.State
	Compose    composepage.State
}

type SystemState struct {
	DockerLoaded bool
}

type ContainerState = containerpage.State
type ImageState = imagepage.State
type VolumeState = volumepage.State
type NetworkState = networkpage.State
type ComposeState = composepage.State
