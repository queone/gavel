#!/usr/bin/env bash
# build.sh — canonical SwiftPM build, release-prep, and release tooling.
# Requires Bash 5.0 or later and delegates language work to Swift 6.
if [ "${BASH_VERSINFO[0]}" -lt 5 ]; then
  printf 'build.sh: needs Bash 5.0 or later; this is Bash %s (%s). Install a newer Bash, such as with brew install bash, put it first on PATH, and rerun ./build.sh.\n' "$BASH_VERSION" "$BASH" >&2
  exit 1
fi
set -euo pipefail

_rel_assume_yes=0
_rel_push_branch_args=(push origin HEAD)
_rel_prepared_tree=''
_swift_scratch=''
_repo_root=''
_install_root=''
_install_probe=''
_install_real=''
_sandboxed=0
_swift_bin_path=''
_swift_products=()
_swift_product_versions=()
_swift_stages=()
_swift_stage_products=()
_swift_installed=()
_swift_product_count=0
_swift_stage_count=0
_swift_installed_count=0

_byte_len() { LC_ALL=C printf '%s' "$1" | LC_ALL=C wc -c | tr -d ' '; }

_quote() {
  printf '%s' "$1" | LC_ALL=C awk '
    BEGIN { for (i = 1; i < 256; i++) ord[sprintf("%c", i)] = i; printf "\"" }
    { if (NR > 1) printf "\\n"
      n = length($0)
      for (i = 1; i <= n; i++) {
        c = substr($0, i, 1); b = ord[c]
        if (c == "\\") printf "\\\\"
        else if (c == "\"") printf "\\\""
        else if (b == 7) printf "\\a"
        else if (b == 8) printf "\\b"
        else if (b == 9) printf "\\t"
        else if (b == 10) printf "\\n"
        else if (b == 11) printf "\\v"
        else if (b == 12) printf "\\f"
        else if (b == 13) printf "\\r"
        else if (b < 32 || b == 127) printf "\\x%02x", b
        else printf "%s", c
      }
    }
    END { printf "\"" }
  '
}

_shell_quote() { # $1=single shell argument
  local value="$1"
  value=${value//\'/\'\\\'\'}
  printf "'%s'" "$value"
}

_validate_release_message() { # $1=prefix $2=message
  local prefix="$1" message="$2" mlen
  if [ -z "$message" ]; then
    printf '%s: message must be non-empty\n' "$prefix" >&2
    return 1
  fi
  mlen=$(_byte_len "$message")
  if [ "$mlen" -gt 80 ]; then
    printf '%s: message must be 80 bytes or fewer (got %d)\n' "$prefix" "$mlen" >&2
    return 1
  fi
  case "$message" in
  *'|'*)
    printf '%s: message must fit one Markdown table cell and cannot contain |\n' "$prefix" >&2
    return 1
    ;;
  *$'\n'* | *$'\r'*)
    printf '%s: message must be one line\n' "$prefix" >&2
    return 1
    ;;
  esac
}

# ── color ────────────────────────────────────────────────────────────────────
# A sequence is emitted only when color is both enabled (NO_COLOR unset,
# TERM != dumb, stdout a TTY) and 256-color capable (COLORTERM truecolor/24bit,
# or TERM containing 256color). Computed once. The TTY signal is injectable
# via GAVEL_FORCE_TTY (1/0) for tests, since no PTY is used.
_color_init() {
  _color_on=1
  [ -n "${NO_COLOR:-}" ] && _color_on=0
  [ "${TERM:-}" = "dumb" ] && _color_on=0
  if [ -n "${GAVEL_FORCE_TTY:-}" ]; then
    [ "${GAVEL_FORCE_TTY}" = "1" ] || _color_on=0
  elif [ ! -t 1 ]; then
    _color_on=0
  fi
  _color256=0
  case "${COLORTERM:-}" in truecolor | 24bit) _color256=1 ;; esac
  case "${TERM:-}" in *256color*) _color256=1 ;; esac
  return 0
}

_wrap() {
  if [ "$_color_on" = 1 ] && [ "$_color256" = 1 ]; then
    printf '\033[%sm%s\033[0m' "$1" "$2"
  else
    printf '%s' "$2"
  fi
}

yel7() { _wrap '38;5;227' "$1"; }
yel5() { _wrap '38;5;220' "$1"; }
grn3() { _wrap '38;5;34' "$1"; }
grn5() { _wrap '38;5;46' "$1"; }
gra5() { _wrap '38;5;245' "$1"; }
cya4() { _wrap '38;5;44' "$1"; }
red3() { _wrap '38;5;124' "$1"; }
whi5() { _wrap '38;5;231' "$1"; }

bold() {
  if [ "$_color_on" = 1 ] && [ "$_color256" = 1 ]; then
    local reset bold1
    reset=$(printf '\033[0m')
    bold1=$(printf '\033[1m')
    local s=${1//"$reset"/"$reset$bold1"}
    printf '\033[1m%s\033[0m' "$s"
  else
    printf '%s' "$1"
  fi
}

_failure() {
  printf '%s\n' "$(red3 "$1")" >&2
}

# _fail prints one failure and returns 1, so a caller can chain it with ||.
_fail() {
  _failure "$1"
  return 1
}

_emit_usage_line() {
  local flag="$1" desc="$2" col=$((2 + ${#1})) pad
  if [ "$col" -lt 38 ]; then pad=$(printf '%*s' $((38 - col)) ''); else pad='  '; fi
  printf '  %s%s%s\n' "$flag" "$pad" "$desc"
}

_path_is_within() {
  case "$1/" in "$2/"*) return 0 ;; *) return 1 ;; esac
}

_command_text() {
  local arg out='' rendered
  for arg in "$@"; do
    case "$arg" in
    *[!A-Za-z0-9_./:=+,-]*|'') rendered=$(_quote "$arg") ;;
    *) rendered="$arg" ;;
    esac
    out="${out}${out:+ }${rendered}"
  done
  printf '%s' "$out"
}

_run_swift() {
  local label="$1"
  shift
  printf '    %s\n' "$(yel5 "$(_command_text "$@")")"
  "$@" || {
    local rc=$?
    _fail "build: $label failed; fix the reported SwiftPM error and retry"
    return "$rc"
  }
}

_swift_version() {
  swift --version 2>&1 | awk '
    match($0, /Swift version [0-9]+\.[0-9]+(\.[0-9]+)?/) {
      value=substr($0,RSTART,RLENGTH); sub(/^Swift version /,"",value)
      print value; exit
    }
    match($0, /Swift [0-9]+\.[0-9]+(\.[0-9]+)?/) {
      value=substr($0,RSTART,RLENGTH); sub(/^Swift /,"",value)
      print value; exit
    }'
}

_require_swift() {
  command -v swift >/dev/null 2>&1 ||
    _fail 'build: Swift 6.0 or newer is required; install Swift and retry' ||
    return 1
  local version major
  version=$(_swift_version)
  [ -n "$version" ] ||
    _fail 'build: read Swift version: unrecognized output; install a supported Swift 6 toolchain' ||
    return 1
  major=${version%%.*}
  [ "$major" -ge 6 ] ||
    _fail "build: Swift 6.0 or newer is required; found $version" ||
    return 1
}

_force_resolved_args() {
  if [ -n "${GAVEL_SWIFT_PREP:-}" ] && [ -f Package.resolved ]; then
    printf '%s\n' '--force-resolved-versions'
  fi
}

_require_package() {
  [ -f Package.swift ] ||
    _fail 'build: Package.swift is missing; run from the Swift package root' ||
    return 1
  git rev-parse --is-inside-work-tree >/dev/null 2>&1 ||
    _fail 'build: source discovery requires a Git work tree; initialize Git and retry' ||
    return 1
  local forced='' args=(swift package)
  forced=$(_force_resolved_args)
  if [ -n "$forced" ]; then args+=("$forced"); fi
  if [ "$_sandboxed" -eq 1 ]; then args+=(--disable-sandbox); fi
  "${args[@]}" dump-package >/dev/null 2>&1 ||
    _fail 'build: validate Package.swift: fix its tools-version declaration or manifest syntax' ||
    return 1
}

# _sandbox_mark sets _sandboxed for a build that ./build.sh starts. Codex sets
# CODEX_SANDBOX=seatbelt inside its sandbox on a Mac. Each build that prep
# starts sets GAVEL_SWIFT_PREP and ignores the marker.
_sandbox_mark() {
  _sandboxed=0
  if [ "${CODEX_SANDBOX:-}" = seatbelt ] && [ -z "${GAVEL_SWIFT_PREP:-}" ]; then
    _sandboxed=1
  fi
}

# _sandbox_heading prints the Codex sandbox step heading under the marker.
_sandbox_heading() {
  [ "$_sandboxed" -eq 1 ] || return 0
  printf '\n%s\n' "$(yel7 "==> Codex sandbox: command installs use this build's temporary folder")"
}

# _sandbox_closing prints the closing line after the not updated lines.
_sandbox_closing() {
  [ "$_sandboxed" -eq 1 ] || return 0
  printf '    %s\n' 'Codex sandbox: installed commands were not updated; run ./build.sh outside the sandbox to install.'
}

# _resolve_missing_path prints the physical path that mkdir -p and then pwd -P
# would give for an absolute path, and creates nothing.
_resolve_missing_path() {
  local path="$1" pass ancestor parent out rest part
  for pass in 1 2; do
    ancestor="$path"
    while [ ! -e "$ancestor" ]; do
      parent=$(dirname "$ancestor")
      [ "$parent" != "$ancestor" ] || break
      ancestor="$parent"
    done
    out=$(cd "$ancestor" 2>/dev/null && pwd -P) || return 1
    rest="${path#"$ancestor"}"
    while [ -n "$rest" ]; do
      rest="${rest#/}"
      part="${rest%%/*}"
      if [ "$part" = "$rest" ]; then rest=''; else rest="${rest#*/}"; fi
      case "$part" in
      '' | .) ;;
      ..) out=$(dirname "$out") ;;
      *) out="${out%/}/$part" ;;
      esac
    done
    path="$out"
  done
  printf '%s' "$path"
}

_swift_sources() { git ls-files -co --exclude-standard -z -- Package.swift '*.swift'; }

# _no_package succeeds when the repository adopted gavel before its Swift
# package exists: no Package.swift and no tracked or unignored .swift file.
_no_package() {
  local sources
  [ ! -e Package.swift ] || return 1
  git rev-parse --is-inside-work-tree >/dev/null 2>&1 || return 1
  sources=$(git ls-files -co --exclude-standard -- '*.swift' 2>/dev/null) || return 1
  [ -z "$sources" ]
}

_no_package_notice() {
  printf '\n%s\n' "$(yel7 '==> Skip Swift steps: no Package.swift and no .swift files yet')"
}

