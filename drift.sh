#!/usr/bin/env bash
if (( BASH_VERSINFO[0] < 5 )); then
    echo "drift.sh requires Bash 5 or later" >&2
    exit 2
fi
set -u
export LC_ALL=C GIT_NO_LAZY_FETCH=1

usage() {
    cat <<'EOF'
Usage: ./drift.sh PATH [PATH ...]
Check Go adopter files against the latest local gavel release without changing them.
Example: ./drift.sh . ../parle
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
(( $# )) || { usage >&2; exit 2; }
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

adopters=()
for path in "$@"; do
    if [[ -d $path && -x $path ]]; then
        adopters+=("$path")
        printf 'Checking %s\n' "$path"
    else
        report 2 "$path" "missing or inaccessible adopter folder"
    fi
done

for file in AGENTS.md build.sh govna/{ac-template,build-release,development-guidelines}.md; do
    source_path=canon/$file
    heading=
    case "$file" in
        AGENTS.md) heading='## Project Rules' ;;
        build.sh) source_path=canon/stacks/go/build.sh ;;
        govna/ac-template.md) ;;
        govna/*) heading='## Project Practices' ;;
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
    for path in "${adopters[@]}"; do
        check_copy "$path/$file" "$heading" "$master"
    done
done
if (( status == 0 )); then echo "All copies match"; fi
exit "$status"
