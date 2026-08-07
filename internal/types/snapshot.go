package types

type Snapshot struct {
	Info       Info
	System     System
	Errors     Errors
	Containers []Container
	Images     []Image
	Volumes    []Volume
	Networks   []Network
	Projects   []Project
}
