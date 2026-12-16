//go:build unix

package build

import "syscall"

// supported reports whether gavel build runs on this system.
const supported = true

// ownGroup makes a command the leader of a new process group.
func ownGroup() *syscall.SysProcAttr { return &syscall.SysProcAttr{Setpgid: true} }

// killGroup kills the process group that leader leads.
func killGroup(leader int) { _ = syscall.Kill(-leader, syscall.SIGKILL) }

// searchable reports whether the process may execute the file or search the
// folder at path.
func searchable(path string) bool { return syscall.Access(path, 1) == nil }
