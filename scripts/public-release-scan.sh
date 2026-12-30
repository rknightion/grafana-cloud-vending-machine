#!/usr/bin/env bash
set -euo pipefail

if ! command -v rg >/dev/null 2>&1; then
  echo "public-release scan: ripgrep (rg) is required; without it the working-tree" >&2
  echo "half of every check silently no-ops and the scan reports a false pass." >&2
  exit 1
fi

repo_root=$(git rev-parse --show-toplevel)
cd "$repo_root"

failed=0
history_log=$(mktemp)
trap 'rm -f -- "$history_log"' EXIT

# Every reachable (blob, path) either appears in a root tree, changes against a
# parent, or is inherited unchanged. Read root and per-parent merge diffs so
# even paths first introduced by a merge are represented, with renames as adds.
if ! git log --all --root --diff-merges=separate --format= --raw -z \
  --no-renames --no-abbrev --diff-filter=AMT >"$history_log"; then
  echo 'public-release scan: could not enumerate reachable Git history' >&2
  exit 2
fi

# Use Git's own matcher and emit one record per eligible blob and path. Path
# and line number still reach the exact-record filter below.
history_grep() {
  if ! python3 - "$history_log" "$@" <<'PY'; then
import os
import subprocess
import sys

log, exclude_root, exclude_basename, *grep_args = sys.argv[1:]
excluded_roots = (b"scripts/public-release-scan.sh", os.fsencode(exclude_root))
exclude_basename = os.fsencode(exclude_basename)
with open(log, "rb") as source:
    records = source.read().split(b"\0")
if records.pop() or len(records) % 2:
    sys.exit("public-release scan: incomplete history records")


def git(*args, stdin=None, no_match=False):
    result = subprocess.run(
        ["git", *args], input=stdin, capture_output=True, check=False
    )
    allowed = (0, 1) if no_match else (0,)
    if result.stderr or result.returncode not in allowed:
        sys.stderr.buffer.write(result.stderr)
        sys.exit(2)
    return result.stdout


pairs = set()
for header, path in zip(records[::2], records[1::2]):
    _, mode, _, blob, _ = header.split()
    if not mode.startswith(b"100"):
        continue  # Like git grep on a tree, skip symlinks and gitlinks.
    if any(
        root and (path == root or path.startswith(root + b"/"))
        for root in excluded_roots
    ):
        continue
    if path.rsplit(b"/", 1)[-1] == exclude_basename:
        continue
    pairs.add((blob, path))
if not pairs:
    sys.exit(0)

# Blob-only grep cannot see path attributes. Resolve the working tree's diff
# attributes, just as tree grep does, before grouping blobs by search mode.
files = {path for _, path in pairs}
attrs = git("check-attr", "-z", "--stdin", "diff", stdin=b"\0".join(files) + b"\0")
columns = attrs.split(b"\0")[:-1]
diff_attrs = dict(zip(columns[::3], columns[2::3]))
modes = {b"set": "-a", b"unset": None, b"unspecified": "-I"}
for driver in set(diff_attrs.values()) - modes.keys():
    binary = git(
        "config", "--type=bool", "--get", b"diff." + driver + b".binary", no_match=True
    )
    modes[driver] = {b"true\n": None, b"false\n": "-a", b"": "-I"}[binary]

paths_by_mode = {"-I": {}, "-a": {}}
for blob, path in pairs:
    mode = modes[diff_attrs[path]]
    if mode is not None:
        paths_by_mode[mode].setdefault(blob, set()).add(path)

for mode, paths in paths_by_mode.items():
    blobs = sorted(paths)
    for start in range(0, len(blobs), 256):
        hits = git(
            "grep",
            mode,
            "-n",
            "-H",
            "--no-color",
            "--no-column",
            "--no-heading",
            *grep_args,
            *blobs[start : start + 256],
            "--",
            no_match=True,
        )
        for hit in hits.split(b"\n")[:-1]:
            blob, line = hit.split(b":", 1)
            for path in sorted(paths[blob]):
                # Keep paths with a newline from creating counterfeit hit records.
                if b"\n" in path:
                    path = repr(path).encode("ascii")
                sys.stdout.buffer.write(blob + b":" + path + b":" + line + b"\n")
PY
    echo 'public-release scan: could not search reachable Git history' >&2
    return 2
  fi
}

