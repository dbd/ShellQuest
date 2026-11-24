package hooks

// Of returns the providers that implement hook H, in provider order.
func Of[H Feature](providers []Feature) []H {
	var result []H
	for _, provider := range providers {
		if hook, ok := provider.(H); ok {
			result = append(result, hook)
		}
	}
	return result
}
