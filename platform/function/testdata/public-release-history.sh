#!/usr/bin/env bash
set -euo pipefail
source_root=$1
cd "$2"

mkdir scripts home
cp "$source_root/scripts/public-release-scan.sh" scripts/
export HOME="$PWD/home" GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
export GIT_AUTHOR_NAME=Fixture GIT_AUTHOR_EMAIL=fixture
export GIT_COMMITTER_NAME=Fixture GIT_COMMITTER_EMAIL=fixture
export GCVM_IDENTIFIER_PATTERN='synthetic_history_marker'
git init --quiet --template=

# The identity rule excludes the root licence, not the same blob at another path.
printf '%s\n' "$GCVM_IDENTIFIER_PATTERN" >LICENSE
git add -- LICENSE
git commit --quiet -m licence -- LICENSE
scripts/public-release-scan.sh

mkdir nested
git mv -- LICENSE 'nested/renamed file'
git commit --quiet -m rename -- LICENSE 'nested/renamed file'
base=$(git rev-parse HEAD^)
printf 'unrelated\n' >note
git add -- note
git commit --quiet -m note -- note
git switch --quiet --detach "$base"

status=0
output=$(scripts/public-release-scan.sh 2>&1) || status=$?
if [[ $status != 1 || $output != *'found source-environment identity in reachable Git history'* ]]; then
  printf 'expected a historical finding with exit 1, got exit %s:\n%s\n' "$status" "$output" >&2
  exit 1
fi
hits=$(grep -Fc -- "nested/renamed file:1:$GCVM_IDENTIFIER_PATTERN" <<<"$output")
if [[ $hits != 1 ]]; then
  printf 'expected one history hit for the repeated path, found %s\n' "$hits" >&2
  exit 1
fi

status=0
output=$(GCVM_IDENTIFIER_PATTERN='[' scripts/public-release-scan.sh 2>&1) || status=$?
if [[ $status != 2 ]]; then
  printf 'expected a search error with exit 2, got exit %s:\n%s\n' "$status" "$output" >&2
  exit 1
fi
printf 'public-release scan: history coverage, deduplication and search errors verified\n'
