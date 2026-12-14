package buildtest

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func eachMaster(t *testing.T, check func(*testing.T, string, []byte)) {
	t.Helper()
	for name, master := range map[string]func(*testing.T) []byte{
		"go": masterScript, "rust": rustMaster, "swift": swiftMaster, "doc": docMaster,
	} {
		t.Run(name, func(t *testing.T) { check(t, name, master(t)) })
	}
}

func TestSharedMasterSections(t *testing.T) {
	base := rustMaster(t)
	if !bytes.Equal(masterScript(t), mustRead(t, "../build.sh")) {
		t.Fatal("root script differs from Go master")
	}
	section := func(t *testing.T, script []byte, name string) []byte {
		t.Helper()
		start, end := []byte("# --- "+name), []byte("# --- end "+name+" ---\n")
		if bytes.Count(script, start) != 1 || bytes.Count(script, end) != 1 {
			t.Fatal("missing or duplicate marker", name)
		}
		part, _, ok := bytes.Cut(script[bytes.Index(script, start):], end)
		if !ok || len(part) <= len(start) {
			t.Fatal("empty or reversed section", name)
		}
		return part
	}
	eachMaster(t, func(t *testing.T, stack string, master []byte) {
		for _, name := range []string{"bare identifier scan", "plan.md check", "CHANGELOG checks", "AC cleanup", "release core"} {
			if !bytes.Equal(section(t, base, name), section(t, master, name)) {
				t.Errorf("%s differs from Rust", name)
			}
		}
		if out, err := run(t, t.TempDir(), string(master), "-n"); err != nil {
			t.Fatal(err, out)
		}
	})
}

// The fixture has a prepared row, a local origin, and optionally a prior commit.
func approvalFixture(t *testing.T, stack string, master []byte, state string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	remote := prepareUnbornReleaseFixture(t, dir, "1.2.3", "update")
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), master, 0o755)
	if stack == "go" {
		t.Setenv("PATH", fakeBinDir(t, map[string]string{"go": fakeReleaseGo})+":"+os.Getenv("PATH"))
		t.Setenv("FAKE_GOPATH", t.TempDir())
		t.Setenv("FAKE_VERSION", "1.2.3")
	}
	if stack == "rust" {
		writeBuildFixture(t, filepath.Join(dir, "Cargo.toml"), []byte(strings.Replace(crateManifest, "0.1.0", "1.2.3", 1)), 0o644)
		writeBuildFixture(t, filepath.Join(dir, "src/lib.rs"), []byte("pub fn sample() {}\n"), 0o644)
	}
	switch state {
	case "retry":
		gitFixture(t, dir, "add", "-A")
		gitFixture(t, dir, "commit", "-qm", "update")
	case "existing":
		gitFixture(t, dir, "commit", "--allow-empty", "-qm", "base")
	}
	return dir, remote
}

// Change the repository at the real approval prompt. In automatic mode the
// script prints its answer instead of reading one. Snapshot the index and refs
// after our change, so a refusal cannot hide a commit, stage, tag or rollback.
const approvalHook = `
source ./build.sh
phase=before
state() {
  command git symbolic-ref -q HEAD || echo detached
  command git rev-parse --verify HEAD 2>/dev/null || echo unborn
  command git for-each-ref
  command git ls-files --stage
}
state >"$saved"
approve() {
  phase=after
  case "$action" in
    branch) command git checkout -qb draft ;;
    default) command git symbolic-ref refs/remotes/origin/HEAD refs/remotes/origin/stable ;;
    both) command git checkout -qb draft && command git symbolic-ref refs/remotes/origin/HEAD refs/remotes/origin/draft ;;
    detach) command git checkout -q --detach ;;
    commit) command git commit --allow-empty -qm concurrent ;;
  esac || exit 91
  state >"$saved"
}
read() {
  if [[ ${2:-} == answer ]]; then approve; fi
  builtin read "$@"
}
printf() {
  if [[ ${2:-} == 'y (--yes)' ]]; then approve; fi
  builtin printf "$@"
}
git() {
  if [[ "$phase" == "$fail_phase" ]]; then
    case "$fail_read:$*" in
      empty:for-each-ref*' refs/heads/main')
        echo "injected empty listing" >>"$saved.failed"
        return 0 ;;
      missing:for-each-ref*' refs/heads/main')
        echo "injected failure" >>"$saved.failed"
        return 1 ;;
      branch:symbolic-ref*' HEAD'|default:symbolic-ref*' refs/remotes/origin/HEAD'|ref:for-each-ref*' refs/heads/main'|commit:rev-parse*' HEAD^{commit}'|status:status*)
        echo "injected failure" >>"$saved.failed"
        return 128 ;;
    esac
  fi
  command git "$@"
}
main "$@" || rc=$?
state >"$saved.final"
exit "${rc:-0}"
`

