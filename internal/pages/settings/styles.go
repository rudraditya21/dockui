package settings

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/types"
	"github.com/rudraditya21/dockui/internal/utils"
)

func renderWarnings(warnings []string, width int) string {
	var b strings.Builder

	b.WriteString("Engine Warnings\n")
	b.WriteString(strings.Repeat("-", components.MinInt(width, 18)))
	b.WriteString("\n")

	warningStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F59E0B")).
		Bold(true)

	for _, warning := range warnings {
		b.WriteString(warningStyle.Render(components.ClipLine("! "+warning, width)))
		b.WriteString("\n")
	}

	return components.TrimBlock(b.String(), components.MinInt(len(warnings)+2, 8))
}

func engineStatusLabel(connected bool) string {
	if connected {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#052E16")).
			Background(lipgloss.Color("#22C55E")).
			Bold(true).
			Render(" CONNECTED ")
	}

	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFF7ED")).
		Background(lipgloss.Color("#DC2626")).
		Bold(true).
		Render(" DISCONNECTED ")
}

func featureStatusLabel(name string, feature types.FeatureStatus) string {
	if feature.Available {
		version := components.FallbackText(feature.Version, "available")
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#052E16")).
			Background(lipgloss.Color("#86EFAC")).
			Bold(true).
			Render(" OK ") + " " + version
	}

	if strings.TrimSpace(feature.Error) != "" {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFF7ED")).
			Background(lipgloss.Color("#B91C1C")).
			Bold(true).
			Render(" MISSING ") + " " + featureUnavailableHint(name)
	}

	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("#E2E8F0")).
		Background(lipgloss.Color("#475569")).
		Bold(true).
		Render(" UNKNOWN ")
}

func featureUnavailableHint(name string) string {
	message := "Install or enable the Docker " + name + " plugin."
	if name == "Buildx" {
		message = "Install/enable Docker Buildx (optional)."
	} else if name == "Compose" {
		message = "Install/enable Docker Compose v2; other pages work."
	}
	return message
}

func boolStatusLabel(value bool, yes, no string) string {
	if value {
		return yes
	}

	return no
}

func systemCountValue(value int) string {
	if value <= 0 {
		return "-"
	}

	return fmt.Sprintf("%d", value)
}

func systemMemoryValue(value int64) string {
	if value <= 0 {
		return "-"
	}

	return utils.HumanBytes(value)
}