report_hits() {
  local label=$1 scope=$2 hits=$3
  if [[ -n $hits ]]; then
    printf '%s\n' "$hits"
    echo "public-release scan: found $label in $scope" >&2
    failed=1
  fi
}

# An optional basename skips that file in every directory in both scans.
scan_fixed() {
  local label=$1 pattern=$2 skip=${3:-} hits
  local -a rg_skip=()
  if [[ -n $skip ]]; then
    rg_skip+=(--glob "!$skip")
  fi
  hits=$(run_search rg --hidden --glob '!.git' --glob '!.git/**' --glob '!scripts/public-release-scan.sh' \
    ${rg_skip[@]+"${rg_skip[@]}"} -n -i -F -- "$pattern" .)
  report_hits "$label" 'the working tree' "$hits"
  hits=$(history_grep '' "$skip" -i -F -- "$pattern")
  report_hits "$label" 'reachable Git history' "$hits"
}

scan_fixed_case_sensitive() {
  local label=$1 pattern=$2 hits
  hits=$(run_search rg --hidden --glob '!.git' --glob '!.git/**' --glob '!scripts/public-release-scan.sh' -n -F -- "$pattern" .)
  report_hits "$label" 'the working tree' "$hits"
  hits=$(history_grep '' '' -F -- "$pattern")
  report_hits "$label" 'reachable Git history' "$hits"
}

scan_regex() {
  local label=$1 pattern=$2 hits
  hits=$(run_search rg --hidden --glob '!.git' --glob '!.git/**' --glob '!LICENSE' --glob '!scripts/public-release-scan.sh' \
    -n -i -- "$pattern" .)
  report_hits "$label" 'the working tree' "$hits"
  hits=$(history_grep LICENSE '' -i -E -- "$pattern")
  report_hits "$label" 'reachable Git history' "$hits"
}

# Runs a search whose no-match status is 1 and whose error statuses are >1, so a
# broken search can never be mistaken for a clean result. Prints matches on stdout.
run_search() {
  local status=0
  "$@" || status=$?
  if ((status > 1)); then
    echo "public-release scan: ${1##*/} search failed with status $status" >&2
    exit 2
  fi
}

# Like scan_fixed, but tolerates occurrences that are legitimately public. Each
# hit has its allowed substrings removed before it is re-tested, so a record only
# passes when nothing forbidden survives — a line carrying both an allowed
# reference and real environment identity still fails, and an allowed substring in
# the file path does not exonerate the line's content.
sift_hits() {
  local pattern=$1
  local allowed=$2
  run_search perl -ne '
    BEGIN { $allowed = shift @ARGV; $forbidden = shift @ARGV }
    $stripped = $_;
    $stripped =~ s/$allowed//gi;
    print if $stripped =~ /\Q$forbidden\E/i;
  ' "$allowed" "$pattern"
}

# Like sift_hits, but the forbidden expression is an ERE rather than a fixed
# string. This is used only by the working-tree identifier-class control below.
sift_regex_hits() {
  local pattern=$1
  local allowed=$2
  run_search perl -ne '
    BEGIN { $allowed = shift @ARGV; $forbidden = shift @ARGV }
    $stripped = $_;
    $stripped =~ s/$allowed//gi if length $allowed;
    print if $stripped =~ /$forbidden/i;
  ' "$allowed" "$pattern"
}

