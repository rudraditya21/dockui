package app

import (
	appcompose "github.com/rudraditya21/dockui/internal/app/compose"
	appcontainer "github.com/rudraditya21/dockui/internal/app/container"
	appimage "github.com/rudraditya21/dockui/internal/app/image"
	appnetwork "github.com/rudraditya21/dockui/internal/app/network"
	appsystem "github.com/rudraditya21/dockui/internal/app/system"
	appvolume "github.com/rudraditya21/dockui/internal/app/volume"
	"github.com/rudraditya21/dockui/internal/pages"
	"github.com/rudraditya21/dockui/internal/utils"
)

func footerHelp(m Model) string {
	switch m.Navigation.CurrentPage() {
	case pages.ContainersPage:
		return withFooterStatus(containerFooterHelp(m), containerFooterStatus(m))
	case pages.ImagesPage:
		return withFooterStatus(imageFooterHelp(m), imageFooterStatus(m))
	case pages.VolumesPage:
		return withFooterStatus(volumeFooterHelp(m), volumeFooterStatus(m))
	case pages.NetworksPage:
		return withFooterStatus(networkFooterHelp(m), networkFooterStatus(m))
	case pages.ComposePage:
		return withFooterStatus(composeFooterHelp(m), composeFooterStatus(m))
	case pages.SettingsPage:
		return withFooterStatus(systemFooterHelp(m), systemFooterStatus(m))
	default:
		return "↑/↓ Pages | q Quit"
	}
}

func containerFooterHelp(m Model) string {
	if m.Pages.Containers.DetailsOpen {
		return "↑/↓ Pages | w/s Scroll details | i Reload details | esc Close details | q Quit"
	}
	if m.Pages.Containers.ExecOpen {
		if m.Pages.Containers.ExecPrompt.Active {
			return "Type exec command | enter Run | esc Cancel edit | ctrl+c Quit"
		}
		return "↑/↓ Pages | w/s Scroll exec output | enter Edit | e Edit | r Rerun | c Clear output | esc Close exec | q Quit"
	}
	if m.Pages.Containers.LogsOpen {
		if m.Pages.Containers.LogSearch.Active {
			return "Type to search logs | enter Apply | esc Clear | ctrl+c Quit"
		}
		return "↑/↓ Pages | w/s Scroll logs | / Search logs | f Follow | t Tail | T Timestamps | l Reload logs | esc Close logs | q Quit"
	}
	if m.Pages.Containers.Search.Active {
		return "Type to search | enter Apply | esc Clear | ctrl+c Quit"
	}
	if m.Pages.Containers.PendingRemove {
		return "↑/↓ Pages | j/k Select | y Confirm remove | esc Cancel | q Quit"
	}
	if m.Pages.Containers.PendingBulkRemove {
		return "↑/↓ Pages | y Confirm bulk remove | esc Cancel | q Quit"
	}

	return "↑/↓ Pages | j/k Select | space Mark | c Clear marks | / Search | f State filter | o Sort | s Start | x Stop | X Bulk stop | r Restart | e Exec | d Remove | D Bulk remove | l Logs | i Details | q Quit"
}

func imageFooterHelp(m Model) string {
	if m.Pages.Images.InspectOpen {
		return "↑/↓ Pages | j/k Section | enter Toggle | w/s Scroll inspect | i Reload inspect | esc Close inspect | q Quit"
	}
	if m.Pages.Images.HistoryOpen {
		return "↑/↓ Pages | w/s Scroll history | h Reload history | esc Close history | q Quit"
	}
	if m.Pages.Images.Prompt.Active {
		return "Type image tag | enter Apply | esc Cancel | ctrl+c Quit"
	}
	if m.Pages.Images.Search.Active {
		return "Type to search | enter Apply | esc Clear | ctrl+c Quit"
	}
	if m.Pages.Images.PendingRemove {
		return "↑/↓ Pages | y Confirm remove | esc Cancel | q Quit"
	}
	if m.Pages.Images.PendingBulkRemove {
		return "↑/↓ Pages | y Confirm bulk remove | esc Cancel | q Quit"
	}
	if m.Pages.Images.PendingPrune {
		return "↑/↓ Pages | y Confirm prune | esc Cancel | q Quit"
	}
	if m.Pages.Images.PendingPruneUnused {
		return "↑/↓ Pages | y Confirm prune unused | esc Cancel | q Quit"
	}

	return "↑/↓ Pages | j/k Select | space Mark | c Clear marks | / Search | i Inspect | h History | t Tag | d Remove | D Bulk remove | p Prune dangling | u Prune unused | esc Clear | q Quit"
}