func TestReleaseApproval(t *testing.T) {
	eachMaster(t, func(t *testing.T, stack string, master []byte) {
		refuse := func(t *testing.T, state, action, phase, read, reason string, auto bool) {
			t.Helper()
			dir, remote := approvalFixture(t, stack, master, state)
			saved := filepath.Join(t.TempDir(), "state")
			t.Setenv("saved", saved)
			t.Setenv("action", action)
			t.Setenv("fail_phase", phase)
			t.Setenv("fail_read", read)
			args := []string{"-c", approvalHook, "fixture", "v1.2.3", "update", "--tree=" + preparedTree(t, dir)}
			if auto {
				args = append(args, "--yes")
			}
			before := pathSnapshot(t, dir, ".git")
			out, err := run(t, dir, "y\n", args...)
			if err == nil || !strings.Contains(out, reason) || strings.Contains(out, "running: git add") ||
				!bytes.Equal(mustRead(t, saved), mustRead(t, saved+".final")) || before != pathSnapshot(t, dir, ".git") || remoteRefs(t, remote) != "" {
				t.Fatalf("want %q before any mutation, got %v\n%s", reason, err, out)
			}
			if read != "" && (len(mustRead(t, saved+".failed")) == 0 || strings.Contains(out, "Proceed with release?") != (phase == "after")) {
				t.Fatal("read error at wrong phase", out)
			}
		}
		for _, tc := range []struct{ name, state, action, reason string }{
			{"branch", "existing", "branch", "not the release branch"},
			{"automatic", "existing", "branch", "not the release branch"},
			{"default", "existing", "default", "not the release branch"},
			{"both", "existing", "both", "branch changed after approval"},
			{"detach", "existing", "detach", "HEAD is detached"},
			{"commit", "existing", "commit", "HEAD changed after approval"},
			{"first", "unborn", "commit", "HEAD changed after approval"},
			{"retry", "retry", "branch", "not the release branch"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				refuse(t, tc.state, tc.action, "", "", tc.reason, tc.name == "automatic")
			})
		}
		for _, state := range []string{"existing", "unborn"} {
			for _, phase := range []string{"before", "after"} {
				for _, read := range []string{"branch", "default", "ref", "missing", "commit", "empty"} {
					if state == "unborn" && read == "empty" {
						continue
					}
					t.Run(state+"/"+phase+"/"+read, func(t *testing.T) {
						refuse(t, state, "", phase, read, "release: cannot read", false)
					})
				}
			}
		}
		t.Run("retry status", func(t *testing.T) {
			refuse(t, "retry", "", "after", "status", "release: cannot read", false)
		})
		t.Run("candidate uses checked commit", func(t *testing.T) {
			dir, _ := approvalFixture(t, stack, master, "existing")
			trace := filepath.Join(t.TempDir(), "trace")
			head := revParse(t, dir, "HEAD")
			out, err := run(t, dir, "", "-c", `source ./build.sh
trace=$1
shift
git() {
  if [[ $1 == read-tree ]]; then echo "$2" >>"$trace"; fi
  if [[ "$*" == "rev-parse -q --verify refs/heads/main" ]]; then
    echo "redundant lookup" >>"$trace"
    return 128
  fi
  command git "$@"
}
main "$@"`, "_", trace, "v1.2.3", "update", "--tree="+preparedTree(t, dir), "--yes")
			if err != nil || string(mustRead(t, trace)) != head+"\n"+head+"\n" {
				t.Fatal(err, out)
			}
		})
		t.Run("commit status", func(t *testing.T) {
			dir, remote := approvalFixture(t, stack, master, "existing")
			out, err := run(t, dir, "", "-c", `source ./build.sh
git() {
  if [[ $1 == status && $(command git log -1 --format=%s) == update ]]; then return 128; fi
  command git "$@"
}
main "$@"`, "_", "v1.2.3", "update", "--tree="+preparedTree(t, dir), "--yes")
			if err == nil || !strings.Contains(out, "cannot read") || !strings.Contains(out, "git reset --soft") ||
				len(gitFixtureOutput(t, dir, "tag", "--list")) != 0 || remoteRefs(t, remote) != "" {
				t.Fatal(err, out)
			}
		})
		for _, state := range []string{"existing", "unborn", "retry"} {
			t.Run("success/"+state, func(t *testing.T) {
				dir, remote := approvalFixture(t, stack, master, state)
				branch, prior := "main", ""
				if state == "existing" {
					branch = "stable"
					gitFixture(t, dir, "checkout", "-qb", branch)
					gitFixture(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/"+branch)
				}
				if state == "retry" {
					prior = revParse(t, dir, "HEAD")
				}
				docRun(t, dir, true, "v1.2.3", "update", "--tree="+preparedTree(t, dir), "--yes")
				head := revParse(t, dir, "HEAD")
				if prior != "" && prior != head || revParse(t, remote, "refs/heads/"+branch) != head || revParse(t, remote, "v1.2.3^{commit}") != head {
					t.Fatal("wrong release commit or push")
				}
			})
		}
	})
}

