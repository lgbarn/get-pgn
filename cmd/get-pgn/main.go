// Command get-pgn downloads chess games from chess.com and lichess.org.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"
	"time"

	"github.com/lgbarn/get-pgn/internal/common"
)

// version can be set at build time with -ldflags. If it is empty, the tool
// shows the version that Go recorded in the binary.
var version = ""

func currentVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

const usage = `Usage: get-pgn <site> -p <username> [options]

Download chess games from Chess.com or Lichess.

Sites:
  chesscom     Download from chess.com
  lichess      Download from lichess.org

Options:
  -h           Show this help
  -v           Show version

Examples:
  get-pgn chesscom -p magnuscarlsen
  get-pgn lichess -p DrNykterstein

Run 'get-pgn chesscom -h' or 'get-pgn lichess -h' for the options of each site.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the command and returns the exit code.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 1
	}

	switch args[0] {
	case "chesscom":
		return runChesscom(args[1:], stdout, stderr)
	case "lichess":
		return runLichess(args[1:], stderr)
	case "-v", "--version":
		fmt.Fprintf(stdout, "get-pgn version %s\n", currentVersion())
		return 0
	case "-h", "--help", "help":
		fmt.Fprint(stdout, usage)
		return 0
	}

	if strings.HasPrefix(args[0], "-") {
		fmt.Fprintf(stderr, "Error: name the site first: 'chesscom' or 'lichess'\n\n%s", usage)
	} else {
		fmt.Fprintf(stderr, "Error: unknown site %q\n\n%s", args[0], usage)
	}
	return 1
}

// newFlagSet creates the options for one site. The -h option prints usageText.
func newFlagSet(site, usageText string, stderr io.Writer) *flag.FlagSet {
	flags := flag.NewFlagSet(site, flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprint(stderr, usageText) }
	return flags
}

// parseFlags parses args. If done is true, the program must exit with code.
func parseFlags(flags *flag.FlagSet, args []string, stderr io.Writer) (code int, done bool) {
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0, true
		}
		return 1, true // the flag package already printed the error
	}
	if flags.NArg() > 0 {
		return fail(stderr, fmt.Errorf("unexpected argument %q", flags.Arg(0))), true
	}
	return 0, false
}

// sleep waits between attempts. Tests replace it.
var sleep = time.Sleep

// splitTypes splits a list such as "blitz,rapid".
func splitTypes(list string) []string {
	if list == "" {
		return nil
	}
	return strings.Split(strings.ReplaceAll(list, " ", ""), ",")
}

// parseDates parses the -since and -until options. An empty date gives 0.
func parseDates(since, until string) (from, to int64, err error) {
	if since != "" {
		if from, err = common.ParseDate(since); err != nil {
			return 0, 0, fmt.Errorf("invalid -since date: %w", err)
		}
	}
	if until != "" {
		if to, err = common.ParseDate(until); err != nil {
			return 0, 0, fmt.Errorf("invalid -until date: %w", err)
		}
	}
	return from, to, nil
}

// makeOutputDir creates the output folder before the download starts, so that a
// problem with the folder does not waste a long download.
func makeOutputDir(dir string) error {
	if dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("output folder: %w", err)
	}
	return nil
}

func fail(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "Error: %v\n", err)
	return 1
}