_format() {
  local files=() path
  while IFS= read -r -d '' path; do
    case "$path" in .build/* | .git/*) continue ;; esac
    files+=("$path")
  done < <(_swift_sources)
  [ "${#files[@]}" -gt 0 ] ||
    _fail 'build: discover Swift sources: no Package.swift or Swift files found' ||
    return 1
  _run_swift 'Swift formatting' swift format lint --strict "${files[@]}"
}

_cleanup_staging() {
  local path rc=0
  if [ -n "${_install_probe:-}" ]; then
    case "$_install_probe" in
    "$_install_root"/gavel-swift-probe.*)
      rm -rf -- "$_install_probe" 2>/dev/null || rc=1
      ;;
    *) rc=1 ;;
    esac
    [ "$rc" -ne 0 ] || _install_probe=''
  fi
  if [ "$_swift_stage_count" -gt 0 ]; then
    for path in "${_swift_stages[@]}"; do
      [ -n "$path" ] || continue
      case "$path" in
      "$_install_root"/gavel-swift-stage.*)
        rm -f -- "$path" 2>/dev/null || rc=1
        ;;
      *) rc=1 ;;
      esac
    done
  fi
  _swift_stages=()
  _swift_stage_products=()
  _swift_stage_count=0
  return "$rc"
}

_cleanup_scratch() {
  local target="${_swift_scratch:-}" home=''
  [ -n "$target" ] || return 0
  [ -n "${HOME:-}" ] && home=$(cd "$HOME" 2>/dev/null && pwd -P || true)
  case "$target" in / | "$home") return 1 ;; esac
  [ -n "$_repo_root" ] || return 1
  _path_is_within "$target" "$_repo_root" && return 1
  case "$(basename "$target")" in gavel-swift-build.*) ;; *) return 1 ;; esac
  rm -rf -- "$target" || return 1
  _swift_scratch=''
}

_cleanup_all() {
  local rc=0
  _cleanup_staging || rc=1
  _cleanup_scratch || rc=1
  return "$rc"
}

_report_installed() {
  local path
  [ "$_swift_installed_count" -gt 0 ] || return 0
  _failure 'build: executables installed before interruption or failure:'
  for path in "${_swift_installed[@]}"; do
    printf '    %s\n' "$(gra5 "$(_quote "$path")")" >&2
  done
}

_swift_signal() {
  local status="$1" scratch="${_swift_scratch:-}" probe="${_install_probe:-}"
  trap - HUP INT TERM
  if [[ ${_prep_writing:-0} == 1 ]]; then _prep_restore_hint; fi
  if ! _cleanup_all; then
    _failure "build: cleanup failed after signal; remove retained scratch or staging state manually: $(_quote "${scratch:-$probe}")"
  fi
  _report_installed
  exit "$status"
}

_create_scratch() {
  local parent="${TMPDIR:-/tmp}" resolved candidate home=''
  _repo_root=$(pwd -P) ||
    _fail 'build: resolve repository root: check directory access' ||
    return 1
  if ! resolved=$(cd "$parent" 2>/dev/null && pwd -P) ||
     [ ! -w "$resolved" ] ||
     _path_is_within "$resolved" "$_repo_root"; then
    parent=/tmp
    if ! resolved=$(cd "$parent" 2>/dev/null && pwd -P) ||
       [ ! -w "$resolved" ] ||
       _path_is_within "$resolved" "$_repo_root"; then
      _fail 'build: create Swift scratch: set TMPDIR to a writable directory outside the repository'
      return 1
    fi
  fi
  candidate=$(mktemp -d "$resolved/gavel-swift-build.XXXXXX") ||
    _fail 'build: create Swift scratch: mktemp failed; check temporary-directory access' ||
    return 1
  candidate=$(cd "$candidate" 2>/dev/null && pwd -P) || {
    rmdir "$candidate" 2>/dev/null || true
    _fail 'build: resolve Swift scratch: remove the temporary directory manually'
    return 1
  }
  [ -n "${HOME:-}" ] && home=$(cd "$HOME" 2>/dev/null && pwd -P || true)
  case "$candidate" in / | "$home")
    _fail 'build: unsafe Swift scratch path; refusing cleanup'
    return 1
    ;;
  esac
  _path_is_within "$candidate" "$_repo_root" && {
    _fail 'build: Swift scratch resolved inside the repository; set a safe TMPDIR'
    return 1
  }
  case "$(basename "$candidate")" in
  gavel-swift-build.*) ;;
  *) _fail 'build: Swift scratch has an unsafe name; refusing cleanup'; return 1 ;;
  esac
  _swift_scratch="$candidate"
}

_write_product_parser() {
  local parser="$_swift_scratch/product-parser.swift"
  cat >"$parser" <<'SWIFT'
import Foundation

func fail(_ message: String) -> Never {
  FileHandle.standardError.write(Data(("product metadata: " + message + "\n").utf8))
  exit(2)
}

let data = FileHandle.standardInput.readDataToEndOfFile()
let root: Any
do {
  root = try JSONSerialization.jsonObject(with: data)
} catch {
  fail("malformed JSON")
}
guard let object = root as? [String: Any],
      let products = object["products"] as? [[String: Any]],
      let targets = object["targets"] as? [[String: Any]] else {
  fail("missing products or targets array")
}
var declarations: [String: String] = [:]
for product in products {
  guard let type = product["type"] as? [String: Any] else {
    fail("malformed product type")
  }
  guard type.keys.contains("executable") else { continue }
  guard let name = product["name"] as? String else {
    fail("executable product has no name")
  }
  if name.isEmpty || name == "." || name == ".." || name.contains("/") || name.contains("\0") {
    fail("unsafe executable product name")
  }
  guard declarations[name] == nil else {
    fail("duplicate executable product name")
  }
  guard let members = product["targets"] as? [String] else { fail("\(name): missing targets") }
  let executables = targets.filter {
    $0["type"] as? String == "executable" && members.contains($0["name"] as? String ?? "")
  }
  guard executables.count == 1, let target = executables.first,
        let path = target["path"] as? String, let sources = target["sources"] as? [String] else {
    fail("\(name): expected one executable target with source paths")
  }
  let versions = sources.filter { ($0 as NSString).lastPathComponent == "ProgramVersion.swift" }
  guard versions.count == 1 else { fail("\(name): include exactly one ProgramVersion.swift in \(path)") }
  declarations[name] = (path as NSString).appendingPathComponent(versions[0])
}
for (name, path) in declarations.sorted(by: { $0.key.utf8.lexicographicallyPrecedes($1.key.utf8) }) {
  guard !path.contains("\0") else { fail("\(name): invalid declaration path") }
  FileHandle.standardOutput.write(Data((name + "\0" + path + "\0").utf8))
}
SWIFT
}

_load_products() {
  local json="$_swift_scratch/package.json"
  local output="$_swift_scratch/products.nul"
  local parser="$_swift_scratch/product-parser.swift"
  local forced='' sandbox=()
  forced=$(_force_resolved_args)
  if [ "$_sandboxed" -eq 1 ]; then sandbox=(--disable-sandbox); fi
  if [ -n "$forced" ]; then
    swift package "$forced" ${sandbox[@]+"${sandbox[@]}"} describe --type json >"$json" ||
      _fail 'build: inspect Swift products: fix Package.swift or resolved dependencies' ||
      return 1
  else
    swift package ${sandbox[@]+"${sandbox[@]}"} describe --type json >"$json" ||
      _fail 'build: inspect Swift products: fix Package.swift and retry' ||
      return 1
  fi
  _write_product_parser ||
    _fail 'build: write the Swift product parser: check temporary-directory access' ||
    return 1
  SWIFT_MODULECACHE_PATH="$_swift_scratch/swift-module-cache" \
    CLANG_MODULE_CACHE_PATH="$_swift_scratch/clang-module-cache" \
    swift "$parser" <"$json" >"$output" ||
    _fail 'build: inspect executable products: correct the reported target or declaration in Package.swift or its sources' ||
    return 1
  _swift_products=()
  _swift_product_versions=()
  _swift_product_count=0
  local name path declaration version
  local pattern='^let programVersion = "([^"]+)"$'
  while IFS= read -r -d '' name; do
    IFS= read -r -d '' path && [ -f "$path" ] && [ -r "$path" ] ||
      { _failure "build: $name needs a readable ProgramVersion.swift"; return 1; }
    # Read the whole file. A NUL byte or any extra statement is invalid.
    if IFS= read -r -d '' declaration <"$path"; then declaration=''; fi
    declaration="${declaration%$'\n'}"
    declaration="${declaration%$'\r'}"
    [[ $declaration =~ $pattern ]] && version="${BASH_REMATCH[1]}" && _is_strict_stable_semver "$version" ||
      { _failure "build: $path must contain only a literal let programVersion = \"X.Y.Z\""; return 1; }
    _swift_products+=("$name")
    _swift_product_versions+=("$version")
    _swift_product_count=$((_swift_product_count + 1))
  done <"$output"
}

_resolve_bin_path() {
  local verbose="$1" output="$_swift_scratch/bin-path" forced=''
  forced=$(_force_resolved_args)
  local args=(swift build -c release --show-bin-path --scratch-path "$_swift_scratch")
  [ "$verbose" -eq 1 ] && args+=(--verbose)
  [ -n "$forced" ] && args+=("$forced")
  if [ "$_sandboxed" -eq 1 ]; then args+=(--disable-sandbox); fi
  printf '    %s\n' "$(yel5 "$(_command_text "${args[@]}")")"
  "${args[@]}" >"$output" || {
    local rc=$?
    _fail 'build: resolve release binary path failed; fix the reported SwiftPM error and retry'
    return "$rc"
  }
  local path extra
  IFS= read -r path <"$output" || true
  extra=$(sed -n '2p' "$output")
  [ -n "$path" ] && [ -z "$extra" ] ||
    _fail 'build: resolve release binary path: SwiftPM returned malformed output' ||
    return 1
  path=$(cd "$path" 2>/dev/null && pwd -P) ||
    _fail 'build: resolve release binary path: reported directory is inaccessible' ||
    return 1
  _path_is_within "$path" "$_swift_scratch" ||
    _fail 'build: release binary path resolved outside invocation scratch' ||
    return 1
  _swift_bin_path="$path"
}

_resolve_install_root() {
  local root ancestor parent physical home=''
  if [ -n "${SWIFT_BIN_HOME:-}" ]; then
    root="$SWIFT_BIN_HOME"
  elif [ -n "${HOME:-}" ]; then
    root="$HOME/.local/bin"
  else
    _fail 'build: resolve Swift install directory: set SWIFT_BIN_HOME or HOME'
    return 1
  fi
  case "$root" in /*) ;; *) _fail 'build: Swift install directory must be absolute'; return 1 ;; esac
  if [ "$_sandboxed" -eq 1 ]; then
    # Under the marker the build creates nothing in the real install folder.
    physical=$(_resolve_missing_path "$root") ||
      _fail 'build: resolve Swift install ancestor: check directory access' ||
      return 1
  else
    ancestor="$root"
    while [ ! -e "$ancestor" ]; do
      parent=$(dirname "$ancestor")
      [ "$parent" != "$ancestor" ] || break
      ancestor="$parent"
    done
    physical=$(cd "$ancestor" 2>/dev/null && pwd -P) ||
      _fail 'build: resolve Swift install ancestor: check directory access' ||
      return 1
    _path_is_within "$physical" "$_repo_root" && {
      _fail 'build: Swift install directory resolves inside the repository; set SWIFT_BIN_HOME outside it'
      return 1
    }
    mkdir -p "$root" ||
      _fail 'build: create Swift install directory: check destination permissions' ||
      return 1
    physical=$(cd "$root" 2>/dev/null && pwd -P) ||
      _fail 'build: resolve Swift install directory after creation' ||
      return 1
  fi
  [ -n "${HOME:-}" ] && home=$(cd "$HOME" 2>/dev/null && pwd -P || true)
  case "$physical" in / | "$home")
    _fail 'build: unsafe Swift install directory; choose a dedicated bin directory'
    return 1
    ;;
  esac
  _path_is_within "$physical" "$_repo_root" && {
    _fail 'build: Swift install directory resolves inside the repository; set SWIFT_BIN_HOME outside it'
    return 1
  }
  if [ "$_sandboxed" -eq 1 ]; then
    _install_real="$physical"
    _install_root="$_swift_scratch/gavel-sandbox-install"
    mkdir -p "$_install_root" ||
      _fail 'build: create the temporary Swift install folder: check temporary-directory access' ||
      return 1
    return 0
  fi
  [ -d "$physical" ] && [ -w "$physical" ] ||
    _fail 'build: Swift install directory is not a writable directory' ||
    return 1
  _install_root="$physical"
}

_require_release_artifact() {
  [ -f "$1" ] && [ ! -L "$1" ] && [ -x "$1" ] ||
    _fail "build: expected regular executable $(_quote "$1")"
}

# --- version probe deadline ---
# The caller owns stdout, stderr and the adjacent status file in build scratch.
# Return the utility's own exit status separately from a probe failure.
_run_version_probe() { # status variable, utility, binary, stdout, stderr, working directory
  local -n utility_status=$1
  local name=$2 binary=$3 stdout=$4 stderr=$5 cwd=$6
  local result="$stdout.status" group='' interrupted='' sig handler saved='' monitor=0 outcome=''
  for sig in HUP INT TERM; do
    handler=$(trap -p "$sig")
    saved+="${handler:-trap - $sig}"$'\n'
    trap "interrupted=$sig;"' [[ -z $group ]] || kill -KILL -- "-$group" 2>/dev/null || :' "$sig"
  done

  # Job control gives just this asynchronous job a private process group.
  # Its leader owns the timed read, so losing the build cannot disarm the deadline.
  [[ $- != *m* ]] || monitor=1
  set -m
  (
    set +m
    local code
    if IFS= read -r -t 5 code < <(
      local rc=0
      (cd -- "$cwd" && exec "$binary" --version) </dev/null >"$stdout" 2>"$stderr" || rc=$?
      printf '%s\n' "$rc"
    ); then
      wait
      printf '%s\n' "$code"
    elif (( $? > 128 )); then
      printf 'timeout\n'
    fi
    # A finished utility can also leave children holding the output files.
    kill -KILL -- "-$BASHPID"
  ) >"$result" &
  group=$!
  (( monitor )) || set +m
  if [[ -n $interrupted ]]; then kill -KILL -- "-$group" 2>/dev/null || :; fi
  wait "$group" 2>/dev/null || :
  if [[ -n $interrupted ]]; then wait "$group" 2>/dev/null || :; fi
  group=''
  if [[ -z $interrupted ]]; then IFS= read -r outcome <"$result" || :; fi
  rm -f -- "$result"
  # Each signal goes directly from our handler to its original disposition.
  eval "$saved"
  if [[ -n $interrupted ]]; then
    kill -s "$interrupted" "$BASHPID"
    return 1
  fi

  case "$outcome" in
    timeout) _failure "utility $name: --version timed out after 5 seconds"; return 1 ;;
    ''|*[!0-9]*) _failure "utility $name: --version probe failed to report its status"; return 1 ;;
  esac
  utility_status=$outcome
}
# --- end version probe deadline ---

_validate_product_versions() {
  local i product artifact expected rc stream stdout="$_swift_scratch/version.out" stderr="$_swift_scratch/version.err"
  for ((i=0; i<_swift_product_count; i++)); do
    product="${_swift_products[i]}"
    artifact="$_swift_bin_path/$product"
    expected="$product v${_swift_product_versions[i]}"
    _require_release_artifact "$artifact" || return 1
    rc=0
    _run_version_probe rc "$product" "$artifact" "$stdout" "$stderr" "$_swift_scratch" || return 1
    if [ "$rc" -ne 0 ] || [ -s "$stderr" ] || ! printf '%s\n' "$expected" | cmp -s - "$stdout"; then
      _failure "build: $product --version exited $rc; expected exit 0 and $(_quote "$expected") plus a newline on stdout only"
      for stream in stdout stderr; do
        if [ -s "${!stream}" ]; then
          printf '    %s (first 80 bytes):\n' "$stream" >&2
          LC_ALL=C od -An -tc -N80 "${!stream}" >&2
        fi
      done
      return 1
    fi
  done
}

_install_products() {
  local bin_path="$1"
  shift
  local products=("$@") product artifact destination stage
  [ "${#products[@]}" -gt 0 ] || return 0
  _resolve_install_root || return 1
  _install_probe=$(mktemp -d "$_install_root/gavel-swift-probe.XXXXXX") ||
    _fail 'build: create destination collision probe: check install-directory permissions' ||
    return 1
  for product in "${products[@]}"; do
    mkdir "$_install_probe/$product" 2>/dev/null || {
      _fail "build: executable product names collide on the destination filesystem: $(_quote "$product")"
      return 1
    }
  done
  rm -rf -- "$_install_probe" ||
    _fail "build: remove destination collision probe: remove it manually at $(_quote "$_install_probe")" ||
    return 1
  _install_probe=''
  for product in "${products[@]}"; do
    destination="$_install_root/$product"
    if [ -L "$destination" ] || { [ -e "$destination" ] && [ ! -f "$destination" ]; }; then
      _fail "build: destination is not an absent or regular file: $(_quote "$destination")"
      return 1
    fi
  done
  for product in "${products[@]}"; do
    artifact="$bin_path/$product"
    _require_release_artifact "$artifact" || return 1
    stage=$(mktemp "$_install_root/gavel-swift-stage.XXXXXX") ||
      _fail 'build: create executable staging file: check install-directory permissions' ||
      return 1
    _swift_stages+=("$stage")
    _swift_stage_products+=("$product")
    _swift_stage_count=$((_swift_stage_count + 1))
    cp -p "$artifact" "$stage" ||
      _fail "build: stage executable $(_quote "$product"): check destination access" ||
      return 1
    [ -x "$stage" ] || chmod u+x "$stage" ||
      _fail "build: preserve executable access for $(_quote "$product")" ||
      return 1
  done
  local index=0
  while [ "$index" -lt "${#products[@]}" ]; do
    product="${products[$index]}"
    stage="${_swift_stages[$index]}"
    destination="$_install_root/$product"
    if [ -L "$destination" ] || { [ -e "$destination" ] && [ ! -f "$destination" ]; }; then
      _fail "build: destination changed before install: $(_quote "$destination"); resolve it and retry"
      _report_installed
      return 1
    fi
    mv -f "$stage" "$destination" || {
      _fail "build: atomically install $(_quote "$product"): resolve destination access and retry"
      _report_installed
      return 1
    }
    _swift_stages[$index]=''
    if [ "$_sandboxed" -eq 1 ]; then
      printf '    %s %s\n' 'not updated:' "$(gra5 "$(_quote "$_install_real/$product")")"
      index=$((index + 1))
      continue
    fi
    _swift_installed+=("$destination")
    _swift_installed_count=$((_swift_installed_count + 1))
    printf '    %s %s\n' "$(grn5 'installed:')" "$(gra5 "$(_quote "$destination")")"
    index=$((index + 1))
  done
}

_build_pipeline() {
  local verbose="$1" install="$2"
  local forced=''
  forced=$(_force_resolved_args)
  if [ "$_sandboxed" -eq 1 ]; then
    # The sandbox blocks the user's clang module cache, so every later Swift
    # command uses one inside this build's scratch folder.
    export CLANG_MODULE_CACHE_PATH="$_swift_scratch/clang-module-cache"
    _require_package || return 1
  fi
  _load_products || return 1
  _bare_id_check || return 1
  _plan_check || return 1
  printf '\n'
  printf '%s\n' "$(yel7 '==> Check Swift formatting')"
  _format || return $?
  local common=(--scratch-path "$_swift_scratch" -Xswiftc -warnings-as-errors)
  [ -n "$forced" ] && common+=("$forced")
  local release_extra=()
  if [ "$_sandboxed" -eq 1 ]; then
    common+=(--disable-sandbox)
    release_extra=(-debug-info-format none)
  fi
  local verbose_arg=()
  [ "$verbose" -eq 1 ] && verbose_arg=(--verbose)
  printf '\n%s\n' "$(yel7 '==> Build Swift package')"
  _run_swift 'debug build' swift build ${verbose_arg[@]+"${verbose_arg[@]}"} "${common[@]}" || return $?
  printf '\n%s\n' "$(yel7 '==> Run Swift tests')"
  _run_swift 'tests' swift test ${verbose_arg[@]+"${verbose_arg[@]}"} "${common[@]}" || return $?
  printf '\n%s\n' "$(yel7 '==> Build Swift release artifacts')"
  _run_swift 'release build' swift build ${verbose_arg[@]+"${verbose_arg[@]}"} -c release "${common[@]}" \
    ${release_extra[@]+"${release_extra[@]}"} || return $?
  if [ "$_swift_product_count" -eq 0 ]; then
    _emit_prep_hint
    return 0
  fi
  _resolve_bin_path "$verbose" || return 1
  printf '\n%s\n' "$(yel7 '==> Validate Swift executable versions')"
  _validate_product_versions || return 1
  if [ "$install" -ne 1 ]; then _emit_prep_hint; return 0; fi
  printf '\n%s\n' "$(yel7 '==> Install Swift executables')"
  _install_products "$_swift_bin_path" "${_swift_products[@]}" || return $?
  _sandbox_closing
  _emit_prep_hint
}

# _emit_prep_hint names the next step after a build that ./build.sh started.
# A build that prep runs prints none: prep prints the release command.
_emit_prep_hint() {
  local next_tag
  [ -z "${GAVEL_SWIFT_PREP:-}" ] || return 0
  if next_tag=$(_next_patch_tag) && [ -n "$next_tag" ]; then
    printf '\nNext: ./build.sh prep %s "<release message>"\n' "$next_tag"
  fi
}

_next_patch_tag() {
  local tags
  tags=$(git tag --list 2>/dev/null) || return 1
  printf '%s\n' "$tags" | awk '
    /^v[0-9]+\.[0-9]+\.[0-9]+$/ {
      split(substr($0, 2), a, ".")
      mj=a[1]+0; mn=a[2]+0; pt=a[3]+0
      if (!found || mj>bj || (mj==bj && (mn>bn || (mn==bn && pt>bp)))) {
        bj=mj; bn=mn; bp=pt; found=1
      }
    }
    END { if (found) printf "v%d.%d.%d", bj, bn, bp+1 }'
}

_run_isolated() {
  local rc=0 cleanup_rc=0
  _create_scratch || return 1
  trap '_swift_signal 129' HUP
  trap '_swift_signal 130' INT
  trap '_swift_signal 143' TERM
  "$@" || rc=$?
  # Prep keeps these traps until it ends, so an interrupt between its builds
  # still prints the restore command.
  [ -n "${GAVEL_SWIFT_PREP:-}" ] || trap - HUP INT TERM
  _cleanup_all || cleanup_rc=$?
  if [ "$rc" -ne 0 ]; then
    [ "$cleanup_rc" -eq 0 ] ||
      _failure "build: cleanup failed; remove retained scratch or staging state manually: $(_quote "${_swift_scratch:-$_install_probe}")"
    return "$rc"
  fi
  if [ "$cleanup_rc" -ne 0 ]; then
    _failure "build: cleanup failed; remove retained scratch or staging state manually: $(_quote "${_swift_scratch:-$_install_probe}")"
    return "$cleanup_rc"
  fi
}

build_usage() {
  printf '%s %s\n' "$(bold "$(whi5 'Usage:')")" 'build [-v|--verbose] [-m|--markdown]'
  _emit_usage_line '-v, --verbose' 'show verbose SwiftPM output'
  _emit_usage_line '-m, --markdown' 'run only the Markdown checks for a Markdown-only change'
  _emit_usage_line '-h, -?, --help' 'show this help'
  printf '\n%s\n' 'Validate the full package and install every executable product.'
}

# _markdown_change_set lists every path that differs from HEAD, plus every
# untracked path, or every listed path when HEAD does not exist yet.
_markdown_change_set() {
  if git rev-parse -q --verify HEAD >/dev/null 2>&1; then
    # This read-only diff never writes converted content.
    _markdown_git -c core.quotePath=false -c core.safecrlf=false diff --name-only --no-renames HEAD -- || return 1
    _markdown_git -c core.quotePath=false ls-files -o --exclude-standard || return 1
  else
    _markdown_git -c core.quotePath=false ls-files -co --exclude-standard || return 1
  fi
}

# _markdown_only_check refuses --markdown unless every changed path is Markdown.
_markdown_only_check() {
  local changes path
  git rev-parse --is-inside-work-tree >/dev/null 2>&1 ||
    { printf 'build: --markdown needs a Git work tree; run ./build.sh\n' >&2; return 1; }
  changes=$(_markdown_change_set) ||
    { printf 'build: --markdown could not list the changed files; check Git diagnostics and file access, then retry\n' >&2; return 1; }
  while IFS= read -r path; do
    [ -n "$path" ] || continue
    case "$path" in
    *.md) ;;
    *)
      printf 'build: --markdown covers Markdown-only changes; %s changed; run ./build.sh\n' "$path" >&2
      return 1
      ;;
    esac
  done <<EOF_CHANGES
$changes
EOF_CHANGES
}

# markdown_run checks a Markdown-only change. It never counts as release evidence.
markdown_run() {
  _markdown_only_check || return 1
  printf '\n%s\n\n' "$(yel7 '==> Markdown checks only; run ./build.sh before Package')"
  _bare_id_check || return 1
  _plan_check || return 1
}

build_main() {
  # Skip optional index refreshes, so an ordinary build writes nothing to Git metadata.
  export GIT_OPTIONAL_LOCKS=0
  if [ "$#" -eq 1 ]; then
    case "$1" in -h | -\? | --help) build_usage; return 0 ;; esac
  fi
  local verbose=0 markdown=0 has_names=0 arg
  for arg in "$@"; do
    case "$arg" in
    -v | --verbose) verbose=1 ;;
    -m | --markdown) markdown=1 ;;
    -h | -\? | --help) _fail 'help flags must be used by themselves' || return 2 ;;
    -*) _fail "unsupported option $(_quote "$arg"); use -v, --verbose, -m, --markdown, or --help" || return 2 ;;
    *) has_names=1 ;;
    esac
  done
  if [ "$has_names" -eq 1 ]; then
    if [ "$markdown" -eq 1 ]; then
      _failure 'build: run ./build.sh --markdown without product names'
    else
      _failure 'build: run ./build.sh without product names'
    fi
    return 2
  fi
  if [ "$markdown" -eq 1 ]; then
    markdown_run || return $?
    return 0
  fi
  _build_children build.sh || return 1
  if _no_package; then
    _no_package_notice
    _bare_id_check || return 1
    _plan_check || return 1
    _emit_prep_hint
    return 0
  fi
  _sandbox_mark
  _require_swift || return 1
  if [ "$_sandboxed" -eq 1 ]; then
    # The Package.swift check runs inside the isolated build, after the
    # scratch folder that holds its module cache exists.
    _sandbox_heading
  else
    _require_package || return 1
  fi
  _run_isolated _build_pipeline "$verbose" "${GAVEL_SWIFT_INSTALL:-1}"
}

_is_strict_stable_semver() { # $1=version -> success when MAJOR.MINOR.PATCH
  local LC_ALL=C part='(0|[1-9][0-9]*)'
  [[ $1 =~ ^$part\.$part\.$part$ ]]
}

_validate_release_inputs() {
  local prefix="$1" version="$2" message="$3"
  if [[ $version != v* ]] || ! _is_strict_stable_semver "${version#v}"; then
    _failure "$prefix: version must match strict vMAJOR.MINOR.PATCH"
    return 1
  fi
  _validate_release_message "$prefix" "$message"
}

_validate_git_state() {
  local prefix="$1" version="$2"
  git rev-parse --is-inside-work-tree >/dev/null 2>&1 ||
    { _fail "$prefix: run from the root of a Git work tree"; return 1; }
  ! git rev-parse -q --verify "refs/tags/$version" >/dev/null 2>&1 ||
    { _fail "$prefix: tag $version already exists"; return 1; }
}

# _package_has_dependencies scans a manifest dump that the caller read whole,
# so an early exit of the scan cannot stop swift with a closed pipe.
_package_has_dependencies() { # $1=output of swift package dump-package
  awk '
    /"dependencies"[[:space:]]*:[[:space:]]*\[/ { inside=1; next }
    inside && /^[[:space:]]*\]/ { exit }
    inside && /"identity"[[:space:]]*:/ { found=1; exit }
    END { exit(found ? 0 : 1) }' <<<"$1"
}

_prep_validate_resolution() {
  local manifest
  if [ -f Package.resolved ]; then
    swift package resolve --force-resolved-versions >/dev/null 2>&1 ||
      { _fail 'prep: Package.resolved is stale or ineligible; resolve and review dependencies before retrying'; return 1; }
    return 0
  fi
  # A failed dump must not read as a package without dependencies.
  manifest=$(swift package dump-package) ||
    { _fail 'prep: read the package manifest failed; fix the reported SwiftPM error and retry'; return 1; }
  if _package_has_dependencies "$manifest"; then
    _fail 'prep: Package.resolved is required for a leaf package with dependencies; run swift package resolve and review it'
    return 1
  fi
}

prep_usage() {
  cat <<'EOF'
./build.sh prep [options] vX.Y.Z "release message"

Stages a release by inserting a CHANGELOG row and deleting completed AC files,
with a build before the writes and a build and install after them. Both builds
check utility versions from source. The Git tag identifies the package release.

  -h, -?, --help   show this help
  --dry-run, -n    print intended writes without modifying the working tree
  --no-build, -B   skip both builds

Release message must be 80 bytes or fewer.
EOF
}

# _prep_restore_hint prints the command that brings back the CHANGELOG and the
# AC files as they were before prep's first write.
_prep_restore_hint() {
  local path
  printf 'prep: failed after it began writing; to restore the planned files as they were before prep, run this\nfrom the repository root before you edit them; it overwrites them:\n  git --literal-pathspecs restore --source=%s --worktree --' "$_prep_before_tree" >&2
  while IFS= read -r path; do [ -z "$path" ] || printf ' %s' "$(_shell_quote "$path")" >&2; done <<EOF
$_prep_required_paths
EOF
  printf '\n' >&2
}

# _prep_apply captures the tree, checks dependency resolution, builds, writes,
# then builds and installs. Dependency resolution may write, so the capture
# comes first.
_prep_apply() {
  local stripped="$1" message="$2" acfiles="$3" no_build="$4"
  local ctargets="$PWD/CHANGELOG.md"
  _prep_plan_begin "$PWD" '' "$ctargets" "$acfiles" || return 1
  if ! _no_package; then
    _require_swift || return 1
    _require_package || return 1
    _prep_validate_resolution || return 1
  fi
  if [ "$no_build" -ne 1 ]; then
    GAVEL_SWIFT_PREP=1 GAVEL_SWIFT_INSTALL=0 build_main || return $?
  fi

  _prep_writing=1
  _prep_apply_changelog_insert CHANGELOG.md "$stripped" "$message" || { _failure "prep: $_prep_cl_err"; return 1; }
  _prep_delete_ac_files "$acfiles" || return 1

  if [ "$no_build" -ne 1 ]; then
    GAVEL_SWIFT_PREP=1 GAVEL_SWIFT_INSTALL=1 build_main || return $?
  fi
  _prep_plan_verify "$ctargets" "$stripped" "$message" "$acfiles" '' || return 1
}

# --- clean-tag prep (one fragment in every build script) ---
# Keep Git diagnostics out of the data. A warning may mean Git omitted a ref
# or a path even though the command succeeded.
_prep_tag_read() { # output variable, operation, git arguments...
  local -n result=$1
  local operation="$2"
  shift 2
  if ! result=$(git "$@" 2>"$tag_errors") || [[ -s $tag_errors ]]; then
    cat "$tag_errors" >&2
    _failure "prep: cannot read $operation; check the references and repository access"
    return 1
  fi
}

# mapfile can report success after a short read. Require the final marker.
_prep_tag_rows() {
  if ! mapfile -t rows <<<"$1"$'\n.' || (( ${#rows[@]} < 2 )) || [[ ${rows[-1]} != . ]]; then
    _failure "prep: cannot read $2; check temporary storage"
    return 1
  fi
  unset 'rows[-1]'
}

# Some Git versions silently skip inaccessible loose refs. Check the common
# tag directory as well as the Git listing. Older Git echoes unknown options.
_prep_check_tag_store() {
  local format root path other
  _prep_tag_read format 'reference format' rev-parse --show-ref-format || return 1
  case "$format" in
    reftable)
      # The ordinary iterator omits dangling symbolic tags. Git's connectivity
      # check sees them even though reftable has no loose files to inspect.
      local diagnostics
      if ! git fsck --connectivity-only --no-reflogs --no-dangling --no-progress >"$tag_errors" 2>&1 ||
        ! diagnostics=$(<"$tag_errors"); then
        cat "$tag_errors" >&2
        _failure 'prep: cannot read tag references; check the references and repository access'
        return 1
      fi
      # Another worktree may be unborn even when the current one has commits.
      if [[ -n $diagnostics ]]; then
        _prep_tag_rows "$diagnostics" 'tag references' || return 1
        for other in "${rows[@]}"; do
          case "$other" in
            'notice: worktrees/'?*'/HEAD points to an unborn branch ('*')'|\
            'notice: main-worktree/HEAD points to an unborn branch ('*')') continue ;;
            'notice: HEAD points to an unborn branch '*|'notice: No default references')
              [[ -z $head ]] && continue ;;
          esac
          _failure "prep: cannot read tag references: $other; check the references and repository access"
          return 1
        done
      fi
      return 0 ;;
    files|--show-ref-format) ;;
    *) _failure "prep: cannot read reference format: $format"; return 1 ;;
  esac
  _prep_tag_read root 'tag directory' rev-parse --git-path refs/tags || return 1
  [[ -n $root ]] || { _failure 'prep: cannot read tag directory'; return 1; }
  if [[ ! -e $root && ! -L $root && -x ${root%/*} ]]; then return 0; fi
  shopt -s nullglob globstar
  for path in "$root" "$root"/**/*; do
    if [[ -d $path ]]; then
      [[ -r $path && -x $path ]] && continue
    elif [[ $path != "$root" && -f $path && -r $path ]]; then
      [[ $path == *.lock || -n ${listed_tags[${path#"$root"/}]+yes} ]] && continue
      # macOS can expose a different Unicode spelling of the same tag.
      for other in "${tags[@]}"; do
        [[ $path -ef "$root/$other" ]] && continue 2
      done
    fi
    _failure "prep: cannot read tag path $path; check the reference and access permissions"
    return 1
  done
}

# Compare only with the already verified HEAD. Resolve all tag targets in one
# batch. ^{} peels nested annotations without requiring a commit target.
_prep_refuse_nothing() {
  (
    local head="$1" temp tag_errors name refs oid ref targets='' objects type status
    local -a tags=() rows=() ids=()
    local -A listed_tags=()
    local -x LC_ALL=C GIT_OPTIONAL_LOCKS=0 GIT_NO_LAZY_FETCH=1
    for name in "${!GIT_TRACE@}"; do unset "$name"; done
    # Override Trace2 targets configured outside the repository as well.
    export GIT_TRACE2=0 GIT_TRACE2_EVENT=0 GIT_TRACE2_PERF=0
    temp=$(_release_temp_root prep) || return 1
    tag_errors=$(mktemp "$temp/gavel-tag-check.XXXXXX") || {
      _failure 'prep: cannot create temporary file for Git diagnostics'
      return 1
    }
    trap 'rm -f -- "$tag_errors"' EXIT

    _prep_tag_read refs 'tags' for-each-ref --sort=refname --format='%(objectname) %(refname)' refs/tags/ || return 1
    if [[ -n $refs ]]; then
      _prep_tag_rows "$refs" 'tag listing' || return 1
      local row
      for row in "${rows[@]}"; do
        oid=${row%% *}
        ref=${row#* }
        if [[ ! $oid =~ ^[0-9a-f]{40}([0-9a-f]{24})?$ || $ref != refs/tags/?* ]]; then
          _failure "prep: cannot read tag listing: $ref; check the references"
          return 1
        fi
        name=${ref#refs/tags/}
        tags+=("$name")
        ids+=("$oid")
        listed_tags["$name"]=1
        targets+="$oid^{}"$'\n'
      done
    fi
    if (( ! ${#tags[@]} )); then
      _prep_check_tag_store
      return $?
    fi

    local i=0 match=''
    if ! _prep_tag_read objects 'tag targets' cat-file --batch-check='%(objectname) %(objecttype)' <<<"${targets%$'\n'}"; then
      # A broken annotation can make Git report only an object ID.
      for i in "${!ids[@]}"; do
        if ! git cat-file -t "${ids[i]}^{}" >/dev/null 2>&1; then
          _failure "prep: cannot read tag target refs/tags/${tags[i]}; check the reference and its object"
          break
        fi
      done
      return 1
    fi
    _prep_tag_rows "$objects" 'tag targets' || return 1
    if (( ${#rows[@]} != ${#tags[@]} )); then
      _failure 'prep: cannot read tag targets; check the references and temporary storage'
      return 1
    fi
    for row in "${rows[@]}"; do
      oid=${row%% *}
      type=${row#* }
      if [[ ! $oid =~ ^[0-9a-f]{40}([0-9a-f]{24})?$ || ! $type =~ ^(commit|tree|blob)$ ]]; then
        _failure "prep: cannot read tag target refs/tags/${tags[i]}; check the reference and its object"
        return 1
      fi
      if [[ $type == commit && $oid == "$head" && -z $match ]]; then match=${tags[i]}; fi
      (( i += 1 ))
    done
    _prep_check_tag_store || return 1
    [[ -n $match ]] || return 0
    _prep_tag_read status 'working tree status' status --porcelain --untracked-files=normal || return 1
    if [[ -n $status ]]; then
      local record='^(\?\?|[MTADRCU][ MTADRCU]| [MTADRCU]) .+'
      _prep_tag_rows "$status" 'working tree status' || return 1
      for row in "${rows[@]}"; do
        if [[ ! $row =~ $record ]]; then
          _failure 'prep: cannot read working tree status; check Git porcelain output'
          return 1
        fi
      done
      return 0
    fi
    _failure "prep: nothing to release: HEAD is at $match and working tree is clean"
    return 1
  )
}
# --- end clean-tag prep ---

prep_run() {
  _prep_check_changelog_link CHANGELOG.md || { _failure "prep: $_prep_cl_err"; return 1; }
  local dry="$1" no_build="$2" version="$3" message="$4"
  local stripped="${version#v}" refs acfiles file
  _validate_release_inputs prep "$version" "$message" || return 1
  _validate_git_state prep "$version" || return 1
  local prep_branch _prep_base
  _checked_head prep prep_branch _prep_base || return 1
  _prep_refuse_nothing "$_prep_base" || return 1
  _plan_check || return 1
  _children_check_overrides prep || return 1
  _bare_id_check || return 1
  _changelog_prep_check CHANGELOG.md "$stripped" || { _failure "prep: $_prep_cl_err"; return 1; }
  refs=$(_prep_parse_ac_refs "$message")
  acfiles=$(_prep_find_ac_files "$PWD" "$refs")
  _prep_validate_ac_selection "$PWD" "$refs" "$acfiles" || return 1

  if [ "$dry" -eq 1 ]; then
    printf '%s\n  %s\n' "$(yel7 'version bumps:')" 'none; utility versions come from source and the tag versions the package'
    printf '%s\n  CHANGELOG.md: | %s | %s |\n' "$(yel7 'changelog rows:')" "$(grn3 "$stripped")" "$message"
    while IFS= read -r file; do
      [ -n "$file" ] && printf '%s %s\n' "$(yel7 'delete completed AC:')" "$file"
    done <<EOF
$acfiles
EOF
    return 0
  fi

  local TMPDIR="${TMPDIR:-/tmp}"
  _prep_owned_open || return 1
  local _prep_writing=0 rc=0
  # An interrupt at any point after the first write prints the restore command.
  trap '_swift_signal 129' HUP
  trap '_swift_signal 130' INT
  trap '_swift_signal 143' TERM
  _prep_apply "$stripped" "$message" "$acfiles" "$no_build" || rc=$?
  if (( rc != 0 && _prep_writing )); then _prep_restore_hint; fi
  # The report comes before the traps go, so an interrupt cannot leave the
  # prepared files with neither the release command nor the restore command.
  if (( rc == 0 )); then _prep_emit_package_report "$version" "$message"; fi
  _prep_owned_close
  return "$rc"
}

prep_main() {
  if [ "$#" -eq 0 ]; then prep_usage; return 0; fi
  if [ "$#" -eq 1 ]; then
    case "$1" in -h | -\? | --help) prep_usage; return 0 ;; esac
  fi
  local dry=0 no_build=0 positional=() arg
  while [ "$#" -gt 0 ]; do
    arg="$1"
    shift
    case "$arg" in
    --dry-run | -n) dry=1 ;;
    --no-build | -B) no_build=1 ;;
    -h | -\? | --help)
      _failure 'help flags must be used by themselves'
      return 2
      ;;
    -*) _failure "$(printf 'unsupported prep option %s' "$(_quote "$arg")")"; return 2 ;;
    *) positional+=("$arg") ;;
    esac
  done
  if [ "${#positional[@]}" -ne 2 ]; then
    _failure 'usage: prep vX.Y.Z "release message"'
    return 2
  fi
  prep_run "$dry" "$no_build" "${positional[0]}" "${positional[1]}"
}

rel_usage() {
  printf '%s %s\n' "$(bold "$(whi5 'Usage:')")" 'rel vX.Y.Z "release message" --tree=TREE [--yes|-y]'
  printf '\n%s\n' 'Release message must be 80 bytes or fewer.'
}

_release_refuse() { # $1=condition $2=tag $3=message
  _failure "$(printf 'release: %s in %s; run ./build.sh prep %s %s in the intended repository' \
    "$1" "$PWD" "$2" "$(_quote "$3")")"
  return 1
}

# Refuse a release that prep did not prepare in this repository: the exact
# CHANGELOG row after Unreleased. A Swift package holds no version to compare.
_release_validate_prepared() { # $1=tag $2=message
  local tag="$1" message="$2" version="${1#v}"
  _children_check_overrides release || return 1
  [ -f CHANGELOG.md ] || { _release_refuse 'CHANGELOG.md is missing' "$tag" "$message"; return 1; }
  _validate_changelog_shape CHANGELOG.md ||
    { _release_refuse 'CHANGELOG.md does not use the canonical changelog heading and two-column table shape' "$tag" "$message"; return 1; }
  _validate_changelog_release_row CHANGELOG.md "$version" "$message" ||
    { _release_refuse "CHANGELOG.md must contain the exact row | $version | $message | immediately after Unreleased" "$tag" "$message"; return 1; }
}

# Release hooks for the shared release core.
_release_stack_validate() { # $1=tag $2=message
  _validate_release_inputs release "$1" "$2" || return 1
  _validate_git_state release "$1"
}

_release_stack_sequence() { :; }

_release_stack_after_commit() { :; }

_release_stack_tag() { # $1=tag $2=message $3=completed steps
  _rel_step 'git tag' "$3" tag "$1"
}

rel_run() {
  _release_core_main "$1" "$2"
}

rel_main() {
  if [ "$#" -eq 0 ]; then rel_usage; return 0; fi
  if [ "$#" -eq 1 ]; then
    case "$1" in -h | -\? | --help) rel_usage; return 0 ;; esac
  fi
  local usage='usage: rel vX.Y.Z "release message" --tree=TREE [--yes|-y]' tag message arg
  if [ "$#" -lt 2 ]; then
    printf '%s\n' "$usage" >&2
    return 2
  fi
  tag="$1"
  message="$2"
  shift 2
  _rel_prepared_tree=''
  for arg in "$@"; do
    case "$arg" in
    -y | --yes) _rel_assume_yes=1 ;;
    --tree=?*)
      [ -z "$_rel_prepared_tree" ] || { printf '%s\n' "$usage" >&2; return 2; }
      _rel_prepared_tree="${arg#--tree=}"
      ;;
    *) printf '%s\n' "$usage" >&2; return 2 ;;
    esac
  done
  [ -n "$_rel_prepared_tree" ] || {
    printf 'release: --tree is missing; run the release command that prep printed\n' >&2
    return 2
  }
  case "$tag" in
  -*)
    printf 'unsupported option %s; use positional args or -h, -?, --help\n' "$(_quote "$tag")" >&2
    return 2
    ;;
  esac
  if [ "$tag" != "v${tag#v}" ] || ! _is_strict_stable_semver "${tag#v}"; then
    printf 'unsupported argument %s; release tag must match strict vMAJOR.MINOR.PATCH\n' "$(_quote "$tag")" >&2
    return 2
  fi
  _validate_release_message release "$message" || return 2

  rel_run "$tag" "$message" || return 1
}

# _rel_choose_branch_push — set _rel_push_branch_args to the branch push: the
# stack's push when the branch tracks an upstream, or a push that sets origin
# as the upstream when it has none.
_rel_choose_branch_push() {
  if git rev-parse --abbrev-ref --symbolic-full-name '@{u}' >/dev/null 2>&1; then
    _rel_push_branch_args=(push origin HEAD)
  else
    _rel_push_branch_args=(push -u origin HEAD)
  fi
}

# _child_override_candidates prints "<override><TAB><path>" for each Swift local
# override: .package(path:) in Package.swift and SwiftPM edit mode. The manifest
# is scanned as one line without its comment lines, so a declaration may span
# lines. Only a quoted path is seen. An edited package is named by its identity,
# which swift package unedit takes.
_child_override_candidates() {
  if [ -f Package.swift ]; then
    awk '
      /^[[:space:]]*\/\// { next }
      { text = text " " $0 }
      END {
        while (match(text, /\.package\([^)]*path:[[:space:]]*"[^"]*"/)) {
          value = substr(text, RSTART, RLENGTH)
          sub(/.*path:[[:space:]]*"/, "", value)
          sub(/"$/, "", value)
          print "Package.swift .package(path:)\t" value
          text = substr(text, RSTART + RLENGTH)
        }
      }
    ' Package.swift | while IFS="$(printf '\t')" read -r kind value; do
      case "$value" in /*) ;; *) value="./$value" ;; esac
      printf '%s\t%s\n' "$kind" "$value"
    done
  fi
  if [ -f .build/workspace-state.json ]; then
    awk '
      /"identity"[[:space:]]*:/ {
        identity = $0
        sub(/^[^:]*:[[:space:]]*"/, "", identity)
        sub(/".*$/, "", identity)
      }
      /"name"[[:space:]]*:[[:space:]]*"edited"/ { edited = 1; next }
      edited && /"path"[[:space:]]*:/ {
        value = $0
        sub(/^[^:]*:[[:space:]]*"/, "", value)
        sub(/".*$/, "", value)
        print "edited package " identity " (undo: swift package unedit " identity ")\t" value
        edited = 0
      }
    ' .build/workspace-state.json | while IFS="$(printf '\t')" read -r kind value; do
      case "$value" in /*) ;; *) value="./$value" ;; esac
      printf '%s\t%s\n' "$kind" "$value"
    done
  fi
}

# _child_override_recovery names the Swift pin update that replaces an override.
# The hook gets the child entry and not the kind of override; the candidate line
# of an edited package carries its own undo command.
_child_override_recovery() { # $1=child entry
  printf 'remove the override, give the dependency a version in Package.swift, and run swift package resolve'
}

# --- child repositories (identical in every CODE stack build script) ---

# _children_fail prints one child-build failure with its recovery action.
_children_fail() {
  printf 'build: %s\n' "$1" >&2
}

# _children_validate checks gavel/children.txt: the gavel-children-v1 header,
# a final newline, and unique, byte-sorted, slash-normalized relative paths.
_children_validate() { # $1=registry
  local registry="$1" first=1 previous='' entry rest part named
  if [ ! -s "$registry" ] || [ -n "$(tail -c 1 "$registry")" ]; then
    _children_fail "$registry: require the gavel-children-v1 header and a final newline"
    return 1
  fi
  while IFS= read -r entry; do
    if [ "$first" -eq 1 ]; then
      first=0
      [ "$entry" = gavel-children-v1 ] || {
        _children_fail "$registry: first line must be gavel-children-v1"
        return 1
      }
      continue
    fi
    case "$entry" in
    '' | /* | */ | *\\* | *[[:cntrl:]]*)
      _children_fail "$registry: entry '$entry' must be a nonempty relative path without a backslash, a control character, or a leading or trailing slash"
      return 1
      ;;
    esac
    named=0
    rest="$entry/"
    while [ -n "$rest" ]; do
      part="${rest%%/*}"
      rest="${rest#*/}"
      case "$part" in
      '' | .)
        _children_fail "$registry: entry '$entry' contains an empty or '.' component"
        return 1
        ;;
      ..)
        [ "$named" -eq 0 ] || {
          _children_fail "$registry: entry '$entry' contains '..' after a directory name"
          return 1
        }
        ;;
      *) named=1 ;;
      esac
    done
    [ "$named" -eq 1 ] || {
      _children_fail "$registry: entry '$entry' names no directory"
      return 1
    }
    if [ -n "$previous" ] && ! [ "$previous" \< "$entry" ]; then
      _children_fail "$registry: entries must be unique and byte-sorted"
      return 1
    fi
    previous="$entry"
  done <"$registry"
}

# _children_run_build runs one child repository's build.sh from its root.
_children_run_build() { # $1=child directory
  (cd "$1" && ./build.sh)
}

# _build_children runs each declared child repository's build.sh before the
# parent build. The arguments name the stack's build tooling, which must match
# the child's copy byte for byte.
_build_children() { # $@=tooling paths
  local registry='gavel/children.txt'
  [ -e "$registry" ] || return 0
  _children_validate "$registry" || return 1
  local parent child entry file first=1 entries=()
  parent=$(pwd -P) || return 1
  while IFS= read -r entry; do
    if [ "$first" -eq 1 ]; then
      first=0
      continue
    fi
    entries+=("$entry")
  done <"$registry"
  [ "${#entries[@]}" -gt 0 ] || return 0
  for entry in "${entries[@]}"; do
    if [ ! -e "$entry" ] && [ ! -L "$entry" ]; then
      _children_fail "child $entry is missing; clone the child repository at $entry, or remove its line from $registry"
      return 1
    fi
    child=$(cd "$entry" 2>/dev/null && pwd -P) || {
      _children_fail "child $entry is not a directory; restore the child repository or remove its line from $registry"
      return 1
    }
    case "$child/" in "$parent/"*)
      _children_fail "child $entry is inside this repository; keep a child repository outside its parent"
      return 1
      ;;
    esac
    case "$parent/" in "$child/"*)
      _children_fail "child $entry contains this repository; declare a separate repository beside the parent"
      return 1
      ;;
    esac
    for file in "$@"; do
      cmp -s "$file" "$child/$file" || {
        _children_fail "child $entry: $file differs from this repository's copy; copy this repository's $file into the child"
        return 1
      }
    done
    printf '%s\n' "$(yel7 "==> Build child repository $entry")"
    _children_run_build "$child" || {
      _children_fail "child $entry: build failed; fix the child repository and rerun ./build.sh"
      return 1
    }
    printf '\n'
  done
}