func prepProject(t *testing.T, stack string) string {
	t.Helper()
	switch stack {
	case "go":
		return writeGoPrepFixtureWithPlan(t, goPrepPlanHead)
	case "rust":
		return fakeRust(t, "lib")
	case "swift":
		return fakeSwift(t, "lib")
	default:
		return docFixture(t)
	}
}

// checkInvalidMessages requires a message error before any later check, such
// as matching the tree from prep, can reject the command for another reason.
func checkInvalidMessages(t *testing.T, dir, tag string, extraPrepFlags ...string) {
	t.Helper()
	for _, tc := range []struct{ message, reason string }{
		{"", "be non-empty"},
		{"a|b", "fit one Markdown table cell and cannot contain |"},
		{"a\r", "be one line"},
		{"\nb", "be one line"},
		{strings.Repeat("x", 79) + "é", "be 80 bytes or fewer (got 81)"},
	} {
		check := func(stage string, args ...string) {
			t.Helper()
			out, err := run(t, dir, "", append([]string{"./build.sh"}, args...)...)
			if err == nil || !strings.Contains(out, stage+": message must "+tc.reason) {
				t.Fatalf("expected message error for %q: %v\n%s", args, err, out)
			}
		}
		check("prep", "prep", tag, tc.message)
		for _, flag := range append([]string{"-n"}, extraPrepFlags...) {
			check("prep", "prep", flag, tag, tc.message)
		}
		check("release", tag, tc.message, "--tree=wrong", "-y")
	}
}

