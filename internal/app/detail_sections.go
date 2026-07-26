package app

func toggleCollapsedSection(collapsed map[string]bool, key string) map[string]bool {
	if key == "" {
		return collapsed
	}
	if collapsed == nil {
		collapsed = make(map[string]bool)
	}

	if collapsed[key] {
		delete(collapsed, key)
		if len(collapsed) == 0 {
			return nil
		}
		return collapsed
	}

	collapsed[key] = true
	return collapsed
}
