#!/bin/sh
set -eu

lessons_commit=$1
shift
# The remaining arguments are the Compose command from the Makefile.

compose_environment=$("$@" config --environment)
known_hosts=$(printf '%s\n' "$compose_environment" | sed -n 's/^GITHUB_KNOWN_HOSTS_FILE=//p')
unset compose_environment
known_hosts=${known_hosts:-"$HOME/.ssh/known_hosts"}
case "$known_hosts" in
    '~/'*) known_hosts="$HOME/${known_hosts#\~/}" ;;
    /*) ;;
    *) known_hosts="$PWD/$known_hosts" ;;
esac
export GITHUB_KNOWN_HOSTS_FILE="$known_hosts"

workdir=$(mktemp -d)
trap 'rm -rf "$workdir"' EXIT
mkdir "$workdir/source"

printf 'Fetching Lessons at %s\n' "$lessons_commit"
git -C "$workdir" init --quiet
# OpenSSH expands the path after parsing the option, preserving any spaces.
GIT_SSH_COMMAND='ssh -o StrictHostKeyChecking=yes -o UserKnownHostsFile=\${GITHUB_KNOWN_HOSTS_FILE}' \
    git -C "$workdir" fetch --quiet --depth=1 git@github.com:diekinari/lessons.git "$lessons_commit"
git -C "$workdir" archive --format=tar --output="$workdir/lessons.tar" FETCH_HEAD
tar -xf "$workdir/lessons.tar" -C "$workdir/source"

LESSONS_BUILD_CONTEXT="$workdir/source" "$@" build