// TestReleaseMessageBytes follows the command printed by prep through the
// actual commit, tag and push. Only the toolchains and remotes are local fakes.
func TestReleaseMessageBytes(t *testing.T) {
	eachMaster(t, func(t *testing.T, stack string, _ []byte) {
		for _, tc := range []struct{ name, message string }{
			{"spaces", "Publish the guide  "},
			{"strip", "#123 Publish the guide\t"},
			{"limit", strings.Repeat("x", 76) + "'é "},
			{"retry", "Retry the guide  "},
			{"short commit", "Retry the guide  "},
		} {
			t.Run(tc.name, func(t *testing.T) {
				dir := prepProject(t, stack)
				remote := docOrigin(t, dir)
				msg, tag := tc.message, "v1.2.3"
				if tc.name == "strip" {
					gitFixture(t, dir, "config", "commit.cleanup", "strip")
					if stack == "doc" {
						tag = "v26.12.14a"
					}
				}
				if tc.name == "limit" && len(msg) != 80 {
					t.Fatalf("fixture is %d bytes", len(msg))
				}
				out := docRun(t, dir, true, "prep", tag, msg)
				cmd := releaseCommand(t, out)
				row := "| Unreleased | |\n| " + tag[1:] + " | " + msg + " |\n"
				if len(cmd) != 3 || cmd[0] != tag || cmd[1] != msg || cmd[2] != "--tree="+preparedTree(t, dir) ||
					!strings.Contains(string(mustRead(t, filepath.Join(dir, "CHANGELOG.md"))), row) {
					t.Fatalf("prep changed the message: %q\n%s", cmd, out)
				}
				if stack == "go" {
					t.Setenv("PATH", fakeBinDir(t, map[string]string{"go": fakeReleaseGo})+":"+os.Getenv("PATH"))
					t.Setenv("FAKE_GOPATH", t.TempDir())
					t.Setenv("FAKE_VERSION", tag[1:])
				}
				base := revParse(t, dir, "HEAD")
				cmd = append(cmd, "--yes")
				if tc.name == "short commit" {
					// Keep the prepared row intact so the retry reaches the HEAD check.
					gitFixture(t, dir, "add", "-A")
					gitFixture(t, dir, "commit", "--cleanup=verbatim", "-m", strings.TrimSuffix(msg, " "))
					head := revParse(t, dir, "HEAD")
					out := docRun(t, dir, false, cmd...)
					if !strings.Contains(out, "full HEAD commit message differs") || revParse(t, dir, "HEAD") != head ||
						len(gitFixtureOutput(t, dir, "tag", "--list")) != 0 || remoteRefs(t, remote) != "" {
						t.Fatal("did not refuse the short HEAD message cleanly", out)
					}
					return
				}
				retry := ""
				if tc.name == "retry" {
					const stop = `source ./build.sh
_release_stack_tag() { echo 'stop before tag' >&2; return 73; }
main "$@"`
					out, err := run(t, dir, "", append([]string{"-c", stop, "_"}, cmd...)...)
					retry = revParse(t, dir, "HEAD")
					if err == nil || !strings.Contains(out, "stop before tag") || retry == base {
						t.Fatalf("did not reach tag step: %v\n%s", err, out)
					}
					docRun(t, dir, false, tag, strings.TrimSuffix(msg, " "), cmd[2], "--yes")
					if revParse(t, dir, "HEAD") != retry || len(gitFixtureOutput(t, dir, "tag", "--list")) != 0 || remoteRefs(t, remote) != "" {
						t.Fatal("wrong message changed the commit, tagged or pushed")
					}
				}
				out = docRun(t, dir, true, cmd...)
				if retry == "" && !strings.Contains(approvalView(t, out), "git commit --cleanup=verbatim -m "+strconv.Quote(msg)) {
					t.Fatal("wrong commit preview", out)
				}
				head := revParse(t, dir, "HEAD")
				if head == base || (retry != "" && head != retry) || revParse(t, remote, "refs/heads/main") != head ||
					revParse(t, remote, tag+"^{commit}") != head || "--tree="+revParse(t, remote, head+"^{tree}") != cmd[2] {
					t.Fatal("wrong commit, tree, tag or branch", out)
				}
				if got := objectMessage(t, remote, "commit", head); got != msg+"\n" {
					t.Fatalf("commit body %q, want %q", got, msg+"\n")
				}
				if stack == "doc" {
					if got := objectMessage(t, remote, "tag", tag); got != msg {
						t.Fatalf("tag body %q, want %q", got, msg)
					}
				}
			})
		}
	})
}

