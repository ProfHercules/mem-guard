// Package cli implements the mem-guard command-line interface.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"runtime"

	memguard "github.com/ProfHercules/mem-guard"
	"github.com/ProfHercules/mem-guard/finding"
)

// Build metadata, overwritten at link time by goreleaser via -ldflags.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

// Run executes the CLI with the given arguments and writers and returns an
// exit code. It never calls os.Exit; the caller is responsible for that.
//
// Exit codes:
//
//	0 - success, or -no-exit-code set
//	1 - error-severity findings present
//	2 - usage error or package-load failure
func Run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("mem-guard", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		jsonOut    = fs.Bool("json", false, "output findings as JSON")
		noExitCode = fs.Bool("no-exit-code", false, "always exit 0 regardless of findings")
		showVer    = fs.Bool("version", false, "print version information and exit")
		verbose    = fs.Bool("v", false, "verbose output to stderr")
	)

	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: mem-guard [flags] [packages]")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Flags:")
		fs.PrintDefaults()
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "If no packages are given, ./... is used.")
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if *showVer {
		fmt.Fprintf(stdout, "mem-guard %s (commit %s, built %s, %s/%s, %s)\n",
			Version, Commit, Date, runtime.GOOS, runtime.GOARCH, runtime.Version())
		return 0
	}

	patterns := fs.Args()
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}

	if *verbose {
		fmt.Fprintf(stderr, "mem-guard: loading packages %v\n", patterns)
	}

	findings, err := memguard.Analyze(patterns, memguard.Options{})
	if err != nil {
		fmt.Fprintf(stderr, "mem-guard: %v\n", err)
		return 2
	}

	if *jsonOut {
		if err := finding.PrintJSON(stdout, findings); err != nil {
			fmt.Fprintf(stderr, "mem-guard: %v\n", err)
			return 2
		}
	} else {
		if err := finding.PrintText(stdout, findings); err != nil {
			fmt.Fprintf(stderr, "mem-guard: %v\n", err)
			return 2
		}
	}

	var errs, warns, infos int
	for _, f := range findings {
		switch f.Severity {
		case memguard.SeverityError:
			errs++
		case memguard.SeverityWarning:
			warns++
		case memguard.SeverityInfo:
			infos++
		}
	}

	if len(findings) > 0 {
		fmt.Fprintf(stderr, "\nmem-guard: %d findings (%d errors, %d warnings, %d info)\n",
			len(findings), errs, warns, infos)
	} else if *verbose {
		fmt.Fprintln(stderr, "mem-guard: no findings")
	}

	if !*noExitCode && errs > 0 {
		return 1
	}
	return 0
}