# _children_dirs prints "<entry><TAB><directory>" for each declared child,
# after validating gavel/children.txt. A missing child folder fails, since an
# override into it could not be matched.
_children_dirs() { # $1=build|prep|release
  local registry='gavel/children.txt' entry dir first=1
  [ -e "$registry" ] || return 0
  _children_validate "$registry" || return 1
  while IFS= read -r entry; do
    if [ "$first" -eq 1 ]; then
      first=0
      continue
    fi
    dir=$(cd "$entry" 2>/dev/null && pwd -P) || {
      printf '%s: child %s is missing; clone the child repository at %s, or remove its line from %s\n' "$1" "$entry" "$entry" "$registry" >&2
      return 1
    }
    printf '%s\t%s\n' "$entry" "$dir"
  done <"$registry"
}

# _children_owner prints the declared child entry whose directory holds path.
_children_owner() { # $1=_children_dirs output $2=path
  local resolved entry dir
  resolved=$(cd "$2" 2>/dev/null && pwd -P) || return 0
  while IFS="$(printf '\t')" read -r entry dir; do
    [ -n "$entry" ] || continue
    case "$resolved/" in "$dir/"*)
      printf '%s\n' "$entry"
      return 0
      ;;
    esac
  done <<EOF
$1
EOF
}