func TestHeadDetection(t *testing.T) {
	eachMaster(t, func(t *testing.T, stack string, master []byte) {
		for _, fault := range []string{"empty", "empty-and-error", "empty-and-quiet-error"} {
			t.Run(fault, func(t *testing.T) {
				dir := prepProject(t, stack)
				appendFixtureLine(t, filepath.Join(dir, ".gitignore"), "CHANGELOG.md")
				appendFixtureLine(t, filepath.Join(dir, "CHANGELOG.md"), "| 0.8.0 | local edit |")
				before := pathSnapshot(t, dir, ".git")
				out, err := run(t, dir, "", "-c", `source ./build.sh
fault=$1
git() {
  if [[ $1 == for-each-ref ]]; then return 0; fi
  if [[ $1 == rev-parse && ${!#} == 'HEAD^{commit}' ]]; then
    case "$fault" in
      empty-and-error) return 128 ;;
      empty-and-quiet-error) return 1 ;;
    esac
  fi
  command git "$@"
}
main prep v1.2.3 update`, "_", fault)
				if err == nil || !strings.Contains(out, "prep: cannot read HEAD") || strings.Contains(out, "it overwrites them") || before != pathSnapshot(t, dir, ".git") {
					t.Fatal(err, out)
				}
			})
		}
		for _, tc := range []struct {
			name, state, lookup string
			accept              bool
		}{
			{"broken", "broken", "", false},
			{"ref read error", "unborn", "1", false},
			{"older Git first", "unborn", "129", true},
			{"older Git broken", "broken", "129", false},
			{"older Git existing", "existing", "129", false},
			{"older Git packed", "packed", "129", false},
			{"older Git inaccessible parent", "blocked", "129", false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				state := tc.state
				if state == "packed" || state == "blocked" {
					state = "existing"
				}
				dir, _ := approvalFixture(t, stack, master, state)
				heads := filepath.Join(dir, ".git/refs/heads")
				ref := filepath.Join(heads, "main")
				switch tc.state {
				case "broken":
					writeBuildFixture(t, ref, []byte("broken\n"), 0o644)
				case "packed":
					gitFixture(t, dir, "pack-refs", "--all")
					if _, err := os.Lstat(ref); !os.IsNotExist(err) {
						t.Fatal("branch still has a loose ref", err)
					}
				case "blocked":
					if err := os.Chmod(heads, 0o600); err != nil {
						t.Fatal(err)
					}
					t.Cleanup(func() {
						if err := os.Chmod(heads, 0o700); err != nil {
							t.Error(err)
						}
					})
				}
				out, err := run(t, dir, "", "-c", `source ./build.sh
_color_init
lookup=$1
state=$2
git() {
  if [[ -n $lookup ]]; then
    if [[ $1 == symbolic-ref && ${!#} == HEAD ]]; then echo refs/heads/main; return 0; fi
    if [[ $1 == show-ref && $2 == --exists ]]; then return "$lookup"; fi
    if [[ $state == blocked && $1 == show-ref && $2 == --verify ]]; then return 1; fi
    if [[ $1 == for-each-ref ]]; then return 0; fi
    if [[ $1 == rev-parse && ${!#} == 'HEAD^{commit}' ]]; then return 1; fi
  fi
  command git "$@"
}
_checked_head prep branch_name tip && [[ -z $tip ]]`, "_", tc.lookup, tc.state)
				if (err == nil) != tc.accept || !tc.accept && !strings.Contains(out, "prep: cannot read") {
					t.Fatal(err, out)
				}
			})
		}
		t.Run("trace", func(t *testing.T) {
			dir := prepProject(t, stack)
			t.Setenv("GIT_TRACE", "1")
			docRun(t, dir, true, "prep", "-n", "v1.2.3", "update")
		})
		t.Run("first prep", func(t *testing.T) {
			dir := prepProject(t, stack)
			gitFixture(t, dir, "checkout", "--orphan", "first", "-q")
			gitFixture(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/first")
			out := docRun(t, dir, true, "prep", "v1.2.3", "update")
			if !strings.Contains(out, "--tree="+preparedTree(t, dir)) {
				t.Fatal(out)
			}
		})
		for _, state := range []string{"existing", "unborn"} {
			t.Run("release tracing/"+state, func(t *testing.T) {
				dir, remote := approvalFixture(t, stack, master, state)
				tree := preparedTree(t, dir)
				out, err := run(t, dir, "", "-c", `GIT_TRACE=1 ./build.sh v1.2.3 update "--tree=$1" --yes`, "_", tree)
				if err != nil || revParse(t, remote, "v1.2.3^{tree}") != tree {
					t.Fatal(err, out)
				}
			})
		}
	})
}

func TestPrepSnapshot(t *testing.T) {
	eachMaster(t, func(t *testing.T, stack string, _ []byte) {
		t.Run("branch read", func(t *testing.T) {
			dir := prepProject(t, stack)
			out, err := run(t, dir, "", "-c", `source ./build.sh
git() {
  if [[ $1 == symbolic-ref && ${!#} == HEAD ]]; then return 128; fi
  command git "$@"
}
main prep -n v1.2.3 update`)
			if err == nil || !strings.Contains(out, "cannot read the current branch") {
				t.Fatal(err, out)
			}
		})
		t.Run("tracked but ignored", func(t *testing.T) {
			dir := prepProject(t, stack)
			appendFixtureLine(t, filepath.Join(dir, ".gitignore"), "CHANGELOG.md")
			appendFixtureLine(t, filepath.Join(dir, "CHANGELOG.md"), "| 0.8.0 | local edit |")
			before := pathSnapshot(t, dir, ".git")
			out, err := run(t, dir, "", "-c", `source ./build.sh
git() {
  case "$*" in
    rev-parse*' HEAD^{commit}'|"rev-parse -q --verify refs/heads/main") return 128 ;;
  esac
  command git "$@"
}
main prep v1.2.3 update`)
			if err == nil || !strings.Contains(out, "prep: cannot read HEAD") || strings.Contains(out, "it overwrites them") || before != pathSnapshot(t, dir, ".git") {
				t.Fatal(err, out)
			}
		})
		t.Run("one branch read", func(t *testing.T) {
			dir := prepProject(t, stack)
			trace := filepath.Join(t.TempDir(), "trace")
			head := revParse(t, dir, "HEAD")
			out, err := run(t, dir, "", "-c", `source ./build.sh
trace=$1
git() {
  if [[ $1 == symbolic-ref && ${!#} == HEAD ]]; then
    if [[ -e $trace ]]; then echo duplicate >>"$trace"; return 128; fi
    echo branch >>"$trace"
  fi
  if [[ $1 == read-tree ]]; then echo "$2" >>"$trace"; fi
  command git "$@"
}
main prep v1.2.3 update`, "_", trace)
			if err != nil || string(mustRead(t, trace)) != "branch\n"+head+"\n"+head+"\n" {
				t.Fatal(err, out)
			}
		})
	})
}

