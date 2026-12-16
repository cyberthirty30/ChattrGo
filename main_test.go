//go:build linux

package main

import (
	"errors"
	"reflect"
	"testing"
)

func TestParseArgsModifiers(t *testing.T) {
	opts, paths, err := parseArgs([]string{"-RVf", "+ai", "-d", "file"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if opts.add != flags['a']|flags['i'] || opts.remove != flags['d'] {
		t.Fatalf("unexpected flags: add=%#x remove=%#x", opts.add, opts.remove)
	}
	if !opts.recursive || !opts.verbose || !opts.silent {
		t.Fatalf("modifiers not parsed: %+v", opts)
	}
	if !reflect.DeepEqual(paths, []string{"file"}) {
		t.Fatalf("unexpected paths: %#v", paths)
	}
}

func TestParseArgsSetAndDoubleDash(t *testing.T) {
	opts, paths, err := parseArgs([]string{"=ai", "--", "-filename"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if !opts.setMode || opts.set != flags['a']|flags['i'] {
		t.Fatalf("unexpected set options: %+v", opts)
	}
	if !reflect.DeepEqual(paths, []string{"-filename"}) {
		t.Fatalf("unexpected paths: %#v", paths)
	}
}

func TestParseArgsErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want error
	}{
		{name: "missing paths", args: []string{"+i"}, want: errUsage},
		{name: "unknown flag", args: []string{"+z", "file"}, want: errUsage},
		{name: "incompatible operations", args: []string{"=i", "+a", "file"}, want: errIncompatible},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := parseArgs(tc.args)
			if !errors.Is(err, tc.want) {
				t.Fatalf("parseArgs error = %v, want %v", err, tc.want)
			}
		})
	}
}
