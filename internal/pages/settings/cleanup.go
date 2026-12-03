package settings

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/docker"
	networkpage "github.com/rudraditya21/dockui/internal/pages/network"
	"github.com/rudraditya21/dockui/internal/types"
)

type CleanupItem struct {
	Action      docker.CleanupAction
	Title       string
	Description string
	Impact      string
}

func CleanupItems(snapshot types.Snapshot) []CleanupItem {
	return []CleanupItem{
		{
			Action:      docker.PruneStoppedContainersAction,
			Title:       "Stopped Containers",
			Description: "Remove all stopped containers that are no longer running.",
			Impact:      fmt.Sprintf("%d stopped detected", snapshot.System.ContainersStopped),
		},
		{
			Action:      docker.PruneUnusedVolumesAction,
			Title:       "Unused Volumes",
			Description: "Delete local volumes not attached to any container.",
			Impact:      volumeCleanupImpact(snapshot),
		},
		{
			Action:      docker.PruneUnusedNetworksAction,
			Title:       "Unused Networks",
			Description: "Delete user-defined networks not used by any container.",
			Impact:      networkCleanupImpact(snapshot),
		},
		{
			Action:      docker.PruneBuildCacheAction,
			Title:       "Dangling Build Cache",
			Description: "Drop stale build cache layers from previous image builds.",
			Impact:      buildCacheImpact(snapshot),
		},
	}
}

func CleanupTitle(action docker.CleanupAction) string {
	for _, item := range CleanupItems(types.Snapshot{}) {
		if item.Action == action {
			return item.Title
		}
	}

	return "Cleanup"
}

func findCleanupItem(snapshot types.Snapshot, action docker.CleanupAction) (CleanupItem, bool) {
	for _, item := range CleanupItems(snapshot) {
		if item.Action == action {
			return item, true
		}
	}

	return CleanupItem{}, false
}

func volumeCleanupImpact(snapshot types.Snapshot) string {
	reclaimable := diskUsageReclaimable(snapshot.System.DiskUsage, "local volumes")
	if reclaimable != "" {
		return reclaimable
	}

	return fmt.Sprintf("up to %d unused volumes", len(snapshot.Volumes))
}

func networkCleanupImpact(snapshot types.Snapshot) string {
	userNetworks := 0
	for _, network := range snapshot.Networks {
		if !networkpage.IsSystemNetwork(network) {
			userNetworks++
		}
	}

	return fmt.Sprintf("up to %d unused user networks; system networks are protected", userNetworks)
}

func buildCacheImpact(snapshot types.Snapshot) string {
	reclaimable := diskUsageReclaimable(snapshot.System.DiskUsage, "build cache")
	if reclaimable != "" {
		return reclaimable
	}

	return "reclaims dangling builder cache"
}

func diskUsageReclaimable(rows []types.DiskUsage, kind string) string {
	kind = strings.ToLower(strings.TrimSpace(kind))
	for _, row := range rows {
		if strings.Contains(strings.ToLower(row.Type), kind) {
			value := strings.TrimSpace(row.Reclaimable)
			if value == "" || value == "-" {
				return ""
			}
			return "reclaimable " + value
		}
	}

	return ""
}
