package search

import (
	"strings"
)

func MatchesAlbum(album string, query string) bool {
	return strings.Contains(strings.ToLower(album), query)
}
