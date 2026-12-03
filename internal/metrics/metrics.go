package metrics

type Memory struct {
	Used  uint64
	Total uint64
}

type Stats struct {
	CPU          float64
	CPUAvailable bool
	Memory       Memory
}
