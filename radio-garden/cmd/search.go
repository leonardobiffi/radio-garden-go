package cmd

import (
	"context"

	"github.com/spf13/cobra"

	radiogarden "github.com/leonardobiffi/radio-garden-go"
)

// searchOpts contains the settings available for the search command.
var searchOpts struct {
	Query      string
	S          string
	Hl         string
	TypeFilter string
	MinScore   float32
}

// searchCmd represents the search command.
var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search for countries, places, and radio stations",
	RunE: func(cmd *cobra.Command, args []string) error {
		params := &radiogarden.GetSearchParams{
			Q:  searchOpts.Query,
			S:  &searchOpts.S,
			Hl: &searchOpts.Hl,
		}
		res, err := client.GetSearchWithResponse(context.Background(), params)
		if err != radiogarden.CheckResponse(res, err) {
			return err
		}

		// Use search helpers to parse and filter results
		hits, err := radiogarden.ParseSearchResults(res.Body)
		if err != nil {
			return err
		}

		// Apply filters
		switch searchOpts.TypeFilter {
		case "channel", "channels", "station", "stations":
			hits = radiogarden.FilterChannels(hits)
		case "place", "places":
			hits = radiogarden.FilterPlaces(hits)
		case "country", "countries":
			var filtered []radiogarden.SearchHit
			for _, h := range hits {
				if h.Type == "country" {
					filtered = append(filtered, h)
				}
			}
			hits = filtered
		}

		if searchOpts.MinScore > 0 {
			hits = radiogarden.FilterByScore(hits, searchOpts.MinScore)
		}

		print(hits)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)

	searchCmd.PersistentFlags().StringVarP(
		&searchOpts.Query,
		"query",
		"q",
		"",
		"the search query",
	)
	searchCmd.MarkPersistentFlagRequired("query")

	searchCmd.PersistentFlags().StringVar(
		&searchOpts.S,
		"size",
		"1",
		"result size/type (e.g., 1 for stations)",
	)
	searchCmd.PersistentFlags().StringVar(
		&searchOpts.Hl,
		"lang",
		"en",
		"language code",
	)
	searchCmd.PersistentFlags().StringVar(
		&searchOpts.TypeFilter,
		"type",
		"",
		"filter by type: channel, place, country",
	)
	searchCmd.PersistentFlags().Float32Var(
		&searchOpts.MinScore,
		"min-score",
		0,
		"minimum score threshold (0.0-1.0)",
	)
}
