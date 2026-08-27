package workflow

import "strings"

func Segment(path string, index int) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if index < 0 || index >= len(parts) {
		return ""
	}
	return parts[index]
}
func IsReviewPath(path string) bool {
	return strings.HasPrefix(path, "/calibrations/") && strings.HasSuffix(path, "/review")
}
func IsDispatchPath(path string) bool {
	return strings.HasPrefix(path, "/maintenance/") && strings.HasSuffix(path, "/dispatch")
}
