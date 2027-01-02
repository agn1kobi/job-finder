package webpage

import (
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strings"
)

var jobLocation = regexp.MustCompile(`"jobLocation"\s*:\s*`)

// PlaceOf is empty when the page does not say where its job is. Websites have this for search engines. A
// page with several places is a list of jobs, so then nobody knows which place is the right one.
func PlaceOf(page *Page) string {
	place := ""
	for _, match := range jobLocation.FindAllStringIndex(page.HTML, -1) {
		var location any
		if json.NewDecoder(strings.NewReader(page.HTML[match[1]:])).Decode(&location) != nil {
			continue
		}
		found := strings.Join(slices.Compact(wordsIn(location)), ", ")
		if place != "" && found != place {
			return ""
		}
		place = found
	}
	return place
}

var addressParts = []string{"address", "addressLocality", "addressRegion", "addressCountry", "name"}

func wordsIn(location any) (words []string) {
	switch value := location.(type) {
	case string:
		return wordsOf(value)
	case []any:
		for _, one := range value {
			words = append(words, wordsIn(one)...)
		}
	case map[string]any:
		for _, key := range slices.Sorted(maps.Keys(value)) {
			if slices.Contains(addressParts, key) {
				words = append(words, wordsIn(value[key])...)
			}
		}
	}
	return words
}

func wordsOf(text string) []string {
	text = strings.TrimSpace(text)
	switch text {
	case "":
		return nil
	case "NL", "NLD":
		return []string{"Netherlands"}
	}
	return []string{text}
}
