package app

import (
	"fmt"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/rudraditya21/dockui/internal/types"
	"github.com/rudraditya21/dockui/internal/utils"
)

func (m *Model) updateRefreshState(snapshot types.Snapshot, refreshedAt time.Time) {
	m.Refresh.LastAttempt = refreshedAt

	if snapshot.Info.Connected {
		m.Refresh.LastSuccess = refreshedAt
		m.Refresh.LastError = ""
		return
	}

	if snapshot.Errors.General != "" {
		m.Refresh.LastError = snapshot.Errors.General
		return
	}

	m.Refresh.LastError = "docker daemon unavailable"
}

func headerRefreshStatus(m Model) string {
	if m.Refresh.LastAttempt.IsZero() {
		return mutedHeaderStatus("Sync connecting")
	}

	if m.Refresh.LastError != "" {
		label := fmt.Sprintf(
			"Sync failed %s (%s)",
			m.Refresh.LastAttempt.Format("15:04:05"),
			shortRefreshError(m.Refresh.LastError),
		)
		if !m.Refresh.LastSuccess.IsZero() {
			label += fmt.Sprintf(" last good %s", m.Refresh.LastSuccess.Format("15:04:05"))
		}

		return errorHeaderStatus(label)
	}

	return okHeaderStatus("Synced " + m.Refresh.LastSuccess.Format("15:04:05"))
}

func shortRefreshError(message string) string {
	message = utils.SingleLine(message)
	if len(message) <= 32 {
		return message
	}

	return message[:29] + "..."
}

func okHeaderStatus(label string) string {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("#BBF7D0")).
		Bold(true).
		Render(label)
}

func mutedHeaderStatus(label string) string {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("#DBEAFE")).
		Render(label)
}

func errorHeaderStatus(label string) string {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FCA5A5")).
		Bold(true).
		Render(label)
}
