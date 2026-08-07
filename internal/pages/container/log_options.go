package container

import (
	"github.com/rudraditya21/dockui/internal/types"
)

var logTailSizes = []int{200, 500, 1000, 2000, 5000}

func LogsOptions(state State) types.ContainerLogsOptions {
	return types.ContainerLogsOptions{
		Tail:       LogTailSize(state.LogTailIndex),
		Timestamps: state.LogTimestamps,
	}
}

func LogTailSize(index int) int {
	if index < 0 || index >= len(logTailSizes) {
		return 200
	}

	return logTailSizes[index]
}

func NextLogTailIndex(current int) int {
	if current < 0 || current >= len(logTailSizes) {
		return 0
	}

	return (current + 1) % len(logTailSizes)
}

func LogTailIndexForSize(size int) int {
	for i, tail := range logTailSizes {
		if tail == size {
			return i
		}
	}

	return 1
}
