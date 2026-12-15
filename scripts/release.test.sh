#!/bin/sh
# Tests scripts/release.sh in a throwaway clone of this repository, so nothing
# here is ever tagged: a release needs its CHANGELOG.md entry, follows
# ContractVersion, keeps a decodable copy of every pinned example, and a
# PreviousBreakingVersion must name the breaking version before each release's,
# patch releases included. The clone takes no tags and the test uses versions
# 0.901 and 0.902, which no real release reaches, so it passes whatever this
# repository has released.
set -eu
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git clone -q --no-tags . "$work/c"
mkdir -p "$work/c/scripts" && cp scripts/release.sh "$work/c/scripts/release.sh"
cd "$work/c"
# The script as it is in this checkout, committed only when it differs from
# the clone's, so the clone's tree is clean either way.
git add scripts/release.sh
git diff --cached --quiet || git -c user.name=t -c user.email=t@example.com commit -q -m "the script under test"
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@example.com GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@example.com

fail=0
expect() { # expect STATUS DESCRIPTION COMMAND...
  want=$1; what=$2; shift 2
  if "$@" >"$work/out" 2>&1; then got=0; else got=1; fi
  if [ "$got" != "$want" ]; then echo "FAIL: $what (exit $got)"; cat "$work/out"; fail=1; fi
}
set_const() { # set_const NAME VALUE, committed with the examples it changes
  sed -i.bak "s/^const $1 = \".*\"\$/const $1 = \"$2\"/" plugincontract/plugincontract.go
  rm plugincontract/plugincontract.go.bak
  GOWORK=off go test ./wire/ ./plugincontract/ ./catalog/ -update >/dev/null
  git diff --quiet || git commit -q -am "set $1"
}
entry() { # entry VERSION, committed
  printf '\n## %s\n\nA test release.\n' "$1" >> CHANGELOG.md
  git add CHANGELOG.md && git commit -q -m "entry $1"
}

entry 0.901.0
expect 1 "a version other than ContractVersion" scripts/release.sh 0.901.0
set_const ContractVersion 0.901.0
expect 0 "the first release" scripts/release.sh 0.901.0
[ "$(git tag --points-at HEAD)" = v0.901.0 ] || { echo "FAIL: v0.901.0 is not on the release commit"; fail=1; }
for p in wire plugincontract catalog; do
  [ -n "$(ls "$p/testdata/v0.901.0/"*.json 2>/dev/null)" ] || { echo "FAIL: no copy of $p's examples"; fail=1; }
done
expect 1 "a version already tagged" scripts/release.sh 0.901.0

set_const ContractVersion 0.902.0
expect 1 "a version CHANGELOG.md has no entry for" scripts/release.sh 0.902.0
grep -q 'CHANGELOG.md has no' "$work/out" || { echo "FAIL: the refusal does not name CHANGELOG.md"; fail=1; }
entry 0.902.0
expect 1 "a breaking change PreviousBreakingVersion does not record" scripts/release.sh 0.902.0
set_const PreviousBreakingVersion 0.901
expect 0 "a breaking change recorded" scripts/release.sh 0.902.0

set_const ContractVersion 0.902.1
entry 0.902.1
set_const PreviousBreakingVersion ""
expect 1 "a patch release that clears PreviousBreakingVersion" scripts/release.sh 0.902.1
set_const PreviousBreakingVersion 0.900
expect 1 "a patch release that changes PreviousBreakingVersion" scripts/release.sh 0.902.1
set_const PreviousBreakingVersion 0.901
expect 0 "a patch release that keeps PreviousBreakingVersion" scripts/release.sh 0.902.1

set_const ContractVersion 0.902.2
entry 0.902.2
echo x >> README.md
expect 1 "a working tree with changes" scripts/release.sh 0.902.2
exit "$fail"
