// Command get-pgn downloads chess games from chess.com.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/lgbarn/get-pgn/internal/chesscom"
	"github.com/lgbarn/get-pgn/internal/common"
)

// version can be set at build time with -ldflags
var version = "dev"

func main() {
	var (
		player      string
		monthsLimit int
		singleFile  bool
		showVersion bool
		format      string
	)

	flag.StringVar(&player, "p", "", "Player username to download games for")
	flag.IntVar(&monthsLimit, "l", chesscom.AllMonths, "Number of months to download (default: all)")
	flag.BoolVar(&singleFile, "s", false, "Save all games to a single file")
	flag.BoolVar(&showVersion, "v", false, "Show version")
	flag.StringVar(&format, "f", "pgn", "Output format: pgn or json")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: get-pgn [options]\n\n")
		fmt.Fprintf(os.Stderr, "Download chess games from chess.com in PGN or JSON format.\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  get-pgn -p magnuscarlsen           Download all games in PGN\n")
		fmt.Fprintf(os.Stderr, "  get-pgn -p magnuscarlsen -l 3      Download last 3 months\n")
		fmt.Fprintf(os.Stderr, "  get-pgn -p magnuscarlsen -s        Save to single file\n")
		fmt.Fprintf(os.Stderr, "  get-pgn -p magnuscarlsen -f json   Download in JSON format\n")
	}

	flag.Parse()

	if showVersion {
		fmt.Printf("get-pgn version %s\n", version)
		os.Exit(0)
	}

	config := chesscom.DownloadConfig{
		Player:      player,
		MonthsLimit: monthsLimit,
		SingleFile:  singleFile,
		Format:      format,
	}

	if err := config.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		flag.Usage()
		os.Exit(1)
	}

	// Create dependencies
	httpClient := common.NewHTTPClient(common.ChessComTimeout)
	fileWriter := &common.OSFileWriter{}
	apiClient := chesscom.NewClient(httpClient)
	downloader := chesscom.NewDownloader(httpClient, fileWriter)

	// Fetch archive list
	archives, err := apiClient.GetArchives(player)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching player data: %v\n", err)
		os.Exit(1)
	}

	// Check available months
	availableMonths := len(archives.URLs())
	if monthsLimit > 0 && monthsLimit != chesscom.AllMonths && monthsLimit > availableMonths {
		monthsLimit = availableMonths
		config.MonthsLimit = monthsLimit
		fmt.Printf("Downloading %d months of archived games\n", monthsLimit)
	}

	// Download games
	result, err := downloader.Download(config, archives)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(result.Summary())
}
