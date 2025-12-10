package arithmetic

func Sub(a, b int) int {
	if a < b {
		return b - a
	}
	return a - b
}