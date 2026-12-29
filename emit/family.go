package emit

// InPlaceOf is a set's text with the sets in the place of their names, as an instance's is (Instantiate).
func InPlaceOf(ty string, sets map[string]string) string {
	return mapTypeNames(ty, func(n string) string {
		if s, ok := sets[n]; ok {
			return s
		}
		return n
	})
}
