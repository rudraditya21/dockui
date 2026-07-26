package pages

import (
	"fmt"
	"strings"
)

func shortID(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 12 {
		return value
	}

	return value[:12]
}

func formatContainerPID(pid int) string {
	if pid <= 0 {
		return "-"
	}

	return fmt.Sprintf("%d", pid)
}

func containerWindow(total, selected, visible int) (int, int) {
	if total <= 0 {
		return 0, 0
	}
	if visible <= 0 || visible >= total {
		return 0, total
	}

	start := selected - visible/2
	if start < 0 {
		start = 0
	}

	end := start + visible
	if end > total {
		end = total
		start = end - visible
	}

	return start, end
}

func containerListRows(height, total int) int {
	rows := (height*3)/4 - 7
	if rows < 4 {
		rows = 4
	}
	if rows > total {
		rows = total
	}

	return rows
}

func renderContainerBottomArea(width, height int, containerError, actionError string) string {
	return renderBottomErrorArea(width, height, "Container Error", actionError, containerError)
}
