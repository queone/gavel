package build

import (
	"fmt"
	"os"
)

const checkScript = "gavel/check.sh"

// projectCheck distinguishes a missing script from a link with no target.
func (b *builder) projectCheck() (bool, error) {
	path := b.at(checkScript)
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err == nil && info.Mode()&os.ModeSymlink != 0 {
		info, err = os.Stat(path)
	}
	switch {
	case err != nil:
		return false, fmt.Errorf("build: cannot inspect %s: %w", checkScript, err)
	case !info.Mode().IsRegular():
		return false, fmt.Errorf("build: %s must be a regular file", checkScript)
	case info.Mode()&0o111 == 0:
		return false, fmt.Errorf("build: %s has no execute bit; run chmod +x %s", checkScript, checkScript)
	case !searchable(path):
		return false, fmt.Errorf("build: current user cannot execute %s", checkScript)
	}
	return true, nil
}

// runProjectCheck keeps the system error for a failed start or a signal.
func (b *builder) runProjectCheck(mode string) error {
	b.step("==> Run project checks")
	line := checkScript + " " + mode
	fmt.Fprintf(b.stdout, "    %s\n", b.grn3(line))
	cmd := b.command(checkScript, mode)
	cmd.Stdout, cmd.Stderr = b.stdout, b.stderr
	if err := b.run(cmd); err != nil {
		return fmt.Errorf("%s failed: %w", line, err)
	}
	return nil
}
