package app

import "github.com/rudraditya21/dockui/internal/pages"

func footerHelp(m Model) string {
	switch m.Navigation.CurrentPage() {
	case pages.ContainersPage:
		return withFooterStatus(containerFooterHelp(m), containerFooterStatus(m))
	case pages.ImagesPage:
		return imageFooterHelp(m)
	case pages.VolumesPage:
		return withFooterStatus(volumeFooterHelp(m), volumeFooterStatus(m))
	default:
		return "↑/↓ Pages | q Quit"
	}
}

func containerFooterHelp(m Model) string {
	if m.Pages.Containers.LogsOpen {
		return "↑/↓ Pages | w/s Scroll logs | l Reload logs | esc Close logs | q Quit"
	}
	if m.Pages.Containers.Search.Active {
		return "Type to search | enter Apply | esc Clear | ctrl+c Quit"
	}
	if m.Pages.Containers.PendingRemove {
		return "↑/↓ Pages | j/k Select | y Confirm remove | esc Cancel | q Quit"
	}

	return "↑/↓ Pages | j/k Select | / Search | f State filter | o Sort | s Start | x Stop | r Restart | d Remove | l Logs | q Quit"
}

func imageFooterHelp(m Model) string {
	if m.Pages.Images.Search.Active {
		return "Type to search | enter Apply | esc Clear | ctrl+c Quit"
	}

	return "↑/↓ Pages | j/k Select | / Search | esc Clear | q Quit"
}

func volumeFooterHelp(m Model) string {
	if m.Pages.Volumes.PendingRemove {
		return "↑/↓ Pages | j/k Select | y Confirm delete | esc Cancel | q Quit"
	}

	return "↑/↓ Pages | j/k Select | d Delete | q Quit"
}

func containerFooterStatus(m Model) string {
	return statusLine(
		m.Pages.Containers.Busy,
		"Running container action",
		selectedContainerName(m),
		m.Pages.Containers.LastError,
		m.Pages.Containers.LastAction,
	)
}

func volumeFooterStatus(m Model) string {
	return statusLine(
		m.Pages.Volumes.Busy,
		"Deleting volume",
		selectedVolumeName(m),
		m.Pages.Volumes.LastError,
		m.Pages.Volumes.LastAction,
	)
}

func withFooterStatus(help, status string) string {
	if status == "" {
		return help
	}

	return help + " | " + status
}

func statusLine(busy bool, busyLabel, selectedName, lastErr, lastAction string) string {
	if busy {
		if selectedName != "" {
			return busyLabel + " " + selectedName
		}
		return busyLabel
	}
	if lastErr != "" {
		return "Error: " + singleLine(lastErr)
	}
	if lastAction != "" {
		return "Status: " + lastAction
	}

	return ""
}
