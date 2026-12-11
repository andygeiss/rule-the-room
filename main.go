// Command rule-the-room checks a presentation folder built by the rule-the-room skill
// against the acceptance checks in its prompt.md.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"github.com/andygeiss/rule-the-room/internal/acceptance"
)

const usage = `usage: rule-the-room [-version] <folder>

Checks the folder's deliverables against the acceptance checks in its prompt.md:
the slide list, transitions, beats and cues, verbatim lines, questions, timing,
offline HTML, no emojis, no font sizes, no bullet lists and no number or dash
list marks on slides. Prints one line per failed check to stdout.

Exit codes: 0 every check passed, 1 a check failed, 2 usage error.
`

var (
	errUsage  = errors.New("usage error")
	errFailed = errors.New("checks failed")
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	err := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	switch {
	case err == nil:
	case errors.Is(err, errUsage):
		os.Exit(2) // message already printed where the error was detected
	case errors.Is(err, errFailed):
		os.Exit(1) // the failures are on stdout, the count on stderr
	default:
		fmt.Fprintf(os.Stderr, "rule-the-room: %v\n", err)
		os.Exit(1)
	}
}

func run(_ context.Context, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("rule-the-room", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, usage) }
	showVersion := fs.Bool("version", false, "print the version and exit")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return errUsage
	}
	if *showVersion {
		fmt.Fprintln(stdout, version())
		return nil
	}
	if fs.NArg() != 1 {
		fmt.Fprint(stderr, usage)
		return errUsage
	}
	dir := fs.Arg(0)
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		fmt.Fprintf(stderr, "rule-the-room: %q is not a folder\n", dir)
		return errUsage
	}
	fails, err := acceptance.Check(dir)
	if err != nil {
		return fmt.Errorf("check %s: %w", dir, err)
	}
	for _, f := range fails {
		fmt.Fprintln(stdout, f)
	}
	if len(fails) > 0 {
		fmt.Fprintf(stderr, "rule-the-room: %d checks failed in %s\n", len(fails), dir)
		return errFailed
	}
	fmt.Fprintf(stderr, "rule-the-room: every check passed in %s\n", dir)
	return nil
}

func version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	if v := info.Main.Version; v != "" && v != "(devel)" {
		return v
	}
	return "unknown"
}
