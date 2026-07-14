package search

import (
	"strings"
)

func MatchesMember(members []string, query string) bool {
	for _, member := range members {
		if strings.Contains(strings.ToLower(member), query) {
			return true
		}
	}
	return false
}