# _children_check_overrides stops prep or release when a local override from
# this stack's _child_override_candidates hook resolves to a declared child.
_children_check_overrides() { # $1=prep|release
  local label="$1" children candidates kind path entry found=0
  children=$(_children_dirs "$label") || return 1
  [ -n "$children" ] || return 0
  candidates=$(_child_override_candidates) || return 1
  while IFS="$(printf '\t')" read -r kind path; do
    [ -n "$kind" ] || continue
    entry=$(_children_owner "$children" "$path")
    [ -n "$entry" ] || continue
    printf '%s: %s %s builds against declared child %s; %s\n' "$label" "$kind" "$path" "$entry" "$(_child_override_recovery "$entry")" >&2
    found=1
  done <<EOF
$candidates
EOF
  [ "$found" -eq 0 ]
}

# --- end child repositories ---

# --- bare identifier scan ---
# Flags bare AC, AT, and IE identifiers in governed Markdown outside the places
# that the AGENTS.md bare-identifier rules allow. Governed Markdown is the root
# AGENTS.md, README.md, arch.md, plan.md, history.md, and CHANGELOG.md, plus
# every Markdown file under gavel/. A link counts by its own path. Every other
# Markdown file is outside the scan. A child repository gets no allowance, as
# its parent's AGENTS.md requires. Part numbers are not scanned because canon
# defines no written form for them.

