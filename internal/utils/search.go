package utils

import "strings"

// NormalizeSearchTerm trims input for list/search filters.
// Empty string means no filter (return all rows, paginated).
func NormalizeSearchTerm(raw string) string {
	return strings.TrimSpace(raw)
}