func TestPrepLinkedChangelog(t *testing.T) {
	eachMaster(t, func(t *testing.T, stack string, _ []byte) {
		for _, kind := range []string{"tracked", "external", "dangling"} {
			t.Run(kind, func(t *testing.T) {
				dir := prepProject(t, stack)
				target := filepath.Join(t.TempDir(), "changes.md")
				if kind == "tracked" {
					target = filepath.Join(dir, "changes.md")
				}
				log := filepath.Join(dir, "CHANGELOG.md")
				if kind != "dangling" {
					writeBuildFixture(t, target, mustRead(t, log), 0o644)
				}
				if err := os.Remove(log); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(target, log); err != nil {
					t.Fatal(err)
				}
				gitFixture(t, dir, "add", "-A")
				gitFixture(t, dir, "commit", "-qm", "link")
				trace := filepath.Join(t.TempDir(), "trace")
				t.Setenv("CHECK_TRACE", trace)
				tools := map[string]string{}
				for _, name := range []string{"mktemp", "go", "cargo", "swift"} {
					tools[name] = "#!/bin/sh\necho \"$0\" >>\"$CHECK_TRACE\"\nexit 91\n"
				}
				t.Setenv("PATH", fakeBinDir(t, tools)+":"+os.Getenv("PATH"))
				before := pathSnapshot(t, dir)
				outside := pathSnapshot(t, filepath.Dir(target))
				flags := []string{"", "-n", "--dry-run"}
				if stack == "rust" {
					flags = append(flags, "-v", "--verbose", "-t test", "--validation-token test")
				}
				if stack == "swift" {
					flags = append(flags, "-B", "--no-build")
				}
				for _, flag := range flags {
					args := []string{"prep"}
					args = append(args, strings.Fields(flag)...)
					out := docRun(t, dir, false, append(args, "v1.2.3", "update")...)
					if _, err := os.Stat(trace); !os.IsNotExist(err) || !strings.Contains(out, "CHANGELOG.md") ||
						!strings.Contains(out, "symbolic link") || before != pathSnapshot(t, dir) || outside != pathSnapshot(t, filepath.Dir(target)) {
						t.Fatalf("prep %s did not refuse the link before writes: %s", flag, out)
					}
				}
			})
		}
		t.Run("substitution", func(t *testing.T) {
			dir := prepProject(t, stack)
			target := filepath.Join(t.TempDir(), "changes.md")
			data := mustRead(t, filepath.Join(dir, "CHANGELOG.md"))
			writeBuildFixture(t, target, data, 0o644)
			out, err := run(t, dir, "", "-c", `source ./build.sh
git() {
  if [[ $1 == write-tree && ! -L CHANGELOG.md ]]; then
    ln -sf "$target" CHANGELOG.md || exit 90
  fi
  command git "$@"
}
target=$1
main prep v1.2.3 update`, "_", target)
			if err == nil || !strings.Contains(out, "symbolic link") || !strings.Contains(out, "git --literal-pathspecs restore") || !bytes.Equal(data, mustRead(t, target)) {
				t.Fatal(err, out)
			}
		})
	})
}