# _bare_id_is_child succeeds when AGENTS.md is the gavel child pointer, whose
# sentence sits under the heading; a quote of it lower down does not count.
_bare_id_is_child() {
  [ -f AGENTS.md ] && head -n 3 AGENTS.md | LC_ALL=C grep '^This repository is a gavel child repository\.' >/dev/null
}

# _markdown_git streams paths untouched. Git can warn about an incomplete
# listing and still exit zero. Keep traces visible on their original channel.
_markdown_git() {
  (
    local paths line failed=0
    # Let Bash allocate a descriptor above the ones Git accepts for tracing.
    exec {paths}>&1 || return 1
    LC_ALL=C GIT_OPTIONAL_LOCKS=0 git "$@" 2>&1 >&"$paths" | {
      while IFS= read -r line || [ -n "$line" ]; do
        printf '%s\n' "$line" >&2
        case "$line" in warning:* | error:* | fatal:*) failed=1 ;; esac
      done
      [ "$failed" -eq 0 ]
    }
  )
}

# _list_files prints each tracked or unignored path that matches the glob,
# NUL-delimited. Outside a Git work tree it lists every match under the current
# directory except in .git, node_modules, and vendor.
_list_files() { # $1=glob
  if git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    if [ "$1" = '*.md' ]; then
      # Do not ask Git to open unrelated trees, including fixture directories.
      GIT_LITERAL_PATHSPECS=0 GIT_ICASE_PATHSPECS=0 _markdown_git \
        ls-files -z --cached --others --exclude-standard -- \
        AGENTS.md README.md arch.md plan.md history.md CHANGELOG.md ':(glob)gavel/**/*.md' \
        ':(exclude,glob)*.md/**' ':(exclude,glob)gavel/**/testdata' ':(exclude,glob)gavel/**/testdata/**'
    else
      git ls-files -z --cached --others --exclude-standard -- "$1"
    fi
  else
    find . \( -name .git -o -name node_modules -o -name vendor \) -prune -o \
      -name "$1" -type f -print0
  fi
}

# _bare_id_scan prints one "<path>:<line>: bare identifier <ID>; ..." line per
# finding in the current repository and fails if listing or reading files fails.
_bare_id_scan() {
  local child=0 rel ac_doc='^gavel/ac[0-9]+-[^/]+\.md$' files=()
  local parent failed=0
  if _bare_id_is_child; then child=1; fi
  while IFS= read -r -d '' rel; do
    rel="${rel#./}"
    case "$rel" in tests/fixtures/* | testdata/* | */testdata/*) continue ;; esac
    case "$rel" in
      AGENTS.md | README.md | arch.md | plan.md | history.md | CHANGELOG.md | gavel/*) ;;
      *) continue ;;
    esac
    if [ "$child" -eq 0 ]; then
      [ "$rel" != CHANGELOG.md ] || continue
      if [[ "$rel" =~ $ac_doc ]]; then continue; fi
    fi
    if [ -f "$rel" ]; then
      files+=("./$rel")
      continue
    fi
    # A deleted file is fine. The index can also name a tracked file below
    # an ignored directory that Git never tried to open.
    parent="$rel"
    while [[ $parent == */* ]]; do
      parent="${parent%/*}"
      if [ -d "$parent" ] && [ ! -x "$parent" ]; then
        printf 'bare identifier scan: cannot access directory %s\n' "$parent" >&2
        failed=1
        break
      fi
    done
  done < <(_list_files '*.md')
  # A failed producer or an unterminated final path also looks like EOF.
  wait "$!" || failed=1
  if [ "$failed" -ne 0 ] || [ -n "$rel" ]; then
    printf 'bare identifier scan: listing Markdown files failed; check access and retry\n' >&2
    return 1
  fi
  [ "${#files[@]}" -gt 0 ] || return 0
  LC_ALL=C awk -v child="$child" '
    function strip_historical(s,   out, i, rest, j) {
      out = ""
      while ((i = index(s, "<!--")) > 0) {
        rest = substr(s, i + 4)
        j = index(rest, "-->")
        if (j > 0 && rest ~ /^[ \t]*Historical:/) {
          out = out substr(s, 1, i - 1) " "
          s = substr(rest, j + 3)
        } else {
          out = out substr(s, 1, i + 3)
          s = rest
        }
      }
      return out s
    }
    {
      path = FILENAME
      sub(/^\.\//, "", path)
      line = $0
      template = 0
      plan = 0
      if (!child) {
        line = strip_historical(line)
        template = (path == "gavel/ac-template.md")
        plan = (path == "plan.md")
      }
      rest = line
      last = ""
      while (match(rest, /(AC|AT|IE)[0-9]+/)) {
        before = (RSTART > 1) ? substr(rest, RSTART - 1, 1) : last
        after = substr(rest, RSTART + RLENGTH, 1)
        id = substr(rest, RSTART, RLENGTH)
        last = substr(id, length(id), 1)
        rest = substr(rest, RSTART + RLENGTH)
        if (before ~ /[A-Za-z0-9_]/ || after ~ /[A-Za-z0-9_]/) continue
        if (template && id !~ /^IE/) continue
        if (plan && id ~ /^IE/) continue
        printf "%s:%d: bare identifier %s; use plain words or a placeholder such as AC<N>\n", path, FNR, id
      }
    }' "${files[@]}" || {
    printf 'bare identifier scan: reading Markdown failed; make every listed Markdown file readable and retry\n' >&2
    return 1
  }
}

# _bare_id_check runs the scan as one build or prep step and fails on a finding.
_bare_id_check() {
  local findings count places='identifiers belong only in CHANGELOG.md and gavel/ac<N>-<slug>.md, AC and AT also in gavel/ac-template.md, IE also in plan.md'
  printf '%s\n' "$(yel7 '==> Check markdown for bare AC, AT, and IE identifiers')"
  findings=$(_bare_id_scan) || return 1
  if [ -n "$findings" ]; then
    printf '%s\n' "$findings" | sed 's/^/    /'
    count=$(printf '%s\n' "$findings" | LC_ALL=C wc -l | tr -d ' ')
    ! _bare_id_is_child || places='a child repository allows them nowhere'
    printf 'bare identifier scan found %s issue(s); %s\n' "$count" "$places" >&2
    return 1
  fi
  printf '    %s\n' 'No bare AC, AT, or IE identifiers found.'
}
# --- end bare identifier scan ---