# Search a working-tree root only. The existing scan helpers deliberately pair
# their working-tree search with a history search, because a finding in history
# cannot be repaired without rewriting published commits. These identifier
# classes are already present in reachable history, so pairing them would make
# this new control permanently red. Only the scan source itself is excluded;
# tests, fixtures, backlog and evidence remain in scope.
scan_working_tree_only() {
  local label=$1
  local pattern=$2
  local allowed=$3
  local scan_root=$4
  local quiet=${5:-0}
  local case_sensitive=${6:-0}
  local status
  local -a rg_args=(rg --hidden --glob '!.git' --glob '!.git/**' \
    --glob '!scripts/public-release-scan.sh' -n)
  local hits

  if (( case_sensitive == 0 )); then
    rg_args+=(-i)
  fi

  if hits=$(
    cd "$scan_root"
    if [[ -n $allowed ]]; then
      run_search "${rg_args[@]}" -- "$pattern" . |
        sift_regex_hits "$pattern" "$allowed"
    else
      run_search "${rg_args[@]}" -- "$pattern" .
    fi
  ); then
    status=0
  else
    status=$?
  fi
  if (( status > 1 )); then
    echo "public-release scan: search failed while checking $label" >&2
    return "$status"
  fi
  if [[ -n $hits ]]; then
    if (( quiet == 0 )); then
      printf '%s\n' "$hits"
    fi
    echo "public-release scan: found $label in the working tree" >&2
    return 1
  fi
}

