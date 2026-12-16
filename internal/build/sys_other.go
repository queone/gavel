//go:build !unix

package build

import (
	"io/fs"
	"syscall"
)

func ownedByUser(fs.FileInfo) bool { return true }

// supported reports whether gavel build runs on this system. build.sh needs
// Bash and Unix process groups, so other systems only compile the package.
const supported = false

const openNoBlock = 0

func ownGroup() *syscall.SysProcAttr { return nil }

func killGroup(int) {}

func searchable(string) bool { return true }

func writable(string) bool { return true }

func readable(string) bool { return true }

func unlink(string) error { return syscall.ENOTSUP }