# --- plan.md check (one fragment in every build script) ---
# Checks plan.md against the cycle document's `## Notes`: each line holds at
# most 110 characters unless it sits in a fenced code block or the text after
# its indentation, list marker, and IE label is one word or one AC pointer; no
# line ends with the pointer arrow; `## Ideas To Explore` holds `### Deferred`,
# then `### Open`, and every IE item sits under one of them.
# plan.md also has no `## Product Direction`, which arch.md holds.
# Characters are the bytes outside 0x80 to 0xBF, so stock awk counts UTF-8.
# `## Ideas To Explore` also holds one `Highest IE number used: <N>` line above
# `### Deferred`: no IE item has a number above it, no two items share a
# number, and adjacent items have exactly one blank line between them. Against
# the plan.md at HEAD, the line's number never drops, and a new item's number
# is above the line at HEAD. No line in fenced code is an IE item or the line.

# _plan_scan prints one "plan.md:<line>: <problem>; <recovery>" line per finding
# and fails only when plan.md cannot be read. It skips the comparison with HEAD
# when git cannot read plan.md there or that file holds no line.
_plan_scan() {
  [ -f plan.md ] || return 0
  local head_plan
  head_plan=$(GIT_NO_LAZY_FETCH=1 git show HEAD:./plan.md 2>/dev/null) || head_plan=''
  printf '%s\n' "$head_plan" | LC_ALL=C awk -v direction=1 '
    function problem(line, text) { printf "plan.md:%d: %s\n", line, text }
    # ienumber reads the number of an IE item line.
    function ienumber(line,   s) {
      s = line
      sub(/^- IE/, "", s)
      sub(/:.*$/, "", s)
      return s + 0
    }
    # fenceline reads a fence line: a run of 3 or more backticks or tildes.
    # Only a bare run of the same mark, as long or longer, closes the block.
    function fenceline(line,   s, n, rest) {
      s = line
      sub(/^[ \t]*/, "", s)
      fc = substr(s, 1, 1)
      if (fc != "`" && fc != "~") return 0
      n = 0
      while (substr(s, n + 1, 1) == fc) n++
      if (n < 3) return 0
      rest = substr(s, n + 1)
      sub(/[ \t]+$/, "", rest)
      if (fc == "`" && index(rest, "`")) return 0
      fn = n
      finfo = (rest != "")
      return 1
    }
    { sub(/\r$/, "") }
    # The first input is the plan.md at HEAD. Note its line and its item numbers.
    pass == "head" {
      if (fenceline($0)) {
        if (fchar == "") { fchar = fc; fcount = fn }
        else if (fc == fchar && fn >= fcount && !finfo) fchar = ""
        next
      }
      if (fchar != "") next
      if ($0 ~ /^## /) hideas = ($0 == "## Ideas To Explore")
      else if (hideas && ($0 == "### Deferred" || $0 == "### Open")) hbelow = 1
      else if ($0 ~ /^Highest IE number used: [0-9]+$/ && hideas && !hbelow && !hhave) { hhave = 1; hnum = substr($0, 25) + 0 }
      else if ($0 ~ /^- IE[0-9]+: /) hitem[ienumber($0)] = 1
      next
    }
    FNR == 1 { fchar = "" }
    fenceline($0) {
      if (fchar == "") { fchar = fc; fcount = fn }
      else if (fc == fchar && fn >= fcount && !finfo) fchar = ""
      after = 0
      initem = 0
      next
    }
    fchar != "" { next }
    {
      rest = $0
      chars = length($0) - gsub(/[\200-\277]/, "", rest)
      if (chars > 110) {
        rest = $0
        sub(/^[ \t]*/, "", rest)
        sub(/^[-*+] /, "", rest)
        sub(/^IE[0-9]+: /, "", rest)
        if (index(rest, " ") && rest !~ /^→ gavel\/ac[0-9]+-[^ ]+\.md$/)
          problem(FNR, "line has " chars " characters; wrap it at a space within 110 characters")
      }
      if ($0 ~ /→[ \t]*$/) problem(FNR, "line ends with →; keep → and its pointer path on one line")
    }
    # Spacing: an item is its first line plus the indented lines that continue
    # it, and two items are adjacent when only blank lines separate them.
    {
      if ($0 ~ /^- IE[0-9]+: /) {
        if (after && blanks != 1)
          problem(FNR, "IE item follows the item above with " blanks " blank lines; keep exactly one blank line between adjacent IE items")
        after = 1
        initem = 1
        blanks = 0
      } else if ($0 == "") {
        if (after) blanks++
        initem = 0
      } else if (!(initem && $0 ~ /^[ \t]/)) {
        after = 0
        initem = 0
      }
    }
    /^Highest IE number used: [0-9]+$/ {
      if (!ideas || deferred || open) {
        misplaced = 1
        problem(FNR, "Highest IE number used line sits in the wrong place; move it into ## Ideas To Explore, above ### Deferred")
      } else if (have)
        problem(FNR, "second Highest IE number used line; keep one line above ### Deferred")
      else {
        have = 1
        highest = substr($0, 25) + 0
        highline = FNR
      }
    }
    /^## / {
      ideas = ($0 == "## Ideas To Explore")
      sub_ = ""
      if (ideas) { seen = 1; ideasline = FNR }
      if (direction && $0 == "## Product Direction")
        problem(FNR, "## Product Direction belongs in arch.md; move the section body to that section, right before ## Conventions")
      next
    }
    /^### / && ideas {
      sub_ = ""
      if ($0 == "### Deferred") {
        if (open) problem(FNR, "### Deferred follows ### Open; put ### Deferred first")
        deferred = 1
        sub_ = "deferred"
      } else if ($0 == "### Open") {
        open = 1
        sub_ = "open"
      }
      next
    }
    # Under ### Deferred and ### Open, an unindented line starts an IE item.
    ideas && sub_ != "" && $0 !~ /^(- IE[0-9]+: |[ \t]|$|Highest IE number used: )/ {
      problem(FNR, "line under ### " (sub_ == "open" ? "Open" : "Deferred") " does not start an IE item; start it with \"- IE<N>: \" or indent it to continue the item above")
    }
    /^- IE[0-9]+: / {
      if (!ideas || sub_ == "") problem(FNR, "IE item sits outside ### Deferred and ### Open; move it under one of them")
      k = ienumber($0)
      if (k in used)
        problem(FNR, "IE" k " repeats the number of an earlier item; number it one above the Highest IE number used line and raise that line")
      used[k] = 1
      items++
      itemnum[items] = k
      itemline[items] = FNR
    }
    END {
      if (!seen) problem(1, "no ## Ideas To Explore section; add it with ### Deferred and ### Open")
      else {
        if (!deferred) problem(ideasline, "## Ideas To Explore lacks ### Deferred; add it before ### Open")
        if (!open) problem(ideasline, "## Ideas To Explore lacks ### Open; add it after ### Deferred")
        if (!have && !misplaced)
          problem(ideasline, "## Ideas To Explore lacks a Highest IE number used line; add \"Highest IE number used: <N>\" above ### Deferred, with the highest IE number ever used")
      }
      if (have) {
        for (i = 1; i <= items; i++)
          if (itemnum[i] > highest)
            problem(itemline[i], "IE" itemnum[i] " is above Highest IE number used: " highest "; raise that line to the highest IE number")
      }
      if (hhave) {
        if (have && highest < hnum)
          problem(highline, "Highest IE number used dropped from " hnum " to " highest "; restore " hnum " or a higher number")
        for (i = 1; i <= items; i++)
          if (!(itemnum[i] in hitem) && itemnum[i] <= hnum)
            problem(itemline[i], "IE" itemnum[i] " is a new item, but the committed Highest IE number used is " hnum "; number it one above the line and raise the line")
      }
    }
  ' pass=head - pass=cur plan.md
}

# _plan_check runs the plan.md check as one build or prep step and fails on a
# finding.
_plan_check() {
  local findings count
  printf '\n%s\n' "$(yel7 '==> Check plan.md line width and layout')"
  if [ ! -f plan.md ]; then
    printf '    %s\n' 'No plan.md; nothing to check.'
    return 0
  fi
  findings=$(_plan_scan) || {
    printf 'plan.md check: reading plan.md failed; make plan.md readable and retry\n' >&2
    return 1
  }
  if [ -n "$findings" ]; then
    printf '%s\n' "$findings" | sed 's/^/    /'
    count=$(printf '%s\n' "$findings" | LC_ALL=C wc -l | tr -d ' ')
    printf 'plan.md check found %s issue(s)\n' "$count" >&2
    return 1
  fi
  printf '    %s\n' 'plan.md lines fit and its IE items sit under ### Deferred or ### Open.'
}
# --- end plan.md check ---

# --- CHANGELOG checks (one fragment in every build script) ---
# Checks CHANGELOG.md for the canonical heading and two-column table, finds an
# existing release row by its first cell, inserts the release row right after
# `| Unreleased | |`, and checks that row at release. Each function sets
# _prep_cl_err when it fails; the caller prints it.

_prep_cl_err=''

_tmp_root() { # print ${TMPDIR:-/tmp} without trailing slashes; empty when TMPDIR=/
  local root="${TMPDIR:-/tmp}"
  while [ "${root%/}" != "$root" ]; do
    root="${root%/}"
  done
  printf '%s\n' "$root"
}

_validate_changelog_shape() { # $1=path
  local path="$1"
  LC_ALL=C awk '
    NR == 1 && $0 != "# Changelog" { bad=1 }
    NR == 2 && $0 != "" { bad=1 }
    NR == 3 && $0 != "| Version | Summary |" { bad=1 }
    NR == 4 && $0 != "|---------|---------|" { bad=1 }
    NR == 5 && $0 != "| Unreleased | |" { bad=1 }
    NR >= 5 && $0 !~ /^\| [^|]+ \|(\\\||[^|])*\|$/ { bad=1 }
    END { if (NR < 5 || bad) exit 1 }
  ' "$path" || {
    _prep_cl_err="$path does not use the canonical changelog heading and two-column table shape"
    return 1
  }
}

# _validate_changelog_release_row passes the row through the environment, so a
# backslash in the message compares literally, as the insert writes it.
_validate_changelog_release_row() { # $1=path $2=version $3=message
  local path="$1" row="| $2 | $3 |"
  _validate_changelog_shape "$path" || return 1
  row="$row" LC_ALL=C awk '
    BEGIN { row = ENVIRON["row"] }
    $0 == row { count++; if (NR == 6) immediate=1 }
    END { if (count != 1 || !immediate) exit 1 }
  ' "$path" || {
    _prep_cl_err="$path must contain one exact release row immediately after Unreleased"
    return 1
  }
}

# Check before prep creates any files, then again in case a build replaced the log.
_prep_check_changelog_link() {
  if [ -L "$1" ]; then
    _prep_cl_err="$1 is a symbolic link; use a regular file for CHANGELOG.md"
    return 1
  fi
}

# _changelog_prep_check fails before any prep write when path is missing,
# breaks the shape, or has a row whose first cell is the version.
_changelog_prep_check() { # $1=path $2=vstripped
  local path="$1" version="$2" count
  _prep_cl_err=''
  if [ ! -f "$path" ]; then
    _prep_cl_err='no canonical CHANGELOG.md target was found'
    return 1
  fi
  _validate_changelog_shape "$path" || return 1
  count=$(LC_ALL=C awk -F'|' -v version="$version" '
    { value=$2; gsub(/^[[:space:]]+|[[:space:]]+$/, "", value); if (value == version) count++ }
    END { print count+0 }' "$path")
  if [ "$count" -ne 0 ]; then
    _prep_cl_err="$path already has a row for $version (prep is not idempotent on CHANGELOG)"
    return 1
  fi
}

_prep_apply_changelog_insert() { # $1=path $2=vstripped $3=message
  local path="$1" v="$2" msg="$3"
  _prep_check_changelog_link "$path" || return 1
  _validate_changelog_shape "$path" || return 1
  local tmp row
  tmp=$(mktemp "$(_tmp_root)/prep-cl.XXXXXX")
  row="| $v | $msg |"
  if ! row="$row" awk '
    BEGIN { row = ENVIRON["row"] }
    { print }
    !done && /^\| Unreleased \|/ { print row; done = 1 }
  ' "$path" >"$tmp"; then
    rm -f "$tmp"; _prep_cl_err="awk failed on $path"; return 1
  fi
  if ! cat "$tmp" 2>/dev/null >"$path"; then rm -f "$tmp"; _prep_cl_err="write failed: $path"; return 1; fi
  rm -f "$tmp"
}
# --- end CHANGELOG checks ---

# --- AC cleanup (one fragment in every build script) ---
# Parses AC references from the release message, selects one gavel/ac<N>-*.md
# file per reference, and deletes the selected files. A function that fails
# prints why and returns non-zero.

# An AC number glued to a letter, digit, or underscore is part of a word. sed
# doubles each other character, so two references can share a separator.
_prep_parse_ac_refs() { # $1=message -> sorted unique AC numbers, one per line
  printf '%s\n' "$1" | LC_ALL=C sed 's/[^A-Za-z0-9_]/&&/g' |
    LC_ALL=C grep -oE '(^|[^A-Za-z0-9_])AC[0-9]+([^A-Za-z0-9_]|$)' | LC_ALL=C tr -cd '0-9\n' | LC_ALL=C sort -n -u || true
}

_prep_find_ac_files() { # $1=root $2=acnums -> sorted gavel/ac<N>-*.md paths
  local root="$1" acnums="$2"
  [ -n "$acnums" ] || return 0
  local f name num
  for f in "$root"/gavel/ac*.md; do
    [ -f "$f" ] || continue
    name=$(basename "$f")
    [ "$name" = "ac-template.md" ] && continue
    case "$name" in
    ac[0-9]*-*.md) num=$(printf '%s' "$name" | sed -E 's/^ac([0-9]+)-.*/\1/') ;;
    *) continue ;;
    esac
    if grep -qx "$num" <<< "$acnums"; then
      printf '%s\n' "$f"
    fi
  done | LC_ALL=C sort
}

_prep_validate_ac_selection() { # $1=root $2=acnums $3=acfiles
  local root="$1" acnums="$2" acfiles="$3" number count path name
  while IFS= read -r number; do
    [ -n "$number" ] || continue
    count=0
    while IFS= read -r path; do
      [ -n "$path" ] || continue
      name=$(basename "$path")
      case "$name" in ac"$number"-*.md) count=$((count + 1)) ;; esac
    done <<EOF
