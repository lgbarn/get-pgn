// Command get-li-pgn downloads chess games from lichess.org.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/lgbarn/get-pgn/internal/common"
	"github.com/lgbarn/get-pgn/internal/lichess"
	"github.com/lgbarn/get-pgn/pkg/validation"
)

// version can be set at build time with -ldflags
var version = "dev"

func main() {
	var (
		player      string
		showVersion bool
		// Filtering options
		maxGames int
		since    string
		until    string
		vs       string
		rated    string
		perfType string
		color    string
		analysed bool
		// PGN options
		clocks  bool
		evals   bool
		opening bool
		ongoing bool
		sort    string
	)

	// Basic options
	flag.StringVar(&player, "p", "", "Player username to download games for")
	flag.BoolVar(&showVersion, "v", false, "Show version")

	// Filtering options
	flag.IntVar(&maxGames, "max", 0, "Maximum number of games to download")
	flag.StringVar(&since, "since", "", "Download games played after this date (YYYY-MM-DD)")
	flag.StringVar(&until, "until", "", "Download games played before this date (YYYY-MM-DD)")
	flag.StringVar(&vs, "vs", "", "Only games against this opponent")
	flag.StringVar(&rated, "rated", "", "Filter by rated/casual: 'true' or 'false'")
	flag.StringVar(&perfType, "type", "", "Game type: bullet, blitz, rapid, classical, correspondence, chess960, etc.")
	flag.StringVar(&color, "color", "", "Only games played as: 'white' or 'black'")
	flag.BoolVar(&analysed, "analysed", false, "Only games with computer analysis")

	// PGN content options
	flag.BoolVar(&clocks, "clocks", false, "Include clock times in PGN")
	flag.BoolVar(&evals, "evals", false, "Include engine evaluations in PGN")
	flag.BoolVar(&opening, "opening", false, "Include opening names in PGN")
	flag.BoolVar(&ongoing, "ongoing", false, "Include ongoing games")
	flag.StringVar(&sort, "sort", "", "Sort order: 'dateAsc' or 'dateDesc'")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: get-li-pgn [options] -p <username>\n\n")
		fmt.Fprintf(os.Stderr, "Download chess games from lichess.org in PGN format.\n\n")
		fmt.Fprintf(os.Stderr, "Required:\n")
		fmt.Fprintf(os.Stderr, "  -p string    Player username to download games for\n\n")
		fmt.Fprintf(os.Stderr, "Filtering options:\n")
		fmt.Fprintf(os.Stderr, "  -max int     Maximum number of games to download\n")
		fmt.Fprintf(os.Stderr, "  -since date  Download games played after this date (YYYY-MM-DD)\n")
		fmt.Fprintf(os.Stderr, "  -until date  Download games played before this date (YYYY-MM-DD)\n")
		fmt.Fprintf(os.Stderr, "  -vs string   Only games against this opponent\n")
		fmt.Fprintf(os.Stderr, "  -rated bool  Filter: 'true' for rated, 'false' for casual\n")
		fmt.Fprintf(os.Stderr, "  -type string Game type: bullet, blitz, rapid, classical, chess960, etc.\n")
		fmt.Fprintf(os.Stderr, "  -color str   Only games as: 'white' or 'black'\n")
		fmt.Fprintf(os.Stderr, "  -analysed    Only games with computer analysis\n\n")
		fmt.Fprintf(os.Stderr, "PGN content options:\n")
		fmt.Fprintf(os.Stderr, "  -clocks      Include clock times in PGN\n")
		fmt.Fprintf(os.Stderr, "  -evals       Include engine evaluations in PGN\n")
		fmt.Fprintf(os.Stderr, "  -opening     Include opening names in PGN\n")
		fmt.Fprintf(os.Stderr, "  -ongoing     Include ongoing games\n")
		fmt.Fprintf(os.Stderr, "  -sort string Sort: 'dateAsc' or 'dateDesc'\n\n")
		fmt.Fprintf(os.Stderr, "Other options:\n")
		fmt.Fprintf(os.Stderr, "  -v           Show version\n\n")
		fmt.Fprintf(os.Stderr, "Authentication:\n")
		fmt.Fprintf(os.Stderr, "  Set LICHESS_API_TOKEN environment variable, or\n")
		fmt.Fprintf(os.Stderr, "  Configure 1Password CLI: op://Private/Lichess API/credential\n\n")
		fmt.Fprintf(os.Stderr, "Examples:\n")
		fmt.Fprintf(os.Stderr, "  get-li-pgn -p DrNykterstein\n")
		fmt.Fprintf(os.Stderr, "  get-li-pgn -p DrNykterstein -max 100 -type blitz\n")
		fmt.Fprintf(os.Stderr, "  get-li-pgn -p DrNykterstein -since 2024-01-01 -rated true\n")
		fmt.Fprintf(os.Stderr, "  get-li-pgn -p DrNykterstein -vs Hikaru -clocks -evals\n")
	}

	flag.Parse()

	if showVersion {
		fmt.Printf("get-li-pgn version %s\n", version)
		os.Exit(0)
	}

	// Validate required options
	if err := validation.ValidatePlayer(player); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		flag.Usage()
		os.Exit(1)
	}

	// Build export options
	opts := lichess.ExportOptions{
		Max:      maxGames,
		Clocks:   clocks,
		Evals:    evals,
		Opening:  opening,
		Ongoing:  ongoing,
		Analysed: analysed,
	}

	// Parse and validate optional parameters
	if since != "" {
		ts, err := lichess.ParseDate(since)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: invalid --since date: %v\n", err)
			os.Exit(1)
		}
		opts.Since = ts
	}

	if until != "" {
		ts, err := lichess.ParseDate(until)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: invalid --until date: %v\n", err)
			os.Exit(1)
		}
		opts.Until = ts
	}

	if vs != "" {
		if err := validation.ValidatePlayer(vs); err != nil {
			fmt.Fprintf(os.Stderr, "Error: invalid --vs player: %v\n", err)
			os.Exit(1)
		}
		opts.Vs = vs
	}

	if rated != "" {
		if rated != "true" && rated != "false" {
			fmt.Fprintf(os.Stderr, "Error: --rated must be 'true' or 'false'\n")
			os.Exit(1)
		}
		opts.Rated = rated
	}

	if perfType != "" {
		if err := lichess.ValidatePerfType(perfType); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		opts.PerfType = perfType
	}

	if color != "" {
		if err := lichess.ValidateColor(color); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		opts.Color = color
	}

	if sort != "" {
		if err := lichess.ValidateSort(sort); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		opts.Sort = sort
	}

	// Create dependencies
	httpClient := common.NewHTTPClient(common.LichessTimeout)
	fileWriter := &common.OSFileWriter{}
	tokenProvider := &lichess.DefaultTokenProvider{}
	downloader := lichess.NewDownloader(httpClient, fileWriter, tokenProvider)

	// Download games
	_, err := downloader.DownloadGames(player, opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Fprintf(os.Stderr, "\nTo fix authentication issues, either:\n")
		fmt.Fprintf(os.Stderr, "  1. Set the LICHESS_API_TOKEN environment variable\n")
		fmt.Fprintf(os.Stderr, "  2. Configure 1Password CLI with 'op://Private/Lichess API/credential'\n")
		os.Exit(1)
	}
}
