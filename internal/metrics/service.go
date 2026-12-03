package metrics

import (
	"fmt"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
)

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Stats() (Stats, error) {
	cpuUsage, err := cpu.Percent(0, false)
	if err != nil {
		return Stats{}, fmt.Errorf("get cpu usage: %w", err)
	}

	vm, err := mem.VirtualMemory()
	if err != nil {
		return Stats{}, fmt.Errorf("get memory stats: %w", err)
	}
	cpuPercent, cpuAvailable := firstCPUPercent(cpuUsage)

	return Stats{
		CPU:          cpuPercent,
		CPUAvailable: cpuAvailable,
		Memory: Memory{
			Used:  vm.Used,
			Total: vm.Total,
		},
	}, nil
}

func firstCPUPercent(values []float64) (float64, bool) {
	if len(values) == 0 {
		return 0, false
	}

	return values[0], true
}
