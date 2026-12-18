package build

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
)

// builder holds one build's folder, output, environment and the paths and
// processes it owns, so a signal can stop them and clean up.
type builder struct {
	dir            string
	stdout, stderr io.Writer
	env            []string
	color          bool
	worktree       bool
	stack          string                      // go, rust, swift or doc, from the launcher
	rename         func(from, to string) error // os.Rename; a test can make it fail
	stdin          io.Reader                   // the release prompt's input, os.Stdin
	approved       func()                      // a test hook that runs after release approval
	callerLocks    string                      // the caller's GIT_OPTIONAL_LOCKS entry, which the release keeps

	mu    sync.Mutex
	owned string // the build's own temporary folder
	// cargoDir is Rust prep's Cargo target, which a signal removes first.
	cargoDir string
	temps    []string  // install staging files
	probe    string    // a sandbox cache probe or Swift name-collision probe folder
	current  *exec.Cmd // the running child, if any
	// arrived receives the signals of trapSignalsAfterChild, which the
	// release uses; pending holds one until the running child ends.
	arrived chan os.Signal
	wake    chan os.Signal
	pending os.Signal
	// signalNote prints what a signal must report before the build exits,
	// as prep's restore command after its first write.
	signalNote func()
	group      int // the version probe's process group, if any
	// installed lists the Swift products installed so far, which a failure
	// or a signal during install reports.
	installed []string
	// declared lists the versions the project declares, which the Next: line
	// reads: the Swift products' versions, or the one in Cargo.toml.
	declared []string

	// check reports a runnable gavel/check.sh. checkBin is this run's copies
	// of the built utilities, inside owned, and checkCache a Go cache for the
	// script's calls in the Codex sandbox.
	check      bool
	checkBin   string
	checkCache string
	now        func() time.Time // time.Now; a test can set the clock
	started    time.Time        // when main began, for the whole run's time
	// The children's build time, how many started, and whether one failed.
	childTime   time.Duration
	childBuilds int
	childFailed bool
}

func newBuilder(dir string, stdout, stderr io.Writer) *builder {
	b := &builder{dir: dir, stdout: stdout, stderr: stderr, env: os.Environ(), rename: os.Rename, stdin: os.Stdin, now: time.Now}
	for _, entry := range b.env {
		if strings.HasPrefix(entry, "GIT_OPTIONAL_LOCKS=") {
			b.callerLocks = entry
		}
	}
	// Skip optional index refreshes, so an ordinary build writes nothing to Git metadata.
	b.setenv("GIT_OPTIONAL_LOCKS", "0")
	b.color = colorOn(b.getenv, stdout)
	return b
}

// getenv returns key from the build's environment.
func (b *builder) getenv(key string) string {
	for _, entry := range slices.Backward(b.env) {
		if k, v, ok := strings.Cut(entry, "="); ok && k == key {
			return v
		}
	}
	return ""
}

// setenv sets key in the environment of every command the build starts.
func (b *builder) setenv(key, value string) {
	env := b.env[:0:0]
	for _, entry := range b.env {
		if k, _, _ := strings.Cut(entry, "="); k != key {
			env = append(env, entry)
		}
	}
	b.env = append(env, key+"="+value)
}

// dropenv removes key from the environment of every command the build starts.
func (b *builder) dropenv(key string) {
	b.env = slices.DeleteFunc(slices.Clone(b.env), func(entry string) bool {
		k, _, _ := strings.Cut(entry, "=")
		return k == key
	})
}

// with returns the build's environment with the given KEY=value entries.
func (b *builder) with(entries ...string) []string {
	saved := b.env
	for _, entry := range entries {
		k, v, _ := strings.Cut(entry, "=")
		b.setenv(k, v)
	}
	env := b.env
	b.env = saved
	return env
}

// colorOn reports whether the build prints color: color is enabled (NO_COLOR
// unset, TERM not dumb, standard output a terminal, or GAVEL_FORCE_TTY=1)
// and the terminal shows 256 colors.
func colorOn(getenv func(string) string, stdout io.Writer) bool {
	if getenv("NO_COLOR") != "" || getenv("TERM") == "dumb" {
		return false
	}
	if force := getenv("GAVEL_FORCE_TTY"); force != "" {
		if force != "1" {
			return false
		}
	} else if f, ok := stdout.(*os.File); !ok {
		return false
	} else if info, err := f.Stat(); err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	colorterm := getenv("COLORTERM")
	return colorterm == "truecolor" || colorterm == "24bit" || strings.Contains(getenv("TERM"), "256color")
}

func (b *builder) wrap(code, text string) string {
	if !b.color {
		return text
	}
	return "\033[" + code + "m" + text + "\033[0m"
}

func (b *builder) yel7(text string) string { return b.wrap("38;5;227", text) }
func (b *builder) yel5(text string) string { return b.wrap("38;5;220", text) }
func (b *builder) grn3(text string) string { return b.wrap("38;5;34", text) }
func (b *builder) cya4(text string) string { return b.wrap("38;5;44", text) }
func (b *builder) red3(text string) string { return b.wrap("38;5;124", text) }
func (b *builder) whi5(text string) string { return b.wrap("38;5;231", text) }

