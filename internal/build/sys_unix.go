//go:build unix

package build

import (
	"io/fs"
	"os"
	"syscall"
)

// ownedByUser reports whether this process's user owns the file info names.
func ownedByUser(info fs.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Getuid()
}

// supported reports whether gavel build runs on this system.
const supported = true

// openNoBlock opens path for reading without waiting, so opening a pipe with
// no writer returns at once.
const openNoBlock = syscall.O_NONBLOCK

// ownGroup makes a command the leader of a new process group.
func ownGroup() *syscall.SysProcAttr { return &syscall.SysProcAttr{Setpgid: true} }

// killGroup kills the process group that leader leads.
func killGroup(leader int) { _ = syscall.Kill(-leader, syscall.SIGKILL) }

// searchable reports whether the process may execute the file or search the
// folder at path.
func searchable(path string) bool { return syscall.Access(path, 1) == nil }

// writable reports whether the process may write the file or folder at path.
func writable(path string) bool { return syscall.Access(path, 2) == nil }

// readable reports whether the process may read the file or list the folder
// at path.
func readable(path string) bool { return syscall.Access(path, 4) == nil }

// unlink removes the file or link at path and, as rm does, refuses a folder.
func unlink(path string) error {
	if err := syscall.Unlink(path); err != nil {
		return &fs.PathError{Op: "remove", Path: path, Err: err}
	}
	return nil
}
