// Command leidiff loads and compares snapshots of GLEIF's LEI Golden Copy.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/YoumnaSalloum/leidiff/internal/app"
)

// Exit codes.
const (
	exitOK    = 0
	exitError = 1 // bad data, or a file could not be read or written
	exitUsage = 2 // wrong command line
)

const usage = `usage:
  leidiff load [-rejects FILE] SNAPSHOT.csv
  leidiff diff [-rejects-old FILE] [-rejects-new FILE] [-chunk N] OLD.csv NEW.csv
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is main without os.Exit, so tests can call it.
//
// stdout: only the data (the companies as JSON).
// stderr: messages and the summary.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	switch args[0] {
	case "load":
		return runLoad(args[1:], stdout, stderr)
	case "diff":
		return runDiff(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n%s", args[0], usage)
		return exitUsage
	}
}

func runLoad(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("load", flag.ContinueOnError)
	flags.SetOutput(stderr)
	rejects := flags.String("rejects", "", "rejects file (default: <snapshot name>.rejects.jsonl)")
	// After the flags there must be exactly one file.
	if err := flags.Parse(args); err != nil || flags.NArg() != 1 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	path := flags.Arg(0)
	if *rejects == "" {
		name := filepath.Base(path)
		*rejects = strings.TrimSuffix(name, filepath.Ext(name)) + ".rejects.jsonl"
	}

	stats, err := app.Load(path, *rejects, stdout)
	if err != nil {
		fmt.Fprintln(stderr, "leidiff:", err)
		return exitError
	}

	// Counts go to stderr, so stdout holds only entities.
	json.NewEncoder(stderr).Encode(map[string]any{"summary": stats, "rejectsFile": *rejects})

	if err := stats.Check(); err != nil {
		fmt.Fprintln(stderr, "leidiff:", err)
		return exitError
	}
	return exitOK
}

func runDiff(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("diff", flag.ContinueOnError)
	flags.SetOutput(stderr)
	opt := app.DiffOptions{}
	flags.StringVar(&opt.RejectsOld, "rejects-old", "old.rejects.jsonl", "rejects file for OLD")
	flags.StringVar(&opt.RejectsNew, "rejects-new", "new.rejects.jsonl", "rejects file for NEW")
	flags.IntVar(&opt.ChunkSize, "chunk", app.DefaultChunkSize, "records sorted in memory at once")
	// After the flags there must be exactly two files.
	if err := flags.Parse(args); err != nil || flags.NArg() != 2 || opt.ChunkSize < 1 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	opt.OldPath, opt.NewPath = flags.Arg(0), flags.Arg(1)

	if _, err := app.Diff(opt, stdout); err != nil {
		fmt.Fprintln(stderr, "leidiff:", err)
		return exitError
	}
	return exitOK
}
