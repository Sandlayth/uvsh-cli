package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/sandlayth/uvsh"
	"io"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
)

func runScanMissing(ctx context.Context, args []string, stdout, stderr io.Writer, logger *slog.Logger) (err error) {
	fs := flag.NewFlagSet("scan missing", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dsn := fs.String("db", "", "catalog `dsn`, as <backend>:<location> (required; backends: "+strings.Join(uvsh.Backends(), ", ")+")")
	scan := fs.Int64("scan", 0, "the scan `id`, as uvsh scan list lists it (0: the root's last complete scan)")
	algo := fs.String("algo", uvsh.DefaultAlgorithm, "hash `algorithm`: "+strings.Join(uvsh.Algorithms(), ", "))
	page := fs.Int("page", 1000, "files fetched per catalog query")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: uvsh scan missing -db dsn [-scan id] [-algo name] [-page n] path")
		fmt.Fprintln(stderr, "\nList the files a scan of the root holding path found missing, and where their")
		fmt.Fprintln(stderr, "content is now: moved (to a file that appeared in that scan), copied (a file")
		fmt.Fprintln(stderr, "that was there before still has it), gone, or unknown until more is hashed.")
		fmt.Fprintln(stderr, "\nflags:")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return errUsage
	}
	if *dsn == "" || fs.NArg() != 1 || *scan < 0 || !slices.Contains(uvsh.Algorithms(), *algo) || *page < 1 {
		fs.Usage()
		return errUsage
	}

	eng, err := uvsh.Open(ctx, *dsn)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, eng.Close()) }()

	// No EvalSymlinks: the path is looked up in the catalog, never on disk.
	abs, err := filepath.Abs(fs.Arg(0))
	if err != nil {
		return err
	}
	var root string
	if root, err = eng.RootOf(ctx, abs); err != nil {
		return err
	}
	if *scan == 0 {
		if *scan, err = eng.LastCompleteScan(ctx, root, *page); err != nil {
			return err
		}
	}

	counts := map[uvsh.MissingStatus]int{}
	for m, err := range eng.Missing(ctx, root, *scan, uvsh.DuplicateSpec{Algo: *algo}, *page) {
		if err != nil {
			return err
		}
		level, where := missingColumns(m)
		fmt.Fprintf(stdout, "%s\t%s\t%s\t%s\n", m.Status, level, quoteIfNeeded(m.Path), where)
		counts[m.Status]++
	}
	logger.InfoContext(ctx, "missing", "scan", *scan, "moved", counts[uvsh.Moved], "copied", counts[uvsh.Copied],
		"gone", counts[uvsh.Gone], "unknown", counts[uvsh.Unknown])
	if counts[uvsh.Unknown] > 0 {
		logger.WarnContext(ctx, "some files can't be told yet: hash run, then look again", "unknown", counts[uvsh.Unknown])
	}
	return nil
}

// missingColumns gives m's level (same, maybe or -) and where its content is
// now (or -).
func missingColumns(m uvsh.Missing) (level, where string) {
	if m.Status != uvsh.Moved && m.Status != uvsh.Copied {
		return "-", "-"
	}
	if m.Same {
		return "same", quoteIfNeeded(m.Where)
	}
	return "maybe", quoteIfNeeded(m.Where)
}