$acfiles
EOF
    if [ "$count" -ne 1 ]; then
      printf 'prep: AC%s must select exactly one gavel/ac%s-*.md file; found %d\n' "$number" "$number" "$count" >&2
      return 1
    fi
  done <<EOF
$acnums
EOF
}

_prep_delete_ac_files() { # $1=acfiles(newline-sep)
  local path
  while IFS= read -r path; do
    [ -n "$path" ] || continue
    rm -- "$path" || {
      printf 'prep: delete %s: failed\n' "$path" >&2
      return 1
    }
    printf 'prep: deleted %s\n' "$path"
  done <<EOF
$1
EOF
}
# --- end AC cleanup ---

# --- release core (one fragment in every build script) ---
# Go's release and prep safety checks, shared by every stack. Release records
# the candidate tree before approval, refuses a later change, verifies the
# staged and committed trees, reuses an approved commit on a rerun, and tags
# only verified HEAD. Prep compares the paths it changed with the ones it
# planned. Each stack defines _release_stack_validate,
# _release_stack_sequence, _release_stack_after_commit, _release_stack_tag,
# _release_validate_prepared, _rel_choose_branch_push and _failure.

_git_err=''
_rel_tag_for_recovery=''
_rel_tag_annotate="${_rel_tag_annotate:-0}" # DOC sets 1 for an annotated tag
_release_core_dir=''
_release_after_commit_done=''
_prep_owned_dir=''
_prep_before_tree=''
_prep_after_tree=''
_prep_required_paths=''

_go_quote() {
  printf '%s' "$1" | LC_ALL=C awk '
    BEGIN { for (i = 1; i < 256; i++) ord[sprintf("%c", i)] = i; printf "\"" }
    { if (NR > 1) printf "\\n"
      n = length($0)
      for (i = 1; i <= n; i++) {
        c = substr($0, i, 1); b = ord[c]
        if (c == "\\") printf "\\\\"
        else if (c == "\"") printf "\\\""
        else if (b == 7) printf "\\a"
        else if (b == 8) printf "\\b"
        else if (b == 9) printf "\\t"
        else if (b == 10) printf "\\n"
        else if (b == 11) printf "\\v"
        else if (b == 12) printf "\\f"
        else if (b == 13) printf "\\r"
        else if (b < 32 || b == 127) printf "\\x%02x", b
        else printf "%s", c
      }
    }
    END { printf "\"" }
  '
}

_run_git() {
  local name="$1"
  shift
  printf '%s %s\n' "$(yel7 'running:')" "$(grn3 "git $*")"
  local rc=0
  git "$@" || rc=$?
  if [ "$rc" -ne 0 ]; then
    _git_err="$name failed: exit status $rc"
    return 1
  fi
}

_rel_step() {
  local name="$1" completed="$2"
  shift 2
  if _run_git "$name" "$@"; then
    return 0
  fi
  _recovery_error "$name" "$_rel_tag_for_recovery" "$completed" "$_git_err" >&2
  return 1
}

_recovery_error() {
  local step="$1" tag="$2" completed="$3" giterr="$4"
  printf '%s failed: %s\n' "$step" "$giterr"
  [ -z "$completed" ] && return 0
  printf '\ncompleted before failure: %s\n' "$completed"
  case ",$completed," in
  *", git push tag,"*)
    printf '\nrecovery: tag %s was pushed but the branch push failed\n' "$tag"
    printf '  to retry: git %s\n' "${_rel_push_branch_args[*]}"
    ;;
  *", git tag,"*)
    printf '\nrecovery: tag %s exists locally but was not pushed\n' "$tag"
    printf '  to retry push: git push origin %s && git %s\n' "$tag" "${_rel_push_branch_args[*]}"
    printf '  to remove tag: git tag -d %s\n' "$tag"
    ;;
  *"git commit"*)
    printf '\nrecovery: the approved release commit exists without tag %s\n' "$tag"
    printf '  fix the reported problem, then rerun the same release command\n'
    ;;
  *"git add"*)
    printf '\nrecovery: the repository index may contain the approved candidate\n'
    printf '  inspect the index and working tree before retrying the release command\n'
    ;;
  esac
}

