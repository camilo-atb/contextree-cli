package utils

import "strings"

func IsInLayer(path string, layer string) bool {
	path = strings.ToLower(path)
	layer = strings.ToLower(layer)

	return strings.Contains(path, "/internal/"+layer+"/") ||
		strings.Contains(path, "\\internal\\"+layer+"\\") ||
		strings.HasPrefix(path, "internal/"+layer+"/") ||
		strings.HasPrefix(path, "internal\\"+layer+"\\")
}
