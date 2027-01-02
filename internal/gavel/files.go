package gavel

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"go/version"
	"io/fs"
	"path"
	"regexp"
	"runtime/debug"
	"strings"

	"github.com/queone/gavel/canon"
)

//go:embed releases/index.json
var index []byte

type hashes map[string]string
type catalog map[string]hashes

const contract = "AGENTS.md"
const registry = "gavel/children.txt"
const currentFolder = "gavel"

// firstRead is the first release with the guides in gavel/. Update refuses
// an AGENTS.md that names an earlier one.
const firstRead = "v0.16.0"

const guide = "gavel/children.md"
const script = "build.sh"
const child = "child/AGENTS.md"

var shared = []string{contract, "gavel/build-release.md", "gavel/development-guidelines.md", "gavel/ac-template.md"}

// backlogStarter is the starter that a root with the former plan.md skips.
// oldBacklogStarter is its name in releases before the rename.
const (
	backlogStarter    = "starters/backlog.md"
	oldBacklogStarter = "starters/plan.md"
)

var starters = []string{"starters/README.md", "starters/backlog.md", "starters/CHANGELOG.md", "starters/arch.md"}
var versionLine = regexp.MustCompile("(?m)^`gavel` (v[0-9]+[.][0-9]+[.][0-9]+) owns ")

// doc is the stack of a documentation-only repository. It has its own
// agreement, one guide and no child files.
const doc = "doc"
const docGuide = "gavel/editing-guidelines.md"

var docShared = []string{contract, docGuide, "gavel/ac-template.md"}
var docStarters = []string{"starters/README.md", "starters/backlog.md", "starters/CHANGELOG.md"}

var stacks = []string{"go", "rust", "swift", doc}

// firstRelease names the release that first shipped a stack's build script.
var firstRelease = map[string]string{"swift": "v0.19.0", doc: "v0.20.0"}

// owned lists the shared files of a stack, the agreement first.
func owned(stack string) []string {
	if stack == doc {
		return docShared
	}
	return shared
}

func initial(stack string) []string {
	if stack == doc {
		return docStarters
	}
	return starters
}

func source(stack, name string) string {
	if stack == doc {
		switch name {
		case docShared[2]:
			return name
		case ".gitignore":
			return doc + "/starters/" + name
		}
		return doc + "/" + name
	}
	if name == script || name == ".gitignore" || (stack != "go" && (name == shared[1] || name == shared[2])) {
		return "stacks/" + stack + "/" + name
	}
	return name
}

// render reads a release's file name. A release with one build.sh at its
// root, from v0.48.0, serves it for every stack's script key.
func render(files fs.FS, name, version string) (string, error) {
	b, err := fs.ReadFile(files, name)
	if errors.Is(err, fs.ErrNotExist) && path.Base(name) == script {
		b, err = fs.ReadFile(files, script)
	}
	s := string(b)
	if name == contract || name == doc+"/"+contract {
		s = strings.Replace(s, "vX.Y.Z", version, 1)
	}
	return s, err
}

// split separates the first exact boundary and everything following it.
func split(name, s string) (string, string, error) {
	var heading string
	for _, stack := range stacks {
		name = strings.TrimPrefix(name, "stacks/"+stack+"/")
	}
	switch strings.TrimPrefix(name, doc+"/") {
	case contract:
		heading = "## Project Rules"
	case shared[1], shared[2], docGuide:
		heading = "## Project Practices"
	default:
		return s, "", nil
	}
	for i, line := 0, s; ; {
		part, rest, next := strings.Cut(line, "\n")
		if part == heading {
			return s[:i], s[i:], nil
		}
		if !next {
			return "", "", fmt.Errorf("missing %s", heading)
		}
		i += len(part) + 1
		line = rest
	}
}

func hash(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }

func fingerprints(files fs.FS, version string) (hashes, error) {
	result := hashes{}
	for _, stack := range stacks {
		if _, err := fs.Stat(files, source(stack, script)); err != nil && firstRelease[stack] != "" && versionBefore(version, firstRelease[stack]) {
			continue
		}
		names := []string{script, ".gitignore"}
		if stack != doc {
			names = append(names, guide, child)
		}
		names = append(names, owned(stack)...)
		for _, name := range initial(stack) {
			// A release before the rename holds the backlog starter as plan.md.
			if name == backlogStarter {
				if _, err := fs.Stat(files, source(stack, name)); err != nil {
					name = oldBacklogStarter
				}
			}
			names = append(names, name)
		}
		for _, name := range names {
			key := source(stack, name)
			s, err := render(files, key, version)
			if err != nil {
				return nil, err
			}
			prefix, _, err := split(key, s)
			if err != nil {
				return nil, err
			}
			result[key] = hash(prefix)
			if prefix != s {
				result[key+"#init"] = hash(s)
			}
		}
	}
	return result, nil
}

func versionBefore(a, b string) bool { return version.Compare("go"+a[1:], "go"+b[1:]) < 0 }

func releases() catalog {
	var c catalog
	if err := json.Unmarshal(index, &c); err != nil {
		panic(err)
	}
	return c
}

// Indexed reports whether the embedded index holds fingerprints for version.
// It reads only the index, so it neither hashes the canon nor needs a checkout.
func Indexed(version string) bool { return len(releases()[version]) > 0 }

// Label returns version with "+dirty" when Go's build info says the binary
// came from a checkout with uncommitted changes. It is for display only:
// every version gavel compares or writes stays plain.
func Label(version string) string {
	info, ok := debug.ReadBuildInfo()
	return labelFrom(version, info, ok)
}

func labelFrom(version string, info *debug.BuildInfo, ok bool) string {
	if ok && info != nil {
		for _, s := range info.Settings {
			if s.Key == "vcs.modified" && s.Value == "true" {
				return version + "+dirty"
			}
		}
	}
	return version
}

func installedVersion(prefix string) string {
	if m := versionLine.FindStringSubmatch(prefix); m != nil {
		return m[1]
	}
	return ""
}

var masters fs.FS = canon.Files