// bold keeps the attribute across nested color resets.
func (b *builder) bold(text string) string {
	if !b.color {
		return text
	}
	return "\033[1m" + strings.ReplaceAll(text, "\033[0m", "\033[0m\033[1m") + "\033[0m"
}

// run runs cmd as the build's current child, so a signal reaches it.
func (b *builder) run(cmd *exec.Cmd) error {
	if cmd.Err != nil {
		return cmd.Err
	}
	b.mu.Lock()
	// A held signal ends the release before its next child starts.
	b.takeSignalLocked()
	err := cmd.Start()
	if err == nil {
		b.current = cmd
	}
	b.mu.Unlock()
	if err != nil {
		return err
	}
	err = cmd.Wait()
	b.mu.Lock()
	b.current = nil
	b.takeSignalLocked()
	b.mu.Unlock()
	return err
}

// trapSignals makes HUP, INT and TERM stop the build: it stops the version
// probe's group and the running child, removes what the build owns, and
// exits with 128 plus the signal number. The returned function undoes it.
func (b *builder) trapSignals() func() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM)
	done := make(chan struct{})
	go func() {
		select {
		case sig := <-ch:
			b.mu.Lock()
			b.signalExitLocked(sig)
		case <-done:
		}
	}()
	return func() {
		signal.Stop(ch)
		close(done)
	}
}

// trapSignalsAfterChild is trapSignals as the Bash release traps signals:
// Bash runs a trap only after its foreground command ends, so a signal that
// arrives while a child runs waits for the child, and no other child starts.
// A signal is taken from arrived under b.mu, the lock that starts each child,
// so it either arrives before a child starts, and stops it from starting, or
// waits for that child. wake only rouses the goroutine, for a signal that
// arrives while no child runs, as at the prompt. The returned function
// undoes it and ends the release with a signal that arrived before.
func (b *builder) trapSignalsAfterChild() func() {
	arrived := make(chan os.Signal, 1)
	wake := make(chan os.Signal, 1)
	signal.Notify(arrived, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM)
	signal.Notify(wake, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM)
	b.mu.Lock()
	b.arrived, b.wake = arrived, wake
	b.mu.Unlock()
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-wake:
				b.mu.Lock()
				b.takeSignalLocked()
				b.mu.Unlock()
			case <-done:
				return
			}
		}
	}()
	return func() {
		// Clear wake first, so no take notifies it again after it stops.
		b.mu.Lock()
		b.wake = nil
		b.mu.Unlock()
		// Stop delivers each signal that has arrived before it returns. Stop
		// wake first: arrived still takes a signal sent between the two stops.
		signal.Stop(wake)
		signal.Stop(arrived)
		close(done)
		b.mu.Lock()
		b.takeSignalLocked()
		b.arrived = nil
		b.mu.Unlock()
	}
}

// takeSignalLocked holds a signal from trapSignalsAfterChild, and ends the
// build with it once no child runs.
func (b *builder) takeSignalLocked() {
	if b.arrived != nil && b.pending == nil {
		if b.wake != nil {
			// Stop returns only after Go has passed each signal that has reached
			// the process to every channel, arrived too, which stays notified.
			signal.Stop(b.wake)
			signal.Notify(b.wake, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM)
		}
		select {
		case sig := <-b.arrived:
			b.pending = sig
		default:
		}
	}
	if b.pending != nil && b.current == nil {
		b.signalExitLocked(b.pending)
	}
}

// signalExitLocked stops the version probe's group and the running child,
// removes what the build owns, and exits with 128 plus the signal number.
func (b *builder) signalExitLocked(sig os.Signal) {
	if b.signalNote != nil {
		b.signalNote()
	}
	if b.group > 0 {
		killGroup(b.group)
	}
	if b.current != nil && b.current.Process != nil {
		_ = b.current.Process.Signal(sig)
	}
	b.cleanupLocked()
	b.reportInstalledLocked()
	os.Exit(128 + int(sig.(syscall.Signal)))
}

// cleanup removes the install staging files, a sandbox probe and the build's
// own folder. It fails when any of them stays.
func (b *builder) cleanup() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.cleanupLocked()
}

func (b *builder) cleanupLocked() error {
	var failed error
	remove := func(path string, all bool) {
		if path == "" {
			return
		}
		var err error
		if all {
			err = os.RemoveAll(path)
		} else if _, statErr := os.Lstat(path); statErr == nil {
			err = os.Remove(path)
		}
		if err != nil {
			fmt.Fprintf(b.stderr, "build: cleanup failed for owned path %s\n", path)
			failed = fmt.Errorf("")
		}
	}
	// As _cargo_signal does, before the rest of what the build owns.
	if dir := b.cargoDir; b.removeCargoDirLocked() != nil {
		fmt.Fprintln(b.stderr, b.red3(fmt.Sprintf("build: cleanup failed for Cargo target %s; remove it manually", dir)))
		failed = fmt.Errorf("")
	}
	for _, path := range b.temps {
		remove(path, false)
	}
	b.temps = nil
	remove(b.probe, true)
	b.probe = ""
	remove(b.owned, true)
	b.owned, b.checkBin = "", ""
	remove(b.checkCache, true)
	b.checkCache = ""
	return failed
}
