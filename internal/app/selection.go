package app

func clampSelection(selected, count int) int {
	if count <= 0 {
		return 0
	}
	if selected < 0 {
		return 0
	}
	if selected >= count {
		return count - 1
	}

	return selected
}

func moveSelection(selected, count, delta int) int {
	if count <= 0 {
		return 0
	}

	return clampSelection(selected+delta, count)
}
