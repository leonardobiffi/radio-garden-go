package radiogarden

import (
	"encoding/json"
)

// SearchHit represents a single search result hit with parsed fields.
type SearchHit struct {
	Score float32
	Code  string
	Page  *SearchPage
	Type  string // "channel" | "place" | "country"
}

// SearchPage represents the page object within a search hit's source.
type SearchPage struct {
	Url      string
	Type     string
	Title    string
	Subtitle string
	Map      string
}

// ParseSearchResults parses raw search response body into typed SearchHit slice.
func ParseSearchResults(body []byte) ([]SearchHit, error) {
	var raw struct {
		Hits struct {
			Hits []struct {
				Score  float32 `json:"_score"`
				Source struct {
					Code string `json:"code"`
					Page *struct {
						Url      string `json:"url"`
						Type     string `json:"type"`
						Title    string `json:"title"`
						Subtitle string `json:"subtitle"`
						Map      string `json:"map,omitempty"`
					} `json:"page"`
					Type string `json:"type"`
				} `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}

	hits := make([]SearchHit, 0, len(raw.Hits.Hits))
	for _, h := range raw.Hits.Hits {
		hit := SearchHit{
			Score: h.Score,
			Code:  h.Source.Code,
			Type:  h.Source.Type,
		}
		if h.Source.Page != nil {
			hit.Page = &SearchPage{
				Url:      h.Source.Page.Url,
				Type:     h.Source.Page.Type,
				Title:    h.Source.Page.Title,
				Subtitle: h.Source.Page.Subtitle,
				Map:      h.Source.Page.Map,
			}
		}
		hits = append(hits, hit)
	}
	return hits, nil
}

// FilterChannels filters search hits to only channels (radio stations).
func FilterChannels(hits []SearchHit) []SearchHit {
	var channels []SearchHit
	for _, h := range hits {
		if h.Type == "channel" {
			channels = append(channels, h)
		}
	}
	return channels
}

// FilterPlaces filters search hits to only places and countries.
func FilterPlaces(hits []SearchHit) []SearchHit {
	var places []SearchHit
	for _, h := range hits {
		if h.Type == "place" || h.Type == "country" {
			places = append(places, h)
		}
	}
	return places
}

// FilterByScore filters search hits by minimum score (0.0-1.0).
func FilterByScore(hits []SearchHit, minScore float32) []SearchHit {
	var filtered []SearchHit
	for _, h := range hits {
		if h.Score >= minScore {
			filtered = append(filtered, h)
		}
	}
	return filtered
}