package linter

import "strings"

func ShouldIgnoreInternal(path string) bool {
	path = strings.ToLower(path)

	return strings.Contains(path, "/internal/application/analyze/") ||
		strings.Contains(path, "\\internal\\application\\analyze\\")
}
