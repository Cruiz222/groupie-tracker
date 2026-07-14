package search

import (
	"strings"
)

func MatchesLocation(locations []string, query string) bool {
	for _, location := range locations {
		if strings.Contains(strings.ToLower(location), query) {
			return true
		}
	}
	return false
}
