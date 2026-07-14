package search

import (
	"strings"
)

func MatchesName(name string, query string) bool {
	return strings.Contains(strings.ToLower(name), query)

}
