package main

import (
	"fmt"
	"io"

	"github.com/lgbarn/get-pgn/internal/chesscom"
	"github.com/lgbarn/get-pgn/internal/common"
)

const chesscomUsage = `Usage: get-pgn chesscom -p <username> [options]

Download chess games from chess.com in PGN or JSON format.

Options:
  -p string    Player username to download games for (required)
  -l int       Number of months to download (default: all)
  -s           Save all games to a single file
  -f string    Output format: pgn or json (default "pgn")
  -standard    Leave out variants such as Chess960 (default: on)
               Use -standard=false to include them
  -o string    Folder for the files (default: current folder)
  -update      Download only what the existing files do not have
               Use the same options as in the first download

Filtering options:
  -since date  Only games that ended on or after this date (YYYY-MM-DD)
  -until date  Only games that ended before this date (YYYY-MM-DD)
  -vs string   Only games against this opponent
  -rated bool  Filter: 'true' for rated, 'false' for casual
  -type string Game types: bullet, blitz, rapid, daily
               Use commas for more than one, such as blitz,rapid
  -color str   Only games as: 'white' or 'black'

Examples:
  get-pgn chesscom -p magnuscarlsen           Download all games in PGN
  get-pgn chesscom -p magnuscarlsen -l 3      Download last 3 months
  get-pgn chesscom -p magnuscarlsen -s        Save to single file
  get-pgn chesscom -p magnuscarlsen -f json   Download in JSON format
  get-pgn chesscom -p magnuscarlsen -s -update   Add new games to the single file
  get-pgn chesscom -p magnuscarlsen -s -vs hikaru -type blitz,rapid -o games
`

func runChesscom(args []string, stdout, stderr io.Writer) int {
	var config chesscom.DownloadConfig
	var since, until, types string
	flags := newFlagSet("chesscom", chesscomUsage, stderr)
	flags.StringVar(&config.Player, "p", "", "")
	flags.IntVar(&config.MonthsLimit, "l", chesscom.AllMonths, "")
	flags.BoolVar(&config.SingleFile, "s", false, "")
	flags.StringVar(&config.Format, "f", "pgn", "")
	flags.BoolVar(&config.Standard, "standard", true, "")
	flags.StringVar(&config.OutputDir, "o", "", "")
	flags.BoolVar(&config.Update, "update", false, "")
	flags.StringVar(&since, "since", "", "")
	flags.StringVar(&until, "until", "", "")
	flags.StringVar(&config.Vs, "vs", "", "")
	flags.StringVar(&config.Rated, "rated", "", "")
	flags.StringVar(&types, "type", "", "")
	flags.StringVar(&config.Color, "color", "", "")
	if code, done := parseFlags(flags, args, stderr); done {
		return code
	}
	config.Types = splitTypes(types)
	var err error
	if config.Since, config.Until, err = parseDates(since, until); err != nil {
		return fail(stderr, err)
	}
	if err := config.Validate(); err != nil {
		return fail(stderr, err)
	}
	if err := makeOutputDir(config.OutputDir); err != nil {
		return fail(stderr, err)
	}

	httpClient := &common.RetryClient{
		Base: common.NewHTTPClient(common.ChessComTimeout), Buffer: true, Sleep: sleep}
	archives, err := chesscom.NewClient(httpClient).GetArchives(config.Player)
	if err != nil {
		return fail(stderr, fmt.Errorf("fetching player data: %w", err))
	}

	result, err := chesscom.NewDownloader(httpClient, &common.OSFileWriter{}).Download(config, archives)
	if err != nil {
		return fail(stderr, err)
	}
	fmt.Fprintln(stdout, result.Summary())
	if result.HasErrors() {
		return 1 // the messages above name each month that failed
	}
	return 0
}