# Require an independent check for a missing ref. An empty directory listing
# alone can also mean that Git could not enumerate a branch directory.
_branch_ref_is_missing() {
  local rc=0 path
  git show-ref --exists "$1" 2>/dev/null || rc=$?
  case "$rc" in
    2) return 0 ;;
    129) ;; # Older Git does not recognize --exists.
    *) return 1 ;;
  esac

  # On older Git, check the named ref directly, including packed refs.
  # Do not treat a broken loose ref or an inaccessible path as absent.
  rc=0
  git show-ref --verify --quiet "$1" 2>/dev/null || rc=$?
  (( rc == 1 )) || return 1
  path=$(git rev-parse --git-path "$1") || return 1
  [[ -n $path && ! -e $path && ! -L $path ]] || return 1
  while [[ $path == */* ]]; do
    path=${path%/*}
    [[ -e $path || -L $path ]] || continue
    [[ -d $path && -x $path ]] || return 1
    break
  done
}

# Check branch policy and return both parts of HEAD. Go prep also accepts
# a detached commit. Release always requires an attached branch.
_checked_head() { # $1=prefix $2=branch variable $3=commit variable [$4=allow-detached]
  local -n branch_ref=$2 commit_id=$3
  local rc=0 branch want listed
  branch_ref=$(git symbolic-ref -q HEAD 2>/dev/null) || rc=$?
  if (( rc == 1 )); then
    if [ "${4:-}" != allow-detached ]; then
      _failure "$1: HEAD is detached; check out the release branch and rerun the $1 command"
      return 1
    fi
  elif (( rc != 0 )) || [[ $branch_ref != refs/heads/* ]]; then
    _failure "$1: cannot read the current branch"
    return 1
  else
    branch=${branch_ref#refs/heads/}
    want=$(git symbolic-ref -q refs/remotes/origin/HEAD 2>/dev/null) || rc=$?
    case "$rc" in
      0) want=${want#refs/remotes/origin/} ;;
      1) want=main ;;
      *) _failure "$1: cannot read the default branch for origin"; return 1 ;;
    esac
    if [ "$branch" != "$want" ]; then
      _failure "$1: branch $branch is not the release branch $want; check out $want and rerun"
      return 1
    fi
  fi

  # Resolve HEAD independently of the listing. Only a quiet missing revision,
  # an empty listing and a confirmed absent branch can mean a first commit.
  rc=0
  commit_id=$(git rev-parse --verify --quiet 'HEAD^{commit}' 2>/dev/null) || rc=$?
  if [ -n "$branch_ref" ]; then
    if ! listed=$(git for-each-ref --format='%(objectname)' -- "$branch_ref"); then
      _failure "$1: cannot read HEAD"
      return 1
    fi
    if (( rc == 1 )) && [ -z "$commit_id$listed" ] && _branch_ref_is_missing "$branch_ref"; then
      return 0
    fi
    if [ "$listed" != "$commit_id" ]; then
      _failure "$1: cannot read HEAD consistently with $branch_ref"
      return 1
    fi
  fi
  if (( rc != 0 )) || [ -z "$commit_id" ]; then
    _failure "$1: cannot read HEAD"
    return 1
  fi
}

_empty_tree() {
  git hash-object -t tree /dev/null 2>/dev/null
}

_capture_worktree_tree() { # $1=index path $2=error prefix $3=checked commit, empty before the first commit
  local index="$1" prefix="$2" base="$3" tree
  rm -f -- "$index"
  if [ -n "$base" ]; then
    GIT_INDEX_FILE="$index" git read-tree "$base" >/dev/null 2>&1 || {
      _failure "$prefix: initialize temporary candidate index failed"
      return 1
    }
  fi
  GIT_INDEX_FILE="$index" git add -A -- . >/dev/null 2>&1 || {
    _failure "$prefix: capture candidate files in temporary index failed"
    return 1
  }
  tree=$(GIT_INDEX_FILE="$index" git write-tree 2>/dev/null) || {
    _failure "$prefix: write candidate tree failed"
    return 1
  }
  printf '%s' "$tree"
}

_verify_release_commit() { # $1=approved tree $2=message
  local approved_tree="$1" message="$2" committed_tree status
  committed_tree=$(git rev-parse 'HEAD^{tree}' 2>/dev/null) || {
    _failure 'release: resolve committed tree failed'
    return 1
  }
  [ "$committed_tree" = "$approved_tree" ] || {
    _failure 'release: new commit differs from the approved candidate tree'
    return 1
  }
  [ "$(git show -s --format=%B HEAD 2>/dev/null)" = "$message" ] || {
    _failure 'release: new commit message differs from the approved release message'
    return 1
  }
  status=$(git status --porcelain --untracked-files=all 2>/dev/null) || {
    _failure 'release: cannot read Git status after commit'
    return 1
  }
  [ -z "$status" ] || {
    _failure 'release: working tree is not clean after commit'
    return 1
  }
}

_release_core_run() { # $1=tag $2=message; needs _release_core_dir
  local tag="$1" message="$2" candidate_tree approved_head='' base_tree retry=0 status
  _rel_tag_for_recovery="$tag"

  _release_stack_validate "$tag" "$message" || return 1
  local approved_branch current_branch current_head
  _checked_head release approved_branch approved_head || return 1
  _rel_choose_branch_push
  _release_validate_prepared "$tag" "$message" || return 1
  candidate_tree=$(_capture_worktree_tree "$_release_core_dir/candidate.index" release "$approved_head") || return 1
  status=$(git status --porcelain --untracked-files=all 2>/dev/null) || {
    _failure 'release: inspect index and working tree failed'
    return 1
  }
  # A repository with no commits has no HEAD: the release creates the first
  # commit, so the candidate is compared with the empty tree and never retried.
  if [ -z "$approved_head" ]; then
    base_tree=$(_empty_tree) || {
      _failure 'release: resolve the empty tree failed; check the Git installation and retry'
      return 1
    }
  else
    base_tree=$(git rev-parse "$approved_head^{tree}" 2>/dev/null) || {
      _failure 'release: cannot read the tree at HEAD'
      return 1
    }
  fi
  if [ -n "$approved_head" ] && [ -z "$status" ]; then
    if [ "$(git show -s --format=%B HEAD 2>/dev/null)" != "$message" ]; then
      _failure 'release: clean tree is not a retry because the full HEAD commit message differs from the release message'
      return 1
    fi
    retry=1
  elif [ "$candidate_tree" = "$base_tree" ]; then
    _failure 'release: no candidate tree changes are available to commit'
    return 1
  fi
  # The release command names the tree prep left; a retry's commit holds it.
  if [ -n "$_rel_prepared_tree" ]; then
    local release_tree="$candidate_tree"
    [ "$retry" -eq 0 ] || release_tree="$base_tree"
    [ "$release_tree" = "$_rel_prepared_tree" ] || {
      _failure 'release: the files differ from the tree prep prepared; undo the changes made since prep and rerun the release command'
      return 1
    }
  fi

  printf '%s %s\n' "$(yel7 'release tag:')" "$(grn3 "$tag")"
  printf '%s %s\n' "$(yel7 'release message:')" "$(grn3 "$(_go_quote "$message")")"
  printf '%s %s\n' "$(yel7 'remote:')" "$(cya4 'origin')"
  if [ "$retry" -eq 1 ]; then
    printf '%s\n' "$(yel7 "$(printf '\nRetry commit files:')")"
    git diff-tree --no-commit-id --name-status -r HEAD || return 1
  elif [ -n "$approved_head" ]; then
    printf '%s\n' "$(yel7 "$(printf '\nCandidate tree files:')")"
    git diff --name-status HEAD "$candidate_tree" || return 1
  else
    printf '%s\n' "$(yel7 "$(printf '\nCandidate tree files:')")"
    git diff --name-status "$base_tree" "$candidate_tree" || return 1
  fi

  printf '%s\n' "$(yel7 "$(printf '\nrelease sequence:')")"
  if [ "$retry" -eq 1 ]; then
    printf '%s\n' '- reuse the displayed clean HEAD commit'
  else
    printf '%s\n' '- git add -A and verify the staged tree'
    printf -- '- git commit --cleanup=verbatim -m %s and verify the committed tree\n' "$(_go_quote "$message")"
  fi
  _release_stack_sequence
  if [ "$_rel_tag_annotate" -eq 1 ]; then
    printf -- '- git tag -a %s -m %s --cleanup=verbatim\n' "$tag" "$(_shell_quote "$message")"
  else
    printf '%s\n' "- git tag $tag"
  fi
  printf '%s\n' "- git push origin $tag"
  printf '%s\n' "- git ${_rel_push_branch_args[*]}"

  printf '%s' "$(yel7 'Review the file list and sequence above. Proceed with release? (y/N): ')"
  local answer=''
  if [ "$_rel_assume_yes" -eq 1 ]; then
    answer=y
    printf '%s\n' 'y (--yes)'
  else
    IFS= read -r answer || true
  fi
  case "$answer" in
  y | Y) ;;
  *)
    printf 'release aborted\n' >&2
    return 1
    ;;
  esac

  _checked_head release current_branch current_head || return 1
  if [ "$current_branch" != "$approved_branch" ]; then
    _failure 'release: branch changed after approval'
    return 1
  fi
  if [ "$current_head" != "$approved_head" ]; then
    _failure 'release: HEAD changed after approval'
    return 1
  fi

  local current_tree completed=''
  if [ "$retry" -eq 1 ]; then
    status=$(git status --porcelain --untracked-files=all 2>/dev/null) || {
      _failure 'release: cannot read Git status on retry'
      return 1
    }
    [ -z "$status" ] || {
      _failure 'release: retry tree changed after approval'
      return 1
    }
    [ "$(git show -s --format=%B HEAD 2>/dev/null)" = "$message" ] || {
      _failure 'release: retry commit message changed after approval'
      return 1
    }
    _release_validate_prepared "$tag" "$message" || return 1
    completed='git commit (retry)'
  else
    current_tree=$(_capture_worktree_tree "$_release_core_dir/recheck.index" release "$current_head") || return 1
    [ "$current_tree" = "$candidate_tree" ] || {
      _failure 'release: candidate tree changed after approval; nothing was staged'
      return 1
    }
    _rel_step 'git add' "$completed" add -A -- . || return 1
    completed='git add'
    [ "$(git write-tree 2>/dev/null)" = "$candidate_tree" ] || {
      _failure 'release: staged tree differs from the approved candidate; inspect the index before retrying'
      return 1
    }
    _rel_step 'git commit' "$completed" commit --cleanup=verbatim -m "$message" || return 1
    completed='git add, git commit'
    _verify_release_commit "$candidate_tree" "$message" || {
      local undo='git update-ref -d HEAD'
      [ -z "$approved_head" ] || undo="git reset --soft $approved_head"
      _failure "recovery: no tag or push was attempted; to undo the release commit and keep its files, run:"
      _failure "  $undo"
      return 1
    }
  fi

  _release_after_commit_done=''
  _release_stack_after_commit "$tag" || return 1
  [ -z "$_release_after_commit_done" ] || completed="$completed, $_release_after_commit_done"
  _release_stack_tag "$tag" "$message" "$completed" || return 1
  completed="$completed, git tag"
  [ "$(git rev-parse "$tag^{commit}" 2>/dev/null)" = "$(git rev-parse HEAD 2>/dev/null)" ] || {
    _failure 'release: created tag does not identify verified HEAD; push was not attempted'
    return 1
  }
  _rel_step 'git push tag' "$completed" push origin "$tag" || return 1
  completed="$completed, git push tag"
  _rel_step 'git push branch' "$completed" "${_rel_push_branch_args[@]}" || return 1
}

# _release_temp_root resolves a writable temporary root outside the worktree,
# including when TMPDIR is relative or points through a symbolic link.
_release_temp_root() { # $1=operation for failure context
  local operation="$1" worktree candidate resolved
  worktree=$(git rev-parse --show-toplevel 2>/dev/null) || worktree="$PWD"
  worktree=$(cd "$worktree" && pwd -P) || return 1
  for candidate in "${TMPDIR:-/tmp}" /tmp /var/tmp; do
    resolved=$(cd "$candidate" 2>/dev/null && pwd -P) || continue
    [ -w "$resolved" ] || continue
    case "$resolved/" in "$worktree/"*) continue ;; esac
    printf '%s\n' "$resolved"
    return 0
  done
  _failure "$operation: no writable temporary directory outside the worktree; set TMPDIR to an external writable directory and retry"
  return 1
}

_cleanup_prep_owned() {
  local path="$_prep_owned_dir"
  _prep_owned_dir=''
  [ -z "$path" ] || [ ! -d "$path" ] || rm -rf -- "$path"
}

_prep_signal_exit() { # $1=conventional signal exit status
  local status="$1"
  trap - EXIT HUP INT TERM
  if ! _cleanup_prep_owned; then :; fi
  exit "$status"
}

_prep_expected_paths() { # root vtargets ctargets acfiles
  local root="$1" vtargets="$2" ctargets="$3" acfiles="$4" path kind tab
  tab=$(printf '\t')
  {
    while IFS="$tab" read -r path kind; do
      [ -z "$path" ] || printf '%s\n' "${path#"$root"/}"
    done <<EOF
$vtargets
EOF
    while IFS= read -r path; do
      [ -z "$path" ] || printf '%s\n' "${path#"$root"/}"
    done <<EOF
$ctargets
EOF
    while IFS= read -r path; do
      [ -z "$path" ] || printf '%s\n' "${path#"$root"/}"
    done <<EOF
$acfiles
EOF
  } | LC_ALL=C sort -u
}

_prep_verify_shared_result() { # ctargets version message acfiles
  local ctargets="$1" version="$2" message="$3" acfiles="$4"
  local path
  while IFS= read -r path; do
    [ -n "$path" ] || continue
    _validate_changelog_release_row "$path" "$version" "$message" || {
      printf 'prep: %s\n' "$_prep_cl_err" >&2
      return 1
    }
  done <<EOF
$ctargets
EOF
  while IFS= read -r path; do
    [ -n "$path" ] || continue
    if [ -e "$path" ] || [ -L "$path" ]; then
      printf 'prep: planned AC deletion remains: %s\n' "$path" >&2
      return 1
    fi
  done <<EOF
$acfiles
EOF
}

# _prep_plan_begin captures the tree before prep's first write and lists the
# paths prep must change.
_prep_plan_begin() { # root vtargets ctargets acfiles
  _prep_before_tree=$(_capture_worktree_tree "$_prep_owned_dir/before.index" prep "$_prep_base") || return 1
  _prep_required_paths=$(_prep_expected_paths "$1" "$2" "$3" "$4")
}

# The planned lists use one path per line. Git can report any filename,
# including a newline. Never split a Git path or interpret it as a pattern.
_prep_has_path() {
  local wanted="$1" path
  shift
  for path in "$@"; do
    [ "$path" = "$wanted" ] && return 0
  done
  return 1
}

_prep_check_planned_paths() { # before after required optional (literal paths, one per line)
  local before="$1" after="$2" required="$3" optional="$4" path pattern allowed bad=0
  local names="$_prep_owned_dir/changed-paths"
  local -a actual=() planned=()
  # Keep the NUL separators and check the exit status even after partial output.
  git diff --no-renames --name-only -z "$before" "$after" >"$names" 2>/dev/null || {
    printf 'prep: compare planned and resulting trees failed\n' >&2
    return 1
  }
  mapfile -d '' -t actual <"$names" || return 1
  mapfile -t planned <<< "$required" || return 1
  for path in "${planned[@]}"; do
    [ -n "$path" ] || continue
    _prep_has_path "$path" "${actual[@]}" || bad=1
  done
  for path in "${actual[@]}"; do
    _prep_has_path "$path" "${planned[@]}" && continue
    allowed=0
    while IFS= read -r pattern; do
      [ -n "$pattern" ] || continue
      [ "$path" = "$pattern" ] && allowed=1
    done <<< "$optional"
    [ "$allowed" -eq 1 ] || bad=1
  done
  if [ "$bad" -ne 0 ]; then
    printf 'prep: resulting paths differ from the planned transformations\nplanned:\n%s\nresult:\n' "$required" >&2
    printf '%q\n' "${actual[@]}" >&2
    return 1
  fi
}

# _prep_plan_verify captures the tree after prep's last write and any
# post-change build, then checks the changed paths, the CHANGELOG rows, and
# the AC deletions.
_prep_plan_verify() { # ctargets version message acfiles optional
  _prep_after_tree=$(_capture_worktree_tree "$_prep_owned_dir/after.index" prep "$_prep_base") || return 1
  _prep_check_planned_paths "$_prep_before_tree" "$_prep_after_tree" "$_prep_required_paths" "$5" || return 1
  _prep_verify_shared_result "$1" "$2" "$3" "$4"
}

# _prep_release_class prints the release class of a version: dated release for
# a dated vYY.MM.DDa version; otherwise MAJOR, MINOR, or PATCH by the first
# part that differs from the tag git describe reports, or first release when
# that tag is missing or is not strict vX.Y.Z without leading zeros.
_prep_release_class() { # $1=version
  local latest old new part a b
  if printf '%s' "$1" | LC_ALL=C grep -Eq '^v[0-9]{2}\.(0[1-9]|1[0-2])\.(0[1-9]|[12][0-9]|3[01])[a-z]$'; then
    printf 'dated release'
    return 0
  fi
  latest=$(git describe --tags --abbrev=0 2>/dev/null) || latest=''
  local strict='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
  if ! printf '%s' "$latest" | LC_ALL=C grep -Eq "$strict" ||
    ! printf '%s' "$1" | LC_ALL=C grep -Eq "$strict"; then
    printf 'first release'
    return 0
  fi
  old="${latest#v}."
  new="${1#v}."
  for part in MAJOR MINOR PATCH; do
    # Compare digit strings, which strict SemVer keeps free of leading zeros,
    # so no part can overflow.
    a="${old%%.*}" b="${new%%.*}"
    if [ "$a" != "$b" ]; then
      printf '%s' "$part"
      return 0
    fi
    old="${old#*.}"
    new="${new#*.}"
  done
  printf 'PATCH'
}

# _prep_emit_package_report prints the lean Package report after a prep that
# wrote files. The agent replaces the literal <reason> with the version reason.
_prep_emit_package_report() { # $1=version $2=message
  printf '\nPackage complete: %s, %s because <reason>.\n\n' "$1" "$(_prep_release_class "$1")"
  printf 'Run below to release:\n./build.sh %s %s --tree=%s\n' "$1" "$(_shell_quote "$2")" "$_prep_after_tree"
}

# --- end release core ---

_release_core_main() { # $1=tag $2=message
  local rc=0 temp_root
  temp_root=$(_release_temp_root release) || return 1
  _release_core_dir=$(mktemp -d "$temp_root/gavel-release.XXXXXX") || {
    _failure 'release: create invocation-owned temporary directory failed'
    return 1
  }
  local TMPDIR="$temp_root"
  export TMPDIR
  trap '_release_core_cleanup' EXIT
  trap '_release_core_signal_exit 129' HUP
  trap '_release_core_signal_exit 130' INT
  trap '_release_core_signal_exit 143' TERM
  _release_core_run "$1" "$2" || rc=$?
  _release_core_cleanup
  trap - EXIT HUP INT TERM
  return "$rc"
}

_release_core_cleanup() {
  [ -z "$_release_core_dir" ] || [ ! -d "$_release_core_dir" ] || rm -rf -- "$_release_core_dir"
  _release_core_dir=''
}

_release_core_signal_exit() { # $1=conventional signal exit status
  trap - EXIT HUP INT TERM
  _release_core_cleanup
  exit "$1"
}

_prep_owned_open() {
  local temp_root
  temp_root=$(_release_temp_root prep) || return 1
  _prep_owned_dir=$(mktemp -d "$temp_root/gavel-prep.XXXXXX") || {
    printf 'prep: create invocation-owned temporary directory failed\n' >&2
    return 1
  }
  export TMPDIR="$temp_root"
  trap '_cleanup_prep_owned' EXIT
  trap '_prep_signal_exit 129' HUP
  trap '_prep_signal_exit 130' INT
  trap '_prep_signal_exit 143' TERM
}

_prep_owned_close() {
  _cleanup_prep_owned
  trap - EXIT HUP INT TERM
}

# --- drift notice (one fragment in every build script) ---
# _drift_notice prints one line to descriptor 3 when the gavel file on PATH is
# newer than the version in this project's AGENTS.md ownership line and its
# gavel drift names a file here. main passes the build's stderr as 3 and
# discards the check's own stderr, so no probe or shell message reaches the
# build. It uses only local files and commands and leaves the build's status
# alone. gavel's own source tree skips it.
_drift_notice() {
  local LC_ALL=C nl=$'\n'
  local semver='(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)'
  local owner reply line gavel module i a b words=() project=() installed=()
  owner='^`gavel` v'"$semver"' owns '
  # An unreadable go.mod cannot name gavel, so the check goes on.
  if [ -f cmd/gavel/main.go ] && [ -f go.mod ] && [ -r go.mod ]; then
    # A last line without a newline still counts.
    while read -r -a words || [ "${#words[@]}" -gt 0 ]; do
      if [ "${words[0]:-}" = module ]; then
        module=${words[1]:-}
        module=${module%$'\r'}
        [[ $module != \"*\" ]] || module=${module:1:-1}
        [ "$module" != github.com/queone/gavel ] || return 0
        break
      fi
    done <go.mod
  fi
  [ -f AGENTS.md ] && [ -r AGENTS.md ] || return 0
  while IFS= read -r line || [ -n "$line" ]; do
    line=${line%$'\r'}
    [ "$line" != '## Project Rules' ] || break
    if [[ $line =~ $owner ]]; then
      project=("${BASH_REMATCH[1]}" "${BASH_REMATCH[2]}" "${BASH_REMATCH[3]}")
      break
    fi
  done <AGENTS.md
  [ "${#project[@]}" -eq 3 ] || return 0
  # type -P finds only a file on PATH, never a shell function.
  gavel=$(type -P gavel) || return 0
  # Each reply keeps its exact bytes and ends with gavel's own status on a line
  # of its own. tr turns a NUL byte, which Bash would drop, into a record
  # separator, which fails the reply. Neither command gets descriptor 3.
  reply=$("$gavel" version </dev/null 2>/dev/null 3>&- | tr '\000' '\036' 2>/dev/null 3>&-; printf '\n%s' "${PIPESTATUS[0]}")
  [[ $reply =~ ^gavel\ v${semver}${nl}${nl}0$ ]] || return 0
  installed=("${BASH_REMATCH[1]}" "${BASH_REMATCH[2]}" "${BASH_REMATCH[3]}")
  # Only a newer gavel runs drift. The numbers have no leading zeros, so a
  # longer one is larger, and at equal length byte order decides, at any size.
  for i in 0 1 2; do
    a=${installed[i]} b=${project[i]}
    if [ "$a" = "$b" ]; then
      [ "$i" -lt 2 ] || return 0
      continue
    fi
    if [ "${#a}" -gt "${#b}" ] || { [ "${#a}" -eq "${#b}" ] && [[ $a > $b ]]; }; then
      break
    fi
    return 0
  done
  reply=$("$gavel" drift </dev/null 2>/dev/null 3>&- | tr '\000' '\036' 2>/dev/null 3>&-; printf '\n%s' "${PIPESTATUS[0]}")
  [[ $reply != *$'\036'* ]] && [ "${reply##*$'\n'}" = 1 ] || return 0
  reply=${reply%$'\n'*}
  while IFS= read -r line; do
    if [[ $line == 'drift '?* ]]; then
      printf 'build.sh: gavel v%s.%s.%s on PATH finds drift in this project, which has gavel v%s.%s.%s; ask the Director about gavel update\n' \
        "${installed[@]}" "${project[@]}" >&3
      return 0
    fi
  done <<<"$reply"
}
# --- end drift notice ---

main() {
  _color_init
  _drift_notice 3>&2 2>/dev/null || :

  if [ "${1:-}" = prep ]; then
    shift
    prep_main "$@"
    return $?
  fi
  if [[ ${1:-} =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    rel_main "$@"
    return $?
  fi
  build_main "$@"
}

if [ "${BASH_SOURCE[0]}" = "${0}" ]; then
  main "$@"
fi
