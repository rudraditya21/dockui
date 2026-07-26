package app

import (
	"fmt"

	"github.com/rudraditya21/dockui/internal/docker"
)

func toggleMarked(marked map[string]bool, key string) map[string]bool {
	if key == "" {
		return marked
	}
	if marked == nil {
		marked = make(map[string]bool)
	}
	if marked[key] {
		delete(marked, key)
		if len(marked) == 0 {
			return nil
		}
		return marked
	}

	marked[key] = true
	return marked
}

func pruneMarked[T any](marked map[string]bool, items []T, keyFn func(T) string) map[string]bool {
	if len(marked) == 0 {
		return nil
	}

	valid := make(map[string]struct{}, len(items))
	for _, item := range items {
		key := keyFn(item)
		if key == "" {
			continue
		}
		valid[key] = struct{}{}
	}

	for key := range marked {
		if _, ok := valid[key]; !ok {
			delete(marked, key)
		}
	}

	if len(marked) == 0 {
		return nil
	}

	return marked
}

func orderedMarkedKeys[T any](items []T, marked map[string]bool, keyFn func(T) string) []string {
	if len(marked) == 0 {
		return nil
	}

	keys := make([]string, 0, len(marked))
	for _, item := range items {
		key := keyFn(item)
		if !marked[key] {
			continue
		}

		keys = append(keys, key)
	}

	return keys
}

func markedCount(marked map[string]bool) int {
	return len(marked)
}

func (m *Model) toggleContainerMark() {
	container := m.selectedContainer()
	if container == nil {
		return
	}

	m.Pages.Containers.Marked = toggleMarked(m.Pages.Containers.Marked, container.Name)
	m.Pages.Containers.PendingRemove = false
	m.Pages.Containers.PendingBulkRemove = false
}

func (m *Model) markedContainerNames() []string {
	return orderedMarkedKeys(m.Snapshot.Containers, m.Pages.Containers.Marked, func(container docker.Container) string {
		return container.Name
	})
}

func (m *Model) selectedContainerStatusTarget() string {
	if count := len(m.markedContainerNames()); count > 0 {
		return pluralTarget(count, "container")
	}

	return selectedContainerName(*m)
}

func (m *Model) toggleImageMark() {
	image := m.selectedImage()
	if image == nil {
		return
	}

	m.Pages.Images.Marked = toggleMarked(m.Pages.Images.Marked, image.ID)
	m.Pages.Images.PendingRemove = false
	m.Pages.Images.PendingBulkRemove = false
	m.Pages.Images.PendingPrune = false
}

func (m *Model) markedImageIDs() []string {
	return orderedMarkedKeys(m.Snapshot.Images, m.Pages.Images.Marked, func(image docker.Image) string {
		return image.ID
	})
}

func (m *Model) selectedImageStatusTarget() string {
	if count := len(m.markedImageIDs()); count > 0 {
		return pluralTarget(count, "image")
	}

	return selectedImageName(*m)
}

func (m *Model) toggleVolumeMark() {
	volume := m.selectedVolume()
	if volume == nil {
		return
	}

	m.Pages.Volumes.Marked = toggleMarked(m.Pages.Volumes.Marked, volume.Name)
	m.Pages.Volumes.PendingRemove = false
	m.Pages.Volumes.PendingBulkRemove = false
}

func (m *Model) markedVolumeNames() []string {
	return orderedMarkedKeys(m.Snapshot.Volumes, m.Pages.Volumes.Marked, func(volume docker.Volume) string {
		return volume.Name
	})
}

func (m *Model) selectedVolumeStatusTarget() string {
	if count := len(m.markedVolumeNames()); count > 0 {
		return pluralTarget(count, "volume")
	}

	return selectedVolumeName(*m)
}

func pluralTarget(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}

	return fmt.Sprintf("%d %ss", count, noun)
}
