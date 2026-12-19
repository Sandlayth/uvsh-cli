package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/sandlayth/uvsh"
	"io"
	"log/slog"
	"strings"
)

func runTreeCp(ctx context.Context, args []string, stderr io.Writer, logger *slog.Logger) (err error) {
	fs := flag.NewFlagSet("tree cp", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dsn := fs.String("db", "", "catalog `dsn`, as <backend>:<location> (required; backends: "+strings.Join(uvsh.Backends(), ", ")+")")
	force := fs.Bool("force", false, "merge a folder into the one of the same name there, and skip the files already there")
	id := fs.Int64("id", 0, "the node to copy, by its `id` as ls -ids shows it, instead of a path")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: uvsh tree cp -db dsn [-force] tree:/path tree:/folder")
		fmt.Fprintln(stderr, "       uvsh tree cp -db dsn [-force] -id n tree:/folder")
		fmt.Fprintln(stderr, "\nCopy a file, or a folder with all it holds, into a folder of any tree, under the")
		fmt.Fprintln(stderr, "same name. A folder of that name, or the same file, already there is refused,")
		fmt.Fprintln(stderr, "unless -force. A path that names several nodes lists them: pick one with -id.")
		fmt.Fprintln(stderr, "\nflags:")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return errUsage
	}
	if *dsn == "" || !nodeToFolder(fs.Args(), *id) {
		fs.Usage()
		return errUsage
	}

	eng, err := uvsh.Open(ctx, *dsn)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, eng.Close()) }()
	n, err := pickNode(ctx, eng, fs.Arg(0), *id, stderr)
	if err != nil {
		return err
	}
	to, err := folderNode(ctx, eng, fs.Arg(fs.NArg()-1))
	if err != nil {
		return err
	}
	stats, err := eng.CopyInTree(ctx, n, to, *force)
	if err != nil {
		return err
	}
	logger.InfoContext(ctx, "copied", "node", n, "folders", stats.Folders, "files", stats.Files, "skipped", stats.Skipped)
	return nil
}
