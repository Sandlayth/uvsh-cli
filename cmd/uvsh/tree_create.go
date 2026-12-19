package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/sandlayth/uvsh"
	"io"
	"strings"
)

func runTreeCreate(ctx context.Context, args []string, stderr io.Writer) (err error) {
	fs := flag.NewFlagSet("tree create", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dsn := fs.String("db", "", "catalog `dsn`, as <backend>:<location> (required; backends: "+strings.Join(uvsh.Backends(), ", ")+")")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: uvsh tree create -db dsn name")
		fmt.Fprintln(stderr, "\nCreate an empty tree. A name has at least two characters, and no '/' or ':'.")
		fmt.Fprintln(stderr, "\nflags:")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return errUsage
	}
	if *dsn == "" || fs.NArg() != 1 {
		fs.Usage()
		return errUsage
	}

	eng, err := uvsh.Open(ctx, *dsn)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, eng.Close()) }()
	return eng.CreateTree(ctx, fs.Arg(0))
}
