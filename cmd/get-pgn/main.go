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

func fail(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "Error: %v\n", err)
	return 1
}
