package search

import (
	"strconv"
	"strings"
)

func MatchesCreationYear(creationyear int, query string) bool {
	year := strconv.Itoa(creationyear)

	return strings.Contains(year, query)
}