func volumeFooterHelp(m Model) string {
	if m.Pages.Volumes.InspectOpen {
		return "↑/↓ Pages | j/k Section | enter Toggle | w/s Scroll details | i Reload details | esc Close details | q Quit"
	}
	if m.Pages.Volumes.Search.Active {
		return "Type to search | enter Apply | esc Clear | ctrl+c Quit"
	}
	if m.Pages.Volumes.PendingRemove {
		return "↑/↓ Pages | y Confirm delete | esc Cancel | q Quit"
	}
	if m.Pages.Volumes.PendingBulkRemove {
		return "↑/↓ Pages | y Confirm bulk delete | esc Cancel | q Quit"
	}

	return "↑/↓ Pages | j/k Select | / Search | f Scope filter | o Sort | i Inspect | space Mark | c Clear marks | d Delete | D Bulk delete | q Quit"
}

func networkFooterHelp(m Model) string {
	if m.Pages.Networks.InspectOpen {
		return "↑/↓ Pages | j/k Section | enter Toggle | w/s Scroll details | i Reload details | esc Close details | q Quit"
	}
	if m.Pages.Networks.Search.Active {
		return "Type to search | enter Apply | esc Clear | ctrl+c Quit"
	}
	if m.Pages.Networks.Prompt.Active {
		return "Type input | enter Apply | esc Cancel | ctrl+c Quit"
	}
	if m.Pages.Networks.PendingRemove {
		return "↑/↓ Pages | y Confirm remove | esc Cancel | q Quit"
	}
	if appnetwork.SelectedIsSystem(m.Snapshot, &m.Pages.Networks) {
		return "↑/↓ Pages | j/k Select | / Search | f Type filter | o Sort | n Create | i Inspect | q Quit"
	}

	return "↑/↓ Pages | j/k Select | / Search | f Type filter | o Sort | n Create | i Inspect | d Remove | c Connect | x Disconnect | q Quit"
}

func composeFooterHelp(m Model) string {
	if m.Pages.Compose.DetailsOpen {
		return "↑/↓ Pages | j/k Section | enter Toggle | w/s Scroll details | i Reload details | esc Close details | q Quit"
	}
	if m.Pages.Compose.LogsOpen {
		return "↑/↓ Pages | w/s Scroll logs | l Reload logs | esc Close logs | q Quit"
	}
	if m.Pages.Compose.Search.Active {
		return "Type to search | enter Apply | esc Clear | ctrl+c Quit"
	}
	if m.Pages.Compose.PendingDown {
		return "↑/↓ Pages | j/k Select | y Confirm down | esc Cancel | q Quit"
	}

	return "↑/↓ Pages | j/k Select | / Search | f Status filter | o Sort | i Details | u Up | d Down | r Restart | p Pull | l Logs | q Quit"
}

func systemFooterHelp(m Model) string {
	if m.Pages.System.PendingAction != "" {
		return "↑/↓ Pages | y Confirm cleanup | esc Cancel | q Quit"
	}

	return "↑/↓ Pages | j/k Select | p Run cleanup | enter Run cleanup | esc Clear status | q Quit"
}

func containerFooterStatus(m Model) string {
	return statusLine(
		m.Pages.Containers.Busy,
		"Running container action",
		appcontainer.StatusTarget(m.Snapshot, &m.Pages.Containers),
		m.Pages.Containers.LastError,
		m.Pages.Containers.LastAction,
	)
}

func imageFooterStatus(m Model) string {
	return statusLine(
		m.Pages.Images.Busy,
		"Running image action",
		appimage.StatusTarget(m.Snapshot, &m.Pages.Images),
		m.Pages.Images.LastError,
		m.Pages.Images.LastAction,
	)
}

func volumeFooterStatus(m Model) string {
	return statusLine(
		m.Pages.Volumes.Busy,
		"Running volume action",
		appvolume.StatusTarget(m.Snapshot, &m.Pages.Volumes),
		m.Pages.Volumes.LastError,
		m.Pages.Volumes.LastAction,
	)
}

func networkFooterStatus(m Model) string {
	return statusLine(
		m.Pages.Networks.Busy,
		"Running network action",
		appnetwork.SelectedName(m.Snapshot, &m.Pages.Networks),
		m.Pages.Networks.LastError,
		m.Pages.Networks.LastAction,
	)
}

func composeFooterStatus(m Model) string {
	return statusLine(
		m.Pages.Compose.Busy,
		"Running compose action",
		appcompose.SelectedName(m.Snapshot, &m.Pages.Compose),
		m.Pages.Compose.LastError,
		m.Pages.Compose.LastAction,
	)
}

func systemFooterStatus(m Model) string {
	return statusLine(
		m.Pages.System.Busy,
		"Running cleanup",
		appsystem.SelectedCleanupName(m.Snapshot, &m.Pages.System),
		m.Pages.System.LastError,
		m.Pages.System.LastAction,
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
		if lastAction != "" {
			return "Outcome: " + utils.SingleLine(lastAction) + " | Error: " + utils.SingleLine(lastErr)
		}
		return "Error: " + utils.SingleLine(lastErr)
	}
	if lastAction != "" {
		return "Status: " + lastAction
	}

	return ""
}
