#!/usr/bin/env bash
if (( BASH_VERSINFO[0] < 5 )); then
    echo "drift.sh requires Bash 5 or later" >&2
    exit 2
fi
set -u
export LC_ALL=C GIT_NO_LAZY_FETCH=1

usage() {
    cat <<'EOF'
Usage: ./drift.sh [PATH ...]
Check Go and Rust copies against the latest local gavel release without changing them.
No paths: check gavel and the siblings in $XDG_CONFIG_HOME/gavel/adopters.txt.
Paths: check only the folders supplied.
Exit: 0 match, 1 drift, 2 incomplete check or invalid input.
EOF
}

fail() {
    printf 'Incomplete check: %s\n' "$*" >&2
    exit 2
}

if (( $# == 1 )); then
    case "$1" in
        -h|'-?'|--help) usage; exit 0 ;;
    esac
fi
for path in "$@"; do
    [[ -n $path && $path != -* ]] || { usage >&2; exit 2; }
done

unset CDPATH GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR GIT_INDEX_FILE GIT_OBJECT_DIRECTORY GIT_ALTERNATE_OBJECT_DIRECTORIES
root=$(cd -P -- "$(dirname -- "$0")" && pwd -P) || fail "cannot locate gavel"
tags=$(git -C "$root" tag --list --sort=-version:refname) || fail "cannot list gavel tags"
tag=
while IFS= read -r candidate; do
    if [[ $candidate =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
        tag=$candidate
        break
    fi
done <<< "$tags"
[[ -n $tag ]] || fail "no local gavel release tag"
commit=$(git -C "$root" rev-parse --verify "refs/tags/$tag^{commit}") || fail "cannot resolve $tag"
printf 'gavel %s\n' "$tag"

scratch=$(mktemp -d) || fail "cannot create temporary folder"
trap '
    rm -f -- "$scratch/master" "$scratch/shared" "$scratch/copy"
    rmdir -- "$scratch"
' EXIT
status=0
report() {
    if (( $1 == 2 )); then
        printf 'Incomplete check: %s: %s\n' "$2" "$3" >&2
    else
        printf 'Drift: %s: %s\n' "$2" "$3"
    fi
    if (( $1 > status )); then status=$1; fi
}

# Keep bytes above the first heading. Distinguish a lost heading from a read failure.
prefix() {
    grep -aFx "$1" "$2" >/dev/null || return $?
    sed "/^$1\$/,\$d" "$2" > "$3" || return 2
}

check_copy() {
    local file=$1 copy=$1 heading=$2 master=$3 parent=${1%/*}
    if [[ ! -e $file && ! -L $file ]]; then
        if [[ ( -e $parent || -L $parent ) && ( ! -d $parent || ! -x $parent ) ]]; then
            report 2 "$file" "cannot access parent folder"
        else
            report 1 "$file" "missing copy"
        fi
        return
    fi
    if [[ ! -f $file || ! -r $file ]]; then
        report 2 "$file" "cannot read copy"
        return
    fi
    if [[ -n $heading ]]; then
        copy=$scratch/copy
        prefix "$heading" "$file" "$copy" || {
            case $? in
                1) report 1 "$file" "missing $heading" ;;
                *) report 2 "$file" "cannot read shared text" ;;
            esac
            return
        }
    fi
    cmp -s "$master" "$copy"
    case $? in
        0) ;;
        1) report 1 "$file" "content differs" ;;
        *) report 2 "$file" "comparison failed" ;;
    esac
    if [[ $file == */build.sh && ! -x $file ]]; then
        report 1 "$file" "not executable"
    fi
}

# Keep list failures separate from drift so the root and valid siblings still get checked.
load_adopters() {
    local config=${XDG_CONFIG_HOME:-} list name
    local -A seen=()
    if [[ -z $config && ${HOME:-} == /* ]]; then config=$HOME/.config; fi
    if [[ $config != /* ]]; then
        report 2 "adopters.txt" "need an absolute XDG_CONFIG_HOME or fallback HOME"
        return
    fi
    list=$config/gavel/adopters.txt
    if [[ ! -f $list || ! -r $list ]]; then
        report 2 "$list" "missing or unreadable list"
        return
    fi
    # Check the reader's exit status independently of the end of the loop.
    while IFS= read -r name || [[ -n $name ]]; do
        name=${name%$'\r'}
        [[ $name =~ ^[[:space:]]*$ ]] && continue
        if [[ $name == */* || $name == . || $name == .. ]]; then
            report 2 "$list" "expected a sibling folder name"
            continue
        fi
        [[ $name == "${root##*/}" || -n ${seen[$name]+yes} ]] && continue
        seen["$name"]=1
        paths+=("${root%/*}/$name")
    done < <(cat "$list")
    wait "$!" || report 2 "$list" "cannot read list"
    if (( ${#paths[@]} == 1 )); then report 2 "$list" "no sibling names"; fi
}

paths=("$@")
if (( $# == 0 )); then
    paths=("$root")
    load_adopters
fi
# Resolve each path independently. A mixed or empty project can still be
# identified by a single exact match with a released script.
select_stack() {
    local path=$1 candidate rc master
    stack=
    if [[ -f $path/Cargo.toml && ! -f $path/go.mod ]]; then stack=rust; return; fi
    if [[ -f $path/go.mod && ! -f $path/Cargo.toml ]]; then stack=go; return; fi
    [[ -f $path/build.sh ]] || return 1
    for candidate in go rust; do
        # Older releases only shipped Go. Skip absent candidates, never failed reads.
        master=canon/stacks/$candidate/build.sh
        local entry
        entry=$(git -C "$root" ls-tree "$commit" -- "$master") || return 1
        [[ -n $entry ]] || continue
        git -C "$root" cat-file blob "$commit:$master" > "$scratch/master" || return 1
        cmp -s "$scratch/master" "$path/build.sh"
        rc=$?
        if (( rc == 0 )); then
            [[ -z $stack ]] || return 1
            stack=$candidate
        elif (( rc != 1 )); then
            return 1
        fi
    done
    [[ -n $stack ]]
}

check_stack() {
    local stack=$1 path file source_path heading master
    shift
    (( $# )) || return 0
    for file in AGENTS.md build.sh govna/{ac-template,build-release,development-guidelines}.md; do
        source_path=canon/$file
        heading=
        case "$file" in
            AGENTS.md) heading='## Project Rules' ;;
            build.sh) source_path=canon/stacks/$stack/build.sh ;;
            govna/ac-template.md) ;;
            govna/*)
                heading='## Project Practices'
                if [[ $stack == rust ]]; then source_path=canon/stacks/rust/$file; fi
                ;;
        esac
        master=$scratch/master
        if ! git -C "$root" cat-file blob "$commit:$source_path" > "$master"; then
            report 2 "$source_path" "cannot read master at $tag"
            continue
        fi
        if [[ -n $heading ]]; then
            if ! prefix "$heading" "$master" "$scratch/shared"; then
                report 2 "$source_path" "cannot read master up to $heading"
                continue
            fi
            master=$scratch/shared
        fi
        for path in "$@"; do
            check_copy "$path/$file" "$heading" "$master"
        done
    done
}

go_paths=()
rust_paths=()
for path in "${paths[@]}"; do
    if [[ ! -d $path || ! -x $path ]]; then
        report 2 "$path" "missing or inaccessible adopter folder"
    elif ! select_stack "$path"; then
        report 2 "$path" "cannot identify Go or Rust from manifests or released build scripts"
    else
        printf 'Checking %s\n' "$path"
        if [[ $stack == go ]]; then go_paths+=("$path"); else rust_paths+=("$path"); fi
    fi
done
check_stack go "${go_paths[@]}"
check_stack rust "${rust_paths[@]}"
if (( status == 0 )); then echo "All copies match"; fi
exit "$status"
