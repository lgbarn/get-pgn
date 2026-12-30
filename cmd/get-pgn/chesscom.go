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

Examples:
  get-pgn chesscom -p magnuscarlsen           Download all games in PGN
  get-pgn chesscom -p magnuscarlsen -l 3      Download last 3 months
  get-pgn chesscom -p magnuscarlsen -s        Save to single file
  get-pgn chesscom -p magnuscarlsen -f json   Download in JSON format
`

func runChesscom(args []string, stdout, stderr io.Writer) int {
	var config chesscom.DownloadConfig
	flags := newFlagSet("chesscom", chesscomUsage, stderr)
	flags.StringVar(&config.Player, "p", "", "")
	flags.IntVar(&config.MonthsLimit, "l", chesscom.AllMonths, "")
	flags.BoolVar(&config.SingleFile, "s", false, "")
	flags.StringVar(&config.Format, "f", "pgn", "")
	flags.BoolVar(&config.Standard, "standard", true, "")
	if code, done := parseFlags(flags, args, stderr); done {
		return code
	}
	if err := config.Validate(); err != nil {
		return fail(stderr, err)
	}

	httpClient := common.NewHTTPClient(common.ChessComTimeout)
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
