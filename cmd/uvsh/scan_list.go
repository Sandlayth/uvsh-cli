package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/sandlayth/uvsh"
	"io"
	"maps"
	"path/filepath"
	"strings"
	"time"
)

func runScanList(ctx context.Context, args []string, stdout, stderr io.Writer) (err error) {
	fs := flag.NewFlagSet("scan list", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dsn := fs.String("db", "", "catalog `dsn`, as <backend>:<location> (required; backends: "+strings.Join(uvsh.Backends(), ", ")+")")
	page := fs.Int("page", 1000, "scans fetched per catalog query")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: uvsh scan list -db dsn [-page n] [path]")
		fmt.Fprintln(stderr, "\nList the scans of the root holding path, or of every root, newest first.")
		fmt.Fprintln(stderr, "\nflags:")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return errUsage
	}
	if *dsn == "" || fs.NArg() > 1 || *page < 1 {
		fs.Usage()
		return errUsage
	}

	eng, err := uvsh.Open(ctx, *dsn)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, eng.Close()) }()

	var root string
	if fs.NArg() == 1 {
		// No EvalSymlinks: the path is looked up in the catalog, never on disk.
		abs, err := filepath.Abs(fs.Arg(0))
		if err != nil {
			return err
		}
		if root, err = eng.RootOf(ctx, abs); err != nil {
			return err
		}
	}
	for s, err := range eng.Scans(ctx, root, *page) {
		if err != nil {
			return err
		}
		printScan(stdout, s)
	}
	return nil
}

// printScan writes one tab-separated line: id, start, duration, status,
// counts summed over kinds, root.
func printScan(w io.Writer, s uvsh.Scan) {
	elapsed, status := runEnd(s.Started, s.Finished, s.Complete)
	counts := "-"
	if !s.Finished.IsZero() {
		written, unchanged := 0, 0
		for n := range maps.Values(s.Stats.Written) {
			written += n
		}
		for n := range maps.Values(s.Stats.Unchanged) {
			unchanged += n
		}
		counts = fmt.Sprintf("written=%d unchanged=%d missing=%d errors=%d", written, unchanged, s.Stats.Missing, s.Stats.Skipped)
	}
	fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\n", s.ID, s.Started.UTC().Format(time.RFC3339), elapsed, status, counts, quoteIfNeeded(s.Root))
}
