# chattr

`chattr` is a small Go implementation of the Linux `chattr` command. It reads and changes inode flags using `FS_IOC_GETFLAGS` and `FS_IOC_SETFLAGS`.

## Build

Requires Go 1.20 or newer and Linux.

```sh
go build -o chattr .
```

## Usage

```text
chattr [-RVf] [-+=flags] files...
```

- `+flags` adds attributes, `-flags` removes them, and `=flags` sets the selected attributes.
- `-R` recursively processes directories, `-V` prints flag values before and after each change, and `-f` suppresses errors.
- `--` ends option parsing, allowing paths that begin with `-` to be used.

Supported attribute letters: `A S D a c d e i j s u t T C x F`. Some letters are aliases for the same kernel flag bits. Available attributes depend on the filesystem and kernel; unsupported or unavailable ioctls are reported unless `-f` is supplied. Changing attributes may require elevated privileges.

## Notes

This implementation is Linux-specific and uses the Linux inode-flag ioctl interface. Symbolic links are skipped. Recursive traversal does not follow symbolic links.
