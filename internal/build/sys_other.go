//go:build !unix

package build

import "syscall"

// supported reports whether gavel build runs on this system. build.sh needs
// Bash and Unix process groups, so other systems only compile the package.
const supported = false

func ownGroup() *syscall.SysProcAttr { return nil }

func killGroup(int) {}

func searchable(string) bool { return true }