# The fixture is deliberately created outside the repository. Keeping it out
# of the tree means the normal scan cannot pass merely because its own negative
# example is excluded, and it keeps the refused shapes out of committed files.
# Each case must fail with status 1; run_search turns a broken search (>1) into
# status 2, so a missing or malfunctioning search cannot satisfy this control.
run_refused_identifier_negative_control() (
  local fixture_dir
  local allowed_dir
  local output
  local status
  local numeric_label
  local numeric_case
  local numeric_index=0
  local synthetic_number=1
  local -a numeric_labels=(
    orgId orgID org_id org-id organizationId org
    stackId stackID stack_id stack-id 'stack id' stack
    accountId accountID account_id account-id 'account id' account
    serviceAccountId serviceAccountID service_account_id service-account-id
    'service account id' service-account service_account serviceAccount
  )

  fixture_dir=$(mktemp -d)
  allowed_dir=$(mktemp -d)
  trap 'rm -rf -- "$fixture_dir" "$allowed_dir"' EXIT
  case "$fixture_dir" in
    "$repo_root"|"$repo_root"/*)
      echo "public-release scan: negative-control fixture resolved inside the repository" >&2
      exit 2
      ;;
  esac
  case "$allowed_dir" in
    "$repo_root"|"$repo_root"/*)
      echo "public-release scan: permitted-boundary fixture resolved inside the repository" >&2
      exit 2
      ;;
  esac

  mkdir "$fixture_dir/numeric"
  for numeric_label in "${numeric_labels[@]}"; do
    numeric_case="$fixture_dir/numeric/case-$numeric_index"
    mkdir "$numeric_case"
    printf '%s: %s\n' "$numeric_label" "$synthetic_number" \
      >"$numeric_case/negative-control.md"
    numeric_index=$((numeric_index + 1))
    synthetic_number=$((synthetic_number + 1))
  done

  printf '%s\n' \
    "$(printf '%s/%s-%s\n' "$org_identifier" private repository)" \
    "$(printf '%s-%s\n' sample awsinfra)" \
    "$(printf '%s %s workshop estate\n' Example Analytics)" \
    >"$fixture_dir/negative-control.md"

  printf '%s\n' \
    'stack slug: sample-stack' \
    'region: prod-us-central-0' \
    'https://sample.grafana.net' \
    >"$allowed_dir/permitted-boundary.md"
  printf 'release: %s\n' "$synthetic_number" >>"$allowed_dir/permitted-boundary.md"

  if output=$(scan_working_tree_only \
    "refused numeric organization, stack or account identifier (negative control)" \
    "$numeric_identifier_pattern" "" "$fixture_dir/numeric/case-0" 1 2>&1); then
    echo "public-release scan: numeric identifier negative control unexpectedly passed" >&2
    exit 2
  else
    status=$?
  fi
  (( status == 1 )) || {
    echo "public-release scan: numeric identifier negative control returned status $status" >&2
    exit 2
  }
  printf '%s\n' "$output"

  for numeric_case in "$fixture_dir"/numeric/case-*; do
    if [[ $numeric_case == "$fixture_dir/numeric/case-0" ]]; then
      continue
    fi
    if scan_working_tree_only \
      "refused numeric organization, stack or account identifier (negative control)" \
      "$numeric_identifier_pattern" "" "$numeric_case" 1 >/dev/null 2>&1; then
      echo "public-release scan: numeric identifier form negative control unexpectedly passed" >&2
      exit 2
    else
      status=$?
    fi
    (( status == 1 )) || {
      echo "public-release scan: numeric identifier form negative control returned status $status" >&2
      exit 2
    }
  done

  if output=$(scan_working_tree_only \
    "refused non-allowlisted private repository name (negative control)" \
    "$private_repository_pattern" "$allowed_source_repositories" "$fixture_dir" 1 2>&1); then
    echo "public-release scan: private repository negative control unexpectedly passed" >&2
    exit 2
  else
    status=$?
  fi
  (( status == 1 )) || {
    echo "public-release scan: private repository negative control returned status $status" >&2
    exit 2
  }
  printf '%s\n' "$output"

  if output=$(scan_working_tree_only \
    "refused internal project or estate name (negative control)" \
    "$internal_project_pattern" "" "$fixture_dir" 1 1 2>&1); then
    echo "public-release scan: project or estate negative control unexpectedly passed" >&2
    exit 2
  else
    status=$?
  fi
  (( status == 1 )) || {
    echo "public-release scan: project or estate negative control returned status $status" >&2
    exit 2
  }
  printf '%s\n' "$output"

  if scan_working_tree_only \
    "permitted stack slug, region or grafana.net hostname" \
    "$numeric_identifier_pattern" "" "$allowed_dir" &&
    scan_working_tree_only \
      "permitted stack slug, region or grafana.net hostname" \
      "$private_repository_pattern" "$allowed_source_repositories" "$allowed_dir" &&
    scan_working_tree_only \
      "permitted stack slug, region or grafana.net hostname" \
      "$internal_project_pattern" "" "$allowed_dir" 0 1; then
    echo "public-release scan: permitted slug, region and grafana.net boundary controls passed."
  else
    echo "public-release scan: permitted-boundary control unexpectedly failed" >&2
    exit 2
  fi

  echo "public-release scan: refused-identifier negative controls passed."
)

# Case-sensitive twin of sift_hits, for patterns such as
# the macOS home prefix whose lowercase form is an ordinary URL path segment.
sift_hits_case_sensitive() {
  local pattern=$1
  local allowed=$2
  run_search perl -ne '
    BEGIN { $allowed = shift @ARGV; $forbidden = shift @ARGV }
    $stripped = $_;
    $stripped =~ s/$allowed//g;
    print if $stripped =~ /\Q$forbidden\E/;
  ' "$allowed" "$pattern"
}

scan_fixed_case_sensitive_allowing() {
  local label=$1 pattern=$2 allowed=$3 hits

  hits=$(run_search rg --hidden --glob '!.git' --glob '!.git/**' \
    --glob '!scripts/public-release-scan.sh' -n -F -- "$pattern" . |
    sift_hits_case_sensitive "$pattern" "$allowed")
  report_hits "$label" 'the working tree' "$hits"
  hits=$(history_grep '' '' -F -- "$pattern" | sift_hits_case_sensitive "$pattern" "$allowed")
  report_hits "$label" 'reachable Git history' "$hits"
}

# These three exact records are the only source-identifier hits tolerated from
# the imported protocol's published revisions. This filter runs on history
# results only; the working-tree check above remains unchanged. Strip only the
# blob prefix, then compare path, line number and content.
protocol_history_line_1="backlog/docs/doc-0001 - Agent-fan-out-protocol-canonical.md:2035:The authority is \`m7kni/loopwatch\`'s \`schema/README.md\` and \`schema/loop-report.schema.json\`, pinned"
protocol_history_line_2="backlog/docs/doc-0001 - Agent-fan-out-protocol-canonical.md:2043:is an explicit top-level \`wave-notify receiver: https://loopwatch.m7kni.com\` line in loopwatch's"
protocol_history_line_3='backlog/docs/doc-0001 - Agent-fan-out-protocol-canonical.md:2067:  "repo": "m7kni/loopwatch",'

history_line_is_protocol_allowance() {
  local hit=$1
  local record=${hit#*:}
  case "$record" in
    "$protocol_history_line_1"|"$protocol_history_line_2"|"$protocol_history_line_3")
      return 0
      ;;
    *)
      return 1
      ;;
  esac
}

scan_fixed_allowing_history_exact() {
  local label=$1 pattern=$2 allowed=$3 hits

  hits=$(run_search rg --hidden --glob '!.git' --glob '!.git/**' \
    --glob '!scripts/public-release-scan.sh' -n -i -F -- "$pattern" . |
    sift_hits "$pattern" "$allowed")
  report_hits "$label" 'the working tree' "$hits"
  hits=$(history_grep '' '' -i -F -- "$pattern" |
    sift_hits "$pattern" "$allowed" |
    while IFS= read -r hit || [[ -n $hit ]]; do
      if ! history_line_is_protocol_allowance "$hit"; then
        printf '%s\n' "$hit"
      fi
    done)
  report_hits "$label" 'reachable Git history' "$hits"
}

# Source-environment identity comes from an ERE passed IN BY ENVIRONMENT, never
# from this file.
#
# This used to be a list of split string literals. Splitting stops the control
# matching itself, which is why it looked reasonable, but it does NOT hide the
# terms: it defeats grep, not a reader, and this repository is public. The
# literals sat here readable from 2026-08-04 until they were rewritten out.
#
# Accepted, in order of precedence, matching grafana-cloud-org-insights'
# bin/check-customer-identifiers so one export serves both repositories:
#   --patterns-file <path>
#   GCVM_IDENTIFIER_PATTERN                 this repository's override
#   CUSTOMER_IDENTIFIER_PATTERN             the shared set; what CI provides
#   GCINSIGHT_CUSTOMER_IDENTIFIER_PATTERN   the existing local export
#
# Absent all four this exits 2 rather than passing, because a scan that silently
# skips its identity half is worse than no scan. Extend the pattern set when a
# new engagement starts: a missing identifier means the gate quietly passes.
identity_pattern=""
patterns_file=""
allow_missing="${GCVM_SCAN_ALLOW_MISSING_PATTERNS:-0}"

while (($# > 0)); do
  case $1 in
    --patterns-file)
      patterns_file=${2:?--patterns-file needs a path}
      shift 2
      ;;
    --allow-missing-patterns)
      allow_missing=1
      shift
      ;;
    *)
      echo "public-release scan: unknown argument $1" >&2
      exit 2
      ;;
  esac
done

if [[ -n $patterns_file ]]; then
  if [[ ! -r $patterns_file ]]; then
    echo "public-release scan: --patterns-file $patterns_file is not readable" >&2
    exit 2
  fi
  identity_pattern=$(tr -d '\n' <"$patterns_file")
else
  identity_pattern="${GCVM_IDENTIFIER_PATTERN:-${CUSTOMER_IDENTIFIER_PATTERN:-${GCINSIGHT_CUSTOMER_IDENTIFIER_PATTERN:-}}}"
fi

if [[ -z $identity_pattern ]]; then
  if [[ $allow_missing == 1 ]]; then
    echo "public-release scan: WARNING - no identity pattern set, so the identity half" >&2
    echo "of this scan did not run. Only the credential and structural checks did." >&2
    echo "Acceptable only where secrets are genuinely unavailable, such as a pull" >&2
    echo "request from a fork. Never a basis for publishing anything." >&2
  else
    echo "public-release scan: no identity pattern available." >&2
    echo >&2
    echo "Set one of GCVM_IDENTIFIER_PATTERN, CUSTOMER_IDENTIFIER_PATTERN or" >&2
    echo "GCINSIGHT_CUSTOMER_IDENTIFIER_PATTERN, or pass --patterns-file <path>." >&2
    echo >&2
    echo "Exiting 2 rather than passing: a scan that skips its identity half while" >&2
    echo "reporting success is worse than no scan at all." >&2
    exit 2
  fi
else
  scan_regex "source-environment identity" "$identity_pattern"
fi

# The organisation and account names stay hardcoded deliberately. Neither is in
# the customer pattern set, and a bare org or account name discloses far less
# than a customer does. What they still catch is an environment-shaped reference
# creeping into a generic product.
#
# The allowed forms are ENUMERATED, never a bare `<org>/`. That distinction is
# the whole control: a wildcard would pass any repository under the org and the
# rule would stop meaning anything.
#
# NOTE, corrected 2026-09-11: an earlier version of this comment said each
# allowed entry is "already public". That is false - all four of the named
# repositories are private. The real bar is that Rob has judged the NAME safe to
# disclose, which is a weaker and more honest claim. Do not extend the list on
# the assumption that a repository being public is the test; ask.
#
# Longest forms first -- the alternation is tried left to right and each hit has
# its allowed substrings removed before being re-tested, so a shorter prefix
# matching first would leave the remainder behind and fail the line.
#
# `<org>/portina-iac` added 2026-09-11, and NOT because the name was judged
# publishable on its own. GCV-0068's description named it, which reached three
# commits, and this scan reads history - so the only alternatives were a
# 166-commit rewrite of a public repository or a permanently red gate. The
# rewrite was declined as disproportionate: the reference is an internal
# repository name, not customer identity, and nothing in the customer pattern
# set appears anywhere in this repository's history.
#
# The description itself was reworded to drop the qualifier, so the phrase does
# not recur. This entry exists only to cover the history that cannot be changed.
org_identifier="m7kni"
# The `agent-sessions` metrics phrase added 2026-09-30 for the same reason. The
# canonical fan-out protocol, imported verbatim into backlog/docs, named the
# owner's agent-observability stack by the organisation identifier and reached
# about seven published commits. The source was reworded and republished, so the
# phrase no longer occurs in the tree; this entry covers history only.
# The loopwatch receiver URL added 2026-10-03: every LOOP.md must name the loop
# report receiver (`receiver:` key, read by loop-lint and wave-notify). It is a
# public service hostname, not an account or customer identifier.
allowed_source_repositories="loopwatch\\.$org_identifier\\.com|$org_identifier/$org_identifier-net-site|$org_identifier\\.io|$org_identifier-net-site|$org_identifier/agent-docs|$org_identifier/ci-tools|$org_identifier/renovate-config|$org_identifier/portina-iac|$org_identifier self-hosted|rknightion/$org_identifier|metrics \\(job \`agent-sessions\`\\) on the $org_identifier"
scan_fixed_allowing_history_exact "source API/domain identifier" "$org_identifier" \
  "$allowed_source_repositories"
scan_fixed "source account identifier" "robknight"

# This is deliberately a separate working-tree-only control. The patterns use
# shapes rather than the three historical values: organization numbers, stack
# or account numbers in an identity-labelled form, repository paths in the
# private organisation after the enumerated public references are removed, and
# proper-name phrases attached to an internal project or estate. Stack slugs,
# regions and grafana.net hostnames do not match these expressions.
# A suffix-bearing label may use camel, underscore, hyphen or spaces. A bare
# label requires punctuation, which keeps ordinary display names out while
# still catching serialized labels such as `stack: <number>`.
numeric_identifier_suffix='[[:space:]_-]?(id|identifier|number|uid)'
numeric_identifier_label='(org(anization)?|stack|account|service([_-]|[[:space:]])?account)'
numeric_identifier_pattern="(^|[^[:alnum:]_])((org(anization)?${numeric_identifier_suffix}|stack${numeric_identifier_suffix}|account${numeric_identifier_suffix}|service([_-]|[[:space:]])?account${numeric_identifier_suffix})[[:space:]]*[:#=]?[[:space:]]*[0-9]+|${numeric_identifier_label}[[:space:]]*[:#=][[:space:]]*[0-9]+)([^0-9]|$)"
private_repository_pattern="(^|[^[:alnum:]_])${org_identifier}/[[:alnum:]_.-]+([^[:alnum:]_.-]|$)|(^|[^[:alnum:]_])[a-z][a-z0-9-]*-awsinfra([^[:alnum:]_-]|$)"
internal_project_pattern='(^|[^[:alnum:]_])[[:upper:]][[:alnum:]_.-]*([[:space:]]+[[:upper:]][[:alnum:]_.-]*){1,3}[[:space:]]+((workshop[[:space:]]+)?(project|estate))([^[:alnum:]_]|$)'

if ! scan_working_tree_only \
  "refused numeric organization, stack or account identifier" \
  "$numeric_identifier_pattern" "" "$repo_root"; then
  failed=1
fi
if ! scan_working_tree_only \
  "refused non-allowlisted private repository name" \
  "$private_repository_pattern" "$allowed_source_repositories" "$repo_root"; then
  failed=1
fi
if ! scan_working_tree_only \
  "refused internal project or estate name" \
  "$internal_project_pattern" "" "$repo_root" 0 1; then
  failed=1
fi

# Architecture and proof-of-concept vocabulary from the originating engagement.
# Not customer names and not in the pattern set, so hardcoded. Splitting them
# was never needed to stop the control matching itself either - every scan
# function already excludes this file by path.
scan_fixed "source proof-of-concept identifier" "crossplaneavm"
# Three letters matched without case also occur by chance inside base64 module checksums, and
# the history half reads every branch, Renovate's included: a go.mod bump on 24 Nov 2026 put
# `juavmQg=` into a go.sum line and failed every pull request. go.sum holds only module paths and
# checksums, never our own prose, so this one check skips it. The other checks still read it.
scan_fixed "source architecture acronym" "avm" go.sum

# Matched as prefix PLUS a token body, not as the bare prefix. A real token is
# the prefix followed by a long base62 body, so this still catches every one of
# them, while prose that merely names the prefix - which an authentication bug
# report does by necessity - is not a credential and must not red-light the
# gate permanently. The scan reads reachable history, so a false positive that
# reaches a commit cannot be undone by a later one.
scan_regex "Grafana Cloud token" "gl""c_[A-Za-z0-9_-]{16,}"
scan_regex "Grafana service-account token" "gl""sa_[A-Za-z0-9_-]{16,}"
scan_fixed "private Tailscale hostname" ".ts"".net"
# One historical path is tolerated: the canonical fan-out protocol, imported
# verbatim into backlog/docs, quoted the owner's redact-push tool by absolute
# path in three lines across its revisions and reached about seven published
# commits before the source was reworded on 2026-09-30. Only that exact tool
# path is exempt; every other occurrence of the prefix still fails.
scan_fixed_case_sensitive_allowing "local macOS path" "/Users/" \
  '`/Users/rob/\.local/bin/redact-push '
scan_fixed_case_sensitive "private key material" "-----BEGIN ""PRIVATE KEY-----"

scan_regex "an AWS account ID, JWT-like value, or Kubernetes Secret payload" \
  'arn:aws:[a-z0-9-]+:[a-z0-9-]*:[0-9]{12}:|eyJ[A-Za-z0-9_-]{20,}\.[A-Za-z0-9_-]{10,}|^[[:space:]]*kind:[[:space:]]*Secret[[:space:]]*$'
scan_regex "a private IPv4 HTTP endpoint" \
  'https?://(10\.|192\.168\.|172\.(1[6-9]|2[0-9]|3[01])\.)'

for forbidden_file in terraform.tfvars .env .envrc config.json; do
  if ! hits=$(find . -path './.git' -prune -o -type f -name "$forbidden_file" -print); then
    echo 'public-release scan: could not enumerate working-tree files' >&2
    exit 2
  fi
  if [[ -n $hits ]]; then
    echo "public-release scan: found forbidden file name $forbidden_file" >&2
    failed=1
  fi
done

archive_pattern='\.(7z|bin|db|dmg|exe|gz|key|kubeconfig|p12|pem|pfx|pkg|sqlite|tar|tgz|zip)$'

if git ls-files --cached --others --exclude-standard | rg -i "$archive_pattern"; then
  echo "public-release scan: found an archive, binary, key container, or local database in the working tree" >&2
  failed=1
fi

if git log --all --root --diff-merges=separate --format= --name-only --no-renames | \
  rg -i "$archive_pattern"; then
  echo "public-release scan: found a tracked archive, binary, key container, or local database in reachable Git history" >&2
  failed=1
fi

# Keep this live-control assertion in the gate. It is intentionally
# unconditional, including when --allow-missing-patterns skips the external
# identity pattern above.
run_refused_identifier_negative_control

if (( failed != 0 )); then
  exit 1
fi

echo "Public-release scan passed."
