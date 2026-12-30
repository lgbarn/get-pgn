// Package lichess provides a client for the Lichess API.
package lichess

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lgbarn/get-pgn/pkg/validation"
)

// ValidPerfTypes contains all valid game types for Lichess.
var ValidPerfTypes = map[string]bool{
	"ultraBullet":    true,
	"bullet":         true,
	"blitz":          true,
	"rapid":          true,
	"classical":      true,
	"correspondence": true,
	"chess960":       true,
	"crazyhouse":     true,
	"antichess":      true,
	"atomic":         true,
	"horde":          true,
	"kingOfTheHill":  true,
	"racingKings":    true,
	"threeCheck":     true,
}

// standardPerfTypes contains the game types that are not variants.
var standardPerfTypes = []string{"ultraBullet", "bullet", "blitz", "rapid", "classical", "correspondence"}

// ExportOptions contains all filtering and formatting options for game export.
type ExportOptions struct {
	Max      int    // Maximum number of games
	Since    int64  // Games played since (Unix milliseconds)
	Until    int64  // Games played until (Unix milliseconds)
	Vs       string // Only games against this opponent
	Rated    string // "true" for rated only, "false" for casual only
	PerfType string // Game type filter (bullet, blitz, etc.)
	Color    string // "white" or "black"
	Analysed bool   // Only games with computer analysis
	Clocks   bool   // Include clock times in PGN
	Evals    bool   // Include engine evaluations in PGN
	Opening  bool   // Include opening names in PGN
	Ongoing  bool   // Include ongoing games
	Sort     string // Sort order: "dateAsc" or "dateDesc"
	Standard bool   // Leave out variant games, unless PerfType is a variant
}

// standardOnly reports whether to leave out variant games. A variant in
// PerfType is an explicit request, so it has priority over Standard.
func (o *ExportOptions) standardOnly() bool {
	return o.Standard && (o.PerfType == "" || slices.Contains(standardPerfTypes, o.PerfType))
}

// Validate checks all options are valid.
func (o *ExportOptions) Validate() error {
	if o.Max < 0 {
		return fmt.Errorf("invalid max %d: must not be negative", o.Max)
	}
	if o.Since > 0 && o.Until > 0 && o.Since >= o.Until {
		return fmt.Errorf("invalid dates: since must be earlier than until")
	}
	if o.Vs != "" {
		if err := validation.ValidatePlayer(o.Vs); err != nil {
			return fmt.Errorf("invalid opponent: %w", err)
		}
	}
	if o.PerfType != "" {
		if err := ValidatePerfType(o.PerfType); err != nil {
			return err
		}
	}
	if o.Color != "" {
		if err := ValidateColor(o.Color); err != nil {
			return err
		}
	}
	if o.Rated != "" {
		if o.Rated != "true" && o.Rated != "false" {
			return fmt.Errorf("invalid rated value: must be 'true' or 'false'")
		}
	}
	if o.Sort != "" {
		if err := ValidateSort(o.Sort); err != nil {
			return err
		}
	}
	return nil
}

// ValidatePerfType validates the game type.
func ValidatePerfType(perfType string) error {
	if perfType == "" {
		return fmt.Errorf("empty performance type")
	}
	if !ValidPerfTypes[perfType] {
		valid := make([]string, 0, len(ValidPerfTypes))
		for k := range ValidPerfTypes {
			valid = append(valid, k)
		}
		return fmt.Errorf("invalid performance type: %s (valid: %s)", perfType, strings.Join(valid, ", "))
	}
	return nil
}

// ValidateColor validates the color parameter.
func ValidateColor(color string) error {
	if color != "white" && color != "black" {
		return fmt.Errorf("invalid color: %s (use 'white' or 'black')", color)
	}
	return nil
}

// ValidateSort validates the sort order.
func ValidateSort(sort string) error {
	if sort != "dateAsc" && sort != "dateDesc" {
		return fmt.Errorf("invalid sort: %s (use 'dateAsc' or 'dateDesc')", sort)
	}
	return nil
}

// ParseDate parses a date string (YYYY-MM-DD or YYYY/MM/DD) into Unix milliseconds.
func ParseDate(dateStr string) (int64, error) {
	if dateStr == "" {
		return 0, fmt.Errorf("empty date string")
	}

	// Try YYYY-MM-DD format
	t, err := time.Parse("2006-01-02", dateStr)
	if err == nil {
		return t.UTC().UnixMilli(), nil
	}

	// Try YYYY/MM/DD format
	t, err = time.Parse("2006/01/02", dateStr)
	if err == nil {
		return t.UTC().UnixMilli(), nil
	}

	return 0, fmt.Errorf("invalid date format: %s (use YYYY-MM-DD)", dateStr)
}

// BuildAPIURL constructs the API URL with query parameters.
func BuildAPIURL(player string, opts ExportOptions) string {
	baseURL := "https://lichess.org/api/games/user/" + player

	params := url.Values{}

	if opts.Max > 0 {
		params.Set("max", strconv.Itoa(opts.Max))
	}
	if opts.Since > 0 {
		params.Set("since", strconv.FormatInt(opts.Since, 10))
	}
	if opts.Until > 0 {
		params.Set("until", strconv.FormatInt(opts.Until, 10))
	}
	if opts.Vs != "" {
		params.Set("vs", opts.Vs)
	}
	if opts.Rated != "" {
		params.Set("rated", opts.Rated)
	}
	if opts.PerfType != "" {
		params.Set("perfType", opts.PerfType)
	} else if opts.standardOnly() {
		params.Set("perfType", strings.Join(standardPerfTypes, ","))
	}
	if opts.Color != "" {
		params.Set("color", opts.Color)
	}
	if opts.Analysed {
		params.Set("analysed", "true")
	}
	if opts.Clocks {
		params.Set("clocks", "true")
	}
	if opts.Evals {
		params.Set("evals", "true")
	}
	if opts.Opening {
		params.Set("opening", "true")
	}
	if opts.Ongoing {
		params.Set("ongoing", "true")
	}
	if opts.Sort != "" {
		params.Set("sort", opts.Sort)
	}

	if len(params) > 0 {
		return baseURL + "?" + params.Encode()
	}
	return baseURL
}
