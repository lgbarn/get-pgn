package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/lgbarn/get-pgn/internal/common"
	"github.com/lgbarn/get-pgn/internal/lichess"
)

const lichessUsage = `Usage: get-pgn lichess -p <username> [options]

Download chess games from lichess.org in PGN format.

Required:
  -p string    Player username to download games for

Output options:
  -o string    Folder for the file (default: current folder)
  -update      Add only new games to the existing file
               Use the same options as in the first download

Filtering options:
  -max int     Maximum number of games to download
  -since date  Download games played after this date (YYYY-MM-DD)
  -until date  Download games played before this date (YYYY-MM-DD)
  -vs string   Only games against this opponent
  -rated bool  Filter: 'true' for rated, 'false' for casual
  -type string Game types: bullet, blitz, rapid, classical, chess960, etc.
               Use commas for more than one, such as blitz,rapid
  -color str   Only games as: 'white' or 'black'
  -analysed    Only games with computer analysis
  -standard    Leave out variants such as Chess960 (default: on)
               Use -standard=false to include them
               A variant in -type, such as chess960, also includes that variant

PGN content options:
  -clocks      Include clock times in PGN
  -evals       Include engine evaluations in PGN
  -opening     Include opening names in PGN
  -ongoing     Include ongoing games
  -sort string Sort: 'dateAsc' or 'dateDesc'

Authentication (optional, gives a higher rate limit):
  Set LICHESS_API_TOKEN environment variable, or
  Configure 1Password CLI: op://Private/Lichess API/credential

Examples:
  get-pgn lichess -p DrNykterstein
  get-pgn lichess -p DrNykterstein -max 100 -type blitz
  get-pgn lichess -p DrNykterstein -since 2024-01-01 -rated true
  get-pgn lichess -p DrNykterstein -type blitz,rapid -update
  get-pgn lichess -p DrNykterstein -vs Hikaru -clocks -evals
`

func runLichess(args []string, stderr io.Writer) int {
	var (
		player, since, until, types string
		opts                        lichess.ExportOptions
	)
	flags := newFlagSet("lichess", lichessUsage, stderr)
	flags.StringVar(&player, "p", "", "")
	flags.IntVar(&opts.Max, "max", 0, "")
	flags.StringVar(&since, "since", "", "")
	flags.StringVar(&until, "until", "", "")
	flags.StringVar(&opts.Vs, "vs", "", "")
	flags.StringVar(&opts.Rated, "rated", "", "")
	flags.StringVar(&types, "type", "", "")
	flags.StringVar(&opts.Color, "color", "", "")
	flags.BoolVar(&opts.Analysed, "analysed", false, "")
	flags.BoolVar(&opts.Clocks, "clocks", false, "")
	flags.BoolVar(&opts.Evals, "evals", false, "")
	flags.BoolVar(&opts.Opening, "opening", false, "")
	flags.BoolVar(&opts.Ongoing, "ongoing", false, "")
	flags.StringVar(&opts.Sort, "sort", "", "")
	flags.BoolVar(&opts.Standard, "standard", true, "")
	flags.StringVar(&opts.OutputDir, "o", "", "")
	flags.BoolVar(&opts.Update, "update", false, "")
	if code, done := parseFlags(flags, args, stderr); done {
		return code
	}

	opts.PerfType = strings.Join(splitTypes(types), ",")
	var err error
	if opts.Since, opts.Until, err = parseDates(since, until); err != nil {
		return fail(stderr, err)
	}
	if err := opts.Validate(); err != nil {
		return fail(stderr, fmt.Errorf("invalid options: %w", err))
	}
	if err := makeOutputDir(opts.OutputDir); err != nil {
		return fail(stderr, err)
	}

	// DownloadGames validates the player.
	downloader := lichess.NewDownloader(
		&common.RetryClient{Base: common.NewIdleTimeoutHTTPClient(common.LichessTimeout), Sleep: sleep},
		&common.OSFileWriter{}, &lichess.DefaultTokenProvider{})
	if _, err := downloader.DownloadGames(player, opts); err != nil {
		return fail(stderr, err)
	}
	return 0
}
