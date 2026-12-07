#!/usr/bin/env bash
#
# Rewrites the hashes that tool downloads are checked against: .tools/checksums.txt for files from GitHub releases, and .tools/requirements.txt
# for yamllint and what it needs. Run it after changing a pinned version and commit the result. Nothing is downloaded - GitHub and PyPI publish
# a hash for every file - so it needs gh, curl and python3 only.
#
# Usage: ./.scripts/tool-checksums.sh <owner/repo> <tag> <file ending> ...   e.g. koalaman/shellcheck v0.11.0 .tar.xz
set -euo pipefail

sums=.tools/checksums.txt
requirements=.tools/requirements.txt

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

# release files: the macOS and Linux ones for arm64 and x86_64, keyed by repo and tag so a version bump shows in the diff
while [ "$#" -gt 0 ]; do
  repo="$1" tag="$2" ending="$3"
  shift 3

  gh api "repos/$repo/releases/tags/$tag" --jq '.assets[] | "\(.digest)  \(.name)"' | awk -v key="$repo/$tag/" -v ending="$ending" '$2 ~ /darwin|linux/ && $2 ~ /aarch64|x86_64/ && substr($2, length($2) - length(ending) + 1) == ending { sub(/^sha256:/, "", $1); print $1 "  " key $2 }' > "$tmp/one"

  if [ "$(awk 'length($1) == 64' "$tmp/one" | wc -l)" -ne 4 ]; then
    echo "expected a hash for 4 files of $repo $tag ending $ending, got:" >&2
    cat "$tmp/one" >&2
    exit 1
  fi

  cat "$tmp/one" >> "$tmp/sums"
done

# python packages: every file PyPI has for each pinned version, since which one pip picks depends on the machine
grep '^#' "$requirements" > "$tmp/requirements"
while read -r pin; do
  printf '%s' "$pin" >> "$tmp/requirements"
  curl -sSfL "https://pypi.org/pypi/${pin%%==*}/${pin##*==}/json" | python3 -c 'import json, sys; print("".join(" \\\n    --hash=sha256:" + h for h in sorted(f["digests"]["sha256"] for f in json.load(sys.stdin)["urls"])))' >> "$tmp/requirements"
done < <(grep -oE '^[A-Za-z0-9_.-]+==[^ ]+' "$requirements")

mv "$tmp/sums" "$sums"
mv "$tmp/requirements" "$requirements"
