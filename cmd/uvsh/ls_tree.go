package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/sandlayth/uvsh"
	"io"
)

// lsTree is ls for the path p in tree. Each line has two more columns: the
// file's disk path, and whether it is present or missing; "-" for both on a
// folder. ids adds the node's id last.
func lsTree(ctx context.Context, eng *uvsh.Engine, tree, p string, recursive, ids bool, after string, limit, page int, stdout io.Writer) error {
	print := func(n uvsh.TreeEntry) { printTreeEntry(stdout, n, ids) }
	if recursive {
		for n, err := range eng.ListTreeAll(ctx, tree, p, page) {
			if err != nil {
				return err
			}
			print(n)
		}
		return nil
	}
	if limit > 0 {
		page = min(page, limit)
	}
	printed := 0
	for n, err := range eng.ListTree(ctx, tree, p, after, page) {
		if errors.Is(err, uvsh.ErrNotDir) && printed == 0 {
			found, err := eng.StatTree(ctx, tree, p)
			if err != nil {
				return err
			}
			for _, n := range found {
				print(n)
			}
			return nil
		}
		if err != nil {
			return err
		}
		print(n)
		if printed++; printed == limit {
			break
		}
	}
	return nil
}

func printTreeEntry(w io.Writer, n uvsh.TreeEntry, ids bool) {
	tags := treeTags(n)
	if ids {
		tags += fmt.Sprintf("\t%d", n.ID)
	}
	printEntry(w, n.Entry, tags)
}

// treeTags gives a node's disk path and status columns: "-" for a folder.
func treeTags(n uvsh.TreeEntry) string {
	if n.Source == "" {
		return "-\t-"
	}
	if n.Missing {
		return quoteIfNeeded(n.Source) + "\tmissing"
	}
	return quoteIfNeeded(n.Source) + "\tpresent"
}
