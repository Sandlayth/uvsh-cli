package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/sandlayth/uvsh"
	"io"
	"log/slog"
	"time"
)

func runScanWalk(ctx context.Context, args []string, stdout, stderr io.Writer, logger *slog.Logger) error {
	fs := flag.NewFlagSet("scan walk", flag.ContinueOnError)
	fs.SetOutput(stderr)
	excludes := excludesFlag(fs)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: uvsh scan walk [-exclude-from file] dir")
		fmt.Fprintln(stderr, "\nWalk dir as scan run would, and print every entry instead of recording it.")
		fmt.Fprintln(stderr, "\nflags:")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return errUsage
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return errUsage
	}
	opts := uvsh.ScanOptions{OnSkip: func(err error) { logger.WarnContext(ctx, "skipped", "err", err) }}
	var err error
	if opts.Exclude, err = excludes(); err != nil {
		return err
	}

	start := time.Now()
	rep, err := uvsh.Walk(ctx, fs.Arg(0), opts, func(e uvsh.Entry) error {
		printEntry(stdout, e, "")
		return nil
	})
	return endScan(ctx, logger, rep, err, start)
}
