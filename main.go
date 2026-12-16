//go:build linux

package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

const (
	fsIOCGetFlags = 0x80086601
	fsIOCSetFlags = 0x40086602
	program       = "chattr"
)

var flags = map[rune]uint32{
	'A': 0x00000080,
	'S': 0x00000008,
	'D': 0x00000020,
	'a': 0x00000020,
	'c': 0x00000004,
	'd': 0x00000040,
	'e': 0x00080000,
	'i': 0x00000010,
	'j': 0x00000004,
	's': 0x00000001,
	'u': 0x00000002,
	't': 0x00000080,
	'T': 0x00001000,
	'C': 0x00800000,
	'x': 0x20000000,
	'F': 0x10000000,
}

var (
	errUsage        = errors.New("invalid usage")
	errIncompatible = errors.New("= is incompatible with + or -")
)

type options struct {
	add       uint32
	remove    uint32
	set       uint32
	setMode   bool
	recursive bool
	verbose   bool
	silent    bool
}

func usage(w io.Writer) {
	fmt.Fprintf(w, "Usage: %s [-RVf] [-+=flags] files...\n", program)
}

func parseFlagString(s string) (uint32, error) {
	var value uint32
	for _, c := range s {
		flag, ok := flags[c]
		if !ok {
			return 0, fmt.Errorf("%w: unknown flag %q", errUsage, c)
		}
		value |= flag
	}
	return value, nil
}

func parseArgs(args []string) (options, []string, error) {
	var opts options
	if len(args) == 0 {
		return opts, nil, errUsage
	}

	i := 0
	for i < len(args) {
		a := args[i]
		if a == "--" {
			i++
			break
		}
		if strings.HasPrefix(a, "+") {
			value, err := parseFlagString(a[1:])
			if err != nil {
				return opts, nil, err
			}
			opts.add |= value
		} else if strings.HasPrefix(a, "-") && len(a) > 1 {
			for _, c := range a[1:] {
				switch c {
				case 'R':
					opts.recursive = true
				case 'V':
					opts.verbose = true
				case 'f':
					opts.silent = true
				default:
					value, err := parseFlagString(string(c))
					if err != nil {
						return opts, nil, err
					}
					opts.remove |= value
				}
			}
		} else if strings.HasPrefix(a, "=") {
			value, err := parseFlagString(a[1:])
			if err != nil {
				return opts, nil, err
			}
			opts.set = value
			opts.setMode = true
		} else {
			break
		}
		i++
	}

	paths := args[i:]
	if len(paths) == 0 {
		return opts, nil, errUsage
	}
	if opts.setMode && (opts.add != 0 || opts.remove != 0) {
		return opts, nil, errIncompatible
	}
	return opts, paths, nil
}

func ioctlGetFlags(fd uintptr) (uint32, error) {
	var value uint32
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, fsIOCGetFlags, uintptr(unsafe.Pointer(&value)))
	runtime.KeepAlive(&value)
	if errno != 0 {
		return 0, errno
	}
	return value, nil
}

func ioctlSetFlags(fd uintptr, value uint32) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, fsIOCSetFlags, uintptr(unsafe.Pointer(&value)))
	runtime.KeepAlive(&value)
	if errno != 0 {
		return errno
	}
	return nil
}

func updatePath(path string, opts options, stdout io.Writer) (bool, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return false, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return false, nil
	}

	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return false, err
	}
	file := os.NewFile(uintptr(fd), path)
	defer file.Close()

	current, err := ioctlGetFlags(file.Fd())
	if err != nil {
		return false, err
	}

	newFlags := opts.set
	if !opts.setMode {
		newFlags = current &^ opts.remove
		newFlags |= opts.add
	}
	if opts.verbose {
		fmt.Fprintf(stdout, "%s: 0x%x -> 0x%x\n", path, current, newFlags)
	}
	if newFlags != current {
		if err := ioctlSetFlags(file.Fd(), newFlags); err != nil {
			return false, err
		}
	}
	return info.IsDir(), nil
}

func changePath(path string, opts options, stdout, stderr io.Writer) {
	isDir, err := updatePath(path, opts, stdout)
	if err != nil {
		if !opts.silent {
			fmt.Fprintf(stderr, "%s: %s: %s\n", program, path, err)
		}
		return
	}
	if !opts.recursive || !isDir {
		return
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		if !opts.silent {
			fmt.Fprintf(stderr, "%s: %s: %s\n", program, path, err)
		}
		return
	}
	for _, entry := range entries {
		changePath(path+string(os.PathSeparator)+entry.Name(), opts, stdout, stderr)
	}
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, paths, err := parseArgs(args)
	if err != nil {
		if errors.Is(err, errIncompatible) {
			fmt.Fprintln(stderr, err)
			return 1
		}
		usage(stderr)
		return 1
	}
	for _, path := range paths {
		changePath(path, opts, stdout, stderr)
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