func TestPrepExactPaths(t *testing.T) {
	eachMaster(t, func(t *testing.T, stack string, _ []byte) {
		for _, change := range []string{"lock", "rename", "extra"} {
			t.Run("actual-prep-"+change, func(t *testing.T) {
				dir := prepProject(t, stack)
				writeBuildFixture(t, filepath.Join(dir, "original"), []byte("content\n"), 0o644)
				gitFixture(t, dir, "add", "original")
				gitFixture(t, dir, "commit", "-qm", "before rename")
				gitFixture(t, dir, "config", "diff.renames", "true")
				out, err := run(t, dir, "", "-c", `source ./build.sh
change=$1
git() {
  if [[ $1 == add && ${GIT_INDEX_FILE:-} == */after.index ]]; then
    case "$change" in
      rename) mv original Cargo.lock ;;
      lock) echo added > Cargo.lock ;;
      extra) echo added > extra ;;
    esac || exit 90
  fi
  command git "$@"
}
main prep v1.2.3 update`, "_", change)
				pass := stack == "rust" && change == "lock"
				if (err == nil) != pass || !pass && !strings.Contains(out, "resulting paths differ") ||
					pass != strings.Contains(out, "Run below to release") {
					t.Fatal(err, out)
				}
			})
		}
		for _, quote := range []string{"true", "false"} {
			t.Run("quote-"+quote, func(t *testing.T) {
				dir := prepProject(t, stack)
				gitFixture(t, dir, "config", "core.quotePath", quote)
				ac := filepath.Join(dir, "gavel/ac3-café.md")
				keep := filepath.Join(dir, "gavel/ac4-other.md")
				writeBuildFixture(t, ac, []byte("selected\n"), 0o644)
				writeBuildFixture(t, keep, []byte("other\n"), 0o644)
				out := docRun(t, dir, true, "prep", "v1.2.3", "update AC3")
				row := "| Unreleased | |\n| 1.2.3 | update AC3 |\n"
				if _, err := os.Stat(ac); !os.IsNotExist(err) || string(mustRead(t, keep)) != "other\n" ||
					!strings.Contains(string(mustRead(t, filepath.Join(dir, "CHANGELOG.md"))), row) ||
					!strings.Contains(out, "--tree="+preparedTree(t, dir)) {
					t.Fatal(out)
				}
			})
		}
		t.Run("diff failure", func(t *testing.T) {
			dir := prepProject(t, stack)
			ac := filepath.Join(dir, "gavel/ac3-café.md")
			writeBuildFixture(t, ac, []byte("selected\n"), 0o644)
			before := pathSnapshot(t, dir, ".git")
			out, err := run(t, dir, "", "-c", `source ./build.sh
git() {
  command git "$@" || return $?
  if [[ $1 == diff && " $* " == *" --name-only "* ]]; then return 92; fi
}
main prep v1.2.3 'update AC3'`)
			_, hint, found := strings.Cut(out, "it overwrites them:\n")
			if err == nil || !found || !strings.Contains(out, "compare planned and resulting trees failed") || strings.Contains(out, "Run below to release") {
				t.Fatal(err, out)
			}
			if got, err := run(t, dir, "", "-ec", hint); err != nil || before != pathSnapshot(t, dir, ".git") {
				t.Fatal(err, got, out)
			}
		})
		for _, tc := range []struct{ name, required, change string }{
			{"literal", "a space\nb\"quote\nc\\slash", `touch 'a space' 'b"quote' 'c\slash'`},
			{"case", "ONE", "touch one"},
			{"lock-case", "one", "touch one cargo.lock"},
			{"newline", "one\ntwo", `touch $'one\ntwo'`},
			{"missing", "one\ntwo", "touch one"},
			{"extra", "one", "touch one two"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				dir := prepProject(t, stack)
				before := preparedTree(t, dir)
				if out, err := run(t, dir, "", "-ec", tc.change); err != nil {
					t.Fatal(err, out)
				}
				optional := ""
				if stack == "rust" {
					optional = "Cargo.lock"
				}
				out, err := run(t, dir, "", "-c", `source ./build.sh
shopt -s nocasematch
_prep_owned_dir=$1
shift
_prep_check_planned_paths "$@"`, "_", t.TempDir(), before, preparedTree(t, dir), tc.required, optional)
				pass := tc.name == "literal"
				if (err == nil) != pass || !pass && !strings.Contains(out, "resulting paths differ") {
					t.Fatal(err, out)
				}
			})
		}
	})
}
